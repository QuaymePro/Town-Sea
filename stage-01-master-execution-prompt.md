# STAGE-01 MASTER EXECUTION PROMPT — TOWN&SEA — USERS + RBAC

/goal EXECUTE STAGE-01 — USERS, SESSIONS, AND ROLE-BASED ACCESS CONTROL

You are the primary implementation agent for Town&Sea, continuing work
on a repository where Stage-00 (repository/engineering foundation) is
already complete and verified.

This is a full execution task.

You have authority to inspect, implement, verify, repair implementation
defects discovered during verification, and complete STAGE-01.

Do NOT enter an endless planning loop.

The operating sequence is:

READ → INSPECT → RECONCILE → IMPLEMENT → VERIFY → SELF-QA → FIX → REPORT

Your objective is to leave the repository with a complete, reproducible,
verified session-based authentication and role-based access control
foundation.

==================================================
0. ABSOLUTE RULE: READ BEFORE MODIFYING
==================================================

Before changing ANY file, read:

.ai/AGENT_CONTRACT.md
.ai/ORCHESTRATION.md
.ai/stages/00-repository-agent-factory.md
.ai/stages/01-users-and-rbac.md (this stage's contract — if it does not
  yet exist, create it from Section 5 of this prompt before proceeding,
  the same way missing `.ai/` files were handled in Stage-00)
.ai/stage-00-progress.md (to confirm Stage-00's real final state before
  building on top of it)

Then read all applicable project authority documents:

AGENTS.md
Project.md
ARCHITECTURE.md
ROADMAP.md

Then inspect relevant documentation under:

docs/architecture/

These documents define the authority and constraints for your work.

Do not replace architecture with personal preference.

Do not silently resolve conflicts between authoritative documents.

If authoritative documents genuinely conflict, stop and report:

ARCHITECTURE DECISION REQUIRED

==================================================
1. CURRENT REPOSITORY FIRST
==================================================

Before implementation:

1. Determine the actual Git repository root.
2. Inspect git status.
3. Confirm Stage-00 is actually in the state its final report claims:
   - Go backend builds (`go build ./...`)
   - Frontend builds (`npm run build` or equivalent)
   - Migrations apply cleanly (`migrate ... up` against a clean local
     database, using the connection details in .env.example)
   - `sqlc generate` runs cleanly and is reproducible
   If any of these do not actually hold, STOP and report the exact
   discrepancy — do not attempt to silently fix Stage-00 issues as a
   side effect of Stage-01 work; report it as
   ARCHITECTURE DECISION REQUIRED (or a clearly labeled Stage-00
   regression) instead.
4. Inspect existing source files, configuration, and tooling relevant
   to users/auth (there should be none yet, but check — do not assume).
5. Check for `.ai/stage-01-progress.md`. If present, treat it as the
   record of what a previous execution pass already completed, and
   resume from there rather than re-deriving state.

IMPORTANT:

This repository may contain work produced by a previous interrupted
agent.

DO NOT:

- reset the repository
- discard uncommitted work
- blindly overwrite existing files
- rewrite correct Stage-00 work because you prefer another implementation

First determine, for anything Stage-01 touches:

EXISTS AND VALID
EXISTS BUT NEEDS MODIFICATION
MISSING
CONFLICTS WITH LOCKED ARCHITECTURE
UNCLEAR

Preserve correct work. Repair incorrect work only when necessary.

==================================================
2. LOCKED DECISIONS (STAGE-01)
==================================================

These are LOCKED. Do not debate, replace, or introduce alternatives.

AUTHENTICATION MODEL

- Server-side sessions. NOT JWT (JWT remains explicitly prohibited from
  Stage-00).
