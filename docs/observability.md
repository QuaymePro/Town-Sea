# Observability (Stage-08)

Server-side observability for Town&Sea. **Confirmed fact: no client-visible
behavior changed in this stage** — every endpoint returns byte-identical
status codes, JSON shapes, and error strings as before (proven by the
unchanged full test suite plus live before/after comparison in the
Stage-08 report). The only client-visible addition is the `X-Request-ID`
response header (purely additive).

## Structured logging

- `log/slog` with JSON output, configured once at startup via
  `observe.Init(env)`: Debug level in development, Info otherwise.
- All application logging (handlers, notify processor, media compensation,
  server startup) goes through slog with key=value fields.

## The centralized error helper (mandatory for all handlers)

```go
observe.RespondError(c, status, clientMessage, err)
```

- Logs via slog with `request_id`, `route`, `method`, and `user_id` (when
  an authenticated user is present). Level Error for 5xx, Debug below.
- Reports to Sentry when `status >= 500` **and** `err != nil`.
- Returns `c.JSON(status, {"error": clientMessage})` — identical bytes.
- **Every handler must use this for error responses.** It is what makes
  "forgot to log the error" structurally impossible: pass the real `err`
  on 5xx paths, `nil` on pure validation paths.

## Request IDs

- `observe.RequestIDMiddleware()` (registered first) assigns a UUIDv7 per
  request, sets the `X-Request-ID` response header, and stores it on both
  the Echo context and the request `context.Context`.
- Echo's default JSON access logger picks the ID up from the response
  header, so the access line and every error line for a request share one
  ID. Give a user-facing ID to whoever debugs: `X-Request-ID`.
- Outside a request (notify processor), the ID is `"unknown"`.

## Sentry

- Sleone provisions a project manually and sets `SENTRY_DSN` (see
  `.env.example`). Empty DSN = reporting is a complete no-op (verified by
  test: no dials, no delays, identical behavior).
- Reported context is deliberately minimal: request ID, route, method,
  user ID. **Never passwords, session tokens, keys, or bodies** — audit
  `internal/observe/sentry.go` if this ever needs to grow.
- Panics are reported with stack traces via the custom recover
  middleware, which returns exactly what Echo's recover returned.
- Delivery is async (SDK-buffered); `sentry.Flush` gets 2s inside the
  10s graceful-shutdown budget. A Sentry outage can never fail a request.
