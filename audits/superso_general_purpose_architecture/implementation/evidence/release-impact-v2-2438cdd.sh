#!/usr/bin/env bash
# ARCH-03 read-only impact assessment v2; writes the report to /home/deploy/impact-2438cdd.txt (counts only).
# Run as: sudo bash /home/deploy/release-impact-v2-2438cdd.sh
set -uo pipefail
ENV=/home/deploy/.config/superso/api.env; OUT=/home/deploy/impact-2438cdd.txt
[ "$(id -u)" = 0 ] || { echo "run with sudo"; exit 1; }
DBURL=$(python3 -c "
for l in open('$ENV'):
    if l.startswith('DATABASE_URL='): print(l.split('=',1)[1].strip().strip(chr(39)).strip(chr(34)))")
{
  echo "== 0. TRUSTED_PROXIES set (value not printed): $(grep -c '^TRUSTED_PROXIES=.\+' "$ENV"); TRUSTED_PROXY_HEADER: $(grep '^TRUSTED_PROXY_HEADER=' "$ENV" | cut -d= -f2)"
  echo "   TRUSTED_PROXIES entries are loopback only: $(grep '^TRUSTED_PROXIES=' "$ENV" | cut -d= -f2- | tr ',' '\n' | grep -vcE '^ *(127\.0\.0\.1|::1|127\.0\.0\.0/8) *$') non-loopback entries"
  PAGER=cat PGOPTIONS='-c default_transaction_read_only=on' psql -X "$DBURL" -f /home/deploy/production_a0_impact_v2_readonly.sql
} > "$OUT" 2>&1
chown deploy:deploy "$OUT"; chmod 600 "$OUT"
echo "report written: $OUT ($(wc -l < "$OUT") lines)"
