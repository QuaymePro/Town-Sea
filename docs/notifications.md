# Email Notifications (Stage-07)

Agents are notified by plain-text email when a property inquiry assigns them
a lead. Delivery is generic SMTP — any relay-capable provider works.

## What Sleone must provision (manual)

1. **An SMTP relay account** at any standard provider: SendGrid, Postmark,
   Resend, Mailgun, AWS SES, or similar. The codebase uses only SMTP
   (`net/smtp`), no vendor SDK — any provider publishing SMTP credentials
   works interchangeably.
2. **Environment variables** (see `.env.example`):

| Variable | Meaning | Example |
|---|---|---|
| `SMTP_HOST` | Relay hostname. **Empty disables sending entirely** | `smtp.sendgrid.net` |
| `SMTP_PORT` | Port (STARTTLS expected when offered) | `587` |
| `SMTP_USERNAME` | Relay username / API-key name | `apikey` (SendGrid convention) |
| `SMTP_PASSWORD` | Relay password / API key | (provider dashboard) |
| `SMTP_FROM_ADDRESS` | Envelope + From header (must be a sender identity the provider accepts) | `leads@townandsea.example` |
| `APP_BASE_URL` | Frontend base URL for links inside emails | `https://app.townandsea.example` |

No credentials are needed for local dev, tests, or CI — with `SMTP_HOST`
empty the processor never starts (one log line, zero dials).

## How it works

- A property inquiry assigned to an agent writes a `pending` row to
  `notification_outbox` (Stage-04 logic, unchanged).
- An in-process goroutine ticks every **45s**, claims up to **50** pending
  rows (`pending` → `sending`, attempts+1 — conditional, so concurrent
  passes can't double-claim), renders a plain-text email, and sends it.
- Success → `sent`. Failure → back to `pending` until **3 attempts**, then
  `failed` permanently (never re-picked; a human decides what to do).
- A panic in any single send is recovered per-row; the loop continues.
- Shutdown stops the ticker via the existing graceful-shutdown path.

## Idempotency tradeoff (honest)

Claim-first leans **under-send, never double-send**: a crash between claim
(`sending`) and confirm leaves the row stuck in `sending`, which no future
pass picks up — that notification is silently lost, not duplicated. Email
is best-effort here; exactly-once is not claimed.

## Known limitation

`failed` rows have no admin UI or retry button yet — inspect
`notification_outbox` directly. A future stage could add resurfacing.
