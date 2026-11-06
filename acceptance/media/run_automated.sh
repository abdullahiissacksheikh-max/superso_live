#!/usr/bin/env bash
# Runs every automated Media check available on this machine and writes a
# summary with real exit codes to acceptance/media/.run/automated-<ts>.txt.
#
#   acceptance/media/run_automated.sh [--with-interop] [--only go|websdk|frontend|docs|flutter]...
#
# --with-interop installs @roamhq/wrtc (libwebrtc for Node) into
# acceptance/media/.tools and runs the Web SDK ↔ backend WebRTC interop test.
# Go integration/WebRTC tests need MEDIA_TEST_DATABASE_URL (a DISPOSABLE
# Postgres database); without it they are reported as SKIPPED, not passed.
# Nothing here publishes a package.
set -u
. "$(dirname "$0")/lib.sh"
WITH_INTEROP=0
ONLY=""
while [ $# -gt 0 ]; do
  case "$1" in
    --with-interop) WITH_INTEROP=1 ;;
    --only) shift; ONLY="$ONLY ${1:-}" ;;
    *) echo "unknown option: $1" >&2; exit 2 ;;
  esac
  shift
done
want() { [ -z "$ONLY" ] && return 0; case " $ONLY " in *" $1 "*) return 0 ;; esac; return 1; }
TS="$(date +%Y%m%d-%H%M%S)"
SUMMARY="$RUN_DIR/automated-$TS.txt"
DETAIL="$RUN_DIR/automated-$TS.log"
: >"$SUMMARY"; : >"$DETAIL"
fails=0

record() { # status name detail
  printf '%-8s %-58s %s\n' "$1" "$2" "${3:-}" | tee -a "$SUMMARY"
  [ "$1" = "FAIL" ] && fails=$((fails + 1))
  return 0
}
run() { # name dir command...
  local name="$1" dir="$2"; shift 2
  printf '\n===== %s (%s) — %s\n' "$name" "$dir" "$*" >>"$DETAIL"
  ( cd "$dir" && "$@" ) >>"$DETAIL" 2>&1
  local rc=$?
  if [ $rc -eq 0 ]; then record PASS "$name"; else record FAIL "$name" "exit $rc (see $DETAIL)"; fi
  return $rc
}

{ echo "Superso Media — automated verification $TS"; echo "host: $(uname -a)"; echo; } | tee -a "$SUMMARY"

if want go; then
head1 "Backend (Go)"
run "go build ./..."   "$REPO/backend" go build ./...
run "go vet ./..."     "$REPO/backend" go vet ./...
fmt_out="$(cd "$REPO/backend" && gofmt -l internal/modules/media)"
if [ -z "$fmt_out" ]; then record PASS "gofmt -l internal/modules/media"; else record FAIL "gofmt -l internal/modules/media" "$fmt_out"; fi
run "go test ./cmd/api (CORS policy vs SDK headers)" "$REPO/backend" go test ./cmd/api/... -count=1
if [ -n "${MEDIA_TEST_DATABASE_URL:-}" ]; then
  [ "$MEDIA_TEST_DATABASE_URL" = "$(env_value DATABASE_URL)" ] && { record FAIL "integration DB guard" "MEDIA_TEST_DATABASE_URL equals DATABASE_URL — refusing"; }
  if [ "$MEDIA_TEST_DATABASE_URL" != "$(env_value DATABASE_URL)" ]; then
    if [ $WITH_INTEROP -eq 1 ]; then
      if [ ! -d "$ACC_DIR/.tools/node_modules/@roamhq/wrtc" ]; then
        run "install @roamhq/wrtc (interop only)" "$ACC_DIR" npm install --no-save --prefix "$ACC_DIR/.tools" @roamhq/wrtc@0.10.0
      fi
      run "supersosdk CommonJS test build (for interop)" "$REPO/supersosdk" npm run pretest
      export MEDIA_JS_INTEROP_SDK="$REPO/supersosdk" MEDIA_JS_INTEROP_WRTC="$ACC_DIR/.tools/node_modules/@roamhq/wrtc"
    fi
    label="go test media+realtime (integration + WebRTC e2e)"
    [ $WITH_INTEROP -eq 1 ] && label="go test media+realtime (integration + WebRTC e2e + Web SDK interop)"
    run "$label" "$REPO/backend" \
      go test ./internal/modules/media/... ./internal/modules/realtime/... -p 1 -count=1 -v
    grep -E 'Web SDK interop: [0-9]+ checks passed|routes_dump_test.go.*media routes' "$DETAIL" | tail -2 | sed 's/^/         /' | tee -a "$SUMMARY"
    run "go test -race media+realtime" "$REPO/backend" go test ./internal/modules/media/... ./internal/modules/realtime/... -p 1 -count=1 -race
    run "go test auth access-token expiry (unit + integration)" "$REPO/backend" go test ./internal/modules/extauth/... ./internal/modules/auth/... ./internal/modules/apikey/... ./internal/modules/storage/... -p 1 -count=1 -v
    run "go test analytics (unit + integration)" "$REPO/backend" go test ./internal/modules/analytics/... -p 1 -count=1 -v
  fi
