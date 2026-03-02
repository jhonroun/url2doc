Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$root = Split-Path -Parent $PSScriptRoot
$venvPython = Join-Path $root "python\.venv\Scripts\python.exe"
$pythonExe = if (Test-Path $venvPython) { $venvPython } else { "python" }

$hostAddr = if ($env:URL2DOC_RENDER_HOST) { $env:URL2DOC_RENDER_HOST } else { "127.0.0.1" }
$port = if ($env:URL2DOC_RENDER_PORT) { $env:URL2DOC_RENDER_PORT } else { "8010" }
$healthUrl = "http://$hostAddr`:$port/health"
$renderUrl = "http://$hostAddr`:$port/render"
$logOutPath = Join-Path $root ".smoke-render-camoufox.out.log"
$logErrPath = Join-Path $root ".smoke-render-camoufox.err.log"

Write-Host "Using python: $pythonExe"
Write-Host "Smoke server: $hostAddr`:$port"

$oldBackend = $env:URL2DOC_RENDER_BACKEND
$oldHeadless = $env:URL2DOC_BROWSER_HEADLESS
$oldPort = $env:URL2DOC_RENDER_PORT
$oldHost = $env:URL2DOC_RENDER_HOST

$env:URL2DOC_RENDER_BACKEND = "camoufox"
$env:URL2DOC_BROWSER_HEADLESS = "true"
$env:URL2DOC_RENDER_HOST = $hostAddr
$env:URL2DOC_RENDER_PORT = $port

$process = $null
try {
    if (Test-Path $logOutPath) {
        Remove-Item $logOutPath -Force
    }
    if (Test-Path $logErrPath) {
        Remove-Item $logErrPath -Force
    }

    $args = @(
        "-m", "uvicorn",
        "render_service.app:app",
        "--app-dir", (Join-Path $root "python"),
        "--host", $hostAddr,
        "--port", $port
    )
    $process = Start-Process -FilePath $pythonExe -ArgumentList $args -PassThru -NoNewWindow -RedirectStandardOutput $logOutPath -RedirectStandardError $logErrPath

    $health = $null
    $deadline = (Get-Date).AddSeconds(45)
    while ((Get-Date) -lt $deadline) {
        try {
            $health = Invoke-RestMethod -Uri $healthUrl -Method Get -TimeoutSec 3
            break
        } catch {
            Start-Sleep -Milliseconds 500
        }
    }
    if ($null -eq $health) {
        throw "Render service did not become healthy in time. See $logOutPath and $logErrPath"
    }

    if ($health.status -ne "ok") {
        throw "Health status is not ok: $($health | ConvertTo-Json -Compress)"
    }
    if ($health.backend -eq "httpx") {
        throw "Smoke expected browser backend, got httpx: $($health | ConvertTo-Json -Compress)"
    }

    $body = @{
        url = "https://example.com"
        wait_ms = 250
        scroll = $false
    } | ConvertTo-Json

    $response = Invoke-RestMethod -Uri $renderUrl -Method Post -ContentType "application/json" -Body $body -TimeoutSec 120

    if (-not $response.html) {
        throw "Render response html is empty"
    }
    if (-not $response.final_url) {
        throw "Render response final_url is empty"
    }
    if ($response.request_url -ne "https://example.com") {
        throw "Render response request_url mismatch: $($response.request_url)"
    }

    Write-Host "Camoufox smoke passed. backend=$($health.backend) status=$($response.status) final=$($response.final_url)"
} finally {
    if ($null -ne $process -and -not $process.HasExited) {
        Stop-Process -Id $process.Id -Force
    }
    $env:URL2DOC_RENDER_BACKEND = $oldBackend
    $env:URL2DOC_BROWSER_HEADLESS = $oldHeadless
    $env:URL2DOC_RENDER_PORT = $oldPort
    $env:URL2DOC_RENDER_HOST = $oldHost
}
