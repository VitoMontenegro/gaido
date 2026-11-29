#!/usr/bin/env bash
# Первичная настройка AlmaLinux 8 для Experts Tourister / gaido-ua.com
set -euo pipefail

DOMAIN="${DOMAIN:-gaido-ua.com}"
APP_ROOT="${APP_ROOT:-/var/www/tourister}"
DB_PASS="${DB_PASS:?DB_PASS required}"
JWT_ACCESS="${JWT_ACCESS:?JWT_ACCESS required}"
JWT_REFRESH="${JWT_REFRESH:?JWT_REFRESH required}"

echo "== bootstrap AlmaLinux 8 domain=$DOMAIN =="

dnf -y update
dnf -y install epel-release
dnf -y install tar git curl firewalld nginx redis postgresql-server postgresql \
  policycoreutils-python-utils

# swap 2G
if ! swapon --show | grep -q /swapfile; then
  fallocate -l 2G /swapfile
  chmod 600 /swapfile
  mkswap /swapfile
  swapon /swapfile
  grep -q '/swapfile' /etc/fstab || echo '/swapfile none swap sw 0 0' >> /etc/fstab
fi

# PostgreSQL
if [ ! -f /var/lib/pgsql/data/PG_VERSION ]; then
  postgresql-setup --initdb
fi
systemctl enable --now postgresql
systemctl enable --now redis

sudo -u postgres psql -tc "SELECT 1 FROM pg_roles WHERE rolname='tourister'" | grep -q 1 || \
  sudo -u postgres psql -c "CREATE USER tourister WITH PASSWORD '${DB_PASS}';"
sudo -u postgres psql -tc "SELECT 1 FROM pg_database WHERE datname='tourister'" | grep -q 1 || \
  sudo -u postgres createdb -O tourister tourister

# Redis localhost
sed -i 's/^bind .*/bind 127.0.0.1/' /etc/redis.conf
sed -i 's/^supervised no/supervised systemd/' /etc/redis.conf
systemctl restart redis

# Go
if [ ! -x /usr/local/go/bin/go ]; then
  curl -fsSL -o /tmp/go.tgz https://go.dev/dl/go1.25.7.linux-amd64.tar.gz
  rm -rf /usr/local/go
  tar -C /usr/local -xzf /tmp/go.tgz
fi
grep -q '/usr/local/go/bin' /etc/profile.d/go.sh 2>/dev/null || \
  echo 'export PATH=$PATH:/usr/local/go/bin' > /etc/profile.d/go.sh

# Node 22
if ! command -v node >/dev/null 2>&1 || [[ "$(node -v)" != v22* ]]; then
  curl -fsSL https://rpm.nodesource.com/setup_22.x | bash -
  dnf -y install nodejs
fi

# deploy user
id deploy &>/dev/null || useradd -m deploy
# No wheel membership: deploy runs the API, so it must not get general sudo.
# Keep in sync with deploy/sudoers.d/tourister-deploy.
cat > /etc/sudoers.d/tourister-deploy <<'SUDOERS'
# Only the exact commands deploy/deploy.sh needs. Never allow bare systemd-run:
# "sudo systemd-run <anything>" runs any command as root.
# In sudoers arguments "=" must be escaped as "\=".
Cmnd_Alias TOURISTER_SVC = \
    /bin/systemctl restart tourister-api, \
    /bin/systemctl status tourister-api, \
    /bin/systemctl restart tourister-web, \
    /bin/systemctl status tourister-web, \
    /bin/systemctl restart tourister-news, \
    /bin/systemctl status tourister-news, \
    /bin/systemctl restart tourister-staging-api, \
    /bin/systemctl status tourister-staging-api, \
    /bin/systemctl restart tourister-staging-web, \
    /bin/systemctl status tourister-staging-web
