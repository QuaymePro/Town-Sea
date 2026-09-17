-- Rollback: remove the featured flag.
ALTER TABLE properties DROP COLUMN IF EXISTS featured;