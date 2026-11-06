#!/usr/bin/env bash
# Independent, isolated real Chrome/PostgreSQL acceptance for repeatable API-key copy.
set -euo pipefail
repo="$(cd "$(dirname "$0")/../.." && pwd)"
: "${UI_TOOLS:?Set UI_TOOLS to an absolute node_modules directory containing playwright}"
export PGHOST=/tmp PGPORT=5432
unset PGSERVICE PGSERVICEFILE PGHOSTADDR
task_db="superso_copy_acceptance_$(date +%s)_$$"
for task_port in 18082 5176; do
  if lsof -tiTCP:"$task_port" -sTCP:LISTEN >/dev/null 2>&1; then
    echo "REFUSED: acceptance port $task_port is already in use"; exit 2
  fi
done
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
task_jwt_secret="$(openssl rand -hex 32)"
task_encryption_key="$(openssl rand -base64 32)"
(
  cd "$task_work"
  exec env DATABASE_URL="postgres:///$task_db?host=/tmp&port=5432" JWT_SECRET="$task_jwt_secret" API_KEY_ENCRYPTION_KEY="$task_encryption_key" PORT=18082 APP_ENV=development "$task_work/api"
) >"$task_work/backend.log" 2>&1 &
task_api_pid=$!
unset task_jwt_secret task_encryption_key
(
  cd "$repo/frontend"
  exec env VITE_API_URL=http://localhost:18082/api/v1 node node_modules/vite/bin/vite.js --host localhost --port 5176 --strictPort
) >"$task_work/frontend.log" 2>&1 &
task_ui_pid=$!
for task_attempt in {1..100}; do
  if curl -fsS http://localhost:18082/health >/dev/null 2>&1 && curl -fsS http://localhost:5176 >/dev/null 2>&1; then break; fi
  sleep 0.25
done
provision_acceptance_owner "http://localhost:18082"
API_COPY_DISPOSABLE_ACCEPTANCE=1 API_COPY_DB="$task_db" API_COPY_BACKEND_LOG="$task_work/backend.log" node "$repo/acceptance/api-key-copy/browser.cjs"
