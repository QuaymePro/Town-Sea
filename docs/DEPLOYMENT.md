# Deployment Guide — Town&Sea on Render + Neon (Free Tier)

> **STATUS (Stage-13B): BLOCKED.** Render now requires credit-card
> verification for free services and no accepted card is available —
> details and alternatives in `docs/DEPLOYMENT-BLOCKER.md`. This guide
> remains the procedure to resume as written once hosting is unblocked;
> for hosting on your own Linux VM right now, use `deploy/setup.sh`
> (walkthrough: `deploy/README.md`).

Stage-13. Total infrastructure cost: **$0/month**. No credit card required
for Neon or Render free tiers.

> **Who does what:** Sleone performs the account signups and dashboard
> clicks (Sections 3–6). Everything is doable from a browser plus one
> local terminal. The commands in Sections 4–5 run **on Sleone's local
> machine**, from the repo root.

## 1. Architecture on the free tier

```
                        ┌─────────────────────────────┐
  Browser ──────────────►  Render Free Web Service     │
                        │  Astro SSR (Node 24)        │
                        │  townandsea-web.onrender.com│
                        └──────────┬──────────────────┘
                                   │ fetch(PUBLIC_API_URL) — CORS allows this origin
                                   ▼
                        ┌─────────────────────────────┐
                        │  Render Free Web Service     │
                        │  Go (Echo) binary            │
                        │  townandsea-api.onrender.com │
                        └──────────┬──────────────────┘
                                   │ DATABASE_URL (sslmode=require)
                                   ▼
                        ┌─────────────────────────────┐
                        │  Neon free tier PostgreSQL   │
                        │  + PostGIS extension         │
                        └─────────────────────────────┘

  Backblaze B2 (existing)      ← media, public-read via STORAGE_PUBLIC_BASE_URL
  Resend free tier (existing)  ← email via SMTP
  Sentry free tier (optional)  ← SENTRY_DSN
```

Free-tier trade-offs you accept (see Section 10): services sleep after
~15 minutes idle and the first request wakes them (~50s); Neon free tier
suspends after inactivity too.

## 2. Prerequisites

On Sleone's machine, already true if Stage-13 pre-deploy verification ran:

- Go 1.25+, Node 24, git, and this repo cloned
- `migrate` CLI: `go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest`
- Accounts to create (all free, no card): neon.com, render.com
- Existing credentials to hand: Backblaze B2 (bucket + keys), Resend SMTP
  key, (optional) Sentry DSN

## 3. Neon setup (Sleone, browser)

1. Go to <https://neon.com> → **Sign Up** (GitHub or Google — no card).
2. Create a project: name `townandsea`. Region: pick the closest to your
   users (e.g. AWS EU Central for Monaco). Postgres version: default (16+).
3. When the dashboard opens, find the **Connection string** panel
   (Dashboard → Connect / "Connection Details"). Choose **Pooled
   connection** if offered. It looks like:
   ```
   postgresql://townandsea_owner:npg_XXXX@ep-cool-name-a1b2c3d4.eu-central-1.aws.neon.tech/townandsea?sslmode=require
   ```
4. Copy it now and keep it secret — this is `DATABASE_URL`.
5. **Enable PostGIS** (required — migrations create `geography` columns).
   In Neon's SQL Editor, run:
   ```sql
   CREATE EXTENSION IF NOT EXISTS postgis;
   ```
   Verify: `SELECT postgis_version();` returns a version string.
6. (Recommended) Neon → Settings → **Compute**: leave on free "Scale to
   zero". The database suspends after ~5 min idle; the first connection
   after that takes a few extra seconds.

> If `CREATE EXTENSION postgis` errors, confirm you ran it in the SQL
> Editor of the correct project/branch (`main`). PostGIS is supported on
> the Neon free tier.

## 4. Migrate the database (one-time, local terminal)

From the repo root:

```bash
# 1. Confirm migrate is installed
migrate -version

# 2. Run all migrations UP against Neon
#    (paste YOUR Neon connection string; keep sslmode=require)
migrate -path db/migrations \
  -database "postgresql://neondb_owner:npg_1rjbPl0pxCzT@ep-red-frost-b29c8x5h-pooler.c-6.eu-central-1.aws.neon.tech/neondb?sslmode=require&channel_binding=require" \
  up

# 3. Confirm the current version (should be the latest: 000015)
migrate -path db/migrations -database "postgresql://...neon.tech/townandsea?sslmode=require" version
```

Notes:

- golang-migrate detects dirty state and refuses to continue on a half
  applied migration — if `migrate up` fails mid-way, check the error, fix
  the cause, then `migrate ... force <version>` and `up` again. Do NOT
  drop tables.
