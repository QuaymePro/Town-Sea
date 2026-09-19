#!/usr/bin/env bash
#
# Town&Sea — one-shot provisioning for a generic Ubuntu VM (22.04 / 24.04).
#
# Installs PostgreSQL+PostGIS, Go, Node 24, nginx; clones the repo;
# creates the database; runs migrations (and optionally the seed); builds
# backend + frontend; installs the systemd services and the nginx site.
#
# Usage (as root):
#   sudo ./deploy/setup.sh [--seed] [--domain example.com] [--repo URL]
#
# Secrets (SMTP, B2, Sentry) are NOT invented here: after this script you
# edit /etc/townandsea/backend.env and fill them in (see deploy/README.md).
#
# Idempotency: safe to re-run. Re-runs pull the latest main, rebuild, and
# restart services. The database is created only if missing; migrations
# are applied with `migrate up` (no-op when current).

set -euo pipefail

# --- Options -------------------------------------------------------------
SEED=0
DOMAIN=""
REPO_URL="${REPO_URL:-https://github.com/QuaymePro/Town-Sea.git}"
BRANCH="${BRANCH:-main}"
GO_VERSION="${GO_VERSION:-1.25.0}"
NODE_MAJOR="${NODE_MAJOR:-24}"
INSTALL_DIR="/opt/townandsea"
ENV_DIR="/etc/townandsea"
SERVICE_USER="townandsea"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --seed) SEED=1; shift ;;
    --domain) DOMAIN="$2"; shift 2 ;;
    --repo) REPO_URL="$2"; shift 2 ;;
    *) echo "Unknown option: $1" >&2; exit 2 ;;
  esac
done

[[ "$(id -u)" -eq 0 ]] || { echo "Run as root (sudo)." >&2; exit 1; }

log() { echo -e "\033[1;34m[setup]\033[0m $*"; }

# --- 1. System packages ---------------------------------------------------
export DEBIAN_FRONTEND=noninteractive
log "apt update + base packages"
apt-get update -y
apt-get install -y ca-certificates curl git nginx postgresql postgresql-contrib \
  postgis gnupg

# --- 2. Go (official tarball; apt's golang is too old) ---------------------
if ! command -v go >/dev/null || ! go version | grep -q "go${GO_VERSION%%.*}\."; then
  log "installing Go ${GO_VERSION}"
  curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz" -o /tmp/go.tgz
  rm -rf /usr/local/go && tar -C /usr/local -xzf /tmp/go.tgz
  ln -sf /usr/local/go/bin/go /usr/local/bin/go
  ln -sf /usr/local/go/bin/gofmt /usr/local/bin/gofmt
fi
log "go $(go version | awk '{print $3}')"

# --- 3. Node 24 (NodeSource) -----------------------------------------------
if ! command -v node >/dev/null || [[ "$(node -p 'process.versions.node' | cut -d. -f1)" -lt "$NODE_MAJOR" ]]; then
  log "installing Node ${NODE_MAJOR} (NodeSource)"
  curl -fsSL "https://deb.nodesource.com/setup_${NODE_MAJOR}.x" | bash -
  apt-get install -y nodejs
fi
log "node $(node --version)"

# --- 4. Service user + repo -------------------------------------------------
id -u "$SERVICE_USER" >/dev/null 2>&1 || useradd --system --create-home --shell /usr/sbin/nologin "$SERVICE_USER"
mkdir -p "$ENV_DIR"

if [[ -d "$INSTALL_DIR/.git" ]]; then
  log "repo exists; pulling latest ${BRANCH}"
  git -C "$INSTALL_DIR" fetch origin "$BRANCH"
  git -C "$INSTALL_DIR" reset --hard "origin/${BRANCH}"
else
  log "cloning ${REPO_URL} (${BRANCH})"
  git clone --branch "$BRANCH" "$REPO_URL" "$INSTALL_DIR"
fi

# --- 5. Database -------------------------------------------------------------
DB_NAME="townandsea"
DB_USER="townandsea"
DB_PASS="$(tr -dc 'A-Za-z0-9' </dev/urandom | head -c 32)"
if ! sudo -u postgres psql -tAc "SELECT 1 FROM pg_roles WHERE rolname='${DB_USER}'" | grep -q 1; then
  log "creating role + database ${DB_NAME}"
  sudo -u postgres psql -c "CREATE ROLE ${DB_USER} LOGIN PASSWORD '${DB_PASS}';"
  sudo -u postgres createdb -O "$DB_USER" "$DB_NAME"
else
  log "database role exists; keeping existing credentials"
  DB_PASS="(existing password in ${ENV_DIR}/backend.env)"
fi
sudo -u postgres psql -d "$DB_NAME" -c "CREATE EXTENSION IF NOT EXISTS postgis;" || true
DATABASE_URL="postgres://${DB_USER}:${DB_PASS}@127.0.0.1:5432/${DB_NAME}?sslmode=disable"

