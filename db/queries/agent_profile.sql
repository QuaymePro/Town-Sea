-- Stage-12A: public agent profile queries. No auth required.

-- name: GetAgentBySlug :one
SELECT id, name, slug, bio, social_links, created_at, avatar_url
FROM users
WHERE slug = $1 AND role IN ('agent', 'admin') AND deactivated_at IS NULL
LIMIT 1;

-- name: GetAgentByID :one
SELECT id, name, slug, bio, social_links, created_at, avatar_url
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
    created_at, updated_at, location, featured
FROM properties
WHERE agent_id = $1 AND status = 'published'
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: SlugExists :one
SELECT EXISTS(SELECT 1 FROM users WHERE slug = $1) AS exists;

-- Stage-12B: agent directory — agents with at least one published listing.

-- name: ListAgentsDirectory :many
SELECT u.id, u.name, u.slug, u.bio, u.avatar_url, u.created_at,
       COUNT(p.id)::int AS listing_count
FROM users u
INNER JOIN properties p ON p.agent_id = u.id AND p.status = 'published'
WHERE u.role IN ('agent', 'admin') AND u.deactivated_at IS NULL
  AND ($1::text = '' OR u.name ILIKE '%' || $1 || '%')
GROUP BY u.id, u.name, u.slug, u.bio, u.avatar_url, u.created_at
ORDER BY u.name ASC
LIMIT $2 OFFSET $3;

-- name: CountAgentsDirectory :one
SELECT COUNT(DISTINCT u.id)::int AS count
FROM users u
INNER JOIN properties p ON p.agent_id = u.id AND p.status = 'published'
WHERE u.role IN ('agent', 'admin') AND u.deactivated_at IS NULL
  AND ($1::text = '' OR u.name ILIKE '%' || $1 || '%');
