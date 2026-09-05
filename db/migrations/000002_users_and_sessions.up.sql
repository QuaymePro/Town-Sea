-- Stage-01: users and sessions (session-based auth, argon2id, RBAC)
-- Users: UUIDv7 primary key generated in application code.
-- Sessions: opaque token stored as SHA-256 hash (defense in depth against DB read exposure).

CREATE TABLE users (
    id            UUID            PRIMARY KEY,
    email         TEXT            NOT NULL,
    password_hash TEXT            NOT NULL,
    role          TEXT            NOT NULL CHECK (role IN ('admin', 'agent', 'client')),
    name          TEXT            NOT NULL,
    created_at    TIMESTAMPTZ     NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ     NOT NULL DEFAULT now()
);

-- Case-insensitive unique email via lower() index (allows case-preserving storage).
CREATE UNIQUE INDEX users_email_lower_unique ON users (lower(email));

COMMENT ON TABLE users IS 'Stage-01: application users with single-role RBAC (admin/agent/client).';
COMMENT ON COLUMN users.password_hash IS 'argon2id hash string, never exposed via API.';

CREATE TABLE sessions (
    token_hash TEXT        PRIMARY KEY,
    user_id    UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX sessions_user_id_idx ON sessions (user_id);
CREATE INDEX sessions_expires_at_idx ON sessions (expires_at);

COMMENT ON TABLE sessions IS 'Stage-01: server-side sessions; token_hash is SHA-256 hex of 32-byte opaque token.';
