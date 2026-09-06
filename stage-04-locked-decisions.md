# STAGE-04 — HARDENING — LOCKED DECISIONS & SPEC

## Status: LOCKED

## 1. Locked decisions carried over (Stage-00/01/02/03, unchanged)

- Backend: Go + Echo. Frontend: Astro + TypeScript + Tailwind.
- Database: PostgreSQL, SQL-first, sqlc, no ORM.
- Migrations: golang-migrate/migrate. CI: GitHub Actions.
- No JWT, session-based auth, RBAC (admin/agent/client).
- **No Redis** — reaffirmed explicitly in this stage. Rate limiting
  uses in-memory storage, not a new infrastructure dependency. This
  was reconsidered and deliberately reaffirmed, not merely inherited
  by default — do not treat "add Redis" as an open question in future
  stages either, unless a genuine multi-instance deployment need
  arises and gets its own dedicated architecture decision.
- UUIDv7 for primary keys.

## 2. Stage-04 purpose

Close out three accumulated risks flagged across Stages 01–03, rather
than letting them continue as footnotes:

1. Rate limiting / spam protection on public endpoints (re-flagged 3x)
2. Cookie misconfiguration risk (Secure flag skipped in dev — needs a
   safety net against accidental production misconfiguration)
3. Lack of any mechanism for agents to learn about new leads/inquiries
   (notification groundwork only, not actual sending)

This is a hardening/infrastructure stage, not a product-feature stage.
It touches existing endpoints (adds middleware, adds a startup check,
adds a write path for a new outbox table) rather than building new
domain concepts.

## 3. New Stage-04 locked decisions

### Rate limiting
- **In-memory**, per-IP, token-bucket or sliding-window (agent's
  choice, document it). No Redis, no Postgres-backed persistence for
  this — resetting on restart is an acceptable tradeoff at current
  scale.
- Apply to, at minimum: POST /auth/login, POST /auth/register,
  POST /inquiries, POST /leads (or /contact) — i.e. every public or
  credential-checking write endpoint flagged as a risk in prior stages.
- Exceeding the limit returns 429 Too Many Requests with a clear error
  body. Exact limits (e.g. N requests per minute per IP) are the
  agent's judgment call, but must be reasonable for real usage (a
  legitimate user submitting one inquiry should never be blocked) and
  documented clearly so they can be tuned later.
- IP extraction must account for the fact that this may run behind a
  reverse proxy eventually (e.g. respect X-Forwarded-For if present,
  falling back to RemoteAddr) — document whatever approach is taken;
  this doesn't need to be bulletproof but shouldn't be naively broken
  in the one deployment topology you're likely to actually use.

### Cookie safety — fail-fast at startup
- At server startup, if `ENVIRONMENT=production` (or equivalent
  production-indicating value) is set, but the code path that
  determines the Secure cookie flag would evaluate to false, the
  server must **refuse to start** and log a clear, actionable error
  explaining exactly why (not a generic panic).
- This is a startup-time check, not a per-request check — it should
  fail immediately and loudly, before the server begins accepting
  connections, so a misconfiguration is caught in CI/deployment rather
  than silently shipping.
- Local development (ENVIRONMENT=development or unset) is unaffected
  and continues to work exactly as before.

### Notification groundwork (schema + hooks only, no sending)
- Create a `notification_outbox` table (or similarly named): id
  (UUIDv7), recipient_user_id (FK to users), event_type (e.g.
  'new_lead', 'new_inquiry' — keep minimal, extensible), payload
  (JSONB — event-specific data, e.g. lead_id/inquiry_id/property_id as
  relevant), status (pending/sent/failed — even though nothing will
  ever move it past 'pending' in this stage), created_at.
- When a new Lead is created via a property inquiry (Stage-03 logic)
  and gets assigned to an agent, write a row to this outbox table
  representing "notify this agent." Do the same for general contact-us
  creating an admin-visible unassigned lead if that's a sensible
  trigger point (agent's judgment — document the choice).
- **Do NOT implement actual sending** — no SMTP integration, no email
  provider, no background worker/cron that processes the outbox. The
  outbox simply accumulates rows. This proves the hook points are
  correct without committing to a provider or building delivery
  infrastructure prematurely.
- This must be clearly distinguished in the report from "notifications
  are implemented" — they are explicitly NOT. Only the groundwork is.

### Contact message storage note (documentation only)
- No code change required. Add a short note to
  `.ai/stages/03-leads-and-inquiries.md` (retroactively) or a new note
  in this stage's own doc, acknowledging that general contact messages
  live on a NULL-property_id Inquiry row, and that this should be
  revisited if/when a dedicated lead-activity/notes feature is ever
  built. This is purely a "don't let this be forgotten" documentation
  action, not a schema change.

## 4. What Stage-04 explicitly does NOT include

- Actual email/SMS sending (outbox only, per above)
- Redis or any new infrastructure dependency
- CAPTCHA (rate limiting alone is the chosen mitigation for now)
- Any change to Lead/Inquiry/Property domain logic beyond the outbox
  hook points
- Horizontal scaling / multi-instance deployment support
- Any product feature (this is purely a hardening stage)

## 5. Summary of what's now locked

- Rate limiting: in-memory, per-IP, applied to login/register/
  inquiries/contact, 429 on exceed, no Redis (reaffirmed).
- Cookie safety: fail-fast startup check if production + insecure
  cookie config detected.
- Notifications: outbox table + write-hooks only, explicitly no
  sending infrastructure this stage.
- Contact-message note: documented, no schema change.

This doc is now locked. Proceeding to write the Stage-04 master
execution prompt.
