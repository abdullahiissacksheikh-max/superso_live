#!/bin/bash
# Apply or roll back the clamd AppArmor local override (S9). Root, under the
# release lock, with the exact file contents pinned by the activation manifest.
#   apparmor-apply.sh apply  <pinned-local-file>   (backs up any existing override)
#   apparmor-apply.sh rollback
set -euo pipefail
LOCAL=/etc/apparmor.d/local/usr.sbin.clamd
BACKUP=/var/lib/superso-artifact/apparmor-local-usr.sbin.clamd.backup
PROFILE=/etc/apparmor.d/usr.sbin.clamd
test -f "$PROFILE" || { echo "no clamd profile installed" >&2; exit 1; }
case "${1:-}" in
apply)
  test -f "$2"
  install -d -m 0700 "$(dirname "$BACKUP")"
  if [ -e "$LOCAL" ] && [ ! -e "$BACKUP" ]; then cp -p "$LOCAL" "$BACKUP"; fi
  [ -e "$LOCAL" ] || : > "$BACKUP.absent"
  install -m 0644 -o root -g root "$2" "$LOCAL"
  apparmor_parser -r "$PROFILE"
  echo "applied";;
rollback)
  if [ -e "$BACKUP.absent" ]; then rm -f "$LOCAL" "$BACKUP.absent"; elif [ -e "$BACKUP" ]; then cp -p "$BACKUP" "$LOCAL"; fi
  apparmor_parser -r "$PROFILE"
  echo "rolled back";;
*) echo "usage: $0 apply <file> | rollback" >&2; exit 64;;
esac
