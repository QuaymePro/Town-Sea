-- Stage-12C: featured property flag for the landing page.
-- Single boolean column on properties (no curated table, no rank — deferred).
ALTER TABLE properties ADD COLUMN featured BOOLEAN NOT NULL DEFAULT FALSE;

COMMENT ON COLUMN properties.featured IS 'Stage-12C: admin-curated landing page feature flag. No explicit ordering (featured_rank deferred).';