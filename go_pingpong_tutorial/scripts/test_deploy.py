import contextlib
import hashlib
import importlib.util
import io
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest
from unittest import mock


ROOT = Path(__file__).resolve().parent.parent
COMMAND_ID = "12345678-1234-1234-1234-123456789abc"
sys.dont_write_bytecode = True
SPEC = importlib.util.spec_from_file_location("pingpong_deploy", ROOT / "scripts" / "deploy.py")
DEPLOY = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(DEPLOY)
DRIVER = r"""
import json
import os
from pathlib import Path
import sys

tool, *args = sys.argv[1:]
with open(os.environ["MOCK_LOG"], "a", encoding="utf-8") as log:
    log.write(json.dumps([tool, *args]) + "\n")

if tool == "go":
    if os.environ.get("MOCK_FAIL") == "build":
        sys.exit(1)
    Path(args[2]).write_bytes(b"test executable")
elif args[:2] == ["s3", "cp"]:
    if os.environ.get("MOCK_FAIL") == "upload":
        sys.exit(1)
    if os.environ.get("MOCK_REMOTE"):
        Path(args[3]).write_bytes(b"test executable")
elif tool in ("systemctl", "install", "curl"):
    pass
elif args[:2] == ["ssm", "send-command"]:
    params = args[args.index("--parameters") + 1]
    path = params.removeprefix("file://")
    if os.name == "nt" and path.startswith("/tmp/"):
        path = str(Path(os.environ["MOCK_LOG"]).parent.parent / path[len("/tmp/"):])
    with open(path, encoding="utf-8") as file:
        Path(os.environ["MOCK_PARAMETERS"]).write_text(file.read(), encoding="utf-8")
    print("12345678-1234-1234-1234-123456789abc")
elif args[:2] == ["ssm", "wait"]:
    if os.environ.get("MOCK_FAIL") == "wait":
        sys.exit(1)
elif args[:2] == ["ssm", "get-command-invocation"]:
    print(json.dumps({"Status": "Success"}))
else:
    print("Unexpected AWS call: " + repr(args), file=sys.stderr)
    sys.exit(1)
"""


def bash_path():
    if os.name == "nt":
        git_bash = Path(os.environ.get("ProgramFiles", r"C:\Program Files")) / "Git" / "bin" / "bash.exe"
        return str(git_bash) if git_bash.is_file() else None
    return shutil.which("bash")


