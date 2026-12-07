#!/usr/bin/env bash
# Local Development and Staging runner. Never targets Production.
# Usage: local/superso-local.sh start|stop|restart|status|logs development|staging|all
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
RUN="$ROOT/.run/local"   # ignored by Git
mkdir -p "$RUN"; chmod 700 "$RUN"

settings() {
  case "$1" in
    development) ENVFILE=.env;         API=8080; WEB=5173 ;;
    staging)     ENVFILE=.env.staging; API=8081; WEB=5174 ;;
    *) echo "unknown environment: $1" >&2; exit 2 ;;
  esac
}
listening() { lsof -nP -iTCP:"$1" -sTCP:LISTEN >/dev/null 2>&1; }
alive() { [ -f "$RUN/$1.pid" ] && kill -0 "$(cat "$RUN/$1.pid")" 2>/dev/null; }

start_one() {
  local stage=$1; settings "$stage"
  [ -f "$ROOT/backend/$ENVFILE" ] || { echo "$stage: backend/$ENVFILE is missing; not starting" >&2; exit 1; }
  for p in "$API" "$WEB"; do
    if listening "$p"; then echo "$stage: port $p is already in use; not starting" >&2; exit 1; fi
  done
  echo "$stage: building backend"
  (cd "$ROOT/backend" && go build -o "$RUN/api-$stage" ./cmd/api)
  set -m   # each service gets its own process group, so stop only ends ours
  # env -i: nothing exported in the calling shell can redirect the database.
  (cd "$ROOT/backend" && exec env -i HOME="$HOME" PATH="$PATH" LANG=C bash -c '
      set -ae; . "./$1"; set +a
      [ "$APP_ENV" = "$2" ] || { echo "APP_ENV in $1 is not $2" >&2; exit 1; }
      [ "$PORT" = "$3" ] || { echo "PORT in $1 is not $3" >&2; exit 1; }
      [ -n "${DATABASE_EXPECTED_HOST:-}" ] && [ -n "${DATABASE_URL:-}" ] || { echo "database settings missing in $1" >&2; exit 1; }
      case "${BIND_ADDRESS:-}" in 127.0.0.1|::1|localhost) ;; *) echo "BIND_ADDRESS in $1 must be a loopback address" >&2; exit 1 ;; esac
      exec "$4"' _ "$ENVFILE" "$stage" "$API" "$RUN/api-$stage") >>"$RUN/$stage-api.log" 2>&1 &
  echo $! >"$RUN/$stage-api.pid"
  (cd "$ROOT/frontend" && VITE_API_URL="http://localhost:$API/api/v1" exec npm run dev -- --host localhost --port "$WEB" --strictPort) >>"$RUN/$stage-web.log" 2>&1 </dev/null &
  echo $! >"$RUN/$stage-web.pid"
  set +m
  for _ in $(seq 1 180); do
    if curl -fsS --max-time 5 "http://localhost:$API/ready" >/dev/null 2>&1 && curl -fsS --max-time 5 "http://localhost:$WEB/" >/dev/null 2>&1; then
      echo "$stage: ready  frontend http://localhost:$WEB  backend http://localhost:$API"; return 0
    fi
    alive "$stage-api" || { echo "$stage: backend exited; see $RUN/$stage-api.log" >&2; return 1; }
    sleep 1
  done
  echo "$stage: not ready after 180s; see $RUN/$stage-*.log" >&2; return 1
}
stop_one() {
  local stage=$1; settings "$stage"
  for part in api web; do
    if alive "$stage-$part"; then
      kill -TERM -- "-$(cat "$RUN/$stage-$part.pid")" 2>/dev/null || true
      for _ in $(seq 1 50); do alive "$stage-$part" || break; sleep .2; done
      echo "$stage: stopped $part"
    else echo "$stage: $part not running"; fi
    rm -f "$RUN/$stage-$part.pid"
  done
}
status_one() {
  local stage=$1; settings "$stage"
  printf '%s backend  http://localhost:%s  health=%s ready=%s\n' "$stage" "$API" \
    "$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 "http://localhost:$API/health" || true)" \
    "$(curl -s -o /dev/null -w '%{http_code}' --max-time 15 "http://localhost:$API/ready" || true)"
  printf '%s frontend http://localhost:%s  http=%s\n' "$stage" "$WEB" \
    "$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 "http://localhost:$WEB/" || true)"
}

action=${1:-}; target=${2:-}
[ -n "$action" ] && [ -n "$target" ] || { echo "usage: $0 start|stop|restart|status|logs development|staging|all" >&2; exit 2; }
if [ "$target" = all ]; then stages="development staging"; else settings "$target"; stages="$target"; fi
for s in $stages; do
  case "$action" in
    start) start_one "$s" ;;
    stop) stop_one "$s" ;;
    restart) stop_one "$s"; start_one "$s" ;;
    status) status_one "$s" ;;
    logs) echo "== $s"; tail -n 60 "$RUN/$s-api.log" "$RUN/$s-web.log" 2>/dev/null || true ;;
    *) echo "unknown action: $action" >&2; exit 2 ;;
  esac
done
