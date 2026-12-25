#!/bin/bash
# R1 storage release: binary-only API swap for superso-owner.service (ENG-048, agent 04).
#
# Prepared offline. Running it is a Production change: it needs the owner's R1
# authorization for this exact action. Run as root on vmi3850216 only.
#
# Usage: r1_api_swap.sh [--dry-run] <command>
#   preflight    read-only (writes only its record under /root/superso-r1): confirms the live release is 3b1b400 with storage on
#   backup       pg_dump of superso_production to a root-only directory (+ restic unit if present)
#   apply        preflight + backup + binary swap via drop-in; automatic rollback on any failure
#   verify       read-only: confirms R1 is live and nothing else changed
#   rollback     removes the R1 drop-in and returns to the unit's own ExecStart (3b1b400)
#   check12-off  live check 12, part 1 (owner decision O-S3): restart with storage disabled
#   check12-on   live check 12, part 2: remove the override and restart with storage enabled
#   secret-fp <record|compare> <project-uuid>
#                root-only fingerprint of the stored S3 secret+identity; prints only same/different
#
# --dry-run prints the plan for <command> and exits; it needs no root and touches nothing.
#
# Hazards handled (see R1-RUNBOOK.md):
#   - The unit file is pinned by superso-owner-refresh (sha 8a0da396...); it is never edited.
#     ExecStart is overridden by the drop-in r1-release.conf (same mechanism as storage.conf).
#   - storage.conf must stay present and byte-identical (SUPERSO_STORAGE_ENABLED=true).
#   - /etc/superso/limited/full.nft carries the Garage egress rule (8443). It is never
#     rewritten; ExecStartPre (superso-api-fence) reloads it on restart, and the live table
#     is compared (stateless listing) before and after.
#   - The watchdog (superso-owner-watch) rolls the whole site back if its check fails while
#     not locked, so state-changing commands hold both release locks.
#   - schema_migrations must stay at 113 (R1 has no migrations).
# Secrets: env files are never read or printed. SQL goes to psql on stdin.

set -Eeuo pipefail
umask 077

readonly HOST=vmi3850216
readonly UNIT=superso-owner.service
readonly UNIT_FILE=/etc/systemd/system/superso-owner.service
readonly UNIT_FILE_SHA=8a0da396ae893a9e8f025c24f1ff86f4f1e154a4f095638e80c1ddfbd5a34e62
readonly DROPIN_DIR=/etc/systemd/system/superso-owner.service.d
readonly STORAGE_DROPIN=$DROPIN_DIR/storage.conf
readonly STORAGE_BODY=$'[Service]\nEnvironment=SUPERSO_STORAGE_ENABLED=true'
readonly RELEASE_DROPIN=$DROPIN_DIR/r1-release.conf
readonly CHECK12_DROPIN=$DROPIN_DIR/zz-r1-check12.conf
readonly OWNER_ROOT=/opt/superso/owner
readonly OLD_REV=3b1b40010ebc0d70bad5cfe122edcffceaae843c
readonly OLD_SHA=381ed21d918a7f3f5c8e389f5d21516b820c93a6c7751790ec481e649a8e930b
readonly NEW_REV=bf98b84c5edb28744bd4ef2b308cae6fd1699f22
readonly NEW_SHA=89c84fe25a84fc345142fad1d8b1b17d0a8589ddd0875a189551a1aac4a17ddb
readonly OLD_PATH=$OWNER_ROOT/$OLD_REV/api
readonly NEW_PATH=$OWNER_ROOT/$NEW_REV/api
readonly STAGE_API=/var/lib/superso-r1-stage/api
readonly NFT_FILE=/etc/superso/limited/full.nft
readonly NFT_FAMILY=inet NFT_NAME=superso_api_full
readonly NFT_RULE_RE='84\.247\.188\.51 tcp dport 8443 accept'
readonly MIGRATIONS=113
readonly STATE=/root/superso-r1
readonly WATCH=/usr/local/libexec/superso-owner-watch
readonly WATCH_SHA=0c44053befaa3d0ea102e3ce1fc1d7ef7abf93470bccb34de6926f5a8e3df03e      # watch v2 (trust3a, 23 Dec)
readonly REFRESH=/usr/local/libexec/superso-owner-refresh
readonly REFRESH_SHA=211d538c98cb09a3fb96c832ed0e810b372a6af5fd85b58e08f258df97f09ea0    # refresh v2 (trust3a, 23 Dec)
# trust3a (dual-CA owner trust): the live CRL file is [old CRL while the old leaf is valid] + [new CRL];
# trust3a.json (0400, root) names the new CA directory. Only public CA/CRL/leaf files are read.
readonly TRUST=/etc/superso/limited/trust3a.json
readonly LIVE_CRL=/etc/superso/limited/owner-ca.crl
readonly LIVE_CA=/etc/superso/limited/owner-ca.pem
readonly LEAF=/etc/superso/limited/owner-current.pem
readonly LOCKS=(/opt/superso/.release.lock /opt/superso-staging/.release.lock)
readonly LOCAL_BACKUP_UNIT=superso-local-backup.service
TS=$(date -u +%Y%m%dT%H%M%SZ)
readonly TS

