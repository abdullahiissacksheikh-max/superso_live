#!/usr/bin/env bash
# Rebind only test path literals to the dedicated disposable checkout.
# Keep original ports, database identities, tests and socket-only guards intact.
set -euo pipefail
# Before building any fixture or forking database and package tools.
unset LIVE_PROVIDERS API_KEY GPT_MODEL DEEPSEEK_API_KEY DEEPSEEK_MODEL CLOUD_NAME UPLOAD_PRESET \
    AFRICAS_TALKING_API_KEY AFRICAS_TALKING_USERNAME AFRICAS_TALKING_CALLER_ID AFRICAS_TALKING_SANDBOX
root=$(cd "$(dirname "$0")/../.." && pwd -P)
cd "$root"
if [[ "${MEDIA_NATIVE_INTEROP:-0}" == 1 ]]; then
 [[ "${MEDIA_BROWSER_INTEROP:-0}" == 1 && -r superso_flutter_sdk/.dart_tool/package_config.json ]] && command -v dart >/dev/null || {
  echo "Native Media requires MEDIA_BROWSER_INTEROP=1, Dart and resolved Flutter SDK dependencies" >&2
  exit 1
 }
fi
base="$root/.run/p10"
[[ "$root" == "$HOME/Desktop/superso_final_integration" && ! -e "$base" ]] || {
 echo "Requires a fresh Core checkout without an existing .run/p10" >&2; exit 1; }
umask 077
mkdir -p "$root/.run/functions" "$base/socket" "$base/overlay"
export PGHOST="$base/socket" PGPORT=55510 PGUSER=postgres PGDATABASE=postgres
initdb -D "$base/pg" --no-locale -E UTF8 -U postgres -A trust >"$base/init.log"
pg_ctl -D "$base/pg" -l "$base/server.log" -o "-k $PGHOST -p 55510 -c listen_addresses='' " start
trap 'pg_ctl -D "$base/pg" -m fast stop' EXIT
for db in prog10_security prog15_authz prog11_auth prog12_coordinator prog12_core prog13_collections prog13_rules prog14_indexes; do
 createdb "$db"
done
python3 -I - <<'PY'
from pathlib import Path
import json
base=Path.cwd()/'.run/p10/overlay'
out={}
for file in Path('backend').rglob('*.go'):
 if not (file.name.endswith('_test.go') or file.name=='postgres_fixture.go'):continue
 src=file.read_text()
 if 'p10' not in src and '/superso_live/.run/' not in src:continue
 if 'wrtc-qualification' in src:continue
 new=src.replace('/superso_live/.run/','/superso_final_integration/.run/').replace('%2Fsuperso_live%2F.run','%2Fsuperso_final_integration%2F.run').replace('/Desktop/superso_live"', '/Desktop/superso_final_integration"')
 if src!=new:
  dest=base/file
  dest.parent.mkdir(exist_ok=True,parents=True)
  dest.write_text(new)
  out[str(file.resolve())]=str(dest)
(base/'overlay.json').write_text(json.dumps({'Replace':out}))
print('fixture overlay paths',len(out))
PY
clients="${SUPERSO_STORAGE_CLIENTS:-${REQUIRE_ALL_TESTS:-0}}"
if [[ "$clients" == 1 ]]; then
 (cd supersosdk && npm run build)
fi
s3=()
if [[ -x .run/core/bin/minio ]]; then
 export MINIO_ROOT_USER="$(openssl rand -hex 10)" MINIO_ROOT_PASSWORD="$(openssl rand -hex 24)"
 MINIO_BROWSER=off MINIO_UPDATE=off .run/core/bin/minio server "$base/objects" --address 127.0.0.1:19142 >/dev/null 2>&1 &
 pid=$!
 trap 'kill "$pid" || true; wait "$pid" || true; pg_ctl -D "$base/pg" -m fast stop' EXIT
 sleep 3
 kill -0 "$pid"
 s3=(S3_QUAL_ENDPOINT=http://127.0.0.1:19142 S3_QUAL_ACCESS_KEY="$MINIO_ROOT_USER" S3_QUAL_SECRET_KEY="$MINIO_ROOT_PASSWORD")
fi
env -i MEDIA_NATIVE_INTEROP="${MEDIA_NATIVE_INTEROP:-0}" MEDIA_TEST_EDGE="${MEDIA_TEST_EDGE:-0}" MEDIA_TEST_CLIENTS="${MEDIA_TEST_CLIENTS:-0}" MEDIA_BROWSER_INTEROP="${MEDIA_BROWSER_INTEROP:-0}" LC_ALL=en_US.UTF-8 LANG=en_US.UTF-8 ${s3[@]+"${s3[@]}"} SUPERSO_STORAGE_CLIENTS="$clients" REQUIRE_ALL_TESTS="${REQUIRE_ALL_TESTS:-0}" SUPERSO_DASHBOARD_BROWSER="${SUPERSO_DASHBOARD_BROWSER:-${REQUIRE_ALL_TESTS:-0}}" UI_TOOLS="${UI_TOOLS:-$root/.run/ui-tools/node_modules}" SUPERSO_CATALOG_DRILL=1 PATH="$PATH" HOME="$HOME" TMPDIR="${TMPDIR:-/tmp}" GOFLAGS="-overlay=$base/overlay/overlay.json" GOPROXY=off \
 P10_SOCKET="$PGHOST" PURGE_SOCKET="$PGHOST" OUT="$base/results" bash local/qualify-backend.sh