# On re-runs, reuse the stored DATABASE_URL (the fresh one above holds a
# placeholder when the role already exists).
if [[ -f "$ENV_DIR/backend.env" ]] && grep -q '^DATABASE_URL=' "$ENV_DIR/backend.env"; then
  DATABASE_URL="$(grep -m1 '^DATABASE_URL=' "$ENV_DIR/backend.env" | cut -d= -f2-)"
  log "reusing DATABASE_URL from ${ENV_DIR}/backend.env"
fi

# --- 6. Migrations + optional seed -------------------------------------------
log "installing golang-migrate"
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
MIGRATE_BIN="$(command -v migrate || echo "$HOME/go/bin/migrate")"
log "applying migrations (up)"
"$MIGRATE_BIN" -path "$INSTALL_DIR/db/migrations" -database "$DATABASE_URL" up

if [[ "$SEED" -eq 1 ]]; then
  log "seeding demo data"
  ( cd "$INSTALL_DIR" && DATABASE_URL="$DATABASE_URL" go run ./scripts/seed.go )
fi

# --- 7. Environment file -------------------------------------------------------
if [[ ! -f "$ENV_DIR/backend.env" ]]; then
  log "writing ${ENV_DIR}/backend.env (edit secrets before going live!)"
  PUBLIC_URL="$( [[ -n "$DOMAIN" ]] && echo "https://${DOMAIN}" || echo "http://localhost" )"
  cat >"$ENV_DIR/backend.env" <<EOF
# Town&Sea backend environment. Root-owned; edit and restart the service.
DATABASE_URL=${DATABASE_URL}
ENVIRONMENT=production
CORS_ORIGINS=${PUBLIC_URL}
APP_BASE_URL=${PUBLIC_URL}
# Outbound email (Resend). Without SMTP_HOST the processors stay disabled.
SMTP_HOST=smtp.resend.com
SMTP_PORT=587
SMTP_USERNAME=resend
SMTP_PASSWORD=CHANGE_ME
SMTP_FROM_ADDRESS=CHANGE_ME
# Object storage (Backblaze B2). Bucket must be public-read (docs/DEPLOYMENT.md §11).
STORAGE_ENDPOINT=https://s3.us-west-004.backblazeb2.com
STORAGE_REGION=us-west-004
STORAGE_BUCKET=CHANGE_ME
STORAGE_ACCESS_KEY=CHANGE_ME
STORAGE_SECRET_KEY=CHANGE_ME
STORAGE_PUBLIC_BASE_URL=CHANGE_ME
SENTRY_DSN=
SLUG_REDIRECT_DAYS=30
RATE_LIMIT_LOGIN_PER_MIN=10
EOF
  chmod 600 "$ENV_DIR/backend.env"
fi

# --- 8. Build -------------------------------------------------------------------
log "building backend"
( cd "$INSTALL_DIR" && go build -o server ./cmd/server )
chown "$SERVICE_USER:$SERVICE_USER" "$INSTALL_DIR/server"

log "building frontend (bakes PUBLIC_API_URL/SITE_URL into dist/)"
FE_URL="$( [[ -n "$DOMAIN" ]] && echo "https://${DOMAIN}" || echo "http://localhost" )"
( cd "$INSTALL_DIR/frontend" \
  && PUBLIC_API_URL="$FE_URL" SITE_URL="$FE_URL" npm ci && npm run build )

# --- 9. systemd + nginx -----------------------------------------------------------
log "installing systemd services"
cp "$INSTALL_DIR/deploy/systemd/townandsea-backend.service"  /etc/systemd/system/
cp "$INSTALL_DIR/deploy/systemd/townandsea-frontend.service" /etc/systemd/system/
systemctl daemon-reload
systemctl enable --now townandsea-backend.service
systemctl enable --now townandsea-frontend.service

log "installing nginx site"
sed "s/__DOMAIN__/${DOMAIN:-_}/g" "$INSTALL_DIR/deploy/nginx/townandsea.conf" \
  >/etc/nginx/sites-available/townandsea
ln -sf /etc/nginx/sites-available/townandsea /etc/nginx/sites-enabled/townandsea
rm -f /etc/nginx/sites-enabled/default
nginx -t && systemctl reload nginx

# --- 10. Summary -------------------------------------------------------------------
log "backend: $(systemctl is-active townandsea-backend)  frontend: $(systemctl is-active townandsea-frontend)"
cat <<'EOF'

NEXT STEPS
  1. Edit /etc/townandsea/backend.env — fill SMTP_*, STORAGE_*, SENTRY_DSN.
  2. systemctl restart townandsea-backend
  3. Smoke: curl http://localhost/healthz   (proxied to the backend)
  4. With a domain: DNS A record -> this VM, then:
       apt-get install -y certbot python3-certbot-nginx && certbot --nginx -d DOMAIN
     Certbot rewrites the nginx site to TLS automatically.
     If the public URL changed AFTER the frontend build, rebuild it:
       cd /opt/townandsea/frontend
       PUBLIC_API_URL=https://DOMAIN SITE_URL=https://DOMAIN npm run build
       systemctl restart townandsea-frontend
  5. Post-deploy checklist: docs/DEPLOYMENT.md §10.
EOF

