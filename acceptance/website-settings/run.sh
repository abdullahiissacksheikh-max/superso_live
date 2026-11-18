#!/usr/bin/env bash
# Real Go API, disposable PostgreSQL and Chrome. Cloudinary writes require opt-in.
set -euo pipefail
repo="$(cd "$(dirname "$0")/../.." && pwd)"
: "${UI_TOOLS:?Set UI_TOOLS to the Playwright node_modules directory}"
export PGHOST=/tmp PGPORT=5432
unset PGSERVICE PGSERVICEFILE PGHOSTADDR
db="superso_website_test_$(date +%s)_$$"
export WEBSITE_TEST_API_PORT="${WEBSITE_TEST_API_PORT:-18083}"
export WEBSITE_TEST_UI_PORT="${WEBSITE_TEST_UI_PORT:-5176}"
for port in "$WEBSITE_TEST_API_PORT" "$WEBSITE_TEST_UI_PORT"; do
  [[ "$port" =~ ^[0-9]+$ ]] && (( port >= 1024 && port <= 65535 )) || { echo "Invalid acceptance port"; exit 2; }
  if lsof -tiTCP:"$port" -sTCP:LISTEN >/dev/null 2>&1; then
    echo "Acceptance port $port is busy"; exit 2
  fi
done
work="$(mktemp -d)"
api_pid='' ui_pid=''
created=0
cleanup() {
  for pid in "$ui_pid" "$api_pid"; do
    if [[ -n "$pid" ]]; then kill "$pid" 2>/dev/null || true; wait "$pid" 2>/dev/null || true; fi
  done
  if [[ "$created" == 1 ]]; then dropdb -h /tmp -p 5432 "$db"; fi
  rm -r -- "$work"
}
trap cleanup EXIT
createdb -h /tmp -p 5432 "$db"
created=1
source "$repo/acceptance/lib/provision-owner.sh"
configure_acceptance_owner
(cd "$repo/backend" && go build -o "$work/api" ./cmd/api)
export DATABASE_URL="postgres:///$db?host=/tmp&port=5432"
export JWT_SECRET="$(openssl rand -hex 32)" API_KEY_ENCRYPTION_KEY="$(openssl rand -base64 32)"
export PORT="$WEBSITE_TEST_API_PORT" APP_ENV=development
if [[ "${WEBSITE_TEST_CLOUDINARY:-0}" == 1 ]]; then
  : "${WEBSITE_CLOUDINARY_CLOUD_NAME:?Provide test Cloudinary configuration privately}"
else
  unset WEBSITE_CLOUDINARY_CLOUD_NAME WEBSITE_CLOUDINARY_UPLOAD_PRESET WEBSITE_CLOUDINARY_API_KEY WEBSITE_CLOUDINARY_API_SECRET
fi
(cd "$work" && exec "$work/api") >"$work/api.log" 2>&1 &
api_pid=$!
(cd "$repo/frontend" && exec env VITE_API_URL="http://localhost:$WEBSITE_TEST_API_PORT/api/v1" node node_modules/vite/bin/vite.js --host localhost --port "$WEBSITE_TEST_UI_PORT" --strictPort) >"$work/ui.log" 2>&1 &
ui_pid=$!
for attempt in {1..120}; do
  if curl -fsS "http://localhost:$WEBSITE_TEST_API_PORT"/health >/dev/null 2>&1 && curl -fsS "http://localhost:$WEBSITE_TEST_UI_PORT" >/dev/null 2>&1; then break; fi
  sleep .25
done
provision_acceptance_owner "http://localhost:$WEBSITE_TEST_API_PORT"
export WEBSITE_TEST_DISPOSABLE=1 WEBSITE_TEST_DB="$db"
node "$repo/acceptance/website-settings/browser.cjs"
