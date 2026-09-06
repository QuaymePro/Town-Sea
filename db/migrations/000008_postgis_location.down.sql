-- Down drops the trigger, index, function, and column. The postgis extension
-- itself is deliberately LEFT enabled (safer default — other objects may
-- depend on it; reinstalling an extension is heavier than dropping it).
DROP TRIGGER IF EXISTS properties_location_trigger ON properties;
DROP INDEX IF EXISTS properties_location_gist_idx;
DROP FUNCTION IF EXISTS properties_sync_location();
ALTER TABLE properties DROP COLUMN IF EXISTS location;