- Migrations are **never** run automatically on deploy (locked decision).
  The schema is frozen; re-running `up` is a no-op when already current.

## 5. Seed the database (one-time, local terminal)

The seeder auto-loads a local `.env` if present, but the safest path is to
pass `DATABASE_URL` explicitly:

PowerShell:

```powershell
$env:DATABASE_URL = "postgresql://townandsea_owner:npg_XXXX@ep-cool-name...neon.tech/townandsea?sslmode=require"
go run ./scripts/seed.go
```

What it creates (idempotent — safe to re-run):

- Admin: `admin@townsea.com` / `townandseaAD` (owns the sample properties)
- Client: `client@townsea.com` / `client123` (with saved searches)
- ~8 sample published properties with latitude/longitude (Lagos, Nigeria —
  legacy seed data) so you can verify the PostGIS trigger (next step)
- No agent users or agent profiles — create those via the admin UI/API if
  needed for the `/agents` directory demo

### Verify the PostGIS trigger

In the Neon SQL Editor run:

```sql
SELECT id, city, ST_AsText(location) FROM properties WHERE location IS NOT NULL LIMIT 3;
```

The seeder's properties carry latitude/longitude, so `location`
(`geography(Point)`) must be populated by the trigger/migration. If
`location` is NULL for rows that have lat/lng, PostGIS was likely enabled
AFTER migrations ran — enable it (Section 3 step 5), then re-apply the
affected migration only if its `UP` is safely re-runnable; otherwise ask
the agent. Do not hand-edit rows.


## 6. Render backend — Go Web Service (Sleone, browser)

1. Go to <https://render.com> → **Sign Up** (GitHub — no card).
2. Authorize Render's GitHub app for the `QuaymePro/Town-Sea` repo
   (Dashboard → New → Web Service → connect repository).
3. Create **New → Web Service**, select the repo, then:

   | Field | Value |
   |---|---|
   | Name | `townandsea-api` (URL becomes `https://townandsea-api.onrender.com`) |
   | Region | same as the Neon region |
   | Branch | `main` |
   | Runtime | **Go** |
   | Build Command | `go build -o server ./cmd/server` |
   | Start Command | `./server` |
   | Instance Type | **Free** |

4. Render auto-detects the Go version from `go.mod` (1.25). Free instances
   have 512 MB RAM — the Go binary fits comfortably.
5. Add the environment variables from the table in Section 8 (Backend).
   **Do NOT set `PORT`** — Render injects it and the server binds it.
6. Health Check Path: `/healthz` (Render probes this path and considers
   the service live on 200).
