# Stage-08: Observability & Error Handling

**Objective:** Retrofit structured logging (log/slog), request-ID correlation, a centralized error-response helper, and Sentry error tracking across the entire codebase — with zero client-visible behavior change.

**Exit condition:** A–E DONE in `.ai/stage-08-progress.md`, each committed, all Section 10 checks green/SKIPPED-with-reason (Sentry-dashboard check SKIPPED: no DSN), Actions checked or honestly uncheckable.

---

## A. Structured Logging Foundation

| Criterion | Done looks like |
|---|---|
| `log/slog` JSON handler configured at startup (matches existing JSON access-log style) | `internal/observe` (new package): `Init(env)` sets `slog.SetDefault` with JSON handler; level Info (Debug in development — document) |
| All ad hoc `log.Printf`/`fmt.Println` in application code replaced | grep-clean: no `log\.Printf` outside `main.go` startup lines and tests; no `fmt.Print*` in non-test code. Files: server.go, lead/handler.go, property/media.go, notify/processor.go, ratelimit (check), storage (check) |

## B. Request ID Middleware

| Criterion | Done looks like |
|---|---|
| Middleware generates UUIDv7 per request, stores in context + Echo context | `internal/observe.RequestID()` middleware, registered FIRST in `NewWithDB` (before Logger) |
| Access log line includes request ID | Echo Logger middleware with custom JSON format including `${id}` (or a slog-based request logger — decide: keep Echo Logger, extend format) |
| Every structured error log includes request ID | Helper reads ID from context (falls back to "unknown" when absent, e.g. background processor) |
| Client exposure | `X-Request-ID` response header (purely additive; no existing field/status/message touched) |

## C. Centralized Error-Response Helper

| Criterion | Done looks like |
|---|---|
| Single helper | `observe.RespondError(c, status, clientMessage, err, opts...)`: slog.Error with request_id + route + (user_id if authenticated) when err != nil; Sentry report when status >= 500 AND err != nil; returns `c.JSON(status, {"error": clientMessage})` — byte-identical to today's shape |
| Full retrofit | EVERY `c.JSON(4xx/5xx, ...)` error return in: auth/handler.go, auth/middleware.go, property/handler.go, property/media.go, property/search.go, lead/handler.go, ratelimit/ratelimit.go. Success paths untouched. `ownedProperty`/`visibleProperty` helpers route through it too (they already emit JSON directly — same messages preserved) |
| No swallowed 500s | Every `StatusInternalServerError` return passes the real `err` (never nil) so it gets logged + Sentry-reported |
| 4xx validation errors | Logged at Debug (not Sentry, not Error) — validation failures are client mistakes, not system failures |

## D. Sentry Integration

| Criterion | Done looks like |
|---|---|
| SDK + DSN gating | `getsentry/sentry-go` core v0.49.0 + official `sentry-go/echo` integration v0.44.1 (newest release still on Echo v4; v0.45+ requires Echo v5 — verified via proxy go.mod inspection, do NOT upgrade past v0.44.x without migrating Echo) |
| Helper reporting | 5xx + non-nil err → `sentry.CaptureException` with tags: request_id, route, user_id. NEVER passwords/tokens/keys (audit: only safe tags) |
| Panic recovery | Custom recover middleware (replacing/augmenting Echo's Recover): reports panic + stacktrace to Sentry, returns the SAME safe response Echo's Recover returns today |
| Fire-and-forget | sentry-go buffers async by default (verify in code: `sentry.CaptureException` enqueues, transport flushes in background); `sentry.Flush` only on server shutdown with short timeout. No request path blocks on Sentry |

## E. Regression Verification

| Criterion | Done looks like |
|---|---|
| Full suite parity | `go test ./...` + integration suite: identical outcomes before/after; zero assertion changes |
| Live before/after | 3–4 error scenarios via real HTTP: identical response bytes + new correlated server-side logs sharing one request ID in access + error lines |
| DSN-unset parity | App behaves identically with no DSN (no crash, no delay) |
| DSN-set dashboard | SKIPPED (no real DSN) — stated plainly |
| Builds | `go build/vet`, `gofmt -l .` empty, `npx astro build` (frontend untouched) |

---

## Verification Commands

```
go build ./... && go vet ./... && gofmt -l .   # empty
go test ./...                                   # unit parity
go test -tags=integration ./...                 # integration parity
grep -rn "log\.Printf\|fmt\.Print" internal --include=*.go | grep -v _test  # clean except main
npm ci && npx astro build                       # frontend untouched
# live: invalid login, cross-agent edit, bad inquiry → identical bytes + correlated logs
# push + check Actions
```
