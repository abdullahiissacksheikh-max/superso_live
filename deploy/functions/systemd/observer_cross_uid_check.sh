#!/bin/bash
# Disposable Linux VM ONLY (never a live host). Proves the observer/authority
# file contract across real UIDs with the REAL binaries:
#   spool   = <authority>:<observer group> 2770 (authority creates 0640 offers,
#             observer reads and unlinks; nobody else)
#   records = <observer>:<authority group> 2750 (observer publishes 0640 under
#             UMask 0027; authority reads, cannot forge or delete)
# Needs: root, DISPOSABLE=1, AUTH_BIN, OBS_BIN (built from the patched tree),
# OBSERVER_PG_ADMIN_DSN (a disposable PostgreSQL superuser DSN), openssl, python3.
set -euo pipefail
fail() { echo "FAIL: $*" >&2; exit 1; }
[ "$(id -u)" = 0 ] && [ "${DISPOSABLE:-}" = 1 ] || { echo "refused: root on a disposable VM with DISPOSABLE=1 only" >&2; exit 64; }
for v in AUTH_BIN OBS_BIN OBSERVER_PG_ADMIN_DSN; do [ -n "${!v:-}" ] || { echo "missing $v" >&2; exit 64; }; done
T=$(mktemp -d /tmp/obs-uid.XXXXXX); AP=""; OP=""
cleanup() { [ -n "$AP" ] && kill "$AP" 2>/dev/null || true; [ -n "$OP" ] && kill "$OP" 2>/dev/null || true
  psql "$OBSERVER_PG_ADMIN_DSN" -qXc 'DROP DATABASE IF EXISTS obs_uid_check' >/dev/null 2>&1 || true
  psql "$OBSERVER_PG_ADMIN_DSN" -qXc 'DROP ROLE IF EXISTS obs_uid_ro' >/dev/null 2>&1 || true
  rm -rf "$T"; userdel auth-t 2>/dev/null || true; userdel obs-t 2>/dev/null || true
  groupdel authg-t 2>/dev/null || true; groupdel obsg-t 2>/dev/null || true; }
trap cleanup EXIT
groupadd authg-t; groupadd obsg-t
useradd -M -N -g authg-t -s /usr/sbin/nologin auth-t
useradd -M -N -g obsg-t -s /usr/sbin/nologin obs-t
chmod 0711 "$T"
install -d -o auth-t -g obsg-t -m 2770 "$T/spool"
install -d -o obs-t -g authg-t -m 2750 "$T/records"
install -d -o auth-t -g authg-t -m 0700 "$T/sock"
install -d -o obs-t -g obsg-t -m 0700 "$T/obs"
install -d -o auth-t -g authg-t -m 0700 "$T/auth"
# keys (raw Ed25519 seed = last 32 bytes of the PKCS#8 DER; raw public = last 32 of SPKI DER)
key() { openssl genpkey -algorithm ed25519 -outform DER -out "$1.der" 2>/dev/null
  tail -c 32 "$1.der" > "$1.seed"; openssl pkey -inform DER -in "$1.der" -pubout -outform DER | tail -c 32 > "$1.pub"; rm "$1.der"; }
key "$T/obs/observer"; key "$T/auth/issuer"
DEP=$(cat /proc/sys/kernel/random/uuid); WID=$(cat /proc/sys/kernel/random/uuid); OWNER=$(cat /proc/sys/kernel/random/uuid); PROJ=$(cat /proc/sys/kernel/random/uuid)
FP=$(printf '%064x' 5)
# disposable database + provably read-only role
psql "$OBSERVER_PG_ADMIN_DSN" -qXv ON_ERROR_STOP=1 -c 'CREATE DATABASE obs_uid_check' -c "CREATE ROLE obs_uid_ro LOGIN" >/dev/null
DB="${OBSERVER_PG_ADMIN_DSN%/*}/obs_uid_check"
psql "$DB" -qXv ON_ERROR_STOP=1 >/dev/null <<SQL
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
CREATE TABLE functions_workers(id uuid, pool text, certificate_fingerprint text, state text, revoked_at timestamptz);
CREATE TABLE functions_runtimes(runtime_key text, status text);
CREATE TABLE projects(id uuid, developer_id uuid, status text, is_archived bool);
INSERT INTO functions_workers VALUES ('$WID','execution','$FP','active',NULL);
INSERT INTO functions_runtimes VALUES ('python-v1','qualified');
GRANT SELECT ON functions_workers, functions_runtimes, projects TO obs_uid_ro;
ALTER ROLE obs_uid_ro SET statement_timeout='5s';
ALTER ROLE obs_uid_ro SET default_transaction_read_only=on;
SQL
python3 - "$T" "$DEP" "$WID" "$FP" "$OWNER" "$PROJ" "$DB" <<'PY'
import base64,hashlib,json,os,sys,time,urllib.parse as u
T,DEP,WID,FP,OWNER,PROJ,DB=sys.argv[1:]
c=lambda o:json.dumps(o,separators=(',',':'),ensure_ascii=False).encode()
rd=lambda p:open(p,'rb').read()
prof=c({"Spool":T+"/spool","Stage":"staging","Role":"physical","Socket":T+"/sock/a.sock","Directory":T+"/records","Deployment":DEP,
        "Observer":base64.b64encode(rd(T+"/obs/observer.pub")).decode(),"Seed":base64.b64encode(rd(T+"/auth/issuer.seed")).decode()})
