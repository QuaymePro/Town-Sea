-- Stage-03: leads and inquiries.
-- Lead = contact identity deduped by email (DB unique index makes the
-- find-or-create race-safe under concurrent double-submit).
-- Inquiry = property-tied contact event; property_id NOT NULL because a
-- general contact-us submission creates a Lead only (no Inquiry row).

CREATE TABLE leads (
    id         UUID        PRIMARY KEY,
    name       TEXT        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 200),
    email      TEXT        NOT NULL,
    phone      TEXT        NULL,
    status     TEXT        NOT NULL DEFAULT 'new' CHECK (status IN ('new', 'contacted', 'qualified', 'closed')),
    agent_id   UUID        NULL REFERENCES users(id) ON DELETE SET NULL,
    source     TEXT        NOT NULL CHECK (source IN ('property_inquiry', 'contact_us')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Dedup key: case-insensitive unique email (allows case-preserving storage).
CREATE UNIQUE INDEX leads_email_lower_unique ON leads (lower(email));
CREATE INDEX leads_agent_id_idx ON leads (agent_id);
CREATE INDEX leads_status_idx ON leads (status);

COMMENT ON TABLE leads IS 'Stage-03: CRM-tracked contact identities, deduped by email, optionally assigned to an agent.';
COMMENT ON COLUMN leads.agent_id IS 'NULL means unassigned (admin-only visibility until assigned).';

CREATE TABLE inquiries (
    id          UUID        PRIMARY KEY,
    lead_id     UUID        NOT NULL REFERENCES leads(id) ON DELETE CASCADE,
    property_id UUID        NOT NULL REFERENCES properties(id) ON DELETE CASCADE,
    message     TEXT        NOT NULL CHECK (char_length(message) BETWEEN 1 AND 5000),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX inquiries_lead_id_idx ON inquiries (lead_id);
CREATE INDEX inquiries_property_id_idx ON inquiries (property_id);

COMMENT ON TABLE inquiries IS 'Stage-03: property-specific contact events; always tied to a published property at creation (enforced in handler).';
