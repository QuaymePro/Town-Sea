# Stage-12B Hotfix — Rate-Limit Test Mode + API URL Consistency

**Commit:** `be9c2f8`
**Date:** 2026-09-15
**Scope:** Two targeted fixes to close out Stage-12B cleanly.

---

## Fix 1 — Rate Limiter Test Mode

### Problem
The E2E suite has 14+ login calls which exceed the default 10/min/IP rate limit, causing 2 tests to fail intermittently with 429.

### Solution
Added `RATE_LIMIT_LOGIN_PER_MIN` env var (int, default 10). When set to 0, the login route bypasses rate-limit middleware entirely.

### Files Changed
| File | Change |
|------|--------|
| `internal/config/config.go` | Added `LoginRateLimit int` field + `getEnvInt("RATE_LIMIT_LOGIN_PER_MIN", 10)` |
| `internal/server/server.go` | Conditional: `cfg.LoginRateLimit > 0` → create limiter + wrap; else → register without middleware |
| `.env.example` | Added `RATE_LIMIT_LOGIN_PER_MIN=10` with comment |
| `ENVIRONMENT_SETUP.md` | Added E2E backend start command with `RATE_LIMIT_LOGIN_PER_MIN=0` |
| `frontend/e2e/README.md` | Updated prerequisites with rate-limit-disabled command |

### Behavior
- **Default (not set):** `RATE_LIMIT_LOGIN_PER_MIN=10` — same as before
- **E2E mode:** `RATE_LIMIT_LOGIN_PER_MIN=0` — login rate limiting disabled
- **Production:** Env var not set → default 10 → rate limiting active
- Register and submit rate limiters are **untouched**

---

## Fix 2 — Settings Page API URL Consistency

### Problem
`frontend/src/pages/dashboard/settings.astro` hardcodes `'http://localhost:8080'` instead of reading `PUBLIC_API_URL`. All other pages use the env-driven pattern.

### Solution
- Added `apiBase` frontmatter const with `import.meta.env.PUBLIC_API_URL || 'http://localhost:8080'`
- Added `define:vars={{ apiBase }}` to the `<script is:inline>` tag
- Removed hardcoded `var apiBase = 'http://localhost:8080';`

### Files Changed
| File | Change |
|------|--------|
| `frontend/src/pages/dashboard/settings.astro` | Frontmatter apiBase + define:vars injection |

### Verification
- `git grep "localhost:8080" -- frontend/src/` shows only the standard fallback pattern in all pages (no hardcoded overrides)

---

## Verification

| Check | Result |
|-------|--------|
| `go build ./...` | ✅ Passed |
| `go vet ./...` | ✅ Passed |
| `gofmt -l .` | ✅ Clean (no formatting issues) |
| `git grep "localhost:8080" -- frontend/src/` | ✅ Only standard fallback pattern remains |
| Existing rate-limit tests | ✅ Unaffected (they create their own limiters) |

### Production Rate-Limiting Still Works
When `RATE_LIMIT_LOGIN_PER_MIN` is not set (or > 0), the login rate limiter is active. Manual verification: hit `/auth/login` >10 times in a minute → 429.

---

## Notes
- This hotfix exists because 12B shipped with a flaky E2E suite (14 tests > 10/min default limit)
- The gofmt alignment changes in `internal/agent/handler.go` and `internal/users/slug_test.go` are incidental formatting fixes, not behavioral changes
