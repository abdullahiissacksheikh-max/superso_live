#!/usr/bin/env bash
# Disposable backup-and-restore drill for pg-backup.sh. Never point it at a
# shared or production database or bucket: it writes marker rows and a role.
# The restore goes into a brand-new cluster, as after losing the database host.
#
# Required: PGHOST PGPORT PGUSER (a disposable cluster), DRILL_SOURCE_DB,
#           DRILL_S3_URL (e.g. s3:http://127.0.0.1:19000/drill-bucket),
#           AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY
set -euo pipefail
export LC_ALL=C
unset PGHOSTADDR PGSERVICE RESTIC_PASSWORD RESTIC_PASSWORD_COMMAND ALERT_WEBHOOK_URL

[[ "$PGHOST" == /* && "$DRILL_SOURCE_DB" =~ ^superso_drill_[A-Za-z0-9_]+$ ]] || { echo "Dedicated local drill database required" >&2; exit 2; }
[[ "$DRILL_S3_URL" == s3:http://127.0.0.1:* || "$DRILL_S3_URL" == /* ]] || { echo "Local disposable repository required" >&2; exit 2; }
for tool in pg_ctl initdb pg_dump pg_restore restic curl python3 openssl; do
  command -v "$tool" >/dev/null || { echo "Missing drill tool $tool" >&2; exit 2; }
done
here="$(cd "$(dirname "$0")" && pwd)"
work="$(mktemp -d)"
restored="drill_restore"
sock="$(mktemp -d /tmp/drill.XXXXXX)" # unix socket paths are limited to about 100 bytes
hook=""
trap 'if [[ -n "$hook" ]]; then kill "$hook" 2>/dev/null || true; fi; pg_ctl -D "$work/cluster" -m immediate stop >/dev/null 2>&1 || true; rm -rf "$work" "$sock"' EXIT

pass() { echo "PASS: $1"; }
fail() { echo "FAIL: $1" >&2; exit 1; }

export RESTIC_REPOSITORY="$DRILL_S3_URL/$(date -u +%s)-$$"
export RESTIC_PASSWORD_FILE="$work/recovery-key"
export RESTIC_CACHE_DIR="$work/cache"
(umask 277; openssl rand -base64 32 >"$RESTIC_PASSWORD_FILE")
restic init >/dev/null

marker="drill-plaintext-marker-$(openssl rand -hex 8)"
psql -d "$DRILL_SOURCE_DB" -qc "CREATE TABLE IF NOT EXISTS backup_drill_marker(v text); TRUNCATE backup_drill_marker; INSERT INTO backup_drill_marker VALUES ('$marker')"

psql -d "$DRILL_SOURCE_DB" -qc "DO \$\$ BEGIN IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname='drill_reader') THEN CREATE ROLE drill_reader; END IF; END \$\$; GRANT SELECT ON backup_drill_marker TO drill_reader"

# One row per table: name, row count and an order-independent content hash.
fingerprint() {
  psql -d "$1" -At -c "SELECT format('SELECT %L, count(*), coalesce(md5(string_agg(md5(t::text), '''' ORDER BY md5(t::text))), ''-'') FROM %I.%I t;', schemaname||'.'||tablename, schemaname, tablename) FROM pg_tables WHERE schemaname NOT IN ('pg_catalog','information_schema') ORDER BY 1" |
    psql -d "$1" -At -f -
}

# The backup runs as the read-only role the runbook creates, never as owner.
psql -d postgres -qtc "SELECT 1 FROM pg_roles WHERE rolname='superso_backup'" | grep -q 1 ||
  psql -d postgres -q -v password="'$(openssl rand -hex 16)'" -f "$here/create-backup-role.sql"

run_backup() {
  STAGE="$1" PGUSER=superso_backup PGDATABASE="$DRILL_SOURCE_DB" RESTIC_PRUNE=1 RESTIC_KEEP_DAILY=1 RESTIC_KEEP_WEEKLY=1 RESTIC_KEEP_MONTHLY=1 \
    bash "$here/pg-backup.sh" "$1" >"$work/backup.log" 2>&1 || { cat "$work/backup.log" >&2; fail "backup ($1)"; }
}
count() { restic snapshots --tag "stage=$1" --json | python3 -c 'import json,sys; print(len(json.load(sys.stdin)))'; }

run_backup staging
for _ in 1 2 3; do sleep 1; run_backup development; done
pass "encrypted backups created"
# One database snapshot and one globals snapshot per stage survive.
[[ "$(count development)" == 2 ]] || fail "retention kept $(count development) development snapshots, policy allows 2"
[[ "$(count staging)" == 2 ]] || fail "another stage's snapshot was pruned"
pass "retention prunes its own stage only"

# A dump that fails leaves no snapshot and raises a JSON alert.
python3 -I -c '
import http.server, sys
class H(http.server.BaseHTTPRequestHandler):
    def do_POST(s):
        open(sys.argv[1], "ab").write(s.rfile.read(int(s.headers["Content-Length"])) + b"\n")
        s.send_response(200); s.end_headers()
    def log_message(*a): pass
srv = http.server.HTTPServer(("127.0.0.1", 0), H)
open(sys.argv[2], "w").write(str(srv.server_port))
srv.serve_forever()
' "$work/alerts" "$work/alert-port" &
hook=$!
for _ in $(seq 50); do [[ -s "$work/alert-port" ]] && break; sleep 0.1; done
export ALERT_WEBHOOK_URL="http://127.0.0.1:$(cat "$work/alert-port")"
if STAGE=development PGUSER=superso_backup PGDATABASE=no_such_database bash "$here/pg-backup.sh" development >"$work/fail.log" 2>&1; then
  fail "backup of a missing database succeeded"
fi
[[ -z "$(restic snapshots --tag database=no_such_database,type=pg_dump --json | grep -o short_id)" ]] || fail "failed dump left a snapshot"
python3 -I -c 'import json,sys; assert "FAILED" in json.loads(open(sys.argv[1]).readline())["text"]' "$work/alerts" || fail "no JSON alert"
pass "failed dump leaves no snapshot and alerts"

STAGE=development PGDATABASE="$DRILL_SOURCE_DB" bash "$here/pg-backup.sh" development freshness >/dev/null || fail "fresh backup reported stale"
if STAGE=development BACKUP_MAX_AGE_HOURS=0 PGDATABASE="$DRILL_SOURCE_DB" bash "$here/pg-backup.sh" development freshness >/dev/null 2>&1; then
  fail "stale backup not reported"
fi
kill "$hook" 2>/dev/null || true
hook=""
unset ALERT_WEBHOOK_URL
pass "freshness check reports stale backups"

restic check --read-data >/dev/null 2>&1 || fail "repository integrity"
pass "integrity check reads all data"

for type in pg_dump globals; do
  restic restore latest --tag "stage=development,database=$DRILL_SOURCE_DB,type=$type" --target "$work/restore" >/dev/null
done
dump="$(find "$work/restore" -name database.dump)"
globals="$(find "$work/restore" -name globals.sql)"
[[ -s "$dump" && -s "$globals" ]] || fail "dump or globals missing from snapshot"
initdb --no-locale -E UTF8 -D "$work/cluster" -U "$PGUSER" -A trust >/dev/null

pg_ctl -D "$work/cluster" -o "-c listen_addresses='' -k $sock -p 55699" -l "$work/cluster.log" start >/dev/null || { tail "$work/cluster.log" >&2; exit 1; }
new() { PGHOST="$sock" PGPORT=55699 "$@"; }
# Roles first. The bootstrap role already exists, so only that error is allowed.
new psql -d postgres -q -f "$globals" >/dev/null 2>"$work/globals.err"
if grep ERROR "$work/globals.err" | grep -vq "role \"$PGUSER\" already exists"; then cat "$work/globals.err" >&2; fail "globals restore"; fi
new createdb "$restored"
new pg_restore --exit-on-error -d "$restored" "$dump"
fingerprint "$DRILL_SOURCE_DB" >"$work/source.txt"
new bash -c "$(declare -f fingerprint); fingerprint $restored" >"$work/restored.txt"
[[ -s "$work/source.txt" ]] || fail "source fingerprint is empty"
diff "$work/source.txt" "$work/restored.txt" || fail "restored data differs"
pass "restore matches source: $(wc -l <"$work/source.txt" | tr -d ' ') tables"
[[ "$(new psql -d "$restored" -At -c 'SELECT v FROM backup_drill_marker')" == "$marker" ]] || fail "marker row"

[[ "$(new psql -d "$restored" -At -c "SELECT has_table_privilege('drill_reader','backup_drill_marker','SELECT')")" == t ]] || fail "grants were not restored"
pass "grants restored"

(umask 077; echo "not-the-key" >"$work/wrong-key")
if RESTIC_PASSWORD_FILE="$work/wrong-key" restic snapshots >/dev/null 2>&1; then fail "wrong recovery key opened the repository"; fi
pass "wrong recovery key is refused"

# Mirror the repository to disk to look at what is actually stored.
RESTIC_FROM_PASSWORD_FILE="$RESTIC_PASSWORD_FILE" restic -r "$work/mirror" init >/dev/null
restic -r "$work/mirror" copy --from-repo "$RESTIC_REPOSITORY" --from-password-file "$RESTIC_PASSWORD_FILE" >/dev/null
if grep -rqa -e "$marker" -e "backup_drill_marker" "$work/mirror"; then fail "plaintext found in repository"; fi
pass "repository holds no plaintext"
pack="$(find "$work/mirror/data" -type f -print -quit)"
chmod u+w "$pack"
printf 'corrupt' | dd of="$pack" bs=1 seek=40 conv=notrunc 2>/dev/null
if restic -r "$work/mirror" check --read-data >/dev/null 2>&1; then fail "corruption went undetected"; fi
pass "corrupted pack is detected"
