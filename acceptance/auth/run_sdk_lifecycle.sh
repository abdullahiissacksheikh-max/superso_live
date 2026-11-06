#!/bin/bash
# Web SDK access-token lifecycle against a REAL backend on a DISPOSABLE database.
#
#   MEDIA_TEST_DATABASE_URL=postgres://…disposable… acceptance/auth/run_sdk_lifecycle.sh
#
# - Refuses to run when MEDIA_TEST_DATABASE_URL is unset or equals the
#   DATABASE_URL in backend/.env.
# - Builds the backend and runs it from an empty temporary directory, so
#   backend/.env is NOT loaded; it gets the disposable database and a random,
#   throwaway JWT secret that is never printed.
# - Uses the local supersosdk source (CommonJS test build). Publishes nothing.
set -u
REPO="$(cd "$(dirname "$0")/../.." && pwd)"
DSN="${MEDIA_TEST_DATABASE_URL:-}"
[ -n "$DSN" ] || { echo "SKIPPED: set MEDIA_TEST_DATABASE_URL to a disposable Postgres database"; exit 3; }
ENV_DSN="$(grep -E '^DATABASE_URL=' "$REPO/backend/.env" 2>/dev/null | head -1 | cut -d= -f2- | sed -e 's/^"//' -e 's/"$//')"
[ "$DSN" != "$ENV_DSN" ] || { echo "REFUSED: MEDIA_TEST_DATABASE_URL equals DATABASE_URL in backend/.env"; exit 2; }

PORT="${AUTH_LIFECYCLE_PORT:-18080}"
WORK="$(mktemp -d)"
trap 'kill "$PID" 2>/dev/null; wait "$PID" 2>/dev/null; rm -rf "$WORK"' EXIT

(cd "$REPO/backend" && go build -o "$WORK/api" ./cmd/api) || { echo "FAIL: backend build"; exit 1; }
(cd "$REPO/supersosdk" && npm run pretest >/dev/null 2>&1) || { echo "FAIL: supersosdk test build"; exit 1; }

SECRET="$(head -c 48 /dev/urandom | base64 | tr -dc 'A-Za-z0-9' | head -c 48)"
(cd "$WORK" && env -i PATH="$PATH" HOME="$HOME" DATABASE_URL="$DSN" JWT_SECRET="$SECRET" PORT="$PORT" APP_ENV=development \
  ./api >"$WORK/backend.log" 2>&1) &
PID=$!
for _ in $(seq 1 120); do
  curl -fsS "http://127.0.0.1:$PORT/health" >/dev/null 2>&1 && break
  curl -sS -o /dev/null "http://127.0.0.1:$PORT/" 2>/dev/null && break
  sleep 0.5
done

SUPERSO_BASE="http://127.0.0.1:$PORT" SUPERSO_TEST_JWT_SECRET="$SECRET" node "$REPO/acceptance/auth/sdk_token_lifecycle.cjs"
rc=$?
[ $rc -eq 0 ] || { echo "--- backend log (last 40 lines) ---"; tail -40 "$WORK/backend.log"; }
exit $rc
