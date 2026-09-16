# Stage-12B Hotfix #2 — ESLint Errors + Rate-Limit Flakiness + API URL Consistency

**Commits:** `be9c2f8`, `e9bf465`, `41f6861`
**Date:** 2026-09-15
**Scope:** Three fixes to close out Stage-12B cleanly.

---

## Fix 1 — ESLint Errors in E2E Specs (blocking CI)

### Errors Fixed
| File | Error | Fix |
|------|-------|-----|
| `agent-profile-polish.spec.ts:21` | `'agent' is assigned but never used` | Changed `const agent = await created.json()` → `await created.json()` (side-effect only) |
| `slug-redirect.spec.ts:4,56,92` | `'page' is defined but never used` | Removed `{ page }` from destructure → `async () => {` (all 3 are API-only tests) |
| `eslint.config.js:3` | `'process' is defined but never used` | Removed stale `/* global process*/` comment |

### Infrastructure
- Added `playwright-report/` and `test-results/` to ESLint ignores (generated artifacts were producing 3900+ false-positive errors)

### Linter Behavior Documented
- ESLint config: `@typescript-eslint/no-unused-vars` with `argsIgnorePattern: '^_'`
- Underscore prefix works for **function arguments** but NOT for variables (no `varsIgnorePattern` set)
- Correct approach for unused variables: remove the assignment entirely
- Correct approach for unused destructured args in API-only tests: remove from destructure → `async () => {`

### Verification
```
npm run lint → 0 errors, 6 warnings (baseline no-explicit-any)
```

---

## Fix 2 — Rate-Limit Flakiness in E2E

### Problem
14+ E2E login calls exceed the default 10/min/IP rate limit, causing intermittent 429 failures.

### Solution
Added `RATE_LIMIT_LOGIN_PER_MIN` env var (int, default 10). When 0, login rate-limit middleware is bypassed entirely.

### Files Changed
| File | Change |
|------|--------|
| `internal/config/config.go` | `LoginRateLimit int` field + `getEnvInt("RATE_LIMIT_LOGIN_PER_MIN", 10)` |
| `internal/server/server.go` | Conditional: `cfg.LoginRateLimit > 0` → limiter + middleware; else → bare route |
| `.env.example` | `RATE_LIMIT_LOGIN_PER_MIN=10` documented |
| `ENVIRONMENT_SETUP.md` | E2E backend startup command: `RATE_LIMIT_LOGIN_PER_MIN=0 go run ./cmd/server` |
| `frontend/e2e/README.md` | Updated prerequisites with rate-limit-disabled command |

### Behavior
- Default (not set): `RATE_LIMIT_LOGIN_PER_MIN=10` — same as before
- E2E mode: `RATE_LIMIT_LOGIN_PER_MIN=0` — login rate limiting disabled
- Register and submit rate limiters: **untouched**
- Existing rate-limit tests: **unaffected** (they create their own limiters)

---

## Fix 3 — Settings Page Hardcoded API URL

### Problem
`settings.astro` hardcodes `'http://localhost:8080'` instead of reading `PUBLIC_API_URL`.

### Solution
- Added `apiBase` frontmatter const with env fallback
- Added `define:vars={{ apiBase }}` to `<script is:inline>` tag
- Removed hardcoded `var apiBase = 'http://localhost:8080'`

### Verification
- `git grep "localhost:8080" -- frontend/src/` shows only the standard fallback pattern
- `npx astro build` passes (settings page renders correctly)

---

## Standing Rule Added

Added to `AGENT_WORKFLOW.md`:
> Before reporting "stage complete", always run `git log origin/main..HEAD`.
> If non-empty, push immediately and re-confirm.

---

## Overall Verification

| Check | Result |
|-------|--------|
| `go build ./...` | ✅ Passed |
| `go vet ./...` | ✅ Passed |
| `gofmt -l .` | ✅ Clean |
| `npm run lint` | ✅ 0 errors, 6 warnings (baseline) |
| `npx astro build` | ✅ Completed in 15.35s |
| Git push confirmed | ✅ `git log origin/main..HEAD` → empty |

### Commits Pushed
- `be9c2f8` — hotfix(12B): login rate-limit test mode + settings page API URL
- `e9bf465` — hotfix(12B): fix ESLint errors in E2E specs + ignore generated artifacts
- `41f6861` — docs: add standing rule — confirm push before stage complete

All three commits pushed to `origin/main`.