class DeployTests(unittest.TestCase):
    def test_python_deployment_and_failures(self):
        argv = ["--bucket", "example-bucket", "--instance-id", "i-1234567890abcdef0",
                "--region", "ap-northeast-3"]
        for failure in ("", "build", "upload", "send", "wait", "result", "invalid_id"):
            with self.subTest(failure=failure):
                stages = []
                details = {}

                def fake_run(command, **kwargs):
                    if command[0] == "go":
                        stage = "build"
                        details["binary"] = Path(command[3])
                        details["env"] = kwargs["env"]
                        self.assertEqual(kwargs["cwd"], ROOT)
                        if failure != stage:
                            details["binary"].write_bytes(b"test executable")
                    else:
                        stage = {
                            ("s3", "cp"): "upload",
                            ("ssm", "send-command"): "send",
                            ("ssm", "wait"): "wait",
                            ("ssm", "get-command-invocation"): "result",
                        }[tuple(command[1:3])]
                        if stage == "upload":
                            details["uri"] = command[4]
                        if stage == "send":
                            path = Path(command[command.index("--parameters") + 1][len("file://"):])
                            details["parameters"] = json.loads(path.read_text(encoding="utf-8"))
                    stages.append(stage)
                    if failure == stage:
                        raise subprocess.CalledProcessError(1, command)
                    output = "not-a-command-id" if failure == "invalid_id" else COMMAND_ID
                    return subprocess.CompletedProcess(command, 0, stdout=output)

                out, err = io.StringIO(), io.StringIO()
                with mock.patch.object(DEPLOY.shutil, "which", side_effect=lambda name: name), \
                     mock.patch.object(DEPLOY.subprocess, "run", side_effect=fake_run), \
                     contextlib.redirect_stdout(out), contextlib.redirect_stderr(err):
                    status = DEPLOY.main(argv)

                self.assertEqual(status, 0 if not failure else 1, out.getvalue() + err.getvalue())
                expected = {
                    "": ["build", "upload", "send", "wait", "result"],
                    "build": ["build"],
                    "upload": ["build", "upload"],
                    "send": ["build", "upload", "send"],
                    "wait": ["build", "upload", "send", "wait", "result"],
                    "result": ["build", "upload", "send", "wait", "result"],
                    "invalid_id": ["build", "upload", "send"],
                }
                self.assertEqual(stages, expected[failure])
                self.assertFalse(details["binary"].exists())
                self.assertEqual(details["env"]["GOOS"], "linux")
                self.assertEqual(details["env"]["GOARCH"], "amd64")
                self.assertEqual(details["env"]["CGO_ENABLED"], "0")
                if "parameters" in details:
                    command = details["parameters"]["commands"][0]
                    self.assertIn(details["uri"], command)
                    self.assertIn(hashlib.sha256(b"test executable").hexdigest(), command)
                    self.assertLess(command.index("sha256sum -c -"), command.index("systemctl stop"))
                if failure in ("send", "invalid_id", "wait"):
                    self.assertIn("before retrying", err.getvalue())

    def test_python_rejects_invalid_input(self):
        argv = ["--bucket", "bad';echo", "--instance-id", "i-1234567890abcdef0",
                "--region", "ap-northeast-3"]
        with contextlib.redirect_stderr(io.StringIO()), self.assertRaises(SystemExit):
            DEPLOY.main(argv)

    def run_deploy(self, kind, failure=""):
        with tempfile.TemporaryDirectory() as directory:
            temp = Path(directory)
            driver = temp / "mock.py"
            driver.write_text(DRIVER, encoding="utf-8")
            for name in ("go", "aws"):
                if kind == "bash":
                    wrapper = temp / name
                    wrapper.write_text(
                        '#!/bin/sh\nexec "$MOCK_PYTHON" "$MOCK_DRIVER" ' + name + ' "$@"\n',
                        encoding="utf-8",
                    )
                    wrapper.chmod(0o755)
                else:
                    wrapper = temp / (name + ".cmd")
                    wrapper.write_text(
                        '@echo off\n"%MOCK_PYTHON%" "%MOCK_DRIVER%" ' + name + " %*\n",
                        encoding="utf-8",
                    )

            env = os.environ.copy()
            env.update({
                "PATH": str(temp) + os.pathsep + env["PATH"],
                "MOCK_PYTHON": sys.executable,
                "MOCK_DRIVER": str(driver),
                "MOCK_LOG": str(temp / "calls.jsonl"),
                "MOCK_PARAMETERS": str(temp / "parameters.json"),
                "MOCK_FAIL": failure,
                "AWS_ACCESS_KEY_ID": "test",
                "AWS_SECRET_ACCESS_KEY": "test",
                "AWS_ENDPOINT_URL": "http://127.0.0.1:9",
                "AWS_EC2_METADATA_DISABLED": "true",
            })
            if kind == "bash":
                env["TMPDIR"] = temp.as_posix()
                command = [bash_path(), str(ROOT / "scripts" / "deploy.sh"),
                           "example-bucket", "i-1234567890abcdef0", "ap-northeast-3"]
            else:
                command = ["powershell.exe", "-NoProfile", "-File", str(ROOT / "scripts" / "deploy.ps1"),
                           "-Bucket", "example-bucket", "-InstanceId", "i-1234567890abcdef0",
                           "-Region", "ap-northeast-3"]
            result = subprocess.run(command, cwd=ROOT, env=env, text=True, capture_output=True, timeout=60)
            log = temp / "calls.jsonl"
            calls = [json.loads(line) for line in log.read_text(encoding="utf-8").splitlines()] if log.exists() else []
            params = temp / "parameters.json"
            parameters = json.loads(params.read_text(encoding="utf-8")) if params.exists() else None
            return result, calls, parameters

    def test_build_upload_and_ssm_results(self):
        kinds = []
        if bash_path():
            kinds.append("bash")
        if os.name == "nt":
            kinds.append("powershell")
        self.assertTrue(kinds, "A supported test shell is required")
        for kind in kinds:
            for failure in ("", "build", "upload", "wait"):
                with self.subTest(shell=kind, failure=failure):
                    result, calls, parameters = self.run_deploy(kind, failure)
                    self.assertEqual(result.returncode == 0, not failure, result.stdout + result.stderr)
                    stages = [call[:3] if call[0] == "aws" else call[:2] for call in calls]
                    expected = [["go", "build"]]
                    if failure != "build":
                        expected.append(["aws", "s3", "cp"])
                    if failure not in ("build", "upload"):
                        expected.extend([["aws", "ssm", "send-command"], ["aws", "ssm", "wait"],
                                         ["aws", "ssm", "get-command-invocation"]])
                        self.assertIn(COMMAND_ID, result.stdout)
                        command = parameters["commands"][0]
                        self.assertIn(hashlib.sha256(b"test executable").hexdigest(), command)
                        self.assertIn("s3://example-bucket/pingpong/releases/", command)
                        self.assertIn("systemctl stop pingpong.service", command)
                        self.assertLess(command.index("sha256sum -c -"), command.index("systemctl stop"))
                    self.assertEqual(stages, expected, result.stdout + result.stderr)

    def test_remote_verifies_before_stopping_service(self):
        if not bash_path():
            self.skipTest("Bash is required")
        for valid in (True, False):
            with self.subTest(valid_hash=valid), tempfile.TemporaryDirectory() as directory:
                temp = Path(directory)
                driver = temp / "mock.py"
                driver.write_text(DRIVER, encoding="utf-8")
                env = os.environ.copy()
                env.update({
                    "MOCK_PYTHON": sys.executable,
                    "MOCK_DRIVER": str(driver),
                    "MOCK_LOG": str(temp / "calls.jsonl"),
                    "MOCK_REMOTE": "1",
                })
                digest = hashlib.sha256(b"test executable" if valid else b"wrong").hexdigest()
                command = (ROOT / "scripts" / "deploy-remote.sh").read_text(encoding="utf-8")
                command = command.replace("__S3_URI__", "s3://example-bucket/pingpong/releases/test/pingpong")
                command = command.replace("__REGION__", "ap-northeast-3").replace("__SHA256__", digest)
                mocks = "\n".join(
                    name + '() { "$MOCK_PYTHON" "$MOCK_DRIVER" ' + name + ' "$@"; }'
                    for name in ("aws", "systemctl", "install", "curl")
                )
                command = mocks + "\n" + command
                result = subprocess.run([bash_path()], input=command, env=env, text=True,
                                        capture_output=True, timeout=30)
                calls = [json.loads(line) for line in (temp / "calls.jsonl").read_text(encoding="utf-8").splitlines()]
                self.assertEqual(result.returncode == 0, valid, result.stdout + result.stderr)
                self.assertEqual([call[0] for call in calls],
                                 ["aws", "systemctl", "install", "systemctl", "systemctl", "curl"]
                                 if valid else ["aws"])


if __name__ == "__main__":
    unittest.main()
