#!/usr/bin/env bash
# shellcheck disable=SC2015  # say() always returns 0, so 'test && say PASS || say FAIL' is a safe if/else here
# host_health_readonly.sh: READ-ONLY production host health for final platform acceptance (ENG-048 Agent 07).
# The Master runs it as root on the production host after R2 is live:   bash host_health_readonly.sh [--self-test]
#
# It never starts, stops, restarts, reloads, edits or writes anything (no files, no locks, no SQL), never reads an
# env/key/credential file and never prints an environment value. Output: unit states, NRestarts, shas, HTTP codes.
# Each check prints "PASS|FAIL|WARN|INFO <check>: <facts>"; exit 0 only if there is no FAIL.
#
# Overrides (environment, optional):
#   EXPECTED_API_SHA   exe sha256 of the deployed API (default: R2 263f904d…, release 76efa23)
#   FUNCTIONS_UNITS    space-separated exact production Functions unit names (pin from the S2a/D3 run sheet);
#                      default: discover units matching FUNCTIONS_GLOBS, excluding staging (stg/staging) names
#   FUNCTIONS_GLOBS    default: 'superso-functions-* sfn-* superso-artifact-* superso-clamd* superso-authority* superso-observer*'
#   ALARM_GLOBS        default: 'superso-*alarm* superso-*expiry* superso-*renew* superso-owner-watch* superso-owner-refresh* superso-*stale*'
set -euo pipefail
export LC_ALL=C

UNIT=superso-owner.service
EXPECTED_API_SHA=${EXPECTED_API_SHA:-263f904d8dda7fda2288abdce245f91b07958216da9596fe1e61996b6bbae28d}
FUNCTIONS_GLOBS=${FUNCTIONS_GLOBS:-'superso-functions-* sfn-* superso-artifact-* superso-clamd* superso-authority* superso-observer*'}
ALARM_GLOBS=${ALARM_GLOBS:-'superso-*alarm* superso-*expiry* superso-*renew* superso-owner-watch* superso-owner-refresh* superso-*stale*'}
WATCH=/usr/local/libexec/superso-owner-watch
WATCH_SHA=0c44053befaa3d0ea102e3ce1fc1d7ef7abf93470bccb34de6926f5a8e3df03e
REFRESH=/usr/local/libexec/superso-owner-refresh
REFRESH_SHA=211d538c98cb09a3fb96c832ed0e810b372a6af5fd85b58e08f258df97f09ea0
FAILS=0

say(){ printf '%-4s %s\n' "$1" "$2"; [ "$1" != FAIL ] || FAILS=$((FAILS + 1)); }
prop(){ systemctl show -p "$2" --value "$1" 2>/dev/null || true; }
sha(){ sha256sum "$1" 2>/dev/null | cut -d' ' -f1 || true; }
is_staging(){ case $1 in *-stg-*|*-stg@*|*stg-*|*staging*) return 0;; *) return 1;; esac; }
# HTTP status only (body discarded); edge requests go to nginx on 127.0.0.1 with the public host name, no credentials.
http_edge(){ curl -q --noproxy '*' -s --max-time 5 --resolve "$1:443:127.0.0.1" -o /dev/null -w '%{http_code}' "https://$1$2" 2>/dev/null || true; }
http_local(){ runuser -u www-data -- env -i /usr/bin/curl -q --noproxy '*' -s --max-time 4 -o /dev/null -w '%{http_code}' "http://127.0.0.1:19081/$1" 2>/dev/null || true; }

unit_line(){  # unit -> "active/running NRestarts=n Result=… enabled=…"
  printf '%s/%s NRestarts=%s Result=%s enabled=%s since=%s' "$(prop "$1" ActiveState)" "$(prop "$1" SubState)" \
    "$(prop "$1" NRestarts)" "$(prop "$1" Result)" "$(prop "$1" UnitFileState)" "$(prop "$1" ActiveEnterTimestamp | tr ' ' '_')"
}

