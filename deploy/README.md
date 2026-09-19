# Deploying Town&Sea on a Generic Ubuntu VM

Self-hosted path (Stage-13B). Works on any Linux VM you control — a $5
VPS, an office box, a laptop. No PaaS account, no credit card.

Files in `deploy/`:

| File | Purpose |
|---|---|
| `setup.sh` | One-shot provisioning (everything below, end to end) |
| `systemd/townandsea-backend.service` | Go API as a systemd service |
| `systemd/townandsea-frontend.service` | Astro SSR (Node) as a systemd service |
| `nginx/townandsea.conf` | Reverse proxy: public site + `/api/` |

Why the systemd user says this supersedes Stage-13's "no nginx/VPS" note:
the free-PaaS path was blocked on card verification — see
`docs/DEPLOYMENT-BLOCKER.md`. Self-hosting is now the sanctioned path.

## Topology

```
Internet ──► nginx :80/443 ──┬── /        ──► Astro SSR (127.0.0.1:4321)
                             └── /api/, /healthz ─► Go API (127.0.0.1:8080)
Go API ──► PostgreSQL + PostGIS (local socket :5432)
```

Both app services bind loopback only; nginx is the single public surface.
Same-origin serving means **no CORS is involved** (`PUBLIC_API_URL` =
the site's own URL).

## Quick start

```bash
sudo ./deploy/setup.sh --seed              # no domain yet (IP access)
sudo ./deploy/setup.sh --seed --domain app.townandsea.com   # with domain
```

What it does: installs PostgreSQL+PostGIS, Go 1.25, Node 24, nginx →
creates the `townandsea` DB + role + PostGIS extension → applies
migrations (`--seed` also loads demo data) → writes
`/etc/townandsea/backend.env` (root-owned, 600) → builds backend + frontend
→ installs/enables the systemd units → installs the nginx site.
Re-running is safe (pulls latest `main`, rebuilds, restarts; DB untouched).

Then, in a shell on the VM:

```bash
# 1. Fill in secrets (SMTP, B2 storage, optional Sentry)
sudo nano /etc/townandsea/backend.env
sudo systemctl restart townandsea-backend

# 2. Smoke test
curl http://localhost/healthz        # → {"status":"ok"}
curl http://localhost/               # → landing page HTML

# 3. With a domain pointed at the VM, add TLS:
sudo apt-get install -y certbot python3-certbot-nginx
sudo certbot --nginx -d app.townandsea.com
# If the public URL changed AFTER the build, re-bake the frontend:
cd /opt/townandsea/frontend
PUBLIC_API_URL=https://app.townandsea.com SITE_URL=https://app.townandsea.com \
  npm run build && sudo systemctl restart townandsea-frontend
```

## Day-2 operations

| Task | Command |
|---|---|
| Deploy new code | `sudo ./deploy/setup.sh` (re-run; same flags) |
| Backend logs | `journalctl -u townandsea-backend -f` |
| Frontend logs | `journalctl -u townandsea-frontend -f` |
| Restart backend | `sudo systemctl restart townandsea-backend` |
| Restart frontend | `sudo systemctl restart townandsea-frontend` |
| Status | `systemctl status townandsea-backend townandsea-frontend` |
| DB migrations | `migrate -path /opt/townandsea/db/migrations -database "$(grep ^DATABASE_URL /etc/townandsea/backend.env \| cut -d= -f2-)" up` |
| Seed demo data | `cd /opt/townandsea && sudo -u townandsea DATABASE_URL=... go run ./scripts/seed.go` |
| Rollback code | `git -C /opt/townandsea checkout <tag/sha> && sudo ./deploy/setup.sh` |

## Env var reference

Backend: full table in `docs/DEPLOYMENT.md` §8 (same variables; on the VM
they live in `/etc/townandsea/backend.env` instead of a PaaS dashboard).
Do **not** set `PORT`/`LISTEN_ADDR` manually — the unit pins
`LISTEN_ADDR=127.0.0.1:8080`.

Frontend: `PUBLIC_API_URL` and `SITE_URL` are **build-time** (baked into
`dist/`); set them on the `npm run build` command line, then restart.
`HOST=127.0.0.1` / `PORT=4321` come from the systemd unit.

## Demo data

- Admin: `admin@townsea.com` / `townandseaAD`
- Client: `client@townsea.com` / `client123`
- PostGIS trigger check: `SELECT id, city, ST_AsText(location) FROM properties LIMIT 3;`

## Honest differences vs. the PaaS plan

- No automatic deploys — you run `deploy/setup.sh` (or a git hook) to
  release. Migrations stay manual either way (locked decision).
- **No cold starts** — services are always warm (an improvement over the
  Render free tier).
- Email limits are Resend-side and unchanged (see
  `docs/DEPLOYMENT.md` §11). B2 bucket must be public-read (same doc).
- Firewall: keep 22 (SSH) + 80/443 (nginx) open; 8080/4321/5432 must NOT
  be reachable from outside (services bind loopback, and `ufw` is
  recommended on cloud VMs).
