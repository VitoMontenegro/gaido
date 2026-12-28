#!/usr/bin/env bash
set -euo pipefail

APP_ROOT="${APP_ROOT:-/var/www/tourister}"
REPO="${REPO:-$APP_ROOT/repo}"
ENV_FILE="${ENV_FILE:-$APP_ROOT/.env}"
LOG="${LOG:-$APP_ROOT/logs/deploy.log}"
STATUS_FILE="${DEPLOY_STATUS_FILE:-$APP_ROOT/logs/deploy.status.json}"
GIT_BRANCH="${GIT_BRANCH:-main}"
GIT_REPO="${GIT_REPO:-https://github.com/VitoMontenegro/gaido.git}"
APP_SLUG="${DEPLOY_APP_SLUG:-web-prod-2026}"
DEPLOY_USER="${DEPLOY_USER:-deploy}"
WEB_ROOT="${WEB_ROOT:-$APP_ROOT/web}"

# Manual runs as root leave root-owned node_modules/www and break npm ci for deploy user.
if [ "$(id -un)" = "root" ]; then
  chown -R "$DEPLOY_USER:$DEPLOY_USER" "$APP_ROOT"
  exec sudo -u "$DEPLOY_USER" -E bash "$0" "$@"
fi

if [ "${GIT_BRANCH}" = "staging" ]; then
  echo "ERROR: prod deploy.sh refuses GIT_BRANCH=staging — use deploy/deploy-staging.sh" >&2
  exit 1
fi
case "${APP_ROOT}" in
  *staging*)
    echo "ERROR: prod deploy.sh refuses APP_ROOT=${APP_ROOT}" >&2
    exit 1
    ;;
esac

DEPLOY_LOCK="${DEPLOY_LOCK:-/var/run/tourister-deploy.lock}"
exec 9>"$DEPLOY_LOCK" || { echo "ERROR: cannot open $DEPLOY_LOCK" >&2; exit 1; }
if ! flock -n 9; then
  echo "ERROR: another deploy holds $DEPLOY_LOCK" >&2
  exit 1
fi

write_status() {
  local status="$1"
  local exit_code="${2:-0}"
  local finished="${3:-}"
  local started_at="${DEPLOY_STARTED_AT:-$(date -u +"%Y-%m-%dT%H:%M:%SZ")}"
  local finished_at=""
  if [ -n "$finished" ]; then
    finished_at="$(date -u +"%Y-%m-%dT%H:%M:%SZ")"
  fi
  mkdir -p "$(dirname "$STATUS_FILE")"
  cat >"$STATUS_FILE" <<EOF
{"status":"$status","app":"$APP_SLUG","started_at":"$started_at","finished_at":$( [ -n "$finished_at" ] && printf '"%s"' "$finished_at" || echo null ),"exit_code":$exit_code}
EOF
}

WEB_STOPPED=0

restore_web_if_stopped() {
  if [ "$WEB_STOPPED" = 1 ]; then
    echo "→ restore tourister-web (build did not finish)"
    sudo -n /bin/systemctl restart tourister-web || true
    WEB_STOPPED=0
  fi
}

WEB_NEXT="$WEB_ROOT.next"
WEB_PREV="$WEB_ROOT.prev"
SWAPPING=0
PUBLISHED=0

# EXIT, а не ERR: явный "exit 1" не вызывает ERR, и сайт оставался бы остановленным.
on_exit() {
  local code=$?
  [ "$code" -eq 0 ] && return 0
  set +e
  if [ "$PUBLISHED" = 0 ]; then
    # Сбой посреди публикации: API ещё старый, возвращаем и прежний сайт.
    if [ "$SWAPPING" = 1 ] && [ -d "$WEB_PREV" ]; then
      rm -rf "${WEB_ROOT:?}"
      mv "$WEB_PREV" "$WEB_ROOT"
    fi
  else
    echo "→ новая версия уже опубликована: перезапускаем API вместе с сайтом"
    sudo -n /bin/systemctl restart tourister-api
  fi
  restore_web_if_stopped
  write_status "failed" "$code" "1"
  echo "=== DEPLOY FAILED $(date -Is) exit=$code ==="
}
trap on_exit EXIT

