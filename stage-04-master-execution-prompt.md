# STAGE-04 MASTER EXECUTION PROMPT — TOWN&SEA — HARDENING

/goal EXECUTE STAGE-04 — RATE LIMITING, COOKIE SAFETY, NOTIFICATION
GROUNDWORK

You are the primary implementation agent for Town&Sea, continuing work
on a repository where Stage-00 through Stage-03 are complete and
verified, including real GitHub Actions CI runs.

This is a full execution task. READ → INSPECT → RECONCILE → IMPLEMENT →
VERIFY → SELF-QA → FIX → REPORT. Do NOT enter an endless planning loop.

This is a HARDENING stage, not a product-feature stage. It touches
existing endpoints and adds infrastructure-adjacent safety nets. Scope
discipline matters more than usual here — it would be easy to
over-build any of these three pieces.

==================================================
0. ABSOLUTE RULE: READ BEFORE MODIFYING
==================================================

Before changing ANY file, read:

.ai/AGENT_CONTRACT.md, .ai/ORCHESTRATION.md,
.ai/stages/00-repository-agent-factory.md,
.ai/stages/01-users-and-rbac.md, .ai/stages/02-property-aggregate.md,
.ai/stages/03-leads-and-inquiries.md,
.ai/stage-00-progress.md through .ai/stage-03-progress.md
.ai/stages/04-hardening.md (this stage's contract — if it does not yet
  exist, create it now from Section 5 before proceeding)

Then AGENTS.md, Project.md, ARCHITECTURE.md, ROADMAP.md,
docs/architecture/, REEDS-md-stack/ if present.

If authoritative documents genuinely conflict, stop and report:
ARCHITECTURE DECISION REQUIRED.

==================================================
1. CURRENT REPOSITORY FIRST — REAL RECHECK, NOT ASSUMED
==================================================

1. Confirm repo root, `go build ./...`, `go vet ./...` pass.
2. `npm ci && npx astro build` completes to full completion (no
   substituting `--version` — this exact shortcut got a prior report
   rejected twice).
3. Migrations apply cleanly; Stage-01/02/03 tables all present and
   queryable.
4. `sqlc generate` reproducible.
5. Run at least one real request each against: login (Stage-01),
   property inquiry creation (Stage-02/03), lead visibility (Stage-03)
   — confirm the foundation actually works now, not just per prior
   reports.
6. Check `.ai/stage-04-progress.md`; resume if present.

If anything doesn't hold, STOP and report as a regression before
proceeding.

==================================================
2. LOCKED DECISIONS (STAGE-04)
==================================================

RATE LIMITING — IN-MEMORY, NO REDIS

- This was explicitly reconsidered and reaffirmed: NO Redis, NO new
  infrastructure dependency. In-memory only. Do not raise this as an
  open question — it is closed.
- Per-IP limiting (token-bucket or sliding-window — your choice,
  document it) applied to: POST /auth/login, POST /auth/register,
  POST /inquiries, POST /leads (or /contact, whatever Stage-03 named
  it — check and use the actual route).
