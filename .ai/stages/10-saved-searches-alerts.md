# Stage-10: Saved Searches & Email Alerts

**Objective:** Let users save search criteria and receive digest emails when new matching properties appear. Builds on Stage-05 search + Stage-07 SMTP without modifying either.

**Exit condition:** A–H DONE in `.ai/stage-10-progress.md`, each committed, all Section 10 checks green/SKIPPED-with-reason, Actions checked or honestly uncheckable.

---

## Documented deviations from prompt shorthand (real code wins, no backend changes to prior stages)

| Prompt text | Reality / decision |
|---|---|
| `internal/search/saved.go` | Code lives in `internal/property/saved.go` + `alerts.go` ("or similar package" explicitly allowed). Zero new import edges, direct reuse of `parseSearch`/`execSearch` internals, no exports churn |
| Filter keys `min_price, max_price, bedrooms, bathrooms, radius, page` | Stored + accepted keys are the REAL Stage-05 names: `price_min, price_max, bedrooms_min, bathrooms_min, radius_km` (+ `q, city, listing_type, property_type, lat, lng, sort, currency`). Unknown keys ignored on run |
| `id UUID PRIMARY KEY DEFAULT gen_random_uuid()` | No DB default; app generates UUIDv7 via `google/uuid` (project-wide convention since Stage-01) |
| Endpoints `/api/saved-searches` | Mounted at `/api/v1/saved-searches` (existing versioning convention) |
| Property links `/properties/[id]` | Real routes: `/properties/detail?id=` (static output, Stage-09 decision stands) |
| Dashboard "new matches" | Requires a small additive endpoint `GET /saved-searches/:id/matches` (count + matches since baseline). The `/run` endpoint alone cannot produce "since last alert" counts. Justified, documented |
| Initial `last_alert_sent_at` | Set to creation time (NOW) on save, so alerts fire only for genuinely future listings (prevents instant spam of old stock) |

## A. Database Schema + sqlc

| Criterion | Done looks like |
|---|---|
| Table | `saved_searches`: `id UUID PK`, `user_id UUID NOT NULL → users(id) CASCADE`, `name TEXT NOT NULL CHECK (1..200 chars)`, `filters JSONB NOT NULL DEFAULT '{}'`, `is_active BOOL NOT NULL DEFAULT TRUE`, `last_alert_sent_at TIMESTAMPTZ NULL`, `created_at/updated_at TIMESTAMPTZ DEFAULT now()`; indexes `(user_id)`, `(is_active)` |
| Migration | `000011_saved_searches.up/down.sql`, reversible |
| Queries | `CreateSavedSearch`, `ListSavedSearchesByUser` (own, newest first), `GetSavedSearchByID`, `UpdateSavedSearch` (name/is_active), `DeleteSavedSearch`, `ListActiveSavedSearches` (for processor, ordered oldest-alert-first), `TouchSavedSearchAlert` (set last_alert_sent_at=now) |

## B. Backend API (all session-authenticated; users see only own rows)

| Criterion | Done looks like |
|---|---|
| `POST /api/v1/saved-searches` | Body `{name, filters}`; validates name non-empty ≤200, filters is object with known keys + values passing the SAME `parseSearchParams` validation (reused, not duplicated); sets last_alert_sent_at=NOW; 201 with row |
| `GET /api/v1/saved-searches` | Own rows with per-search `new_matches` count (computed via matches-since logic, capped) |
| `GET /api/v1/saved-searches/:id` | Own row or 404 (never 403 — no existence leak, consistent w/ leads pattern); includes `new_matches` |
| `PUT /api/v1/saved-searches/:id` | `{name?, is_active?}`; name validated when present; resume keeps last_alert_sent_at unchanged |
| `DELETE /api/v1/saved-searches/:id` | Own row; 404 otherwise; 200 message |
| `POST /api/v1/saved-searches/:id/run` | Executes stored filters through the SAME exec path as `Search` (refactored, not duplicated); returns `{properties, limit, offset, sort}` shape |
| `GET /api/v1/saved-searches/:id/matches` | Matches with `created_at > baseline` where baseline = last_alert_sent_at or saved-search created_at; capped (limit param, max 50); used by dashboard badge + processor shares the helper |
| Errors | `observe.RespondError` everywhere; 401 unauthenticated |

## C. Background Alert Processor

| Criterion | Done looks like |
|---|---|
| Type | `AlertProcessor` in `internal/property/alerts.go` (same package = direct search reuse; `notify.Sender` interface imported — no cycle: notify imports only db) |
| Schedule | Ticker from `ALERT_INTERVAL` env (duration string, default `15m`; invalid → warn + default). Started/stopped in server Shutdown alongside notifyProc |
| Pass | List active searches → per search (recover-isolated): run filters (limit 100), keep `created_at > baseline`, cap 10/search → group by user → one digest email per user with matches → on SUCCESS update last_alert_sent_at=NOW per included search; failures/empty leave it untouched |
| SMTP absent | Processor never starts (same pattern as notifyProc: log once, nil). Fake/Disabled senders in tests |
| Panic/shutdown | Per-search recover (poison search → logged, skipped, others continue); Stop() via context cancel + WaitGroup, bounded by Shutdown timeout |

## D. Email Content

| Criterion | Done looks like |
|---|---|
| Format | multipart/alternative via new `SendHTML` on `notify.Sender` (+ Fake/Disabled/SMTP impls — additive, Stage-07 `Send` untouched) |
| Digest | Subject `New properties match your saved searches` (no emoji — deliverability); per search: name, filter summary, up to 5 properties (thumbnail <img> or styled placeholder div note, title, price, city, detail link); "view all" link (`/properties?` + stored filters); footer manage link (`/dashboard/saved-searches`); plain-text part mirrors content |
| Agent note | Code comment: strong primary image advice (as specified) |

## E. Frontend Save Modal + Magic

| Criterion | Done looks like |
|---|---|
| Button | "Save this search" on `/properties`, rendered only when `/auth/me` succeeds; posts current URL-state filters |
| Modal | Name input (pre-populated summary), Magic button (sparkle animation, template names from live filters), read-only filter summary, Cancel/Save; success → toast + dashboard link |
| Magic | Pure client-side templates (beds/type/price-range/city/keyword/rent variants + date fallback); documented in contract |

## F. Dashboard (`/dashboard/saved-searches`)

| Criterion | Done looks like |
|---|---|
| Cards | Name, filter summary, Active/Paused badge, new-matches count, relative last-alert time, View/Edit/Pause-Resume/Delete with confirm modal; empty state per spec |

## G/H. View Results + Pause

| Criterion | Done looks like |
|---|---|
| View Results | Navigate to `/properties?<stored filters>` (page resets to 1); search page boots from URL (existing behavior) |
| Pause | `is_active=false` skipped by processor (verified); resume keeps baseline; no immediate send |

---

## Verification Commands

```
migrate -path db/migrations -database "$DATABASE_URL" up
migrate ... down 1 && migrate ... up
sqlc generate (twice, identical hashes)
go build ./... && go vet ./... && gofmt -l .   # empty
go test ./... && go test -tags=integration -p 1 ./internal/...
npm ci && npm run build && npm run check && npm run lint
# live: save→run→matches→pause→delete; inquiry→property→alert tick→digest content; dashboard flows
# push + check Actions
```