# ---------------------------------------------------------------- pure helpers (self-tested)
log(){ printf '[r1-api %s] %s\n' "$(date -u +%H:%M:%SZ)" "$*"; }
die(){ printf '[r1-api %s] FAIL: %s\n' "$(date -u +%H:%M:%SZ)" "$*" >&2; exit 1; }
need(){ local m=$1; shift; if "$@"; then log "ok: $m"; else die "$m"; fi; }
differs(){ [ -n "$1" ] && [ "$1" != "$2" ]; }
is_hex40(){ [[ $1 =~ ^[0-9a-f]{40}$ ]]; }
is_hex64(){ [[ $1 =~ ^[0-9a-f]{64}$ ]]; }
is_uuid(){ [[ $1 =~ ^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$ ]]; }
sha_file(){
  if command -v sha256sum >/dev/null 2>&1; then sha256sum -- "$1" | cut -c1-64
  else shasum -a 256 -- "$1" | cut -c1-64; fi
}
sha_stdin(){
  if command -v sha256sum >/dev/null 2>&1; then sha256sum | cut -c1-64
  else shasum -a 256 | cut -c1-64; fi
}
# sha_ok FILE EXPECTED: regular, non-symlink file whose sha256 equals EXPECTED.
sha_ok(){
  is_hex64 "$2" || return 1
  [ -f "$1" ] && [ ! -L "$1" ] || return 1
  [ "$(sha_file "$1")" = "$2" ]
}
# parse_execstart: systemctl show -p ExecStart --value  ->  binary path
parse_execstart(){ sed -n 's/^{ path=\([^ ;]*\) ;.*/\1/p' | head -n1; }
# minute_blocked MM: the CRL refresh timer runs at :07/:37; stay clear of :04-:09 and :34-:39.
minute_blocked(){ case $1 in 0[4-9]|3[4-9]) return 0;; *) return 1;; esac; }
storage_body_ok(){ [ -f "$1" ] && [ ! -L "$1" ] && [ "$(cat -- "$1")" = "$STORAGE_BODY" ]; }
nft_file_has_rule(){ grep -qE "ip daddr $NFT_RULE_RE" -- "$1"; }
release_dropin_body(){
  printf '# R1 storage release %s (binary-only). Remove this file to return to the unit ExecStart.\n' "$1"
  printf '[Service]\nExecStart=\nExecStart=%s/%s/api\n' "$OWNER_ROOT" "$1"
}
# dropins_are EXPECTED... : the unit's DropInPaths are exactly the given files.
dropins_are(){
  local have want
  # Only this unit's own drop-ins count; distribution-wide service.d drop-ins are ignored.
  have=$(systemctl show -p DropInPaths --value "$UNIT" | tr ' ' '\n' | grep -F '/superso-owner.service.d/' | sort || true)
  want=$(printf '%s\n' "$@" | sort)
  [ "$have" = "$want" ]
}

