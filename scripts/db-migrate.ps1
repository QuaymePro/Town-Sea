# scripts/db-migrate.ps1 — Database migration helper
# Usage: .\scripts\db-migrate.ps1 up
#        .\scripts\db-migrate.ps1 down
#        .\scripts\db-migrate.ps1 version

param(
    [Parameter(Position=0)]
    [ValidateSet("up", "down", "version", "force")]
    [string]$Action = "version",

    [Parameter(Position=1)]
    [int]$Steps = 1,

    [string]$DatabaseUrl = "postgres://postgres@localhost:5432/townandsea?sslmode=disable"
)

$MigrationsPath = Join-Path (Split-Path -Parent $PSScriptRoot) "db\migrations"

switch ($Action) {
    "up" {
        Write-Host "Running migrations up..." -ForegroundColor Yellow
        migrate -path $MigrationsPath -database $DatabaseUrl up
    }
    "down" {
        Write-Host "Rolling back $Steps migration(s)..." -ForegroundColor Yellow
        migrate -path $MigrationsPath -database $DatabaseUrl down $Steps
    }
    "version" {
        migrate -path $MigrationsPath -database $DatabaseUrl version
    }
    "force" {
        Write-Host "Forcing version to $Steps..." -ForegroundColor Red
        migrate -path $MigrationsPath -database $DatabaseUrl force $Steps
    }
}
