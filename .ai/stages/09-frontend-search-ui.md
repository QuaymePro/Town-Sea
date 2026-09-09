# Stage-09: Frontend Search UI

**Objective:** Functional, responsive property discovery frontend: public search with filters + Leaflet map + sorting/pagination/URL state, property detail with inquiry form, agent dashboard search. Frontend-only; zero backend changes.

**Exit condition:** A–E DONE in `.ai/stage-09-progress.md`, each committed, all Section 10 checks green, Actions checked or honestly uncheckable.

---

## A. Public Property Search Page (`/properties`)

| Criterion | Done looks like |
|---|---|
| Endpoint | Existing `GET /api/v1/properties/search`; params as implemented (q, price_min/max, listing_type, property_type, bedrooms_min, bathrooms_min, city, lat/lng/radius_km, sort, limit/offset, currency). NO backend change — param names verified against `parseSearch` |
| Filters | Sidebar (desktop): keyword (debounced), price min/max, listing radio (Sale/Rent/Both→omit), property-type select, bedrooms/bathrooms min, city text, radius toggle + km (requires lat+lng; incomplete trio rejected client-side before fetch, matching backend 400 rule) |
| Badge + clear | Active-filter count badge; "Clear All" resets |
| Map | Leaflet + OSM tiles, pins per result, popup (title + price + detail link), viewport fitBounds on results, radius circle when geo active |
| Results | Grid (default, 3/2/1 cols) / list toggle; cards with cover thumbnail, title, price, city/country, beds/baths, listing badge, distance when present |
| Sort/pagination | newest/price_asc/price_desc/distance dropdown; fixed limit 12; Prev/Next + sliding numbered window (backend returns no total — numbered links cover visited pages + next; documented, no backend change) |
| URL state | All filter/sort/page state in query params; load restores from URL; shareable |

## B. Mobile-Responsive Filter UI

| Criterion | Done looks like |
|---|---|
| Drawer | Filters collapse to left slide-out drawer under `md` breakpoint, "Filters" button with count badge, Apply closes + refreshes |
| Touch | `py-2.5`/min-height targets on inputs/buttons in drawer |
| Map | Stacks above results on mobile |

## C. Property Detail Page

| Criterion | Done looks like |
|---|---|
| Route | Existing `/properties/detail?id=` convention kept (static Astro output; `[id]` dynamic routes would need SSR — documented why not) |
| Content | All existing fields + single-pin Leaflet map (when lat/lng present) + features rendered as key/value list (not raw JSON) + agent reference |
| Agent name | NOT available from any public endpoint (response carries only `agent_id`); page shows short agent reference. A public agent-directory endpoint is a deferred backend item — documented, not built |
| Inquiry | Existing form kept and verified end-to-end (creates Lead/Inquiry) |
| Drafts | Non-owner gets backend 401/403/404 → friendly message (existing behavior, verified) |

## D. Agent Dashboard (`/dashboard/properties`)

| Criterion | Done looks like |
|---|---|
| Data | `GET /api/v1/properties/mine` (session-scoped, any status, limit 100) — ownership enforced backend-side; status filter applied client-side (Draft/Published/Archived/All) |
| UI | Reuses search UI shell (filters meaningful to owned lists: keyword/city/type/status; price/sort client-side where backend lacks params — document exactly what filters client-side) |
| Actions | Edit → placeholder ("coming soon", edit UI deferred); View public link |
| Auth | Unauthenticated → sign-in prompt (401 from /mine) |

## E. Component Architecture

| Criterion | Done looks like |
|---|---|
| Choice | **Vanilla TS in Astro pages (no React/Vue)**: existing pages already use this pattern successfully; search UI needs are fetch + DOM + Leaflet (all imperative-friendly); avoids adding react, react-dom, @astrojs/react, react-leaflet (~150KB+) for state easily held in URL + module vars. Documented |
| Reuse | Shared `src/lib/` TS modules (api client, money/format/escape helpers, Leaflet loader) imported by pages; NOT duplicated per page |
| Leaflet | npm `leaflet` (+ `@types/leaflet`), bundled by Vite; circleMarker pins (avoids bundler icon-asset issue); OSM tiles at runtime |

---

## Verification Commands

```
npm ci && npm run build     # full completion, 10+ pages
npm run check && npm run lint
go build ./... && go vet ./... && gofmt -l .   # empty; backend untouched
go test ./... && go test -tags=integration -p 1 ./internal/...   # parity
# live: filters/map/URL/detail/inquiry/dashboard against dev backend
# push + check Actions
```
