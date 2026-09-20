# Environment Setup — Town&Sea

Local development configuration. Created during the Stage-10 hotfix
(the Resend note below was previously undocumented tribal knowledge).

## Node.js version

CI and local both use **Node 24** (`NODE_VERSION: "24"` in
`.github/workflows/ci.yml`). The `frontend/package.json` engines
field is `>=20.0.0` (accepts 24). There is no `.nvmrc` or
`.node-version` file — if you use nvm, run `nvm use 24` to stay
aligned with CI.

## Frontend (Astro SSR) — two URLs, two contexts

There are **two** API base URLs for the frontend, because server-side
fetches and browser fetches run in different contexts:

- **`PUBLIC_API_URL`** (browser-only, build-time) — used by client-side JS
  (in `<script>` blocks and event handlers). **Leave empty (`""`)** so
  browser fetches are relative (same-origin in production); the Vite dev
  proxy (`/api` → `http://localhost:8080`) handles local/tunnel access.
- **`SSR_API_URL`** (server-only, runtime) — used **only** by Astro SSR
  frontmatter (`prerender = false` pages) to fetch backend data at request
  time. The Astro Node server has no `/api` routes and cannot proxy to
  itself, so this must be an **absolute** URL. Defaults to
  `http://localhost:8080` in `frontend/src/lib/ssr.ts`; set it to the
  backend's real URL in production. It is never imported in client-side
  scripts (the `import.meta.env.SSR` guard in `lib/api.ts` ensures the SSR
  branch is dead code in the browser bundle).

```bash
# Local dev (default): SSR_API_URL=http://localhost:8080 is used automatically.
# CI / production:    set SSR_API_URL to the backend URL, PUBLIC_API_URL="".
SSR_API_URL=http://localhost:8080
PUBLIC_API_URL=http://localhost:8080   # leave empty; Vite proxy handles /api
```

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
- Start backend with login rate limiting **disabled** for E2E (recommended,
  much faster):
  ```bash
  RATE_LIMIT_LOGIN_PER_MIN=0 go run ./cmd/server
  ```
  The suite makes 20+ logins (> 10/min default). It is also 429-resilient —
  `e2e/helpers/auth.ts` retries rate-limited logins (20s apart, up to 4
  attempts) — so a default-configured backend still passes, just slowly.
- Full guide: `frontend/e2e/README.md`. Standing rule: `AGENT_WORKFLOW.md`.
