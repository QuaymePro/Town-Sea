-- Stage-02: properties table (hybrid structured + JSONB) and exchange_rates table.
-- Single properties table including location columns (no 1:1 satellite:
-- location is always read with the property, no reuse case).
-- No PostGIS, no spatial types — plain lat/lng only (explicitly deferred).

CREATE TABLE properties (
    id             UUID            PRIMARY KEY,
    agent_id       UUID            NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title          TEXT            NOT NULL CHECK (char_length(title) BETWEEN 1 AND 200),
    description    TEXT            NOT NULL DEFAULT '',
    listing_type   TEXT            NOT NULL CHECK (listing_type IN ('sale', 'rent')),
    status         TEXT            NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'archived')),
    property_type  TEXT            NOT NULL CHECK (property_type IN ('apartment', 'house', 'villa', 'penthouse', 'land', 'commercial')),
    price_amount   NUMERIC(18, 2)  NOT NULL CHECK (price_amount > 0),
    price_currency CHAR(3)         NOT NULL CHECK (price_currency = upper(price_currency)),
    bedrooms       INTEGER         NULL CHECK (bedrooms IS NULL OR bedrooms >= 0),
    bathrooms      INTEGER         NULL CHECK (bathrooms IS NULL OR bathrooms >= 0),
    area_value     NUMERIC         NULL CHECK (area_value IS NULL OR area_value > 0),
    area_unit      TEXT            NULL CHECK (area_unit IS NULL OR area_unit IN ('sqm', 'sqft')),
    address_line   TEXT            NOT NULL,
    city           TEXT            NOT NULL,
    region         TEXT            NOT NULL DEFAULT '',
    country        TEXT            NOT NULL,
    postal_code    TEXT            NOT NULL DEFAULT '',
    latitude       DOUBLE PRECISION NULL CHECK (latitude IS NULL OR (latitude >= -90 AND latitude <= 90)),
    longitude      DOUBLE PRECISION NULL CHECK (longitude IS NULL OR (longitude >= -180 AND longitude <= 180)),
    features       JSONB           NOT NULL DEFAULT '{}',
    created_at     TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ     NOT NULL DEFAULT now()
);

CREATE INDEX properties_agent_id_idx ON properties (agent_id);
CREATE INDEX properties_status_idx ON properties (status);
CREATE INDEX properties_listing_type_idx ON properties (listing_type);
CREATE INDEX properties_status_created_idx ON properties (status, created_at DESC);

COMMENT ON TABLE properties IS 'Stage-02: property aggregate; structured columns for core fields, features JSONB for variable attributes.';
COMMENT ON COLUMN properties.features IS 'Extensible type-varying attributes only (pool, floor, year_built, amenities). Never price/currency/listing_type/status.';

CREATE TABLE exchange_rates (
    base_currency   CHAR(3)      NOT NULL CHECK (base_currency = upper(base_currency)),
    target_currency CHAR(3)      NOT NULL CHECK (target_currency = upper(target_currency)),
    rate            NUMERIC      NOT NULL CHECK (rate > 0),
    as_of           TIMESTAMPTZ  NOT NULL DEFAULT now(),
    PRIMARY KEY (base_currency, target_currency)
);

COMMENT ON TABLE exchange_rates IS 'Stage-02: placeholder rates for read-time display conversion. No live API.';