else
  run "go test media+realtime (unit only)" "$REPO/backend" go test ./internal/modules/media/... ./internal/modules/realtime/... -count=1
  run "go test auth access-token expiry (unit only)" "$REPO/backend" go test ./internal/modules/extauth/... ./internal/modules/auth/... ./internal/modules/apikey/... ./internal/modules/storage/... -count=1
  run "go test analytics (unit only)" "$REPO/backend" go test ./internal/modules/analytics/... -count=1
  record SKIPPED "Go integration / WebRTC e2e / interop / Auth expiry integration tests" "set MEDIA_TEST_DATABASE_URL to a disposable Postgres DB"
fi

fi

if want websdk; then
head1 "Web SDK (supersosdk)"
run "npm run build"     "$REPO/supersosdk" npm run build
run "npm run typecheck" "$REPO/supersosdk" npm run typecheck
run "npm test"          "$REPO/supersosdk" npm test
grep -E '^# (tests|pass|fail) ' "$DETAIL" | tail -3 | sed 's/^/         /' | tee -a "$SUMMARY"
run "npm pack --dry-run (contents check, no publish)" "$REPO/supersosdk" npm pack --dry-run

fi

if want frontend; then
head1 "Admin frontend + acceptance participant page"
run "frontend: npm run build (tsc -b && vite build)" "$REPO/frontend" npm run build
run "frontend: Media console action lifecycle tests (pending / confirmed / failure / stale reads)" "$REPO/frontend" sh -c 'rm -rf node_modules/.tmp/media-tests && node node_modules/typescript/bin/tsc -p tests/media && node node_modules/.tmp/media-tests/tests/media/actionRunner.test.js'
run "frontend: Auth settings access-token expiry tests (validation / payload / save lifecycle)" "$REPO/frontend" sh -c 'rm -rf node_modules/.tmp/auth-tests && node node_modules/typescript/bin/tsc -p tests/auth && node node_modules/.tmp/auth-tests/tests/auth/accessTokenExpiry.test.js'
run "frontend: API key form + project lifecycle tests" "$REPO/frontend" sh -c 'rm -rf node_modules/.tmp/api-keys-tests && node node_modules/typescript/bin/tsc -p tests/api-keys && node node_modules/.tmp/api-keys-tests/tests/api-keys/apiKeyForm.test.js'
run "frontend: Analytics model + navigation tests" "$REPO/frontend" sh -c 'rm -rf node_modules/.tmp/analytics-tests && node node_modules/typescript/bin/tsc -p tests/analytics && node node_modules/.tmp/analytics-tests/tests/analytics/analyticsModel.test.js && node node_modules/.tmp/analytics-tests/tests/analytics/navigation.test.js'
if [ ! -d "$ACC_DIR/.tools-ui/node_modules/jsdom" ] || [ ! -d "$ACC_DIR/.tools-ui/node_modules/esbuild" ]; then
  run "install jsdom + esbuild (Analytics UI tests only)" "$ACC_DIR" npm install --no-save --prefix "$ACC_DIR/.tools-ui" jsdom@25 esbuild@0.25
fi
run "frontend: Analytics page UI tests (jsdom: loading / data / empty / error / partial / filters / pagination)" "$REPO/frontend" env UI_TOOLS="$ACC_DIR/.tools-ui/node_modules" node tests/analytics/ui/run_ui_tests.mjs
grep -E '^# (tests|pass|fail) ' "$DETAIL" | tail -3 | sed 's/^/         /' | tee -a "$SUMMARY"
run "participant: tsc --noEmit" "$REPO" node frontend/node_modules/typescript/bin/tsc -p acceptance/media/web-participant/tsconfig.json
run "participant: vite build"   "$REPO" node frontend/node_modules/vite/bin/vite.js build --config acceptance/media/web-participant/vite.config.mjs
# The media-state control lifecycle (mic, camera, host mute, screen share) now
# ships in supersosdk (src/media/controls.ts); its tests run in `npm test` above.
fi

