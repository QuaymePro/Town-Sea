# Stage-04 Progress Log

## Execution Status

| Section | Name | Status | Commit | Verified | Notes |
|---------|------|--------|--------|----------|-------|
| A | Rate limiting middleware | DONE | 2be3543 | ✅ PASS | live bursts exact on all 4 routes; per-IP isolation; shape verified |
| B | Cookie safety startup check | DONE | c100eb2 | ✅ PASS | gate unit-tested; prod binary starts w/ Secure cookie; dev unaffected |
| C | Notification outbox | DONE | ec2ca86 | ✅ PASS | 000007 round-trip; 20 live rows pending/new_inquiry; no reader |
| D | Documentation note | DONE | ec2ca86 | ✅ PASS | appended to 03-leads-and-inquiries.md |

## Commits

| Hash | Section | Description |
|------|---------|-------------|
| 2be3543 | A | in-memory per-IP rate limiting on login/register/inquiries/contact + lib/pq driver fix |
| c100eb2 | B | cookie safety predicate + fail-fast production startup gate |
| ec2ca86 | C-D | notification outbox (pending-only) + contact-message storage note |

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
