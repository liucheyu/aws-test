#!/usr/bin/env bash
set -euo pipefail

if [ "$#" -ne 3 ]; then
    echo "Usage: bash scripts/deploy.sh <bucket> <instance-id> <region>" >&2
    exit 1
fi

bucket=$1
instance_id=$2
region=$3

if [[ ! $bucket =~ ^[a-z0-9][a-z0-9.-]{1,61}[a-z0-9]$ ]] ||
   [[ ! $instance_id =~ ^i-([0-9a-f]{8}|[0-9a-f]{17})$ ]] ||
   [[ ! $region =~ ^[a-z0-9-]+$ ]]; then
    echo "Invalid bucket, EC2 instance ID, or region." >&2
    exit 1
fi

for command in go aws python3 sha256sum; do
    if ! command -v "$command" >/dev/null 2>&1; then
        echo "Required command not found: $command" >&2
        exit 1
    fi
done

script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
project_dir=$(cd -- "$script_dir/.." && pwd)
work_dir=$(mktemp -d "${TMPDIR:-/tmp}/pingpong-deploy.XXXXXXXX")
binary=$work_dir/pingpong
parameters=$work_dir/parameters.json
cleanup() {
    rm -f -- "$binary" "$parameters"
    rmdir -- "$work_dir"
}
trap cleanup EXIT

release=$(basename -- "$work_dir")
s3_uri="s3://$bucket/pingpong/releases/$release/pingpong"

echo "Building Linux amd64 executable..."
(
    cd -- "$project_dir"
    GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o "$binary" ./cmd/pingpong
)
hash=$(sha256sum "$binary")
hash=${hash%% *}

echo "Uploading $s3_uri"
aws s3 cp "$binary" "$s3_uri" --region "$region" --no-cli-pager

python3 - "$script_dir/deploy-remote.sh" "$parameters" "$s3_uri" "$region" "$hash" <<'PY'
import json
import sys

template, output, uri, region, digest = sys.argv[1:]
with open(template, encoding="utf-8") as file:
    command = file.read()
command = command.replace("__S3_URI__", uri).replace("__REGION__", region).replace("__SHA256__", digest)
with open(output, "w", encoding="utf-8") as file:
    json.dump({"commands": [command], "executionTimeout": ["600"]}, file)
PY

command_id=$(aws ssm send-command --document-name AWS-RunShellScript \
    --instance-ids "$instance_id" --parameters "file://$parameters" \
    --region "$region" --query 'Command.CommandId' --output text --no-cli-pager)
if [[ ! $command_id =~ ^[0-9a-fA-F-]{36}$ ]]; then
    echo "SSM did not return a valid command ID: $command_id" >&2
    exit 1
fi
echo "SSM command ID: $command_id"
echo "Waiting for SSM (the AWS CLI waiter times out after about 100 seconds)..."

if aws ssm wait command-executed --command-id "$command_id" --instance-id "$instance_id" \
    --region "$region" --no-cli-pager; then
    aws ssm get-command-invocation --command-id "$command_id" --instance-id "$instance_id" \
        --region "$region" --output json --no-cli-pager
else
    echo "SSM failed or the wait timed out. Check command $command_id before retrying." >&2
    aws ssm get-command-invocation --command-id "$command_id" --instance-id "$instance_id" \
        --region "$region" --output json --no-cli-pager || true
    exit 1
fi
