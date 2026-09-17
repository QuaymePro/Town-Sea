# ORIENTATION — Town&Sea (REEDS)

> Generated 2026-09-17 by the primary implementation agent, from a full read of
> every authority doc, stage contract, progress log, hotfix report, CI file, and
> verification result. Read this at session start **alongside**
> `AGENT_WORKFLOW.md` and `LESSONS_LEARNED.md`. It summarizes; the underlying
> files remain authoritative.

---

## 1. Where the docs actually live

| Doc you may expect | Actual location |
|---|---|
| `AGENTS.md`, `Project.md`, `ARCHITECTURE.md`, `ROADMAP.md` | `REEDS-md-stack/` (root README points there) |
| `AGENT_WORKFLOW.md`, `LESSONS_LEARNED.md`, `ENVIRONMENT_SETUP.md` | Repo root (no `docs/` copies) |
| `STAGE_HISTORY.md` | Does not exist — history lives in `.ai/stage-*-progress.md` |
| `LOCKED_ARCHITECTURE.md` | Does not exist — locked decisions live in `.ai/AGENT_CONTRACT.md`, `.ai/stages/*.md`, `REEDS-md-stack/AGENTS.md` |
| Stage contracts | `.ai/stages/00-*` through `.ai/stages/12b-*.md` |
| Progress logs | `.ai/stage-00-progress.md` … `.ai/stage-12b-progress.md` |
| Stage-12B final report + hotfixes | `.ai/stages/12b-report.md`, `12b-hotfix-report.md`, `12b-hotfix2..4-report.md` |
| Master execution prompt (example) | `stage-04-master-execution-prompt.md` + `stage-04-locked-decisions.md` at root |

**Authority hierarchy** (`.ai/AGENT_CONTRACT.md`): 1) AGENT_CONTRACT, 2) ORCHESTRATION, 3) current stage contract. Contradictions are flagged, never silently resolved.

---

## 2. Architecture

### Stacks

- **Backend**: Go 1.25 + **Echo v4**, PostgreSQL 18 + **PostGIS**, **sqlc**-generated queries (no ORM), **golang-migrate**, stdlib `net/smtp` for email, AWS SDK Go v2 S3 client (S3-compatible endpoints: R2/MinIO/AWS), sentry-go (core v0.49.0 + sentryecho v0.44.1 — **do not upgrade past v0.44.x without migrating Echo**), `log/slog` JSON logging.
- **Frontend**: Astro 5 + TypeScript strict + Tailwind 3. **Vanilla TS in pages — no React/Vue islands** (locked at Stage-09). Leaflet (maps), SortableJS (drag reorder), `@astrojs/node` (SSR + filesystem sessions), `@astrojs/sitemap`, Playwright (chromium), ESLint 9 flat config, Husky + lint-staged, Node 24.

### No Redis — and why

Redis (and any caching layer) is in the AGENT_CONTRACT **Explicitly Prohibited** list; violating it requires explicit written approval. Rationale: modular-monolith minimalism, PostgreSQL is the single source of truth, no infra dependencies for dev/CI. It was **reconsidered and reaffirmed at Stage-04** ("do not raise this as an open question — it is closed") — rate limiting uses in-memory per-IP token buckets instead.

Also prohibited without written approval: ORMs, JWT/token auth, microservices, mandatory Docker, k8s, message brokers, speculative cloud infra (Terraform/Pulumi/provisions).

### Session auth, not JWT

Locked at Stage-01: opaque 32-byte crypto/rand token, stored **SHA-256-hashed** in `sessions`, cookie `HttpOnly; Secure (except documented dev exception); SameSite=Lax; Path=/`, **sliding 30-day** expiry refreshed per authenticated request. Passwords: argon2id (time=3, memory=64MB, threads=4, keyLen=32). Server-side revocation: logout deletes the row; middleware rejects sessions of **deactivated** users (Stage-11C).

### Astro over Next.js

