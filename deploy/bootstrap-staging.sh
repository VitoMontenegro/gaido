#!/usr/bin/env bash
# One-shot staging tree on the same VPS as prod. Does not touch
# /var/www/tourister except the shared deploy lock file.
# Run as root. Requires DNS A staging.gaido-ua.com → this host for TLS.
set -euo pipefail

DOMAIN="${DOMAIN:-gaido-ua.com}"
STAGING_HOST="staging.${DOMAIN}"
APP_ROOT="/var/www/tourister-staging"
PROD_ROOT="/var/www/tourister"
GIT_REPO="${GIT_REPO:-https://github.com/VitoMontenegro/gaido.git}"
GIT_BRANCH="staging"
EMAIL="${CERTBOT_EMAIL:-admin@${DOMAIN}}"
HTPASSWD_USER="${STAGING_HTUSER:-staging}"

[[ "$(id -u)" -eq 0 ]] || { echo "need root" >&2; exit 1; }
[[ "$APP_ROOT" != "$PROD_ROOT" ]] || { echo "APP_ROOT must not be prod" >&2; exit 1; }

echo "== bootstrap staging host=$STAGING_HOST root=$APP_ROOT =="

id deploy &>/dev/null || useradd -m deploy

mkdir -p "$APP_ROOT"/{repo,bin,web,storage,logs,backups}
touch "$APP_ROOT/logs/api.log" "$APP_ROOT/logs/web.log" "$APP_ROOT/logs/deploy.log"
install -m 644 /dev/null /var/run/tourister-deploy.lock
chown deploy:deploy /var/run/tourister-deploy.lock
chown -R deploy:deploy "$APP_ROOT"

DB_PASS="$(openssl rand -hex 16)"
JWT_ACCESS="$(openssl rand -hex 32)"
JWT_REFRESH="$(openssl rand -hex 32)"
while [[ "$JWT_ACCESS" == "$JWT_REFRESH" ]]; do
  JWT_REFRESH="$(openssl rand -hex 32)"
done

if sudo -u postgres psql -tAc "SELECT 1 FROM pg_roles WHERE rolname='tourister_staging'" | grep -q 1; then
  echo "keep role tourister_staging (password unchanged)"
else
  sudo -u postgres psql -v ON_ERROR_STOP=1 -c "CREATE ROLE tourister_staging LOGIN PASSWORD '${DB_PASS}';"
fi
sudo -u postgres psql -v ON_ERROR_STOP=1 <<SQL
SELECT 'CREATE DATABASE tourister_staging OWNER tourister_staging'
  WHERE NOT EXISTS (SELECT 1 FROM pg_database WHERE datname = 'tourister_staging')\gexec
SQL

sudo -u postgres psql -d tourister_staging -v ON_ERROR_STOP=1 <<'SQL'
CREATE EXTENSION IF NOT EXISTS postgis;
REVOKE ALL ON SCHEMA public FROM PUBLIC;
GRANT ALL ON SCHEMA public TO tourister_staging;
ALTER DATABASE tourister_staging SET search_path TO public;
SQL

sudo -u postgres psql -d postgres -c "REVOKE CONNECT ON DATABASE tourister FROM tourister_staging;" || true

ENV_FILE="$APP_ROOT/.env"
if [ -f "$ENV_FILE" ]; then
  echo "keep existing $ENV_FILE (not overwritten)"
else
  cat >"$ENV_FILE" <<ENV
APP_ENV=production
HTTP_ADDR=:8082
CORS_ORIGINS=https://${STAGING_HOST}
PUBLIC_BASE_URL=https://${STAGING_HOST}
SITE_INDEXABLE=false
DATABASE_URL=postgres://tourister_staging:${DB_PASS}@127.0.0.1:5432/tourister_staging?sslmode=prefer
REDIS_URL=redis://127.0.0.1:6379/3
REDIS_SESSION_URL=redis://127.0.0.1:6379/4
REDIS_SIGNAL_URL=redis://127.0.0.1:6379/5
JWT_ACCESS_SECRET=${JWT_ACCESS}
JWT_REFRESH_SECRET=${JWT_REFRESH}
JWT_ACCESS_TTL=15m
JWT_REFRESH_TTL=720h
COOKIE_DOMAIN=
TRUST_PROXY=true
OAUTH_REDIRECT_BASE=https://${STAGING_HOST}
OAUTH_GOOGLE_ENABLED=false
OAUTH_FACEBOOK_ENABLED=false
PAYMENT_STUB_ENABLED=false
MEDIA_STORAGE_PATH=${APP_ROOT}/storage
MEDIA_MAX_UPLOAD_MB=10
SEED_DEMO_DATA=false
GIT_REPO=${GIT_REPO}
GIT_BRANCH=staging
DEPLOY_ENABLED=false
DEPLOY_SCRIPT=
DEPLOY_LOG=${APP_ROOT}/logs/deploy.log
DEPLOY_APP_SLUG=
TELEGRAM_ENABLED=false
NEWS_ENABLED=false
ENV
  chmod 600 "$ENV_FILE"
  chown deploy:deploy "$ENV_FILE"
  echo "wrote $ENV_FILE"
