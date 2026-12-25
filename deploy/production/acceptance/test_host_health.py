#!/usr/bin/env python3
"""Offline test for host_health_readonly.sh with stubbed host commands (systemctl, curl, runuser, nginx, openssl,
sha256sum, id). Checks: healthy host -> exit 0; unhealthy facts -> FAIL; only read-only systemctl verbs are used;
the flag check never echoes Environment= values. Run: python3 -I test_host_health.py"""
import shutil, subprocess, sys, tempfile
from pathlib import Path as P

HERE = P(__file__).resolve().parent
SCRIPT = HERE / "host_health_readonly.sh"
API = "263f904d8dda7fda2288abdce245f91b07958216da9596fe1e61996b6bbae28d"
WATCH = "0c44053befaa3d0ea102e3ce1fc1d7ef7abf93470bccb34de6926f5a8e3df03e"
REFRESH = "211d538c98cb09a3fb96c832ed0e810b372a6af5fd85b58e08f258df97f09ea0"
FAILS = []

SYSTEMCTL = r'''#!/usr/bin/env bash
echo "systemctl $*" >> "$STUB_LOG"
case "$1" in
  show)
    p=$3; u=${!#}
    [ "$2" = -p ] || exit 1
    case "$p" in
      ActiveState) case $u in *broker*) echo "${BROKER_STATE:-active}";; *maintenance.service) echo inactive;; *) echo active;; esac;;
      SubState) echo running;;
      NRestarts) case $u in *worker@build*) echo "${WORKER_RESTARTS:-0}";; *) echo 0;; esac;;
      Result) echo success;;
      UnitFileState) echo enabled;;
      ActiveEnterTimestamp|NextElapseUSecRealtime|LastTriggerUSec) echo "Sat 2026-12-26 10:00:00 UTC";;
      InvocationID) echo 0123abcd;;
      DropInPaths) echo "/etc/systemd/system/superso-owner.service.d/storage.conf /etc/systemd/system/superso-owner.service.d/r2-release.conf";;
      MainPID) echo 4242;;
      Environment) echo "SUPERSO_STORAGE_ENABLED=true SECRETISH_VALUE=do-not-print FUNCTIONS_CONTROL_PLANE_ENABLED=${FLAG:-true}";;
      Type) case $u in *maintenance.service) echo oneshot;; *) echo simple;; esac;;
      Unit) echo "${u%.timer}.service";;
      *) echo "";;
    esac;;
  list-units)
    case "$*" in
      *--type=timer*) printf '%s\n' "superso-prd-alarm-expiry.timer loaded active waiting x" "superso-owner-watch.timer loaded active waiting x";;
      *--state=failed*) :;;
      *) printf '%s\n' "superso-functions-broker.service loaded active running x" "superso-functions-worker@build.service loaded active running x" \
           "superso-functions-maintenance.service loaded inactive dead x" "superso-stg-functions-broker.service loaded active running x";;
    esac;;
  list-unit-files) printf '%s\n' "superso-functions-broker.service enabled enabled" "superso-functions-worker@.service static -";;
  is-active) echo active;;
  *) echo "unexpected systemctl verb $1" >&2; exit 9;;
esac
'''
STUBS = {
    "systemctl": SYSTEMCTL,
    "curl": '#!/usr/bin/env bash\nfor a in "$@"; do u=$a; done\ncase $u in *storage/buckets) printf "${STORAGE_CODE:-401}";; https://superso.live/) printf 400;; *) printf 200;; esac\n',
    "runuser": '#!/usr/bin/env bash\nshift 3; [ "$1" = env ] && shift 2; exec "$@"\n',
    "nginx": "#!/usr/bin/env bash\nexit 0\n",
    "openssl": '#!/usr/bin/env bash\necho "nextUpdate=Dec 27 10:00:00 2026 GMT"\n',
    "id": '#!/usr/bin/env bash\necho 0\n',
    "readlink": '#!/usr/bin/env bash\necho /opt/superso/owner/76efa23/api\n',
    "sha256sum": f'#!/usr/bin/env bash\ncase $1 in /proc/*) echo "${{EXE_SHA:-{API}}}  $1";; *watch) echo "{WATCH}  $1";; *refresh) echo "{REFRESH}  $1";; *) exit 1;; esac\n',
}


