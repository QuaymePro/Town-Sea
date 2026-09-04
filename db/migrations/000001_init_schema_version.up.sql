-- Initial schema: schema version tracking table.
-- This establishes migration ownership. Application tables follow in later stages.

CREATE TABLE IF NOT EXISTS schema_version (
    id          INTEGER PRIMARY KEY,
    version     TEXT NOT NULL,
    applied_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    description TEXT
);

COMMENT ON TABLE schema_version IS 'Tracks applied schema versions for audit and reproducibility.';