# ---------------------------------------------------------------- host probes
sql(){ printf '%s;\n' "$1" | (cd / && runuser -u postgres -- psql -XAtqw -v ON_ERROR_STOP=1 -h /var/run/postgresql -p 5432 -d superso_production); }
# 127.0.0.1:19081 accepts only uid 33 (nft), so local probes run as www-data.
http_local(){ runuser -u www-data -- env -i /usr/bin/curl -q --noproxy '*' -s --max-time 4 -o /dev/null -w '%{http_code}' "http://127.0.0.1:19081/$1" 2>/dev/null || true; }
http_edge(){ local host=$1 path=$2; shift 2; curl -q --noproxy '*' -s --max-time 5 --resolve "$host:443:127.0.0.1" -o /dev/null -w '%{http_code}' "$@" "https://$host$path" 2>/dev/null || true; }
# The watchdog and refresh code are pinned (v2) before the watchdog's check() is executed.
watch_check(){
  sha_ok "$WATCH" "$WATCH_SHA" || { log "superso-owner-watch is not the pinned v2"; return 1; }
  sha_ok "$REFRESH" "$REFRESH_SHA" || { log "superso-owner-refresh is not the pinned v2"; return 1; }
  python3 -I -c "exec(open('$WATCH').read().split(\"if __name__=='__main__':\")[0]); check()"
}
nrestarts(){ systemctl show -p NRestarts --value "$UNIT"; }
execstart_path(){ systemctl show -p ExecStart --value "$UNIT" | parse_execstart; }
invocation(){ systemctl show -p InvocationID --value "$UNIT"; }
unit_env(){ systemctl show -p Environment --value "$UNIT"; }
main_exe_sha(){
  local pid; pid=$(systemctl show -p MainPID --value "$UNIT")
  [ "${pid:-0}" -gt 0 ] || return 1
  sha256sum "/proc/$pid/exe" | cut -c1-64
}
nft_live_hash(){ nft -s list table "$NFT_FAMILY" "$NFT_NAME" | sha256sum | cut -c1-64; }
nft_live_has_rule(){ grep -qE "$NFT_RULE_RE" <<<"$(nft list chain "$NFT_FAMILY" "$NFT_NAME" local_out)"; }
migrations(){ sql 'select count(*) from public.schema_migrations'; }
wait_ready(){ local _; for _ in $(seq 1 60); do [ "$(http_local ready)" = 200 ] && return 0; sleep 0.5 8>&- 9>&-; done; return 1; }
# crl_ok_for SECONDS: the NEW CA's CRL verifies, is the tail of the live CRL file, stays valid
# for SECONDS more, and the live bundle + CRL set verify the current owner leaf.
crl_ok_for(){
  local dir next
  dir=$(python3 -I -c 'import json,sys;print(json.load(open(sys.argv[1]))["new_ca_dir"])' "$TRUST") || return 1
  openssl crl -in "$dir/owner-ca.crl" -noout -verify -CAfile "$dir/owner-ca.pem" >/dev/null 2>&1 || return 1
  cmp -s <(tail -c "$(stat -c %s "$dir/owner-ca.crl")" "$LIVE_CRL") "$dir/owner-ca.crl" || return 1
  next=$(openssl crl -in "$dir/owner-ca.crl" -noout -nextupdate | cut -d= -f2-)
  [ -n "$next" ] && [ $(( $(date -u -d "$next" +%s) - $(date -u +%s) )) -gt "$1" ] || return 1
  openssl verify -crl_check -CRLfile "$LIVE_CRL" -CAfile "$LIVE_CA" "$LEAF" >/dev/null 2>&1
}

require_root(){ [ "$(id -u)" = 0 ] || die "run as root"; [ "$(hostname)" = "$HOST" ] || die "host is not $HOST"; }
take_locks(){
  local fd=9 l
  for l in "${LOCKS[@]}"; do
    [ -f "$l" ] || die "missing release lock $l"
    eval "exec $fd<\"\$l\""
    flock -w 30 "$fd" || die "release lock busy: $l"
    fd=$((fd-1))
  done
  log "holding both release locks (watchdog and CRL refresh will skip)"
}
wait_window(){
  for _ in $(seq 1 40); do minute_blocked "$(date -u +%M)" || return 0; log "waiting: CRL timer window"; sleep 15 8>&- 9>&-; done
  die "still inside the CRL timer window"
}
record(){ install -d -m 0700 "$STATE"; printf '%s=%s\n' "$1" "$2" >> "$STATE/record-$TS.env"; }

# ---------------------------------------------------------------- common checks
# check_invariants: what must never change in this release.
check_invariants(){
  need "unit file unchanged (refresh pin $UNIT_FILE_SHA)" sha_ok "$UNIT_FILE" "$UNIT_FILE_SHA"
  need "unit loads from $UNIT_FILE" test "$(systemctl show -p FragmentPath --value "$UNIT")" = "$UNIT_FILE"
  need "storage.conf present, exact content" storage_body_ok "$STORAGE_DROPIN"
  need "nft file keeps the Garage 8443 rule" nft_file_has_rule "$NFT_FILE"
  need "live nft table keeps the Garage 8443 rule" nft_live_has_rule
  need "schema_migrations = $MIGRATIONS" test "$(migrations)" = "$MIGRATIONS"
}
check_serving(){  # $1 = expected exe sha, $2 = expected storage route code (401 on, 404 off)
  need "service active" test "$(systemctl is-active "$UNIT")" = active
  need "running exe sha $1" test "$(main_exe_sha)" = "$1"
  need "local /health 200" test "$(http_local health)" = 200
  need "local /ready 200" test "$(http_local ready)" = 200
  need "nginx api.superso.live/health 200" test "$(http_edge api.superso.live /health)" = 200
  need "storage route /v1/storage/buckets without key = $2" test "$(http_edge api.superso.live /v1/storage/buckets)" = "$2"
  need "watchdog check passes" watch_check
}