Cmnd_Alias TOURISTER_RUN = \
    /usr/bin/systemd-run --quiet --wait /bin/systemctl stop tourister-web, \
    /usr/bin/systemd-run --quiet --wait /bin/systemctl stop tourister-staging-web, \
    /usr/bin/systemd-run --quiet --collect --on-active\=2s /bin/systemctl restart tourister-api, \
    /usr/bin/systemd-run --quiet --collect --on-active\=3s /bin/systemctl restart tourister-web, \
    /usr/bin/systemd-run --quiet --collect --on-active\=4s /bin/systemctl restart tourister-news, \
    /usr/bin/systemd-run --quiet --collect --on-active\=2s /bin/systemctl restart tourister-staging-api, \
    /usr/bin/systemd-run --quiet --collect --on-active\=3s /bin/systemctl restart tourister-staging-web, \
    /usr/bin/systemd-run --quiet --collect --on-active\=4s /bin/systemctl restart tourister-web
deploy ALL=(root) NOPASSWD: TOURISTER_SVC, TOURISTER_RUN
SUDOERS
chmod 440 /etc/sudoers.d/tourister-deploy
visudo -cf /etc/sudoers.d/tourister-deploy

mkdir -p "$APP_ROOT"/{repo,bin,storage,logs,backups}
chown -R deploy:deploy "$APP_ROOT"

# firewalld
systemctl enable --now firewalld
firewall-cmd --permanent --add-service=ssh
firewall-cmd --permanent --add-service=http
firewall-cmd --permanent --add-service=https
firewall-cmd --reload

# .env
ENV_FILE="$APP_ROOT/.env"
if [ ! -f "$ENV_FILE" ]; then
  cat >"$ENV_FILE" <<ENV
APP_ENV=production
HTTP_ADDR=:8081
CORS_ORIGINS=https://${DOMAIN},https://www.${DOMAIN},https://svit.${DOMAIN}
PUBLIC_BASE_URL=https://${DOMAIN}

DATABASE_URL=postgres://tourister:${DB_PASS}@127.0.0.1:5432/tourister?sslmode=disable
REDIS_URL=redis://127.0.0.1:6379/0
REDIS_SESSION_URL=redis://127.0.0.1:6379/1
REDIS_SIGNAL_URL=redis://127.0.0.1:6379/2

JWT_ACCESS_SECRET=${JWT_ACCESS}
JWT_REFRESH_SECRET=${JWT_REFRESH}
JWT_ACCESS_TTL=15m
JWT_REFRESH_TTL=720h

PAYMENT_STUB_ENABLED=false
MEDIA_STORAGE_PATH=${APP_ROOT}/storage
MEDIA_MAX_UPLOAD_MB=10

SEED_DEMO_DATA=false
GIT_BRANCH=main
DEPLOY_ENABLED=true
DEPLOY_SCRIPT=${APP_ROOT}/repo/deploy/deploy.sh
DEPLOY_LOG=${APP_ROOT}/logs/deploy.log
DEPLOY_APP_SLUG=web-prod-2026
ENV
  chmod 600 "$ENV_FILE"
  chown deploy:deploy "$ENV_FILE"
fi

# nginx (HTTP first — certbot after DNS)
cat >/etc/nginx/conf.d/gaido.conf <<NGX
server {
    listen 80;
    server_name ${DOMAIN} www.${DOMAIN} svit.${DOMAIN};

    client_max_body_size 12m;

    location = /api/v1/account/guide/video {
        client_max_body_size 51m;
        client_body_timeout 120s;
        proxy_pass http://127.0.0.1:8081;
        proxy_set_header Host \$host;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
    }

    location / {
        proxy_pass http://127.0.0.1:8081;
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
    }
}
NGX
nginx -t
systemctl enable --now nginx

# systemd
if [ -f "$APP_ROOT/repo/deploy/systemd/tourister-api.service" ]; then
  cp "$APP_ROOT/repo/deploy/systemd/tourister-api.service" /etc/systemd/system/
  systemctl daemon-reload
  systemctl enable tourister-api
fi
if [ -f "$APP_ROOT/repo/deploy/systemd/tourister-backup.timer" ]; then
  cp "$APP_ROOT/repo/deploy/systemd/tourister-backup.service" /etc/systemd/system/
  cp "$APP_ROOT/repo/deploy/systemd/tourister-backup.timer" /etc/systemd/system/
  touch "$APP_ROOT/logs/backup.log"
  chown deploy:deploy "$APP_ROOT/logs/backup.log"
  systemctl daemon-reload
  systemctl enable --now tourister-backup.timer
fi

echo "== bootstrap done =="
