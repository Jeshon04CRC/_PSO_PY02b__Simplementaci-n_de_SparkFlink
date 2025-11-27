# Script para compilar el proyecto

Write-Host "=====================================" -ForegroundColor Cyan
Write-Host "  Building Batch DAG Engine" -ForegroundColor Cyan
Write-Host "=====================================" -ForegroundColor Cyan
Write-Host ""

# Crear directorio bin si no existe
if (-not (Test-Path "bin")) {
    New-Item -ItemType Directory -Path "bin" | Out-Null
}

# Descargar dependencias
Write-Host "[1/4] Downloading dependencies..." -ForegroundColor Yellow
go mod download
go mod tidy

Write-Host "[2/4] Building master..." -ForegroundColor Yellow
go build -o bin/master.exe ./cmd/master
if ($LASTEXITCODE -ne 0) {
    Write-Host "X Master build failed" -ForegroundColor Red
    exit 1
}

Write-Host "[3/4] Building worker..." -ForegroundColor Yellow
go build -o bin/worker.exe ./cmd/worker
if ($LASTEXITCODE -ne 0) {
    Write-Host "X Worker build failed" -ForegroundColor Red
    exit 1
}

Write-Host "[4/4] Building client..." -ForegroundColor Yellow
go build -o bin/client.exe ./cmd/client
if ($LASTEXITCODE -ne 0) {
    Write-Host "X Client build failed" -ForegroundColor Red
    exit 1
}

Write-Host ""
Write-Host "Build successful!" -ForegroundColor Green
Write-Host "Binaries created in bin/ folder" -ForegroundColor Cyan
Write-Host ""
