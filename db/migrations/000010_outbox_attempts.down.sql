-- In-flight rows go back to pending first: the restored CHECK has no
-- 'sending' value and would otherwise reject existing rows.
UPDATE notification_outbox SET status = 'pending' WHERE status = 'sending';
ALTER TABLE notification_outbox DROP CONSTRAINT notification_outbox_status_check;
ALTER TABLE notification_outbox ADD CONSTRAINT notification_outbox_status_check
    CHECK (status IN ('pending', 'sent', 'failed'));
DROP INDEX IF EXISTS notification_outbox_pending_idx;
ALTER TABLE notification_outbox DROP COLUMN IF EXISTS last_attempted_at;
ALTER TABLE notification_outbox DROP COLUMN IF EXISTS attempts;
