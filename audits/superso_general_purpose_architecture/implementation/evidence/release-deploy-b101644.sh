#!/usr/bin/env bash
# Superso release b101644 (closure release: payment read ownership,
# notification user scoping, F7/F8, would-deny counters, ARCH-14 token
# contexts, dashboard security additions) — read-only gates, backup +
# isolated restore test, backend activation with automatic rollback, then
# dashboard activation by atomic rename (runbook Phase H). One additive
# migration (authz_002_would_deny: new table). No Nginx change. Prints no
# secrets. ARCH-14: tokens issued before this release stay valid until they
# expire; a later ROLLBACK invalidates tokens issued by this release (users
# sign in again).
# Staged before (as deploy): backend/api-b101644 and frontend/dist-b101644.
# Run as: sudo bash /home/deploy/release-deploy-b101644.sh
set -uo pipefail
REL=b101644; PREV=a62c4f7; PREVSHA=18afa1cad3dee35b
APP=/home/deploy/apps/superso_live
CUR=/opt/superso/current
ENV=/home/deploy/.config/superso/api.env
SITE=/etc/nginx/sites-available/superso-api
TS=$(date -u +%Y%m%dT%H%M%SZ)
BK=/home/deploy/backups/superso-pre-$REL-$TS
say() { echo "[$(date -u +%H:%M:%S)] $*"; }
die() { say "STOPPED: $*"; exit 1; }
[ "$(id -u)" = 0 ] || die "run with sudo"
[ "$(git -C "$APP" rev-parse --short=7 HEAD)" = "$REL" ] || die "source is not $REL"
[ -x "$APP/backend/api-$REL" ] || die "staged binary missing"
FE=$APP/frontend
[ -s "$FE/dist-$REL/index.html" ] || die "staged dashboard dist-$REL missing"
[ ! -e "$FE/dist-before-$REL" ] || die "dist-before-$REL already exists"
[ ! -e "$CUR/api.prev-$PREV" ] || die "$CUR/api.prev-$PREV already exists"
DBURL=$(python3 -c "
for l in open('$ENV'):
    if l.startswith('DATABASE_URL='): print(l.split('=',1)[1].strip().strip(chr(39)).strip(chr(34)))")
[ -n "$DBURL" ] || die "no DATABASE_URL"
ro() { PGOPTIONS='-c default_transaction_read_only=on' psql -X -q -At "$DBURL" "$@"; }

# ── 0. Read-only gates ───────────────────────────────────────────────────────
say "gate: live services"
curl -fsS --max-time 5 http://127.0.0.1:8080/ready >/dev/null || die "live API is not ready before the change"
[ "$(sha256sum "$CUR/api" | cut -c1-16)" = "$PREVSHA" ] || die "running binary is not the $PREV build"
nginx -t 2>/dev/null || die "live Nginx config does not validate"
say "gate: staged binary build info"
/usr/local/go/bin/go version -m "$APP/backend/api-$REL" 2>/dev/null | grep -E 'vcs.revision' | sed 's/^/  /'
say "gate: staged dashboard"
printf '  live index.html %s\n  new  index.html %s\n' "$(sha256sum "$FE/dist/index.html" | cut -c1-16)" "$(sha256sum "$FE/dist-$REL/index.html" | cut -c1-16)"
say "gate: key-only payment reads of user payments during the transition (count only)"
printf '  transition reads logged in the last 30 days: %s\n' "$(journalctl -u superso-api.service --since '30 days ago' --no-pager -o cat 2>/dev/null | grep -c "key-only read of a user's payment (transition)")"
printf '  would_deny table present before (expect f): %s\n' "$(ro -c "SELECT to_regclass('public.project_policy_would_deny') IS NOT NULL")"
say "GATES PASSED"

# ── 1. Backup ────────────────────────────────────────────────────────────────
umask 077; mkdir -p "$BK"; chown deploy:deploy "$BK"; chmod 700 "$BK"
say "backup to $BK"
echo "$PREV" > "$BK/previous-commit.txt"
cp -p "$CUR/api" "$BK/api-$PREV" || die "binary backup"
sha256sum "$CUR/api" > "$BK/api-$PREV.sha256"
cp -p "$ENV" "$BK/api.env" && cp -p /etc/systemd/system/superso-api.service "$BK/"
cp -p "$SITE" "$BK/nginx-superso-api.site" || die "nginx site backup"
chmod 600 "$BK"/*
pg_dump --format=custom --no-owner --no-acl --file="$BK/superso_production.dump" "$DBURL" || die "pg_dump failed"
chmod 600 "$BK/superso_production.dump"
pg_restore --list "$BK/superso_production.dump" > "$BK/dump.list" || die "dump unreadable"
say "dump $(du -h "$BK/superso_production.dump" | cut -f1), $(grep -c 'TABLE DATA' "$BK/dump.list") table data entries"
sha256sum "$BK/superso_production.dump" > "$BK/superso_production.dump.sha256"

# ── 2. Isolated restore test ─────────────────────────────────────────────────
T=$(sudo -u deploy mktemp -d /home/deploy/restore-test.XXXXXX)
cleanup_test() { sudo -u deploy /usr/lib/postgresql/18/bin/pg_ctl -D "$T/pg" -m immediate stop >/dev/null 2>&1; rm -rf "$T"; }
sudo -u deploy /usr/lib/postgresql/18/bin/initdb -D "$T/pg" -A trust -U postgres --no-locale >/dev/null || { cleanup_test; die "initdb"; }
sudo -u deploy /usr/lib/postgresql/18/bin/pg_ctl -D "$T/pg" -l "$T/log" -o "-F -k $T -p 55433 -c listen_addresses=''" -w start >/dev/null || { cleanup_test; die "test cluster start"; }
sudo -u deploy createdb -h "$T" -p 55433 -U postgres restoretest
chmod 644 "$BK/superso_production.dump"
sudo -u deploy pg_restore --exit-on-error --no-owner --no-acl -h "$T" -p 55433 -U postgres -d restoretest "$BK/superso_production.dump" 2> "$T/restore.err"; RC=$?
chmod 600 "$BK/superso_production.dump"
[ $RC = 0 ] || { tail -3 "$T/restore.err"; cleanup_test; die "restore test failed"; }
COUNTSQL="SELECT format('SELECT %L||''=''||count(*) FROM %I.%I;',tablename,schemaname,tablename) FROM pg_tables WHERE schemaname='public' ORDER BY 1 \gexec"
echo "$COUNTSQL" | sudo -u deploy psql -X -q -At -h "$T" -p 55433 -U postgres -d restoretest > "$T/restored.counts"
echo "$COUNTSQL" | ro > "$T/live.counts"
DIFF=$(diff "$T/restored.counts" "$T/live.counts" | grep -c '^[<>]')
say "restore test: $(wc -l < "$T/restored.counts") tables restored, $(wc -l < "$T/live.counts") live; differing count lines: $DIFF"
MISSING=$(comm -23 <(cut -d= -f1 "$T/live.counts" | sort) <(cut -d= -f1 "$T/restored.counts" | sort) | wc -l)
cleanup_test
[ "$MISSING" = 0 ] || die "restored copy is missing $MISSING tables"
say "BACKUP AND RESTORE GATE PASSED"

# ── 3. Activate backend ──────────────────────────────────────────────────────
install -o root -g root -m 755 "$APP/backend/api-$REL" "$CUR/api.next"
cp -p "$CUR/api" "$CUR/api.prev-$PREV"
mv -f "$CUR/api.next" "$CUR/api"
SINCE=$(date '+%Y-%m-%d %H:%M:%S')
say "restarting superso-api.service"
systemctl restart superso-api.service
ok=0
for i in $(seq 1 90); do
  if curl -fsS --max-time 3 http://127.0.0.1:8080/health >/dev/null 2>&1 && curl -fsS --max-time 5 http://127.0.0.1:8080/ready >/dev/null 2>&1; then ok=1; break; fi
  sleep 2
done
journalctl -u superso-api.service --since "$SINCE" --no-pager -o cat 2>/dev/null | grep -E '"migration"|migration applied|token legacy|level":"ERROR"|"msg":"(server listening|starting)"' | sed -E 's/"(DATABASE_URL|password|secret)[^,]*//g' | cut -c1-160 | tail -10
if [ $ok != 1 ]; then
  say "NEW BACKEND UNHEALTHY — rolling back binary"
  mv -f "$CUR/api.prev-$PREV" "$CUR/api"; systemctl restart superso-api.service
  for i in $(seq 1 60); do curl -fsS --max-time 3 http://127.0.0.1:8080/ready >/dev/null 2>&1 && { say "rollback healthy"; break; }; sleep 2; done
  die "deployment rolled back"
fi
say "backend healthy: PID $(systemctl show superso-api.service -p MainPID --value) sha $(sha256sum "$CUR/api" | cut -c1-16)"
# Post-release smoke (no credentials): payment scope enforcement needs a
# project key; unauthenticated route behavior and health are checked here.
for u in https://api.superso.live/health https://api.superso.live/ready https://superso.live/; do
  printf '  %s %s\n' "$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 "$u")" "$u"
done
printf '  %s %s\n' "$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 https://api.superso.live/v1/database/collections)" "/v1/database/collections without key (expect 401)"
printf '  %s %s\n' "$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 https://api.superso.live/v1/v1/payment/gateway)" "/v1/v1/payment/gateway without key (expect 401 via alias)"
printf '  %s %s\n' "$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 https://api.superso.live/api/v1/projects/00000000-0000-0000-0000-000000000000/payment/gateway)" "/api/v1/projects/<id>/payment/gateway without session (expect 401)"
printf '  %s %s\n' "$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 https://api.superso.live/api/v1/projects/00000000-0000-0000-0000-000000000000/security/policies)" "/api/v1/projects/<id>/security/policies without session (expect 401)"
say "activating dashboard (atomic rename)"
cd "$FE"
sudo -u deploy mv dist "dist-before-$REL" && sudo -u deploy mv "dist-$REL" dist
printf '  dashboard index.html %s\n' "$(sha256sum dist/index.html | cut -c1-16)"
printf '  %s %s\n' "$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 https://superso.live/)" "https://superso.live/ after switch"
printf '  %s %s\n' "$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 https://api.superso.live/api/v1/projects/00000000-0000-0000-0000-000000000000/payment/gateway/callback-hosts)" "callback-hosts without session (expect 401)"
printf '  %s %s\n' "$(curl -s -o /dev/null -w '%{http_code}' --max-time 10 https://api.superso.live/api/v1/projects/00000000-0000-0000-0000-000000000000/security/would-deny)" "security/would-deny without session (expect 401)"
printf '  would_deny table present after (expect t): %s\n' "$(ro -c "SELECT to_regclass('public.project_policy_would_deny') IS NOT NULL")"
say "DEPLOYMENT COMPLETE — backup $BK. Rollback (invalidates tokens issued since activation — users sign in again; the additive would-deny table may stay): backend: sudo mv $CUR/api.prev-$PREV $CUR/api && sudo systemctl restart superso-api.service; dashboard: cd $FE && sudo -u deploy mv dist dist-failed-$REL && sudo -u deploy mv dist-before-$REL dist"
