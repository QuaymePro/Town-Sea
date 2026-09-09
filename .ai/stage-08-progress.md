# Stage-08 Progress Log

## Execution Status

| Section | Name | Status | Commit | Verified | Notes |
|---------|------|--------|--------|----------|-------|
| A | Structured logging foundation | DONE | 75d082e | ✅ PASS | observe pkg, JSON slog, all log.Printf converted (main Fatalf kept) |
| B | Request ID middleware | DONE | 75d082e | ✅ PASS | UUIDv7, header + dual context, access-log correlation by construction |
| C | Centralized error helper + retrofit | DONE | accce29/8817746/c661645/48e9631 | ✅ PASS | auth/ratelimit/property/media/search/lead done; unit+integration green, zero assertion changes |
| D | Sentry integration | DONE | 75d082e | ✅ PASS | SDK v0.49.0, DSN-gated no-op tested, async transport verified in source, recover parity tested |
| E | Regression verification | DONE | E-commit | ✅ PASS | unit+integration parity; 6 live scenarios byte-exact + ID-correlated; cross-agent 403 live |

## Commits

| Hash | Section | Description |
|------|---------|-------------|

## Recheck (Section 1)

- `go build/vet/gofmt` → all green at baseline (job sh_082767068001l1IfT4pEOGt4pw)
- `npm ci && npx astro build` → 10 pages, Complete
- `migrate up` → no change; `sqlc generate` → clean
- Integration baseline: MUST run serially (`-p 1`); parallel `./...` fails pre-existing (cross-package single-DB interference, predates Stage-08). Serial baseline green: notify/property/auth/lead all ok
- No `.ai/stage-08-progress.md` existed → fresh start
- No SENTRY_DSN anywhere → dashboard check will be SKIPPED

## Live verification evidence (2026-09-08, dev server :18081, no SMTP/Sentry)

| Scenario | Response (bytes) | Log correlation |
|---|---|---|
| Invalid login | 401 `{"error":"invalid credentials"}` | same ID in DEBUG "request rejected" (route/method/client_message) + access line |
| Unauth /auth/me | 401 `{"error":"authentication required"}` | same |
| Bad property UUID | 400 `{"error":"invalid property id"}` | same ID; server log carries real `invalid UUID length: 10`, client does not |
| Missing property | 404 `{"error":"property not found"}` | same |
| Bad inquiry | 400 `{"error":"name is required"}` | same |

All bodies match pre-stage shapes asserted by the unchanged integration suite.
500/Sentry paths covered by unit tests (ERROR-level log with real error,
generic client JSON, recover parity vs Echo default handler).

## Decisions

- `internal/observe` package (no auth import — cycle avoidance via GetAuthID method + pinned key test)
- 4xx (incl. 409/429) → Debug, nil-or-real err logged, never Sentry; 5xx + real err → Error + Sentry
- X-Request-ID response header (additive only)
- Sentry via official `sentry-go/echo` v0.44.1 middleware (newest release on Echo v4 — v0.45+ requires Echo v5; go.mod pinned, do NOT tidy past it) + Echo `middleware.Recover` kept outer
- `Repanic: true` REQUIRED (SDK source: false swallows panics into empty 200); `WaitForDelivery: false` (async); BeforeSend strips cookies/auth/bodies/query (SDK collects cookies by default)
- Custom observe.Recover deleted in favor of the above; parity proven through the real stack
- Processor `log *log.Logger` → `*slog.Logger` (test setup change, documented)
- main.go Fatalf stays std log (process-exit paths); info lines → slog
- stdlib net/smtp untouched; notify sender interface unchanged
- sentry-go core v0.49.0; TracesSampleRate 0; Flush 2s inside 10s shutdown budget
