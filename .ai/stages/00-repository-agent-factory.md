# Stage-00: Repository & Agent Factory

**Objective:** Establish a complete, verified, buildable repository foundation so that all subsequent stages have a valid starting point.

**Exit condition:** All sections A–J are marked `complete` in `.ai/stage-00-progress.md`, each with a verified commit.

---

## A. Repository Foundation

| Criterion | Done looks like |
|---|---|
| Canonical project root | A single top-level directory containing the project. No accidental nested repositories. `git status` at root shows clean state (or staged changes only). |
| Intentional directory structure | Top-level directories exist for `backend/`, `frontend/`, `migrations/`, `.ai/`, `.github/`, and a `sqlc.yaml` at root. No empty placeholder directories without purpose. |
| No accidental nested git | `.git/` exists only at the project root. No subdirectories contain their own `.git/`. Verified with `find . -name .git -type d` returning only root. |
| README | A `README.md` at root with project name, brief description, and local development prerequisites. |
| .gitignore | Covers Go build artifacts (`/backend/bin/`, `*.exe`), Node (`node_modules/`, `.astro/`), environment files (`.env.local`), editor files, OS files, and `sqlc.yaml`-generated output if any. |

---

## B. Go Backend

| Criterion | Done looks like |
|---|---|
| Valid Go module | `go.mod` at `backend/` with module path (e.g., `github.com/<org>/reeds-backend`), Go version, and Echo dependency. `go mod tidy` exits 0 with no missing dependencies. |
| Echo application | `backend/main.go` (or equivalent entry package) creates an Echo instance, registers a health-check route (`GET /health` returning 200), and compiles successfully. |
| Entry point | `go run ./backend/` starts the server and responds to `/health`. Can be verified with `curl` or a test. |
| Config boundary | A `backend/internal/config/` (or similar) package that reads configuration from environment variables. No hardcoded values for host, port, or database URL. |
| Testable packages | At least one test file exists (e.g., `backend/internal/config/config_test.go`) that runs with `go test ./backend/...` and passes. |
| Baseline build | `go build ./backend/` exits 0. `go vet ./backend/` exits 0. |

---

## C. Astro Frontend

| Criterion | Done looks like |
|---|---|
| Astro project | `frontend/` contains a valid Astro project (`astro.config.mjs`, `package.json`, `src/` directory). `npm install` (or `pnpm install`) completes without errors. |
| Strict TypeScript | `frontend/tsconfig.json` extends Astro's strict configuration (`extends: "astro/tsconfigs/strict"` or equivalent). |
| Tailwind CSS | `frontend/tailwind.config.mjs` (or `.ts`) exists. A base layout or component uses Tailwind utility classes. `npx tailwindcss --help` or equivalent confirms the plugin is installed. |
| Deterministic deps | `package-lock.json` (npm) or `pnpm-lock.yaml` (pnpm) is committed. Lock file is present and `.gitignore` does not exclude it. |
| Dev workflow | `npm run dev` (or `pnpm dev`) starts the dev server. |
| Build workflow | `npm run build` (or `pnpm build`) exits 0 and produces output in `dist/`. |

---

## D. PostgreSQL

| Criterion | Done looks like |
|---|---|
| Reproducible local workflow | A documented command (in README or Makefile) to create a local PostgreSQL database for the project. E.g., `createdb reeds_dev`. |
| Env configuration | Database connection string is configured via environment variable (e.g., `DATABASE_URL`). No hardcoded credentials. A `.env.example` or `.env.sample` documents required variables. |
| Init workflow | After creating the database, running the migration tool (golang-migrate) applies all migrations and produces a valid schema. |
| Schema ownership | SQL files in `migrations/` are the single source of truth for the database schema. No ad-hoc SQL applied outside the migration system. |

---

## E. Migration Foundation

| Criterion | Done looks like |
|---|---|
| golang-migrate installed | `migrate` binary is available (installed locally, or via a Makefile target). Version is documented. |
| Migration directory | A `migrations/` directory at project root (or `backend/migrations/`) contains `.up.sql` and `.down.sql` files. |
| Versioning | Migrations follow golang-migrate's versioned naming convention: `000001_name.up.sql`, `000001_name.down.sql`. |
| UP/DOWN | Every migration file has a corresponding up and down file. The down migration is a valid rollback of the up migration. |
| Reproducible commands | A Makefile target or documented command applies migrations: `migrate -path migrations -database "$DATABASE_URL" up`. A corresponding `down` command exists. `migrate validate` passes. |

