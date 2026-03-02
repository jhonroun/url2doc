Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$root = Split-Path -Parent $PSScriptRoot
$venvPython = Join-Path $root "python\.venv\Scripts\python.exe"

if (-not (Test-Path $venvPython)) {
    throw "Python venv not found. Run scripts/bootstrap_render.ps1 first."
}

$hostAddr = if ($env:URL2DOC_RENDER_HOST) { $env:URL2DOC_RENDER_HOST } else { "127.0.0.1" }
$port = if ($env:URL2DOC_RENDER_PORT) { $env:URL2DOC_RENDER_PORT } else { "8000" }

Write-Host "Starting render service on $hostAddr:$port"
& $venvPython -m uvicorn render_service.app:app --app-dir (Join-Path $root "python") --host $hostAddr --port $port
