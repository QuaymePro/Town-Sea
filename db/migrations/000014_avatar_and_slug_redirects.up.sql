-- Stage-12B: avatar URL + slug redirects.

-- Add avatar_url column to users table.
ALTER TABLE users ADD COLUMN avatar_url TEXT NULL;

COMMENT ON COLUMN users.avatar_url IS 'Stage-12B: public URL of user avatar image.';

-- Create slug_redirects table for permanent redirects when slugs change.
CREATE TABLE slug_redirects (
    old_slug TEXT PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX idx_slug_redirects_expires ON slug_redirects(expires_at);

COMMENT ON TABLE slug_redirects IS 'Stage-12B: maps old agent slugs to current user for 301 redirects. Expires after SLUG_REDIRECT_DAYS.';
