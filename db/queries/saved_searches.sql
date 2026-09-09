-- Stage-10: saved searches. Column order follows the table definition so
-- sqlc maps rows onto the SavedSearch model (see Stage-05 lesson).

-- name: CreateSavedSearch :one
INSERT INTO saved_searches (id, user_id, name, filters, is_active, last_alert_sent_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, user_id, name, filters, is_active, last_alert_sent_at, created_at, updated_at;

-- name: ListSavedSearchesByUser :many
SELECT id, user_id, name, filters, is_active, last_alert_sent_at, created_at, updated_at
FROM saved_searches
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: GetSavedSearchByID :one
SELECT id, user_id, name, filters, is_active, last_alert_sent_at, created_at, updated_at
FROM saved_searches
WHERE id = $1
LIMIT 1;

-- name: UpdateSavedSearch :one
UPDATE saved_searches
SET name = $2,
    is_active = $3,
    updated_at = now()
WHERE id = $1
RETURNING id, user_id, name, filters, is_active, last_alert_sent_at, created_at, updated_at;

-- name: DeleteSavedSearch :exec
DELETE FROM saved_searches
WHERE id = $1;

-- name: ListActiveSavedSearches :many
SELECT id, user_id, name, filters, is_active, last_alert_sent_at, created_at, updated_at
FROM saved_searches
WHERE is_active = TRUE
ORDER BY COALESCE(last_alert_sent_at, created_at) ASC;

-- name: TouchSavedSearchAlert :exec
UPDATE saved_searches
SET last_alert_sent_at = now(),
    updated_at = now()
WHERE id = $1;
