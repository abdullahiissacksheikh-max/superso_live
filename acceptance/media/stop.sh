#!/usr/bin/env bash
# Stops everything start.sh launched and verifies the ports are free.
set -u
. "$(dirname "$0")/lib.sh"

for name in participant admin backend; do
  f="$RUN_DIR/$name.pid"
  [ -f "$f" ] || continue
  pid="$(cat "$f")"
  if kill -0 "$pid" 2>/dev/null; then
    kill "$pid" 2>/dev/null
    for _ in 1 2 3 4 5 6 7 8 9 10; do kill -0 "$pid" 2>/dev/null || break; sleep 0.5; done
    kill -0 "$pid" 2>/dev/null && kill -9 "$pid" 2>/dev/null
    ok "stopped $name (pid $pid)"
  else
    warn "$name (pid $pid) was not running"
  fi
  rm -f "$f"
done
for p in "$BACKEND_PORT" "$ADMIN_PORT" "$PARTICIPANT_PORT"; do
  if port_in_use "$p"; then warn "port $p is still in use by another process (not started by these scripts)"; else ok "port $p free"; fi
done
echo "Logs kept in $RUN_DIR (delete the folder to clean up)."
