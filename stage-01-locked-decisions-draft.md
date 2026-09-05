# STAGE-01 — USERS + RBAC — LOCKED DECISIONS & SPEC

## Status: LOCKED

---

## 1. Locked decisions carried over from Stage-00 (unchanged)

- Backend: Go + Echo
- Frontend: Astro + TypeScript + Tailwind CSS
- Database: PostgreSQL, SQL-first, sqlc, no ORM
- Migrations: golang-migrate/migrate, versioned UP/DOWN
- CI: GitHub Actions
- No Docker/Kubernetes requirement
- No JWT (explicit prior prohibition) → **auth must be session-based**

## 2. New Stage-01 locked decisions

### Authentication model
- **Server-side sessions**, not JWT.
- Session record stored in PostgreSQL (a `sessions` table), keyed by a
  random opaque session ID.
- Session ID delivered to the browser as an **HttpOnly, Secure,
  SameSite=Lax cookie**. Never exposed to JS, never sent in a URL.
- Sessions use a **sliding 30-day expiry**: each authenticated request
  refreshes the session's expiry forward. A session only truly dies if
  30 days pass with zero activity, or on explicit logout.
- Logout = delete the session row server-side (this is exactly why we
  avoided JWT — trivial, real revocation).

### Password handling
- **argon2id** for password hashing (via a maintained Go library —
  e.g. `golang.org/x/crypto/argon2` wrapped with sane parameters, or
  a package like `alexedwards/argon2id` that handles encoding/salting
  cleanly). Exact library choice left to the agent, but must be
  argon2id specifically, not bcrypt/scrypt.
- Minimum password length enforced server-side (recommend 8 chars
  minimum — flag if you want stricter).
- Passwords never logged, never returned in any API response, even
  hashed.

### RBAC model — simple fixed roles
- A small, fixed enum of roles for Stage-01: **admin, agent, client**.
- No granular permissions table yet (deferred — can be added in a
  later stage without breaking this one, since roles will live in
  their own column/table).
- **Single role per user**: a `role` column directly on the `users`
  table (not a join table). Simpler for Stage-01; a future stage can
  migrate to multi-role if ever needed, but that's explicitly deferred.
- Authorization = simple middleware checking `session.user.role`
  against an allowed-roles list per route. No policy engine, no
  external authz service — consistent with "boring beats clever."

### User creation — self-registration
- Public signup endpoint/form: email + password (+ name).
- New self-registered users default to role **client** (agents/admins
  are not self-serve — they'd be created by an existing admin, which
  is a capability Stage-01 should include: an admin-only "create user
  with role X" path, even if the UI for it is minimal).
- Email verification: **not** in Stage-01 scope unless you want it now
  — recommend deferring (adds email-sending infra, a whole separate
  concern) unless you have a strong reason to require it immediately.
- Duplicate email → clear rejection, not silent overwrite.

#- Minimum password length: **8 characters**, no forced
  uppercase/number/symbol complexity rules (current NIST guidance
  favors length over composition rules).

## What Stage-01 explicitly does NOT include
(consistent with Stage-00's stage-boundary discipline)
- Granular permissions/policy engine
- Email verification
- Password reset / forgot-password flow (deferred — no email-sending
  infrastructure needed for this stage; can be added later without
  reshaping the users/sessions/roles schema)
- OAuth/social login
- Multi-factor authentication
- Property, Leads, Inquiries, or any other product domain model
- Rate limiting / brute-force lockout (a real gap for production
  readiness, explicitly deferred rather than silently forgotten —
  should be picked up in a hardening stage before going live)

## 3. Summary of what's now locked
- Sessions: server-side, PostgreSQL-backed, HttpOnly/Secure/SameSite=Lax
  cookie, sliding 30-day expiry.
- Passwords: argon2id, 8-char minimum, no composition rules.
- Roles: single role per user (admin / agent / client), plain column,
  no permissions table yet.
- Signup: public self-registration defaults to `client`; admin-only
  path exists to create users with any role.
- Password reset: explicitly out of scope for Stage-01.

This doc is now locked. Proceeding to write the Stage-01 master
execution prompt.
