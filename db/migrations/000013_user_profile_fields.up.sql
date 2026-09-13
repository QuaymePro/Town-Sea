-- Stage-12A: user profile fields for agent public profiles.
-- slug: URL-safe identifier, unique, nullable (backfilled for agents/admins)
-- bio: free-text agent bio
-- social_links: flexible JSON for { whatsapp, twitter, linkedin, facebook, instagram }

ALTER TABLE users ADD COLUMN slug TEXT UNIQUE NULL;
ALTER TABLE users ADD COLUMN bio TEXT NULL;
ALTER TABLE users ADD COLUMN social_links JSONB NULL;

-- Partial unique index: only non-null slugs need to be unique.
-- (NULLs are allowed for clients who don't have profiles.)

-- Backfill slugs for existing agents and admins using a safe CTE.
-- Slug = lower(name) with spaces→hyphens, non-alphanumerics stripped,
-- collisions resolved with row_number suffix.
WITH ranked AS (
    SELECT id, name,
        ROW_NUMBER() OVER (
            ORDER BY created_at
        ) AS rn
    FROM users
    WHERE role IN ('agent', 'admin') AND slug IS NULL
),
slugs AS (
    SELECT
        id,
        regexp_replace(
            regexp_replace(lower(name), '[^a-z0-9]+', '-', 'g'),
            '^-|-$', '', 'g'
        ) AS base_slug,
        rn
    FROM ranked
)
UPDATE users u
SET slug = s.base_slug || CASE WHEN s.rn > 1 THEN '-' || s.rn::text ELSE '' END
FROM slugs s
WHERE u.id = s.id;

COMMENT ON COLUMN users.slug IS 'Stage-12A: URL-safe agent profile identifier. Never regenerated on name change.';
COMMENT ON COLUMN users.bio IS 'Stage-12A: free-text agent biography for public profile.';
COMMENT ON COLUMN users.social_links IS 'Stage-12A: JSON object with optional keys: whatsapp, twitter, linkedin, facebook, instagram.';
