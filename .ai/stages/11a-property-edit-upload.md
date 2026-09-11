# Stage-11A: Property Edit + Photo Upload UI

**Objective:** Agents manage listings end-to-end in the UI (create, edit, photos, features, coordinates, status). Frontend-only on Stage-02/06 endpoints; zero backend changes.

**Exit condition:** A–G DONE in `.ai/stage-11a-progress.md`, each committed, all Section 10 checks green, Actions checked or honestly uncheckable.

---

## Reconciled decisions (read before implementing)

| Prompt/locked text | Reality / decision |
|---|---|
| Edit route `/dashboard/properties/[id]/edit` | Static Astro output has no SSR dynamic routes (Stage-09 decision stands): edit page is `/dashboard/properties/edit?id=X` (query param, same as `/properties/detail?id=` convention) |
| "Non-owner agent → 404 (matches Stage-02)" | Backend returns **403** for cross-agent GET-of-draft/PUT (Stage-02 doc + handler code). The **edit page maps 403 → identical "not found" screen** as 404 (no existence leak), plus a client-side ownership check (`agent_id` vs `/me`, admin bypass) for published properties that GET 200 publicly. UI behavior = 404; backend untouched |
| Endpoints `/api/properties/...` | Real routes are versioned: `/api/v1/properties/...` |
| Reorder endpoint "if missing, STOP" | Verified present: `PATCH /:id/media/reorder` with `{order:[ids]}` full-set validation (Section G pre-verified, no blocker) |
| DnD library | **SortableJS** (+ `@types/sortablejs`): framework-agnostic, ~40KB, works with vanilla-TS pages (Stage-09 architecture is vanilla, no React islands — `@dnd-kit` is React-only, rejected) |
| Features value typing | **Auto-detect on save** (`"true"/"false"` → boolean, numeric → number, else string); no type dropdown (less UI, round-trips cleanly) |
| Shared form | One `src/lib/property-form.ts` (read/fill/validate/dirty) used by both `new` and `edit` pages — no duplication (Stage-09 reuse rule) |
| Legacy `/properties/new` (Stage-02 basic form) | Preserved as-is; the full form lives at `/dashboard/properties/new`. No redirect change (out of scope) |
| PUT is full-update | Form always sends the complete object (edit loads first; new builds fresh). Partial PATCH does not exist — never send partial bodies |

## A. Property Edit UI (`/dashboard/properties/edit?id=X`)

| Criterion | Done looks like |
|---|---|
| Load | `GET /api/v1/properties/:id` (cookie sent, owner can load drafts) |
| Auth gates | Unauthenticated → sign-in prompt; 403/404 on load → identical not-found screen; loaded-but-not-owner (`agent_id` ≠ me, non-admin) → same not-found screen |
| Form | Full Stage-02 schema fields (see shared module) |
| Save | `PUT` full object → stay on page + toast; backend 400 messages inline per-field where mappable, else form-level error box |
| Dirty | `beforeunload` + in-app link guard while dirty; cleared on save |

## B. Create New Listing UI (`/dashboard/properties/new`)

| Criterion | Done looks like |
|---|---|
| Form | Same shared form, no initial fetch, status defaults `draft` |
| Save | `POST /api/v1/properties` → redirect to `/dashboard/properties/edit?id=<new>` (add photos immediately) |
| Auth | Agent/admin only (backend `RequireRole`); others get sign-in/role prompt like legacy page |

## C. Photo upload + management (edit page section)

| Criterion | Done looks like |
|---|---|
| Upload | Drop zone + picker, `photo` multipart field, sequential multi-file, per-file progress (XHR for progress events; fetch has no upload progress), client pre-checks (jpeg/png/webp by MIME+extension, 15MB) with instant feedback; backend 400/501 surfaced per file |
| View | Thumbnail grid from `GET .../media`, position-0 badged `Primary` |
| Reorder | SortableJS drag → `PATCH .../media/reorder` with full id order; failure rolls the grid back to server order |
| Delete | Trash + confirm modal → `DELETE .../media/:mediaId`; cover delete → next becomes cover (backend positions; UI re-renders from server) |
| Empty state | "No photos yet. Upload your first photo to make this listing stand out!" |

## D. Features JSONB editor

| Criterion | Done looks like |
|---|---|
| Rows | `[key input + datalist] [value input] [remove]`, `+ Add feature`; known keys: `has_pool, has_garden, has_garage, has_balcony, furnished, year_built, floor, heating, parking_spots, sea_view`; free-form keys allowed |
| Save path | Auto-detect value types on serialize; sent as `features` in the PUT body; round-trip verified (reload shows same rows) |

## E. Map picker (lat/lng)

| Criterion | Done looks like |
|---|---|
| Picker | `createPickerMap` in `lib/map.ts` (additive): click sets pin, marker draggable, `onChange` syncs inputs; manual entry parses on input and moves pin; `Clear` button for "no coordinates" |
| Validation | lat −90…90, lng −180…180, both-or-neither (backend has no partial-geo rule on PUT, but radius search needs the pair — enforce pair client-side, omit both when cleared) |
| Mobile | `h-64` touch map, tap-to-set works via Leaflet tap; fields editable by hand |

## F. Dashboard card actions (`/dashboard/properties`)

| Criterion | Done looks like |
|---|---|
| Actions | `Edit` → edit page (replaces "soon" placeholder); `View public` → detail link (kept); `Status` → modal (Draft/Published/Archived radio + confirm) → `PUT` full object with only status changed → card badge updates |
| Header | `+ New listing` → `/dashboard/properties/new` |

## G. Backend verification

No `.go` changes. `git diff --name-only -- '*.go'` must be empty at the end. Backend suites must stay green.

---

## Verification Commands

```
go build ./... && go vet ./... && gofmt -l .   # empty modulo pre-existing alerts.go note
go test ./... && go test -tags=integration -p 1 ./internal/...
npm run check && npm run lint && npm run build   # 14 pages (12 + new + edit)
# live: create → dashboard → publish → public search; edit title → detail;
# 3 photos → reorder → delete → 2 remain, first Primary; cross-agent → not-found;
# unauth → sign-in; features round-trip; picker → radius search; status modal ×3
# push + check Actions
```
