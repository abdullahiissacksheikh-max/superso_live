#!/usr/bin/env bash
# Local Development and Staging runner. Never targets Production.
# Usage: local/superso-local.sh ACTION development|staging|all [--workers none|NAME,...] [--candidate ABSOLUTE_RUN_EXECUTABLE]
# preflight runs only the foreground backend --preflight mode; --workers is not accepted.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd -P)"
RUN="$ROOT/.run/local"   # ignored by Git
WORKERS=""; WORKERS_SET=no; CANDIDATE=""; CANDIDATE_SHA=""

settings() {
  case "$1" in
    development) ENVFILE=.env;         API=8080; WEB=5173 ;;
    staging)     ENVFILE=.env.staging; API=8081; WEB=5174 ;;
    *) echo "unknown environment; choose development, staging or all" >&2; exit 2 ;;
  esac
}
listening() { lsof -nP -iTCP:"$1" -sTCP:LISTEN >/dev/null 2>&1; }
alive() { [ -f "$RUN/$1.pid" ] && kill -0 "$(cat "$RUN/$1.pid")" 2>/dev/null; }
invalid() { echo "$1" >&2; exit 2; }
validate_workers() {
  local names=$1 name seen=,
  [ "$names" = none ] && return 0
  case "$names" in ""|,*|*,|*,,*|*[!a-z_,]*) invalid "invalid worker selection" ;; esac
  local -a selected
  IFS=, read -r -a selected <<< "$names"
  for name in "${selected[@]}"; do
    case "$name" in management|infrastructure|notification_queue|notification_schedule|media_sweeper) ;; *) invalid "invalid worker selection" ;; esac
    case "$seen" in *",$name,"*) invalid "duplicate worker selection" ;; esac
    seen="$seen$name,"
  done
}
candidate_sha() { shasum -a 256 "$CANDIDATE" 2>/dev/null | awk '{print $1}'; }
validate_candidate() {
  case "$1" in /*) ;; *) invalid "candidate must be an absolute workspace .run executable" ;; esac
  [ -f "$1" ] && [ -x "$1" ] || invalid "candidate must be an existing executable file"
  CANDIDATE=$(realpath "$1" 2>/dev/null) || invalid "candidate path cannot be resolved"
  case "$CANDIDATE" in "$ROOT/.run/"*) ;; *) invalid "candidate must resolve inside workspace .run" ;; esac
  [ -f "$CANDIDATE" ] && [ -x "$CANDIDATE" ] || invalid "candidate must be an existing executable file"
  CANDIDATE_SHA=$(candidate_sha) || invalid "candidate checksum failed"
  [[ "$CANDIDATE_SHA" =~ ^[0-9a-f]{64}$ ]] || invalid "candidate checksum failed"
}
require_envfile() {
  [ -f "$ROOT/backend/$ENVFILE" ] || { echo "$1: backend/$ENVFILE is missing; not starting" >&2; exit 1; }
}
select_binary() {
  local stage=$1
  SELECTED_BINARY="$RUN/api-$stage"
  if [ -n "$CANDIDATE" ]; then
    [ -f "$CANDIDATE" ] && [ -x "$CANDIDATE" ] && [ "$(realpath "$CANDIDATE" 2>/dev/null)" = "$CANDIDATE" ] && [ "$(candidate_sha)" = "$CANDIDATE_SHA" ] || invalid "candidate changed after validation; not starting"
    SELECTED_BINARY="$CANDIDATE"
    echo "$stage: candidate sha256 $CANDIDATE_SHA"
  else
    echo "$stage: building backend"
    (cd "$ROOT/backend" && "$ROOT/local/go.sh" build -o "$SELECTED_BINARY" ./cmd/api)
  fi
}
# Invoke only inside a subshell so exec preserves startup process-group ownership
# and foreground preflight cannot alter the runner's working directory.
backend_child() {
  local stage=$1 binary=$2; shift 2
  settings "$stage"
  cd "$ROOT/backend"
  # env -i: nothing exported in the calling shell can redirect the database.
  exec env -i HOME="$HOME" PATH="$PATH" LANG=C bash -c '
      set -ae; . "./$1"; set +a
      [ "$APP_ENV" = "$2" ] || { echo "APP_ENV in $1 is not $2" >&2; exit 1; }
      [ "$PORT" = "$3" ] || { echo "PORT in $1 is not $3" >&2; exit 1; }
      [ -n "${DATABASE_EXPECTED_HOST:-}" ] && [ -n "${DATABASE_URL:-}" ] || { echo "database settings missing in $1" >&2; exit 1; }
      case "${BIND_ADDRESS:-}" in 127.0.0.1|::1|localhost) ;; *) echo "BIND_ADDRESS in $1 must be a loopback address" >&2; exit 1 ;; esac
      if [ "$6" = yes ]; then export SUPERSO_BACKGROUND_WORKERS="$5"; fi
      binary=$4; shift 6
      exec "$binary" "$@"' _ "$ENVFILE" "$stage" "$API" "$binary" "$WORKERS" "$WORKERS_SET" "$@"
}
require_preflight_capability() {
  local stage=$1 binary sha size
  binary=$(realpath "$SELECTED_BINARY" 2>/dev/null) || invalid "preflight executable cannot be resolved"
  case "$binary" in "$ROOT/.run/"*) ;; *) invalid "preflight executable must resolve inside workspace .run" ;; esac
  [ -f "$binary" ] && [ -x "$binary" ] || invalid "preflight executable is not an executable file"
  # Bound the static marker scan; no candidate is executed to discover support.
  size=$(stat -f%z "$binary" 2>/dev/null || stat -c%s "$binary" 2>/dev/null) || invalid "preflight executable size unavailable"
  [[ "$size" =~ ^[0-9]+$ ]] && [ "$size" -le 536870912 ] || invalid "preflight executable exceeds static scan limit"
  sha=$(shasum -a 256 "$binary" 2>/dev/null | awk '{print $1}') || invalid "preflight executable checksum failed"
  [[ "$sha" =~ ^[0-9a-f]{64}$ ]] || invalid "preflight executable checksum failed"
  if [ -n "$CANDIDATE" ]; then
    [ "$binary" = "$CANDIDATE" ] && [ "$sha" = "$CANDIDATE_SHA" ] || invalid "candidate changed after validation; not starting"
  else
    echo "$stage: candidate sha256 $sha"
  fi
  LC_ALL=C grep -aFq -- 'SUPERSO_STAGE_PREFLIGHT_READONLY_V1' "$binary" 2>/dev/null || invalid "candidate lacks read-only preflight capability; not executing"
  SELECTED_BINARY="$binary"
}
preflight_one() {
  local stage=$1; settings "$stage"
  require_envfile "$stage"
  select_binary "$stage"
  require_preflight_capability "$stage"
  (backend_child "$stage" "$SELECTED_BINARY" --preflight)
}

start_one() {
  local stage=$1; settings "$stage"
  require_envfile "$stage"
  for p in "$API" "$WEB"; do
    if listening "$p"; then echo "$stage: port $p is already in use; not starting" >&2; exit 1; fi
  done
  select_binary "$stage"
  set -m   # each service gets its own process group, so stop only ends ours
  (backend_child "$stage" "$SELECTED_BINARY") >>"$RUN/$stage-api.log" 2>&1 &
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
[ -n "$action" ] && [ -n "$target" ] || invalid "usage: runner start|stop|restart|status|logs|preflight development|staging|all [--workers none|NAME,...] [--candidate ABSOLUTE_RUN_EXECUTABLE]"
case "$action" in start|stop|restart|status|logs|preflight) ;; *) invalid "unknown action" ;; esac
if [ "$target" = all ]; then stages="development staging"; else settings "$target"; stages="$target"; fi
shift 2
while [ "$#" -gt 0 ]; do
  case "$action" in start|restart|preflight) ;; *) invalid "startup options require start, restart or preflight" ;; esac
  case "$1" in
    --workers)
      case "$action" in start|restart) ;; *) invalid "workers option requires start or restart" ;; esac
      [ "$#" -ge 2 ] && [ "$WORKERS_SET" = no ] || invalid "worker option requires one value and cannot be repeated"
      validate_workers "$2"; WORKERS="$2"; WORKERS_SET=yes; shift 2 ;;
    --candidate)
      [ "$#" -ge 2 ] && [ -z "$CANDIDATE" ] || invalid "candidate option requires one value and cannot be repeated"
      validate_candidate "$2"; shift 2 ;;
    *) invalid "unknown startup option" ;;
  esac
done
if [ "$action" != preflight ] || [ -z "$CANDIDATE" ]; then mkdir -p "$RUN"; chmod 700 "$RUN"; fi
for s in $stages; do
  case "$action" in
    start) start_one "$s" ;;
    stop) stop_one "$s" ;;
    restart) stop_one "$s"; start_one "$s" ;;
    status) status_one "$s" ;;
    logs) echo "== $s"; tail -n 60 "$RUN/$s-api.log" "$RUN/$s-web.log" 2>/dev/null || true ;;
    preflight) preflight_one "$s" ;;
    *) echo "unknown action: $action" >&2; exit 2 ;;
  esac
done
