param(
    [string] $Version = "latest",
    [string] $InstallDir = "$env:LOCALAPPDATA\Programs\Grace"
)

$ErrorActionPreference = "Stop"
$Repo = "kavishshahh/grace-git"
$BinName = "grace.exe"

if (-not (Get-Command Expand-Archive -ErrorAction SilentlyContinue)) {
    throw "Expand-Archive is required but was not found."
}

$arch = switch ($env:PROCESSOR_ARCHITECTURE) {
    "AMD64" { "amd64" }
    "ARM64" { "arm64" }
    default { throw "Unsupported architecture: $env:PROCESSOR_ARCHITECTURE" }
}

if ($Version -eq "latest") {
    $release = Invoke-RestMethod "https://api.github.com/repos/$Repo/releases/latest"
    $tag = $release.tag_name
} else {
    $tag = $Version
}

if (-not $tag) {
    throw "Could not determine latest Grace release."
}

$plainVersion = $tag.TrimStart("v")
$asset = "grace_${plainVersion}_windows_${arch}.zip"
$url = "https://github.com/$Repo/releases/download/$tag/$asset"
$tmp = Join-Path ([System.IO.Path]::GetTempPath()) ("grace-install-" + [System.Guid]::NewGuid())

New-Item -ItemType Directory -Path $tmp | Out-Null
New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null

try {
    $zip = Join-Path $tmp $asset
    Write-Host "Downloading $asset..."
    Invoke-WebRequest -Uri $url -OutFile $zip
    Expand-Archive -Path $zip -DestinationPath $tmp -Force
    Copy-Item -Path (Join-Path $tmp $BinName) -Destination (Join-Path $InstallDir $BinName) -Force

    $userPath = [Environment]::GetEnvironmentVariable("Path", "User")
    $pathParts = @($userPath -split ";") | Where-Object { $_ }
    if ($pathParts -notcontains $InstallDir) {
        $newPath = (@($pathParts) + $InstallDir) -join ";"
        [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
        $env:Path = "$env:Path;$InstallDir"
        Write-Host "Added $InstallDir to your user PATH. Open a new terminal to use it everywhere."
    }

    Write-Host "Grace installed at $(Join-Path $InstallDir $BinName)"
} finally {
    Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
}
