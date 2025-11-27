# Script de demo en PowerShell

Write-Host "=====================================" -ForegroundColor Cyan
Write-Host "  Batch DAG Engine - Demo" -ForegroundColor Cyan
Write-Host "=====================================" -ForegroundColor Cyan
Write-Host ""

$ErrorActionPreference = "Stop"

# Verificar que los binarios existen
if (-not (Test-Path ".\bin\client.exe")) {
    Write-Host "✗ Error: Binaries not found. Run 'make build' first." -ForegroundColor Red
    exit 1
}

Write-Host "[Demo 1] Submitting WordCount job..." -ForegroundColor Yellow
Write-Host ""

$output = & .\bin\client.exe submit examples\wordcount.json
Write-Host $output

# Extraer Job ID
if ($output -match "Job ID: ([a-f0-9-]+)") {
    $jobId = $matches[1]
    Write-Host ""
    Write-Host "Job ID: $jobId" -ForegroundColor Cyan
    
    # Esperar un momento
    Start-Sleep -Seconds 3
    
    Write-Host ""
    Write-Host "[Demo 2] Checking job status..." -ForegroundColor Yellow
    & .\bin\client.exe status $jobId
    
    Write-Host ""
    Write-Host "[Demo 3] Listing workers..." -ForegroundColor Yellow
    & .\bin\client.exe workers
    
    Write-Host ""
    Write-Host "[Demo 4] System metrics..." -ForegroundColor Yellow
    & .\bin\client.exe metrics
    
    Write-Host ""
    Write-Host "=====================================" -ForegroundColor Green
    Write-Host "  Demo completed!" -ForegroundColor Green
    Write-Host "=====================================" -ForegroundColor Green
} else {
    Write-Host "✗ Failed to submit job" -ForegroundColor Red
    exit 1
}
