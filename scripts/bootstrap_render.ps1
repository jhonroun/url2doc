Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$root = Split-Path -Parent $PSScriptRoot
$venvPath = Join-Path $root "python\.venv"
$requirements = Join-Path $root "python\render_service\requirements.txt"

if (-not (Test-Path $venvPath)) {
    Write-Host "Creating virtual environment at $venvPath"
    python -m venv $venvPath
}

$pythonExe = Join-Path $venvPath "Scripts\python.exe"

Write-Host "Installing dependencies from $requirements"
& $pythonExe -m pip install --upgrade pip
& $pythonExe -m pip install -r $requirements

if ($env:URL2DOC_INSTALL_PLAYWRIGHT_BROWSER -ne "0") {
    Write-Host "Installing Playwright Firefox browser (set URL2DOC_INSTALL_PLAYWRIGHT_BROWSER=0 to skip)"
    & $pythonExe -m playwright install firefox
}

Write-Host "Render service environment is ready."
