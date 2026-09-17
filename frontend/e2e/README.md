# E2E Tests (Playwright)

Real-browser end-to-end coverage for Town&Sea frontend. Standing rule:
every frontend stage adds specs here (see `AGENT_WORKFLOW.md`).

## Prerequisites

1. **Seed applied**: `go run ./scripts/seed.go` (provides
   `admin@townsea.com / townandseaAD`, used for agent provisioning).
2. **Backend running** on `:8080` with login rate limiting disabled:
   ```bash
   RATE_LIMIT_LOGIN_PER_MIN=0 go run ./cmd/server
   ```
   The E2E suite has 14+ login calls which exceed the default 10/min limit.
3. **Frontend running** on `:4321` (`npm run dev` or `npm run preview`).
   Servers are deliberately NOT auto-started (matches local workflow;
   keeps CI wiring explicit).

## Install (project-level, not global)

```bash
cd frontend
npm install -D @playwright/test
npx playwright install chromium   # full browser; headless-shell optional
```

Artifacts (`test-results/`, `playwright-report/`, `.playwright/`)
are git-ignored.

## Run

```bash
npm run e2e           # full suite, chromium (default project)
npm run e2e:headed    # watch it drive a real browser window
npm run e2e:ui        # interactive Playwright UI
npm run e2e:report    # open the last HTML report
# Mobile testing deferred — mobile-chrome project is commented out
# in playwright.config.ts. To re-enable, uncomment the project block
# and run: npx playwright test -c e2e/playwright.config.ts --project=mobile-chrome
PLAYWRIGHT_BASE_URL=http://localhost:4321 npm run e2e   # override frontend URL
PLAYWRIGHT_API_URL=http://localhost:8080 npm run e2e    # override backend URL
```

## Writing tests

- One spec file per feature area in `e2e/tests/`.
- Sessions go through the real `/login` UI (`helpers/auth.ts`).
  Agent provisioning uses the admin API (there is no UI path to an
  agent role) — setup only, never the subject.
- Prefer unique entities per run (`Date.now()` suffixes): lead dedup
  is by email, so reused addresses attach to other runs' leads.
- Clean up what you create (delete properties — inquiries cascade).
  Undeletable rows (leads, users) must be uniquely named (`e2e-*`).
- Minimum per stage: happy path, one authorization check (404/403
  mapping), one failure path with a friendly message.

## Layout

```
e2e/
  playwright.config.ts   # chromium only by default (mobile-chrome commented
                         # out), serial worker, no auto-start, CI e2e job exists
  helpers/auth.ts        # UI login, admin/agent provisioning, logout
  global-setup.ts        # e2e-* user/property cleanup + profile-agent setup
  tests/                 # one spec per feature area (~15 specs, 36 chromium
                         # tests): search, property-edit, leads, saved-searches,
                         # admin-hub/users/agents/properties/system, share,
                         # agent-profile, og-metadata, sitemap, agent-settings,
                         # avatar-upload, agent-profile-polish, agent-directory,
                         # slug-redirect (+ Stage-12C: landing specs)
```

Test count: **36 tests on the default chromium project** (Playwright HTML
report shows exact per-run counts; mobile-chrome adds a second set when
re-enabled).

## CI

E2E runs in CI via the `e2e` job in `.github/workflows/ci.yml`. It spins up
Postgres, runs migrations, starts the backend (with login rate-limiting
disabled), seeds the database, starts the frontend dev server, and runs
Playwright against Chromium. The Playwright HTML report is uploaded as an
artifact on failure.
