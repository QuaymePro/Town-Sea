-- Stage-11C: soft-delete support for user deactivation.
-- deactivated_at is NULL for active users; set to now() on deactivation.

ALTER TABLE users ADD COLUMN deactivated_at TIMESTAMPTZ NULL;

-- Partial index: only active users (fast login lookups).
CREATE INDEX idx_users_active ON users (id) WHERE deactivated_at IS NULL;
