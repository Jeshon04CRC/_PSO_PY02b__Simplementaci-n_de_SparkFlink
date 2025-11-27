# Script para iniciar cluster local en PowerShell

Write-Host "=====================================" -ForegroundColor Cyan
Write-Host "  Batch DAG Engine - Local Cluster" -ForegroundColor Cyan
Write-Host "=====================================" -ForegroundColor Cyan
Write-Host ""

# Crear directorios necesarios
New-Item -ItemType Directory -Force -Path "tmp\results" | Out-Null
New-Item -ItemType Directory -Force -Path "tmp\spill" | Out-Null

# Iniciar Master
Write-Host "[1/4] Starting Master..." -ForegroundColor Yellow
Start-Process -FilePath ".\bin\master.exe" -ArgumentList "--port 8000" -NoNewWindow
Start-Sleep -Seconds 2

# Iniciar Workers
Write-Host "[2/4] Starting Worker 1..." -ForegroundColor Yellow
Start-Process -FilePath ".\bin\worker.exe" -ArgumentList "--id worker-1 --master http://localhost:8000 --port 8001 --pool 4" -NoNewWindow
Start-Sleep -Seconds 1

Write-Host "[3/4] Starting Worker 2..." -ForegroundColor Yellow
Start-Process -FilePath ".\bin\worker.exe" -ArgumentList "--id worker-2 --master http://localhost:8000 --port 8002 --pool 4" -NoNewWindow
Start-Sleep -Seconds 1

Write-Host "[4/4] Starting Worker 3..." -ForegroundColor Yellow
Start-Process -FilePath ".\bin\worker.exe" -ArgumentList "--id worker-3 --master http://localhost:8000 --port 8003 --pool 4" -NoNewWindow
Start-Sleep -Seconds 2

Write-Host ""
Write-Host "✓ Cluster started successfully!" -ForegroundColor Green
Write-Host ""
Write-Host "Services:" -ForegroundColor Cyan
Write-Host "  Master:   http://localhost:8000" -ForegroundColor White
Write-Host "  Worker 1: http://localhost:8001" -ForegroundColor White
Write-Host "  Worker 2: http://localhost:8002" -ForegroundColor White
Write-Host "  Worker 3: http://localhost:8003" -ForegroundColor White
Write-Host ""
Write-Host "Try:" -ForegroundColor Cyan
Write-Host "  .\bin\client.exe submit examples\wordcount.json" -ForegroundColor White
Write-Host "  .\bin\client.exe workers" -ForegroundColor White
Write-Host ""
Write-Host "Press Ctrl+C to stop..." -ForegroundColor Yellow

# Esperar
try {
    while ($true) {
        Start-Sleep -Seconds 1
    }
} finally {
    Write-Host "`nShutting down cluster..." -ForegroundColor Yellow
    Get-Process -Name "master","worker" -ErrorAction SilentlyContinue | Stop-Process -Force
    Write-Host "✓ Cluster stopped" -ForegroundColor Green
}
