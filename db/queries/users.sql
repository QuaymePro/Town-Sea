-- name: CreateUser :one
INSERT INTO users (id, email, password_hash, role, name)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, email, password_hash, role, name, created_at, updated_at, deactivated_at, slug, bio, social_links;

-- name: GetUserByEmail :one
SELECT id, email, password_hash, role, name, created_at, updated_at, deactivated_at, slug, bio, social_links
FROM users
WHERE lower(email) = lower($1)
LIMIT 1;

-- name: GetUserByID :one
SELECT id, email, password_hash, role, name, created_at, updated_at, deactivated_at, slug, bio, social_links
FROM users
WHERE id = $1
LIMIT 1;
