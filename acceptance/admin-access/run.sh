#!/usr/bin/env bash
# Isolated real PostgreSQL + Chrome acceptance. Never points at application data.
set -euo pipefail
repo="$(cd "$(dirname "$0")/../.." && pwd)"
: "${UI_TOOLS:?Set UI_TOOLS to an absolute node_modules directory containing playwright}"
export PGHOST=/tmp PGPORT=5432
unset PGSERVICE PGSERVICEFILE PGHOSTADDR
task_db="superso_admin_acceptance_$(date +%s)_$$"
for task_port in 18083 5176; do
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
export DATABASE_URL="postgres:///$task_db?host=/tmp&port=5432"
export JWT_SECRET="$(openssl rand -hex 32)"
export API_KEY_ENCRYPTION_KEY="$(openssl rand -base64 32)"
export PORT=18083 APP_ENV=development
export ADMIN_ACCESS_OWNER_PASSWORD="$(openssl rand -hex 20)"
(cd "$task_work" && exec "$task_work/api") >"$task_work/backend.log" 2>&1 &
task_api_pid=$!
(
  cd "$repo/frontend"
  exec env VITE_API_URL=http://localhost:18083/api/v1 node node_modules/vite/bin/vite.js --host localhost --port 5176 --strictPort
) >"$task_work/frontend.log" 2>&1 &
task_ui_pid=$!
for task_attempt in {1..120}; do
  if curl -fsS http://localhost:18083/health >/dev/null 2>&1 && curl -fsS http://localhost:5176 >/dev/null 2>&1; then break; fi
  sleep 0.25
done
ADMIN_ACCESS_DISPOSABLE_ACCEPTANCE=1 ADMIN_ACCESS_DB="$task_db" ADMIN_ACCESS_BACKEND_LOG="$task_work/backend.log" ADMIN_ACCESS_WORK="$task_work" ADMIN_ACCESS_REPO="$repo" node "$repo/acceptance/admin-access/browser.cjs"

# Restart only this runner's disposable backend, with the same database.
if [ "${ADMIN_ACCESS_RACE:-0}" != 1 ]; then
  kill "$task_api_pid"
  wait "$task_api_pid" || true
  (cd "$task_work" && exec "$task_work/api") >>"$task_work/backend.log" 2>&1 &
  task_api_pid=$!
  for task_attempt in {1..120}; do
    if curl -fsS http://localhost:18083/health >/dev/null 2>&1; then break; fi
    sleep 0.25
  done
  node <<'JS'
(async () => {
 const base='http://localhost:18083/api/v1/admin';
 const login=email=>fetch(base+'/login',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({email,password:process.env.ADMIN_ACCESS_OWNER_PASSWORD})});
 const owner=await login('acceptance_owner@example.test');
 if(owner.status!==200)throw Error('Super Admin unavailable after restart');
 const {data:{token}}=await owner.json();
 const policy=await fetch(base+'/developer-login',{headers:{Authorization:'Bearer '+token}});
 if(policy.status!==200 || (await policy.json()).data.enabled!==false)throw Error('OFF did not persist across backend restart');
 const dev=await login('legacy@example.test');
 if(dev.status!==403 || (await dev.json()).error.code!=='DEVELOPER_LOGIN_DISABLED')throw Error('Developer login not blocked after restart');
 console.log('PASS actual backend restart retains OFF; owner login succeeds and developer login stays blocked');
})().catch(e=>{console.error(e.message);process.exitCode=1});
JS
fi
