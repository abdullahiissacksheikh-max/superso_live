#!/bin/bash
# R2 production API deploy: Functions schema (113 -> 123), grants, control plane (ENG-048, agent 04).
#
# Prepared offline. Running it is a Production change: it needs the owner's R2 authorization
# for each action. Root on vmi3850216 only, inside tmux/screen. Built from the R1 package
# (same guard, locks, invariants and backup) and infra's promote/P5 contract.
#
# Usage: r2_api_deploy.sh [--dry-run] <command> [args]
#   preflight    read-only: R1 live (exe 89c84fe2, flag off), ledger 113, invariants, pins, params, disk
#   backup       pg_dump + globals + unit/nginx capture into /root/superso-r2/backup-<ts>
#   plan         read-only `migrate -plan` (Functions); saves the plan JSON
#   approve      writes the protected migration approval (owner-authorized act; interactive)
#   window       the migration window (freeze, migrate, promote, P5, start R2, settle, P5 again)
#   verify       read-only: R2 live, ledger 123, flag on, invariants, P5 gate passes
#   rollback-b   R1 binary 89c84fe2 + FUNCTIONS_CONTROL_PLANE_ENABLED=true; no SQL, grants kept
# --dry-run prints the plan for <command> and exits; it needs no root and touches nothing.
#
# Facts this relies on (source at 76efa23):
#   - The API never migrates (cmd/api/main.go "Only cmd/migrate may apply DDL"); its startup
#     check needs the exact ledger for the catalog chosen by FUNCTIONS_CONTROL_PLANE_ENABLED
#     (113 = flag off, 123 = flag on). After the migration every start needs the flag true.
#   - cmd/migrate: -stage production -revision <R2> -functions (-plan | -approval
#     /etc/superso/production/migration-approved/<R2>); credential MIGRATION_DATABASE_URL only,
#     no PG* variables; approval = {plan, approved, backup_sha256, backup_unix, expires_unix}.
#   - Infra contract: promote.sql (one transaction, idempotent; needs superso_live disconnected),
#     p5_gate.sql (read-only, prints exactly `P5 PASS <sha256 of p5_manifest.json>`),
#     rollback_grants.sql (never run here). All run AS superso_production_ddl over TCP
#     127.0.0.1:5432 in a systemd-run sandbox like agent17 grants(): the password comes from
#     MIGRATION_DATABASE_URL (EnvironmentFile) into the psql environment, never argv; SQL on stdin.
#   - After promote: a one-shot `pg_dump --schema-only` as superso-backup proves the backup grant.
#   - SUPERSO_BACKGROUND_WORKERS must stay unset in production.
# Secrets: env-file values and keys are never read (key NAMES only, for the workers check);
# the migration credential reaches cmd/migrate only through systemd's EnvironmentFile=.

set -Eeuo pipefail
umask 077

readonly HOST=vmi3850216
readonly UNIT=superso-owner.service
readonly UNIT_FILE=/etc/systemd/system/superso-owner.service
readonly UNIT_FILE_SHA=8a0da396ae893a9e8f025c24f1ff86f4f1e154a4f095638e80c1ddfbd5a34e62
readonly DROPIN_DIR=/etc/systemd/system/superso-owner.service.d
readonly STORAGE_DROPIN=$DROPIN_DIR/storage.conf
readonly STORAGE_BODY=$'[Service]\nEnvironment=SUPERSO_STORAGE_ENABLED=true'
readonly R1_DROPIN=$DROPIN_DIR/r1-release.conf
readonly R2_DROPIN=$DROPIN_DIR/r2-release.conf
readonly FLAG_DROPIN=$DROPIN_DIR/70-functions-control-plane.conf
readonly FLAG_BODY=$'# R2: Functions control plane. Required on every start once the ledger has 123 rows.\n[Service]\nEnvironment=FUNCTIONS_CONTROL_PLANE_ENABLED=true'
readonly OWNER_ROOT=/opt/superso/owner
readonly R1_REV=bf98b84c5edb28744bd4ef2b308cae6fd1699f22
readonly R1_SHA=89c84fe25a84fc345142fad1d8b1b17d0a8589ddd0875a189551a1aac4a17ddb
readonly R2_REV=76efa23172044eb24802992c0c2b4255952569bc
readonly R1_PATH=$OWNER_ROOT/$R1_REV/api
readonly R2_DIR=$OWNER_ROOT/$R2_REV
readonly R2_PATH=$R2_DIR/api
readonly R2_MIGRATE=$R2_DIR/migrate
readonly LEDGER_BEFORE=113 LEDGER_AFTER=123
readonly NFT_FILE=/etc/superso/limited/full.nft
readonly NFT_FAMILY=inet NFT_NAME=superso_api_full
readonly NFT_RULE_RE='84\.247\.188\.51 tcp dport 8443 accept'
readonly STATE=/root/superso-r2
readonly STAGE=/var/lib/superso-r2-stage
readonly PARAMS=${R2_PARAMS:-$STAGE/params}
readonly MIGRATION_ENV=/etc/superso/db/production.migration
readonly APPROVAL=/etc/superso/production/migration-approved/$R2_REV
readonly WATCH=/usr/local/libexec/superso-owner-watch
readonly WATCH_SHA=0c44053befaa3d0ea102e3ce1fc1d7ef7abf93470bccb34de6926f5a8e3df03e
readonly REFRESH=/usr/local/libexec/superso-owner-refresh
readonly REFRESH_SHA=211d538c98cb09a3fb96c832ed0e810b372a6af5fd85b58e08f258df97f09ea0
readonly TRUST=/etc/superso/limited/trust3a.json
readonly LIVE_CRL=/etc/superso/limited/owner-ca.crl
readonly LIVE_CA=/etc/superso/limited/owner-ca.pem
readonly LEAF=/etc/superso/limited/owner-current.pem
readonly LOCKS=(/opt/superso/.release.lock /opt/superso-staging/.release.lock)
readonly LOCAL_BACKUP_UNIT=superso-local-backup.service
readonly SETTLE=150
readonly PROMOTE_SHA=86ba303d587b6239db71c42fa414089b183c9a56f5266767dc3366560222f1f9      # infra r2-tools
readonly P5_MANIFEST_SHA=f9e54fddd4337c9978ec908ea1503b74036337a970a52e2228f387b5a77d2bde  # infra r2-tools
# R2 production-recipe build (infra, two clean clones at 76efa23, byte-identical; go1.25.0,
# -trimpath, CGO off, linux/amd64, vcs.modified=false). The params must name exactly these.
readonly R2_API_PIN=263f904d8dda7fda2288abdce245f91b07958216da9596fe1e61996b6bbae28d
readonly R2_MIGRATE_PIN=1117fe505b8ef7706c2d0791ded6fdcb248e940619d5457028eecc287cf87ae8
# Current infra r2-tools (not the earlier rollback_grants draft); params must name exactly these.
readonly P5_GATE_PIN=3673ce27f0d4756939f8a7cc5ed3fa5ed9bdb54a53498cc560373b0a9f124c66
readonly ROLLBACK_GRANTS_PIN=b765cd21da9f9b8173bb9a2ada314ab16d610a3c93500368d01e1d73fbda45b0
TS=$(date -u +%Y%m%dT%H%M%SZ)
readonly TS
# params (read from $PARAMS by load_params; never sourced)
# PROMOTE_SHA and P5_MANIFEST_SHA are pinned above; p5_gate/rollback_grants shas come from gen_p5.py.
P_KEYS=(R2_API_SHA R2_MIGRATE_SHA PROMOTE_SQL P5_GATE_SQL P5_GATE_SHA P5_MANIFEST ROLLBACK_GRANTS_SQL ROLLBACK_GRANTS_SHA)
# superso-local-backup.service identity (host facts, 25 Dec): User/Group superso-backup, this env
# file (root 0600, PGDATABASE + restic keys, no PGHOST/PGPASSFILE), peer auth over the socket.
readonly LOCAL_BACKUP_ENV=/etc/superso/local-backup.env
# pg_hba rejects host connections for superso_production_ddl to any other database.
readonly DDL_DB=superso_production

