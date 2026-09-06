-- Stage-06: property media (ordered photo list; position 0 = cover).
-- No unique constraint on (property_id, position): reordering under a
-- unique index needs deferred juggling; the app assigns max(position)+1
-- and validates full-set reorder instead.

CREATE TABLE property_media (
    id             UUID        PRIMARY KEY,
    property_id    UUID        NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    storage_key    TEXT        NOT NULL,
    thumbnail_key  TEXT        NOT NULL,
    position       INTEGER     NOT NULL DEFAULT 0 CHECK (position >= 0),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX property_media_property_id_idx ON property_media (property_id);
CREATE INDEX property_media_property_order_idx ON property_media (property_id, position);

COMMENT ON TABLE property_media IS 'Stage-06: ordered photos per property; keys resolve to public URLs; position 0 is the cover.';