# ---------------------------------------------------------------- commands
do_preflight(){
  require_root
  need "R1 drop-in absent (not already applied)" test ! -e "$RELEASE_DROPIN"
  need "check-12 override absent" test ! -e "$CHECK12_DROPIN"
  need "ExecStart is the 3b1b400 release" test "$(execstart_path)" = "$OLD_PATH"
  need "3b1b400 binary on disk sha 381ed21d" sha_ok "$OLD_PATH" "$OLD_SHA"
  need "drop-ins are exactly storage.conf" dropins_are "$STORAGE_DROPIN"
  need "unit environment has SUPERSO_STORAGE_ENABLED=true" grep -q 'SUPERSO_STORAGE_ENABLED=true' <<<"$(unit_env)"
  check_invariants
  check_serving "$OLD_SHA" 401
  need "new-CA owner CRL valid >= 2 h, tail of the live CRL, leaf verifies (watchdog depends on it)" crl_ok_for 7200
  need "R1 artifact staged at $STAGE_API, sha 89c84fe2" sha_ok "$STAGE_API" "$NEW_SHA"
  need "staged artifact owned by root" test "$(stat -c %u "$STAGE_API")" = 0
  if [ -e "$OWNER_ROOT/$NEW_REV" ]; then
    need "existing R1 release dir holds the identical binary" sha_ok "$NEW_PATH" "$NEW_SHA"
  fi
  BASE_INVOCATION=$(invocation)
  BASE_NFT_FILE=$(sha_file "$NFT_FILE")
  BASE_NFT_LIVE=$(nft_live_hash)
  BASE_STORAGE=$(sha_file "$STORAGE_DROPIN")
  record preflight_invocation "$BASE_INVOCATION"
  record nft_file_sha "$BASE_NFT_FILE"
  record nft_live_stateless_sha "$BASE_NFT_LIVE"
  record storage_conf_sha "$BASE_STORAGE"
  log "preflight passed; record $STATE/record-$TS.env"
}

