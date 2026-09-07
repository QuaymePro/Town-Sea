# Stage-07 Progress Log

## Execution Status

| Section | Name | Status | Commit | Verified | Notes |
|---------|------|--------|--------|----------|-------|
| A | Email sender + SMTP client | DONE | f2166a9 | ✅ PASS | interface+fake+stdlib SMTP; 9 unit tests incl. templates |
| B | Database changes | DONE | 67fe6d2 | ✅ PASS | 000010 down/up round-trip (v10); sqlc reproducible |
| C | Background processor | DONE | 35f44af | ✅ PASS | claim-first retry, panic isolation, start/stop — integration green |
| D | Email templates | DONE | 35f44af | ✅ PASS | new_inquiry/new_lead plain-text; unknown→error |
| E | Verification tooling | DONE | 35f44af | ✅ PASS | end-to-end inquiry→outbox→sent email test green |

## Commits

| Hash | Section | Description |
|------|---------|-------------|
| f2166a9 | A | SMTP sender interface + client + config, unit-tested against fake |
| 67fe6d2 | B | outbox attempts columns + processing queries |
| 35f44af | C-E | ticker processor, templates, shutdown wiring, end-to-end test |

## Recheck (Section 1)

- go build/vet/gofmt + astro build: background jobs (pending at write time)
- `migrate up` → no change; `sqlc generate` → clean; outbox EMPTY (tests clean up — will seed via real inquiry in verification)
- No `.ai/stage-07-progress.md` existed → fresh start
- **SMTP credentials: ABSENT** — no `.env`, no SMTP_* env → real-send verification will be SKIPPED (expected per prompt)

## Decisions

- stdlib net/smtp (zero new deps) with STARTTLS-when-offered; provider-agnostic
- Claim-first idempotency (pending→sending+attempts, conditional) — leans under-send, documented
- Retry: across-pass counter, max 3, ticker interval IS the backoff; failed stays failed
- Panic per-row recover → same failure path as send error
- 45s ticker, batch 50; processor starts only when SMTP_HOST set; Stop() in server Shutdown
- Unknown event_type → immediate failed (no pointless retries)
- Recipient resolved live from users table; lead/property/inquiry joined for content
