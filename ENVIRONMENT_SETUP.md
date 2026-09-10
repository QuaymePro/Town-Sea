# Environment Setup — Town&Sea

Local development configuration. Created during the Stage-10 hotfix
(the Resend note below was previously undocumented tribal knowledge).

## Backend (`go run ./cmd/server`)

The server auto-loads `.env` from the repo root via
`github.com/joho/godotenv` (called at the top of `main()`), so a fresh
terminal needs no manual exports. If `.env` is missing, the server logs
an INFO line and falls back to OS environment variables (this is the
production path). Required: `DATABASE_URL`. Optional: SMTP settings
(without `SMTP_HOST`, both email processors stay disabled by design),
`ALERT_INTERVAL` (default `15m`), storage settings. See
`internal/config/config.go` for the full list.

## Resend SMTP recipient limitation (dev/test)

The current Resend account is on the free tier WITHOUT a verified
domain. This means:

- Works: emails to the Resend account owner's address.
- Fails: emails to any other recipient (SMTP 550 error).

For local testing: use the account owner's email as the recipient
(e.g. by moving saved searches or test users to that account).

To enable real recipients: verify a domain at resend.com/domains,
then update `SMTP_FROM_ADDRESS` to an address on that domain.
