#!/usr/bin/env bash
# Staging-only deploy. Never call deploy/deploy.sh for this tree.
set -euo pipefail

APP_ROOT="/var/www/tourister-staging"
REPO="$APP_ROOT/repo"
ENV_FILE="$APP_ROOT/.env"
LOG="$APP_ROOT/logs/deploy.log"
STATUS_FILE="$APP_ROOT/logs/deploy.status.json"
GIT_BRANCH="staging"
GIT_REPO="${GIT_REPO:-https://github.com/VitoMontenegro/gaido.git}"
DEPLOY_USER="${DEPLOY_USER:-deploy}"
WEB_ROOT="$APP_ROOT/web"
STAGING_ORIGIN="https://staging.gaido-ua.com"
STAGING_API_INTERNAL="http://127.0.0.1:8082"
UNIT_API="tourister-staging-api"
UNIT_WEB="tourister-staging-web"
PROD_WEB="tourister-web"

fail() { echo "ERROR: $*" >&2; exit 1; }

if [ "$(id -un)" = "root" ]; then
  [[ "$APP_ROOT" == /var/www/tourister-staging ]] || fail "root chown refused outside $APP_ROOT"
  chown -R "$DEPLOY_USER:$DEPLOY_USER" "$APP_ROOT"
  exec sudo -u "$DEPLOY_USER" -E bash "$0" "$@"
fi

case "$APP_ROOT" in
  *staging*) ;;
  *) fail "APP_ROOT must contain staging, got $APP_ROOT" ;;
esac
[[ "$UNIT_API" == *staging* && "$UNIT_WEB" == *staging* ]] || fail "staging units must contain 'staging'"
[[ "$REPO" == /var/www/tourister-staging/* ]] || fail "REPO must be under /var/www/tourister-staging"
[[ "$ENV_FILE" == /var/www/tourister-staging/.env ]] || fail "ENV_FILE must be /var/www/tourister-staging/.env"
[[ "$REPO" != /var/www/tourister/repo ]] || fail "refusing prod git clone"

DEPLOY_LOCK="${DEPLOY_LOCK:-/var/run/tourister-deploy.lock}"
exec 9>"$DEPLOY_LOCK" || fail "cannot open $DEPLOY_LOCK"
if ! flock -n 9; then
  fail "another deploy holds $DEPLOY_LOCK"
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
{"status":"$status","app":"staging","started_at":$(printf '"%s"' "$started_at"),"finished_at":$( [ -n "$finished_at" ] && printf '"%s"' "$finished_at" || echo null ),"exit_code":$exit_code}
EOF
}

WEB_STOPPED=0
PROD_WEB_STOPPED=0

restore_web_if_stopped() {
  if [ "$PROD_WEB_STOPPED" = 1 ]; then
    echo "→ restore $PROD_WEB (prod HTML)"
    sudo -n /bin/systemctl restart "$PROD_WEB" || true
    PROD_WEB_STOPPED=0
  fi
  if [ "$WEB_STOPPED" = 1 ]; then
    echo "→ restore $UNIT_WEB"
    sudo -n /bin/systemctl restart "$UNIT_WEB" || true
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
    sudo -n /bin/systemctl restart "$UNIT_API"
  fi
  restore_web_if_stopped
  write_status "failed" "$code" "1"
  echo "=== STAGING DEPLOY FAILED $(date -Is) exit=$code ==="
}
trap on_exit EXIT

mkdir -p "$(dirname "$LOG")"
exec >>"$LOG" 2>&1
DEPLOY_STARTED_AT="$(date -u +"%Y-%m-%dT%H:%M:%SZ")"
write_status "running" -1
echo "=== STAGING DEPLOY START $(date -Is) branch=$GIT_BRANCH user=$(id -un) ==="

git config --global --add safe.directory "$REPO" 2>/dev/null || true

cd "$REPO"
if [ -d "$REPO/.git" ]; then
  if [ ! -w "$REPO/.git" ]; then
    fail "$REPO/.git not writable by $(id -un). Fix: chown -R deploy:deploy $REPO"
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
  fail "no git clone at $REPO"
fi

set -a
# shellcheck disable=SC1090
source "$ENV_FILE"
set +a

[[ "${GIT_BRANCH:-}" == "staging" ]] || fail "env GIT_BRANCH must be staging"
[[ "${SITE_INDEXABLE:-}" == "false" ]] || fail "SITE_INDEXABLE must be false"
[[ "${DEPLOY_ENABLED:-false}" == "false" ]] || fail "DEPLOY_ENABLED must be false on staging"
[[ -z "${DEPLOY_SCRIPT:-}" ]] || fail "DEPLOY_SCRIPT must be empty on staging"
[[ "${TELEGRAM_ENABLED:-false}" == "false" ]] || fail "TELEGRAM_ENABLED must be false on staging"
[[ "${NEWS_ENABLED:-false}" == "false" ]] || fail "NEWS_ENABLED must be false on staging"
[[ "${OAUTH_GOOGLE_ENABLED:-false}" == "false" ]] || fail "OAUTH_GOOGLE_ENABLED must be false on staging"
[[ "${OAUTH_FACEBOOK_ENABLED:-false}" == "false" ]] || fail "OAUTH_FACEBOOK_ENABLED must be false on staging"
[[ "${COOKIE_DOMAIN:-}" == "" || "${COOKIE_DOMAIN:-}" == "staging.gaido-ua.com" ]] || fail "COOKIE_DOMAIN must be empty or staging.gaido-ua.com"
[[ "${MEDIA_STORAGE_PATH:-}" == /var/www/tourister-staging/* ]] || fail "MEDIA_STORAGE_PATH must be under /var/www/tourister-staging"
[[ "${HTTP_ADDR:-}" == *8082* ]] || fail "HTTP_ADDR must be :8082"
[[ "${PUBLIC_BASE_URL:-}" == "$STAGING_ORIGIN" ]] || fail "PUBLIC_BASE_URL must be $STAGING_ORIGIN"

db_name="$(printf '%s' "${DATABASE_URL:-}" | sed -E 's#^[a-z]+://[^/]+/##' | sed -E 's/[?].*$//')"
[[ "$db_name" == "tourister_staging" ]] || fail "DATABASE_URL database must be tourister_staging, got '$db_name'"
[[ "${DATABASE_URL:-}" == postgres://tourister_staging:* ]] || fail "DATABASE_URL user must be tourister_staging"
if [[ "${DATABASE_URL:-}" == */tourister\?* || "${DATABASE_URL:-}" == */tourister ]]; then
  fail "DATABASE_URL points at prod database tourister"
