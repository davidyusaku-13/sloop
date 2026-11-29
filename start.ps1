<#
.SYNOPSIS
Builds Sloop (in a source checkout) and starts it. The first time, it finds
your phone camera and writes sloop.yml.

.PARAMETER Discover
Look for cameras again and replace sloop.yml, for example after the phone
got a new IP address.

.EXAMPLE
.\start.ps1
.\start.ps1 -Discover
#>
[CmdletBinding()]
param([switch]$Discover)

$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot

function Assert-Tool($name, $install) {
    if (-not (Get-Command $name -ErrorAction SilentlyContinue)) {
        Write-Host "$name is not installed. Install it with: $install" -ForegroundColor Red
        Write-Host 'Then open a new terminal and run start.ps1 again.'
        exit 1
    }
}

Assert-Tool ffmpeg 'winget install Gyan.FFmpeg'

# In a source checkout, build first. A release download has sloop.exe and
# no source, so it runs as is.
if (Test-Path go.mod) {
    Assert-Tool go 'winget install GoLang.Go'
    Write-Host 'Building Sloop...'
    go build -o sloop.exe ./cmd/sloop
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
} elseif (-not (Test-Path sloop.exe)) {
    Write-Host 'sloop.exe is missing. Download Sloop again from the Releases page.' -ForegroundColor Red
    exit 1
}

# Object detection needs ONNX Runtime. Release packages have it next to
# sloop.exe; a source checkout downloads it into lib\ once, if wanted.
$skipFetch = Join-Path 'lib' 'skip-onnxruntime'
if (-not (Test-Path 'onnxruntime.dll') -and -not (Test-Path (Join-Path 'lib' 'onnxruntime.dll')) -and -not (Test-Path $skipFetch)) {
    $answer = Read-Host 'Object detection (people, cars, pets) needs ONNX Runtime, a 184 MB download, once. Download it now? [Y/n]'
    if ($answer -match '^[nN]') {
        New-Item -ItemType Directory -Force 'lib' | Out-Null
        New-Item -ItemType File -Force $skipFetch | Out-Null
        Write-Host "Skipped. Sloop runs without object detection. To add it later, run: .\sloop.exe fetch"
    } else {
        & .\sloop.exe fetch
        if ($LASTEXITCODE -ne 0) { Write-Host 'The download failed; Sloop starts without object detection.' -ForegroundColor Yellow }
    }
}

$config = 'sloop.yml'
$hasConfig = Test-Path $config
# A copy of sloop.example.yml still points at the example address.
$isExample = $hasConfig -and (Select-String -Path $config -SimpleMatch '192.168.1.50' -Quiet)

if ($Discover -or -not $hasConfig -or $isExample) {
    & .\sloop.exe discover -write $config -force
    if ($LASTEXITCODE -eq 3) {
        # The app has a login set. Pass it through environment variables so it
        # doesn't appear in the process list, and clear them afterwards.
        $env:SLOOP_CAMERA_USER = Read-Host 'IP Webcam username'
        $secret = Read-Host 'IP Webcam password' -AsSecureString
        $env:SLOOP_CAMERA_PASS = [System.Net.NetworkCredential]::new('', $secret).Password
        try {
            & .\sloop.exe discover -write $config -force
        } finally {
            Remove-Item Env:SLOOP_CAMERA_USER, Env:SLOOP_CAMERA_PASS -ErrorAction SilentlyContinue
        }
    }
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}

Write-Host 'Starting Sloop. Press Ctrl+C to stop.'
& .\sloop.exe -config $config
exit $LASTEXITCODE
