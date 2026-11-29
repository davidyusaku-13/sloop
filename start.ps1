<#
.SYNOPSIS
Builds Sloop and starts it. The first time, it finds your phone camera and
writes sloop.yml.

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

$install = @{ go = 'winget install GoLang.Go'; ffmpeg = 'winget install Gyan.FFmpeg' }
foreach ($tool in $install.Keys) {
    if (-not (Get-Command $tool -ErrorAction SilentlyContinue)) {
        Write-Host "$tool is not installed. Install it with: $($install[$tool])" -ForegroundColor Red
        Write-Host 'Then open a new terminal and run start.ps1 again.'
        exit 1
    }
}

Write-Host 'Building Sloop...'
go build -o sloop.exe ./cmd/sloop
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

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