mkdir -p "$(dirname "$LOG")"
exec >>"$LOG" 2>&1
DEPLOY_STARTED_AT="$(date -u +"%Y-%m-%dT%H:%M:%SZ")"
write_status "running" -1
echo "=== DEPLOY START $(date -Is) branch=$GIT_BRANCH user=$(id -un) ==="

git config --global --add safe.directory "$REPO" 2>/dev/null || true

cd "$REPO"
if [ -d "$REPO/.git" ]; then
  if [ ! -w "$REPO/.git" ]; then
    echo "ERROR: $REPO/.git not writable by $(id -un)."
    echo "Fix as root: chown -R deploy:deploy $REPO"
    exit 255
  fi
  echo "→ git fetch origin/$GIT_BRANCH"
  git fetch origin "$GIT_BRANCH"
  git reset --hard "origin/$GIT_BRANCH"
elif [ -n "$GIT_REPO" ]; then
  echo "→ git init + fetch $GIT_REPO"
  git init
  git remote add origin "$GIT_REPO"
  git fetch origin "$GIT_BRANCH"
  git reset --hard "origin/$GIT_BRANCH"
else
  echo "→ skip git (no .git and GIT_REPO empty)"
fi

set -a
# shellcheck disable=SC1090
source "$ENV_FILE"
set +a

PROD_DOMAIN="${PROD_DOMAIN:-gaido-ua.com}"
APEX_ORIGIN="https://${PROD_DOMAIN}"
BUILD_ID="$(git -C "$REPO" rev-parse --short HEAD 2>/dev/null || date +%s)"
echo "→ build id: $BUILD_ID"

echo "→ frontend build (Next.js standalone, bare metal)"
cd "$REPO"
# Cap Node heap so next build cannot eat the whole VPS. Override via NODE_OPTIONS in .env.
export NODE_OPTIONS="${NODE_OPTIONS:---max-old-space-size=2048}"
export NEXT_PUBLIC_SITE_URL="$APEX_ORIGIN"
export NEXT_PUBLIC_API_URL=""
export API_INTERNAL_URL="http://127.0.0.1:8081"
export NEXT_PUBLIC_BUILD_ID="$BUILD_ID"
npm ci
# Running tourister-web + next build on the same host OOMs. HTML is down until restart below.
if command -v systemctl >/dev/null 2>&1 && systemctl is-active --quiet tourister-web; then
  echo "→ stop tourister-web for Next build (free RAM, no Docker)"
  # deploy sudoers: restart + systemd-run, not stop/start
  sudo -n /usr/bin/systemd-run --quiet --wait /bin/systemctl stop tourister-web
  WEB_STOPPED=1
fi
npm run build -w @gaido/web

echo "→ prepare Next standalone in $WEB_NEXT (рабочий сайт пока не меняется)"
rm -rf "${WEB_NEXT:?}"
mkdir -p "$WEB_NEXT"
# Keep previous builds' hashed chunks: Googlebot (and open tabs) render cached HTML
# days later; deleting old /_next/static → ChunkLoadError → "Доступна нова версія сайту"
# ends up in Google snippets. Hashed filenames never collide, so merging is safe.
STATIC_KEEP="$(dirname "$WEB_ROOT")/.next-static-keep"
STATIC_KEEP_DAYS="${STATIC_KEEP_DAYS:-30}"
if [ -d "$WEB_ROOT/apps/web/.next/static" ]; then
  mkdir -p "$STATIC_KEEP"
  cp -an "$WEB_ROOT/apps/web/.next/static"/. "$STATIC_KEEP/" 2>/dev/null || true
fi
# Next standalone layout: apps/web/.next/standalone (+ static + public)
STANDALONE="$REPO/apps/web/.next/standalone"
STATIC_SRC="$REPO/apps/web/.next/static"
PUBLIC_SRC="$REPO/apps/web/public"
if [ ! -d "$STANDALONE" ]; then
  echo "ERROR: missing $STANDALONE — next build failed?"
  exit 1
fi
cp -a "$STANDALONE"/. "$WEB_NEXT/"
mkdir -p "$WEB_NEXT/apps/web/.next"
cp -a "$STATIC_SRC" "$WEB_NEXT/apps/web/.next/static"
if [ -d "$STATIC_KEEP" ]; then
  # Drop chunks older than STATIC_KEEP_DAYS, then add the rest back without overwriting the new build.
  find "$STATIC_KEEP" -type f -mtime +"$STATIC_KEEP_DAYS" -delete 2>/dev/null || true
  find "$STATIC_KEEP" -type d -empty -delete 2>/dev/null || true
  [ -d "$STATIC_KEEP" ] && cp -an "$STATIC_KEEP"/. "$WEB_NEXT/apps/web/.next/static/" 2>/dev/null || true
  echo "→ kept old Next chunks (≤ ${STATIC_KEEP_DAYS}d) for cached HTML / crawlers"
