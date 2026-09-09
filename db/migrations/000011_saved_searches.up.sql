-- Stage-10: saved searches. IDs are UUIDv7 generated in application code
-- (project convention since Stage-01); no database default.
-- last_alert_sent_at starts NULL and is set to creation time by the
-- application, so alerts fire only for genuinely future listings.

CREATE TABLE saved_searches (
    id                 UUID        PRIMARY KEY,
    user_id            UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name               TEXT        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 200),
    filters            JSONB       NOT NULL DEFAULT '{}',
    is_active          BOOLEAN     NOT NULL DEFAULT TRUE,
    last_alert_sent_at TIMESTAMPTZ NULL,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_saved_searches_user_id ON saved_searches (user_id);
CREATE INDEX idx_saved_searches_is_active ON saved_searches (is_active);

COMMENT ON TABLE saved_searches IS 'Stage-10: user-saved property search criteria with alert bookkeeping.';
COMMENT ON COLUMN saved_searches.filters IS 'Stage-05 query-param names/values (price_min, city, lat/lng/radius_km, ...). Unknown keys ignored on run.';
COMMENT ON COLUMN saved_searches.last_alert_sent_at IS 'Baseline for new-match detection. Set at creation; advanced only after a successful digest send.';
