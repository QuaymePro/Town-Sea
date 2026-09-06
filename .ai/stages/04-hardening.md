# Stage-04: Hardening — Rate Limiting, Cookie Safety, Notification Groundwork

**Objective:** Close three flagged risks (unthrottled public writes, production cookie misconfiguration, no agent awareness of new inquiries) with minimal, infrastructure-free changes. No product features.

**Exit condition:** A–D DONE in `.ai/stage-04-progress.md`, each committed, all Section 10 checks green, Actions checked or honestly uncheckable.

---

## A. Rate Limiting Middleware

| Criterion | Done looks like |
|---|---|
| Mechanism | In-memory per-IP **token bucket** (`internal/ratelimit`): capacity = burst, refill over window; mutex-guarded map, lazy bucket creation, no cleanup goroutine (bounded by distinct IPs; documented tradeoff). No Redis, no new deps |
| Scope | Route-level middleware on exactly: `POST /api/v1/auth/login`, `POST /api/v1/auth/register`, `POST /api/v1/inquiries`, `POST /api/v1/contact`. No other route affected |
| Limits | login 10/min, register 5/min, inquiries 20/min, contact 20/min per IP (burst = limit). Reasoning: single legitimate user never exceeds (one inquiry ≈ 1 request; registration/login a few); argon2 cost makes login brute-force expensive for us, so login stays tight but usable; contact/inquiry higher to tolerate form resubmits. Tunable constructor params |
| Exceed | `429 {error: "rate limit exceeded, please try again later"}` — same `{"error": ...}` shape as Stage-01/03 handlers |
| IP extraction | First entry of `X-Forwarded-For` if present (eventual reverse-proxy topology), else `RemoteAddr` host (port stripped). Documented as proxy-trusting, not spoof-proof |
| Tests | Existing suites construct their own Echo routers without the limiter → unaffected. Dedicated limiter tests: over-limit → 429 on each route shape; under-limit passes; window reset re-allows; per-IP isolation (different XFF → independent buckets) |

## B. Cookie Safety Startup Check

| Criterion | Done looks like |
|---|---|
| Predicate | `auth.CookieSecureForEnv(env string) bool` — single source of truth, used by all `Set/ClearSessionCookie` call sites (replacing inline `!= "development"`). Today: false only for `development` |
| Gate | `auth.CheckCookieSafety(env string, secure func(string) bool) error` — returns error iff env is production-like AND secure(env) is false. `server.NewWithDB` (startup path, before `Start`/listening) calls it with the real predicate and returns the error → `main` logs FATAL and exits non-zero |
| Scope | `production` only (staging keeps Secure=true under current predicate, unaffected). Dev/unset starts exactly as before |
| Verification | Unit test of gate with stub-false predicate (proves refusal path); real binary start with `ENVIRONMENT=production` (succeeds — Secure true today, gate is defense-in-depth, documented honestly); real dev start unaffected |

## C. Notification Outbox

| Criterion | Done looks like |
|---|---|
| Table | `notification_outbox`: `id UUIDv7 PK`, `recipient_user_id UUID NOT NULL → users(id) ON DELETE CASCADE`, `event_type TEXT NOT NULL` (`new_inquiry`), `payload JSONB NOT NULL`, `status TEXT DEFAULT 'pending' CHECK (pending/sent/failed)`, `created_at`. Migration `000007`, reversible |
| Write hook | In lead `CreateInquiry` (property path) after inquiry insert: recipient = **property's agent** (the listing owner who must act), `event_type='new_inquiry'`, payload `{lead_id, inquiry_id, property_id, lead_name, lead_email}`. Fires for new/existing-same-agent assignments; also when lead belongs to a different agent (recipient stays the listing agent — documented). **General contact writes NO row** (no agent to notify; admin polling would be out-of-scope processing). Documented choice |
| Failure | Outbox-write failure is logged, never fails the request (a 500 after a created inquiry would invite duplicate inquiries on retry; dedup is lead-level, not inquiry-level) |
| Negative scope | No reader, no poller, no status transitions, no SMTP/provider code or config. Verified by grep + review |
| sqlc | `CreateOutboxEntry` only — no list/get queries (nothing reads it yet; adding unused queries would imply a reader) |

## D. Documentation Note

| Criterion | Done looks like |
|---|---|
| Note | Appended to `.ai/stages/03-leads-and-inquiries.md`: general-contact messages live on NULL-property_id Inquiry rows; revisit if lead-activity/notes is ever built. Docs-only, no schema change |

---

## Verification Commands

```
migrate -path db/migrations -database "$DATABASE_URL" up
migrate ... down 1 && migrate ... up   # 000007 reversibility
sqlc generate (twice, hashes identical)
go vet ./... && go build ./...
go test ./internal/ratelimit -v
go test -tags=integration ./internal/lead -v   # outbox hook covered here
# live: burst POSTs past limit on all 4 routes → 429 + under-limit 200s
# live: ENVIRONMENT=production binary starts (Secure true); gate unit test proves refusal path
# DB: property inquiry → notification_outbox row (recipient/payload); contact → no row
# grep for smtp/sendmail/provider strings → none
# push + check Actions run for real
```
