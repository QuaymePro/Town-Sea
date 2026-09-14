-- Rollback: remove avatar_url and slug_redirects.

DROP TABLE IF EXISTS slug_redirects;

ALTER TABLE users DROP COLUMN IF EXISTS avatar_url;
