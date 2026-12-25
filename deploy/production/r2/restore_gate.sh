#!/bin/bash
# R2 Phase F isolated restore gate (Master Runbook section 6, Phase F) (ENG-048, agent 04).
#
# Restores a backup made by `r2_api_deploy.sh backup` into a TEMPORARY PostgreSQL instance on
# the same host: same major version binaries, its own data directory, Unix socket only in a
# private directory (listen_addresses=''), its own port number, started as postgres with
# pg_ctl. It compares the table set, every table's row count, the migration ledger and key
# tables with the live database (read-only transaction), then stops the instance and wipes it.
# Prints counts and names only, never row data.
#
# Usage: restore_gate.sh [--dry-run] [--accept-drift] [BACKUP_DIR]   (default: /root/superso-r2/last-backup)
#   --accept-drift: owner decision after investigating a drift result; writes the pass marker
#   with the drift list recorded (the table set and the ledger must still be identical).
# Exit: 0 pass (writes BACKUP_DIR/restore-gate.pass); 3 restored but row counts drifted (live
# writes after the dump: investigate, then the owner decides); 1 failure.
# Running it is a Production-host action (CPU, disk, a temporary postgres process): it needs
# the owner's authorization as part of the R2 window plan.

set -Eeuo pipefail
umask 077

readonly HOST=vmi3850216
readonly STATE=/root/superso-r2
readonly PORT=${R2_RESTORE_PORT:-55433}
# Host facts (25 Dec): cluster 18/main, server 18.7; databases UTF8, collate=ctype=C.UTF-8, libc.
readonly PG_MAJOR=18
readonly BIN=/usr/lib/postgresql/$PG_MAJOR/bin
TS=$(date -u +%Y%m%dT%H%M%SZ)
readonly TS
# postgres cannot traverse /root (0700), so the data directory lives in postgres's home;
# reports stay under /root/superso-r2/restore-<ts>.
readonly WORK=/var/lib/postgresql/superso-r2-restore-$TS
readonly REPORT=$STATE/restore-$TS
readonly KEY_TABLES=(public.schema_migrations public.admins public.projects public.api_keys public.storage_provider_configs public.storage_files)

log(){ printf '[r2-restore %s] %s\n' "$(date -u +%H:%M:%SZ)" "$*"; }
die(){ printf '[r2-restore %s] FAIL: %s\n' "$(date -u +%H:%M:%SZ)" "$*" >&2; exit 1; }
need(){ local m=$1; shift; if "$@"; then log "ok: $m"; else die "$m"; fi; }
sha_file(){
  if command -v sha256sum >/dev/null 2>&1; then sha256sum -- "$1" | cut -c1-64
  else shasum -a 256 -- "$1" | cut -c1-64; fi
}
# safe_work_dir PATH: only our own temporary directory may be wiped.
safe_work_dir(){ [[ $1 =~ ^/var/lib/postgresql/superso-r2-restore-[0-9]{8}T[0-9]{6}Z$ ]]; }
# compare_counts LIVE RESTORED: files of "schema.table count" lines. Prints drift lines
# "name live restored"; returns 2 if the table sets differ, 3 if counts differ, 0 if equal.
compare_counts(){
  local a b
  a=$(cut -d' ' -f1 "$1" | sort); b=$(cut -d' ' -f1 "$2" | sort)
  [ "$a" = "$b" ] || { comm -3 <(printf '%s\n' "$a") <(printf '%s\n' "$b") | sed 's/^/table-set: /'; return 2; }
  local drift
  drift=$(join <(sort "$1") <(sort "$2") | awk '$2!=$3{print $1, $2, $3}')
  [ -z "$drift" ] && return 0
  printf '%s\n' "$drift"
  return 3
}
# strip_passwords: globals for the throwaway cluster without any role password (production
# password hashes are never loaded into it). Fails if a PASSWORD clause would remain.
strip_passwords(){
  local out
  ! grep -q "PASSWORD '[^']*''" "$1" || return 1          # an escaped quote: refuse, never guess
  out=$(sed -E "s/ PASSWORD '[^']*'//g; s/ PASSWORD NULL//g" "$1")
  ! grep -qi "PASSWORD" <<<"$out" || return 1
  printf '%s\n' "$out"
}
no_tablespaces(){ ! grep -qi '^CREATE TABLESPACE' "$1"; }
valid_locale(){ [[ $1 =~ ^[A-Za-z0-9_.@-]+$ ]]; }

