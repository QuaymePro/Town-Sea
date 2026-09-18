# Town&Sea (REEDS)

Greenfield rebuild of the Town & Sea luxury real-estate platform for the Monaco market.

## Live Demo

**URLs:** _awaiting deploy — see `docs/DEPLOYMENT.md`; update here once live._

- Frontend: `https://townandsea-web.onrender.com`
- Backend API: `https://townandsea-api.onrender.com` (health: `/healthz`)

**Demo credentials** (from the seed script):

| Role | Email | Password |
|---|---|---|
| Admin | `admin@townsea.com` | `townandseaAD` |
| Client | `client@townsea.com` | `client123` |

Free-tier notes: the first request after ~15 min idle wakes the server
(~50s — this looks like a hang, just wait); outbound email is limited to
the Resend account owner's address (Resend free-tier restriction). Full
deploy procedure, env var reference, redeploy/rollback, known limitations
and troubleshooting: **[`docs/DEPLOYMENT.md`](docs/DEPLOYMENT.md)**.

## Architecture

- **Backend**: Go + Echo
- **Frontend**: Astro + TypeScript + Tailwind CSS
- **Database**: PostgreSQL + sqlc
- **Migrations**: golang-migrate
- **CI**: GitHub Actions

See `REEDS-md-stack/` for full architecture documentation.

## Quick Start

```bash
# 1. Install dependencies
make setup

# 2. Configure environment
cp .env.example .env
# Edit .env with your local settings

# 3. Create database
createdb townandsea

# 4. Run migrations
make db-migrate

# 5. Generate sqlc code
make sqlc-generate

# 6. Start development
make dev-backend   # Terminal 1
make dev-frontend  # Terminal 2
```

## Project Structure

```
├── .ai/                          # AI agent execution infrastructure
├── .github/workflows/            # CI configuration
├── cmd/server/                   # Application entry point
├── db/
│   ├── migrations/               # Versioned SQL migrations (golang-migrate)
│   └── queries/                  # SQL queries (sqlc source)
├── frontend/                     # Astro + TypeScript + Tailwind
│   └── src/
├── internal/
│   ├── config/                   # Configuration loading
│   ├── db/                       # sqlc-generated database access
│   ├── health/                   # Health check handlers
│   └── server/                   # Echo HTTP server
├── REEDS-md-stack/               # Architecture documentation
├── docs/                         # Project documentation
├── scripts/                      # Utility scripts
├── .env.example                  # Environment template
├── .gitignore
├── .golangci.yml                 # Go linter configuration
├── go.mod                        # Go module definition
├── Makefile                      # Project command runner
├── sqlc.yaml                     # sqlc configuration
└── README.md
```

## Commands

```bash
make help           # Show all available commands
make setup          # Install all dependencies
make build          # Build everything
make test           # Run all tests
make lint           # Run all linters
make check          # Run full verification suite
make db-migrate     # Run pending migrations
make sqlc-generate  # Generate sqlc Go code
```

## Documentation

Architecture and product specification live in `REEDS-md-stack/`:

- `Project.md` — Product specification
- `ARCHITECTURE.md` — System architecture
- `AGENTS.md` — AI agent contract
- `docs/architecture/` — Detailed architecture docs
