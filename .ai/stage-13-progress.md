# Stage-13 Progress — Deploy Live Demo to Render + Neon (Free Tier)

| Section | Status   | Verified | Commit  | Notes |
|---------|----------|----------|---------|-------|
| Recheck | complete | ✓        | —       | git clean @ 870974f; go build/vet/gofmt clean; unit suite green; npm lint 0 errors; frontend prod build OK |
| A       | complete | ✓        | 7f3005b | Stage contract `.ai/stages/13-deploy-free-tier.md` created |
| B       | complete | ✓        | 7f3005b | PORT fallback (LISTEN_ADDR→PORT→:8080), CORS_ORIGINS env; live PORT=9999 + ENVIRONMENT=production smoke verified; evil-origin CORS rejected |
| C       | complete | ✓ (docs) | d652175 | DEPLOYMENT.md §3 (Neon + PostGIS `CREATE EXTENSION`) |
| D       | complete | ✓ (docs) | d652175 | DEPLOYMENT.md §4–5 (migrate up + seed + PostGIS trigger verification) |
| E       | complete | ✓ (docs) | d652175 | DEPLOYMENT.md §6 + §8 backend env table (Go build/start, `/healthz`) |
| F       | complete | ✓ (docs) | d652175 | DEPLOYMENT.md §7 + §8 frontend table (Node 24, `node ./dist/server/entry.mjs`, build-time vars) |
| G       | defined  | live PENDING | d652175 | 10-item checklist in DEPLOYMENT.md §10 — live run awaits Sleone's Neon/Render signup + deploy |
| H       | complete | ✓        | d652175 | DEPLOYMENT.md (13 sections) + README Live Demo + limitations + troubleshooting |

Final verification record: `docs/DEPLOYMENT.md` §13. Integration suite
(`go test -tags=integration -p 1 ./...`) green. `npm run check` 0 errors.
Pushed: `d652175` on `origin/main` (`git log origin/main..HEAD` empty).

## Audit findings (B)

1. **PORT not respected** — `internal/config` read only `LISTEN_ADDR`
   (default `:8080`). Render injects `PORT`. FIXED: `listenAddrFromEnv()`
   resolves `LISTEN_ADDR` → `PORT` (":"-prefixed when bare) → `:8080`.
   Verified live: server binds `:9999` with `PORT=9999`.
2. **CORS hardcoded to localhost** — `internal/server/server.go` allowed
   only `http://localhost:4321|3000` with credentials; the Render frontend
   would fail browser preflight against the Render backend. FIXED:
   `CORS_ORIGINS` env (comma-separated), defaults unchanged. Verified live:
   trusted origin echoed in `Access-Control-Allow-Origin`, unknown origin
   gets no ACAO header.
3. **APP_BASE_URL** defaults to `http://localhost:4321` (email links) —
   env var already supported; documented as REQUIRED in DEPLOYMENT.md
   (master prompt's Section-10 list omitted it).
4. **B2 "private bucket" conflict** — storage code never presigns and
   derives public URLs from `STORAGE_PUBLIC_BASE_URL`; a private B2 bucket
   breaks image serving. Documented as limitation/requirement, no code change.
5. **Backend does not read `SITE_URL`** (master prompt Section-10 listed it
   for the backend service) — the equivalent backend var is `APP_BASE_URL`.
   Documented; no code change.
6. **Seeder reality check** — `scripts/seed.go` creates admin + client +
   properties only (no agent users/profiles); docs corrected to match.

## Post-deploy smoke test results (fill in after Sleone deploys)

| # | Check | Result |
|---|---|---|
| 1 | `/healthz` 200 | NOT VERIFIED (no deploy yet) |
| 2 | Landing renders | NOT VERIFIED |
| 3 | Search results via API | NOT VERIFIED |
| 4 | Property detail + map | NOT VERIFIED |
| 5 | Register flow | NOT VERIFIED |
| 6 | Admin login | NOT VERIFIED |
| 7 | Client login + saved searches | NOT VERIFIED |
| 8 | Public inquiry | NOT VERIFIED |
| 9 | `/agents` page | NOT VERIFIED |
| 10 | robots.txt + sitemap.xml | NOT VERIFIED |

## Stage-13B — PaaS blocked → generic-VM deploy pack (2026-09-18)

Render signup now requires credit-card verification (Verve not accepted);
Fly/Koyeb/Railway also unusable without cards or without free tiers.
Full write-up: `docs/DEPLOYMENT-BLOCKER.md`. Per explicit instruction,
the Stage-13 "no nginx/self-hosted VPS" restriction is superseded for the
deployment path only. **No application code changed.**

| Deliverable | Status | Verified |
|---|---|---|
| `deploy/systemd/townandsea-backend.service` | created | syntax reviewed; live systemd NOT VERIFIED (Windows host) |
| `deploy/systemd/townandsea-frontend.service` | created | same |
| `deploy/nginx/townandsea.conf` | created | live nginx -t NOT VERIFIED (no Linux host in agent env) |
| `deploy/setup.sh` | created | `bash -n` syntax check (see verification record) |
| `deploy/README.md` | created | — |
| `docs/DEPLOYMENT-BLOCKER.md` | created | — |
| README Live Demo | updated to honest blocked status | — |
| `docs/DEPLOYMENT.md` | status banner added | — |