open(T+"/auth/profile.json","wb").write(prof); open(T+"/auth/pin","w").write(hashlib.sha256(prof).hexdigest())
man=c({"Stage":"staging","Deployment":DEP,"Role":"physical","Runtime":"python-v1","Workers":[{"ID":WID,"Pool":"execution","CertificateSHA256":FP}],
       "Purposes":["peer"],"MaxPerMinute":60,"NotAfter":int(time.time())+3600,"OwnerID":OWNER,"Projects":[PROJ]})
open(T+"/obs/manifest.json","wb").write(man)
p=u.urlsplit(DB); q=dict(u.parse_qsl(p.query)); q["user"]="obs_uid_ro"
open(T+"/obs/db","w").write(u.urlunsplit((p.scheme,p.hostname+(":%d"%p.port if p.port else ""),p.path,u.urlencode(q),"")))
cfg=c({"Stage":"staging","Role":"physical","Deployment":DEP,"SeedFile":T+"/obs/observer.seed","Spool":T+"/spool","Records":T+"/records",
       "Manifest":T+"/obs/manifest.json","ManifestSHA256":hashlib.sha256(man).hexdigest(),"DatabaseURLFile":T+"/obs/db","LifetimeSeconds":120,"PollMilliseconds":200})
open(T+"/obs/config.json","wb").write(cfg); open(T+"/obs/pin","w").write(hashlib.sha256(cfg).hexdigest())
subj=c({"Peer":{"ID":WID,"Pool":"execution","CertificateFingerprint":FP},"Runtime":"python-v1"})
open(T+"/subject","wb").write(subj); open(T+"/binding","w").write(hashlib.sha256(subj).hexdigest())
PY
chown -R auth-t:authg-t "$T/auth"; chmod 0400 "$T/auth/"*; chown -R obs-t:obsg-t "$T/obs"; chmod 0400 "$T/obs/"*
ask() { python3 - "$T" "$DEP" <<'PY'
import json,socket,sys,uuid
T,DEP=sys.argv[1:]
subj=open(T+"/subject","rb").read(); b=open(T+"/binding").read()
q=b'{"Deployment":"'+DEP.encode()+b'","Purpose":"peer","Binding":"'+b.encode()+b'","Challenge":"'+str(uuid.uuid4()).encode()+b'","Subject":'+subj+b'}'
s=socket.socket(socket.AF_UNIX); s.connect(T+"/sock/a.sock"); s.sendall(q); s.settimeout(3)
out=b""
try:
  while True:
    d=s.recv(65536)
    if not d: break
    out+=d
except socket.timeout: pass
sys.stdout.write("answered" if out else "denied")
PY
}
runuser -u auth-t -- "$AUTH_BIN" check "$T/auth/profile.json" "$(cat "$T/auth/pin")" || fail "authority check"
runuser -u auth-t -- "$AUTH_BIN" run "$T/auth/profile.json" "$(cat "$T/auth/pin")" & AP=$!
for i in $(seq 50); do [ -S "$T/sock/a.sock" ] && break; sleep 0.1; done
[ "$(ask)" = denied ] || fail "answered without an observer record"
OFFER="$T/spool/peer-$(cat "$T/binding").json"
[ -f "$OFFER" ] || fail "no offer spooled"
[ "$(stat -c '%U %G %a' "$OFFER")" = "auth-t obsg-t 640" ] || fail "offer owner/mode $(stat -c '%U %G %a' "$OFFER")"
runuser -u obs-t -- "$OBS_BIN" check "$T/obs/config.json" "$(cat "$T/obs/pin")" || fail "observer check (read-only role proof)"
runuser -u obs-t -- bash -c "umask 0027; exec '$OBS_BIN' run '$T/obs/config.json' '$(cat "$T/obs/pin")'" & OP=$!
REC="$T/records/peer-$(cat "$T/binding").json"
for i in $(seq 50); do [ -f "$REC" ] && break; sleep 0.1; done
[ -f "$REC" ] || fail "observer did not publish"
sleep 0.5
[ ! -e "$OFFER" ] || fail "observer did not consume (unlink) the offer"
[ "$(stat -c '%U %G %a' "$REC")" = "obs-t authg-t 640" ] || fail "record owner/mode $(stat -c '%U %G %a' "$REC")"
[ "$(ask)" = answered ] || fail "authority did not accept the observer record"
if runuser -u auth-t -- bash -c "printf forged > '$T/records/peer-$(printf '%064x' 1).json'" 2>/dev/null; then fail "authority forged a record"; fi
if runuser -u auth-t -- rm -f "$REC" 2>/dev/null && [ ! -e "$REC" ]; then fail "authority deleted a record"; fi
# The observer can also create files in the spool (group write is needed to unlink).
# That grants nothing: an offer is only a request, and every offer is re-verified.
kill "$OP"; wait "$OP" 2>/dev/null || true; OP=""
rm -f "$REC"
[ "$(ask)" = denied ] || fail "decision survived record withdrawal"
echo "PASS cross-uid observer/authority contract (real binaries)"
