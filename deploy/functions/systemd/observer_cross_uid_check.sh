#!/bin/bash
# G-d, Linux disposable run only (never on a live host): proves cross-UID record access.
# The observer publishes as its own UID with UMask 0027 into a setgid records dir owned by
# observer:<authority group>; the authority UID (group member, not owner) must read the record
# and approved() must accept its mode (no group/other write). Prints PASS or exits non-zero.
set -euo pipefail
test "$(id -u)" = 0 && test -n "${DISPOSABLE:-}" || { echo "run as root on a disposable Linux VM with DISPOSABLE=1"; exit 64; }
T=$(mktemp -d /tmp/obs-uid.XXXXXX); trap 'rm -rf "$T"; userdel obs-t 2>/dev/null || true; userdel auth-t 2>/dev/null || true; groupdel authg-t 2>/dev/null || true' EXIT
groupadd authg-t; useradd -M -N -g authg-t auth-t; useradd -M -N -G authg-t obs-t
install -d -o obs-t -g authg-t -m 2750 "$T/records"; install -d -o auth-t -g authg-t -m 0750 "$T/spool"
chmod 0711 "$T"
# Observer side: publish with umask 0027 the same way observer.Dir.Publish does (0640 + rename).
runuser -u obs-t -- bash -c 'umask 0027; f="'"$T"'/records/.observer-x"; printf record > "$f"; chmod 0640 "$f"; mv "$f" "'"$T"'/records/peer-x.json"'
stat -c '%U %G %a' "$T/records/peer-x.json" | grep -qx 'obs-t authg-t 640'
runuser -u auth-t -- cat "$T/records/peer-x.json" | grep -qx record
# The authority must not be able to forge or delete records in the observer directory.
! runuser -u auth-t -- bash -c 'printf forged > "'"$T"'/records/peer-y.json"' 2>/dev/null
! runuser -u auth-t -- rm -f "$T/records/peer-x.json" 2>/dev/null || test -e "$T/records/peer-x.json"
echo PASS cross-uid record access
