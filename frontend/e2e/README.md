# E2E Tests (Playwright)

Real-browser end-to-end coverage for Town&Sea frontend. Standing rule:
every frontend stage adds specs here (see `AGENT_WORKFLOW.md`).

## Prerequisites

1. **Seed applied**: `go run ./scripts/seed.go` (provides
   `admin@townsea.com / townandseaAD`, used for agent provisioning).
2. **Backend running** on `:8080`, ideally with login rate limiting disabled:
   ```bash
   RATE_LIMIT_LOGIN_PER_MIN=0 go run ./cmd/server
   ```
   Recommended because the suite makes 20+ calls to `/auth/login` (default
   limit 10/min per IP). Not required any more: `helpers/auth.ts` retries
   rate-limited logins (20s apart, up to 4 attempts) and specs that provision
   users use `apiLogin` / `apiLoginOrThrow` / `apiLoginAsAdmin` instead of
   hand-rolled login calls — so a limited backend passes too, just slower
   (a 429 burst costs up to a minute per affected test).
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
- Never hand-roll a login. Use `loginAs`/`loginAsAdmin`/`loginAsAgent`
  (UI) and `apiLogin`/`apiLoginOrThrow`/`apiLoginAsAdmin` (API context):
  all of them retry 429s, so specs stay green against the default
  per-IP login limit. Raw `ctx.post('/auth/login')` in a spec is a bug.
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

Test count: **55 tests on the default chromium project** (Playwright HTML
report shows exact per-run counts; mobile-chrome adds a second set when
re-enabled). 5 of the 55 self-skip by configuration: the two sitemap specs
(XML only exists after `astro build`) and the storage-gated specs (no object
storage configured locally — photo-upload in `property-edit.spec.ts` plus the
two `signed-media.spec.ts` presign checks).

## Media / presigned-URL E2E (`signed-media.spec.ts`, Stage-15)

These two tests upload through the real server-mediated flow and need a real
S3-compatible bucket. They only run when `STORAGE_BUCKET` is exported (same
convention as the `property-edit` photo test):

```bash
cd frontend
STORAGE_BUCKET=<bucket> npx playwright test -c e2e/playwright.config.ts signed-media
```

The running backend must itself have the bucket configured (its own
`STORAGE_*` env / `.env`), and `STORAGE_PUBLIC_BASE_URL` must be **empty**
(private bucket) so the assertions on `X-Amz-Signature=` hold. Both specs
clean up after themselves (property DELETE cascades media rows; avatars are
deleted before the provisioned user is removed via the admin API).

## CI

E2E runs in CI via the `e2e` job in `.github/workflows/ci.yml`. It spins up
Postgres, runs migrations, starts the backend (with login rate-limiting
disabled), seeds the database, starts the frontend dev server, and runs
Playwright against Chromium. The Playwright HTML report is uploaded as an
artifact on failure.
