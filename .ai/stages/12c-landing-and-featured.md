# Stage-12C: Landing Page Rebuild + Featured Property System

**Objective:** Rebuild `/` as a real landing page (SSR) backed by a minimal featured-property system: one column, one toggle, one query. Plus 4 stale-doc corrections and eslint-disable cleanup. No other scope.

**Exit condition:** A–H DONE in `.ai/stage-12c-progress.md`, each committed, all Section-10 checks green (or SKIPPED-with-reason).

---

## Reconciled decisions (locked, do not revisit)

| Topic | Decision |
|---|---|
| Landing rendering | **SSR** (`prerender = false`) — live featured data + OG; mirrors `/agents` |
| Featured storage | `properties.featured BOOLEAN NOT NULL DEFAULT FALSE` — column, NOT a curated table; `featured_rank` deferred |
| Curation | Admin-only toggle on `/dashboard/admin/properties` |
| Hotfix/additive endpoint precedent | Allowed **only** with documented justification + no existing response-shape change; codified in `AGENT_WORKFLOW.md` |
| Stale docs | Corrected during this stage (historical hotfix-report overlap left untouched) |
| eslint | Remove the `jsonOrThrow` disable; generic + typed call sites (`unknown` + narrowing, never `any`) |

---

## A. Migration 000015_featured_properties
- `ALTER TABLE properties ADD COLUMN featured BOOLEAN NOT NULL DEFAULT FALSE;` — reversible (down drops the column).
- Update sqlc schema/queries + regenerate; verify `git diff -- internal/db/` only contains the new column/queries.

## B. New queries (sqlc)
- `ListFeaturedProperties` — `featured = true AND status = 'published' ORDER BY created_at DESC LIMIT $1`
- `SetPropertyFeatured` — `UPDATE properties SET featured = true WHERE id = $1`
- `UnsetPropertyFeatured` — `UPDATE properties SET featured = false WHERE id = $1`
- Column order discipline (LESSONS #4): new column goes LAST in every SELECT/RETURNING.

## C. New endpoints (backend)
- `POST /api/v1/admin/properties/:id/feature` — admin only → `SetPropertyFeatured`
- `DELETE /api/v1/admin/properties/:id/feature` — admin only → `UnsetPropertyFeatured`
- `GET /api/v1/properties/featured?limit=6` — public; featured+published, `created_at DESC`, limit cap (≤50); **fallback padding** with most-recent published (excluding already-included) to fill up to `limit`.
- All errors via `observe.RespondError`; slog logging; unit tests for admin gating + fallback logic.
- No changes to existing endpoints or response shapes (featured flag may ride along in existing property responses — allowed, additive only).

## D. Landing page rebuild (`/`)
- `export const prerender = false;` — frontmatter fetches featured properties server-side before render.
- Sections: Hero (headline, sub, search CTA → `/properties`, "Browse agents" → `/agents`, static background image), Featured Properties grid (up to 6, reuse Stage-09 card patterns; hide section when empty), How It Works (3 static steps, inline SVG icons), For Agents (CTA → `/register`), Footer (About/Contact/Terms/Privacy → `#`, social icons WhatsApp/X/LinkedIn/Facebook → `#`, copyright).
- JSON-LD Organization (verify still emitted); OG tags use top featured property cover image, generic fallback; canonical kept.
- No testimonials, no stats, no newsletter, no chat, no UI libraries.

## E. Admin featured toggle (`/dashboard/admin/properties`)
- Per-row Feature/Unfeature toggle; same modal pattern as Stage-11A status modal; toast; row updates in place; POST/DELETE to the new endpoints.

## F. Documentation cleanup
1. `.ai/stage-03-progress.md` — append superseded note (NULL property_id, migration 000006).
2. `frontend/e2e/README.md` — update test counts (36 chromium tests, ~15 specs) + layout list.
3. `frontend/e2e/playwright.config.ts` — header comment current (chromium only; CI e2e job exists; mobile commented out).
4. `.ai/stages/12b-report.md` — note implemented env var name is `RATE_LIMIT_LOGIN_PER_MIN` (report's `RATE_LIMIT_LOGIN` recommendation superseded).
5. Hotfix-report overlap NOT touched (historical record).

## G. eslint-disable cleanup (`frontend/src/lib/api.ts`)
- `jsonOrThrow<T>` generic; body parsed as `unknown`; error path runtime-validated; every call site annotated (`jsonOrThrow<Property>(res)` etc.). No `any` anywhere. Lint stays 0/0.

## H. Playwright E2E
- `landing.spec.ts` (hero, CTAs, how-it-works, footer), `landing-featured.spec.ts` (featured render + fallback), `admin-feature-toggle.spec.ts` (toggle on → visible on `/`; off → gone).
- global-setup ensures/creates a featured property for landing tests, or spec self-provisions.
- All existing specs keep passing.

## Explicitly prohibited
Testimonials/reviews · platform stats · blog/press · newsletter · live chat · A/B infra · custom OG image generation · UI libraries · `featured_rank` · modifying existing endpoints/shapes · SSR for other pages · editing historical hotfix reports.

## Verification commands
```
migrate -path db/migrations -database "$DATABASE_URL" up / down 1 / up   # 000015 reversible
sqlc generate && git diff --exit-code -- internal/db   # after regen
go build ./... && go vet ./... && gofmt -l .            # empty
go test ./... && go test -tags=integration -p 1 ./internal/...
npm ci && npm run build && npm run check && npm run lint
# SSR: curl localhost:4321/ → featured titles, og:image (featured cover), ld+json Organization
# E2E: npm run e2e (servers up, RATE_LIMIT_LOGIN_PER_MIN=0, seed applied)
# git diff --name-only -- '*.go' → only A/B-scoped files
# push + check Actions
```
