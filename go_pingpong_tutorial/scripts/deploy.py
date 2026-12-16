#!/usr/bin/env python3
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile
import uuid


SCRIPT_DIR = Path(__file__).resolve().parent
PROJECT_DIR = SCRIPT_DIR.parent


def parse_args(argv=None):
    parser = argparse.ArgumentParser(description="Build and deploy PingPong to one EC2 instance using S3 and SSM.")
    parser.add_argument("--bucket", required=True, help="Private S3 bucket for deployment releases")
    parser.add_argument("--instance-id", required=True, help="Target EC2 instance ID")
    parser.add_argument("--region", required=True, help="AWS region")
    args = parser.parse_args(argv)
    if not re.fullmatch(r"[a-z0-9][a-z0-9.-]{1,61}[a-z0-9]", args.bucket):
        parser.error("invalid S3 bucket name")
    if not re.fullmatch(r"i-(?:[0-9a-f]{8}|[0-9a-f]{17})", args.instance_id):
        parser.error("invalid EC2 instance ID")
    if not re.fullmatch(r"[a-z0-9-]+", args.region):
        parser.error("invalid AWS region")
    return args


def run_command(command, description, **kwargs):
    try:
        return subprocess.run(command, check=True, **kwargs)
    except OSError as exc:
        raise RuntimeError(f"{description}: {exc}") from exc
    except subprocess.CalledProcessError as exc:
        raise RuntimeError(f"{description} failed with exit code {exc.returncode}.") from exc


def deploy(args):
    go = shutil.which("go")
    aws = shutil.which("aws")
    if not go or not aws:
        raise RuntimeError("Go and AWS CLI must be installed and available on PATH.")

    template = (SCRIPT_DIR / "deploy-remote.sh").read_text(encoding="utf-8")
    release = "pingpong-deploy-" + uuid.uuid4().hex
    s3_uri = f"s3://{args.bucket}/pingpong/releases/{release}/pingpong"

    with tempfile.TemporaryDirectory(prefix="pingpong-deploy-") as directory:
        work_dir = Path(directory)
        binary = work_dir / "pingpong"
        parameters = work_dir / "parameters.json"
        build_env = os.environ.copy()
        build_env.update({"GOOS": "linux", "GOARCH": "amd64", "CGO_ENABLED": "0"})
        print("Building Linux amd64 executable...", flush=True)
        run_command([go, "build", "-o", str(binary), "./cmd/pingpong"], "Go build",
                    cwd=PROJECT_DIR, env=build_env)

        digest = hashlib.sha256()
        with binary.open("rb") as file:
            for block in iter(lambda: file.read(1024 * 1024), b""):
                digest.update(block)
        command = (template.replace("__S3_URI__", s3_uri)
                   .replace("__REGION__", args.region)
                   .replace("__SHA256__", digest.hexdigest()))
        parameters.write_text(json.dumps({"commands": [command], "executionTimeout": ["600"]}),
                              encoding="utf-8")

        print(f"Uploading {s3_uri}", flush=True)
        run_command([aws, "s3", "cp", str(binary), s3_uri, "--region", args.region, "--no-cli-pager"],
                    "S3 upload")

        try:
            sent = run_command(
                [aws, "ssm", "send-command", "--document-name", "AWS-RunShellScript",
                 "--instance-ids", args.instance_id, "--parameters", "file://" + str(parameters),
                 "--region", args.region, "--query", "Command.CommandId", "--output", "text", "--no-cli-pager"],
                "SSM send-command", stdout=subprocess.PIPE, text=True,
            )
        except RuntimeError:
            print("SSM may have accepted the command. Check Run Command before retrying.", file=sys.stderr)
            raise
        command_id = sent.stdout.strip()
        try:
            if str(uuid.UUID(command_id)) != command_id.lower():
                raise ValueError
        except ValueError as exc:
            raise RuntimeError("SSM returned an invalid command ID; check Run Command before retrying.") from exc

        print(f"SSM command ID: {command_id}", flush=True)
        print("Waiting for SSM (the AWS CLI waiter times out after about 100 seconds)...", flush=True)
        invocation = [aws, "ssm", "get-command-invocation", "--command-id", command_id,
                      "--instance-id", args.instance_id, "--region", args.region, "--output", "json",
                      "--no-cli-pager"]
        try:
            run_command([aws, "ssm", "wait", "command-executed", "--command-id", command_id,
                         "--instance-id", args.instance_id, "--region", args.region, "--no-cli-pager"],
                        "SSM waiter")
        except RuntimeError as exc:
            print(f"{exc} SSM may still be running; check command {command_id} before retrying.",
                  file=sys.stderr, flush=True)
            try:
                run_command(invocation, "SSM get-command-invocation")
            except RuntimeError as detail:
                print(detail, file=sys.stderr)
            return 1
        run_command(invocation, "SSM get-command-invocation")
    return 0


def main(argv=None):
    args = parse_args(argv)
    try:
        return deploy(args)
    except (OSError, RuntimeError) as exc:
        print(f"Deployment failed: {exc}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    sys.exit(main())
