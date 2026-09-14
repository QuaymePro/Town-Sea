-- Stage-12A: public agent profile queries. No auth required.

-- name: GetAgentBySlug :one
SELECT id, name, slug, bio, social_links, created_at
FROM users
WHERE slug = $1 AND role IN ('agent', 'admin') AND deactivated_at IS NULL
LIMIT 1;

-- name: GetAgentByID :one
SELECT id, name, slug, bio, social_links, created_at
FROM users
WHERE id = $1 AND role IN ('agent', 'admin') AND deactivated_at IS NULL
LIMIT 1;

-- name: CountPublishedByAgent :one
SELECT COUNT(*)::int AS count
FROM properties
WHERE agent_id = $1 AND status = 'published';

-- name: ListPublishedByAgent :many
SELECT id, agent_id, title, description, listing_type, status, property_type,
    price_amount, price_currency, bedrooms, bathrooms, area_value, area_unit,
    address_line, city, region, country, postal_code, latitude, longitude, features,
    created_at, updated_at, location
FROM properties
WHERE agent_id = $1 AND status = 'published'
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: SlugExists :one
SELECT EXISTS(SELECT 1 FROM users WHERE slug = $1) AS exists;

-- name: UpdateUserSlug :exec
UPDATE users SET slug = $2 WHERE id = $1;
