# Town&Sea (REEDS)

Greenfield rebuild of the Town & Sea luxury real-estate platform for the Monaco market.

## Live Demo

**Status: BLOCKED on hosting** — see [`docs/DEPLOYMENT-BLOCKER.md`](docs/DEPLOYMENT-BLOCKER.md).
Render's free tier now requires credit-card verification, and no accepted
card is available; all other no-card PaaS options require cards or have
closed their free tiers. **The software is deploy-ready** — the code is
not the blocker.

| Path | Status | How |
|---|---|---|
| Render + Neon (as planned) | ⛔ blocked on card verification | `docs/DEPLOYMENT.md` — resume as written once a virtual card is available |
| Any Linux VM (self-hosted) | ✅ **ready now** | `deploy/setup.sh` — walkthrough in [`deploy/README.md`](deploy/README.md) |
| Live demo on a call (temporary URL) | ✅ ready now | Cloudflare Tunnel quick tunnel — steps in `docs/DEPLOYMENT-BLOCKER.md` §3.3 |

**Demo credentials** (from the seed script, once any deployment runs):

| Role | Email | Password |
|---|---|---|
| Admin | `admin@townsea.com` | `townandseaAD` |
| Client | `client@townsea.com` | `client123` |

Known constraints regardless of host: outbound email reaches only the
Resend account owner's address (Resend free-tier restriction); media must
live in a public-read bucket (see `docs/DEPLOYMENT.md` §11).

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
