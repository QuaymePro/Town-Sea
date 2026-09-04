# scripts/db-create.ps1 — Create local development database
# Requires: PostgreSQL installed locally with superuser access.

param(
    [string]$DbName = "townandsea",
    [string]$DbUser = "postgres"
)

$ErrorActionPreference = "Stop"

Write-Host "Creating database '$DbName'..." -ForegroundColor Yellow

$existing = & createdb -U $DbUser $DbName 2>&1
if ($LASTEXITCODE -eq 0) {
    Write-Host "Database '$DbName' created successfully." -ForegroundColor Green
} else {
    Write-Host "Database may already exist: $existing" -ForegroundColor Yellow
}

Write-Host "`nRunning initial migration..." -ForegroundColor Yellow
$scriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$projectRoot = Split-Path -Parent $scriptDir
$migrationsPath = Join-Path $projectRoot "db\migrations"
$dbUrl = "postgres://$DbUser@localhost:5432/$DbName?sslmode=disable"

try {
    migrate -path $migrationsPath -database $dbUrl up
    Write-Host "Migrations applied successfully." -ForegroundColor Green
} catch {
    Write-Host "Migration failed: $_" -ForegroundColor Red
    exit 1
}
