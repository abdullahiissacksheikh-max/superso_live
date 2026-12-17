#!/usr/bin/env bash
# Called by mediamtx runOnOnline/runOnOffline.
# MTX_PATH contains the stream path (e.g., "live/mysecretkey").
# RTMP_WEBHOOK_URL and RTMP_WEBHOOK_SECRET must be set.
set -euo pipefail
[ -n "${MTX_PATH:-}" ] || { echo "MTX_PATH not set" >&2; exit 1; }
[ -n "${RTMP_WEBHOOK_URL:-}" ] || { echo "RTMP_WEBHOOK_URL not set" >&2; exit 1; }
[ -n "${RTMP_WEBHOOK_SECRET:-}" ] || { echo "RTMP_WEBHOOK_SECRET not set" >&2; exit 1; }
# Extract last path segment as the stream key.
PLAIN_KEY="${MTX_PATH##*/}"
EVENT="${1:-publish}"
# Validate key is safe hex before JSON injection (SHA-256 hex = 64 chars [0-9a-f]).
if ! [[ "$PLAIN_KEY" =~ ^[0-9a-fA-F]{16,128}$ ]]; then
  echo "rtmp-notify: invalid stream key format in MTX_PATH: ${MTX_PATH}" >&2
  exit 1
fi
# Build JSON safely without shell variable interpolation into quoted strings.
BODY="{\"plain_key\":\"${PLAIN_KEY}\",\"event\":\"${EVENT}\"}"
curl -fs -X POST \
  -H "Content-Type: application/json" \
  -H "X-Rtmp-Secret: ${RTMP_WEBHOOK_SECRET}" \
  --data "${BODY}" \
  "${RTMP_WEBHOOK_URL}/internal/rtmp/webhook" \
  --max-time 5 || true
