#!/usr/bin/env bash
set -euo pipefail
umask 077
export LC_ALL=C STAGE=development PGUSER=postgres PGDATABASE=postgres PGPORT=55697
root=$(mktemp -d /tmp/pitr.XXXXXX)
export PGHOST="$root" RESTIC_REPOSITORY="$root/repo" RESTIC_PASSWORD_FILE="$root/key" RESTIC_CACHE_DIR="$root/cache"
unset RESTIC_PASSWORD RESTIC_PASSWORD_COMMAND PGSERVICE PGHOSTADDR
physical="$(cd "$(dirname "$0")" && pwd)/pg-physical.sh"
cp "$physical" "$root/tool"
tool="$root/tool"
cleanup() {
  for name in src dst gap; do
    if [[ -f "$root/$name/postmaster.pid" ]]; then pg_ctl -D "$root/$name" -m immediate stop || return; fi
  done
  rm -rf "$root"
}
trap cleanup EXIT
openssl rand -hex 32 >"$RESTIC_PASSWORD_FILE"
restic init >/dev/null
openssl rand -hex 32 >"$root/escrow-key"
escrow() { RESTIC_PASSWORD_FILE="$root/escrow-key" RESTIC_REPOSITORY="$root/escrow" restic "$@"; }
escrow init >/dev/null
initdb -D "$root/src" --no-locale -E UTF8 -U postgres -A trust >/dev/null
export CLUSTER_ID=$(pg_controldata "$root/src" | awk '/Database system identifier/ {print $NF}')
cat >>"$root/src/postgresql.conf" <<CONF
listen_addresses = ''
unix_socket_directories = '$root'
port = $PGPORT
archive_mode = on
archive_command = '$tool archive %p %f'
wal_keep_size = '128MB'
CONF
sql() { psql -XAt -v ON_ERROR_STOP=1 -c "$1"; }
start() { pg_ctl -D "$root/$1" -l "$root/log" start || { tail -25 "$root/log"; exit 1; }; }
start src
sql "CREATE ROLE reader; CREATE TABLE events(id serial, v text); GRANT SELECT ON events TO reader"
if "$tool" base staging; then exit 1; fi
echo 'PASS mismatched physical timer stage rejected'
"$tool" base development
id=$(restic snapshots --json --tag type=physical | python3 -Ic 'import json,sys; print(json.load(sys.stdin)[0]["id"])')
mkdir "$root/assets" "$root/recovered" "$root/dst"
openssl rand -hex 32 >"$root/app-key"
for f in object artifact; do openssl rand -hex 48 >"$root/assets/$f"; done
openssl enc -aes-256-cbc -pbkdf2 -salt -pass file:"$root/app-key" -in "$root/assets/object" -out "$root/assets/cipher"
(cd "$root"; restic backup --tag assets assets; escrow backup --tag escrow app-key)
rm "$root/app-key"
escrow check --read-data >/dev/null
sql 'CHECKPOINT'
sql 'SELECT pg_switch_wal()'
sql "INSERT INTO events(v) VALUES ('before')"
target=$(sql "SELECT clock_timestamp()")
sleep 1
sql "INSERT INTO events(v) VALUES ('after')"
segment=$(sql "SELECT pg_walfile_name(pg_current_wal_insert_lsn())")
sql 'SELECT pg_switch_wal()'
for i in {1..120}; do
  [[ ! -f "$root/src/pg_wal/archive_status/$segment.done" ]] || break
  sleep 1
done
[[ -f "$root/src/pg_wal/archive_status/$segment.done" ]] || { tail "$root/log"; exit 1; }
pg_ctl -D "$root/src" -m fast stop
"$tool" extract "$id" "$root/dst"
cd "$root/dst"
if "$tool" restore pg_wal/gap FFFFFFFFFFFFFFFFFFFFFFFF || [[ -e pg_wal/gap ]]; then exit 1; fi
echo 'PASS missing segment refused'
cat >>postgresql.conf <<CONF
archive_mode = off
restore_command = '$tool restore %p %f'
recovery_target_time = '$target'
recovery_target_action = 'promote'
CONF
touch recovery.signal
mkdir "$root/gap"
"$tool" extract "$id" "$root/gap"
cp postgresql.conf recovery.signal "$root/gap/"
cat >"$root/withhold" <<'SH'
#!/usr/bin/env bash
echo "restore request $2, withheld $MISSING" >&2
if [[ "$2" == "$MISSING" ]]; then
  echo "$2" > "$PGHOST/withheld"
  exit 1
fi
exec "$PGHOST/tool" restore "$1" "$2"
SH
chmod 700 "$root/withhold"
echo "restore_command = '$root/withhold %p %f'" >>"$root/gap/postgresql.conf"
echo "hot_standby = off" >>"$root/gap/postgresql.conf"
export MISSING="$segment"
pg_ctl -D "$root/gap" -l "$root/gap.log" start || true
# pg_ctl can report readiness at consistency before the target is reached.
for i in {1..60}; do [[ -f "$root/gap/postmaster.pid" ]] || break; sleep 1; done
[[ "$(cat "$root/withheld")" == "$segment" && ! -f "$root/gap/postmaster.pid" ]]
grep -q 'recovery ended before configured recovery target was reached' "$root/gap.log" || { tail "$root/gap.log"; exit 1; }
echo 'PASS required post-base segment withheld, recovery failed before promotion'
start dst
for i in {1..60}; do [[ "$(sql 'SELECT pg_is_in_recovery()')" == f ]] && break; sleep 1; done
[[ "$(sql "SELECT string_agg(v,',') FROM events")" == before ]]
[[ "$(sql "SELECT has_table_privilege('reader','events','SELECT') AND NOT pg_is_in_recovery()")" == t ]]
[[ "$(sql "SELECT nextval('events_id_seq')")" -gt 1 ]]
echo 'PASS exact-time restore, grants, sequence and promotion'
restic restore latest --tag assets --target "$root/recovered"
escrow restore latest --tag escrow --target "$root/recovered"
cd "$root/recovered"
diff -r ../assets assets
openssl enc -d -aes-256-cbc -pbkdf2 -pass file:app-key -in assets/cipher | cmp - assets/object
restic check --read-data >/dev/null
echo 'PASS artifacts, local files, key recovery and encrypted repository check'
