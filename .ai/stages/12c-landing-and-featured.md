# STAGE-12C IMPLEMENTATION REPORT

**Status: COMPLETE** — all criteria A–H DONE, verified, committed (6 commits).

Stage-00 through 12B baselines re-verified (go build/vet/fmt, unit + integration exit 0,
frontend lint exit 0, astro check clean for src after helper-path fix, E2E 42 passed /
0 failed / 3 skipped). 12C adds: migration 000015 (reversible, verified down/up),
3 featured endpoints (admin-gated + public fallback), SSR landing page, admin toggle,
4 doc cleanups, jsonOrThrow<T> generic, 3 new E2E specs (8 tests).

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

## Verification results (Section 10, evidence)

| Check | Result | Evidence |
|-------|--------|----------|
| go build / go vet / gofmt -l | PASS | build exit 0; vet exit 0; `gofmt -l .` empty |
| go test ./... | PASS | UNIT_EXIT=0, 24 packages ok, 0 FAIL |
| integration -p 1 | PASS | INTEGRATION_EXIT=0 |
| Go diff scope | PASS | `internal/admin/feature.go`, `internal/property/featured.go`, `featured_test.go`, sqlc regen (`models.go`, `properties.sql.go`, `property_search.sql.go`, `agent_profile.sql.go` — last one: column-order fix), `property.go`/`search.go` (featured passthrough), `server.go` (route registration), `media_test.go` (featured-aware assertion) |
| Migration reversible | PASS | down → `featured` column count 0; up → 1; `schema_migrations` 15 clean |
| Non-admin rejected | PASS | integration tests assert 401/403; login probe 13×401 no-429 |
| Fallback padding | PASS | live: featured endpoint returns fallback set with `featured:false` when none flagged |
| npm ci + astro build | PASS | exit 0 |
| astro check | PASS | 0 errors in src; only residual warnings: eslint-config deprecation + playwright-report artifacts (excluded going forward) |
| npm run lint | PASS | exit 0 (0 errors, 0 warnings) |
| SSR curl: featured | PASS | live HTML (~56KB) contained `DBG Villa` server-side |
| SSR curl: og:image | PASS | present (fell back to `/og-default.png` — only 1 seeded property, 0 media) |
| SSR curl: ld+json | PASS | Organization JSON-LD present |
| E2E full suite | PASS | `42 passed (3.7m)`, 3 skipped, 0 failed; 12C specs [3/45],[22–28/45] all green |
| Live toggle flow | PASS | API probe: POST →200, featured= true; DELETE →200, fallback resumes |
| Defect fixed in-pass | — | `astro check` caught `./helpers/auth` → fixed to `../helpers/auth` in both new specs before final run |

## Defects found and fixed (in-pass)

1. E2E helper import path (`./helpers/auth` → `../helpers/auth`) — caught by astro check, fixed pre-run.
2. Toggle spec substring assertion (`toContainText('Feature')` matched `★ Featured`) — hardened to exact button assertion.
3. Rate-limit flakiness — E2E backend must run with `RATE_LIMIT_LOGIN_PER_MIN=0` (per ENVIRONMENT_SETUP.md:66 / README / ci.yml:158); stale Vite dep cache (leaflet 504) after `npm ci` — cleared `node_modules/.vite`, restarted dev server.

## Deferred items

- `featured_rank` ordering (explicitly prohibited this stage).
- Real About/Contact/Terms/Privacy routes (footer uses `#`).
- Real social links (all `#`).
- Astro-check exclusion of `playwright-report/`/`test-results/` already applied (tsconfig); `tseslint.config` deprecation warning remains (upstream, harmless).

## Remaining risks

- Dev-only seed has 1 property / 0 media — OG fallback path is the exercised path locally; cover-image OG path covered by integration/unit, not live media.
- GitHub Actions result: **cannot verify from this box** (no gh CLI / network check run); push pending — CI expected green given local parity (build+vet+unit+lint+check).

## Acceptance criteria (A–H)

| Criterion | Verdict |
|-----------|---------|
| A. Migration 000015 + sqlc | PASS |
| B. 3 backend endpoints + tests | PASS |
| C. Admin featured toggle | PASS |
| D. Landing page rebuild (SSR + sections + OG/JSON-LD) | PASS |
| E. Documentation cleanup (4 files + workflow rule) | PASS |
| F. eslint-disable cleanup (generic jsonOrThrow, lint 0/0) | PASS |
| G. Playwright E2E (3 specs, 8 tests) | PASS |
| H. (report/verification — this file) | PASS |

**STAGE COMPLETE: YES**

## Commits

| Section | Commit | Description |
|---------|--------|-------------|
| A+B | `53ad3eb` | featured column migration, sqlc queries, endpoints, integration tests |
| E | `7f85c58` | doc cleanup + hotfix-endpoint standing rule |
| C | `b9e00ca` | admin Feature/Unfeature toggle |
| D | `4436efe` | SSR landing page rebuild |
| F | `9491ca2` | jsonOrThrow<T> generic + astro-check exclusions |
| G | `27dfbb0` | landing + featured E2E specs, SSR landing, toggle, OG fallback image |
