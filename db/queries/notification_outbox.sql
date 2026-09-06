-- Stage-04: outbox write-side only. No list/get queries exist on purpose —
-- nothing reads or processes this table yet.

-- name: CreateOutboxEntry :one
INSERT INTO notification_outbox (id, recipient_user_id, event_type, payload, status)
VALUES ($1, $2, $3, $4, 'pending')
RETURNING id, recipient_user_id, event_type, payload, status, created_at;
