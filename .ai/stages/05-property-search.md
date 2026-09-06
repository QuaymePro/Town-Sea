# Stage-05: Property Search & Filtering

**Objective:** Add PostGIS-backed radius search, combinable structured filters, simple keyword search, and extended pagination/sorting on top of the Stage-02 property read path. Published-only, always.

**Exit condition:** A–F DONE in `.ai/stage-05-progress.md`, each committed, all Section 10 checks green, Actions checked or honestly uncheckable.

---

## A. PostGIS + Schema

| Criterion | Done looks like |
|---|---|
| Extension | `CREATE EXTENSION IF NOT EXISTS postgis;` in migration (requires system-level PostGIS install — documented what was needed) |
| Column | `location geography(Point, 4326)` NULL-able on `properties`; lat/lng stay source of truth for display/edit |
| Backfill | Same migration: `UPDATE … SET location = ST_SetSRID(ST_MakePoint(longitude, latitude), 4326)::geography WHERE lat+lng NOT NULL` (lon-first order) |
| Sync | **Postgres trigger** maintaining `location` on INSERT/UPDATE from lat/lng (NULL when either NULL). Rationale: robust against future write paths forgetting to sync; single place, no app-code duplication across create/update |
| Index | GIST on `location` |
| Down | Drops trigger + column + index; leaves extension enabled (safer default — other objects may depend on it; documented choice) |

## B. sqlc Search Query Design

| Criterion | Done looks like |
|---|---|
| Approach | **Multiple static query variants, not one mega-query**: `SearchProperties` (all structured filters + keyword via `sqlc.narg` nullable params, fixed `ORDER BY created_at DESC`), `SearchPropertiesByPrice` (ASC/DESC variants or one query with CASE ordering — decide at implementation; simplest that stays static), `SearchPropertiesByDistance` (ST_DWithin + ST_Distance ordering). Rationale: sqlc cannot build dynamic SQL; CASE-based dynamic ORDER BY in one query defeats index use and readability. A few explicit variants keep every query planner-friendly and reviewable. Distance returned as extra column only in the radius variant |
| Filters | published-only always; price_min/max (NUMERIC as string params, compared as numeric); listing_type/property_type exact; bedrooms_min/bathrooms_min `>=`; city text = case-insensitive partial match against **city only** (documented: address_line stays out to keep semantics predictable); keyword = ILIKE `%q%` on title OR description |
| Radius | `ST_DWithin(location, ST_SetSRID(ST_MakePoint($lon,$lat),4326)::geography, $meters)`; radius input in km → ×1000 in handler |
| Paging | LIMIT/OFFSET applied after filters (Stage-02 pattern: default 50, cap 100) |

## C. Search Endpoint

| Criterion | Done looks like |
|---|---|
| Route | New `GET /api/v1/properties/search` (existing list endpoint untouched — Stage-02 behavior preserved exactly) |
| Params | `price_min, price_max, listing_type, property_type, bedrooms_min, bathrooms_min, city, q, lat, lng, radius_km, sort (newest|price_asc|price_desc|distance), limit, offset, currency` |
| Validation | price_min<=max; enums validated; lat/lng/radius_km all-or-nothing (partial geo → 400); `sort=distance` without center → **fall back to newest** (documented: lenient, never 400s a browsable page); radius<=0 → 400 |
| Auth | Public, no auth (published-only, consistent with list) |

## D. Currency-Aware Results

| Criterion | Done looks like |
|---|---|
| Reuse | Same `toResponse`/`display_price` path as Stage-02 reads (shared helper, not duplicated); `?currency=` honored |

## E. Frontend Search UI

| Criterion | Done looks like |
|---|---|
| List page | Filter inputs (price min/max, listing_type, property_type, bedrooms/bathrooms min, city, keyword), lat/lng/radius inputs (manual — no map), sort select (distance option only meaningful with center; UI hints this) |
| Result count | Visible count proves narrowing |

## F. Verification Surface

| Criterion | Done looks like |
|---|---|
| Proof | Result count + actual list; radius excludes distant properties (hand-checked distances); combined filters strictly narrow |

---

## Verification Commands

```
SELECT postgis_version();   # extension present
migrate ... up / down 1 / up
sqlc generate (twice, identical)
go vet ./... && go build ./... && gofmt -l . (must be EMPTY)
go test -tags=integration ./internal/property -v
npx astro build   # full completion
# live: seeded coords → radius in/out, distance order, filter combos, draft-never-leaks (all filters+keyword+radius at once), keyword case-insensitivity, currency on results, pagination of narrowed set
# EXPLAIN on radius query (GIST use, advisory)
# push + check Actions run for real
```
