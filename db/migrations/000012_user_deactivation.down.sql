-- Rollback: remove deactivation column and index.

DROP INDEX IF EXISTS idx_users_active;
ALTER TABLE users DROP COLUMN IF EXISTS deactivated_at;