# ---------------------------------------------------------------- pure helpers (self-tested)
log(){ printf '[r2-api %s] %s\n' "$(date -u +%H:%M:%SZ)" "$*"; }
die(){ printf '[r2-api %s] FAIL: %s\n' "$(date -u +%H:%M:%SZ)" "$*" >&2; exit 1; }
need(){ local m=$1; shift; if "$@"; then log "ok: $m"; else die "$m"; fi; }
differs(){ [ -n "$1" ] && [ "$1" != "$2" ]; }
is_hex40(){ [[ $1 =~ ^[0-9a-f]{40}$ ]]; }
is_hex64(){ [[ $1 =~ ^[0-9a-f]{64}$ ]]; }
sha_file(){
  if command -v sha256sum >/dev/null 2>&1; then sha256sum -- "$1" | cut -c1-64
  else shasum -a 256 -- "$1" | cut -c1-64; fi
}
sha_ok(){
  is_hex64 "$2" || return 1
  [ -f "$1" ] && [ ! -L "$1" ] || return 1
  [ "$(sha_file "$1")" = "$2" ]
}
parse_execstart(){ sed -n 's/^{ path=\([^ ;]*\) ;.*/\1/p' | head -n1; }
minute_blocked(){ case $1 in 0[4-9]|3[4-9]) return 0;; *) return 1;; esac; }
storage_body_ok(){ [ -f "$1" ] && [ ! -L "$1" ] && [ "$(cat -- "$1")" = "$STORAGE_BODY" ]; }
flag_body_ok(){ [ -f "$1" ] && [ ! -L "$1" ] && [ "$(cat -- "$1")" = "$FLAG_BODY" ]; }
nft_file_has_rule(){ grep -qE "ip daddr $NFT_RULE_RE" -- "$1"; }
release_dropin_body(){  # REV LABEL
  printf '# %s release %s. Remove this file to return to the unit ExecStart.\n' "$2" "$1"
  printf '[Service]\nExecStart=\nExecStart=%s/%s/api\n' "$OWNER_ROOT" "$1"
}
# load_params FILE: strict KEY=value lines; every key in P_KEYS exactly once; shas 64-hex;
# paths absolute without "..". Exports P_<KEY>. Nothing is sourced or evaluated.
load_params(){
  local f=$1 line k v seen=" "
  [ -f "$f" ] && [ ! -L "$f" ] || return 1
  while IFS= read -r line || [ -n "$line" ]; do
    case $line in ''|'#'*) continue;; esac
    [[ $line =~ ^([A-Z0-9_]+)=([^[:space:]]+)$ ]] || return 1
    k=${BASH_REMATCH[1]} v=${BASH_REMATCH[2]}
    [[ " ${P_KEYS[*]} " == *" $k "* ]] || return 1
    [[ $seen == *" $k "* ]] && return 1
    case $k in
      *_SHA) is_hex64 "$v" || return 1;;
      *) [[ $v == /* && $v != *..* && $v =~ ^[A-Za-z0-9/._-]+$ ]] || return 1;;
    esac
    printf -v "P_$k" '%s' "$v"
    seen+="$k "
  done < "$f"
  for k in "${P_KEYS[@]}"; do [[ $seen == *" $k "* ]] || return 1; done
}
# p5_line_ok OUTPUT MANIFEST_SHA: exactly one line "P5 PASS <manifest sha>".
p5_line_ok(){ is_hex64 "$2" && [ "$1" = "P5 PASS $2" ]; }
# compose_approval PLANJSON BACKUP_SHA BACKUP_UNIX: prints the approval cmd/migrate accepts.
compose_approval(){
  python3 -I - "$1" "$2" "$3" <<'PY'
import json,sys
plan=json.load(open(sys.argv[1]))
sha,at=sys.argv[2],int(sys.argv[3])
assert set(plan)=={"stage","revision","binary_sha256","catalog_sha256","history_sha256","legacy","functions","pending"}
print(json.dumps({"plan":plan,"approved":True,"backup_sha256":sha,"backup_unix":at,"expires_unix":at+3600},sort_keys=True))
PY
}
# check_approval FILE PLANJSON BACKUP_SHA NOW MIN_LEFT [PENDING]: mirrors cmd/migrate approve() and
# requires MIN_LEFT seconds of validity and the plan to equal PLANJSON. PENDING (default 10) is
# the expected pending count; a partial-ledger recovery passes 123 - ledger, and the pending names
# must then be the tail of functions_001..010.
check_approval(){
  python3 -I - "$@" <<'PY'
import json,re,sys
f,planf,sha,now,left=sys.argv[1],sys.argv[2],sys.argv[3],int(sys.argv[4]),int(sys.argv[5])
want=int(sys.argv[6]) if len(sys.argv)>6 else 10
a=json.load(open(f)); p=json.load(open(planf))
ok=(set(a)=={"plan","approved","backup_sha256","backup_unix","expires_unix"} and a["approved"] is True
    and a["plan"]==p and re.fullmatch(r"[0-9a-f]{64}",a["backup_sha256"]) and a["backup_sha256"]!="0"*64
    and a["backup_sha256"]==sha and now-3600<=a["backup_unix"]<=now and now+left<=a["expires_unix"]<=a["backup_unix"]+3600
    and p["stage"]=="production" and p["functions"] is True and 1<=want<=10 and len(p["pending"])==want
    and all(n.startswith("functions_0") for n in p["pending"])
    and [int(n[10:13]) for n in p["pending"]]==list(range(11-want,11)))
sys.exit(0 if ok else 1)
PY
}
dropins_are(){
  local have want
  have=$(systemctl show -p DropInPaths --value "$UNIT" | tr ' ' '\n' | grep -F '/superso-owner.service.d/' | sort || true)
  want=$(printf '%s\n' "$@" | sort)
  [ "$have" = "$want" ]
}

# ---------------------------------------------------------------- host probes
sql(){ printf '%s;\n' "$1" | (cd / && runuser -u postgres -- psql -XAtqw -v ON_ERROR_STOP=1 -h /var/run/postgresql -p 5432 -d superso_production); }
# ddl_sql FILE SECONDS: run FILE as superso_production_ddl (TCP 127.0.0.1:5432), as agent17 grants().
# The credential stays in the transient unit: EnvironmentFile= -> helper -> PGPASSWORD for psql.
# The helper refuses unless the credential names exactly superso_production_ddl@127.0.0.1:5432/superso_production,
# and psql is always started with -d superso_production (never postgres/template0/template1).
readonly DDL_HELPER="import os,sys,urllib.parse as u
db='$DDL_DB'
t=u.urlsplit(os.environ['MIGRATION_DATABASE_URL'])
if db!='superso_production' or t.username!='superso_production_ddl' or t.hostname!='127.0.0.1' or t.port!=5432 or t.path!='/'+db or not t.password:sys.exit('ddl target refused')
os.execve('/usr/bin/psql',['psql','-Xqw','-v','ON_ERROR_STOP=1','-h','127.0.0.1','-p','5432','-U','superso_production_ddl','-d',db],dict(PGPASSWORD=u.unquote(t.password),PGSSLMODE='disable',PATH='/usr/bin:/bin'))"
ddl_sql(){
  [ "$DDL_DB" = superso_production ] || die "DDL runner may only target superso_production"
  systemd-run --quiet --pipe --wait --collect --service-type=exec --expand-environment=no \
    -p SupplementaryGroups=superso-owner-ddl -p DynamicUser=yes -p PrivateTmp=yes -p ProtectHome=yes -p ProtectSystem=strict \
    -p PrivateDevices=yes -p NoNewPrivileges=yes -p CapabilityBoundingSet= -p ProtectKernelTunables=yes \
    -p ProtectControlGroups=yes -p ProtectKernelModules=yes -p 'RestrictAddressFamilies=AF_UNIX AF_INET' \
    -p IPAddressDeny=any -p IPAddressAllow=127.0.0.1/32 -p MemoryMax=512M -p MemorySwapMax=0 -p TasksMax=48 \
    -p LimitCORE=0 -p UMask=0077 -p "RuntimeMaxSec=$2" -p "EnvironmentFile=$MIGRATION_ENV" \
    -p TemporaryFileSystem=/etc/superso:ro -p 'InaccessiblePaths=/etc/superso-functions /opt/superso /opt/superso-staging' \
    /usr/bin/python3 -IBS -c "$DDL_HELPER" < "$1"
}
# backup_grant_proof: one-shot schema-only dump with the identity of superso-local-backup.service
# (User/Group superso-backup, its env file, peer auth over the socket, no password); output
# discarded. Must exit 0: proves the backup grant after promote.
backup_grant_proof(){
  systemd-run --quiet --pipe --wait --collect --service-type=exec \
    -p User=superso-backup -p Group=superso-backup -p "EnvironmentFile=$LOCAL_BACKUP_ENV" \
    -p Environment=PGHOST=/var/run/postgresql -p ProtectSystem=strict -p PrivateTmp=yes -p RuntimeMaxSec=300 \
    /usr/bin/pg_dump --schema-only --no-password -d superso_production -f /dev/null < /dev/null
}
# backup_identity_check (preflight): same transient identity, connectivity only, so that after
# promote only the new grant can make backup_grant_proof fail.
backup_identity_check(){
  local out
  out=$(systemd-run --quiet --pipe --wait --collect --service-type=exec \
    -p User=superso-backup -p Group=superso-backup -p "EnvironmentFile=$LOCAL_BACKUP_ENV" \
    -p Environment=PGHOST=/var/run/postgresql -p ProtectSystem=strict -p PrivateTmp=yes -p RuntimeMaxSec=60 \
    /usr/bin/psql -XAtqw --no-password -d superso_production -c 'select 1' < /dev/null) || return 1
  [ "$out" = 1 ]
}
http_local(){ runuser -u www-data -- env -i /usr/bin/curl -q --noproxy '*' -s --max-time 4 -o /dev/null -w '%{http_code}' "http://127.0.0.1:19081/$1" 2>/dev/null || true; }
http_edge(){ local host=$1 path=$2; shift 2; curl -q --noproxy '*' -s --max-time 5 --resolve "$host:443:127.0.0.1" -o /dev/null -w '%{http_code}' "$@" "https://$host$path" 2>/dev/null || true; }
watch_check(){
  sha_ok "$WATCH" "$WATCH_SHA" || { log "superso-owner-watch is not the pinned v2"; return 1; }
  sha_ok "$REFRESH" "$REFRESH_SHA" || { log "superso-owner-refresh is not the pinned v2"; return 1; }
  python3 -I -c "exec(open('$WATCH').read().split(\"if __name__=='__main__':\")[0]); check()"
}
nrestarts(){ systemctl show -p NRestarts --value "$UNIT"; }
execstart_path(){ systemctl show -p ExecStart --value "$UNIT" | parse_execstart; }
invocation(){ systemctl show -p InvocationID --value "$UNIT"; }
unit_env(){ systemctl show -p Environment --value "$UNIT"; }
main_exe_sha(){
  local pid; pid=$(systemctl show -p MainPID --value "$UNIT")
  [ "${pid:-0}" -gt 0 ] || return 1
  sha256sum "/proc/$pid/exe" | cut -c1-64
}
nft_live_has_rule(){ grep -qE "$NFT_RULE_RE" <<<"$(nft list chain "$NFT_FAMILY" "$NFT_NAME" local_out)"; }
ledger(){ sql 'select count(*) from public.schema_migrations'; }
wait_ready(){ local _; for _ in $(seq 1 120); do [ "$(http_local ready)" = 200 ] && return 0; sleep 0.5 8>&- 9>&-; done; return 1; }
crl_ok_for(){
  local dir next
  dir=$(python3 -I -c 'import json,sys;print(json.load(open(sys.argv[1]))["new_ca_dir"])' "$TRUST") || return 1
  openssl crl -in "$dir/owner-ca.crl" -noout -verify -CAfile "$dir/owner-ca.pem" >/dev/null 2>&1 || return 1
  cmp -s <(tail -c "$(stat -c %s "$dir/owner-ca.crl")" "$LIVE_CRL") "$dir/owner-ca.crl" || return 1
  next=$(openssl crl -in "$dir/owner-ca.crl" -noout -nextupdate | cut -d= -f2-)
  [ -n "$next" ] && [ $(( $(date -u -d "$next" +%s) - $(date -u +%s) )) -gt "$1" ] || return 1
  openssl verify -crl_check -CRLfile "$LIVE_CRL" -CAfile "$LIVE_CA" "$LEAF" >/dev/null 2>&1
}
crl_deadline(){
  local dir
  dir=$(python3 -I -c 'import json,sys;print(json.load(open(sys.argv[1]))["new_ca_dir"])' "$TRUST" 2>/dev/null) || { echo unknown; return 0; }
  openssl crl -in "$dir/owner-ca.crl" -noout -nextupdate 2>/dev/null | cut -d= -f2- || echo unknown
}
# Key NAMES only: no env file value is ever printed or kept.
env_files(){ systemctl show -p EnvironmentFiles --value "$UNIT" | grep -o '/[^ ]*'; }
env_files_key_absent(){  # KEY absent from every EnvironmentFile= of the unit (names only)
  local f n=0
  for f in $(env_files); do
    n=$(( n + $(grep -cE "^[[:space:]]*(export[[:space:]]+)?$1[[:space:]]*=" "$f" || true) ))
  done
  [ "$n" = 0 ]
}
env_key_absent(){ env_files_key_absent "$1" && ! grep -q "$1=" <<<"$(unit_env)"; }
# EnvironmentFile= overrides Environment=, so the Functions flags must come only from the unit/drop-ins.
functions_flags_not_in_env_files(){
  env_files_key_absent FUNCTIONS_CONTROL_PLANE_ENABLED && env_files_key_absent FUNCTIONS_NATIVE_RUNTIME_ENABLED
}
unit_stopped(){ case $(systemctl is-active "$UNIT" || true) in inactive|failed) return 0;; *) return 1;; esac; }
root_dir_ok(){ [ -d "$1" ] && [ ! -L "$1" ] && [ "$(stat -c %u "$1")" = 0 ] && [ $(( 0$(stat -c %a "$1") & 022 )) = 0 ]; }
root_file_ok(){ [ -f "$1" ] && [ ! -L "$1" ] && [ "$(stat -c %u "$1")" = 0 ] && [ $(( 0$(stat -c %a "$1") & 022 )) = 0 ]; }

require_root(){ [ "$(id -u)" = 0 ] || die "run as root"; [ "$(hostname)" = "$HOST" ] || die "host is not $HOST"; }
take_locks(){
  local fd=9 l
  for l in "${LOCKS[@]}"; do
    [ -f "$l" ] || die "missing release lock $l"
    eval "exec $fd<\"\$l\""
    flock -w 30 "$fd" || die "release lock busy: $l"
    fd=$((fd-1))
  done
  log "holding both release locks (watchdog and CRL refresh will skip)"
}
wait_window(){
  for _ in $(seq 1 40); do minute_blocked "$(date -u +%M)" || return 0; log "waiting: CRL timer window"; sleep 15 8>&- 9>&-; done
  die "still inside the CRL timer window"
}
record(){ install -d -m 0700 "$STATE"; printf '%s=%s\n' "$1" "$2" >> "$STATE/record-$TS.env"; }
params_pins_ok(){
  [ "$P_R2_API_SHA" = "$R2_API_PIN" ] && [ "$P_R2_MIGRATE_SHA" = "$R2_MIGRATE_PIN" ] &&
  [ "$P_P5_GATE_SHA" = "$P5_GATE_PIN" ] && [ "$P_ROLLBACK_GRANTS_SHA" = "$ROLLBACK_GRANTS_PIN" ]
}
params(){
  [ -f "$PARAMS" ] && [ ! -L "$PARAMS" ] && [ "$(stat -c '%u %a' "$PARAMS")" = "0 600" ] || die "params file $PARAMS must be root-owned 0600"
  load_params "$PARAMS" || die "params file $PARAMS missing or malformed (keys: ${P_KEYS[*]})"
  params_pins_ok || die "params shas are not the pinned set (api $R2_API_PIN, migrate $R2_MIGRATE_PIN, p5_gate $P5_GATE_PIN, rollback_grants $ROLLBACK_GRANTS_PIN)"
}

# cmd/migrate under a transient sandboxed unit. The credential comes only from EnvironmentFile=;
# this script never opens that file. Output: the plan JSON on stdout.
MIGRATE_UNIT=
migrate_run(){  # $1 = -plan | -approval PATH
  sha_ok "$R2_MIGRATE" "$R2_MIGRATE_PIN" || die "installed migrate is not sha $R2_MIGRATE_PIN"
  MIGRATE_UNIT=superso-r2-migrate-$TS-${1#-}
  systemd-run --unit="$MIGRATE_UNIT" --quiet --pipe --wait --collect --service-type=exec --expand-environment=no \
    -p "EnvironmentFile=$MIGRATION_ENV" -p PrivateTmp=yes -p ProtectHome=yes -p ProtectSystem=strict \
    -p PrivateDevices=yes -p NoNewPrivileges=yes -p CapabilityBoundingSet= -p 'RestrictAddressFamilies=AF_UNIX AF_INET' \
    -p IPAddressDeny=any -p IPAddressAllow=127.0.0.1/32 -p MemoryMax=512M -p TasksMax=64 -p RuntimeMaxSec=900 \
    -p UMask=0077 -p LimitCORE=0 -p 'InaccessiblePaths=/etc/superso-functions /opt/superso-staging /etc/superso/limited' \
    "$R2_MIGRATE" -stage production -revision "$R2_REV" -functions "$@" < /dev/null
}

# ---------------------------------------------------------------- checks
check_invariants(){  # $1 = expected ledger
  need "unit file unchanged (refresh pin)" sha_ok "$UNIT_FILE" "$UNIT_FILE_SHA"
  need "unit loads from $UNIT_FILE" test "$(systemctl show -p FragmentPath --value "$UNIT")" = "$UNIT_FILE"
  need "storage.conf present, exact content" storage_body_ok "$STORAGE_DROPIN"
  need "nft file keeps the Garage 8443 rule" nft_file_has_rule "$NFT_FILE"
  need "live nft table keeps the Garage 8443 rule" nft_live_has_rule
  need "schema_migrations = $1" test "$(ledger)" = "$1"
  need "SUPERSO_BACKGROUND_WORKERS unset (unit and env-file key names)" env_key_absent SUPERSO_BACKGROUND_WORKERS
}
check_serving(){  # $1 = expected exe sha
  need "service active" test "$(systemctl is-active "$UNIT")" = active
  need "running exe sha $1" test "$(main_exe_sha)" = "$1"
  need "local /health 200" test "$(http_local health)" = 200
  need "local /ready 200" test "$(http_local ready)" = 200
  need "nginx api.superso.live/health 200" test "$(http_edge api.superso.live /health)" = 200
  need "storage route /v1/storage/buckets without key = 401" test "$(http_edge api.superso.live /v1/storage/buckets)" = 401
  need "watchdog check passes" watch_check
}
flag_is(){ grep -q "FUNCTIONS_CONTROL_PLANE_ENABLED=$1" <<<"$(unit_env)" && ! grep -q "FUNCTIONS_CONTROL_PLANE_ENABLED=$2" <<<"$(unit_env)"; }
p5_gate(){  # $1 = label for the record
  local out
  need "p5_gate.sql pinned" sha_ok "$P_P5_GATE_SQL" "$P_P5_GATE_SHA"
  need "p5_manifest.json pinned" sha_ok "$P_P5_MANIFEST" "$P5_MANIFEST_SHA"
  out=$(ddl_sql "$P_P5_GATE_SQL" 120) || die "P5 gate ($1) failed"
  need "P5 gate ($1): exactly 'P5 PASS $P5_MANIFEST_SHA'" p5_line_ok "$out" "$P5_MANIFEST_SHA"
  record "p5_$1" "$out"
}
staged_ok(){
  need "R2 api staged, sha 263f904d" sha_ok "$STAGE/api" "$R2_API_PIN"
  need "R2 migrate staged, sha 1117fe50" sha_ok "$STAGE/migrate" "$R2_MIGRATE_PIN"
  need "promote.sql root-owned, pinned" sha_ok "$P_PROMOTE_SQL" "$PROMOTE_SHA"
  need "promote.sql not group/other writable" root_file_ok "$P_PROMOTE_SQL"
  need "p5_gate.sql root-owned, pinned" sha_ok "$P_P5_GATE_SQL" "$P_P5_GATE_SHA"
  need "p5_gate.sql not group/other writable" root_file_ok "$P_P5_GATE_SQL"
  need "p5_manifest.json pinned" sha_ok "$P_P5_MANIFEST" "$P5_MANIFEST_SHA"
  need "local backup env file present (not opened)" test -f "$LOCAL_BACKUP_ENV"
  need "OS user superso-backup exists" id -u superso-backup
  need "rollback_grants.sql pinned (kept for the owner, never run here)" sha_ok "$P_ROLLBACK_GRANTS_SQL" "$P_ROLLBACK_GRANTS_SHA"
}

# ---------------------------------------------------------------- commands
do_preflight(){
  require_root
  params
  need "R2 drop-ins absent" test ! -e "$R2_DROPIN" -a ! -e "$FLAG_DROPIN"
  need "ExecStart is the R1 release" test "$(execstart_path)" = "$R1_PATH"
  need "R1 binary on disk sha 89c84fe2" sha_ok "$R1_PATH" "$R1_SHA"
  need "Functions flags absent from env files (names only)" functions_flags_not_in_env_files
  need "R1 drop-in exact" test "$(cat "$R1_DROPIN")" = "$(release_dropin_body "$R1_REV" "R1 storage")"
  need "drop-ins are storage.conf + r1-release.conf" dropins_are "$STORAGE_DROPIN" "$R1_DROPIN"
  need "unit environment: FUNCTIONS_CONTROL_PLANE_ENABLED=false" flag_is false true
  need "unit environment: SUPERSO_STORAGE_ENABLED=true" grep -q 'SUPERSO_STORAGE_ENABLED=true' <<<"$(unit_env)"
  check_invariants "$LEDGER_BEFORE"
  check_serving "$R1_SHA"
  need "superso_live can log in" test "$(sql "select rolcanlogin from pg_roles where rolname='superso_live'")" = t
  need "migration env file present (not opened)" test -f "$MIGRATION_ENV"
  need "new-CA owner CRL valid >= 3 h, tail of live CRL, leaf verifies" crl_ok_for 10800
  staged_ok
  need "superso-backup identity connects (psql select 1, peer)" backup_identity_check
  if [ -e "$R2_DIR" ]; then
    need "existing R2 dir holds the pinned api" sha_ok "$R2_PATH" "$P_R2_API_SHA"
    need "existing R2 dir holds the pinned migrate" sha_ok "$R2_MIGRATE" "$P_R2_MIGRATE_SHA"
  fi
  record preflight_invocation "$(invocation)"
  record nrestarts_preflight "$(nrestarts)"
  log "preflight passed; record $STATE/record-$TS.env"
}

do_backup(){
  require_root
  local d=$STATE/backup-$TS dbsize avail ndata nlive
  install -d -m 0700 -o root -g root "$STATE" "$d"
  dbsize=$(sql "select pg_database_size('superso_production')")
  avail=$(df --output=avail -B1 "$STATE" | tail -n1 | tr -d ' ')
  need "free space > 3 x database size + 2 GiB" test "$avail" -gt $(( dbsize * 3 + 2147483648 ))
  date -u +%s > "$d/backup_unix"
  (cd / && runuser -u postgres -- pg_dump -Fc -h /var/run/postgresql -p 5432 -d superso_production) > "$d/superso_production.dump"
  need "dump written" test -s "$d/superso_production.dump"
  (cd / && runuser -u postgres -- pg_dumpall --globals-only -h /var/run/postgresql -p 5432) > "$d/globals.sql"
  need "globals written" test -s "$d/globals.sql"
  systemctl cat "$UNIT" > "$d/unit.txt"
  nginx -T > "$d/nginx-T.txt" 2>/dev/null
  (cd / && runuser -u postgres -- pg_restore --list) < "$d/superso_production.dump" > "$d/dump.list"
  ndata=$(grep -c ' TABLE DATA ' "$d/dump.list" || true)
  nlive=$(sql "select count(*) from pg_class c join pg_namespace n on n.oid=c.relnamespace where c.relkind='r' and n.nspname not in ('pg_catalog','information_schema') and n.nspname !~ '^pg_(toast|temp)'")
  need "dump TOC has TABLE DATA for every live table ($ndata/$nlive)" test "$ndata" -eq "$nlive"
  sha_file "$d/superso_production.dump" > "$d/superso_production.dump.sha256"
  chmod 0400 "$d"/*
  if systemctl cat "$LOCAL_BACKUP_UNIT" >/dev/null 2>&1; then
    systemctl start "$LOCAL_BACKUP_UNIT"
    need "on-host restic snapshot succeeded" test "$(systemctl show -p Result --value "$LOCAL_BACKUP_UNIT")" = success
  fi
  printf '%s\n' "$d" > "$STATE/last-backup"
  record backup_dir "$d"
  record backup_dump_sha256 "$(cat "$d/superso_production.dump.sha256")"
  record backup_globals_sha256 "$(sha_file "$d/globals.sql")"
  record backup_tables "$nlive"
  log "backup: $d (sha256 $(cat "$d/superso_production.dump.sha256")); next: restore_gate.sh $d"
}
last_backup(){ local d; d=$(cat "$STATE/last-backup") && [ -s "$d/superso_production.dump.sha256" ] && printf '%s\n' "$d"; }

install_release(){
  if [ ! -e "$R2_DIR" ]; then
    install -d -o root -g root -m 0755 "$R2_DIR"
    install -o root -g root -m 0555 "$STAGE/api" "$R2_PATH"
    install -o root -g root -m 0500 "$STAGE/migrate" "$R2_MIGRATE"
    printf '%s\n' "$R2_REV" > "$R2_DIR/REVISION"; chmod 0444 "$R2_DIR/REVISION"
    chmod 0555 "$R2_DIR"
  fi
  need "installed R2 api pinned, 0555 root" sha_ok "$R2_PATH" "$P_R2_API_SHA"
  need "installed R2 api mode/owner" test "$(stat -c '%a %u' "$R2_PATH")" = "555 0"
  need "installed R2 migrate pinned" sha_ok "$R2_MIGRATE" "$P_R2_MIGRATE_SHA"
}

do_plan(){
  require_root
  params
  need "R2 drop-ins absent" test ! -e "$R2_DROPIN" -a ! -e "$FLAG_DROPIN"
  need "schema_migrations = $LEDGER_BEFORE" test "$(ledger)" = "$LEDGER_BEFORE"
  staged_ok
  install_release
  install -d -m 0700 "$STATE"
  local out=$STATE/plan-$TS.json
  migrate_run -plan > "$out" || die "migrate -plan refused"
  python3 -I -c 'import json,sys;p=json.load(open(sys.argv[1]));assert p["stage"]=="production" and p["functions"] and p["revision"]==sys.argv[2] and len(p["pending"])==10;print("\n".join(p["pending"]))' "$out" "$R2_REV" \
    || die "plan is not production/Functions with 10 pending migrations"
  cp "$out" "$STATE/plan-latest.json"
  record plan_sha256 "$(sha_file "$out")"
  log "plan saved: $out (10 pending; names above). Next: owner approval (approve)."
}

do_approve(){
  require_root
  local d plan=$STATE/plan-latest.json at sha answer tmp
  d=$(last_backup) || die "no backup recorded; run backup"
  at=$(cat "$d/backup_unix"); sha=$(cat "$d/superso_production.dump.sha256")
  need "backup younger than 45 min" test $(( $(date -u +%s) - at )) -lt 2700
  need "saved plan present" test -s "$plan"
  log "Approval for R2 $R2_REV: backup $d (sha256 $sha); pending:"
  python3 -I -c 'import json,sys;print("\n".join(json.load(open(sys.argv[1]))["pending"]))' "$plan"
  [ -t 0 ] || die "approve is interactive"
  read -r -p "Owner-authorized approval. Type the R2 revision prefix 76efa23 to write it: " answer
  [ "$answer" = 76efa23 ] || die "not approved"
  # cmd/migrate (main.go protectedApproval) requires every ancestor root-owned and not group/other writable
  local dir
  for dir in /etc/superso/production /etc/superso/production/migration-approved; do
    [ -e "$dir" ] || install -d -m 0700 -o root -g root "$dir"
  done
  for dir in /etc /etc/superso /etc/superso/production /etc/superso/production/migration-approved; do
    need "$dir root-owned, not group/other writable" root_dir_ok "$dir"
  done
  tmp=$(dirname "$APPROVAL")/.pending-$TS
  compose_approval "$plan" "$sha" "$at" > "$tmp"
  chmod 0400 "$tmp"
  if [ -e "$APPROVAL" ]; then mv -f "$APPROVAL" "$STATE/approval.replaced-$TS"; fi
  mv -f "$tmp" "$APPROVAL"
  need "approval file valid for at least 15 min" check_approval "$APPROVAL" "$plan" "$sha" "$(date -u +%s)" 900
  record approval_sha256 "$(sha_file "$APPROVAL")"
  log "approval written: $APPROVAL (expires $(date -u -d "@$((at+3600))" +%TZ))"
}

# ---------------------------------------------------------------- failure guard (from R1)
# arm FN AUTO WHAT [RETRY_FN]: FN runs automatically on failure when AUTO=1; the hold's RETRY
# runs RETRY_FN (default FN).
GUARD_FN=; GUARD_AUTO=0; GUARD_WHAT=; GUARD_RETRY=
arm(){ GUARD_FN=$1; GUARD_AUTO=$2; GUARD_WHAT=$3; GUARD_RETRY=${4:-$1}; }
disarm(){ GUARD_FN=; }
run_restore(){ local r=0; set +e; ( set -e; "$1" ); r=$?; return "$r"; }
on_exit(){
  local rc=$? r=1
  trap - EXIT
  if [ "$rc" != 0 ] && [ -n "$GUARD_FN" ]; then
    log "$GUARD_WHAT failed (rc $rc)"
    if [ "$GUARD_AUTO" = 1 ]; then log "automatic restore: $GUARD_FN"; set +e; run_restore "$GUARD_FN"; r=$?; fi
    if [ "$r" = 0 ]; then log "RESTORED and verified ($GUARD_FN)"
    else log "NOT RESTORED ($GUARD_FN)."; hold_locks_for_operator "$GUARD_RETRY"; fi
  fi
  exit "$rc"
}
# hold_advice LEDGER: what the operator should do, by ledger state.
hold_advice(){
  case $1 in
    "$LEDGER_BEFORE") log "ledger 113 (no migration applied): ALTER ROLE superso_live LOGIN, then start R1 (flag off); RETRY does this.";;
    "$LEDGER_AFTER") log "ledger 123: if promote committed, RETRY / rollback-b (R1 + flag, no SQL); otherwise RETRY reruns promote + P5 (needs LOGIN, zero sessions).";;
    11[4-9]|12[0-2]) log "ledger $1 (PARTIAL): follow R2-DEPLOY-RUNBOOK.md 'Partial ledger' by hand from a second shell; RETRY only after the ledger is 123.";;
    *) log "ledger $1: unexpected; escalate.";;
  esac
}
hold_locks_for_operator(){
  local fn=$1 answer r
  log "RELEASE LOCKS STILL HELD by PID $$. While held, the watchdog cannot run its full rollback."
  log "This script's commands (window, rollback-b) CANNOT run from another shell now: they wait 30 s and fail."
  log "From another shell only 'verify', read-only SQL and the manual steps work."
  log "Type RETRY to rerun '$fn' here, inside the lock holder. Type RELEASE (or 'kill $$') to release."
  log "Do not hold past the new-CA CRL nextUpdate ($(crl_deadline))."
  log "superso_live rolcanlogin now: $(sql "select rolcanlogin from pg_roles where rolname='superso_live'" 2>/dev/null || echo unknown)"
  hold_advice "$(ledger 2>/dev/null || echo unknown)"
  log "After release with the API stopped or failing, watch v2 may within 30-40 s switch to maintenance,"
  log "disable the service and set superso_live NOLOGIN. ESCALATE before releasing."
  if [ -t 0 ]; then
    while :; do
      answer=; r=0
      read -r -t 60 -p "RETRY or RELEASE: " answer || r=$?
      if [ "$r" = 1 ]; then sleep 60 8>&- 9>&-; continue; fi
      case $answer in
        RETRY) set +e; run_restore "$fn"; r=$?
               if [ "$r" = 0 ]; then log "verified after RETRY; releasing the locks"; return 0; fi
               log "still not verified; locks held (PID $$)";;
        RELEASE) log "releasing the locks on operator request"; return 0;;
        "") ;;
        *) log "type RETRY or RELEASE";;
      esac
    done
  else
    log "no terminal: holding the locks for 1 h ('kill $$' releases)"; sleep 3600 8>&- 9>&-
  fi
}

# ---------------------------------------------------------------- window steps
freeze(){
  sql 'ALTER ROLE superso_live NOLOGIN' >/dev/null
  systemctl stop "$UNIT"
  local _
  for _ in $(seq 1 20); do
    [ "$(sql "select count(*) from pg_stat_activity where usename='superso_live'")" = 0 ] && { log "frozen: API stopped, superso_live NOLOGIN, no sessions"; return 0; }
    sleep 1 8>&- 9>&-
  done
  die "superso_live sessions remain after stop"
}
unfreeze(){ sql 'ALTER ROLE superso_live LOGIN' >/dev/null; }

# restore_pre: the ledger is still 113, so R1 with the flag off is the correct state.
restore_pre(){
  need "ledger still $LEDGER_BEFORE" test "$(ledger)" = "$LEDGER_BEFORE"
  rm -f "$R2_DROPIN" "$FLAG_DROPIN"
  release_dropin_body "$R1_REV" "R1 storage" > "$R1_DROPIN"; chmod 0644 "$R1_DROPIN"
  systemctl daemon-reload
  need "ExecStart R1" test "$(execstart_path)" = "$R1_PATH"
  need "flag false" flag_is false true
  unfreeze
  systemctl reset-failed "$UNIT" || true
  systemctl restart "$UNIT"
  need "ready (R1, 113)" wait_ready
  check_invariants "$LEDGER_BEFORE"
  check_serving "$R1_SHA"
}
# restore_by_ledger: used while frozen and during migrate. 113 -> R1 as before; anything else
# (including 123 before promote committed) -> no automatic action: stay frozen and hold.
migration_quiet(){
  [ -z "$MIGRATE_UNIT" ] || ! systemctl is-active --quiet "$MIGRATE_UNIT" || return 1
  [ "$(sql "select count(*) from pg_stat_activity where usename='superso_production_ddl'")" = 0 ] || return 1
  [ "$(sql "select count(*) from pg_locks where locktype='advisory' and classid=0 and objid=74321051 and objsubid=1")" = 0 ]
}
restore_by_ledger(){
  need "migrate unit inactive, no superso_production_ddl session, advisory lock 74321051 free" migration_quiet
  local n; n=$(ledger)
  if [ "$n" = "$LEDGER_BEFORE" ]; then restore_pre; return; fi
  log "ledger is $n after migrate: not restoring automatically (promote not committed). Escalate."
  return 1
}

# rollback_b: R1 binary + flag on, no SQL, grants kept. Valid only after promote committed.
rollback_b(){
  need "ledger $LEDGER_AFTER (rollback B never returns to $LEDGER_BEFORE)" test "$(ledger)" = "$LEDGER_AFTER"
  need "promote committed in this deployment (or confirmed by the operator)" test -f "$STATE/promote-committed"
  need "R1 binary on disk sha 89c84fe2" sha_ok "$R1_PATH" "$R1_SHA"
  if [ -e "$R2_DROPIN" ]; then mv -f "$R2_DROPIN" "$STATE/r2-release.conf.removed-$TS"; fi
  release_dropin_body "$R1_REV" "R1 storage" > "$R1_DROPIN"; chmod 0644 "$R1_DROPIN"
  printf '%s\n' "$FLAG_BODY" > "$FLAG_DROPIN"; chmod 0644 "$FLAG_DROPIN"
  systemctl daemon-reload
  need "ExecStart R1" test "$(execstart_path)" = "$R1_PATH"
  need "drop-ins: storage.conf + r1-release.conf + 70-functions-control-plane.conf" dropins_are "$STORAGE_DROPIN" "$R1_DROPIN" "$FLAG_DROPIN"
  need "FUNCTIONS_CONTROL_PLANE_ENABLED=true" flag_is true false
  need "Functions flags absent from env files (names only)" functions_flags_not_in_env_files
  unfreeze
  systemctl reset-failed "$UNIT" || true
  systemctl restart "$UNIT"
  need "ready (R1 + flag, 123)" wait_ready
  check_invariants "$LEDGER_AFTER"
  check_serving "$R1_SHA"
  rm -f "$STATE/invocation"
  record result rollback-b
  log "ROLLBACK B active: R1 89c84fe2 with the Functions flag, ledger 123, grants kept"
}

promote_and_gate(){
  local out
  need "ledger $LEDGER_AFTER" test "$(ledger)" = "$LEDGER_AFTER"
  need "promote.sql pinned" sha_ok "$P_PROMOTE_SQL" "$PROMOTE_SHA"
  # promote.sql's fence requires superso_live to be able to log in AND not be connected: restore
  # LOGIN with the unit still stopped and both locks held, then recheck sessions.
  need "API unit still stopped (inactive or failed)" unit_stopped
  unfreeze
  need "superso_live can log in (promote fence)" test "$(sql "select rolcanlogin from pg_roles where rolname='superso_live'")" = t
  need "superso_live not connected (promote fence)" test "$(sql "select count(*) from pg_stat_activity where usename='superso_live'")" = 0
  out=$(ddl_sql "$P_PROMOTE_SQL" 300) || die "promote.sql failed (nothing committed per contract)"
  printf '%s\n' "$out" > "$STATE/promote-stdout-$TS.txt"
  touch "$STATE/promote-committed"
  record promote_stdout_file "$STATE/promote-stdout-$TS.txt"
  p5_gate first
  backup_grant_proof || die "GRANTS COMMITTED (promote + P5 passed); backup proof failed: pg_dump --schema-only as superso-backup. RETRY reruns promote (idempotent), P5 and the proof"
  record backup_grant_proof pass
  log "ok: pg_dump --schema-only as superso-backup succeeded"
}

start_r2(){
  rm -f "$R1_DROPIN"
  release_dropin_body "$R2_REV" "R2 functions" > "$R2_DROPIN"; chmod 0644 "$R2_DROPIN"
  printf '%s\n' "$FLAG_BODY" > "$FLAG_DROPIN"; chmod 0644 "$FLAG_DROPIN"
  systemctl daemon-reload
  need "ExecStart R2" test "$(execstart_path)" = "$R2_PATH"
  need "drop-ins: storage.conf + r2-release.conf + 70-functions-control-plane.conf" dropins_are "$STORAGE_DROPIN" "$R2_DROPIN" "$FLAG_DROPIN"
  need "FUNCTIONS_CONTROL_PLANE_ENABLED=true" flag_is true false
  need "SUPERSO_BACKGROUND_WORKERS unset" env_key_absent SUPERSO_BACKGROUND_WORKERS
  need "Functions flags absent from env files (names only)" functions_flags_not_in_env_files
  unfreeze
  systemctl reset-failed "$UNIT" || true
  local nr0; nr0=$(nrestarts); record nrestarts_before_start "$nr0"
  systemctl restart "$UNIT"
  need "ready as www-data (R2, 123)" wait_ready
  local inv nr; inv=$(invocation); nr=$(nrestarts)
  check_invariants "$LEDGER_AFTER"
  check_serving "$P_R2_API_SHA"
  log "settling $SETTLE s"; sleep "$SETTLE" 8>&- 9>&-
  need "InvocationID unchanged over $SETTLE s" test "$(invocation)" = "$inv"
  need "NRestarts unchanged over $SETTLE s ($nr)" test "$(nrestarts)" = "$nr"
  need "ledger still $LEDGER_AFTER" test "$(ledger)" = "$LEDGER_AFTER"
  p5_gate second
  check_serving "$P_R2_API_SHA"
  printf '%s\n' "$inv" > "$STATE/invocation"
  record r2_invocation "$inv"; record nrestarts_after_settle "$(nrestarts)"; record result r2-live
}
# recover_frozen (RETRY while frozen): 113 -> R1 as before; 123 -> forward (promote, P5, start).
recover_frozen(){
  need "migrate unit inactive, no superso_production_ddl session, advisory lock 74321051 free" migration_quiet
  local n; n=$(ledger)
  case $n in
    "$LEDGER_BEFORE") restore_pre;;
    "$LEDGER_AFTER") promote_gate_then_start;;
    *) log "ledger $n: neither 113 nor 123; escalate"; return 1;;
  esac
}
# Used by RETRY after a promote/P5 hold: finish the window, falling back to rollback B.
promote_gate_then_start(){
  # After a failed start and a failed rollback B the unit may be active or restarting: promote has
  # already committed, so the only forward step left is rollback B.
  if [ -f "$STATE/promote-committed" ] && ! unit_stopped; then
    log "promote committed and the unit is not stopped: rollback B"; rollback_b; return
  fi
  promote_and_gate
  local r=0
  set +e; ( set -e; start_r2 ); r=$?; set -e
  if [ "$r" != 0 ]; then log "R2 start failed after RETRY: rollback B"; rollback_b; fi
}

do_window(){
  require_root
  params
  take_locks
  do_preflight
  local d sha plan=$STATE/plan-$TS-window.json
  d=$(last_backup) || die "no backup recorded"
  sha=$(cat "$d/superso_production.dump.sha256")
  need "backup younger than 50 min" test $(( $(date -u +%s) - $(cat "$d/backup_unix") )) -lt 3000
  need "restore gate passed for this backup (marker line 1 = dump sha)" test "$(head -n1 "$d/restore-gate.pass" 2>/dev/null)" = "$sha"
  install_release
  migrate_run -plan > "$plan" || die "migrate -plan refused"
  need "approval matches a fresh plan, backup sha, >= 10 min validity" check_approval "$APPROVAL" "$plan" "$sha" "$(date -u +%s)" 600
  rm -f "$STATE/promote-committed"
  wait_window
  need "approval still valid >= 10 min after the timer wait" check_approval "$APPROVAL" "$plan" "$sha" "$(date -u +%s)" 600
  arm restore_by_ledger 1 "freeze/migrate" recover_frozen
  freeze
  migrate_run -approval "$APPROVAL" > "$STATE/migrate-$TS.json" || die "migrate -approval failed"
  need "ledger now $LEDGER_AFTER" test "$(ledger)" = "$LEDGER_AFTER"
  record migrate_output "$STATE/migrate-$TS.json"
  # promote or the first P5 failing: stay frozen, start nothing, hold (RETRY finishes the window)
  arm promote_gate_then_start 0 "promote/first P5 (API frozen)"
  promote_and_gate
  arm rollback_b 1 "R2 start/settle/second P5"
  start_r2
  disarm
  log "R2 LIVE: $R2_PATH, ledger 123, Functions control plane on. Start the watch window (R2-DEPLOY-RUNBOOK.md)."
}

do_verify(){
  require_root
  params
  need "R2 drop-in exact" test "$(cat "$R2_DROPIN")" = "$(release_dropin_body "$R2_REV" "R2 functions")"
  need "flag drop-in exact" flag_body_ok "$FLAG_DROPIN"
  need "ExecStart R2" test "$(execstart_path)" = "$R2_PATH"
  need "R2 binary pinned" sha_ok "$R2_PATH" "$P_R2_API_SHA"
  need "drop-ins: storage.conf + r2-release.conf + 70-functions-control-plane.conf" dropins_are "$STORAGE_DROPIN" "$R2_DROPIN" "$FLAG_DROPIN"
  need "FUNCTIONS_CONTROL_PLANE_ENABLED=true" flag_is true false
  check_invariants "$LEDGER_AFTER"
  check_serving "$P_R2_API_SHA"
  p5_gate verify
  if [ -f "$STATE/invocation" ]; then need "no restart since window" test "$(invocation)" = "$(cat "$STATE/invocation")"; fi
  log "NRestarts=$(nrestarts); verify passed"
}

do_rollback_b(){
  require_root
  take_locks
  arm rollback_b 0 rollback-b
  rollback_b
  disarm
}

plan_text(){
  case $1 in
  preflight) echo "preflight: R1 live ($R1_PATH, exe $R1_SHA, drop-ins storage.conf + r1-release.conf, flag false); ledger $LEDGER_BEFORE; unit pin; storage.conf; nft 8443 rule; SUPERSO_BACKGROUND_WORKERS unset (names only); health/ready/storage 401; watch v2 $WATCH_SHA + refresh v2 $REFRESH_SHA pinned then check(); new-CA CRL >= 3 h; params $PARAMS (${P_KEYS[*]}); staged api/migrate/promote/p5/manifest/rollback_grants pinned";;
  backup) echo "backup: free > 3 x db + 2 GiB; pg_dump -Fc, pg_dumpall --globals-only, systemctl cat, nginx -T into $STATE/backup-<ts> (0400); TOC check; sha256; backup_unix; restic unit if present";;
  plan) echo "plan: install $R2_DIR (api 0555, migrate 0500, pinned); systemd-run (EnvironmentFile=$MIGRATION_ENV, sandboxed) $R2_MIGRATE -stage production -revision $R2_REV -functions -plan > $STATE/plan-<ts>.json; require 10 pending functions_0xx";;
  approve) echo "approve (interactive, owner-authorized): backup < 45 min; write $APPROVAL (0400 root) = {plan, approved, backup_sha256, backup_unix, expires_unix=backup_unix+3600}";;
  window) cat <<EOF
window (root, both release locks, inside tmux):
  0. preflight; backup < 50 min and restore-gate.pass; fresh migrate -plan equals the approval plan; approval >= 10 min left
  1. wait outside :04-:09/:34-:39; FREEZE: ALTER ROLE superso_live NOLOGIN; systemctl stop $UNIT; no sessions
     guard: failure here or in migrate with ledger 113 -> restore R1 (flag off); otherwise hold
  2. migrate -approval $APPROVAL (systemd-run, EnvironmentFile); ledger must be $LEDGER_AFTER
  3. unit still stopped: ALTER ROLE superso_live LOGIN, zero superso_live sessions (promote fence); then
     promote.sql (sha $PROMOTE_SHA) as superso_production_ddl over 127.0.0.1:5432 (systemd-run, password via env, SQL on stdin);
     p5_gate.sql -> exactly "P5 PASS $P5_MANIFEST_SHA"; pg_dump --schema-only as superso-backup must succeed
     guard: failure -> stay frozen, start nothing, hold locks (RETRY reruns promote + P5 and finishes the window)
  4. drop-ins: r2-release.conf (ExecStart $R2_PATH), 70-functions-control-plane.conf (flag true); r1-release.conf removed
     ALTER ROLE superso_live LOGIN; reset-failed; restart; /ready as www-data
  5. invariants, exe sha, health, storage 401, watch check; settle ${SETTLE} s (InvocationID, NRestarts); ledger $LEDGER_AFTER; P5 gate again
     guard: failure in 4-5 -> rollback B automatically (R1 + flag, no SQL); unverified -> hold
EOF
  ;;
  verify) echo "verify: drop-ins exact (storage, r2-release, 70-functions); ExecStart R2; exe pinned; flag true; invariants; ledger $LEDGER_AFTER; serving; P5 gate; InvocationID unchanged";;
  rollback-b) echo "rollback-b (locks): ledger must be $LEDGER_AFTER and promote committed; move r2-release.conf aside; r1-release.conf + 70-functions; daemon-reload; LOGIN; restart; ready; invariants; exe $R1_SHA; watch check. No SQL; never 113.";;
  *) return 2;;
  esac
}
usage(){ sed -n '/^# Usage:/,/^# --dry-run/p' "$0" | sed 's/^# \{0,1\}//'; }

main(){
  local dry=0
  if [ "${1:-}" = --dry-run ]; then dry=1; shift; fi
  local cmd=${1:-}
  case $cmd in preflight|backup|plan|approve|window|verify|rollback-b) ;; *) usage >&2; exit 2;; esac
  if ! { is_hex40 "$R1_REV" && is_hex40 "$R2_REV" && is_hex64 "$R1_SHA" && is_hex64 "$UNIT_FILE_SHA"; }; then die "constants malformed"; fi
  if [ "$dry" = 1 ]; then echo "DRY RUN — nothing is executed."; plan_text "$cmd"; exit 0; fi
  export PATH=/usr/sbin:/usr/bin:/sbin:/bin LC_ALL=C
  case $cmd in
    preflight) do_preflight;;
    backup) require_root; take_locks; do_backup;;
    plan) do_plan;;
    approve) do_approve;;
    window) trap on_exit EXIT; do_window;;
    verify) do_verify;;
    rollback-b) trap on_exit EXIT; do_rollback_b;;
  esac
}

if [ "${R2_SOURCE_ONLY:-0}" != 1 ]; then main "$@"; fi
