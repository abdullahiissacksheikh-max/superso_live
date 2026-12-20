#!/bin/bash
set -euo pipefail
umask 077
[[ $1 =~ ^[0-9a-f]{40}$ && ! -e "$2" && $2 = /* ]]
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
git archive "$1" frontend | tar -xf - -C "$work"
cd "$work/frontend"
test -z "$(find . -name '.env*' ! -name '*.example' -print)"
env -i HOME="$HOME" PATH="$PATH" npm_config_userconfig=/dev/null npm_config_globalconfig="$work/empty" npm ci --offline --ignore-scripts --no-fund --no-audit
env -i HOME="$HOME" PATH="$PATH" npm_config_userconfig=/dev/null npm_config_globalconfig="$work/empty" VITE_API_URL=/api/v1 VITE_FUNCTIONS_ENABLED=true VITE_STORAGE_ENABLED=false npm run build
test -s dist/index.html
if grep -rqF 'https://api.superso.live' dist; then
  echo 'production API reference in staging assets' >&2
  exit 1
fi
mv dist "$2"
