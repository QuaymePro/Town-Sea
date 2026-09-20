# Stage-14B Progress — SSR Fetch Regression Fix (SSR_API_URL)

| Section | Status   | Verified | Commit  | Notes |
|---------|----------|----------|---------|-------|
| A       | complete | ✓        | ad6a3eb | `frontend/src/lib/ssr.ts` → `ssrApiUrl()`; `lib/api.ts` apiBase becomes context-aware (`import.meta.env.SSR`), so lib call sites needed no edits |
| B       | complete | ✓        | ad6a3eb | All 4 `prerender = false` pages audited; 3 raw frontmatter fetches → `ssrApiUrl()`; `define:vars` client scripts keep the RELATIVE base |
| C       | complete | ✓        | 82d4c02 | CI `e2e` job: `PUBLIC_API_URL: ""`, `SSR_API_URL: http://127.0.0.1:8080`, `SITE_URL`; new pre-E2E curl verify step (healthz + SSR og:title) |
| D       | complete | ✓        | 82d4c02 | root `.env.example` + `ENVIRONMENT_SETUP.md`: browser-relative vs server-absolute two-URL pattern |
| E       | complete | ✓        | (this)  | Full suite green (50 passed / 3 skipped / 0 failed); leak guard grep clean; `*.go` diff empty |
| E+      | complete | ✓        | (this)  | E2E login rate-limit resilience (see below) — the real cause of the 5 remaining failures |

## E+ — the 5 remaining failures were login rate limiting, not SSR

After A–D the suite went 45 passed / 5 failed (from 38/12 at the 14A
baseline). All 5 sat in specs that logged in **without** going through the
retry-aware helpers:

| Spec | Symptom |
|---|---|
| `agent-profile-polish.spec.ts:47` | `page.waitForURL` timeout after the UI login submit |
| `agent-settings.spec.ts:56` | same |
| `share-property.spec.ts:6` | `#share-buttons` never visible (the setup login 429'd, so `prop.id` was undefined → `/properties/detail?id=undefined`) |
| `slug-redirect.spec.ts:56` | `expect(loginRes.status()).toBe(200)` → **429** |
| `slug-redirect.spec.ts:92` | same |

Root cause: the local backend ran with the default
`RATE_LIMIT_LOGIN_PER_MIN=10` while the suite performs 20+ logins from one
IP. CI is immune (it sets `RATE_LIMIT_LOGIN_PER_MIN=0`), which is exactly
why this only ever appeared locally — a docs-only "you must disable it"
rule. Fixed by making the suite tolerant instead:

- `helpers/auth.ts`: exported `apiLogin` (returns the final response, retries
  429 four times, 20s apart), `apiLoginOrThrow`, `apiLoginAsAdmin`; `loginAs`
  keeps its UI-level retry. Existing `loginAsAgent` now reuses them.
- 7 specs refactored so no spec hand-rolls `ctx.post('/auth/login')`:
  `admin-feature-toggle`, `agent-directory`, `agent-profile`,
  `avatar-upload`, `landing-featured`, `og-metadata`, `share-property`.
- The 2 specs that owned the remaining failures were refactored the same
  way: `agent-settings` (2 admin logins) and `slug-redirect` (3 admin +
  3 agent logins → `apiLoginOrThrow`, so the 429 assert disappeared with
  the hand-rolled call). `helpers/provision.ts` lost its duplicated
  retry loop and now calls `apiLoginAsAdmin`; `global-setup.ts` does too
  (a 429 there used to skip cleanup entirely, so `e2e-*` leftovers piled
  up between runs). Result: the ONLY `/auth/login` call site left in
  `e2e/` is `apiLogin` in `helpers/auth.ts`.
- Docs updated (`e2e/README.md`, `ENVIRONMENT_SETUP.md`,
  `playwright.config.ts`): disabling the login limit is now a speed
  recommendation, not a requirement — the suite passes either way.

Deliberately NOT changed: backend rate limiting (locked Stage-04 decision),
spec coverage, and the 3 self-skipping specs (2 sitemap specs in dev mode,
1 photo-upload spec without object storage).

## Verification (E)

- **Before** (A–D, backend limited): 53 tests — 45 passed, 5 failed, 3
  skipped in 6.4m (`frontend/e2e-results.txt`).
- **After** (E+ helpers, backend still limited = harsher than CI): 53 tests —
  **50 passed, 0 failed, 3 skipped** in 3.9m (`frontend/e2e-rerun.txt`), and
  again in 5.3m (`frontend/e2e-final.txt`) before the last two specs were
  migrated.
- **Final** (every spec + `helpers/provision.ts` + `global-setup.ts` on the
  shared retry helpers): 53 tests — **50 passed, 0 failed, 3 skipped** in
  2.2m (`frontend/e2e-post-refactor.txt`) and 2.0m (`frontend/e2e-verify.txt`),
  backend still rate-limited.
- `python smoke_check.py` (local stdlib-only helper, untracked): 14/14 —
  healthz, landing featured grid, property-detail `og:title`/`og:url`/
  canonical/JSON-LD, agent-detail name + JSON-LD, and the `SSR_API_URL`
  client-bundle leak guard.
- Frontend CI parity: `npm run check` 0 errors / 0 warnings (6 hints),
  `npm run lint` clean, `npm run build` OK (44 client assets).
- Backend untouched: `git diff --stat -- '*.go'` empty; no migration, no
  route, no config change.
