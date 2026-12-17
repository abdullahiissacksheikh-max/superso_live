#!/usr/bin/env bash
# Superso PostgreSQL encrypted off-host backup with restic (Contabo S3).
#
# Usage: pg-backup.sh <stage> [backup|freshness|failed]
#   backup     dump and upload (default)
#   freshness  alert if the newest database snapshot is too old
#   failed     alert that the backup unit failed (systemd OnFailure)
#
# The dump is streamed into the encrypted repository; no plaintext copy is
# written to disk. Needs restic 0.17 or newer (--stdin-from-command).
#
# Required environment (systemd EnvironmentFile):
#   STAGE                  development | staging | production
#   RESTIC_REPOSITORY      e.g. s3:https://eu2.contabostorage.com/superso-backups/production
#   RESTIC_PASSWORD_FILE   file holding the repository passphrase (mode 400,
#                          owned by the user running this script)
#   AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY   backup bucket only
#   PGHOST, PGPORT, PGDATABASE, PGUSER         see create-backup-role.sql
#   PGPASSFILE             password file for the backup role
# Optional:
#   DUMP_TIMEOUT_SECONDS   default 3600
#   RESTIC_KEEP_DAILY / _WEEKLY / _MONTHLY     default 7 / 4 / 3
#   RESTIC_PRUNE           default 0. Only an authorized maintenance job may set 1;
#                          prune from the recovery operator's machine instead
#   BACKUP_GLOBALS         1 to include roles (without passwords); default 1
#   BACKUP_MAX_AGE_HOURS   freshness limit; default 26
#   ALERT_WEBHOOK_URL      receives {"text": "..."} on failure
#
set -euo pipefail
export AWS_DEFAULT_REGION="${AWS_DEFAULT_REGION:-eu-central}"

STAGE="${STAGE:-${1:-}}"
MODE="${2:-backup}"
if [[ -z "$STAGE" ]]; then
  echo "ERROR: STAGE not set" >&2
  exit 1
fi

case "$STAGE" in development|staging|production) ;; *) echo "Unknown stage" >&2; exit 2;; esac
[[ -z "${1:-}" || "$1" == "$STAGE" ]] || { echo "Stage mismatch" >&2; exit 2; }
case "$MODE" in backup|failed|freshness) ;; *) echo "Unknown backup mode" >&2; exit 2;; esac
alerted=""
alert() {
  alerted=1
  local msg="superso pg-backup [$STAGE] FAILED: $1"
  echo "ERROR: $1" >&2
  if [[ -n "${ALERT_WEBHOOK_URL:-}" ]]; then
    msg="${msg//\\/\\\\}"
    curl -s -f -m 30 -X POST -H 'Content-Type: application/json' \
      --data "{\"text\":\"${msg//\"/\\\"}\"}" "$ALERT_WEBHOOK_URL" >/dev/null || echo "ERROR: alert not delivered" >&2
  fi
}
fail() { alert "$1"; exit 1; }
# Anything that ends the script unexpectedly (an unset variable, a signal) alerts too.
trap 'code=$?; [[ $code == 0 || -n "$alerted" ]] || alert "stopped with status $code"' EXIT

if [[ "$MODE" == failed ]]; then
  alert "the backup unit failed; see journalctl -u superso-pg-backup@$STAGE"
  exit 0
fi

: "${RESTIC_REPOSITORY:?}" "${PGDATABASE:?}"

if [[ "$MODE" == freshness ]]; then
  age="$(restic snapshots --tag "stage=$STAGE,database=$PGDATABASE,type=pg_dump" --json | python3 -c '
import datetime, json, re, sys
times = [re.sub(r"\.\d+", "", s["time"]).replace("Z", "+00:00") for s in json.load(sys.stdin)]
if not times:
    sys.exit("no snapshot")
newest = max(datetime.datetime.fromisoformat(t) for t in times)
print(int((datetime.datetime.now(datetime.timezone.utc) - newest).total_seconds() // 3600))
')" || fail "cannot read any database snapshot"
  [[ "$age" -lt "${BACKUP_MAX_AGE_HOURS:-26}" ]] || fail "newest database snapshot is $age hours old"
  echo "newest database snapshot: $age hours old"
  exit 0
fi
[[ "$MODE" == backup ]] || fail "unknown mode $MODE"

DUMP_TIMEOUT="${DUMP_TIMEOUT_SECONDS:-3600}"
TIMEOUT_BIN="$(command -v timeout || command -v gtimeout)" || fail "GNU timeout is required"
restic backup --help | grep -q -- --stdin-from-command || fail "restic 0.17 or newer is required"

# save <type> <filename> <command...>: stream a command's output into its own
# snapshot. A failing command leaves no snapshot behind.
save() {
  local type="$1" name="$2"
  shift 2
  restic backup --tag "stage=$STAGE" --tag "database=$PGDATABASE" --tag "type=$type" \
    --stdin-filename "$name" --stdin-from-command -- "$TIMEOUT_BIN" "$DUMP_TIMEOUT" "$@" 2>&1
}

echo "[$(date -u +%Y-%m-%dT%H:%M:%SZ)] pg-backup starting — stage=$STAGE database=$PGDATABASE"

if [[ "${BACKUP_GLOBALS:-1}" == "1" ]]; then
  save globals globals.sql pg_dumpall --globals-only --no-role-passwords || fail "globals backup failed"
fi

# Ownership and grants are kept: choose to drop them at restore time, if ever.
save pg_dump database.dump pg_dump --format=custom || fail "database backup failed for $PGDATABASE"

restic check 2>&1 || fail "restic check failed — the repository may be corrupt"

if [[ "${RESTIC_PRUNE:-0}" == "1" ]]; then
  # Group by tags, not paths, so each kind of snapshot of this stage and
  # database is kept under its own policy.
  restic forget \
    --tag "stage=$STAGE,database=$PGDATABASE" \
    --group-by host,tags \
    --keep-daily "${RESTIC_KEEP_DAILY:-7}" \
    --keep-weekly "${RESTIC_KEEP_WEEKLY:-4}" \
    --keep-monthly "${RESTIC_KEEP_MONTHLY:-3}" \
    --prune 2>&1 || fail "restic forget/prune failed"
fi

echo "[$(date -u +%Y-%m-%dT%H:%M:%SZ)] pg-backup complete — stage=$STAGE"
