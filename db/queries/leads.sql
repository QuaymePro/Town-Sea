-- Stage-03: lead and inquiry queries.
-- Visibility is enforced at the Go handler level (fetch row, compare
-- agent_id against session, then act) — same one-query-plus-Go-check
-- pattern as Stage-02 properties.

-- name: FindLeadByEmail :one
SELECT id, name, email, phone, status, agent_id, source, created_at, updated_at
FROM leads
WHERE lower(email) = lower($1)
LIMIT 1;

-- name: GetLeadByID :one
SELECT id, name, email, phone, status, agent_id, source, created_at, updated_at
FROM leads
WHERE id = $1
LIMIT 1;

-- name: CreateLead :one
INSERT INTO leads (id, name, email, phone, status, agent_id, source)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, name, email, phone, status, agent_id, source, created_at, updated_at;

-- name: UpdateLead :one
UPDATE leads SET
    name = $2,
    phone = $3,
    status = $4,
    agent_id = $5,
    updated_at = now()
WHERE id = $1
RETURNING id, name, email, phone, status, agent_id, source, created_at, updated_at;

-- name: ListLeadsForAgent :many
SELECT id, name, email, phone, status, agent_id, source, created_at, updated_at
FROM leads
WHERE agent_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListAllLeads :many
SELECT id, name, email, phone, status, agent_id, source, created_at, updated_at
FROM leads
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;