fi

if [ ! -d "$APP_ROOT/repo/.git" ]; then
  sudo -u deploy git clone --branch "$GIT_BRANCH" --single-branch "$GIT_REPO" "$APP_ROOT/repo"
else
  echo "keep existing clone $APP_ROOT/repo"
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
if [ -f "$SCRIPT_DIR/sudoers.d/tourister-deploy" ]; then
  install -m 440 "$SCRIPT_DIR/sudoers.d/tourister-deploy" /etc/sudoers.d/tourister-deploy
  visudo -cf /etc/sudoers.d/tourister-deploy
fi
if [ -f "$SCRIPT_DIR/systemd/tourister-staging-api.service" ]; then
  install -m 644 "$SCRIPT_DIR/systemd/tourister-staging-api.service" /etc/systemd/system/
  install -m 644 "$SCRIPT_DIR/systemd/tourister-staging-web.service" /etc/systemd/system/
  systemctl daemon-reload
  systemctl enable tourister-staging-api tourister-staging-web
fi

if [ -f "$SCRIPT_DIR/nginx/staging.conf" ]; then
  if [ -f /etc/letsencrypt/live/${STAGING_HOST}/fullchain.pem ]; then
    install -m 644 "$SCRIPT_DIR/nginx/staging.conf" /etc/nginx/conf.d/gaido-staging.conf
  else
    cat >/etc/nginx/conf.d/gaido-staging.conf <<NGX
# HTTP-only until certbot. Replace with deploy/nginx/staging.conf after TLS.
upstream tourister_staging_api { server 127.0.0.1:8082; }
upstream tourister_staging_web { server 127.0.0.1:3001; }
server {
    listen 80;
    server_name ${STAGING_HOST};
    add_header X-Robots-Tag "noindex, nofollow, noarchive" always;
    location = /robots.txt {
        proxy_pass http://tourister_staging_api;
        proxy_set_header Host ${STAGING_HOST};
        proxy_set_header X-Forwarded-Host ${STAGING_HOST};
    }
    location / {
        return 200 'staging bootstrap: add DNS then certbot --nginx -d ${STAGING_HOST}\n';
        add_header Content-Type text/plain;
        add_header X-Robots-Tag "noindex, nofollow, noarchive" always;
    }
}
NGX
  fi
  nginx -t && systemctl reload nginx || echo "nginx -t failed; fix after DNS/TLS"
fi

if command -v htpasswd >/dev/null 2>&1; then
  if [ ! -f /etc/nginx/.htpasswd-staging ]; then
    HT_PASS="$(openssl rand -base64 18)"
    htpasswd -cb /etc/nginx/.htpasswd-staging "$HTPASSWD_USER" "$HT_PASS"
    chmod 640 /etc/nginx/.htpasswd-staging
    chown root:nginx /etc/nginx/.htpasswd-staging || chown root:root /etc/nginx/.htpasswd-staging
    echo "Basic Auth user=$HTPASSWD_USER password=$HT_PASS (store offline; not in git)"
  fi
else
  echo "install httpd-tools for htpasswd, then: htpasswd -c /etc/nginx/.htpasswd-staging $HTPASSWD_USER"
fi

chmod 755 "$APP_ROOT/repo/deploy/deploy-staging.sh" 2>/dev/null || true

echo "DNS: A ${STAGING_HOST} → this server, then:"
echo "  certbot --nginx -d ${STAGING_HOST} --email ${EMAIL} --agree-tos --non-interactive"
echo "  nginx -t && systemctl reload nginx"
echo "  sudo -u deploy $APP_ROOT/repo/deploy/deploy-staging.sh"
echo "== staging bootstrap done (prod $PROD_ROOT untouched) =="
