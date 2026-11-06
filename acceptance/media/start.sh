#!/usr/bin/env bash
# Starts, in order: backend API (built binary) → admin frontend → acceptance
# participant page. PIDs and logs go to acceptance/media/.run/. Stop with stop.sh.
set -u
. "$(dirname "$0")/lib.sh"

start_bg() { # name logfile command...
  local name="$1" logf="$2"; shift 2
  nohup "$@" >"$logf" 2>&1 &
  echo $! >"$RUN_DIR/$name.pid"
}

head1 "Backend API (port $BACKEND_PORT)"
if port_in_use "$BACKEND_PORT"; then err "port $BACKEND_PORT in use — run stop.sh first"; exit 1; fi
( cd "$REPO/backend" && go build -o "$RUN_DIR/api" ./cmd/api ) || { err "go build failed"; exit 1; }
# MEDIA_ICE_INCLUDE_LOOPBACK=true lets same-machine browsers reach the SFU (local development only).
( cd "$REPO/backend" && export MEDIA_ICE_INCLUDE_LOOPBACK="${MEDIA_ICE_INCLUDE_LOOPBACK:-true}" && start_bg backend "$RUN_DIR/backend.log" "$RUN_DIR/api" )
if wait_http "http://localhost:$BACKEND_PORT/health" 60; then ok "backend healthy: http://localhost:$BACKEND_PORT/health"
else err "backend did not become healthy — see $RUN_DIR/backend.log"; tail -20 "$RUN_DIR/backend.log"; exit 1; fi

head1 "Admin frontend (port $ADMIN_PORT)"
( cd "$REPO/frontend" && start_bg admin "$RUN_DIR/admin.log" node node_modules/vite/bin/vite.js --port "$ADMIN_PORT" --strictPort )
wait_http "http://localhost:$ADMIN_PORT/" 60 && ok "admin: http://localhost:$ADMIN_PORT/" || { err "admin frontend did not start — see $RUN_DIR/admin.log"; exit 1; }

head1 "Acceptance participant page (port $PARTICIPANT_PORT)"
( cd "$REPO" && start_bg participant "$RUN_DIR/participant.log" node frontend/node_modules/vite/bin/vite.js --config acceptance/media/web-participant/vite.config.mjs )
wait_http "http://localhost:$PARTICIPANT_PORT/" 60 && ok "participant: http://localhost:$PARTICIPANT_PORT/" || { err "participant page did not start — see $RUN_DIR/participant.log"; exit 1; }

echo
ok "All services running. Logs: $RUN_DIR/{backend,admin,participant}.log"