# counts for every ordinary table, as "schema.table count" (no row data)
readonly COUNT_SQL="SELECT n.nspname||'.'||c.relname||' '||(xpath('/row/c/text()', query_to_xml(format('select count(*) as c from %I.%I', n.nspname, c.relname), false, true, '')))[1]::text FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE c.relkind='r' AND n.nspname NOT IN ('pg_catalog','information_schema') AND n.nspname !~ '^pg_(toast|temp)' ORDER BY 1"
readonly LEDGER_SQL="SELECT count(*)||' '||encode(sha256(convert_to(coalesce(string_agg(name, ',' ORDER BY name),''),'UTF8')),'hex') FROM public.schema_migrations"

live(){ { printf 'BEGIN TRANSACTION READ ONLY;\n%s;\nROLLBACK;\n' "$1"; } | (cd / && runuser -u postgres -- psql -XAtqw -v ON_ERROR_STOP=1 -h /var/run/postgresql -p 5432 -d superso_production); }
tmpq(){ printf '%s;\n' "$2" | (cd / && runuser -u postgres -- "$BIN/psql" -XAtqw -v ON_ERROR_STOP=1 -h "$WORK/sock" -p "$PORT" -d "$1"); }

cleanup(){
  local rc=$?
  trap - EXIT
  if safe_work_dir "$WORK" && [ -d "$WORK" ]; then
    if [ -n "${BIN:-}" ] && [ -f "$WORK/data/postmaster.pid" ]; then
      (cd / && runuser -u postgres -- "$BIN/pg_ctl" -D "$WORK/data" -m fast -w -t 60 stop >/dev/null 2>&1) \
        || (cd / && runuser -u postgres -- "$BIN/pg_ctl" -D "$WORK/data" -m immediate -w stop >/dev/null 2>&1) || true
    fi
    rm -rf --one-file-system -- "$WORK"
    log "temporary instance stopped and wiped ($WORK)"
  fi
  exit "$rc"
}

