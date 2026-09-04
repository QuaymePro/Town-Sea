-- name: GetSchemaVersion :one
SELECT version, applied_at, description
FROM schema_version
WHERE id = $1;

-- name: ListSchemaVersions :many
SELECT version, applied_at, description
FROM schema_version
ORDER BY id ASC;
