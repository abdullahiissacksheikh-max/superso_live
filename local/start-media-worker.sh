#!/usr/bin/env bash
# Start the Superso media worker with Cloudinary credentials injected from Infisical.
# Usage: ./local/start-media-worker.sh [development|staging]
# Requires: Infisical CLI authenticated as the project owner profile.
set -euo pipefail

STAGE="${1:-development}"
DIR="$(cd "$(dirname "$0")" && pwd)"
REPO="$(cd "$DIR/.." && pwd)"
BINARY="$REPO/backend/bin/media-worker"
INFISICAL_PROFILE="abdullahiissacksheikh@gmail.com--personal-engineering-center-4b3-i"

if [ "$STAGE" = "staging" ]; then
  INFISICAL_ENV="staging"
  DB_VAR="MEDIA_WORKER_DATABASE_URL"
  APP_ENV="staging"
else
  INFISICAL_ENV="dev"
  DB_VAR="MEDIA_WORKER_DATABASE_URL"
  APP_ENV="development"
fi

echo "Building media-worker binary..."
(cd "$REPO/backend" && "$REPO/local/go.sh" build -o "$BINARY" ./cmd/media-worker/...)
echo "Binary built: $BINARY"

echo "Starting media-worker ($STAGE) with Cloudinary credentials from Infisical..."
exec unset TOKEN; unset INFISICAL_TOKEN; \
  INFISICAL_PROFILE="$INFISICAL_PROFILE" \
  infisical run \
    --env "$INFISICAL_ENV" \
    --path /cloudinary-storage \
    -- \
    env MEDIA_ICE_INCLUDE_LOOPBACK=true APP_ENV="$APP_ENV" \
    "$BINARY"
