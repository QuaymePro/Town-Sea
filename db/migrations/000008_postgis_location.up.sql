-- Stage-05: deliberate PostGIS adoption for radius search (reverses the
-- Stage-02 deferral — this stage genuinely needs it).
-- latitude/longitude stay the source of truth for display/edit; location is
-- derived for spatial querying. NOTE: ST_MakePoint takes LONGITUDE first.

CREATE EXTENSION IF NOT EXISTS postgis;

ALTER TABLE properties ADD COLUMN location geography(Point, 4326);

-- Backfill existing rows with coordinates.
UPDATE properties
SET location = ST_SetSRID(ST_MakePoint(longitude, latitude), 4326)::geography
WHERE latitude IS NOT NULL AND longitude IS NOT NULL;

-- Trigger keeps location in sync on every write (robust against future code
-- paths forgetting to sync it; single place, no app-code duplication).
CREATE OR REPLACE FUNCTION properties_sync_location()
RETURNS trigger AS $$
BEGIN
    IF NEW.latitude IS NOT NULL AND NEW.longitude IS NOT NULL THEN
        NEW.location := ST_SetSRID(ST_MakePoint(NEW.longitude, NEW.latitude), 4326)::geography;
    ELSE
        NEW.location := NULL;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER properties_location_trigger
    BEFORE INSERT OR UPDATE OF latitude, longitude ON properties
    FOR EACH ROW EXECUTE FUNCTION properties_sync_location();

CREATE INDEX properties_location_gist_idx ON properties USING GIST (location);

COMMENT ON COLUMN properties.location IS 'Stage-05: derived geography for ST_DWithin/ST_Distance radius search; maintained by trigger from lat/lng.';