if want docs; then
head1 "Contract inventories, docs and matrices (generated from source)"
if command -v python3 >/dev/null; then
  T="$REPO/docs/internal/tools/media"
  before="$(cat "$REPO/docs/media.md" "$REPO/docs/internal/media-api-matrix.md" "$REPO/docs/internal/media-event-matrix.md" | shasum | awk '{print $1}')"
  run "gen_media_doc.py (route coverage)" "$T" python3 gen_media_doc.py "$REPO" "$RUN_DIR/media_spec.json"
  run "dart_route_parity.py (Flutter ↔ backend routes)" "$T" python3 dart_route_parity.py "$REPO" dart_owners.json
  (cd "$REPO/supersosdk" && npm run pretest >/dev/null 2>&1 && node -e "const {CASES}=require('./.test-build/tests/media-contract.test.js');require('fs').writeFileSync('../docs/internal/tools/media/js_cases.json',JSON.stringify(CASES.map(c=>({id:c.id,method:c.method,path:c.path}))))") >>"$DETAIL" 2>&1
  run "gen_matrices.py (API + event matrices)" "$T" python3 gen_matrices.py "$REPO" "$RUN_DIR/media_spec.json"
  run "frontend_route_parity.py (Admin frontend ↔ admin routes)" "$T" python3 frontend_route_parity.py "$REPO"
  run "schema_parity.py (request/response fields: Web SDK, Flutter SDK, Admin frontend ↔ Go DTOs)" "$T" python3 schema_parity.py "$REPO"
  grep -E 'web-sdk request bodies|flutter request bodies|model/interface pairs|schema parity' "$DETAIL" | tail -4 | sed 's/^/         /' | tee -a "$SUMMARY"
  grep -E 'api matrix:|routes without|event matrix:|events not asserted' "$DETAIL" | tail -4 | sed 's/^/         /' | tee -a "$SUMMARY"
  after="$(cat "$REPO/docs/media.md" "$REPO/docs/internal/media-api-matrix.md" "$REPO/docs/internal/media-event-matrix.md" | shasum | awk '{print $1}')"
  if [ "$before" = "$after" ]; then record PASS "generated docs/matrices: no drift"; else record FAIL "generated docs/matrices: DRIFT" "regenerated output differs from the committed files — review and commit"; fi
else
  record SKIPPED "doc/matrix generators" "python3 not found"
fi

fi

if want flutter; then
head1 "Flutter SDK"
if command -v flutter >/dev/null; then
  run "flutter pub get (SDK)"       "$REPO/superso_flutter_sdk" flutter pub get
  run "dart analyze lib test (SDK)" "$REPO/superso_flutter_sdk" dart analyze --no-fatal-warnings lib test
  run "flutter test (SDK)"          "$REPO/superso_flutter_sdk" flutter test --no-pub --reporter expanded
  grep -E 'All tests passed|Some tests failed' "$DETAIL" | tail -1 | sed 's/^/         /' | tee -a "$SUMMARY"
  run "flutter pub get (participant app)"  "$ACC_DIR/flutter_participant" flutter pub get
  run "flutter analyze (participant app)"  "$ACC_DIR/flutter_participant" flutter analyze --no-fatal-infos --no-pub
  run "flutter test (participant app)"     "$ACC_DIR/flutter_participant" flutter test --no-pub --reporter expanded
  ( cd "$REPO/superso_flutter_sdk" && flutter pub publish --dry-run ) >>"$DETAIL" 2>&1
  rc=$?
  if [ $rc -eq 0 ]; then record PASS "flutter pub publish --dry-run (no upload)"
  elif grep -q 'checked-in files are modified in git' "$DETAIL"; then record WARN "flutter pub publish --dry-run" "only warning: uncommitted files — commit before publishing"
  else record FAIL "flutter pub publish --dry-run" "exit $rc (see $DETAIL)"; fi
else
  record SKIPPED "Flutter SDK analyze/test, participant analyze" "flutter not on PATH"
fi

fi

echo | tee -a "$SUMMARY"
if [ "$fails" -eq 0 ]; then ok "No failures. Summary: $SUMMARY"; else err "$fails failing step(s). Summary: $SUMMARY  Detail: $DETAIL"; fi
exit "$fails"
