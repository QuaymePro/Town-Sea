# Stage-03: Leads & Inquiries

**Objective:** Establish the Lead (contact identity, deduped by email) and Inquiry (property-specific contact event) domain models with public submission endpoints and agent/admin-scoped management.

**Exit condition:** All sections A–G marked `DONE` in `.ai/stage-03-progress.md`, each with a verified commit, all Section 10 checks passing, real GitHub Actions run checked (or honestly reported as uncheckable).

---

## A. Database Schema

| Criterion | Done looks like |
|---|---|
| `leads` table | `id UUID PK` (UUIDv7, Go), `name TEXT NOT NULL`, `email TEXT NOT NULL`, `phone TEXT NULL`, `status TEXT NOT NULL DEFAULT 'new' CHECK (new/contacted/qualified/closed)`, `agent_id UUID NULL REFERENCES users(id) ON DELETE SET NULL` (null = unassigned), `source TEXT NOT NULL CHECK (property_inquiry/contact_us)`, `created_at/updated_at TIMESTAMPTZ DEFAULT now()` |
| Dedup enforcement | DB-level `UNIQUE INDEX leads_email_lower_unique ON leads (lower(email))` + handler retry-on-conflict (re-lookup + attach). Rationale: lookup-then-create alone has a TOCTOU race under concurrent double-submit; the unique index makes it race-safe. Documented choice per prompt |
| `inquiries` table | `id UUID PK`, `lead_id UUID NOT NULL → leads CASCADE`, `property_id UUID NULL → properties CASCADE` (**nullable**: NULL = general contact-us submission, preserving the message; a Lead-only path would silently discard it — the locked decisions bless either option), `message TEXT NOT NULL`, `created_at`. Published-at-creation enforced in handler for non-NULL property_id |
| Indexes | `leads(lower(email))` unique, `leads(agent_id)`, `leads(status)`, `inquiries(lead_id)`, `inquiries(property_id)` |
| Migrations | `000005_leads_and_inquiries.up/down.sql` + `000006_inquiry_nullable_property.up/down.sql` (NULL-able property_id; down deletes NULL-property rows first so the NOT NULL restore cannot fail), reversible |

## B. sqlc Queries

| Criterion | Done looks like |
|---|---|
| `FindLeadByEmail` | case-insensitive `lower(email)=lower($1)` |
| `CreateLead` | inserts all columns, returns row |
| `UpdateLead` | single general query (name, phone, status, agent_id, updated_at) — handler gates which fields may change per role (agent: status only; admin: status + agent_id). Handler always fetches the row first (visibility check), so it supplies preserved values. Documented choice |
| `ListLeadsForAgent` | `WHERE agent_id=$1 ORDER BY created_at DESC LIMIT/OFFSET` |
| `ListAllLeads` | admin, same ordering/paging |
| `GetLeadByID` | raw row; visibility enforced in handler (consistent with Stage-02 one-query-plus-Go-check pattern) |
| `CreateInquiry`, `ListInquiriesForLead` | `WHERE lead_id=$1 ORDER BY created_at ASC`, `GetInquiryByID` (for the single-inquiry GET) |
| Property reuse | Stage-02 `GetPropertyByID` reused for the published-status check — no duplicate query |
| Config | existing `sqlc.yaml`, output `internal/db` |

## C. Backend: Public Submission

| Criterion | Done looks like |
|---|---|
| `POST /api/v1/inquiries` | public write-only. Body: `property_id` (must exist + `status='published'`, else 404/422), `name`, `email` (valid format), `message` (non-empty), `phone` optional. Draft/archived property → rejected (404 to avoid leaking non-public listings). Runs find-or-create + assignment |
| `POST /api/v1/contact` | public write-only general contact (named `/contact` — reads as "contact us" in the URL; documented). Body: `name`, `email`, `message`, `phone` optional. Same dedup; never touches `agent_id` |
| Validation | required fields, email format (reuse Stage-01 `isValidEmail`-equivalent), non-empty message. No CAPTCHA/rate-limit (deferred, risk noted) |
| Dedup + assignment | email lookup (case-insensitive) → existing: attach inquiry (if any), fill name/phone only if existing empty + new provided; new: create lead (`source` set accordingly). Property inquiry: set `agent_id=property.agent_id` only if lead unassigned; never overwrite a different existing assignment. Contact: never set agent_id. Unique-violation race → re-lookup once, then attach |
| Response | `201` with `{lead_id, inquiry_id?}` minimal (never echoes back other leads; no lead PII beyond what was submitted) |

## D. Backend: Agent/Admin Lead Access

| Criterion | Done looks like |
|---|---|
| `GET /api/v1/leads` | auth required. Agent → own-assigned only; admin → all; client → 403; unauth → 401. Bounded paging (default 50, cap 100) |
| `GET /api/v1/leads/:id` | same visibility + linked inquiries embedded. Unauthenticated → 401; authenticated-but-not-allowed → 403 (consistent with Stage-02 draft pattern); truly missing → 404. Unassigned leads → admin only |
| `PATCH /api/v1/leads/:id` | body `{status?, agent_id?}`. Status: assigned agent or admin. `agent_id`: admin ONLY — non-admin attempting it is rejected (403) even on own leads, even setting it to themselves. Unassigned lead mutation: admin only |
| No public GET | no lead/inquiry read endpoint is reachable without agent/admin session — verified by real client + unauthenticated attempts |

## E. Inquiries in Context

| Criterion | Done looks like |
|---|---|
| Primary surface | embedded `inquiries[]` in `GET /leads/:id` (chronological) |
| Single GET | `GET /api/v1/inquiries/:id` EXISTS (agent/admin, same visibility as parent lead — resolved via `lead_id`). Rationale: cheap now, needed for any future notification-link flow; documented choice |

## F. Frontend: Minimal UI

| Criterion | Done looks like |
|---|---|
| Detail page | inquiry form (name/email/phone/message) on `/properties/detail`, posts to `POST /inquiries` (no auth needed) |
| `/contact` | general contact-us page → `POST /contact` |
| `/leads` | agent/admin lead list (own/all per role), Tailwind consistent with Stage-01/02 |
| `/leads/detail?id=` | lead detail with linked inquiries + status update (+ agent reassign for admin). Static-output-compatible query-param routing, same as Stage-02 detail page |

## G. Dedup/Assignment Surface

| Criterion | Done looks like |
|---|---|
| Lead detail | visibly lists multiple linked inquiries (property titles + dates) when one email inquired repeatedly — proves dedup end-to-end |

---

## Note (Stage-04 documentation action, no schema change)

General contact-us messages live on Inquiry rows with NULL `property_id`
(migration 000006). This was chosen over a Lead-only path specifically so the
submitted message is preserved and surfaced to agents. If a dedicated
lead-activity/notes feature is ever built, revisit whether general-contact
messages belong there instead — the NULL-property convention is a minimal
bridge, not a permanent model.

---

## Verification Commands

```
migrate -path db/migrations -database "$DATABASE_URL" up
migrate ... down 1 && migrate ... up   # 000005 reversibility
sqlc generate (twice, hashes identical)
go vet ./... && go build ./...
go test -tags=integration ./internal/lead -v
npx astro build   # full completion
# live: inquiry on published → Lead+Inquiry; on draft → rejected
# DB check: same email via 2 agents' properties → ONE lead, agent_id = first agent
# contact → unassigned lead, invisible to agents, visible to admin
# cross-agent GET → 403; agent PATCH agent_id → 403; admin PATCH → 200
# client + unauth GET /leads → 403/401
# push + check Actions run for real
```
