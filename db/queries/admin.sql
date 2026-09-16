-- name: ListUsers :many
SELECT id, email, role, name, created_at, updated_at, deactivated_at
FROM users
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: GetUserByEmailWithDeactivation :one
SELECT id, email, password_hash, role, name, created_at, updated_at, deactivated_at
FROM users
WHERE lower(email) = lower($1)
LIMIT 1;

-- name: UpdateUserRole :one
UPDATE users SET role = $2, updated_at = now()
WHERE id = $1
RETURNING id, email, role, name, created_at, updated_at, deactivated_at;

-- name: DeactivateUser :one
UPDATE users SET deactivated_at = now(), updated_at = now()
WHERE id = $1 AND deactivated_at IS NULL
RETURNING id, email, role, name, created_at, updated_at, deactivated_at;

-- name: ReactivateUser :one
UPDATE users SET deactivated_at = NULL, updated_at = now()
WHERE id = $1 AND deactivated_at IS NOT NULL
RETURNING id, email, role, name, created_at, updated_at, deactivated_at;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = $1;

-- name: ListAgentsWithCounts :many
SELECT
    u.id,
    u.email,
    u.name,
    u.created_at,
    u.deactivated_at,
    COUNT(p.id) FILTER (WHERE p.status IN ('draft', 'published'))::int AS active_count,
    COUNT(p.id) FILTER (WHERE p.status = 'published')::int AS published_count
FROM users u
LEFT JOIN properties p ON p.agent_id = u.id
WHERE u.role = 'agent'
GROUP BY u.id, u.email, u.name, u.created_at, u.deactivated_at
ORDER BY u.created_at DESC
LIMIT $1 OFFSET $2;

-- name: GetAdminStats :one
SELECT
    (SELECT COUNT(*)::int FROM users WHERE role = 'admin') AS admin_count,
    (SELECT COUNT(*)::int FROM users WHERE role = 'agent') AS agent_count,
    (SELECT COUNT(*)::int FROM users WHERE role = 'client') AS client_count,
    (SELECT COUNT(*)::int FROM users WHERE deactivated_at IS NOT NULL) AS deactivated_count,
    (SELECT COUNT(*)::int FROM properties) AS total_properties,
    (SELECT COUNT(*)::int FROM properties WHERE status = 'published') AS published_properties,
    (SELECT COUNT(*)::int FROM properties WHERE status = 'draft') AS draft_properties,
    (SELECT COUNT(*)::int FROM properties WHERE status = 'archived') AS archived_properties,
    (SELECT COUNT(*)::int FROM leads) AS total_leads,
    (SELECT COUNT(*)::int FROM leads WHERE status = 'new') AS new_leads,
    (SELECT COUNT(*)::int FROM leads WHERE status = 'contacted') AS contacted_leads,
    (SELECT COUNT(*)::int FROM leads WHERE status = 'qualified') AS qualified_leads,
    (SELECT COUNT(*)::int FROM leads WHERE status = 'closed') AS closed_leads,
    (SELECT COUNT(*)::int FROM leads WHERE created_at >= now() - interval '24 hours') AS leads_24h,
    (SELECT COUNT(*)::int FROM properties WHERE created_at >= now() - interval '24 hours') AS properties_24h,
    (SELECT COUNT(*)::int FROM users WHERE created_at >= now() - interval '24 hours') AS users_24h;
