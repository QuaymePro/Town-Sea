# Stage-13 Progress — Deploy Live Demo to Render + Neon (Free Tier)

| Section | Status      | Verified | Commit | Notes |
|---------|-------------|----------|--------|-------|
| Recheck | complete    | ✓        | —      | git clean @ 870974f; go build/vet/gofmt clean; unit suite green; npm lint 0 errors; frontend prod build OK |
| A       | complete    | ✓        | (this) | Stage contract `.ai/stages/13-deploy-free-tier.md` created |
| B       | complete    | ✓        | (this) | PORT fallback (LISTEN_ADDR→PORT→:8080), CORS_ORIGINS env; live PORT=9999 + ENVIRONMENT=production smoke verified; evil-origin CORS rejected |
| C       | in-progress | —        | —      | Neon setup docs |
| D       | pending     | —        | —      | Migration + seed docs |
| E       | pending     | —        | —      | Render backend docs |
| F       | pending     | —        | —      | Render frontend docs |
| G       | pending     | —        | —      | Smoke test checklist (defined in stage doc; live run pending Sleone deploy) |
| H       | pending     | —        | —      | docs/DEPLOYMENT.md + README |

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