The contract locks "Frontend framework: Astro" at Stage-00 — resolved, not revisited. Astro's static-first output matched the query-param detail-route convention (`/properties/detail?id=`) and the vanilla-TS architecture adopted at Stage-09. SSR was added later only where needed via `@astrojs/node`.

### Hybrid rendering

- **Static/prerendered (most pages)**: search, property detail (`?id=`), dashboards, leads, settings, admin, login/register, contact — data fetched client-side.
- **SSR (`prerender = false`)**: `/agents` (public directory) and `/agents/detail?slug=` (agent profile, Stage-12A/12B) so OG/JSON-LD render live server-side.
- Detail routes use query params, **not** `[id]` dynamic routes (would need SSR) — locked Stage-09 decision, reaffirmed in 11A/12A.

---

## 3. Data model

**Entities** (migrations 000001 → 000014):

| Table | Notes |
|---|---|
| `users` | role admin/agent/client; `deactivated_at` (11C); profile: `slug` (unique), `bio`, `social_links` JSONB, `avatar_url` (12B) |
| `sessions` | token_hash PK (SHA-256 of opaque token), sliding 30d |
| `properties` | single table incl. location columns; `location geography(Point,4326)` derived from lat/lng **by Postgres trigger** (Stage-05); GIST index |
| `exchange_rates` | seeded (no live API); missing rate falls back to canonical price, never errors |
| `leads` | deduped by unique `lower(email)` + handler retry-on-conflict (race-safe); status new/contacted/qualified/closed; optional agent assignment; source property_inquiry/contact_us |
| `inquiries` | one contact event per row; `property_id` **nullable** — NULL = general contact-us (message preserved); one lead → many inquiries |
| `notification_outbox` | + `attempts`, `last_attempted_at` (000010); statuses pending/sending/sent/failed |
| `property_media` | keys in DB; max 20/property, 15MB, JPEG/PNG/WebP by magic bytes; thumb 600px JPEG q80 |
| `saved_searches` | filters JSONB with real Stage-05 keys; `is_active`; `last_alert_sent_at` set to NOW on create |
| `slug_redirects` | old_slug PK → user_id, `expires_at` = NOW + `SLUG_REDIRECT_DAYS` (default 30) |

Query files: users, sessions, properties, property_search, property_media, exchange_rates, leads, inquiries, notification_outbox(+process), saved_searches, agent_profile, admin, schema_version.

**Lead vs Inquiry**: Lead = the deduped contact *identity*; Inquiry = one contact *event* (message) linked to a lead, optionally to a property. General contact-us = Inquiry with NULL property_id.

**notification_outbox processing**: in-process `notify.Processor` goroutine — 45s ticker, batch 50, **claim-first** (`pending→sending` + attempts+1, conditional so no double-claim), ≤3 attempts then `failed` permanently, per-row panic recovery, stopped in graceful shutdown. Sends via SMTP. **Under-send, never double-send** tradeoff is intentional. Saved-search **digest emails bypass the outbox** (AlertProcessor sends directly via `SendHTML`). `failed` rows have no admin retry UI yet (known limitation).

**slug_redirects**: on a settings slug change, insert `(old_slug, user_id, expires_at)` then update `users.slug`. Profile handler: live slug → serve; old slug unexpired → **301**; expired → delete + 404; else 404. `CleanupExpiredRedirects` query exists.

---

## 4. External services & graceful degradation

