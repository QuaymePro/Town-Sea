-- name: CreateUser :one
INSERT INTO users (id, email, password_hash, role, name)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, email, password_hash, role, name, created_at, updated_at, deactivated_at, slug, bio, social_links, avatar_url;

-- name: GetUserByEmail :one
SELECT id, email, password_hash, role, name, created_at, updated_at, deactivated_at, slug, bio, social_links, avatar_url
FROM users
WHERE lower(email) = lower($1)
LIMIT 1;

-- name: GetUserByID :one
SELECT id, email, password_hash, role, name, created_at, updated_at, deactivated_at, slug, bio, social_links, avatar_url
FROM users
WHERE id = $1
LIMIT 1;

-- name: UpdateUserProfile :exec
UPDATE users
SET name = $2, bio = $3, social_links = $4, updated_at = NOW()
WHERE id = $1;

-- name: UpdateUserSlug :exec
UPDATE users SET slug = $2, updated_at = NOW() WHERE id = $1;

-- name: UpdateUserAvatar :exec
UPDATE users SET avatar_url = $2, updated_at = NOW() WHERE id = $1;

-- name: InsertSlugRedirect :exec
INSERT INTO slug_redirects (old_slug, user_id, expires_at)
VALUES ($1, $2, $3)
ON CONFLICT (old_slug) DO UPDATE
SET user_id = EXCLUDED.user_id, expires_at = EXCLUDED.expires_at, created_at = NOW();

-- name: GetSlugRedirect :one
SELECT old_slug, user_id, created_at, expires_at
FROM slug_redirects
WHERE old_slug = $1;

-- name: DeleteSlugRedirect :exec
DELETE FROM slug_redirects WHERE old_slug = $1;

-- name: CleanupExpiredRedirects :exec
DELETE FROM slug_redirects WHERE expires_at < NOW();
