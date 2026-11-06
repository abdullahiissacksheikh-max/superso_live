#!/usr/bin/env bash
# Synthetic rehearsal. Never reads application dotenv or connects to existing PostgreSQL.
set -euo pipefail
umask 077
repo="$(cd "$(dirname "$0")/../.." && pwd)"
work="$(mktemp -d /tmp/superso-restore.XXXXXX)"
api_pid=''
cleanup() {
  if [[ -n "$api_pid" ]]; then kill "$api_pid" 2>/dev/null || true; wait "$api_pid" 2>/dev/null || true; fi
  pg_ctl -D "$work/pg" -m immediate stop >/dev/null 2>&1 || true
  rm -rf "$work"
}
trap cleanup EXIT
unset DATABASE_URL PGHOSTADDR PGSERVICE PGSERVICEFILE PGDATABASE PGOPTIONS PGPASSWORD PGPASSFILE
export PGHOST="$work" PGPORT=55483 PGUSER="$(id -un)"
initdb -D "$work/pg" -A trust --no-locale >/dev/null
pg_ctl -D "$work/pg" -l "$work/postgres.log" -o "-h '' -k $work -p $PGPORT" -w start >/dev/null
createdb -T template0 source_fixture
createdb -T template0 restored_fixture
(cd "$repo/backend" && go build -o "$work/api" ./cmd/api)
port="$(python3 -c 'import socket; s=socket.socket(); s.bind(("127.0.0.1",0)); print(s.getsockname()[1])')"
# Existing API writes only to the fresh fixture database on the private socket.
(
 cd "$work"
 exec env -i PATH="$PATH" PORT="$port" APP_ENV=development JWT_SECRET="$(openssl rand -hex 32)" \
   DATABASE_URL="postgres:///source_fixture?host=$work&port=$PGPORT" ./api
) >"$work/api.log" 2>&1 &
api_pid=$!
ready=0
for attempt in {1..100}; do
  if curl -fsS --max-time 1 "http://127.0.0.1:$port/health" >/dev/null 2>&1; then ready=1; break; fi
  if ! kill -0 "$api_pid" 2>/dev/null; then break; fi
  sleep .2
done
[[ "$ready" == 1 ]] || { echo 'Disposable API did not start'; exit 1; }
kill "$api_pid"
wait "$api_pid" || true
api_pid=''
# Insert only a representative synthetic identity and project in the disposable database.
psql -X -v ON_ERROR_STOP=1 -q -d source_fixture <<'SQL'
WITH fixture AS (
  INSERT INTO admins(username,email,password_hash,full_name,role)
  VALUES ('restorefixture','restore@example.test','not-a-credential','Restore Fixture','developer') RETURNING id
)
INSERT INTO projects(developer_id,name,slug,timezone)
SELECT id,'Restore Fixture','restore-fixture','UTC' FROM fixture;
SQL
pg_dump --format=custom --no-owner --no-acl -f "$work/fixture.dump" source_fixture
pg_restore --exit-on-error --single-transaction --no-owner --no-acl -d restored_fixture "$work/fixture.dump"
for db in source_fixture restored_fixture; do
  pg_dump --schema-only --no-owner --no-acl "$db" | sed '/^\\restrict /d; /^\\unrestrict /d' >"$work/$db.schema"
  psql -XAt -v ON_ERROR_STOP=1 -d "$db" >"$work/$db.counts" <<'SQL'
SELECT format('SELECT %L || count(*)::text FROM %I.%I;',schemaname||'.'||tablename||'=',schemaname,tablename)
FROM pg_tables WHERE schemaname NOT IN ('pg_catalog','information_schema') ORDER BY schemaname,tablename
\gexec
SQL
  psql -XAt -v ON_ERROR_STOP=1 -d "$db" >"$work/$db.sequence" <<'SQL'
SELECT schemaname, sequencename, last_value FROM pg_sequences
WHERE schemaname NOT IN ('pg_catalog','information_schema') ORDER BY 1,2;
SELECT name FROM schema_migrations ORDER BY name;
SQL
done
# PostgreSQL 16 deparses a cast of a varchar[] literal as individually
# text-cast elements after SQL reparse. Normalize only that exact form.
python3 - "$work/source_fixture.schema" "$work/restored_fixture.schema" <<'PYCODE'
import pathlib, re, sys
literal = r"'[a-z_0-9]+'::character varying"
pattern = r"\(ARRAY\[(" + literal + r"(?:, " + literal + r")*)\]\)::text\[\]"
def canonical(path):
    return re.sub(pattern, lambda m: "ARRAY[" + ", ".join(
        "(" + v + ")::text" for v in m[1].split(", ")
    ) + "]", pathlib.Path(path).read_text())
if canonical(sys.argv[1]) != canonical(sys.argv[2]):
    raise SystemExit("FAIL schema mismatch outside known varchar-array cast rendering")
PYCODE
cmp "$work/source_fixture.counts" "$work/restored_fixture.counts"
cmp "$work/source_fixture.sequence" "$work/restored_fixture.sequence"
test "$(psql -XAt -d restored_fixture -c "SELECT count(*) FROM projects p JOIN admins a ON a.id=p.developer_id WHERE p.slug='restore-fixture' AND a.username='restorefixture'")" = 1
printf 'PASS synthetic restore: schema, %s table counts, sequences, migration history and project ownership match\n' "$(wc -l <"$work/source_fixture.counts" | tr -d ' ')"
pg_dump --version
shasum -a 256 "$work/fixture.dump"