fi

redis_db() {
  printf '%s' "$1" | sed -E 's#.*/##' | sed -E 's/[?].*$//'
}
[[ "$(redis_db "${REDIS_URL:-}")" == "3" ]] || fail "REDIS_URL must use DB 3"
[[ "$(redis_db "${REDIS_SESSION_URL:-}")" == "4" ]] || fail "REDIS_SESSION_URL must use DB 4"
[[ "$(redis_db "${REDIS_SIGNAL_URL:-}")" == "5" ]] || fail "REDIS_SIGNAL_URL must use DB 5"

if command -v psql >/dev/null 2>&1; then
  live_db="$(psql "$DATABASE_URL" -Atc 'SELECT current_database()' 2>/dev/null || true)"
  [[ "$live_db" == "tourister_staging" ]] || fail "psql current_database='$live_db' want tourister_staging"
fi

BUILD_ID="$(git -C "$REPO" rev-parse --short HEAD 2>/dev/null || date +%s)"
echo "→ build id: $BUILD_ID"

echo "→ frontend build (Next.js standalone, staging origin)"
cd "$REPO"
export NODE_OPTIONS="${NODE_OPTIONS:---max-old-space-size=2048}"
export NEXT_PUBLIC_SITE_URL="$STAGING_ORIGIN"
export NEXT_PUBLIC_API_URL=""
export API_INTERNAL_URL="$STAGING_API_INTERNAL"
export NEXT_PUBLIC_BUILD_ID="$BUILD_ID"
npm ci
if command -v systemctl >/dev/null 2>&1 && systemctl is-active --quiet "$PROD_WEB"; then
  echo "→ stop $PROD_WEB for Next build (free RAM)"
  sudo -n /usr/bin/systemd-run --quiet --wait /bin/systemctl stop "$PROD_WEB"
  PROD_WEB_STOPPED=1
fi
if command -v systemctl >/dev/null 2>&1 && systemctl is-active --quiet "$UNIT_WEB"; then
  echo "→ stop $UNIT_WEB for Next build"
  sudo -n /usr/bin/systemd-run --quiet --wait /bin/systemctl stop "$UNIT_WEB"
  WEB_STOPPED=1