7. Click **Create Web Service**. First build takes a few minutes.
8. Confirm the deploy log ends with a `starting server addr ":10000"`
   style line (Render's injected port) and the service reports **Live**.

## 7. Render frontend — Astro SSR Web Service (Sleone, browser)

1. Dashboard → **New → Web Service** → same repository.

   | Field | Value |
   |---|---|
   | Name | `townandsea-web` (URL: `https://townandsea-web.onrender.com`) |
   | Region | same as backend |
   | Branch | `main` |
   | Runtime | **Node** |
   | Root Directory | `frontend` |
   | Build Command | `npm ci && npm run build` |
   | Start Command | `node ./dist/server/entry.mjs` |
   | Instance Type | **Free** |

2. Node version: add env var `NODE_VERSION=24` (matches CI).
3. Add env vars from the table in Section 8 (Frontend) **before** the
   first build — `PUBLIC_API_URL` and `SITE_URL` are **build-time**
   variables (Vite bakes `PUBLIC_API_URL` into the JS bundles; Astro bakes
   `SITE_URL` into canonical URLs + sitemap). Changing them later requires
   "Clear build cache & deploy" (Section 9).
4. Click **Create Web Service**. Confirm the log shows `astro build`
   completing and the standalone node server listening on Render's port.

## 8. Environment variable reference

### Backend (`townandsea-api`) — Render dashboard → Environment

| Variable | Value | Required |
|---|---|---|
| `DATABASE_URL` | Neon connection string, `?sslmode=require` (pooled) | **yes** |
| `ENVIRONMENT` | `production` | **yes** (enables Secure cookies; validated at startup) |
| `CORS_ORIGINS` | `https://townandsea-web.onrender.com` (the frontend URL) | **yes** |
| `APP_BASE_URL` | `https://townandsea-web.onrender.com` (links inside emails) | **yes** |
| `SMTP_HOST` | `smtp.resend.com` | yes (enables email) |
| `SMTP_PORT` | `587` | yes |
| `SMTP_USERNAME` | `resend` | yes |
| `SMTP_PASSWORD` | Resend API key (`re_...`) | yes |
| `SMTP_FROM_ADDRESS` | verified Resend sender address | yes |
| `STORAGE_BUCKET` | B2 bucket name | yes (media) |
| `STORAGE_ENDPOINT` | `https://s3.<region>.backblazeb2.com` | yes (B2) |
| `STORAGE_REGION` | B2 region, e.g. `us-west-004` | yes (B2) |
| `STORAGE_ACCESS_KEY` | B2 key ID (application key) | yes |
| `STORAGE_SECRET_KEY` | B2 application key | yes |
| `STORAGE_PUBLIC_BASE_URL` | B2 friendly URL base, e.g. `https://f000.backblazeb2.com/file/<bucket>` | yes (image URLs derive from it) |
| `SENTRY_DSN` | Sentry DSN (optional; empty = disabled) | no |
| `SLUG_REDIRECT_DAYS` | `30` | no (default 30) |
| `RATE_LIMIT_LOGIN_PER_MIN` | `10` | no (default 10) |
| `PORT` | *set by Render automatically — do not set* | auto |

Differences vs. the original Stage-13 plan list (documented, resolved):
`SITE_URL` is NOT read by the backend — its backend equivalent is
`APP_BASE_URL`; `CORS_ORIGINS` is new and required (added in Stage-13
pre-deploy fixes); `STORAGE_PUBLIC_BASE_URL` is required for image URLs.

### Frontend (`townandsea-web`) — Render dashboard → Environment

| Variable | Value | When |
|---|---|---|
| `PUBLIC_API_URL` | `https://townandsea-api.onrender.com` | **before first build** (build-time) |
| `SITE_URL` | `https://townandsea-web.onrender.com` | **before first build** (canonical/sitemap) |
| `NODE_VERSION` | `24` | any time |
| `PORT` | *set by Render automatically — do not set* | auto |

> Order of operations matters: deploy the **backend first**, note its URL,
> then set the frontend's `PUBLIC_API_URL` to it and deploy the frontend.
> If you rename a service (changing the URL), update `PUBLIC_API_URL`,
> `CORS_ORIGINS`, `APP_BASE_URL`, and `SITE_URL` everywhere and redeploy
> both.

## 9. Redeploy and rollback

### Redeploy (code change)

- Push to `main` → Render auto-deploys both services (auto-deploy is on
  by default for connected branches).
- Frontend env var changes (`PUBLIC_API_URL`, `SITE_URL`): use
  **Manual Deploy → "Clear build cache & deploy"** so Vite/Astro re-bake
  them into the bundles.
- Migrations/seed are NOT part of deploy — the deployed app expects the
  Neon schema to already exist (Sections 4–5).

### Rollback

- Render dashboard → service → **Events/Deploys** tab → pick the previous
  successful deploy → **Rollback** (instant, no rebuild).
- Database rollback is manual and rare: `migrate -path db/migrations
  -database "<neon-url>" down 1` applies the DOWN of the latest migration.
  The schema is frozen at Stage-13; prefer rolling back the app, not the
  schema.
- Seed data: the seeder deletes only its own admin/agent/client accounts
  and saved searches when re-run; it is not a general rollback tool.

## 10. Smoke test checklist (run after both services are Live)

Run in a real browser against the live URLs. The FIRST request to each
service after idle may take up to ~60s (cold start) — wait for it instead
of declaring failure.

| # | Check | Expected |
|---|---|---|
| 1 | `GET https://townandsea-api.onrender.com/healthz` | 200, `{"status":"ok"}` |
| 2 | Open `https://townandsea-web.onrender.com/` | Landing renders (hero, featured grid or empty state) |
| 3 | Open `/properties`, submit a search | Results render — proves browser→API CORS + cookies setup |
| 4 | Open a property from the results | Detail page renders data + Leaflet map |
| 5 | Register a new client account | Success + logged in (session cookie set) |
| 6 | Login as `admin@townsea.com` / `townandseaAD` | Admin dashboard loads |
| 7 | Login as `client@townsea.com` / `client123` | Saved searches visible |
| 8 | Submit a public inquiry on any property | Success message; outbox row created (email delivered only to the Resend account owner — see limitations) |
| 9 | Open `/agents` | Page renders (empty state unless agent profiles exist — the seeder creates none) |
| 10 | Open `/robots.txt` and `/sitemap.xml` | Both served; sitemap URLs use the production `SITE_URL` |

Log each item PASS/FAIL in `.ai/stage-13-progress.md` after the deploy.

## 11. Known limitations (accepted, documented — not bugs)

1. **Cold starts**: Render free instances spin down after ~15 minutes of
   no inbound traffic. The next request waits ~50s while the instance
   boots. The frontend can also feel frozen if the backend is cold and an
   API call is the first request — it will succeed after the wake-up.
   Neon free-tier compute also suspends after ~5 min idle (a few extra
   seconds on the first query).
2. **Email recipients**: Resend free tier without a verified sending
   domain delivers ONLY to the Resend account owner's address; other
   recipients get SMTP 550. Outbound email on the demo is effectively
   email-to-self. Fix (future, out of scope): verify a domain at
   resend.com/domains and update `SMTP_FROM_ADDRESS`.
3. **Media URLs are public-read by design** (Stage-06): the storage code
   never presigns; object URLs are `{STORAGE_PUBLIC_BASE_URL}/{key}`. The
   B2 bucket must therefore be **public** (B2 "friendly URL" access), not
   private — a private bucket will 403 every image. Draft/archived
   properties' images stay fetchable by URL holders (known Stage-06
   limitation). Signed/expiring URLs remain a deferred fix.
