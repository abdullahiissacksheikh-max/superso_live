#!/usr/bin/env bash
# Shared helpers for the Media acceptance scripts. Portable to macOS bash 3.2.

ACC_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO="$(cd "$ACC_DIR/../.." && pwd)"
RUN_DIR="$ACC_DIR/.run"
mkdir -p "$RUN_DIR"

# Typical install locations (Finder-launched shells have a minimal PATH).
export PATH="/usr/local/go/bin:/opt/homebrew/bin:/opt/homebrew/opt/go/bin:/usr/local/bin:$HOME/go/bin:$HOME/flutter/bin:$HOME/development/flutter/bin:$HOME/fvm/default/bin:$PATH"

BACKEND_PORT="${PORT:-8080}"
ADMIN_PORT=5173        # admin frontend (vite default; in the backend CORS allow-list)
PARTICIPANT_PORT=5174  # acceptance participant (in the backend CORS allow-list)

if [ -t 1 ]; then
  C_OK=$'\033[32m'; C_WARN=$'\033[33m'; C_ERR=$'\033[31m'; C_H=$'\033[1;34m'; C_0=$'\033[0m'
else
  C_OK=""; C_WARN=""; C_ERR=""; C_H=""; C_0=""
fi
ok()   { printf '%s✓%s %s\n' "$C_OK" "$C_0" "$*"; }
warn() { printf '%s!%s %s\n' "$C_WARN" "$C_0" "$*"; }
err()  { printf '%s✗%s %s\n' "$C_ERR" "$C_0" "$*"; }
head1(){ printf '\n%s▸ %s%s\n' "$C_H" "$*" "$C_0"; }

# env_value KEY — value from the environment, else from backend/.env (never printed).
env_value() {
  local key="$1" v
  v="$(printenv "$key" 2>/dev/null || true)"
  if [ -z "$v" ] && [ -f "$REPO/backend/.env" ]; then
    v="$(grep -E "^[[:space:]]*${key}=" "$REPO/backend/.env" | tail -1 | sed -E "s/^[[:space:]]*${key}=//; s/^[\"']//; s/[\"']$//")"
  fi
  printf '%s' "$v"
}

port_in_use() { lsof -nP -iTCP:"$1" -sTCP:LISTEN >/dev/null 2>&1; }

wait_http() { # url seconds
  local url="$1" secs="$2" i=0
  while [ "$i" -lt "$secs" ]; do
    curl -fsS -o /dev/null "$url" 2>/dev/null && return 0
    sleep 1; i=$((i + 1))
  done
  return 1
}
