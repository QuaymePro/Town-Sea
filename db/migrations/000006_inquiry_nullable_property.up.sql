-- Stage-03 follow-up: allow inquiries with NULL property_id to represent
-- general contact-us submissions, preserving the submitted message.
-- Dropping the message entirely (Lead-only path) would silently discard
-- user-submitted content with nowhere to surface it to agents.

ALTER TABLE inquiries ALTER COLUMN property_id DROP NOT NULL;

COMMENT ON COLUMN inquiries.property_id IS 'NULL for general contact-us submissions (message preserved, no property context). Set for property inquiries (property was published at creation, enforced in handler).';
