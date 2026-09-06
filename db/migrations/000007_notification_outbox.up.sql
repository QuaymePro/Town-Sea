-- Stage-04: notification outbox (write-side groundwork only).
-- Rows accumulate here when a property inquiry assigns/identifies a listing
-- agent to notify. NOTHING reads or processes this table yet: no poller,
-- no sender, no status transitions. That is explicitly a later stage.

CREATE TABLE notification_outbox (
    id                UUID        PRIMARY KEY,
    recipient_user_id UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    event_type        TEXT        NOT NULL,
    payload           JSONB       NOT NULL DEFAULT '{}',
    status            TEXT        NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'sent', 'failed')),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX notification_outbox_recipient_idx ON notification_outbox (recipient_user_id);
CREATE INDEX notification_outbox_status_idx ON notification_outbox (status);

COMMENT ON TABLE notification_outbox IS 'Stage-04: pending-only notification intents. No reader/sender exists yet.';
