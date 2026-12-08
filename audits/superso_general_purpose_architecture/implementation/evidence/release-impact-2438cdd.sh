#!/usr/bin/env bash
# ARCH-03 (A0) read-only Production impact assessment. Changes nothing.
# Run as: sudo bash /home/deploy/release-impact-2438cdd.sh
# Prints counts only (no document data, no user identifiers, no secrets).
set -uo pipefail
ENV=/home/deploy/.config/superso/api.env
[ "$(id -u)" = 0 ] || { echo "run with sudo"; exit 1; }
DBURL=$(python3 -c "
for l in open('$ENV'):
    if l.startswith('DATABASE_URL='): print(l.split('=',1)[1].strip().strip(chr(39)).strip(chr(34)))")
[ -n "$DBURL" ] || { echo "no DATABASE_URL"; exit 1; }
echo "== TRUSTED_PROXIES configured (value not printed): $(grep -c '^TRUSTED_PROXIES=.\+' "$ENV") ; header: $(grep '^TRUSTED_PROXY_HEADER=' "$ENV" | cut -d= -f2 || echo default X-Real-IP)"
PGOPTIONS='-c default_transaction_read_only=on' psql -X "$DBURL" -f /home/deploy/production_a0_impact_readonly.sql