fi
npm run build -w @gaido/web

echo "→ prepare Next standalone in $WEB_NEXT (рабочий сайт пока не меняется)"
rm -rf "${WEB_NEXT:?}"
mkdir -p "$WEB_NEXT"
STATIC_KEEP="$(dirname "$WEB_ROOT")/.next-static-keep"
STATIC_KEEP_DAYS="${STATIC_KEEP_DAYS:-30}"
if [ -d "$WEB_ROOT/apps/web/.next/static" ]; then
  mkdir -p "$STATIC_KEEP"
  cp -an "$WEB_ROOT/apps/web/.next/static"/. "$STATIC_KEEP/" 2>/dev/null || true
fi
STANDALONE="$REPO/apps/web/.next/standalone"
STATIC_SRC="$REPO/apps/web/.next/static"
PUBLIC_SRC="$REPO/apps/web/public"
if [ ! -d "$STANDALONE" ]; then
  fail "missing $STANDALONE — next build failed?"
fi
cp -a "$STANDALONE"/. "$WEB_NEXT/"
mkdir -p "$WEB_NEXT/apps/web/.next"
cp -a "$STATIC_SRC" "$WEB_NEXT/apps/web/.next/static"
if [ -d "$STATIC_KEEP" ]; then
  find "$STATIC_KEEP" -type f -mtime +"$STATIC_KEEP_DAYS" -delete 2>/dev/null || true
  find "$STATIC_KEEP" -type d -empty -delete 2>/dev/null || true
  [ -d "$STATIC_KEEP" ] && cp -an "$STATIC_KEEP"/. "$WEB_NEXT/apps/web/.next/static/" 2>/dev/null || true
fi
mkdir -p "$WEB_NEXT/apps/web/public"
rsync -aL --delete "$PUBLIC_SRC"/ "$WEB_NEXT/apps/web/public/" 2>/dev/null \
  || cp -aL "$PUBLIC_SRC"/. "$WEB_NEXT/apps/web/public/"
if [ ! -f "$WEB_NEXT/apps/web/server.js" ] && [ ! -f "$WEB_NEXT/server.js" ]; then
  fail "server.js not found under $WEB_NEXT"
fi

echo "→ backend build"
cd "$REPO/backend"
GO_BIN="${GO_BIN:-go}"
if ! command -v "$GO_BIN" >/dev/null 2>&1 && [ -x /usr/local/go/bin/go ]; then
  GO_BIN=/usr/local/go/bin/go
fi
mkdir -p "$APP_ROOT/bin"
export GOMAXPROCS="${GOMAXPROCS:-1}"
"$GO_BIN" build -ldflags="-s -w" -o "$APP_ROOT/bin/tourister-api.next" ./cmd/api
"$GO_BIN" build -ldflags="-s -w" -o "$APP_ROOT/bin/tourister-migrate" ./cmd/migrate

echo "→ migrations (tourister_staging only)"
# goose looks for ./migrations relative to cwd — same as prod deploy.sh (backend/).
cd "$REPO/backend"
"$APP_ROOT/bin/tourister-migrate" -cmd up

echo "→ publish (прежняя версия: $WEB_PREV, bin/*.prev)"
rm -rf "${WEB_PREV:?}"
for b in tourister-api; do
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

write_status "success" 0 "1"
echo "→ restart staging units (not prod api/news)"
if command -v systemd-run >/dev/null 2>&1; then
  sudo systemd-run --quiet --collect --on-active=2s /bin/systemctl restart "$UNIT_API"
  sudo systemd-run --quiet --collect --on-active=3s /bin/systemctl restart "$UNIT_WEB"
  if [ "$PROD_WEB_STOPPED" = 1 ]; then
    sudo systemd-run --quiet --collect --on-active=4s /bin/systemctl restart "$PROD_WEB"
    PROD_WEB_STOPPED=0
  fi
else
  (sleep 2; sudo systemctl restart "$UNIT_API"; sudo systemctl restart "$UNIT_WEB"
   [ "$PROD_WEB_STOPPED" = 1 ] && sudo systemctl restart "$PROD_WEB") >/dev/null 2>&1 &
  disown || true
  PROD_WEB_STOPPED=0
fi
WEB_STOPPED=0

echo "=== STAGING DEPLOY OK $(date -Is) ==="
exit 0