do_backup(){
  require_root
  local d=$STATE/backup-$TS dbsize avail ndata nlive
  install -d -m 0700 -o root -g root "$STATE" "$d"
  dbsize=$(sql "select pg_database_size('superso_production')")
  avail=$(df --output=avail -B1 "$STATE" | tail -n1 | tr -d ' ')
  need "free space > 3 x database size + 2 GiB" test "$avail" -gt $(( dbsize * 3 + 2147483648 ))
  (cd / && runuser -u postgres -- pg_dump -Fc -h /var/run/postgresql -p 5432 -d superso_production) > "$d/superso_production.dump"
  # roles and grants (contains role password hashes: root-only, never printed)
  (cd / && runuser -u postgres -- pg_dumpall --globals-only -h /var/run/postgresql -p 5432) > "$d/globals.sql"
  need "globals written" test -s "$d/globals.sql"
  systemctl cat "$UNIT" > "$d/unit.txt"
  nginx -T > "$d/nginx-T.txt" 2>/dev/null
  need "dump written" test -s "$d/superso_production.dump"
  (cd / && runuser -u postgres -- pg_restore --list) < "$d/superso_production.dump" > "$d/dump.list"
  ndata=$(grep -c ' TABLE DATA ' "$d/dump.list" || true)
  nlive=$(sql "select count(*) from pg_class c join pg_namespace n on n.oid=c.relnamespace where c.relkind='r' and n.nspname not in ('pg_catalog','information_schema') and n.nspname !~ '^pg_(toast|temp)'")
  need "dump TOC has TABLE DATA for every live table ($ndata/$nlive)" test "$ndata" -eq "$nlive"
  sha_file "$d/superso_production.dump" > "$d/superso_production.dump.sha256"
  chmod 0400 "$d"/*
  if systemctl cat "$LOCAL_BACKUP_UNIT" >/dev/null 2>&1; then
    systemctl start "$LOCAL_BACKUP_UNIT"
    need "on-host restic snapshot ($LOCAL_BACKUP_UNIT) succeeded" test "$(systemctl show -p Result --value "$LOCAL_BACKUP_UNIT")" = success
  else
    log "note: $LOCAL_BACKUP_UNIT not present; pg_dump only"
  fi
  printf '%s\n' "$d" > "$STATE/last-backup"
  record backup_dir "$d"
  record backup_dump_sha256 "$(cat "$d/superso_production.dump.sha256")"
  record backup_tables "$nlive"
  record backup_globals_sha256 "$(sha_file "$d/globals.sql")"
  log "backup: $d (sha256 $(cat "$d/superso_production.dump.sha256"))"
}

install_release(){
  local dest=$OWNER_ROOT/$NEW_REV
  if [ ! -e "$dest" ]; then
    install -d -o root -g root -m 0755 "$dest"
    install -o root -g root -m 0555 "$STAGE_API" "$dest/api"
    printf '%s\n' "$NEW_REV" > "$dest/REVISION"
    chown root:root "$dest/REVISION"; chmod 0444 "$dest/REVISION"
    chmod 0555 "$dest"
  fi
  need "installed $NEW_PATH sha 89c84fe2, mode 0555 root" sha_ok "$NEW_PATH" "$NEW_SHA"
  need "installed binary mode/owner" test "$(stat -c '%a %u' "$NEW_PATH")" = "555 0"
}

# ---------------------------------------------------------------- failure guard
# A state-changing command arms the guard with its restore function. On a failed exit the
# guard (optionally) runs the restore once; if that does not verify, the release locks stay
# held and the operator can RETRY the restore inside this lock-holding process.
GUARD_FN=; GUARD_AUTO=0; GUARD_WHAT=
arm(){ GUARD_FN=$1; GUARD_AUTO=$2; GUARD_WHAT=$3; }
disarm(){ GUARD_FN=; }
# run_restore FN: errexit applies inside the subshell; the caller must have set +e
# (errexit stays off afterwards: this only runs from the EXIT guard).
run_restore(){
  local r=0
  set +e; ( set -e; "$1" ); r=$?
  return "$r"
}
on_exit(){
  local rc=$? r=1
  trap - EXIT
  if [ "$rc" != 0 ] && [ -n "$GUARD_FN" ]; then
    log "$GUARD_WHAT failed (rc $rc)"
    if [ "$GUARD_AUTO" = 1 ]; then
      log "automatic restore: $GUARD_FN"
      set +e; run_restore "$GUARD_FN"; r=$?
    fi
    if [ "$r" = 0 ]; then log "RESTORED and verified ($GUARD_FN)"
    else log "RESTORE DID NOT VERIFY ($GUARD_FN)."; hold_locks_for_operator "$GUARD_FN"; fi
  fi
  exit "$rc"
}

crl_deadline(){
  local dir
  dir=$(python3 -I -c 'import json,sys;print(json.load(open(sys.argv[1]))["new_ca_dir"])' "$TRUST" 2>/dev/null) || { echo unknown; return 0; }
  openssl crl -in "$dir/owner-ca.crl" -noout -nextupdate 2>/dev/null | cut -d= -f2- || echo unknown
}

# hold_locks_for_operator FN: after an unverified restore, keep both release locks. Releasing
# them lets watch v2 run its full rollback within about 30-40 s (maintenance site, service
# disabled, superso_live NOLOGIN).
hold_locks_for_operator(){
  local fn=$1 answer r
  log "RELEASE LOCKS STILL HELD by PID $$. While held, the watchdog cannot run its full rollback."
  log "This script's commands (apply, rollback, check12-on, check12-off) CANNOT run from another shell now:"
  log "they wait 30 s for the locks and fail. From another shell only 'verify' and the manual steps work:"
  log "  mv the drop-in(s) to $STATE/, systemctl daemon-reload, systemctl restart $UNIT."
  log "Type RETRY to rerun '$fn' here, inside the lock holder, and re-verify. Type RELEASE (or 'kill $$') to release."
  log "Do not hold past the new-CA CRL nextUpdate ($(crl_deadline)): the CRL refresh cannot run while the"
  log "locks are held, and once the CRL expires the watchdog check fails as soon as the locks are released."
  log "After release, watch v2 may within 30-40 s switch to maintenance, disable the service and set NOLOGIN."
  if [ -t 0 ]; then
    while :; do
      answer=; r=0
      read -r -t 60 -p "RETRY or RELEASE: " answer || r=$?
      if [ "$r" = 1 ]; then sleep 60 8>&- 9>&-; continue; fi   # EOF on the terminal: keep holding
      case $answer in
        RETRY)
          set +e; run_restore "$fn"; r=$?
          if [ "$r" = 0 ]; then log "verified after RETRY; releasing the locks"; return 0; fi
          log "still not verified; locks held (PID $$)";;
        RELEASE) log "releasing the locks on operator request"; return 0;;
        "") ;;
        *) log "type RETRY or RELEASE";;
      esac
    done
  else
    log "no terminal: holding the locks for 1 h ('kill $$' releases)"; sleep 3600 8>&- 9>&-
  fi
}

rollback_to_old(){
  rm -f "$STATE/invocation"   # the saved R1 InvocationID no longer applies
  if [ -e "$RELEASE_DROPIN" ]; then mv -f "$RELEASE_DROPIN" "$STATE/r1-release.conf.removed-$TS"; fi
  if [ -e "$CHECK12_DROPIN" ]; then mv -f "$CHECK12_DROPIN" "$STATE/zz-r1-check12.conf.removed-$TS"; fi
  systemctl daemon-reload
  need "ExecStart back on 3b1b400" test "$(execstart_path)" = "$OLD_PATH"
  need "drop-ins are exactly storage.conf" dropins_are "$STORAGE_DROPIN"
  systemctl reset-failed "$UNIT" || true
  systemctl restart "$UNIT"
  need "ready after rollback restart" wait_ready
  check_invariants
  check_serving "$OLD_SHA" 401
}

do_apply(){
  require_root
  take_locks
  do_preflight
  do_backup
  install_release
  wait_window
  arm rollback_to_old 1 apply
  local tmp=$DROPIN_DIR/.r1-release.conf.$TS
  release_dropin_body "$NEW_REV" > "$tmp"
  chmod 0644 "$tmp"; mv -f "$tmp" "$RELEASE_DROPIN"
  systemctl daemon-reload
  need "ExecStart now $NEW_PATH" test "$(execstart_path)" = "$NEW_PATH"
  need "drop-ins are storage.conf + r1-release.conf" dropins_are "$STORAGE_DROPIN" "$RELEASE_DROPIN"
  need "unit environment still SUPERSO_STORAGE_ENABLED=true" grep -q 'SUPERSO_STORAGE_ENABLED=true' <<<"$(unit_env)"
  local nr0; nr0=$(nrestarts); record nrestarts_before "$nr0"
  systemctl restart "$UNIT"
  need "ready after restart" wait_ready
  local inv1 nr1; inv1=$(invocation); nr1=$(nrestarts)
  need "InvocationID changed" differs "$inv1" "$BASE_INVOCATION"
  check_invariants
  need "storage.conf byte-identical" test "$(sha_file "$STORAGE_DROPIN")" = "$BASE_STORAGE"
  need "full.nft byte-identical" test "$(sha_file "$NFT_FILE")" = "$BASE_NFT_FILE"
  need "live nft table identical (stateless)" test "$(nft_live_hash)" = "$BASE_NFT_LIVE"
  check_serving "$NEW_SHA" 401
  log "settling 30 s"; sleep 30 8>&- 9>&-
  need "InvocationID changed exactly once (no restart since)" test "$(invocation)" = "$inv1"
  need "NRestarts unchanged since the restart ($nr1)" test "$(nrestarts)" = "$nr1"
  record nrestarts_after "$(nrestarts)"
  check_serving "$NEW_SHA" 401
  printf '%s\n' "$inv1" > "$STATE/invocation"
  record r1_invocation "$inv1"
  record r1_exe_sha "$NEW_SHA"
  record result applied
  disarm
  log "R1 API live: $NEW_PATH. Start the watch window (R1-RUNBOOK.md)."
}

do_verify(){
  require_root
  need "R1 drop-in present" test -f "$RELEASE_DROPIN"
  need "drop-in content exact" test "$(cat "$RELEASE_DROPIN")" = "$(release_dropin_body "$NEW_REV")"
  need "ExecStart is $NEW_PATH" test "$(execstart_path)" = "$NEW_PATH"
  need "R1 binary on disk sha 89c84fe2" sha_ok "$NEW_PATH" "$NEW_SHA"
  need "drop-ins are storage.conf + r1-release.conf" dropins_are "$STORAGE_DROPIN" "$RELEASE_DROPIN"
  check_invariants
  check_serving "$NEW_SHA" 401
  if [ -f "$STATE/invocation" ]; then
    need "no restart since apply (InvocationID unchanged)" test "$(invocation)" = "$(cat "$STATE/invocation")"
  fi
  log "NRestarts=$(nrestarts)"
  log "verify passed"
}

do_rollback(){
  require_root
  take_locks
  need "3b1b400 binary on disk sha 381ed21d" sha_ok "$OLD_PATH" "$OLD_SHA"
  arm rollback_to_old 0 rollback
  rollback_to_old
  disarm
  record result rolled-back
  log "rolled back to 3b1b400 (R1 directory kept at $OWNER_ROOT/$NEW_REV)"
}

# restore_c12: storage enabled on R1 (removes the check-12 override).
restore_c12(){
  rm -f "$CHECK12_DROPIN"
  systemctl daemon-reload
  need "drop-ins are storage.conf + r1-release.conf" dropins_are "$STORAGE_DROPIN" "$RELEASE_DROPIN"
  systemctl reset-failed "$UNIT" || true
  systemctl restart "$UNIT"
  need "ready with storage enabled" wait_ready
  check_invariants
  check_serving "$NEW_SHA" 401
  invocation > "$STATE/invocation"
}
do_check12_off(){
  require_root
  take_locks
  do_verify
  wait_window
  arm restore_c12 1 check12-off
  printf '# live check 12 (O-S3): temporary. Remove with r1_api_swap.sh check12-on\n[Service]\nEnvironment=SUPERSO_STORAGE_ENABLED=false\n' > "$CHECK12_DROPIN"
  chmod 0644 "$CHECK12_DROPIN"
  systemctl daemon-reload
  need "unit environment now SUPERSO_STORAGE_ENABLED=false" grep -q 'SUPERSO_STORAGE_ENABLED=false' <<<"$(unit_env)"
  systemctl restart "$UNIT"
  need "ready with storage disabled" wait_ready
  check_invariants
  check_serving "$NEW_SHA" 404
  disarm
  record check12 "storage-disabled at $(date -u +%FT%TZ)"
  log "check 12 part 1 passed: storage routes absent. Do the owner delete-fence step, then run check12-on."
}
do_check12_on(){
  require_root
  take_locks
  need "check-12 override present" test -f "$CHECK12_DROPIN"
  wait_window
  arm restore_c12 0 check12-on
  restore_c12
  disarm
  record check12 "storage re-enabled at $(date -u +%FT%TZ)"
  log "check 12 part 2 passed: storage enabled again"
}

do_secret_fp(){
  require_root
  local mode=${1:-} pid=${2:-} row f
  [[ $mode == record || $mode == compare ]] || die "secret-fp <record|compare> <project-uuid>"
  is_uuid "$pid" || die "project id must be a lowercase UUID"
  row=$(sql "select (coalesce(config->>'secret_access_key','')<>'')::text || ' ' || encode(sha256(convert_to(coalesce(config->>'secret_access_key','')||'|'||coalesce(config->>'endpoint','')||'|'||coalesce(config->>'access_key_id',''),'UTF8')),'hex') from public.storage_provider_configs where project_id='$pid' and provider='s3'")
  [ -n "$row" ] || die "no s3 provider row for that project"
  f=$STATE/secret-fp-$pid
  install -d -m 0700 "$STATE"
  if [ "$mode" = record ]; then
    printf '%s\n' "$row" > "$f"; chmod 0600 "$f"
    log "recorded; secret present: ${row%% *}"
  else
    [ -f "$f" ] || die "no recorded fingerprint"
    log "secret present: ${row%% *}"
    if [ "$row" = "$(cat "$f")" ]; then log "secret, endpoint and key id: SAME as recorded"; else die "secret/endpoint/key id DIFFERENT from recorded"; fi
  fi
}

# ---------------------------------------------------------------- dry-run plans
plan(){
  case $1 in
  preflight) cat <<EOF
preflight (read-only apart from its own record file; root on $HOST):
  - $RELEASE_DROPIN and $CHECK12_DROPIN absent
  - ExecStart path = $OLD_PATH; on-disk sha = $OLD_SHA; running /proc/<MainPID>/exe sha = same
  - DropInPaths = $STORAGE_DROPIN only; its content = "$(printf '%s' "$STORAGE_BODY" | tr '\n' '|')"
  - $UNIT_FILE sha = $UNIT_FILE_SHA (superso-owner-refresh pin); FragmentPath = $UNIT_FILE
  - $NFT_FILE and live table $NFT_FAMILY $NFT_NAME contain /$NFT_RULE_RE/
  - schema_migrations = $MIGRATIONS (psql via stdin as postgres)
  - www-data -> 127.0.0.1:19081 /health,/ready = 200; nginx api.superso.live/health = 200; /v1/storage/buckets = 401
  - superso-owner-watch (v2 $WATCH_SHA) and -refresh (v2 $REFRESH_SHA) pinned, then watch check() passes
  - new-CA CRL (dir from $TRUST) verifies, is the tail of $LIVE_CRL, nextUpdate > now + 2 h; live set verifies $LEAF
  - $STAGE_API sha = $NEW_SHA, root-owned
  - record InvocationID, full.nft sha, stateless nft table sha, storage.conf sha in $STATE/record-<ts>.env
EOF
  ;;
  backup) cat <<EOF
backup (root): $STATE/backup-<ts>/ (0700)
  - free space > 3 x pg_database_size + 2 GiB
  - runuser postgres pg_dump -Fc superso_production > superso_production.dump (root 0400)
  - pg_dumpall --globals-only > globals.sql; systemctl cat > unit.txt; nginx -T > nginx-T.txt (all root 0400)
  - pg_restore --list < dump > dump.list; TABLE DATA entries must equal live ordinary tables
  - sha256 -> superso_production.dump.sha256; path -> $STATE/last-backup
  - if $LOCAL_BACKUP_UNIT exists: systemctl start it; Result must be success
EOF
  ;;
  apply) plan preflight; plan backup; cat <<EOF
apply (root, holds ${LOCKS[*]}):
  1. install -d $OWNER_ROOT/$NEW_REV (0555 root); install $STAGE_API -> $NEW_PATH (0555 root), REVISION (0444); sha must be $NEW_SHA
  2. wait until minute is outside :04-:09 / :34-:39 (CRL refresh timer)
  3. write $RELEASE_DROPIN:
$(release_dropin_body "$NEW_REV" | sed 's/^/       /')
  4. systemctl daemon-reload; ExecStart must be $NEW_PATH; DropInPaths = storage.conf + r1-release.conf
  5. systemctl restart $UNIT; wait for /ready 200 (30 s max)
  6. InvocationID differs from preflight; unit file, storage.conf, full.nft, stateless nft table unchanged;
     migrations = $MIGRATIONS; running exe sha = $NEW_SHA; health local+nginx; storage 401; watchdog check
  7. settle 30 s; InvocationID unchanged (changed exactly once); checks again; save InvocationID
  on any failure after step 3: move the drop-in aside, daemon-reload, restart, verify 3b1b400 ($OLD_SHA)
EOF
  ;;
  verify) cat <<EOF
verify (read-only): drop-in content exact; ExecStart $NEW_PATH; exe sha $NEW_SHA; DropInPaths storage.conf + r1-release.conf;
  invariants (unit pin, storage.conf, nft rule file+live, migrations $MIGRATIONS); health; storage 401; watchdog;
  InvocationID equals the one saved by apply (no restart since)
EOF
  ;;
  rollback) cat <<EOF
rollback (root, holds locks): $OLD_PATH sha $OLD_SHA present; move $RELEASE_DROPIN (and any check-12 override) to $STATE;
  daemon-reload; ExecStart = $OLD_PATH; restart; /ready; invariants; exe sha $OLD_SHA; health; storage 401; watchdog.
  The R1 release directory stays.
EOF
  ;;
  check12-off) echo "check12-off (root, locks): verify R1; write $CHECK12_DROPIN (SUPERSO_STORAGE_ENABLED=false); daemon-reload; restart; /v1/storage/buckets must be 404; health; watchdog. Auto-restore on failure; if the restore does not verify, locks stay held with a RETRY/RELEASE prompt.";;
  check12-on) echo "check12-on (root, locks): remove $CHECK12_DROPIN; daemon-reload; restart; storage 401; full checks; save new InvocationID.";;
  secret-fp) echo "secret-fp record|compare <uuid>: one SELECT on storage_provider_configs (s3); sha256(secret|endpoint|key id) kept in $STATE (0600); prints only present=true/false and SAME/DIFFERENT.";;
  *) return 2;;
  esac
}

usage(){ sed -n '/^# Usage:/,/^# --dry-run/p' "$0" | sed 's/^# \{0,1\}//'; }

main(){
  local dry=0
  if [ "${1:-}" = --dry-run ]; then dry=1; shift; fi
  local cmd=${1:-}
  [ -n "$cmd" ] || { usage >&2; exit 2; }
  case $cmd in preflight|backup|apply|verify|rollback|check12-off|check12-on|secret-fp) ;; *) usage >&2; exit 2;; esac
  if ! { is_hex40 "$OLD_REV" && is_hex40 "$NEW_REV" && is_hex64 "$OLD_SHA" && is_hex64 "$NEW_SHA" && is_hex64 "$UNIT_FILE_SHA"; }; then die "constants malformed"; fi
  if [ "$dry" = 1 ]; then echo "DRY RUN — nothing is executed."; plan "$cmd"; exit 0; fi
  export PATH=/usr/sbin:/usr/bin:/sbin:/bin LC_ALL=C
  case $cmd in
    preflight) do_preflight;;
    backup) require_root; take_locks; do_backup;;
    apply) trap on_exit EXIT; do_apply;;
    verify) do_verify;;
    rollback) trap on_exit EXIT; do_rollback;;
    check12-off) trap on_exit EXIT; do_check12_off;;
    check12-on) trap on_exit EXIT; do_check12_on;;
    secret-fp) shift; do_secret_fp "$@";;
  esac
}

if [ "${R1_SOURCE_ONLY:-0}" != 1 ]; then main "$@"; fi
