#!/usr/bin/env bash
# Reproducible source fingerprint of the release candidate (uncommitted tree included).
set -euo pipefail
cd "$(dirname "$0")/.."
git ls-files -co --exclude-standard -z -- backend frontend/src frontend/vite.config.ts frontend/package-lock.json supersosdk/src superso_flutter_sdk/lib \
  | sort -z | xargs -0 shasum -a 256 | tee "${1:-/dev/null}" | shasum -a 256 | cut -d' ' -f1
