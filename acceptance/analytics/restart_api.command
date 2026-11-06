#!/bin/bash
# Controlled restart of the user's local Superso API so it serves the current
# source. It only stops the process listening on :8080 when it is verified to
# be `go run ./cmd/api` (or its built child) running from THIS repo's backend/
# directory; anything else is left alone and the script aborts.
# Then it starts the API with the repository's documented command
# (`cd backend && go run ./cmd/api`) in this Terminal window.
set -u
cd "$(dirname "$0")"
REPO="$(cd ../.. && pwd)"
BACKEND="$REPO/backend"
pid=$(lsof -tiTCP:8080 -sTCP:LISTEN 2>/dev/null | head -1)
if [ -n "$pid" ]; then
  cwd=$(lsof -a -p "$pid" -d cwd -Fn 2>/dev/null | sed -n 's/^n//p')
  ppid=$(ps -o ppid= -p "$pid" | tr -d ' ')
  pcmd=$(ps -o command= -p "$ppid")
  echo "Listener pid=$pid cwd=$cwd parent=$ppid ($pcmd)"
  if [ "$cwd" != "$BACKEND" ] || [ "$pcmd" != "go run ./cmd/api" ]; then
    echo "ABORT: the process on :8080 is not this repo's 'go run ./cmd/api'. Nothing was stopped."
    exit 1
  fi
  echo "Stopping stale API (pid $pid, parent $ppid)…"
  kill -TERM "$pid" "$ppid" 2>/dev/null
  for _ in $(seq 1 40); do lsof -tiTCP:8080 -sTCP:LISTEN >/dev/null 2>&1 || break; sleep 0.25; done
  if lsof -tiTCP:8080 -sTCP:LISTEN >/dev/null 2>&1; then echo "ABORT: port 8080 still busy."; exit 1; fi
fi
echo "Starting: cd $BACKEND && go run ./cmd/api"
cd "$BACKEND" && exec go run ./cmd/api
