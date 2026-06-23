param(
    [string] $InstallDir = "$env:LOCALAPPDATA\Programs\Grace"
)

$ErrorActionPreference = "Stop"
$BinName = "grace.exe"
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$Source = Join-Path $ScriptDir $BinName

if (-not (Test-Path $Source)) {
    throw "Could not find $BinName next to this installer. Extract the release zip first, then run this script from the extracted folder."
}

New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
Copy-Item -Path $Source -Destination (Join-Path $InstallDir $BinName) -Force

$userPath = [Environment]::GetEnvironmentVariable("Path", "User")
$pathParts = @($userPath -split ";") | Where-Object { $_ }
if ($pathParts -notcontains $InstallDir) {
    $newPath = (@($pathParts) + $InstallDir) -join ";"
    [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
    $env:Path = "$env:Path;$InstallDir"
    Write-Host "Added $InstallDir to your user PATH. Open a new terminal to use Grace everywhere."
}

Write-Host "Grace installed at $(Join-Path $InstallDir $BinName)"
Write-Host "Try: grace inspect"