check_owner(){
  local st pid exe_sha
  st=$(prop "$UNIT" ActiveState)
  [ "$st" = active ] && say PASS "$UNIT: $(unit_line "$UNIT")" || say FAIL "$UNIT: $(unit_line "$UNIT")"
  say INFO "$UNIT InvocationID=$(prop "$UNIT" InvocationID) DropIns=$(prop "$UNIT" DropInPaths | tr ' ' '\n' | xargs -r -n1 basename | paste -sd, -)"
  pid=$(prop "$UNIT" MainPID)
  if [ -n "$pid" ] && [ "$pid" != 0 ]; then
    exe_sha=$(sha "/proc/$pid/exe")
    [ "$exe_sha" = "$EXPECTED_API_SHA" ] && say PASS "$UNIT exe sha256 $exe_sha (expected)" \
      || say FAIL "$UNIT exe sha256 ${exe_sha:-unreadable} != expected $EXPECTED_API_SHA"
    say INFO "$UNIT exe path $(readlink "/proc/$pid/exe" 2>/dev/null || echo unreadable)"
  else
    say FAIL "$UNIT has no MainPID"
  fi
  # flag drop-in: the Environment= lines of the unit and its drop-ins only (never env-file values); key=value for one key
  if systemctl show -p Environment --value "$UNIT" | tr ' ' '\n' | grep -x 'FUNCTIONS_CONTROL_PLANE_ENABLED=true' >/dev/null; then
    say PASS "$UNIT FUNCTIONS_CONTROL_PLANE_ENABLED=true (unit/drop-in Environment=)"
  else
    say FAIL "$UNIT FUNCTIONS_CONTROL_PLANE_ENABLED=true not set by the unit/drop-ins"
  fi
}

check_http(){
  local c
  c=$(http_local health); [ "$c" = 200 ] && say PASS "local /health 200" || say FAIL "local /health $c"
  c=$(http_local ready);  [ "$c" = 200 ] && say PASS "local /ready 200"  || say FAIL "local /ready $c"
  c=$(http_edge api.superso.live /health); [ "$c" = 200 ] && say PASS "nginx api.superso.live/health 200" || say FAIL "nginx api.superso.live/health $c"
  c=$(http_edge api.superso.live /v1/storage/buckets)
  [ "$c" = 401 ] && say PASS "storage route /v1/storage/buckets without key = 401" || say FAIL "storage route /v1/storage/buckets = $c (expected 401)"
  c=$(http_edge superso.live /)
  case $c in 200) say PASS "dashboard https://superso.live/ $c";;
             400|403|495|496) say INFO "dashboard https://superso.live/ $c without the owner client certificate (portal protected; browser check is in the checklist)";;
             *) say FAIL "dashboard https://superso.live/ $c";; esac
}

check_nginx(){
  [ "$(systemctl is-active nginx 2>/dev/null || true)" = active ] && say PASS "nginx: $(unit_line nginx.service)" || say FAIL "nginx: $(unit_line nginx.service)"
  if nginx -t >/dev/null 2>&1; then say PASS "nginx -t syntax ok"; else say FAIL "nginx -t failed"; fi
}

check_functions(){
  local units=() u n=0 bad=0
  if [ -n "${FUNCTIONS_UNITS:-}" ]; then
    read -r -a units <<<"$FUNCTIONS_UNITS"
  else
    # shellcheck disable=SC2086  # the globs are systemctl patterns, split on purpose
    while read -r u _; do [ -n "$u" ] && units+=("$u"); done < <(systemctl list-units --all --plain --no-legend --no-pager $FUNCTIONS_GLOBS 2>/dev/null || true)
    # shellcheck disable=SC2086
    while read -r u _; do
      [ -n "$u" ] || continue
      case " ${units[*]-} " in *" $u "*) ;; *) units+=("$u");; esac
    done < <(systemctl list-unit-files --plain --no-legend --no-pager $FUNCTIONS_GLOBS 2>/dev/null | grep -v '@\.' || true)
    say INFO "Functions units discovered by pattern (pin the exact list with FUNCTIONS_UNITS from the S2a/D3 run sheet)"
  fi
  for u in "${units[@]}"; do
    if is_staging "$u"; then say INFO "staging unit (not counted): $u $(prop "$u" ActiveState) NRestarts=$(prop "$u" NRestarts)"; continue; fi
    case $u in *.timer) continue;; esac
    n=$((n + 1))
    local st nr res
    st=$(prop "$u" ActiveState); nr=$(prop "$u" NRestarts); res=$(prop "$u" Result)
    case "$(prop "$u" Type)/$st" in
      oneshot/inactive) [ "$res" = success ] && say PASS "$u (oneshot): $(unit_line "$u")" || { say FAIL "$u (oneshot): $(unit_line "$u")"; bad=$((bad + 1)); };;
      */active) if [ "${nr:-0}" = 0 ]; then say PASS "$u: $(unit_line "$u")"; else say WARN "$u: $(unit_line "$u") (restarts since start: record and explain)"; fi;;
      *) say FAIL "$u: $(unit_line "$u")"; bad=$((bad + 1));;
    esac
  done
  [ "$n" -gt 0 ] && say INFO "production Functions units checked: $n, not healthy: $bad" || say FAIL "no production Functions unit found"
}

