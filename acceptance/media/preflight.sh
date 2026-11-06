#!/usr/bin/env bash
# Preflight for the Media acceptance run: tools, configuration, ports, SDK
# versions. Read-only. Exit code = number of blocking problems.
set -u
. "$(dirname "$0")/lib.sh"
problems=0
block() { err "$*"; problems=$((problems + 1)); }

head1 "Tools"
if command -v go >/dev/null; then
  need="$(grep -E '^go [0-9]' "$REPO/backend/go.mod" | awk '{print $2}')"
  ok "go: $(go version | awk '{print $3}') (go.mod requires go $need)"
else block "go not found (needed to run the backend)"; fi
if command -v node >/dev/null; then
  nv="$(node -v)"; major="${nv#v}"; major="${major%%.*}"
  if [ "$major" -ge 22 ]; then ok "node: $nv"; else warn "node $nv — Node 22+ is needed for the optional WebRTC interop test"; fi
else block "node not found (needed for the admin frontend and the participant page)"; fi
command -v npm >/dev/null && ok "npm: $(npm -v)" || block "npm not found"
command -v curl >/dev/null && ok "curl present" || block "curl not found"
command -v lsof >/dev/null && ok "lsof present" || warn "lsof not found — port checks skipped"
command -v python3 >/dev/null && ok "python3: $(python3 --version 2>&1 | awk '{print $2}') (doc/matrix generators)" || warn "python3 not found — doc/matrix drift checks will be skipped"
if command -v flutter >/dev/null; then ok "flutter: $(flutter --version 2>/dev/null | head -1)"; else warn "flutter not found — Flutter checks and the Flutter participant will be skipped"; fi

head1 "Backend configuration (backend/.env or environment — values are not printed)"
db="$(env_value DATABASE_URL)"; jwt="$(env_value JWT_SECRET)"
[ -n "$db" ] && ok "DATABASE_URL is set" || block "DATABASE_URL is not set (backend/.env)"
if [ -z "$jwt" ]; then block "JWT_SECRET is not set"; elif [ "${#jwt}" -lt 32 ]; then block "JWT_SECRET is shorter than 32 characters"; else ok "JWT_SECRET is set (${#jwt} chars)"; fi
ok "backend port: $BACKEND_PORT"
dbhost="$(printf '%s' "$db" | sed -E 's#^[a-z]+://([^@/]*@)?([^:/?]+).*#\2#')"
case "$dbhost" in
  localhost|127.0.0.1|::1|"") ok "DATABASE_URL host is local ($dbhost)";;
  *) warn "DATABASE_URL points at a REMOTE host ($dbhost). Confirm it is a development database, not production; otherwise export DATABASE_URL=<local dev db> first.";;
esac
warn "The acceptance run creates end users and sessions in the DATABASE_URL database. Point DATABASE_URL at a development database (export DATABASE_URL=… before running) if backend/.env targets production."
tdb="$(printenv MEDIA_TEST_DATABASE_URL 2>/dev/null || true)"
if [ -z "$tdb" ]; then
  warn "MEDIA_TEST_DATABASE_URL not set — Go integration/WebRTC tests will SKIP. Set it to a DISPOSABLE Postgres database to run them."
elif [ "$tdb" = "$db" ]; then
  block "MEDIA_TEST_DATABASE_URL equals DATABASE_URL — the integration suite must use a disposable database"
else ok "MEDIA_TEST_DATABASE_URL is set (disposable integration database)"; fi

head1 "Dependencies installed"
if [ ! -d "$REPO/frontend/node_modules/vite" ]; then
  block "frontend/node_modules missing — run: (cd frontend && npm ci)"
elif (cd "$REPO/frontend" && node -e "require('rolldown')" >/dev/null 2>&1); then
  ok "frontend/node_modules present and Vite's native binding loads on $(uname -s)/$(uname -m)"
else
  block "frontend/node_modules was installed for another platform or is corrupted (Vite's native rolldown binding does not load here) — run: (cd frontend && npm ci)"
fi
[ -d "$REPO/supersosdk/node_modules/typescript" ] && ok "supersosdk/node_modules (typescript) present" || block "supersosdk/node_modules missing — run: (cd supersosdk && npm ci)"

head1 "Ports"
for p in "$BACKEND_PORT" "$ADMIN_PORT" "$PARTICIPANT_PORT"; do
  if port_in_use "$p"; then block "port $p is already in use (run acceptance/media/stop.sh or free it)"; else ok "port $p free"; fi
done

head1 "SDK versions (must agree; neither is published by these scripts)"
jsv="$(node -p "require('$REPO/supersosdk/package.json').version" 2>/dev/null)"
dv="$(grep -E '^version:' "$REPO/superso_flutter_sdk/pubspec.yaml" | awk '{print $2}')"
[ "$jsv" = "$dv" ] && ok "supersosdk $jsv == superso_flutter_sdk $dv" || block "version mismatch: supersosdk $jsv vs superso_flutter_sdk $dv"
grep -q "^## $jsv" "$REPO/supersosdk/CHANGELOG.md" && ok "supersosdk CHANGELOG has ## $jsv" || block "supersosdk CHANGELOG lacks ## $jsv"
grep -q "^## $dv" "$REPO/superso_flutter_sdk/CHANGELOG.md" && ok "superso_flutter_sdk CHANGELOG has ## $dv" || block "superso_flutter_sdk CHANGELOG lacks ## $dv"

echo
if [ "$problems" -eq 0 ]; then ok "Preflight passed"; else err "Preflight found $problems blocking problem(s)"; fi
exit "$problems"
