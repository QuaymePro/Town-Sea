# Stage-02: Property Aggregate

**Objective:** Establish the Property domain model with CRUD operations, ownership-scoped authorization, and multi-currency price display.

**Exit condition:** All sections A–G are marked `DONE` in `.ai/stage-02-progress.md`, each with a verified commit, and all verification checks in Section 10 of the master execution prompt pass, including a real GitHub Actions run.

---

## A. Database Schema

| Criterion | Done looks like |
|---|---|
| `properties` table | Single table with UUIDv7 `id PK`, `agent_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE`, `title TEXT NOT NULL`, `description TEXT NOT NULL DEFAULT ''`, `listing_type TEXT CHECK (sale/rent)`, `status TEXT CHECK (draft/published/archived) DEFAULT 'draft'`, `property_type TEXT CHECK (apartment/house/villa/penthouse/land/commercial)`, `price_amount NUMERIC(18,2) NOT NULL CHECK (>0)`, `price_currency CHAR(3) NOT NULL`, `bedrooms INT NULL`, `bathrooms INT NULL`, `area_value NUMERIC NULL`, `area_unit TEXT NULL CHECK (sqm/sqft/NULL)`, `address_line TEXT NOT NULL`, `city TEXT NOT NULL`, `region TEXT NOT NULL DEFAULT ''`, `country TEXT NOT NULL`, `postal_code TEXT NOT NULL DEFAULT ''`, `latitude DOUBLE PRECISION NULL`, `longitude DOUBLE PRECISION NULL`, `features JSONB NOT NULL DEFAULT '{}'`, `created_at/updated_at TIMESTAMPTZ DEFAULT now()` |
| Indexes | `agent_id`, `status`, `listing_type` (+ composite `(status, created_at DESC)` for the published list) |
| `exchange_rates` table | `base_currency CHAR(3)`, `target_currency CHAR(3)`, `rate NUMERIC NOT NULL CHECK (>0)`, `as_of TIMESTAMPTZ DEFAULT now()`, `PK (base_currency, target_currency)`; seeded via migration with USD→EUR, USD→GBP, USD→NGN, EUR→USD, EUR→GBP, GBP→USD (+ inverse pairs needed by tests) |
| Migrations | `000003_properties.up/down.sql` + `000004_exchange_rates_seed.up/down.sql` (or one combined migration with seed — decision: two files, schema then seed, so seed is independently reversible), versioned, explicit UP/DOWN |
| Choice | Single `properties` table including location columns (no 1:1 satellite — location is always read with the property, no reuse case); no PostGIS, no spatial types |

## B. sqlc Queries