4. **No custom domain** — Render subdomains only (locked decision).
5. **No auto-migrations on deploy** — schema changes are a manual,
   documented procedure (Section 4).
6. **In-memory rate limiting** — per-instance; a sleeping/waking free
   instance loses its counters. Acceptable for a demo.
7. **512 MB RAM / limited CPU** on free instances — fine for demo load;
   heavy E2E or load testing is out of scope.

## 12. Troubleshooting

| Symptom | Cause | Fix |
|---|---|---|
| First page load "hangs" ~50s then works | Render free cold start | Wait; nothing to fix. Subsequent requests are fast for ~15 min |
| Backend deploy crashes at startup: `DATABASE_URL is required` | Env var missing/typo | Set `DATABASE_URL` in Render → Environment → Save (auto redeploys) |
| Backend refuses to start: `ENVIRONMENT=production but session cookies...` | Cookie safety gate fired | Should not happen with `ENVIRONMENT=production` — check you didn't set a custom value (only development/staging/production are valid) |
| Browser console: `Failed to fetch` / CORS errors on API calls | `CORS_ORIGINS` missing or doesn't exactly match the frontend URL (scheme + host, no trailing slash) | Set `CORS_ORIGINS=https://townandsea-web.onrender.com` on the backend |
| Login "works" but next request is 401 / cookie missing | Cookie Secure flag needs HTTPS (true on Render) or third-party cookie blocked | Use the deployed https URLs, not mixed http/localhost |
| 502/504 on backend right after deploy | App still booting or health check path wrong | Confirm Health Check Path is `/healthz`; check deploy logs |
| Neon: `relation "users" does not exist` | Migrations not applied | Run Section 4 against Neon |
| Neon: `type "geography" does not exist` | PostGIS not enabled | `CREATE EXTENSION IF NOT EXISTS postgis;` (Section 3.5) then re-run migration |
| Neon connection hangs or drops | Free compute suspended or pooled-connection mismatch | Use the **pooled** connection string; retry after a few seconds |
| Images 403/404 | B2 bucket private, or `STORAGE_PUBLIC_BASE_URL` wrong | Bucket must be public-read; base URL = B2 friendly URL without trailing slash |
| Emails fail with SMTP 550 | Resend free-tier recipient restriction (Limitation 2) | Send only to the Resend account owner's address, or verify a domain |
| Frontend calls `localhost:8080` in production | `PUBLIC_API_URL` was unset at build time | Set it, then Manual Deploy → Clear build cache & deploy |
| Frontend sitemap/canonical URLs wrong | `SITE_URL` unset at build time | Same fix as above |

## 13. Verification record (pre-deploy, agent-run)

| Check | Result |
|---|---|
| `go build ./...` | OK |
| `go vet ./...` | OK |
| `gofmt -l .` | empty |
| `go test ./...` (unit) | all ok |
| `npm run lint` (frontend) | 0 errors |
| `npm run build` with prod `PUBLIC_API_URL`/`SITE_URL` | OK; Render API URL baked into bundles; no `localhost:8080` in `dist/client` |
| Server binds `PORT=9999` (no LISTEN_ADDR), `ENVIRONMENT=production` | verified live: `starting server addr ":9999"`, `/healthz` → 200 |
| CORS: trusted origin echoed, unknown origin rejected | verified live (`Access-Control-Allow-Origin` header check) |
| Post-deploy smoke tests (Section 10) | awaiting Sleone deploy |


