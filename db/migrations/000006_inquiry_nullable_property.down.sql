-- Down removes general-contact inquiries first: reinstating NOT NULL with
-- NULL rows present would fail, and those rows cannot exist pre-Stage-03
-- semantics (they are purely Stage-03 data, safe to scope the delete).
DELETE FROM inquiries WHERE property_id IS NULL;
ALTER TABLE inquiries ALTER COLUMN property_id SET NOT NULL;
