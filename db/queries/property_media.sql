-- Stage-06: property media queries. Visibility is enforced at the handler
-- level via the Stage-02 property-visibility pattern (fetch property first).
-- No bulk delete: cleanup must remove storage objects one by one, so callers
-- list first, delete storage, then delete rows.

-- name: CreateMedia :one
INSERT INTO property_media (id, property_id, storage_key, thumbnail_key, position)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, property_id, storage_key, thumbnail_key, position, created_at;

-- name: ListMediaForProperty :many
SELECT id, property_id, storage_key, thumbnail_key, position, created_at
FROM property_media
WHERE property_id = $1
ORDER BY position ASC, created_at ASC;

-- name: GetMediaByID :one
SELECT id, property_id, storage_key, thumbnail_key, position, created_at
FROM property_media
WHERE id = $1
LIMIT 1;

-- name: UpdateMediaPosition :exec
UPDATE property_media
SET position = $2
WHERE id = $1;

-- name: MaxMediaPosition :one
SELECT COALESCE(MAX(position), -1)::integer AS max_position
FROM property_media
WHERE property_id = $1;

-- name: CountMediaForProperty :one
SELECT COUNT(*) AS media_count
FROM property_media
WHERE property_id = $1;

-- name: DeleteMedia :exec
DELETE FROM property_media
WHERE id = $1;

-- name: ListCoversForProperties :many
SELECT DISTINCT ON (property_id) property_id, thumbnail_key
FROM property_media
WHERE property_id = ANY($1::uuid[])
ORDER BY property_id, position ASC, created_at ASC;
