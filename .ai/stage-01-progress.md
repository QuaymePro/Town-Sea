# Stage-01 Progress Log

## Execution Status

| Section | Name | Status | Commit | Verified | Notes |
|---------|------|--------|--------|----------|-------|
| A | Database schema | DONE | 8016987 | ✅ PASS | 000002 migration up verified, users+sessions tables |
| B | sqlc queries | DONE | 8016987 | ✅ PASS | sqlc generate reproducible, internal/db generated |
| C | Registration | DONE | — | ✅ PASS | POST /api/v1/auth/register, argon2id, 409 duplicate, auto-login |
| D | Login | DONE | — | ✅ PASS | POST /api/v1/auth/login, generic invalid credentials, HttpOnly/SameSite=Lax |
| E | Logout | DONE | — | ✅ PASS | POST /api/v1/auth/logout deletes row, clears cookie |
| F | Session middleware / RBAC | DONE | — | ✅ PASS | Sliding 30d expiry, RequireRole, 401/403 correct |
| G | Admin user creation | DONE | — | ✅ PASS | POST /api/v1/admin/users admin-only, creates any role |
| H | Frontend auth UI | DONE | — | ✅ PASS | /register, /login, /admin/users, / shows auth state via /me |

## Commits

| Hash | Section | Description |
|------|---------|-------------|

## Deferred Items

- Password reset, email verification, MFA, rate limiting/lockout, granular permissions, multi-role

## Decisions

- Registration auto-logins (creates session immediately) — documented in 01-users-and-rbac.md
- Session token stored as SHA-256 hash (defense in depth); raw token only in cookie
- UUIDv7 for users.id via google/uuid in Go; sessions use token_hash PK not UUID