- Exceeding the limit → 429 Too Many Requests with a clear JSON error
  body (consistent with existing error response shape used elsewhere
  in the codebase — check Stage-01/03 handlers for the pattern and
  match it, don't invent a new error format).
- Choose limits that won't block a legitimate single user in normal
  usage (e.g. something in the range of "a handful of attempts per
  minute" for login, similarly reasonable for the write endpoints) —
  document the exact numbers chosen and the reasoning.
- IP extraction: check X-Forwarded-For first (for eventual reverse-
  proxy deployment), fall back to the direct connection's RemoteAddr.
  Document this clearly — it doesn't need to be exhaustive/bulletproof
  against IP spoofing, just not naively broken for the deployment
  topology this project will realistically use.
- This is global middleware applied to specific routes, not a
  per-user/per-account limiter — do not build user-account lockout
  logic, that's a different (and currently out-of-scope) feature.

COOKIE SAFETY — FAIL-FAST AT STARTUP

- At server startup (before listening for connections), check: if the
  environment is configured as production (whatever exact config value
  Stage-01 used for ENVIRONMENT, check internal/config or wherever it
  lives) AND the code path determining the cookie's Secure flag would
  evaluate to false, the server must exit immediately with a clear,
  actionable log message (e.g. "FATAL: ENVIRONMENT=production but
  session cookies would not be marked Secure — refusing to start.
  Check [specific config/env var] configuration.").
- This must not affect local development at all — verify
  ENVIRONMENT=development (or unset) still starts normally with the
  existing dev cookie behavior unchanged.
- This is a startup-time exit, not a per-request runtime check or a
  silent log-and-continue warning — the locked decision specifically
  requires refusing to start, not just warning.

NOTIFICATION GROUNDWORK — SCHEMA + HOOKS ONLY, NO SENDING

- `notification_outbox` table: id (UUIDv7), recipient_user_id (FK to
  users), event_type (text, e.g. 'new_lead', 'new_inquiry'), payload
  (JSONB), status (CHECK-constrained: pending/sent/failed, default
  pending), created_at.
- When Stage-03's lead-creation-via-property-inquiry logic assigns a
  Lead to an agent, insert a row here (recipient = that agent,
  event_type='new_inquiry' or 'new_lead' as fits, payload containing
  relevant IDs). Decide and document whether general contact-us
  (unassigned leads) also writes a row (e.g. recipient = some admin,
  or no row at all until assigned) — either is acceptable, document
  the choice.
- Do NOT implement: SMTP integration, any email provider, a background
  worker/cron/poller that reads and processes this table, retry logic,
  or anything that moves a row's status away from 'pending'. The table
  exists and gets written to; nothing reads/processes it yet. If you
  find yourself writing code that sends anything anywhere, stop — that
  is out of scope for this stage.
- This must be explicitly and clearly distinguished in the Final
  Report from "notifications are implemented" — they are NOT. Only
  the write-side groundwork is.

DOCUMENTATION NOTE (no code change)

- Add a brief note (in `.ai/stages/04-hardening.md` or appended to
  Stage-03's doc) acknowledging that general contact-us messages live
  on a NULL-property_id Inquiry row, flagged for reconsideration if a
  dedicated lead-activity/notes feature is ever built. This requires
  no schema change — it is a documentation action only.

==================================================
3. EXPLICITLY PROHIBITED
==================================================

Do NOT introduce:

- Redis, or any new external infrastructure dependency
- Actual email/SMS sending, SMTP integration, or any provider
  credentials/config
- A background worker, cron job, or poller of any kind
- CAPTCHA
- User-account-level lockout (as distinct from IP-based rate limiting)
- Any change to Lead/Inquiry/Property domain logic beyond the outbox
  write-hook points
- Any product feature — this stage is infrastructure/hardening only
- Any change to previously locked/prohibited items from earlier stages

==================================================
4. STAGE BOUNDARY
==================================================

Rate limiting middleware, the startup cookie-safety check, and the
notification outbox table + write hooks. Nothing else.

==================================================
5. IMPLEMENTATION OBJECTIVE
==================================================

If `.ai/stages/04-hardening.md` does not exist, create it now from
criteria A–D below.

A. Rate limiting middleware
- Implemented, applied to the four routes listed in Section 2.
- Returns 429 with clear error body on exceed.
- Does not affect any other route's behavior.

B. Cookie safety startup check
- Implemented in server startup path, before listening begins.
- Fails fast with a clear message when misconfigured for production.
- Verified not to affect development startup.

C. Notification outbox
- `notification_outbox` table created via migration, reversible.
- Write hooks added at the documented trigger points from Section 2.
- No read/processing/sending logic added.

D. Documentation note
- Contact-message storage note added per Section 2.

==================================================
6. IMPLEMENT IN DEPENDENCY ORDER
==================================================

These three pieces (A, B, C) are largely independent of each other —
implement and verify each separately rather than tangling them
together. D can happen alongside any of them.

==================================================
6a. COMMIT DISCIPLINE AND RESUMABILITY
==================================================

Commit per completed lettered section, e.g.:

  stage-04(A): in-memory rate limiting on auth/inquiry/contact routes

Maintain `.ai/stage-04-progress.md` after each section.

==================================================
7. CHANGE DISCIPLINE
==================================================

Reuse existing middleware patterns, error response shapes, and config
loading from prior stages rather than inventing new ones. This stage
should feel like a natural extension of existing code style, not a
foreign addition.

==================================================
8. SCOPE DISCIPLINE (SPECIFIC TO THIS STAGE)
==================================================

Hardening stages are prone to scope creep because "while I'm in here"
temptations are strong (e.g. "might as well add email sending since
I'm touching the outbox," "might as well add per-account lockout since
I'm touching rate limiting"). Resist this explicitly. If a genuinely
good idea occurs to you that isn't in Section 2's locked decisions,
note it in "Decisions Required" in the Final Report rather than
building it.

==================================================
9. NETWORK / DEPENDENCY FAILURE RULE
==================================================

Record exact command/error, classify, retry once before reporting a
genuine blocker.

==================================================
10. VERIFICATION IS MANDATORY
==================================================

Do not claim something passed unless actually run. At minimum:

- Migrations up/down/up clean for the new outbox table.
- Rate limiting: send requests past the configured limit against each
  of the four protected routes and confirm 429 is actually returned
  (real requests, not code review) — and confirm a request count
  *under* the limit still succeeds normally (don't just prove it
  blocks, prove it doesn't over-block).
- Cookie safety: actually set ENVIRONMENT to whatever value represents
  production with a config that would produce an insecure cookie, and
  confirm the server actually refuses to start with a clear message.
  Then confirm development startup is completely unaffected.
- Notification outbox: submit a property inquiry that results in an
  agent assignment (per Stage-03 logic) and confirm a real row appears
  in notification_outbox with correct recipient_user_id, event_type,
  and payload — checked directly in the database, not assumed.
- Confirm nothing was added that sends anything anywhere (no SMTP
  config, no outbound network calls introduced).
- `go build ./...`, `go vet ./...`, `npx astro build` (if frontend
  touched at all — likely minimal/no changes this stage) all pass.
- **GitHub Actions**: check the actual Actions tab after pushing. If
  you cannot access it (private repo, no CLI auth — the same
  limitation correctly handled honestly in Stages 02 and 03), say so
  plainly and ask the user to confirm. Do not guess or assume green.

For every check: PASS / FAIL / NOT VERIFIED. Fix defects, re-verify.

==================================================
11. SELF-QA
==================================================

RATE LIMITING
- Does the limiter actually reset after its time window (not
  permanently blocking after one burst)?
- Would a legitimate user submitting one inquiry ever get blocked
  under normal conditions?
- Is the limiter scoped per-IP correctly, not accidentally global
  across all traffic?

COOKIE SAFETY
- Does the check actually run before the server starts accepting
  connections (not after, not racing with startup)?
- Is the failure message actually clear enough for a future deployer
  to understand and fix?

NOTIFICATION OUTBOX
- Did I accidentally build anything that reads or processes the
  outbox? If so, remove it — that's out of scope.
- Is the payload JSONB actually useful (contains the IDs needed to act
  on the notification later), or just a placeholder?

SCOPE
- Did I introduce Redis, SMTP, CAPTCHA, or account lockout anywhere,
  even partially?
- Did I touch any Lead/Inquiry/Property domain logic beyond the
  minimal outbox write-hook?

AI EXECUTION
- Does `.ai/stages/04-hardening.md` reflect what was built?
- Is `.ai/stage-04-progress.md` accurate and current?

Fix all defects found during self-QA.

==================================================
12. STOP CONDITIONS
==================================================

Stop ONLY for genuine blockers: architecture conflict, Stage-00/01/02/
03 found broken on recheck, destructive DB operation requiring
approval, or a genuine ambiguity in where an outbox hook should fire
that needs a human product decision.

Do NOT stop for: unfamiliar implementation, a nonessential network
failure on first attempt (retry first), a fixable verification defect,
or needing to create `.ai/stages/04-hardening.md`.

==================================================
13. DOCUMENTATION
==================================================

Document: what rate limits were chosen and why, how the cookie
safety check works and what triggers it, what the outbox table is for
and explicitly that nothing processes it yet, and the contact-message
storage note from Section 2.

==================================================
14. FINAL ACCEPTANCE CHECK
==================================================

Compare against `.ai/stages/04-hardening.md` (A–D). PASS/FAIL/NOT
VERIFIED/NOT APPLICABLE. PARTIAL is invalid.

==================================================
15. FINAL REPORT
==================================================

# STAGE-04 IMPLEMENTATION REPORT

## Stage-00/01/02/03 Recheck (real evidence)
## Existing Work Found / Preserved
## Changed Files
## Commits (hash + section)

## Rate Limiting (A)
(exact limits chosen, routes covered, real over-limit and under-limit
test evidence)

## Cookie Safety Startup Check (B)
(real misconfiguration test showing refusal to start, real dev-mode
test showing unaffected startup)

## Notification Outbox (C)
(real DB row evidence from a triggering action, explicit confirmation
nothing reads/sends)

## Documentation Note (D)

## Verification Results (every Section 10 check, with evidence)

## GitHub Actions Result
(actual status if checkable, or an honest "cannot verify, please
confirm" if not)

## Defects Found and Fixed
## Network / Dependency Issues
## Deferred Items (confirm none silently half-built): actual email
   sending, Redis, CAPTCHA, account lockout, outbox processing
## Remaining Risks
## Decisions Required (including any "good idea but out of scope"
   notes per Section 8)
## Acceptance Criteria (A–D)

## Final Status

STAGE COMPLETE: YES
or
STAGE COMPLETE: NO

If NO: only genuine blockers, with evidence.

==================================================
FINAL PRINCIPLE
==================================================

This stage closes real, previously-flagged gaps — it does not open new
ones. No new infrastructure. No scope creep disguised as thoroughness.
Verified beats assumed, including CI, including an honest "I can't
check this" when that's the truth.

READ → INSPECT → RECONCILE → IMPLEMENT → VERIFY → SELF-QA → FIX → REPORT
