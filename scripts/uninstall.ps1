$ErrorActionPreference = "Stop"

$BinName = "vi-mongo.exe"

function Confirm-Action($Prompt) {
    $answer = Read-Host "$Prompt [y/N]"
    return $answer -match '^(y|yes)$'
}

$Cmd = Get-Command $BinName -ErrorAction SilentlyContinue
$BinPath = if ($Cmd) { $Cmd.Source } else { $null }

# Resolve actual paths from the binary so user config overrides (log path,
# install dir) are respected. Binary is removed last.
$ConfigDir = $null
$LogFile = $null
if ($BinPath) {
    $pathsOut = & $BinPath --paths 2>$null
    $configLine = $pathsOut | Where-Object { $_ -match '^Config:\s*(.+)$' }
    if ($configLine -match '^Config:\s*(.+)$') {
        $ConfigDir = Split-Path -Parent $Matches[1].Trim()
    }
    $logLine = $pathsOut | Where-Object { $_ -match '^Log:\s*(.+)$' }
    if ($logLine -match '^Log:\s*(.+)$') {
        $LogFile = $Matches[1].Trim()
    }
}

# Fall back to OS-aware defaults when the binary is not available.
if (-not $ConfigDir) { $ConfigDir = "$env:LOCALAPPDATA\vi-mongo" }
if (-not $LogFile) { $LogFile = Join-Path ([System.IO.Path]::GetTempPath()) "vi-mongo.log" }

Write-Host "Vi-Mongo uninstall"
Write-Host ""

if (Test-Path $ConfigDir -PathType Container) {
    if (Confirm-Action "Remove config directory ${ConfigDir}?") {
        Remove-Item -Recurse -Force $ConfigDir
        Write-Host "  removed $ConfigDir"
    }
}

if (Test-Path $LogFile -PathType Leaf) {
    if (Confirm-Action "Remove log file ${LogFile}?") {
        Remove-Item -Force $LogFile
        Write-Host "  removed $LogFile"
    }
}

if ($BinPath) {
    if (Confirm-Action "Remove binary at ${BinPath}?") {
        Remove-Item -Force $BinPath
        Write-Host "  removed $BinPath"

        $BinDir = Split-Path -Parent $BinPath
        $UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
        $allEntries = @($UserPath -split ';' | Where-Object { $_ })
        $entries = @($allEntries | Where-Object { $_ -ne $BinDir })
        if ($entries.Count -lt $allEntries.Count) {
            if (Confirm-Action "Remove ${BinDir} from your PATH?") {
                [Environment]::SetEnvironmentVariable("Path", ($entries -join ';'), "User")
                Write-Host "  removed $BinDir from PATH"
            }
        }
    }
} else {
    Write-Host "Binary not found on PATH (skipping)."
}

Write-Host ""
Write-Host "Done."