check_timers(){
  local t svc n=0
  # shellcheck disable=SC2086
  while read -r t _; do
    [ -n "$t" ] || continue
    n=$((n + 1))
    svc=$(prop "$t" Unit)
    if [ "$(prop "$t" ActiveState)" = active ]; then
      say PASS "timer $t active next=$(prop "$t" NextElapseUSecRealtime | tr ' ' '_') last=$(prop "$t" LastTriggerUSec | tr ' ' '_') -> $svc Result=$(prop "$svc" Result)"
    else
      say FAIL "timer $t $(prop "$t" ActiveState) -> $svc Result=$(prop "$svc" Result)"
    fi
    [ "$(prop "$svc" Result)" = success ] || [ -z "$(prop "$svc" Result)" ] || say WARN "$svc last Result=$(prop "$svc" Result)"
  done < <(systemctl list-units --all --plain --no-legend --no-pager --type=timer $ALARM_GLOBS 2>/dev/null || true)
  [ "$n" -gt 0 ] || say FAIL "no alarm/expiry/renewal/watch timer found (patterns: $ALARM_GLOBS)"
  # failed units anywhere (names only)
  local failed; failed=$(systemctl list-units --state=failed --plain --no-legend --no-pager 2>/dev/null | awk '{print $1}' | paste -sd, -)
  [ -z "$failed" ] && say PASS "no failed systemd units" || say WARN "failed units: $failed"
}

check_watchdog(){
  [ "$(sha "$WATCH")" = "$WATCH_SHA" ] && say PASS "superso-owner-watch is pinned v2" || say FAIL "superso-owner-watch sha differs from v2 $WATCH_SHA"
  [ "$(sha "$REFRESH")" = "$REFRESH_SHA" ] && say PASS "superso-owner-refresh is pinned v2" || say FAIL "superso-owner-refresh sha differs from v2 $REFRESH_SHA"
  [ -f /etc/superso/limited/live ] && say PASS "/etc/superso/limited/live present (watchdog has not rolled the site back)" || say FAIL "/etc/superso/limited/live absent"
  local next; next=$(openssl crl -in /etc/superso/limited/owner-ca.crl -noout -nextupdate 2>/dev/null | cut -d= -f2- || true)
  say INFO "owner CA CRL nextUpdate: ${next:-unreadable}"
}

p5_reference(){
  cat <<'EOF'
INFO P5 gate: NOT RUN by this script (it needs the DDL runner). Reference, Master only, read-only:
INFO   bash <R2 package dir>/r2_api_deploy.sh verify    # includes p5_gate.sql (3673ce27…) as superso_production_ddl
INFO   expected: exactly one line "P5 PASS f9e54fddd4337c9978ec908ea1503b74036337a970a52e2228f387b5a77d2bde"
INFO   (deploy/production/r2/R2-DEPLOY-RUNBOOK.md, branch prep/r2-deploy-package)
EOF
}

self_test(){
  bash -n "$0"
  if ! is_staging superso-stg-api.service || ! is_staging superso-functions-maintenance-staging.service || is_staging superso-functions-broker.service; then
    echo "self-test FAIL: staging classifier" >&2; exit 1
  fi
  # no state-changing systemctl verb, no write redirection to a system path, no env file read in this file
  if grep -nE 'systemctl +(start|stop|restart|reload|enable|disable|mask|daemon-reload|kill|reset-failed|set-property|edit)|>>? */(etc|var|opt|usr|root)|(cat|source|\.) +[^ ]*\.env' "$0" | grep -v 'grep -nE'; then
    echo "self-test FAIL: state-changing or secret-reading command found" >&2; exit 1
  fi
  echo "self-test ok"
}

case ${1:-} in
  --self-test) self_test; exit 0;;
  '') ;;
  *) echo "usage: $0 [--self-test]" >&2; exit 2;;
esac
[ "$(id -u)" = 0 ] || { echo "run as root (read-only checks need /proc/<pid>/exe and runuser)" >&2; exit 2; }
echo "host_health_readonly $(hostname) $(date -u +%Y-%m-%dT%H:%M:%SZ) boot=$(cat /proc/sys/kernel/random/boot_id) kernel=$(uname -r)"
check_owner
check_http
check_nginx
check_functions
check_timers
check_watchdog
p5_reference
echo "SUMMARY fails=$FAILS"
[ "$FAILS" = 0 ]