def run(tmp, **env):
    b = tmp / "bin"; b.mkdir(exist_ok=True)
    for n, body in STUBS.items():
        f = b / n; f.write_text(body); f.chmod(0o755)
    # /usr/bin/curl is called by absolute path in http_local: the runuser stub execs it; point it at the stub
    log = tmp / "log"; log.write_text("")
    e = dict(PATH=f"{b}:/usr/bin:/bin", STUB_LOG=str(log), HOME=str(tmp), **env)
    src = SCRIPT.read_text().replace("/usr/bin/curl", "curl").replace("/etc/superso/limited/live", str(tmp / "live"))
    s = tmp / "h.sh"; s.write_text(src)
    r = subprocess.run(["bash", str(s)], capture_output=True, text=True, env=e, timeout=60)
    return r, log.read_text()


def check(name, cond, detail=""):
    print(("pass: " if cond else "FAIL: ") + name)
    if not cond:
        FAILS.append(name); print(detail[-3000:])


tmp = P(tempfile.mkdtemp(prefix="hosthealth-"))
(tmp / "live").write_text("")
r, log = run(tmp)
check("healthy stubbed host -> exit 0, SUMMARY fails=0", r.returncode == 0 and "SUMMARY fails=0" in r.stdout, r.stdout + r.stderr)
check("exe sha, flag, storage 401, nginx, timers, watchdog all PASS", all(x in r.stdout for x in (
    "exe sha256 " + API + " (expected)", "FUNCTIONS_CONTROL_PLANE_ENABLED=true (unit", "= 401", "nginx -t syntax ok", "timer superso-prd-alarm-expiry.timer active",
    "pinned v2", "live present (watchdog", "P5 gate: NOT RUN")), r.stdout)
check("staging unit reported but not counted", "staging unit (not counted): superso-stg-functions-broker.service" in r.stdout and "units checked: 3, not healthy: 0" in r.stdout, r.stdout)
check("oneshot maintenance accepted when inactive/success", "superso-functions-maintenance.service (oneshot)" in r.stdout, r.stdout)
check("no Environment= value printed", "do-not-print" not in r.stdout + r.stderr and "SECRETISH" not in r.stdout + r.stderr, r.stdout)
verbs = {l.split()[1] for l in log.splitlines() if l.startswith("systemctl ")}
check("only read-only systemctl verbs used", verbs <= {"show", "list-units", "list-unit-files", "is-active"}, str(verbs))
r, _ = run(tmp, EXE_SHA="00" * 32, BROKER_STATE="failed", STORAGE_CODE="404", FLAG="false", WORKER_RESTARTS="2")
check("unhealthy facts -> FAILs and non-zero exit", r.returncode != 0 and all(x in r.stdout for x in (
    "FAIL superso-owner.service exe sha256", "FAIL superso-functions-broker.service", "FAIL storage route", "FAIL superso-owner.service FUNCTIONS_CONTROL_PLANE_ENABLED",
    "WARN superso-functions-worker@build.service")), r.stdout)
(tmp / "live").unlink(); r, _ = run(tmp)
check("watchdog rollback marker absent -> FAIL", r.returncode != 0 and "FAIL /etc/superso/limited/live absent".replace("/etc/superso/limited/live", str(tmp / "live")) in r.stdout, r.stdout)
r = subprocess.run(["bash", str(SCRIPT), "--self-test"], capture_output=True, text=True)
check("script --self-test", r.returncode == 0 and "self-test ok" in r.stdout, r.stdout + r.stderr)
shutil.rmtree(tmp, ignore_errors=True)
print("ALL PASS" if not FAILS else f"FAILED {len(FAILS)}")
sys.exit(1 if FAILS else 0)
