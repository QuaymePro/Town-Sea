# scripts/setup.ps1 — Windows PowerShell setup script
# Alternative to Makefile targets for Windows-native development.

param(
    [switch]$SkipFrontend
)

$ErrorActionPreference = "Stop"
$ProjectRoot = Split-Path -Parent $PSScriptRoot | Split-Path -Parent

Write-Host "=== Town&Sea Setup ===" -ForegroundColor Cyan

# Go dependencies
Write-Host "`nInstalling Go dependencies..." -ForegroundColor Yellow
Push-Location $ProjectRoot
try {
    go mod download
    Write-Host "Go dependencies installed." -ForegroundColor Green
} finally {
    Pop-Location
}

# Frontend dependencies
if (-not $SkipFrontend) {
    Write-Host "`nInstalling frontend dependencies..." -ForegroundColor Yellow
    Push-Location "$ProjectRoot\frontend"
    try {
        npm install
        Write-Host "Frontend dependencies installed." -ForegroundColor Green
    } finally {
        Pop-Location
    }
}

# Verify .env
if (-not (Test-Path "$ProjectRoot\.env")) {
    Write-Host "`n.env file not found. Copying from .env.example..." -ForegroundColor Yellow
    Copy-Item "$ProjectRoot\.env.example" "$ProjectRoot\.env"
    Write-Host "Please edit .env with your local settings." -ForegroundColor Yellow
}

Write-Host "`n=== Setup Complete ===" -ForegroundColor Cyan
Write-Host "`nNext steps:"
Write-Host "  1. Edit .env with your PostgreSQL credentials"
Write-Host "  2. createdb townandsea"
Write-Host "  3. .\scripts\db-migrate.ps1 up"
Write-Host "  4. .\scripts\dev.ps1"
