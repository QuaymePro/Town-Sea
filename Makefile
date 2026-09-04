.PHONY: help setup dev build test lint fmt check clean db-migrate db-migrate-down db-studio sqlc generate

# Default target
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

# ─── Setup ───────────────────────────────────────────────────────

setup: ## Install all dependencies
	go mod download
	cd frontend && npm install
	@echo "Setup complete. Copy .env.example to .env and configure."

# ─── Development ─────────────────────────────────────────────────

dev: ## Start backend and frontend dev servers (run in separate terminals)
	@echo "Run 'make dev-backend' and 'make dev-frontend' in separate terminals"

dev-backend: ## Start backend dev server
	go run ./cmd/server

dev-frontend: ## Start frontend dev server
	cd frontend && npm run dev

# ─── Build ───────────────────────────────────────────────────────

build: build-backend build-frontend ## Build everything

build-backend: ## Build backend binary
	go build -o bin/server.exe ./cmd/server

build-frontend: ## Build frontend for production
	cd frontend && npm run build

# ─── Test ────────────────────────────────────────────────────────

test: test-backend test-frontend ## Run all tests

test-backend: ## Run backend tests
	go test ./...

test-backend-integration: ## Run backend integration tests (requires PostgreSQL)
	go test -tags=integration ./...

test-frontend: ## Run frontend checks
	cd frontend && npm run check

# ─── Lint & Format ──────────────────────────────────────────────

lint: lint-backend lint-frontend ## Run all linters

lint-backend: ## Run Go linters
	golangci-lint run ./...

lint-frontend: ## Run frontend linters
	cd frontend && npm run lint

fmt: fmt-backend fmt-frontend ## Format all code

fmt-backend: ## Format Go code
	gofmt -s -w .
	goimports -w .

fmt-frontend: ## Format frontend code
	cd frontend && npm run format

# ─── Check (CI-relevant commands) ───────────────────────────────

check: check-backend check-frontend ## Run all verification checks

check-backend: ## Backend: fmt check, vet, test, build
	test -z "$$(gofmt -l .)" || (echo "gofmt check failed" && exit 1)
	go vet ./...
	go test ./...
	go build ./cmd/server

check-frontend: ## Frontend: check, lint, build
	cd frontend && npm run check
	cd frontend && npm run lint
	cd frontend && npm run build

# ─── Database ────────────────────────────────────────────────────

DB_URL ?= postgres://postgres@localhost:5432/townandsea?sslmode=disable

db-create: ## Create the development database
	createdb townandsea || echo "Database may already exist"

db-migrate: ## Run pending migrations up
	migrate -path db/migrations -database "$(DB_URL)" up

db-migrate-down: ## Roll back last migration
	migrate -path db/migrations -database "$(DB_URL)" down 1

db-migrate-new: ## Create new migration (usage: make db-migrate-new name=add_properties)
	@if [ -z "$(name)" ] then echo "Usage: make db-migrate-new name=migration_name"; exit 1; fi
	migrate create -ext sql -dir db/migrations -seq $(name)

db-studio: ## Open pgAdmin (if installed)
	@echo "pgAdmin available at: C:/Program Files/PostgreSQL/18/pgAdmin 4/bin/pgAdmin4.exe"

# ─── Code Generation ────────────────────────────────────────────

generate: sqlc-generate ## Run all code generators

sqlc-generate: ## Generate sqlc Go code from SQL
	sqlc generate

sqlc-verify: ## Verify generated sqlc code is up to date
	sqlc generate && git diff --exit-code -- internal/db/
	@echo "sqlc generated code is up to date"

# ─── Clean ───────────────────────────────────────────────────────

clean: ## Remove build artifacts
	rm -rf bin/
	rm -rf frontend/dist/
	rm -rf frontend/.astro/
