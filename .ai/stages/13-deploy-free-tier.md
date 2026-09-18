# Stage-13 — Deploy Live Demo to Render + Neon (Free Tier)

**Status:** in-progress
**Goal:** Make the working local application publicly accessible at a
$0/month cost. Sleone performs the account signups and dashboard clicks;
the agent audits/fixes deployment compatibility, writes step-by-step
documentation, and verifies after deploy.

---

## Locked Decisions (A — Infrastructure)

| Layer | Choice | Cost |
|---|---|---|
| Database | Neon free tier (PostgreSQL 16/17 + PostGIS) | $0 |
| Backend hosting | Render Free Web Service (Go binary) | $0 |
| Frontend hosting | Render Free Web Service (Astro SSR, Node 24) | $0 |
| Storage | Existing Backblaze B2 bucket | $0 (existing) |
| Email | Existing Resend free tier | $0 (existing) |
| Error tracking | Existing or new Sentry free-tier project (optional) | $0 |
| Domain | Render subdomains (no purchase) | $0 |

**Total: $0/month.**

Explicitly prohibited: Kaggle/Oracle Cloud-style non-persistent hosts,
Cloudflare Tunnel/nginx/self-hosted VPS, purchased domains, auto-migrations
on deploy, feature work, API shape changes, migration changes.

## Pre-deploy code fixes (B — only if needed)

Allowed scope (Section 7 of the master prompt): PORT env handling,
hardcoded URLs in frontend source, localhost references in production
code paths. Nothing else.

## Sections

- **C** — Neon setup steps (documented for Sleone; PostGIS via `CREATE EXTENSION`)
- **D** — Migration + seed procedure (one-time, manual, from local machine)
- **E** — Render backend Web Service setup (Go build/start, health check, env vars)
- **F** — Render frontend Web Service setup (Node 24, `astro build`, node adapter standalone)
- **G** — Smoke test checklist (10 items, run against live URLs post-deploy)
- **H** — Documentation: `docs/DEPLOYMENT.md` + README Live Demo section

## Deploy configuration

### Backend (Render Web Service, Go)

- Build: `go build -o server ./cmd/server`
- Start: `./server`
- Health check path: `/healthz` (registered in `internal/server/server.go`)
- Render injects `PORT` automatically; the app binds it via the
  `LISTEN_ADDR` → `PORT` → `:8080` fallback chain in `internal/config`.

### Frontend (Render Web Service, Node 24)

- Build: `npm ci && npm run build` (Astro, `@astrojs/node` standalone adapter)
- Start: `node ./dist/server/entry.mjs` (respects `PORT`/`HOST` env vars)
- `PUBLIC_API_URL` is a build-time Vite env var — set it in the Render
  dashboard BEFORE the build runs.

### Environment variables

Backend (Section 10 of the master prompt) **plus two additions discovered
during the Stage-13 audit**:

- `APP_BASE_URL` — public frontend URL used in email links (default
  `http://localhost:4321`; must be overridden for production).
- `CORS_ORIGINS` — comma-separated browser origins allowed to call the API
  cross-origin with credentials (default: local dev origins only). Without
  this, the Render frontend cannot call the Render backend from the browser.

`STORAGE_PUBLIC_BASE_URL` is also documented (media URL derivation; B2
friendly URL).

## Verification (Section 11 of the master prompt)

Pre-deploy (agent-run): go build/vet/gofmt clean; unit tests green; frontend
prod build with `PUBLIC_API_URL` set; lint 0 errors; grep proves no hardcoded
localhost API URLs in frontend source; live server binds `PORT=9999` with
`ENVIRONMENT=production` and answers `/healthz`.

Post-deploy (with Sleone): the 10 smoke items below, run against the live
URLs. Allow up to ~60s on the FIRST request to each Render free-tier
service (cold start).

### Smoke test checklist (G)

1. `GET https://<backend>/healthz` → 200 with healthy status.
2. Landing page `https://<frontend>/` renders (hero, featured grid or empty state).
3. Search page loads and shows properties fetched from the API (cross-origin CORS OK).
4. A property detail page opens from search results and renders data + map.
5. Register a new client account → success + session cookie.
6. Login as seed admin (`admin@townsea.com` / `townandseaAD`) → dashboard loads.
7. Login as seed client (`client@townsea.com` / `client123`) → saved searches visible.
8. Submit a public inquiry on a property → success message; notification
   outbox row created (email delivered only to the Resend account owner —
   free-tier recipient restriction).
9. Agent directory `/agents` loads with seeded agents.
10. `robots.txt` and `sitemap.xml` served from the frontend URL with the
    production `SITE_URL` base; landing page OG tags present.

## Known limitations (documented, not fixed)

- Render free tier cold starts: backend spins down after ~15 min idle;
  first request wakes it (~50s). Documented in DEPLOYMENT.md + README.
- Resend free tier without a verified domain: emails deliver only to the
  Resend account owner's address (SMTP 550 otherwise) — Stage-10 lesson #12.
- Media URLs are public-read by design (Stage-06); a private B2 bucket would
  break image serving because the storage code never presigns — the bucket
  must be public or images will 403. Documented as a limitation.

## Progress

See `.ai/stage-13-progress.md`.