main(){
  local dry=0 accept=0
  if [ "${1:-}" = --dry-run ]; then dry=1; shift; fi
  if [ "${1:-}" = --accept-drift ]; then accept=1; shift; fi
  if [ "$dry" = 1 ]; then
    cat <<EOF
DRY RUN — nothing is executed.
restore_gate (root on $HOST):
  - backup dir (arg or $STATE/last-backup): dump sha matches superso_production.dump.sha256; globals.sql present
  - live server major must be $PG_MAJOR; binaries $BIN (initdb, pg_ctl, pg_restore, psql)
  - free space under /var/lib/postgresql > 3 x live database size + 1 GiB; nothing listening as $WORK
  - as postgres: initdb -D $WORK/data --encoding=UTF8 --locale-provider=libc --locale=C.UTF-8 (peer auth); pg_ctl start with listen_addresses='' unix_socket_directories=$WORK/sock port=$PORT fsync=off
  - globals.sql with every PASSWORD clause stripped -> throwaway postgres db as its own superuser over the private socket
    (only 'role "postgres" already exists' may error); CREATE DATABASE with the live encoding/collation (libc)
  - pg_restore --exit-on-error (dump on stdin) into superso_production
  - live (READ ONLY transaction) vs restored: table set, per-table row counts, ledger count + names digest, key tables (${KEY_TABLES[*]})
  - reports (names and counts only) in $REPORT; always: pg_ctl stop, rm -rf $WORK
  - exit 0 pass (+ BACKUP_DIR/restore-gate.pass), 3 count drift, 1 failure
EOF
    exit 0
  fi
  [ "$(id -u)" = 0 ] || die "run as root"
  [ "$(hostname)" = "$HOST" ] || die "host is not $HOST"
  export PATH=/usr/sbin:/usr/bin:/sbin:/bin LC_ALL=C
  local d=${1:-}
  [ -n "$d" ] || d=$(cat "$STATE/last-backup")
  need "backup dir $d" test -d "$d"
  need "dump sha matches its record" test "$(sha_file "$d/superso_production.dump")" = "$(cat "$d/superso_production.dump.sha256")"
  need "globals.sql present" test -s "$d/globals.sql"
  need "globals.sql has no non-default tablespace" no_tablespaces "$d/globals.sql"
  local major dbsize avail enc coll ctype
  major=$(live "SELECT current_setting('server_version_num')::int/10000")
  need "live server major is $PG_MAJOR" test "$major" = "$PG_MAJOR"
  for b in initdb pg_ctl pg_restore psql; do need "$BIN/$b present" test -x "$BIN/$b"; done
  dbsize=$(live "SELECT pg_database_size('superso_production')")
  avail=$(df --output=avail -B1 /var/lib/postgresql | tail -n1 | tr -d ' ')
  need "free space > 3 x database size + 1 GiB" test "$avail" -gt $(( dbsize * 3 + 1073741824 ))
  IFS='|' read -r enc coll ctype < <(live "SELECT pg_encoding_to_char(encoding)||'|'||datcollate||'|'||datctype FROM pg_database WHERE datname='superso_production'")
  for v in "$enc" "$coll" "$ctype"; do valid_locale "$v" || die "unexpected locale value"; done
  safe_work_dir "$WORK" || die "work dir pattern"
  need "work dir absent" test ! -e "$WORK"
  install -d -m 0700 "$REPORT"
  trap cleanup EXIT
  install -d -m 0700 -o postgres -g postgres "$WORK" "$WORK/sock"
  (cd / && runuser -u postgres -- "$BIN/initdb" -D "$WORK/data" -U postgres --auth=peer --encoding=UTF8 --locale-provider=libc --locale=C.UTF-8 >/dev/null)
  (cd / && runuser -u postgres -- "$BIN/pg_ctl" -D "$WORK/data" -w -t 120 -l "$WORK/server.log" \
    -o "-c listen_addresses='' -c unix_socket_directories='$WORK/sock' -c port=$PORT -c fsync=off -c full_page_writes=off" start >/dev/null)
  need "temporary instance has no TCP listener" test "$(tmpq postgres "SELECT 'la=' || current_setting('listen_addresses')")" = "la="
  log "temporary instance up (socket only, port $PORT, PostgreSQL $major)"
  # globals: roles and grants; only the bootstrap role may already exist
  local g; g=$(strip_passwords "$d/globals.sql") || die "could not strip role passwords from globals"
  (cd / && runuser -u postgres -- "$BIN/psql" -Xqw -h "$WORK/sock" -p "$PORT" -d postgres) <<<"$g" > "$REPORT/globals.log" 2>&1 || true
  unset g
  local errs; errs=$(grep -c 'ERROR:' "$REPORT/globals.log" || true)
  local bad; bad=$(grep 'ERROR:' "$REPORT/globals.log" | grep -vc 'role "postgres" already exists' || true)
  need "globals restored ($errs expected 'postgres exists' errors only)" test "$bad" = 0
  tmpq postgres "CREATE DATABASE superso_production TEMPLATE template0 ENCODING '$enc' LOCALE_PROVIDER libc LC_COLLATE '$coll' LC_CTYPE '$ctype'" >/dev/null
  (cd / && runuser -u postgres -- "$BIN/pg_restore" --exit-on-error -h "$WORK/sock" -p "$PORT" -d superso_production) < "$d/superso_production.dump" > "$REPORT/restore.log" 2>&1 \
    || die "pg_restore failed (see $REPORT/restore.log)"
  log "restore completed"
  tmpq superso_production "$COUNT_SQL" > "$REPORT/restored.counts"
  live "$COUNT_SQL" > "$REPORT/live.counts"
  local lr ll
  lr=$(tmpq superso_production "$LEDGER_SQL"); ll=$(live "$LEDGER_SQL")
  log "ledger restored: ${lr%% *} rows; live: ${ll%% *} rows"
  need "ledger identical (count and names digest)" test "$lr" = "$ll"
  local t
  for t in "${KEY_TABLES[@]}"; do
    log "key table $t: live $(grep -m1 "^$t " "$REPORT/live.counts" | cut -d' ' -f2) restored $(grep -m1 "^$t " "$REPORT/restored.counts" | cut -d' ' -f2)"
  done
  log "tables: live $(wc -l < "$REPORT/live.counts"), restored $(wc -l < "$REPORT/restored.counts")"
  local rc=0
  compare_counts "$REPORT/live.counts" "$REPORT/restored.counts" > "$REPORT/drift.txt" || rc=$?
  case $rc in
    0) sha_file "$d/superso_production.dump" > "$d/restore-gate.pass"; chmod 0400 "$d/restore-gate.pass"
       log "RESTORE GATE PASS: every table restored with identical row counts";;
    2) cat "$REPORT/drift.txt"; die "table set differs between live and restored";;
    3) log "row counts differ in $(wc -l < "$REPORT/drift.txt") table(s) (name live restored):"; cat "$REPORT/drift.txt"
       if [ "$accept" = 1 ]; then
         { sha_file "$d/superso_production.dump"; echo "drift-accepted $(wc -l < "$REPORT/drift.txt") tables, report $REPORT/drift.txt"; } > "$d/restore-gate.pass"
         chmod 0400 "$d/restore-gate.pass"; log "RESTORE GATE PASS WITH ACCEPTED DRIFT (owner decision)"; return 0
       fi
       log "DRIFT: expected only if writes happened after the dump; investigate before the window"; exit 3;;
  esac
}

if [ "${R2_SOURCE_ONLY:-0}" != 1 ]; then main "$@"; fi
