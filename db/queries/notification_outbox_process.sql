-- Stage-07: outbox processing queries. Claim-first: only the claimer (the one
-- whose conditional UPDATE matched) proceeds to send.

-- name: ListPendingOutbox :many
SELECT id, recipient_user_id, event_type, payload, status, created_at, attempts, last_attempted_at
FROM notification_outbox
WHERE status = 'pending'
ORDER BY created_at ASC
LIMIT $1;

-- name: ClaimOutboxEntry :one
UPDATE notification_outbox
SET status = 'sending', attempts = attempts + 1, last_attempted_at = now()
WHERE id = $1 AND status = 'pending'
RETURNING id, recipient_user_id, event_type, payload, status, created_at, attempts, last_attempted_at;

-- name: MarkOutboxSent :exec
UPDATE notification_outbox
SET status = 'sent', last_attempted_at = now()
WHERE id = $1;

-- name: RequeueOutboxEntry :exec
UPDATE notification_outbox
SET status = 'pending', last_attempted_at = now()
WHERE id = $1;

-- name: MarkOutboxFailed :exec
UPDATE notification_outbox
SET status = 'failed', last_attempted_at = now()
WHERE id = $1;
