-- Stage-05: property search. Deliberately multiple static variants instead of
-- one dynamic query: sqlc cannot build SQL at runtime, and CASE-based dynamic
-- ORDER BY would defeat index use. Every variant is published-only, always.
-- Radius uses ST_DWithin on the geography column (spherical-earth correct);
-- no manual Haversine anywhere.

-- name: SearchProperties :many
SELECT id, agent_id, title, description, listing_type, status, property_type,
    price_amount, price_currency, bedrooms, bathrooms, area_value, area_unit,
    address_line, city, region, country, postal_code, latitude, longitude, features,
    created_at, updated_at, featured
FROM properties
WHERE status = 'published'
  AND (sqlc.narg('price_min')::numeric IS NULL OR price_amount >= sqlc.narg('price_min')::numeric)
  AND (sqlc.narg('price_max')::numeric IS NULL OR price_amount <= sqlc.narg('price_max')::numeric)
  AND (sqlc.narg('listing_type')::text IS NULL OR listing_type = sqlc.narg('listing_type')::text)
  AND (sqlc.narg('property_type')::text IS NULL OR property_type = sqlc.narg('property_type')::text)
  AND (sqlc.narg('bedrooms_min')::integer IS NULL OR bedrooms >= sqlc.narg('bedrooms_min')::integer)
  AND (sqlc.narg('bathrooms_min')::integer IS NULL OR bathrooms >= sqlc.narg('bathrooms_min')::integer)
  AND (sqlc.narg('city')::text IS NULL OR city ILIKE '%' || sqlc.narg('city')::text || '%')
  AND (sqlc.narg('keyword')::text IS NULL OR (title ILIKE '%' || sqlc.narg('keyword')::text || '%' OR description ILIKE '%' || sqlc.narg('keyword')::text || '%'))
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: SearchPropertiesByPriceAsc :many
SELECT id, agent_id, title, description, listing_type, status, property_type,
    price_amount, price_currency, bedrooms, bathrooms, area_value, area_unit,
    address_line, city, region, country, postal_code, latitude, longitude, features,
    created_at, updated_at, featured
FROM properties
WHERE status = 'published'
  AND (sqlc.narg('price_min')::numeric IS NULL OR price_amount >= sqlc.narg('price_min')::numeric)
  AND (sqlc.narg('price_max')::numeric IS NULL OR price_amount <= sqlc.narg('price_max')::numeric)
  AND (sqlc.narg('listing_type')::text IS NULL OR listing_type = sqlc.narg('listing_type')::text)
  AND (sqlc.narg('property_type')::text IS NULL OR property_type = sqlc.narg('property_type')::text)
  AND (sqlc.narg('bedrooms_min')::integer IS NULL OR bedrooms >= sqlc.narg('bedrooms_min')::integer)
  AND (sqlc.narg('bathrooms_min')::integer IS NULL OR bathrooms >= sqlc.narg('bathrooms_min')::integer)
  AND (sqlc.narg('city')::text IS NULL OR city ILIKE '%' || sqlc.narg('city')::text || '%')
  AND (sqlc.narg('keyword')::text IS NULL OR (title ILIKE '%' || sqlc.narg('keyword')::text || '%' OR description ILIKE '%' || sqlc.narg('keyword')::text || '%'))
ORDER BY price_amount ASC, created_at DESC
LIMIT $1 OFFSET $2;

-- name: SearchPropertiesByPriceDesc :many
SELECT id, agent_id, title, description, listing_type, status, property_type,
    price_amount, price_currency, bedrooms, bathrooms, area_value, area_unit,
    address_line, city, region, country, postal_code, latitude, longitude, features,
    created_at, updated_at, featured
FROM properties
WHERE status = 'published'
  AND (sqlc.narg('price_min')::numeric IS NULL OR price_amount >= sqlc.narg('price_min')::numeric)
  AND (sqlc.narg('price_max')::numeric IS NULL OR price_amount <= sqlc.narg('price_max')::numeric)
  AND (sqlc.narg('listing_type')::text IS NULL OR listing_type = sqlc.narg('listing_type')::text)
  AND (sqlc.narg('property_type')::text IS NULL OR property_type = sqlc.narg('property_type')::text)
  AND (sqlc.narg('bedrooms_min')::integer IS NULL OR bedrooms >= sqlc.narg('bedrooms_min')::integer)
  AND (sqlc.narg('bathrooms_min')::integer IS NULL OR bathrooms >= sqlc.narg('bathrooms_min')::integer)
  AND (sqlc.narg('city')::text IS NULL OR city ILIKE '%' || sqlc.narg('city')::text || '%')
  AND (sqlc.narg('keyword')::text IS NULL OR (title ILIKE '%' || sqlc.narg('keyword')::text || '%' OR description ILIKE '%' || sqlc.narg('keyword')::text || '%'))
ORDER BY price_amount DESC, created_at DESC
LIMIT $1 OFFSET $2;

-- name: SearchPropertiesByDistance :many
SELECT id, agent_id, title, description, listing_type, status, property_type,
    price_amount, price_currency, bedrooms, bathrooms, area_value, area_unit,
    address_line, city, region, country, postal_code, latitude, longitude, features,
    created_at, updated_at, featured,
    ST_Distance(
        location,
        ST_SetSRID(ST_MakePoint(sqlc.narg('lng')::double precision, sqlc.narg('lat')::double precision), 4326)::geography
    )::double precision AS distance_meters
FROM properties
WHERE status = 'published'
  AND (sqlc.narg('price_min')::numeric IS NULL OR price_amount >= sqlc.narg('price_min')::numeric)
  AND (sqlc.narg('price_max')::numeric IS NULL OR price_amount <= sqlc.narg('price_max')::numeric)
  AND (sqlc.narg('listing_type')::text IS NULL OR listing_type = sqlc.narg('listing_type')::text)
  AND (sqlc.narg('property_type')::text IS NULL OR property_type = sqlc.narg('property_type')::text)
  AND (sqlc.narg('bedrooms_min')::integer IS NULL OR bedrooms >= sqlc.narg('bedrooms_min')::integer)
  AND (sqlc.narg('bathrooms_min')::integer IS NULL OR bathrooms >= sqlc.narg('bathrooms_min')::integer)
  AND (sqlc.narg('city')::text IS NULL OR city ILIKE '%' || sqlc.narg('city')::text || '%')
  AND (sqlc.narg('keyword')::text IS NULL OR (title ILIKE '%' || sqlc.narg('keyword')::text || '%' OR description ILIKE '%' || sqlc.narg('keyword')::text || '%'))
  AND ST_DWithin(
        location,
        ST_SetSRID(ST_MakePoint(sqlc.narg('lng')::double precision, sqlc.narg('lat')::double precision), 4326)::geography,
        sqlc.narg('radius_m')::double precision
      )
ORDER BY distance_meters ASC
LIMIT $1 OFFSET $2;