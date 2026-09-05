# Stage-01: Users, Sessions, and Role-Based Access Control

**Objective:** Establish a complete, verified, session-based authentication and RBAC foundation.

**Exit condition:** All sections A–H are marked `complete` in `.ai/stage-01-progress.md`, each with a verified commit, and all verification checks in Section 10 of the master execution prompt pass.

---

## A. Database Schema

| Criterion | Done looks like |
|---|---|
| `users` table | `id UUID PRIMARY KEY` (UUIDv7 generated in Go), `email TEXT UNIQUE` (case-insensitive via `lower(email)` unique index), `password_hash TEXT NOT NULL`, `role TEXT NOT NULL CHECK (role IN ('admin','agent','client'))`, `name TEXT NOT NULL`, `created_at TIMESTAMPTZ DEFAULT now()`, `updated_at TIMESTAMPTZ DEFAULT now()` |
| `sessions` table | `token_hash TEXT PRIMARY KEY` (SHA-256 hex of opaque token), `user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE`, `expires_at TIMESTAMPTZ NOT NULL`, `created_at TIMESTAMPTZ DEFAULT now()` — supports sliding 30-day expiry |
| Migrations | Versioned `000002_users_and_sessions.up.sql` / `.down.sql` under `db/migrations/`, reversible, follow existing golang-migrate convention |
| Identifiers | UUIDv7 for `users.id` via `github.com/google/uuid` in application code; session token is 32-byte crypto/rand opaque token, stored as SHA-256 hash |

## B. sqlc Queries

| Criterion | Done looks like |
|---|---|
| Create user | `CreateUser` inserts id, email, password_hash, role, name |
| Lookup user by email | `GetUserByEmail` case-insensitive (`WHERE lower(email)=lower($1)`) |
| Lookup user by id | `GetUserByID` |
| Create session | `CreateSession` inserts token_hash, user_id, expires_at |
| Lookup session by token | `GetSessionByTokenHash` joins sessions→users to return user+role+expiry; alternatively `GetSessionWithUser` |
| Update session expiry | `UpdateSessionExpiry` sets `expires_at = $2 WHERE token_hash=$1` |
| Delete session | `DeleteSession` by token_hash; also `DeleteSessionsByUserID` not required but allowed |
| Config | Uses existing `sqlc.yaml` at root, output `internal/db`, no second config; `sqlc generate` reproducible |

## C. Backend: Registration

| Criterion | Done looks like |
|---|---|
| Endpoint | `POST /api/v1/auth/register` public, accepts `{email,password,name}` JSON |
| Validation | `email` required and contains `@`, `password` >=8 chars, `name` required |
| Hashing | argon2id via `golang.org/x/crypto/argon2` with sane params (time=3, memory=64MB, threads=4, keyLen=32), never log password |
| Duplicate | Duplicate email rejected 409 with clear error, never overwrite |
| Role | Always `client`, no public way to set admin/agent |
| Auto-login | Registration auto-creates session and sets cookie (documented) — chosen for minimal friction |
| Response | Returns user `{id,email,name,role}` without password_hash |

## D. Backend: Login

| Criterion | Done looks like |
|---|---|
| Endpoint | `POST /api/v1/auth/login` public, accepts `{email,password}` |
| Verification | Verify argon2id hash; generic `invalid credentials` error for both unknown email and wrong password (no enumeration) |
| Session | On success, generate 32-byte random token, SHA-256 hash stored, raw token in `Set-Cookie: session_token=...; HttpOnly; Secure; SameSite=Lax; Path=/; Expires=...` |
| Cookie flags | HttpOnly always, Secure enabled unless `ENVIRONMENT=development` (documented exception), SameSite=Lax, Path=/ |
| Expiry | 30 days from now |

## E. Backend: Logout

| Criterion | Done looks like |
|---|---|
| Endpoint | `POST /api/v1/auth/logout` (requires valid session cookie) |
| Behavior | Deletes session row server-side by token_hash, clears cookie (`MaxAge=-1`) |
| Idempotency | If no session cookie or already expired, still clears cookie and returns 200 (not 401) — logout is best-effort |

## F. Backend: Session Middleware and Route Protection

| Criterion | Done looks like |
|---|---|
| Middleware | Reads `session_token` cookie, hashes with SHA-256, looks up session+user, rejects if missing/expired, refreshes `expires_at` to now+30d on successful resolution (sliding window) |
| Context | Attaches `user` (id,email,name,role) to Echo context for downstream handlers |
| Refresh | `UpdateSessionExpiry` called on each authenticated request; also refreshes cookie Expires |
| Route protection | Helper `RequireRole(allowed ...string)` middleware; usage: `adminOnly := group.Use(RequireRole("admin"))`; rejects 401 if unauthenticated, 403 if role not allowed |
| Error codes | 401 for missing/invalid/expired session, 403 for insufficient role |

## G. Backend: Admin User Creation

| Criterion | Done looks like |
|---|---|
| Endpoint | `POST /api/v1/admin/users` protected `RequireRole("admin")`, accepts `{email,password,name,role}` where role is one of admin/agent/client |
| Validation | Same password rules as registration; role must be valid enum |
| Response | Returns created user without password_hash |
| Frontend | Minimal Astro page `/admin/users` with form posting to admin endpoint (requires admin session) |

## H. Frontend: Minimal Auth UI

| Criterion | Done looks like |
|---|---|
| Pages | `/register` — registration form, `/login` — login form, `/` shows auth state, `/admin/users` — admin create-user form |
| Auth state | `GET /api/v1/auth/me` returns `{user}` if authenticated else 401; frontend/Layout fetches and shows "Logged in as X (role Y)" + Logout button |
| Cookie handling | Frontend never reads token directly; browser sends HttpOnly cookie automatically via `fetch(..., {credentials:'include'})` or form POST |
| Styling | Tailwind CSS, minimal but functional, not polished beyond Stage-01 needs |

---

## Security Notes (must be verified)

- Cookie flags HttpOnly, Secure (or documented dev exception), SameSite=Lax present in `Set-Cookie` header.
- Password hash stored as argon2id string (e.g. `$argon2id$v=19$m=65536,t=3,p=4$...`), not plaintext.
- Login failure returns generic message.
- Logout deletes row server-side (verified via DB query).
- Role middleware rejects client from admin routes.

## Deferred Items (must NOT be built)

- JWT, OAuth, MFA, password reset, email verification, granular permissions, multi-role, rate limiting/lockout, Property/Leads domain, ORM

## Verification Commands

```
make db-migrate                    # up
migrate -path db/migrations -database "$DATABASE_URL" down 1 && migrate ... up
sqlc generate && git diff --exit-code internal/db
go vet ./... && go build ./...
npm run build (frontend)
curl registration/login/logout/me/admin flows with cookie inspection
psql checks for password_hash format and session deletion
```