---

## F. sqlc Foundation

| Criterion | Done looks like |
|---|---|
| sqlc configuration | `sqlc.yaml` at project root (or `backend/sqlc.yaml`) with correct engine (`postgresql`), emit settings, and path configuration. |
| Schema source | A `schema.sql` (or set of `.sql` files) referenced by `sqlc.yaml` that defines the database schema. For Stage-00, this can be a minimal table or an empty schema placeholder. |
| Query source | A `query.sql` (or set of `.sql` files in a `query/` directory) referenced by `sqlc.yaml`. Can contain placeholder queries for Stage-00. |
| Generated output | `sqlc generate` runs successfully and produces Go files in the configured output directory. |
| Reproducible generation | `sqlc generate` is idempotent — running it twice produces identical output (verified by checking file hashes or `git diff` showing no changes). |

---

## G. Configuration Foundation

| Criterion | Done looks like |
|---|---|
| Source-controlled config | `.env.example` (or `.env.sample`) is committed and documents all required environment variables with placeholder values. |
| Local env files | `.env.local` (and variants like `.env.development.local`) are in `.gitignore` and never committed. |
| Secrets excluded | `.gitignore` covers `.env`, `.env.*`, `*.local`, and any other patterns that could contain credentials. Verified: `git status` shows no env files tracked. |
| No committed credentials | A search for common credential patterns (passwords, API keys, connection strings with real values) in tracked files returns no hits. |

---

## H. Testing Foundation

| Criterion | Done looks like |
|---|---|
| Backend tests | `go test ./backend/...` exits 0 with at least one passing test. |
| Frontend checks | `npm run build` (or `pnpm build`) succeeds, confirming TypeScript compiles without errors. |
| Integration readiness | The migration system can create a fresh database and apply all migrations without error. This is the integration baseline. |
| Database tests | At least one test or script exists that connects to the database and runs a query (even `SELECT 1`). Confirms the connection works. |
| Static analysis | `go vet ./backend/...` passes. `golangci-lint run` (if configured) passes or is documented as a future addition. |
| Builds | Both `go build ./backend/` and `npm run build` (frontend) exit 0 without errors. |

---

## I. GitHub Actions CI

| Criterion | Done looks like |
|---|---|
| Workflow file | `.github/workflows/ci.yml` (or equivalent) exists and is syntactically valid. |
| Formatting check | CI runs `gofmt -l` (or `goimports`) on backend Go files and fails if any file is not formatted. |
| Lint | CI runs `go vet ./backend/...`. |
| TypeScript checks | CI runs `astro check` (or `tsc --noEmit`) on the frontend. |
| Backend tests | CI runs `go test ./backend/...`. |
| Frontend checks | CI runs `npm run build` (or `pnpm build`) for the frontend. |
| sqlc consistency | CI runs `sqlc generate` and verifies no diff (generated code is committed and up-to-date). |
| Builds | Both backend and frontend builds succeed in CI. |
| No secrets required | CI runs without requiring any repository secrets for Stage-00 scope. |

---

## J. AI Execution Foundation

| Criterion | Done looks like |
|---|---|
| .ai/ directory coherent | The `.ai/` directory contains at minimum: `AGENT_CONTRACT.md`, `ORCHESTRATION.md`, `stages/00-repository-agent-factory.md`, and `stage-00-progress.md`. |
| Authority identifiable | An agent reading `AGENT_CONTRACT.md` can determine: what the project is, what technology is locked, what is prohibited, and what its authority covers. |
| Stage identifiable | An agent reading `stages/00-repository-agent-factory.md` can determine: what acceptance criteria must be met, and what "done" looks like for each criterion. |
| Scope identifiable | The contract clearly states that Stage-00 is the scope boundary. No ambiguity about what is and is not in scope. |
| Verification path | Each criterion has a concrete, runnable verification command or check. An agent can verify "done" without guessing. |
| Stop conditions | The contract defines when an agent must stop (genuine blockers, scope violation, ambiguity). |
| Reporting path | The orchestration doc defines how to report completion, including commit discipline and progress tracking. |
| Progress file | `.ai/stage-00-progress.md` exists and tracks status of sections A–J with commit references. |
