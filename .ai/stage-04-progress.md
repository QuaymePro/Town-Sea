# Stage-04 Progress Log

## Execution Status

| Section | Name | Status | Commit | Verified | Notes |
|---------|------|--------|--------|----------|-------|
| A | Rate limiting middleware | IN PROGRESS | — | — | implemented; tests written; verification pending |
| B | Cookie safety startup check | IN PROGRESS | — | — | implemented; tests written; verification pending |
| C | Notification outbox | IN PROGRESS | — | — | migration+hook written; tests written; verification pending |
| D | Documentation note | DONE | — | ✅ PASS | appended to 03-leads-and-inquiries.md |

## Commits

| Hash | Section | Description |
|------|---------|-------------|

## Recheck (Section 1)

- `migrate up` → no change; all 8 tables present (pending: go build/vet + astro build background jobs)
- No `.ai/stage-04-progress.md` existed → fresh start

## Decisions

- Token bucket (burst = limit), per route+IP; login 10/min, register 5/min, inquiries/contact 20/min
- XFF-first IP extraction (proxy-trusting, documented)
- 429 uses existing {"error": ...} shape
- Cookie predicate centralized in auth.CookieSecureForEnv; gate fails fast in NewWithDB
- Outbox recipient = listing agent always; general contact writes no row; write failures logged, never request-failing
- Outbox has CreateOutboxEntry only — no readers by design