| Service | Degrade behavior |
|---|---|
| **SMTP email** (provider-agnostic `net/smtp`; current account is Resend free tier — delivers only to the account owner's address until a domain is verified) | `SMTP_HOST` unset → both processors never start (one log line, zero dials) |
| **S3-compatible storage** (R2 target; custom endpoint; **no ACL header** — bucket-level public read; DB stores keys, URLs derived at read) | `STORAGE_BUCKET` unset → upload/avatar endpoints return **501**; tests use fake in-memory storage |
| **Sentry** (Repanic:true mandatory; async; BeforeSend strips cookies/auth/bodies/query) | no DSN → complete no-op (tested) |
| **OSM tiles** (Leaflet, no key) | needs network at runtime only |
| **Currency** | seeded `exchange_rates` only — no live API (source is an explicit open PRD question) |

**Credentials**: environment variables only, auto-loaded from root `.env` via godotenv (missing file = production path, OS env). Placeholders in `.env.example`; `.env` gitignored; **CI runs with zero repository secrets**. Nothing in source control.

---

## 5. Stage history (one line each)

- **00** — repo scaffold, Go/Echo skeleton, Astro app, PG, migrations, sqlc, config, CI, `.ai/` infra.
- **01** — users/sessions/RBAC: argon2id register/login/logout, session middleware, RequireRole, admin user creation, auth UI.
- **02** — property aggregate: CRUD with ownership authz, read-time multi-currency, property pages.
- **03** — leads & inquiries: deduped leads, nullable-property inquiries, public submission, agent/admin lead access, contact/leads UI.
- **04** — hardening: in-memory rate limits (login 10, register 5, inquiries/contact 20 /min per IP), cookie-safety prod startup gate, outbox (write-only), contact-storage doc note.
- **05** — search: PostGIS column + trigger + GIST, static multi-variant queries, `/properties/search` (filters/keyword/radius/sort), search UI v1.
- **06** — media: storage interface + S3 client, upload/thumbnail/reorder/delete + property-delete cleanup, gallery UI.
- **07** — notifications: SMTP sender + outbox processor (claim-first, retries, panic isolation), templates.
- **08** — observability: slog JSON, request-ID + `X-Request-ID`, centralized `observe.RespondError` retrofit, gated Sentry — **byte-identical** responses.
- **09** — search UI: full public search (filters, map, grid/list, sort, pagination, URL state), mobile drawer, detail page, agent dashboard; vanilla-TS architecture; z-index-over-Leaflet hotfix.
- **10** — saved searches & alerts: CRUD/run/matches endpoints, digest AlertProcessor, save modal with "magic" names, dashboard.
- **11A** — agent listing management: dashboard create/edit, photo upload + SortableJS reorder, features editor, map picker, status modal.
- **11B** — lead management UI: lead list/detail with inquiry history, status modal, single+bulk reassign, email deep links → `/dashboard/leads/detail`.
- **11C** — admin dashboard: deactivation, `/admin/stats` + `/agents`, login/session deactivation checks, hub/users/agents/properties/system pages, Playwright suite 12/12.
- **12A** — sharing/SEO/profiles: user slug/bio/socials migration + backfill, slug utility, agent profile page, OG/Twitter/canonical, share buttons, JSON-LD, 5-yr badge, sitemap/robots.
- **12B** — profile polish: avatar_url + slug_redirects migration, 5 endpoints (users/me, avatar, agents directory), slug validation, settings page, polished profile, public directory, 5 E2E specs.
- **12B hotfixes 1–4**: rate-limit test mode (`RATE_LIMIT_LOGIN_PER_MIN=0`) + settings API URL; ESLint errors + generated-artifact ignores + push standing rule; **CI `e2e` job** + mobile-chrome disabled + test-data cleanup (+ admin hard-delete endpoint); seed column fix (`area_value`/`area_unit`) + directory test data + storage-conditional test skip.

**Biggest bug in the last 3 stages**: seed script inserted into non-existent `area` column → `pq: column "area" of relation "properties" does not exist` → blocked the whole CI E2E job (hotfix 4).
**Biggest architectural change in the last 3 stages**: the E2E layer as CI infrastructure (new `e2e` job with real PostGIS service, rate-limit-disabled backend, chromium-only projects, admin hard-delete + global-setup cleanup for `e2e-*` users).

---

## 6. Standing rules (cross-stage)

1. **Push before "stage complete"**: run `git log origin/main..HEAD`; if non-empty, push immediately and re-confirm empty.
2. **Commit per section** with `stage-NN: X — description`; never commit broken work; verify generated-code diffs (`git status -- internal/db/`) after every `sqlc generate`.
3. **Lint/format before commit**: Husky pre-commit runs lint-staged (eslint --fix on staged ts/astro/js) + gofmt check on staged Go files.
4. **Re-verify after the last edit**: `gofmt -l .` empty + full suite on final state only (stale results don't count).
5. **Honest reporting**: SKIPPED-with-reason and NOT-VERIFIED beat assumed-green; never claim a check without its output. PARTIAL is invalid in final acceptance (PASS/FAIL/NOT VERIFIED only).
6. **Credential-gated tests skip cleanly**: fake storage / disabled SMTP / Sentry no-op in tests; E2E photo-upload test uses `test.skip(!STORAGE_BUCKET)`; E2E backend starts with `RATE_LIMIT_LOGIN_PER_MIN=0`.
7. **Integration tests serially** (`-p 1`) — parallel packages share one DB and interfere.
8. **CORS sync**: `corsAllowMethods` in server.go must cover every registered method; `checkCORSMethodCoverage` WARNs at startup; green Go tests do NOT prove CORS — only a real browser does.
9. **Playwright mandatory** for any stage adding/modifying frontend: happy path + one authz check (404/403 mapping) + one friendly failure path; final report must include actual run output.

---

## 7. Testing layers

1. **Go unit tests** per package with fakes (sender, storage).
2. **Go integration tests** `-tags=integration` against `TEST_DATABASE_URL` / `townandsea_test` (never the dev DB; harness refuses same-DB-as-dev); **serial `-p 1`**.
3. **Frontend checks**: `astro check` (TS), `eslint`, `astro build`.
4. **Playwright E2E**: chromium only, 1 worker (serial — login rate limit), retries 1 in CI / 0 locally, real servers + seed + global-setup cleanup, HTML report artifact on failure.
5. **CI jobs**: backend-checks · frontend-checks · sqlc-verify (generated diff empty) · migration-check (up → down-all → up on `postgis/postgis:18-3.6`) · e2e.

**mobile-chrome is disabled** (commented out in `playwright.config.ts`): tests assume desktop viewport; Pixel 7 failed ~half the suite; re-enable by uncommenting the project block.

**E2E skip conditions**: storage unconfigured (photo upload); global-setup can't log in as admin (skips cleanup); admin + profile-agent accounts excluded from cleanup.

---

## 8. Workflow pattern

**Sequence**: `READ → INSPECT → RECONCILE → IMPLEMENT → VERIFY → SELF-QA → FIX → REPORT`.

- Contract: `.ai/stages/NN-*.md` (create from the master prompt's Section 5 if missing).
- Progress: `.ai/stage-NN-progress.md` — `pending / in-progress / complete` table with commits; resumable at any interruption.
- Finish: Final Report (fixed template ending `STAGE COMPLETE: YES/NO`) + push-confirm standing rule + hotfix reports as needed.

**Locked-decisions doc format**: "Reconciled decisions" table (prompt shorthand → reality/decision) → per-section `| Criterion | Done looks like |` tables → Explicitly Prohibited / Deferred lists → Verification Commands.

**Master execution prompt format**: `/goal` header → §0 read-before-modifying → §1 real recheck ("verified beats assumed") → §2+ locked decisions + per-section build specs → self-QA checklist → §12 stop conditions → §13 documentation → §14 final acceptance → §15 final report template.

**Stop conditions (genuine)**: missing/contradictory authority docs ("ARCHITECTURE DECISION REQUIRED"); locked tech challenged; system dependency unavailable; ambiguity with no disambiguation path; destructive DB ops without acknowledgement; prior stages broken on recheck.
**NOT stop conditions**: unfamiliar work needing research; first-attempt transient network failures (retry ≤3: 5s/15s/45s); fixable verification defects; creating the stage's own contract/progress files; slow machine; missing credentials (skip honestly).

**Network failure classes**: transient (retry ≤3 backoff) / persistent (stop after retries) / environmental (stop, suggest offline alternatives) / expected (stop with human instructions).

---

## 9. Known ambiguities / conflicts (flagged, unresolved)

1. **Doc paths** (see §1): orientation-style briefs referencing root-level AGENTS/Project/ARCHITECTURE/ROADMAP or `docs/AGENT_WORKFLOW.md` won't find them. No `STAGE_HISTORY.md` / `LOCKED_ARCHITECTURE.md` anywhere.
2. **stage-03-progress.md is stale**: its Decisions line says "General contact: Lead-only, no Inquiry row; property_id NOT NULL" — superseded by migration 000006 + the Stage-04 note (general contact = Inquiry with **NULL** property_id).
3. **Stage-00 criteria vs reality**: expected a `backend/` top-level dir with go.mod inside; actual layout is a repo-root Go module (`cmd/`, `internal/`, `db/`). Progress also mixes DONE/PARTIAL vocabulary vs ORCHESTRATION's pending/in-progress/complete.
4. **11C prohibition vs hotfix 3**: 11C forbade endpoints beyond its two and hard-deleting users; hotfix 3 added `DELETE /api/v1/admin/users/:id` for test cleanup. Documented justification exists — flagged as precedent needing explicit confirmation.
5. **Stale docs**: `frontend/e2e/README.md` "Layout" lists only 3 spec files (suite has ~15+); README + ENVIRONMENT_SETUP say "14 tests" (chromium now runs 36); 12B report's Known Issues recommends env var `RATE_LIMIT_LOGIN=0` (implemented name: `RATE_LIMIT_LOGIN_PER_MIN`).
6. **Hotfix 1 vs 2 overlap**: both cover the rate-limit test mode + settings API URL and both cite commit `be9c2f8`; ESLint fixes (`e9bf465`, `41f6861`) appear only in hotfix 2. The later report supersedes.
7. **Empty Commits tables** in progress files for 08, 09, 11A, 11B (hashes live in section rows / git history).
8. **Unverified (do not assume)**: `server.NewWithDB` naming in docs vs `server.New` in main.go; presence/current state of `checkCORSMethodCoverage` in server.go. Verify in server.go before relying on either.
9. **Housekeeping**: root carries gitignored artifacts (`server.exe`, `tmp-11b-server.exe`, `scripts.exe`, `*.log`, root-level stage-04 docs). Clean tree, but clutter.

---

## 10. Environment check (2026-09-17)

| Check | Result |
|---|---|
| `git log --oneline -5` | `a8443ce` (HEAD → main, origin/main) fix(e2e): clean lint errors + add husky pre-commit hook · `ab11450` · `e1d9664` · `ef75433` · `1cc86ba` — **local == origin/main** |
| `git status` | clean |
| `go build ./...` | exit 0 |
| `go vet ./...` | exit 0 |
| `gofmt -l .` | empty |
| `npm run lint` (frontend) | exit 0 — **0 errors, 0 warnings** (former 6-warning `no-explicit-any` baseline cleared; `jsonOrThrow` in `src/lib/api.ts` carries one documented `eslint-disable-next-line`) |
| `npx astro check` | completed; **no source-file errors**. Warnings are noise: `playwright-report/trace/*.js` bundles type-scanned (ESLint ignores them; astro check does not) + `eslint.config.js:4` deprecated `tseslint.config` overload (ts(6387)) |

**Proposed cleanup (not yet done)**: add `playwright-report/` + `test-results/` to the astro check exclude so output is unambiguous and faster.

E2E suite deliberately not run (per orientation rules — needs both servers + seed, ~5 min).

---

## 11. Open questions carried into Stage-12C

1. Landing page rendering: keep `/` static (client fetch) or switch to SSR for live featured/OG data?
2. Featured-property storage model: columns on `properties` (migration 000015 + sqlc regen) vs separate curated table; who curates?
3. Confirm hotfix-style additive endpoints (beyond a stage's locked list, with documented justification) remain acceptable precedent.
4. Should stale docs (§9 items 2/5, playwright.config header comment) be corrected during 12C, or left as historical record?
5. Keep the single `eslint-disable` on `jsonOrThrow`, or make it generic/typed and drop the disable?




