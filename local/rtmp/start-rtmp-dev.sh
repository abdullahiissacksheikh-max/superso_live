#!/usr/bin/env bash
# Start mediamtx for local RTMP development/testing.
# Usage: RTMP_WEBHOOK_SECRET=<secret> local/rtmp/start-rtmp-dev.sh [backend_port]
# The backend port defaults to 8080.
set -euo pipefail
DIR="$(cd "$(dirname "$0")" && pwd)"
BACKEND_PORT="${1:-8080}"
export RTMP_WEBHOOK_URL="http://localhost:${BACKEND_PORT}"
export RTMP_WEBHOOK_SECRET="${RTMP_WEBHOOK_SECRET:-}"
if [ -z "$RTMP_WEBHOOK_SECRET" ]; then
  echo "RTMP_WEBHOOK_SECRET is required" >&2
  exit 1
fi
exec /opt/homebrew/opt/mediamtx/bin/mediamtx "$DIR/mediamtx-dev.yml"
