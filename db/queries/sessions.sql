-- name: CreateSession :one
INSERT INTO sessions (token_hash, user_id, expires_at)
VALUES ($1, $2, $3)
RETURNING token_hash, user_id, expires_at, created_at;

-- name: GetSessionByTokenHash :one
SELECT
    s.token_hash,
    s.user_id,
    s.expires_at,
    s.created_at,
    u.id   AS user_id_fk,
    u.email,
    u.password_hash,
    u.role,
    u.name,
    u.created_at AS user_created_at,
    u.updated_at AS user_updated_at,
    u.deactivated_at,
    u.slug,
    u.bio,
    u.social_links
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1
LIMIT 1;

-- name: UpdateSessionExpiry :exec
UPDATE sessions
SET expires_at = $2
WHERE token_hash = $1;

-- name: DeleteSession :exec
DELETE FROM sessions
WHERE token_hash = $1;

-- name: GetSessionByTokenHashRaw :one
SELECT token_hash, user_id, expires_at, created_at
FROM sessions
WHERE token_hash = $1
LIMIT 1;
