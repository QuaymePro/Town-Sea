-- Stage-07: retry tracking for the notification outbox + an in-progress marker.
-- Claim-first idempotency: a pass flips pending -> sending (with attempts+1)
-- BEFORE sending; a crash between claim and confirm leaves the row in
-- `sending`, which no future pass picks up (leans under-send, never
-- double-send — documented tradeoff).

ALTER TABLE notification_outbox ADD COLUMN attempts INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0);
ALTER TABLE notification_outbox ADD COLUMN last_attempted_at TIMESTAMPTZ NULL;

ALTER TABLE notification_outbox DROP CONSTRAINT notification_outbox_status_check;
ALTER TABLE notification_outbox ADD CONSTRAINT notification_outbox_status_check
    CHECK (status IN ('pending', 'sending', 'sent', 'failed'));

CREATE INDEX notification_outbox_pending_idx ON notification_outbox (status, created_at) WHERE status = 'pending';

COMMENT ON COLUMN notification_outbox.attempts IS 'Stage-07: bounded retries across ticker passes; >=3 attempts -> failed, never re-picked.';