| Criterion | Done looks like |
|---|---|
| Create | `CreateProperty` inserts all columns, returns full row |
| Read one | `GetPropertyByID` (raw row) + Go-level authorization check in handler (documented: one query + Go check, not two query variants — keeps SQL simple, ownership logic visible in one place) |
| Read list | `ListPublishedProperties` (`WHERE status='published' ORDER BY created_at DESC LIMIT $1 OFFSET $2`), default limit 50 |
| Owner list | `ListPropertiesByAgent` (agent's own, any status — needed for agent dashboard/create flow; trivial extension, not search) |
| Update | `UpdateProperty` sets all mutable columns + `updated_at=now()` by id, returns row |
| Delete | `DeleteProperty` hard delete by id (documented: draft/archived status is the soft mechanism; hard DELETE is the distinct rarer operation) |
| Currency | `GetExchangeRate` (`WHERE base=... AND target=...`), `ListExchangeRates` (for debugging/UI selector) |
| Config | Existing `sqlc.yaml`, output `internal/db`, no second config; new `numeric`→ Go mapping handled via existing overrides or `pgtype.Numeric` (decide at generate time, document) |

## C. Backend: Property Creation

| Criterion | Done looks like |
|---|---|
| Endpoint | `POST /api/v1/properties`, `RequireRole("agent","admin")` (client → 403, unauthenticated → 401) |
| Validation | Required: `title`, `listing_type` (sale/rent), `property_type` (enum), `price_amount` (>0), `price_currency` (3-letter uppercase), `address_line`, `city`, `country`. Optional with defaults: `status` (draft unless `published`), `description`, `bedrooms/bathrooms/area/latlng/features` |
| agent_id | Always from session (`CurrentUser(c).ID`), never from request body — a body-supplied `agent_id` is ignored (documented + tested) |
| Response | `201` with full property JSON including computed `display_price` when applicable |

## D. Backend: Property Read

| Criterion | Done looks like |
|---|---|
| GET one | `GET /api/v1/properties/:id` — public if `published`; else owning agent or admin only (unauthenticated → 401, wrong user/role → 403). Draft readable by owner + admin; archived same rule |
| GET list | `GET /api/v1/properties` — published only, no auth required, default `LIMIT 50 OFFSET 0` (documented bound, not search/filtering) |
| Currency | `?currency=EUR` returns `display_price {amount, currency}` converted via `exchange_rates` at read time; same currency or missing rate → falls back to canonical price (never errors, documented) |
| Response shape | Property JSON + `display_price` object; canonical `price_amount/price_currency` always present |

## E. Backend: Property Update/Delete

| Criterion | Done looks like |
|---|---|
| Endpoints | `PUT /api/v1/properties/:id` (full update of mutable fields), `DELETE /api/v1/properties/:id` (hard delete) |
| Auth | `RequireRole("agent","admin")` + ownership check: agent only if `property.agent_id == session user id` (check-then-act in handler: fetch row, compare, then update/delete — documented; single-query `WHERE agent_id=` alternative rejected because admin path needs any-owner access and error semantics differ 403 vs 404) |
| Semantics | Cross-agent modify → 403; admin any property → allowed; unauthenticated → 401; client → 403 |
| Status transitions | Any status value accepted from owner/admin (no transition state machine — deferred, per OPERATIONS.md guidance noted but out of scope) |

## F. Frontend: Minimal Property UI

| Criterion | Done looks like |
|---|---|
| Pages | `/properties` — published list; `/properties/[id]` — detail; `/properties/new` — agent create form (requires agent/admin session) |
| Consistency | Tailwind, same card/form style as Stage-01 `/register`/`/login` pages |
| Auth | Create form uses `credentials:include`; unauthenticated shows sign-in prompt |

## G. Multi-Currency Verification Surface

| Criterion | Done looks like |
|---|---|
| UI | Currency `<select>` on `/properties` and `/properties/[id]` calling `?currency=XXX`, showing converted `display_price` alongside canonical price |
| Rates source | Seeded `exchange_rates` only; no live API |

---

## Security / Authorization Notes (must be verified with real requests)

- Client cannot create/update/delete by any path (403).
- Agent B cannot modify Agent A's property (403) — real cross-agent test.
- `agent_id` from body ignored — real spoofing-attempt test.
- Draft not in public list, not readable unauthenticated or by unrelated user; readable by owner + admin.
- `RequireRole` 401 vs 403 semantics preserved.

## Deferred Items (must NOT be built)

- PostGIS / spatial types / spatial indexes
- Media/photo tables, upload endpoints, storage integration (not even schema stubs)
- Translations / locale-keyed content
- Live exchange-rate API
- Search / filtering / sorting beyond basic published list (no query params except `currency`, `limit`, `offset`)
- Leads / Inquiries / bookings / CRM

## Verification Commands

```
migrate -path db/migrations -database "$DATABASE_URL" up
migrate -path db/migrations -database "$DATABASE_URL" down 1  # per-migration reversibility
sqlc generate && git diff --exit-code internal/db  # twice
go vet ./... && go build ./...
go test -tags=integration ./internal/property -v
npm ci && npx astro build  # full completion in frontend/
# live API: register agent/client, create as agent, cross-agent 403, draft visibility, currency math
# GitHub Actions: push, check Actions tab run status for real
```
