#!/usr/bin/env bash
# Isolated real browser/server acceptance. Creates and drops its own local DB.
set -euo pipefail
repo="$(cd "$(dirname "$0")/../.." && pwd)"
: "${UI_TOOLS:?Set UI_TOOLS to an absolute node_modules directory with playwright installed}"
task_db=superso_focused_browser_20261104
export PGHOST=/tmp PGPORT=5432
unset PGSERVICE PGSERVICEFILE PGHOSTADDR
for task_port in 18081 5176; do
  if lsof -tiTCP:"$task_port" -sTCP:LISTEN >/dev/null 2>&1; then
    echo "REFUSED: acceptance port $task_port is already in use"; exit 2
  fi
done
# Fail if the database exists. Never reuse or drop a pre-existing database.
createdb -h /tmp -p 5432 "$task_db"
task_work="$(mktemp -d)"
task_api_pid=''
task_ui_pid=''
cleanup() {
  if [ -n "$task_ui_pid" ]; then kill "$task_ui_pid" 2>/dev/null || true; wait "$task_ui_pid" 2>/dev/null || true; fi
  if [ -n "$task_api_pid" ]; then kill "$task_api_pid" 2>/dev/null || true; wait "$task_api_pid" 2>/dev/null || true; fi
  dropdb -h /tmp -p 5432 "$task_db"
  rm -rf "$task_work"
}
trap cleanup EXIT
source "$repo/acceptance/lib/provision-owner.sh"
configure_acceptance_owner
(cd "$repo/backend" && go build -o "$task_work/api" ./cmd/api)
task_secret="$(openssl rand -hex 32)"
task_encryption_key="$(openssl rand -base64 32)"
(
  cd "$task_work"
  exec env DATABASE_URL="postgres:///$task_db?host=/tmp&port=5432" JWT_SECRET="$task_secret" API_KEY_ENCRYPTION_KEY="$task_encryption_key" PORT=18081 APP_ENV=development "$task_work/api"
) >"$task_work/backend.log" 2>&1 &
task_api_pid=$!
unset task_secret task_encryption_key
(
  cd "$repo/frontend"
  exec env VITE_API_URL=http://localhost:18081/api/v1 node node_modules/vite/bin/vite.js --host localhost --port 5176 --strictPort
) >"$task_work/frontend.log" 2>&1 &
task_ui_pid=$!
for task_attempt in {1..80}; do
  if curl -fsS http://localhost:18081/health >/dev/null 2>&1 && curl -fsS http://localhost:5176 >/dev/null 2>&1; then break; fi
  sleep 0.25
done
provision_acceptance_owner "http://localhost:18081"
FOCUSED_DISPOSABLE_ACCEPTANCE=1 FOCUSED_BACKEND_LOG="$task_work/backend.log" node "$repo/acceptance/focused-tasks/browser.cjs"