fi
# Copy public assets next to server (resolve symlinks)
mkdir -p "$WEB_NEXT/apps/web/public"
rsync -aL --delete "$PUBLIC_SRC"/ "$WEB_NEXT/apps/web/public/" 2>/dev/null \
  || cp -aL "$PUBLIC_SRC"/. "$WEB_NEXT/apps/web/public/"
# Prefer running from WEB_ROOT with server.js at root or apps/web/server.js
if [ -f "$WEB_NEXT/apps/web/server.js" ]; then
  # monorepo standalone nests the app
  :
elif [ -f "$WEB_NEXT/server.js" ]; then
  :
else
  echo "ERROR: server.js not found under $WEB_NEXT"
  find "$WEB_NEXT" -name 'server.js' | head
  exit 1
fi

echo "→ backend build"
cd "$REPO/backend"
GO_BIN="${GO_BIN:-go}"
if ! command -v "$GO_BIN" >/dev/null 2>&1 && [ -x /usr/local/go/bin/go ]; then
  GO_BIN=/usr/local/go/bin/go
fi
mkdir -p "$APP_ROOT/bin"
# One compile thread: go build + leftover Node should not fight for RAM.
export GOMAXPROCS="${GOMAXPROCS:-1}"
"$GO_BIN" build -ldflags="-s -w" -o "$APP_ROOT/bin/tourister-api.next" ./cmd/api
"$GO_BIN" build -ldflags="-s -w" -o "$APP_ROOT/bin/tourister-migrate" ./cmd/migrate
"$GO_BIN" build -ldflags="-s -w" -o "$APP_ROOT/bin/tourister-news.next" ./cmd/news

echo "→ database backup"
# Без копии миграции не запускаем: автоматического отката базы нет.
APP_ROOT="$APP_ROOT" BACKUP_ENV_FILE="$ENV_FILE" bash "$REPO/scripts/backup-db.sh"

echo "→ migrations"
"$APP_ROOT/bin/tourister-migrate" -cmd up

# Publish only after the schema is ready; restart-on-crash must still use the old API until then.
echo "→ publish (прежняя версия: $WEB_PREV, bin/*.prev)"
rm -rf "${WEB_PREV:?}"
for b in tourister-api tourister-news; do
  if [ -f "$APP_ROOT/bin/$b" ]; then
    cp -p "$APP_ROOT/bin/$b" "$APP_ROOT/bin/$b.prev"
  fi
done
SWAPPING=1
if [ -d "$WEB_ROOT" ]; then
  mv "$WEB_ROOT" "$WEB_PREV"
fi
mv "$WEB_NEXT" "$WEB_ROOT"
mv -f "$APP_ROOT/bin/tourister-api.next" "$APP_ROOT/bin/tourister-api"
PUBLISHED=1
mv -f "$APP_ROOT/bin/tourister-news.next" "$APP_ROOT/bin/tourister-news"

# Mark success BEFORE restart: systemctl kills the API process that started us.
write_status "success" 0 "1"
echo "→ HTML отдаёт tourister-web :3000. Если nginx ещё проксирует сайт на API, переключите его сразу после DEPLOY OK — новый API страницы не отдаёт."
echo "→ restart api + web (deferred)"
if command -v systemd-run >/dev/null 2>&1; then
  sudo systemd-run --quiet --collect --on-active=2s /bin/systemctl restart tourister-api
  sudo systemd-run --quiet --collect --on-active=3s /bin/systemctl restart tourister-web
  if systemctl list-unit-files tourister-news.service >/dev/null 2>&1; then
    sudo systemd-run --quiet --collect --on-active=4s /bin/systemctl restart tourister-news
  fi
else
  (sleep 2; sudo systemctl restart tourister-api; sudo systemctl restart tourister-web) >/dev/null 2>&1 &
  disown || true
fi
WEB_STOPPED=0

echo "=== DEPLOY OK $(date -Is) ==="
exit 0
