# Stage-01 Progress Log

## Execution Status

| Section | Name | Status | Commit | Verified | Notes |
|---------|------|--------|--------|----------|-------|
| A | Database schema | DONE | — | ✅ PASS | 000002 migration up verified, users+sessions tables |
| B | sqlc queries | DONE | — | ✅ PASS | sqlc generate reproducible, internal/db generated |
| C | Registration | PENDING | — | — |  |
| D | Login | PENDING | — | — |  |
| E | Logout | PENDING | — | — |  |
| F | Session middleware / RBAC | PENDING | — | — |  |
| G | Admin user creation | PENDING | — | — |  |
| H | Frontend auth UI | PENDING | — | — |  |

## Commits

| Hash | Section | Description |
|------|---------|-------------|

## Deferred Items

- Password reset, email verification, MFA, rate limiting/lockout, granular permissions, multi-role

## Decisions

- Registration auto-logins (creates session immediately) — documented in 01-users-and-rbac.md
- Session token stored as SHA-256 hash (defense in depth); raw token only in cookie
- UUIDv7 for users.id via google/uuid in Go; sessions use token_hash PK not UUID
