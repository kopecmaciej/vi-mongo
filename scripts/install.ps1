$ErrorActionPreference = "Stop"

$Repo = "kopecmaciej/vi-mongo"
$BinName = "vi-mongo.exe"

function Get-Arch {
    switch ($env:PROCESSOR_ARCHITECTURE) {
        "AMD64" { return "x86_64" }
        "ARM64" { return "arm64" }
        default { throw "unsupported arch: $env:PROCESSOR_ARCHITECTURE" }
    }
}

$Arch = Get-Arch

$Version = $env:VI_MONGO_VERSION
if (-not $Version) {
    Write-Host "fetching latest release tag..."
    $Version = (Invoke-RestMethod -Uri "https://api.github.com/repos/$Repo/releases/latest").tag_name
    if (-not $Version) { throw "could not determine latest version" }
}

$Asset = "vi-mongo_Windows_$Arch.zip"
$Url = "https://github.com/$Repo/releases/download/$Version/$Asset"

$Dest = if ($env:VI_MONGO_INSTALL_DIR) { $env:VI_MONGO_INSTALL_DIR } else { "$env:LOCALAPPDATA\vi-mongo" }
New-Item -ItemType Directory -Force -Path $Dest | Out-Null

$Tmp = (New-Item -ItemType Directory -Path (Join-Path ([System.IO.Path]::GetTempPath()) ([System.Guid]::NewGuid()))).FullName
try {
    $ZipPath = Join-Path $Tmp $Asset
    Write-Host "downloading $Asset ($Version)..."
    Invoke-WebRequest -Uri $Url -OutFile $ZipPath

    Write-Host "installing to $Dest..."
    Expand-Archive -Path $ZipPath -DestinationPath $Dest -Force
} finally {
    Remove-Item -Recurse -Force $Tmp
}

$UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
if (";$UserPath;" -notlike "*;$Dest;*") {
    [Environment]::SetEnvironmentVariable("Path", "$UserPath;$Dest", "User")
    Write-Host "added $Dest to your PATH (restart your terminal to pick it up)"
}

Write-Host ""
Write-Host "installed: $Dest\$BinName ($Version)"