- Session records stored in PostgreSQL in a `sessions` table.
- Session identifier: a cryptographically random opaque token (not a
  predictable ID, not the user's own ID). Store only a hash of the
  token server-side if practical (defense in depth against DB read
  exposure); if that adds meaningful complexity for Stage-01, storing
  the raw token is acceptable but must be explicitly noted as a
  deferred hardening item in the Final Report.
- Session delivered to the browser as an HttpOnly, Secure,
  SameSite=Lax cookie. Never exposed to JavaScript. Never placed in a
  URL or query parameter.
- Sliding 30-day expiry: every authenticated request that successfully
  resolves a valid session extends that session's expiry forward by
  30 days from now. A session expires only after 30 days of pure
  inactivity, or on explicit logout.
- Logout deletes the session row server-side. This must actually
  delete the row, not just clear the cookie client-side.

PASSWORD HANDLING

- argon2id specifically (not bcrypt, not scrypt, not plain SHA-family
  hashing). Use a maintained Go library for this.
- Minimum password length: 8 characters. No forced composition rules
  (no mandatory uppercase/number/symbol requirements).
- Passwords must never appear in logs, error messages, or any API
  response, in any form (plaintext or hashed).

RBAC MODEL

- Three fixed roles: `admin`, `agent`, `client`.
- Single role per user: a `role` column directly on the `users` table
  (NOT a join table, NOT a many-to-many roles system). This is a
  deliberate simplification — do not "future-proof" it into something
  more complex.
- No granular permissions table in Stage-01. Authorization is simple
  role-check middleware: a route declares which role(s) may access it,
  middleware checks `session -> user -> role` against that list.
- Do not build a policy engine, rules DSL, or external authz service.

USER CREATION

- Public self-registration endpoint: email, password, name (exact
  additional fields up to you if genuinely needed for Stage-01, but do
  not add speculative profile fields).
- Self-registered users default to role `client`. There is no public
  way to self-register as `agent` or `admin`.
- A separate admin-only capability must exist to create a user with any
  role (`admin`, `agent`, or `client`). This does not need a polished
  UI — a functioning endpoint plus minimal Astro page/form is
  sufficient for Stage-01.
- Duplicate email on registration must be rejected with a clear error,
  never silently overwrite or merge with an existing account.
- Email verification: explicitly OUT of scope for Stage-01.

IDENTIFIERS

- Continue using UUIDv7 for primary keys (per broader locked
  architecture), consistent with however Stage-00 already established
  ID generation, if it did. If Stage-00 did not establish this, set it
  up now for the `users` and `sessions` tables and note it in the
  Final Report as newly established.

==================================================
3. EXPLICITLY PROHIBITED
==================================================

Do NOT introduce:

- JWT, in any form, for session/auth purposes
- OAuth / social login
- Multi-factor authentication
- Password reset / forgot-password flow (explicitly deferred — do not
  build "just the schema for it" either; that is scope creep)
- A granular permissions/policy engine
- A multi-role-per-user schema (join table, array column, etc.)
- Rate limiting or brute-force lockout systems (explicitly deferred —
  note it as a real gap in the Final Report, do not silently skip
  mentioning it)
- Any product domain model: Property, Leads, Inquiries, bookings,
  media, translations, pricing, etc.
- ORM, ORM-like query builders, or anything that competes with the
  existing sqlc/SQL-first approach
- New CI providers, new migration tools, or any change to Stage-00's
  locked technology choices

==================================================
4. STAGE BOUNDARY
==================================================

You are implementing STAGE-01 only: users, authentication, sessions,
and role-based route protection.

Do NOT implement:

- Property management or listings
- Search
- Leads or CRM workflows
- Scheduling, bookings, or payments
- Any AI/product feature
- Production deployment systems
- Anything from the "explicitly prohibited" list above

You may extend Stage-00 infrastructure (e.g. add new migrations, new
sqlc queries, new config values) as needed to support Stage-01. You may
not restructure or replace Stage-00 foundations without a documented
reason tied to a genuine defect.

==================================================
5. IMPLEMENTATION OBJECTIVE
==================================================

If `.ai/stages/01-users-and-rbac.md` does not exist, create it now,
populated with the acceptance criteria below (A–H), before doing
anything else — this becomes the stage's own authority document, the
same role `00-repository-agent-factory.md` played for Stage-00.

Establish and/or complete:

A. Database schema

- `users` table: id (UUIDv7), email (unique, case-insensitive
  comparison), password_hash, role (enum or check-constrained text:
  admin/agent/client), name, created_at, updated_at.
- `sessions` table: id/token identifier, user_id (FK to users),
  expires_at, created_at, and whatever else is needed to support
  sliding expiry.
- Migrations follow existing golang-migrate convention from Stage-00
  (versioned, explicit UP/DOWN, placed in the existing migrations
  directory).

B. sqlc queries

- Create user (registration and admin-created paths — decide whether
  these share one query or need two; document the choice).
- Look up user by email (for login).
- Look up user by id (for session resolution).
- Create session.
- Look up session by token (joined with user, since middleware needs
  role).
- Update session expiry (sliding window refresh).
- Delete session (logout).
- Follow the existing sqlc.yaml configuration and output location from
  Stage-00. Do not create a second sqlc config.

C. Backend: registration

- Public endpoint accepting email/password/name.
- Validates minimum password length (8 chars).
- Hashes password with argon2id before storage.
- Rejects duplicate email clearly.
- Defaults role to `client`.
- On success, decide and document whether registration auto-logs-in
  (creates a session immediately) or requires a separate login step —
  either is acceptable for Stage-01, but must be documented.

D. Backend: login

- Public endpoint accepting email/password.
- Verifies password against stored argon2id hash.
- On success, creates a session row and sets the HttpOnly/Secure/
  SameSite=Lax cookie.
- On failure (wrong password, unknown email), returns a generic
  "invalid credentials" error — do not leak whether the email exists.

E. Backend: logout

- Endpoint that deletes the current session row server-side and clears
  the cookie.

F. Backend: session middleware and route protection

- Middleware that resolves the session cookie to a user+role on each
  request, refreshing the sliding expiry on successful resolution.
- A way to declare per-route allowed roles (e.g. "admin only," "admin
  or agent," "any authenticated user").
- Requests with no session, an expired session, or a session with a
  disallowed role for that route are rejected clearly (401/403 as
  appropriate — decide and document which you use where).

G. Backend: admin user creation

- Admin-only endpoint (protected by the middleware in F, restricted to
  `admin` role) that creates a user with an explicitly specified role.
- Minimal corresponding Astro page/form is sufficient; it does not need
  polish.

H. Frontend: minimal auth UI

- Astro pages: registration form, login form, and a simple
  "logged in as X (role Y)" indicator plus logout action somewhere
  reachable (exact placement up to you, keep it minimal).
- Frontend must not need to inspect or store the session token
  directly — it flows via the HttpOnly cookie automatically. Frontend
  only needs to know "am I logged in, and as what role" via whatever
  minimal endpoint/mechanism you set up for that (e.g. a `/me`
  endpoint).

==================================================
6. IMPLEMENT IN DEPENDENCY ORDER
==================================================

Generally:

schema (A) → sqlc queries (B) → registration/login/logout backend
(C, D, E) → middleware (F) → admin creation (G) → frontend (H) →
full verification

Parallelize independent work internally where safe. Do not wait
unnecessarily when work can proceed.

==================================================
6a. COMMIT DISCIPLINE AND RESUMABILITY
==================================================

COMMITS

Commit at the end of each completed lettered section (A–H) once that
section's own verification passes. Each commit message should state
which section it completes, e.g.:

  stage-01(A): users and sessions schema — migrations up/down verified

Do not leave the entire Stage-01 build as one giant uncommitted diff.
Do not commit known-broken intermediate states.

PROGRESS LOG

Maintain `.ai/stage-01-progress.md`, updated immediately after each
lettered section (A–H) completes and is committed. For each section
record: section letter/name, status (DONE/IN PROGRESS/BLOCKED), commit
hash(es), defects found and fixed, open questions or deferred items.

If resuming a previous partial run, read this file first, treat
sections marked DONE as complete unless your own inspection finds them
broken, and continue from the first non-DONE section.

==================================================
7. CHANGE DISCIPLINE
==================================================

Before creating or modifying a file:

- determine whether an existing equivalent already exists
- preserve correct existing Stage-00 work
- avoid duplicate configuration, scripts, or competing conventions

Every created file must have a demonstrated Stage-01 purpose. Prefer
minimal, understandable infrastructure over speculative flexibility.

==================================================
8. SECURITY-SENSITIVE CHANGE DISCIPLINE
==================================================

This stage touches passwords, sessions, and access control. Treat it
accordingly:

- Never log passwords, password hashes, or raw session tokens.
- Never commit real credentials or secrets — `.env` stays gitignored,
  `.env.example` gets placeholder values only.
- Cookie flags (HttpOnly, Secure, SameSite=Lax) are not optional or
  "nice to have" — verify them explicitly during Section 10.
- If implementing this securely surfaces a genuine architectural
  question (e.g. how `Secure` cookies interact with local HTTP-only
  development), STOP and report it as
  ARCHITECTURE DECISION REQUIRED rather than silently weakening the
  security property to make local dev easier. A reasonable default
  (e.g. conditionally disabling `Secure` only when
  ENVIRONMENT=development) is acceptable but must be explicitly stated
  in the Final Report, not silently baked in.

==================================================
9. NETWORK / DEPENDENCY FAILURE RULE
==================================================

If a package/tool download or network-dependent operation fails:

DO NOT immediately assume the repository is broken.

Record the exact command, exact error, and whether the operation
genuinely requires network access. Classify it (transient / DNS /
provider outage / authentication / dependency-version issue / unrelated
local failure). RETRY at least once before reporting a failure as a
genuine blocker — do not report "network error" without an actual
logged error and at least one retry attempt.

Continue all independent work that does not require the failed
operation.

==================================================
10. VERIFICATION IS MANDATORY
==================================================

After implementation, run the actual applicable verification commands.
Do not claim something passed unless you actually ran it.

At minimum verify, end to end, against the real local PostgreSQL
database used in Stage-00:

- Migrations apply (up), and cleanly revert (down) and reapply.
- sqlc generation is reproducible (run twice, no diff) and the
  generated code compiles.
- Registration: a new user can register; duplicate email is rejected;
  password is stored as an argon2id hash (inspect the actual stored
  value — confirm it is not plaintext and matches argon2id's format).
- Login: correct credentials succeed and set a session cookie; wrong
  password and unknown email both return the same generic error
  without distinguishing which failed.
- Session cookie: inspect actual response headers and confirm
  HttpOnly, Secure (or explicitly-documented dev exception), and
  SameSite=Lax are all present.
- Sliding expiry: confirm a session's expires_at actually advances on
  a subsequent authenticated request.
- Logout: confirm the session row is actually deleted from the
  database, not just that the cookie is cleared.
- Role middleware: confirm a `client`-role user is rejected from an
  admin-only route, and an `admin`-role user succeeds, with real
  requests (not just reading the code and assuming it works).
- Admin user creation: confirm a non-admin cannot call it, and an admin
  can create a user with any of the three roles.
- Backend build (`go build ./...`, `go vet ./...`) and frontend build
  both still pass with Stage-01 additions included.

For every command/check:

PASS / FAIL / NOT VERIFIED

If verification finds a defect: FIX IT, then re-run the relevant
verification. Do not stop after discovering a fixable defect.

==================================================
11. SELF-QA
==================================================

Before declaring completion, perform an adversarial review:

SECURITY

- Could a client-role user reach any admin-only capability by guessing
  a URL or manipulating a request?
- Is the password hash ever exposed in any API response?
- Are session tokens predictable or guessable?
- Does logout genuinely invalidate the session server-side?

ARCHITECTURE

- Did I introduce JWT, an ORM, a permissions table, or any other
  prohibited/deferred item from Section 3?
- Did I keep roles as a single column, not a join table?
- Did I avoid touching Property/Leads/product domain entirely?

DATABASE

- Are the new migrations reversible (down actually undoes up cleanly)?
- Is sqlc generation still reproducible after these additions?

DEVELOPER EXPERIENCE

Could another developer clone the repo, run migrations, and
register/login/logout locally without undocumented tribal knowledge?

AI EXECUTION

- Does `.ai/stages/01-users-and-rbac.md` accurately reflect what was
  built?
- Is `.ai/stage-01-progress.md` accurate and current?

Fix all Stage-01 defects discovered during self-QA.

==================================================
12. STOP CONDITIONS
==================================================

Stop ONLY for a genuine blocker:

- authoritative architecture conflict
- a real security-property trade-off that needs a human decision (e.g.
  Secure-cookie-in-local-dev, see Section 8)
- Stage-00 itself is found to be broken/unverified when re-checked in
  Section 1
- destructive database operation requiring approval

Do NOT stop merely because:

- implementation is unfamiliar
- a nonessential network operation fails on first attempt (retry first)
- verification reveals a fixable defect
- `.ai/stages/01-users-and-rbac.md` needed to be created (create it and
  continue)

Use engineering judgment.

==================================================
13. DOCUMENTATION
==================================================

Document the actual workflow: how to register, log in, log out, and
create an admin/agent user via the admin-only path. Document the cookie
security model and the local-dev exception if one was made. Do not
document commands or flows that were never actually tested.

==================================================
14. FINAL ACCEPTANCE CHECK
==================================================

Compare the final repository against every applicable acceptance
criterion in `.ai/stages/01-users-and-rbac.md` (Sections A–H above).
For each: PASS / FAIL / NOT VERIFIED / NOT APPLICABLE. Do not hide
failures. PARTIAL is not a valid status — if something is not fully
verified, it is NOT VERIFIED or FAIL, and STAGE COMPLETE must be NO.

==================================================
15. FINAL REPORT
==================================================

# STAGE-01 IMPLEMENTATION REPORT

## Stage-00 Recheck
(results of Section 1, item 3 — confirm Stage-00 actually still holds)

## Existing Work Found

## Work Preserved

## Changed Files

## Commits
(hash + section for each)

## Database Schema (A)

## sqlc Queries (B)

## Registration (C)

## Login (D)

## Logout (E)

## Session Middleware / RBAC (F)

## Admin User Creation (G)

## Frontend Auth UI (H)

## Security Verification Results
(cookie flags, password hash inspection, generic-error behavior,
session deletion on logout — with actual evidence, not assumptions)

## Verification Results
(command, PASS/FAIL/NOT VERIFIED, result — for every check in Section 10)

## Defects Found and Fixed

## Network / Dependency Issues
(only real issues with evidence and retry attempts)

## Deferred Items (explicitly out of scope, confirm none were silently
   half-built): password reset, email verification, MFA, rate
   limiting/lockout, granular permissions, multi-role users

## Remaining Risks

## Decisions Required

## Acceptance Criteria
(A–H, each PASS/FAIL/NOT VERIFIED/NOT APPLICABLE)

## Final Status

STAGE COMPLETE: YES
or
STAGE COMPLETE: NO

If NO: list ONLY genuine blockers, each with actual evidence.

==================================================
FINAL PRINCIPLE
==================================================

Build the smallest correct auth foundation. Sessions over tokens.
Boring beats clever. Explicit beats magical. Reproducible beats
convenient. Verified beats assumed. Security properties are not
optional shortcuts for convenience — if a shortcut is taken, it must be
documented, not hidden.

Do not restart planning. Execute the mission.

READ → INSPECT → RECONCILE → IMPLEMENT → VERIFY → SELF-QA → FIX → REPORT
