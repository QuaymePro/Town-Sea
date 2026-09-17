-- Stage-02: property aggregate queries.
-- Read authorization is enforced at the Go handler level (one query + Go check),
-- not via query variants: ownership logic stays visible in one place, and the
-- admin any-owner path plus 401/403 error semantics differ per caller.

-- name: CreateProperty :one
INSERT INTO properties (
    id, agent_id, title, description, listing_type, status, property_type,
    price_amount, price_currency, bedrooms, bathrooms, area_value, area_unit,
    address_line, city, region, country, postal_code, latitude, longitude, features
) VALUES (
    $1, $2, $3, $4, $5, $6, $7,
    $8, $9, $10, $11, $12, $13,
    $14, $15, $16, $17, $18, $19, $20, $21
)
RETURNING id, agent_id, title, description, listing_type, status, property_type,
    price_amount, price_currency, bedrooms, bathrooms, area_value, area_unit,
    address_line, city, region, country, postal_code, latitude, longitude, features,
    created_at, updated_at, location, featured;

-- name: GetPropertyByID :one
SELECT id, agent_id, title, description, listing_type, status, property_type,
    price_amount, price_currency, bedrooms, bathrooms, area_value, area_unit,
    address_line, city, region, country, postal_code, latitude, longitude, features,
    created_at, updated_at, location, featured
FROM properties
WHERE id = $1
LIMIT 1;

-- name: ListPublishedProperties :many
SELECT id, agent_id, title, description, listing_type, status, property_type,
    price_amount, price_currency, bedrooms, bathrooms, area_value, area_unit,
    address_line, city, region, country, postal_code, latitude, longitude, features,
    created_at, updated_at, location, featured
FROM properties
WHERE status = 'published'
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListPropertiesByAgent :many
SELECT id, agent_id, title, description, listing_type, status, property_type,
    price_amount, price_currency, bedrooms, bathrooms, area_value, area_unit,
    address_line, city, region, country, postal_code, latitude, longitude, features,
    created_at, updated_at, location, featured
FROM properties
WHERE agent_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: UpdateProperty :one
UPDATE properties SET
    title = $2,
    description = $3,
    listing_type = $4,
    status = $5,
    property_type = $6,
    price_amount = $7,
    price_currency = $8,
    bedrooms = $9,
    bathrooms = $10,
    area_value = $11,
    area_unit = $12,
    address_line = $13,
    city = $14,
    region = $15,
    country = $16,
    postal_code = $17,
    latitude = $18,
    longitude = $19,
    features = $20,
    updated_at = now()
WHERE id = $1
RETURNING id, agent_id, title, description, listing_type, status, property_type,
    price_amount, price_currency, bedrooms, bathrooms, area_value, area_unit,
    address_line, city, region, country, postal_code, latitude, longitude, features,
    created_at, updated_at, location, featured;

-- name: DeleteProperty :exec
DELETE FROM properties
WHERE id = $1;

-- Stage-12C: featured-property system for the landing page.
-- No updated_at bump on feature toggles: toggling must not reorder
-- "recently updated" surfaces or saved-search matches.

-- name: ListFeaturedProperties :many
SELECT id, agent_id, title, description, listing_type, status, property_type,
    price_amount, price_currency, bedrooms, bathrooms, area_value, area_unit,
    address_line, city, region, country, postal_code, latitude, longitude, features,
    created_at, updated_at, location, featured
FROM properties
WHERE featured = TRUE AND status = 'published'
ORDER BY created_at DESC
LIMIT $1;

-- name: SetPropertyFeatured :one
UPDATE properties SET featured = TRUE
WHERE id = $1
RETURNING id, agent_id, title, description, listing_type, status, property_type,
    price_amount, price_currency, bedrooms, bathrooms, area_value, area_unit,
    address_line, city, region, country, postal_code, latitude, longitude, features,
    created_at, updated_at, location, featured;

-- name: UnsetPropertyFeatured :one
UPDATE properties SET featured = FALSE
WHERE id = $1
RETURNING id, agent_id, title, description, listing_type, status, property_type,
    price_amount, price_currency, bedrooms, bathrooms, area_value, area_unit,
    address_line, city, region, country, postal_code, latitude, longitude, features,
    created_at, updated_at, location, featured;