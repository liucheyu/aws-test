[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)]
    [ValidatePattern('(?-i)^[a-z0-9][a-z0-9.-]{1,61}[a-z0-9]$')]
    [string]$Bucket,

    [Parameter(Mandatory = $true)]
    [ValidatePattern('(?-i)^i-([0-9a-f]{8}|[0-9a-f]{17})$')]
    [string]$InstanceId,

    [Parameter(Mandatory = $true)]
    [ValidatePattern('(?-i)^[a-z0-9-]+$')]
    [string]$Region
)

$ErrorActionPreference = 'Stop'
foreach ($command in @('go', 'aws')) {
    if (-not (Get-Command $command -ErrorAction SilentlyContinue)) {
        throw "Required command not found: $command"
    }
}

$projectDir = Split-Path -Parent $PSScriptRoot
$release = 'pingpong-deploy-' + [guid]::NewGuid().ToString('N')
$workDir = Join-Path ([System.IO.Path]::GetTempPath()) $release
$binary = Join-Path $workDir 'pingpong'
$parameters = Join-Path $workDir 'parameters.json'
$s3Uri = "s3://$Bucket/pingpong/releases/$release/pingpong"
$oldGoos = [Environment]::GetEnvironmentVariable('GOOS', 'Process')
$oldGoarch = [Environment]::GetEnvironmentVariable('GOARCH', 'Process')
$oldCgo = [Environment]::GetEnvironmentVariable('CGO_ENABLED', 'Process')

New-Item -ItemType Directory -Path $workDir | Out-Null
try {
    Write-Host 'Building Linux amd64 executable...'
    $env:GOOS = 'linux'
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'
    Push-Location $projectDir
    try {
        & go build -o $binary .\cmd\pingpong
        if ($LASTEXITCODE -ne 0) { throw "Go build failed with exit code $LASTEXITCODE." }
    } finally {
        Pop-Location
    }

    $hash = (Get-FileHash -Path $binary -Algorithm SHA256).Hash.ToLowerInvariant()
    Write-Host "Uploading $s3Uri"
    & aws s3 cp $binary $s3Uri --region $Region --no-cli-pager
    if ($LASTEXITCODE -ne 0) { throw "S3 upload failed with exit code $LASTEXITCODE." }

    $remoteCommand = [System.IO.File]::ReadAllText((Join-Path $PSScriptRoot 'deploy-remote.sh'))
    $remoteCommand = $remoteCommand.Replace('__S3_URI__', $s3Uri).Replace('__REGION__', $Region).Replace('__SHA256__', $hash)
    $json = @{ commands = @($remoteCommand); executionTimeout = @('600') } | ConvertTo-Json -Compress
    [System.IO.File]::WriteAllText($parameters, $json, [System.Text.UTF8Encoding]::new($false))

    $commandId = & aws ssm send-command --document-name AWS-RunShellScript `
        --instance-ids $InstanceId --parameters "file://$parameters" `
        --region $Region --query 'Command.CommandId' --output text --no-cli-pager
    if ($LASTEXITCODE -ne 0) { throw "SSM send-command failed with exit code $LASTEXITCODE." }
    if ($commandId -notmatch '^[0-9a-fA-F-]{36}$') { throw "SSM did not return a valid command ID: $commandId" }
    Write-Host "SSM command ID: $commandId"
    Write-Host 'Waiting for SSM (the AWS CLI waiter times out after about 100 seconds)...'

    & aws ssm wait command-executed --command-id $commandId --instance-id $InstanceId `
        --region $Region --no-cli-pager
    $waitExitCode = $LASTEXITCODE
    & aws ssm get-command-invocation --command-id $commandId --instance-id $InstanceId `
        --region $Region --output json --no-cli-pager
    $resultExitCode = $LASTEXITCODE
    if ($waitExitCode -ne 0) {
        throw "SSM failed or the wait timed out. Check command $commandId before retrying."
    }
    if ($resultExitCode -ne 0) { throw "Could not retrieve SSM command $commandId." }
} finally {
    [Environment]::SetEnvironmentVariable('GOOS', $oldGoos, 'Process')
    [Environment]::SetEnvironmentVariable('GOARCH', $oldGoarch, 'Process')
    [Environment]::SetEnvironmentVariable('CGO_ENABLED', $oldCgo, 'Process')
    if (Test-Path -LiteralPath $binary) { Remove-Item -LiteralPath $binary -Force }
    if (Test-Path -LiteralPath $parameters) { Remove-Item -LiteralPath $parameters -Force }
    Remove-Item -LiteralPath $workDir -Force
}
