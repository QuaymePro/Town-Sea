-- name: CreateInquiry :one
INSERT INTO inquiries (id, lead_id, property_id, message)
VALUES ($1, $2, $3, $4)
RETURNING id, lead_id, property_id, message, created_at;

-- name: GetInquiryByID :one
SELECT id, lead_id, property_id, message, created_at
FROM inquiries
WHERE id = $1
LIMIT 1;

-- name: ListInquiriesForLead :many
SELECT id, lead_id, property_id, message, created_at
FROM inquiries
WHERE lead_id = $1
ORDER BY created_at ASC;
