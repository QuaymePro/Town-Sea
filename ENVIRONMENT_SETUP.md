# Environment Setup — Town&Sea

Local development configuration. Created during the Stage-10 hotfix
(the Resend note below was previously undocumented tribal knowledge).

## Node.js version

CI and local both use **Node 24** (`NODE_VERSION: "24"` in
`.github/workflows/ci.yml`). The `frontend/package.json` engines
field is `>=20.0.0` (accepts 24). There is no `.nvmrc` or
`.node-version` file — if you use nvm, run `nvm use 24` to stay
aligned with CI.

## Backend (`go run ./cmd/server`)

The server auto-loads `.env` from the repo root via
`github.com/joho/godotenv` (called at the top of `main()`), so a fresh
terminal needs no manual exports. If `.env` is missing, the server logs
an INFO line and falls back to OS environment variables (this is the
production path). Required: `DATABASE_URL`. Optional: SMTP settings
(without `SMTP_HOST`, both email processors stay disabled by design),
`ALERT_INTERVAL` (default `15m`), storage settings. See
`internal/config/config.go` for the full list.

## Test database (integration suites wipe tables)

Integration tests (`go test -tags=integration`) NEVER touch the dev
database. They resolve their database via `internal/testdb`:

1. `TEST_DATABASE_URL` when set (local runs, CI overrides).
2. Otherwise `postgres://postgres@localhost:5432/townandsea_test`.

One-time local setup: `createdb -U postgres townandsea_test`, then
`migrate -path db/migrations -database "$TEST_DATABASE_URL" up`.
As a safety net the harness refuses to run if the resolved test
database names the same database as `DATABASE_URL` — dev data
(Sleone's accounts, saved searches, seed users) survives every run.

## Resend SMTP recipient limitation (dev/test)

The current Resend account is on the free tier WITHOUT a verified
domain. This means:

- Works: emails to the Resend account owner's address.
- Fails: emails to any other recipient (SMTP 550 error).

For local testing: use the account owner's email as the recipient
(e.g. by moving saved searches or test users to that account).

To enable real recipients: verify a domain at resend.com/domains,
then update `SMTP_FROM_ADDRESS` to an address on that domain.

## Playwright E2E (project-level install, not global)

```bash
cd frontend
npm install -D @playwright/test
npx playwright install chromium
```

- `PLAYWRIGHT_BASE_URL` (default `http://localhost:4321`) — frontend under test.
- `PLAYWRIGHT_API_URL` (default `http://localhost:8080`) — backend API for test setup.
- Both servers must be running; seed must be applied (`go run ./scripts/seed.go`).
- Start backend with login rate limiting disabled for E2E:
  ```bash
  RATE_LIMIT_LOGIN_PER_MIN=0 go run ./cmd/server
  ```
  This prevents flaky E2E runs (14 tests > 10/min default limit).
- Full guide: `frontend/e2e/README.md`. Standing rule: `AGENT_WORKFLOW.md`.
