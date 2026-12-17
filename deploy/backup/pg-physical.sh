#!/usr/bin/env bash
# PostgreSQL archive_command / restore_command and physical base snapshots.
set -euo pipefail
umask 077
: "${RESTIC_REPOSITORY:?}" "${RESTIC_PASSWORD_FILE:?}" "${STAGE:?}" "${CLUSTER_ID:?}"
[[ "$STAGE" =~ ^(development|staging|production)$ && "$CLUSTER_ID" =~ ^[0-9]+$ ]] || exit 2
prefix="stage=$STAGE,system=$CLUSTER_ID"
snapshot() {
  restic snapshots --json --tag "$1" | python3 -Ic '
import sys,json
rows=json.load(sys.stdin)
if len(rows)>1: sys.exit("ambiguous archive")
if rows: print(rows[0]["id"])'
}
cluster() {
  [[ "$(pg_controldata "$1" | awk '/Database system identifier/ {print $NF}')" == "$CLUSTER_ID" ]]
}
export LC_ALL=C
case "${1:-}" in
  base)
    [[ "${2:-$STAGE}" == "$STAGE" ]] || { echo "Stage mismatch" >&2; exit 2; }
    [[ "$(psql -XAt -v ON_ERROR_STOP=1 -c 'SELECT system_identifier FROM pg_control_system()')" == "$CLUSTER_ID" ]] || exit 2
    # Single tablespace. Fetch requires enough wal_keep_size to span the backup.
    exec restic backup --tag "$prefix,type=physical" --stdin-filename base.tar --stdin-from-command -- pg_basebackup -Ft -X fetch -D - -w ;;
  extract)
    [[ "$2" =~ ^[a-f0-9]{64}$ && -d "$3" && ! -L "$3" && -z "$(ls -A "$3")" ]] || exit 2
    restic snapshots --json --tag "$prefix,type=physical" | python3 -Ic 'import sys,json; sys.exit(not any(r["id"]==sys.argv[1] for r in json.load(sys.stdin)))' "$2"
    restic dump "$2" /base.tar | tar -xf - -C "$3"
    cluster "$3" ;;
  archive|restore)
    [[ "$3" =~ ^([A-F0-9]{24}(\.[A-F0-9]{8}\.backup|\.partial)?|[A-F0-9]{8}\.history)$ ]] || exit 2
    cluster .
    tag="$prefix,type=wal,file=$3"
    id=$(snapshot "$tag")
    if [[ "$1" == archive ]]; then
      [[ -s "$2" && "${2##*/}" == "$3" ]] || exit 2
      if [[ -n "$id" ]]; then
        restic dump "$id" "/$3" | cmp - "$2"
      else
        restic backup --tag "$tag" --stdin-filename "$3" --stdin-from-command -- cat "$2"
      fi
    else
      [[ -n "$id" ]] || exit 1
      tmp=$(mktemp "$2.XXXXXX")
      trap 'rm -f "$tmp"' EXIT
      restic dump "$id" "/$3" >"$tmp"
      [[ -s "$tmp" ]]
      mv -f "$tmp" "$2"
    fi ;;
  *) exit 2 ;;
esac
