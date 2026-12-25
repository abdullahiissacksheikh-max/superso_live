#!/usr/bin/env python3
"""Offline self-test for the R2 deploy package. Touches no server and needs no root.

Run: python3 -I deploy/production/r2/test_r2_package.py
Optional: R2_TOOLS=<infra r2-tools dir> checks promote.sql and p5_manifest.json against the pins.
"""
import hashlib
import json
import os
import shutil
import subprocess
import tempfile
import time
import unittest
from pathlib import Path

HERE = Path(__file__).resolve().parent
API = HERE / "r2_api_deploy.sh"
GATE = HERE / "restore_gate.sh"
RUNBOOK = HERE / "R2-DEPLOY-RUNBOOK.md"
BASH = shutil.which("bash")
R1_SHA = "89c84fe25a84fc345142fad1d8b1b17d0a8589ddd0875a189551a1aac4a17ddb"
R2_REV = "76efa23172044eb24802992c0c2b4255952569bc"
PROMOTE_SHA = "86ba303d587b6239db71c42fa414089b183c9a56f5266767dc3366560222f1f9"
MANIFEST_SHA = "f9e54fddd4337c9978ec908ea1503b74036337a970a52e2228f387b5a77d2bde"
H = "a" * 64


def run(*args, env=None):
    e = dict(os.environ)
    e.update(env or {})
    return subprocess.run(args, capture_output=True, text=True, env=e, timeout=60, stdin=subprocess.DEVNULL)


def fn(script, call, *args):
    code = 'R2_SOURCE_ONLY=1; source "$0"; ' + call + ' "$@"'
    return run(BASH, "-c", code, str(script), *args)


def plan(pending=None):
    return {"stage": "production", "revision": R2_REV, "binary_sha256": H, "catalog_sha256": H, "history_sha256": H,
            "legacy": False, "functions": True,
            "pending": pending if pending is not None else ["functions_%03d_x" % i for i in range(1, 11)]}


class Cli(unittest.TestCase):
    def test_syntax_and_shellcheck(self):
        for s in (API, GATE):
            self.assertEqual(run(BASH, "-n", str(s)).returncode, 0, s)
        if shutil.which("shellcheck"):
            r = run("shellcheck", "-x", str(API), str(GATE))
            self.assertEqual(r.returncode, 0, r.stdout)

    def test_usage(self):
        for args in ([], ["bogus"], ["--dry-run"], ["--dry-run", "rollback"]):
            r = run(BASH, str(API), *args)
            self.assertEqual(r.returncode, 2, args)
            self.assertIn("Usage:", r.stderr)

    def test_dry_run(self):
        for c in ("preflight", "backup", "plan", "approve", "window", "verify", "rollback-b"):
            r = run(BASH, str(API), "--dry-run", c)
            self.assertEqual(r.returncode, 0, c)
            self.assertIn("DRY RUN", r.stdout)
        w = run(BASH, str(API), "--dry-run", "window").stdout
        for pin in (R2_REV, PROMOTE_SHA, MANIFEST_SHA, "150", "123", "FREEZE", "rollback B"):
            self.assertIn(pin, w)
        g = run(BASH, str(GATE), "--dry-run")
        self.assertEqual(g.returncode, 0)
        self.assertIn("listen_addresses=''", g.stdout)

    @unittest.skipIf(os.geteuid() == 0, "running as root")
    def test_refuse_without_root(self):
        for c in ("preflight", "backup", "plan", "approve", "window", "verify", "rollback-b"):
            r = run(BASH, str(API), c)
            self.assertEqual(r.returncode, 1, c)
            self.assertIn("run as root", r.stderr)
        r = run(BASH, str(GATE))
        self.assertEqual(r.returncode, 1)
        self.assertIn("run as root", r.stderr)


class Params(unittest.TestCase):
    KEYS = ["R2_API_SHA", "R2_MIGRATE_SHA", "PROMOTE_SQL", "P5_GATE_SQL", "P5_GATE_SHA", "P5_MANIFEST",
            "ROLLBACK_GRANTS_SQL", "ROLLBACK_GRANTS_SHA"]

    def setUp(self):
        self.d = Path(tempfile.mkdtemp())

    def tearDown(self):
        shutil.rmtree(self.d)

    def good(self):
        return {k: (H if k.endswith("_SHA") else "/var/lib/superso-r2-stage/" + k.lower()) for k in self.KEYS}

    def load(self, values, extra=""):
        f = self.d / "params"
        f.write_text("# params\n" + "".join("%s=%s\n" % kv for kv in values.items()) + extra)
        return fn(API, 'load_params "$1" && echo "$P_PROMOTE_SQL $P_P5_GATE_SHA"', str(f))

    def test_good(self):
        r = self.load(self.good())
        self.assertEqual(r.returncode, 0, r.stderr)
        self.assertIn("/var/lib/superso-r2-stage/promote_sql " + H, r.stdout)

    def test_example_file(self):
        r = fn(API, 'load_params "$1" && params_pins_ok', str(HERE / "params.example"))
        self.assertEqual(r.returncode, 0, r.stderr)

    def test_rejects(self):
        g = self.good()
        cases = []
        m = dict(g); del m["P5_GATE_SHA"]; cases.append((m, ""))
        cases.append((g, "P5_GATE_SHA=%s\n" % H))                      # duplicate
        cases.append((dict(g, P5_GATE_SHA="abc"), ""))                  # bad sha
        cases.append((dict(g, PROMOTE_SQL="relative/promote.sql"), ""))
        cases.append((dict(g, PROMOTE_SQL="/x/../etc/shadow"), ""))
        cases.append((dict(g, PROMOTE_SQL="/x/$(id)"), ""))
        cases.append((g, "UNKNOWN_KEY=/x\n"))
        cases.append((g, "PROMOTE_SHA=%s\n" % H))                       # pinned in the script, not a param
        cases.append((g, "R2_API_SHA =%s\n" % H))
        cases.append((g, "BACKUP_ENV_FILE=/etc/superso/backup-production.env\n"))  # dropped: host facts
        for vals, extra in cases:
            self.assertNotEqual(self.load(vals, extra).returncode, 0, (vals, extra))


class Approval(unittest.TestCase):
    def setUp(self):
        self.d = Path(tempfile.mkdtemp())
        self.plan = self.d / "plan.json"
        self.plan.write_text(json.dumps(plan()))
        self.sha = "b" * 64

    def tearDown(self):
        shutil.rmtree(self.d)

    def compose(self, at):
        r = fn(API, "compose_approval", str(self.plan), self.sha, str(at))
        self.assertEqual(r.returncode, 0, r.stderr)
        f = self.d / "approval"
        f.write_text(r.stdout)
        return f

    def check(self, f, now, left=600, plan_file=None, sha=None):
        return fn(API, "check_approval", str(f), str(plan_file or self.plan), sha or self.sha, str(now), str(left)).returncode

    def test_valid(self):
        now = int(time.time())
        f = self.compose(now - 600)
        a = json.loads(f.read_text())
        self.assertEqual(set(a), {"plan", "approved", "backup_sha256", "backup_unix", "expires_unix"})
        self.assertEqual(a["expires_unix"], now - 600 + 3600)
        self.assertEqual(self.check(f, now), 0)

    def test_invalid(self):
        now = int(time.time())
        self.assertNotEqual(self.check(self.compose(now - 3500), now), 0)        # < 10 min left
        self.assertNotEqual(self.check(self.compose(now - 3700), now), 0)        # backup too old
        self.assertNotEqual(self.check(self.compose(now + 60), now), 0)          # backup in the future
        f = self.compose(now - 60)
        self.assertNotEqual(self.check(f, now, sha="c" * 64), 0)                 # other backup
        other = self.d / "other.json"
        other.write_text(json.dumps(dict(plan(), history_sha256="d" * 64)))
        self.assertNotEqual(self.check(f, now, plan_file=other), 0)             # plan changed
        a = json.loads(f.read_text()); a["expires_unix"] += 60; f.write_text(json.dumps(a))
        self.assertNotEqual(self.check(f, now), 0)                               # > backup + 1 h
        nine = self.d / "nine.json"
        nine.write_text(json.dumps(plan(["functions_%03d_x" % i for i in range(1, 10)])))
        self.plan = nine
        self.assertNotEqual(self.check(self.compose(now - 60), now), 0)          # not 10 pending
        self.plan.write_text(json.dumps(dict(plan(), extra=1)))
        self.assertNotEqual(fn(API, "compose_approval", str(self.plan), self.sha, str(now)).returncode, 0)


class Helpers(unittest.TestCase):
    def test_p5_line(self):
        self.assertEqual(fn(API, "p5_line_ok", "P5 PASS " + MANIFEST_SHA, MANIFEST_SHA).returncode, 0)
        for out in ("P5 PASS " + H, "P5 PASS " + MANIFEST_SHA + "\nextra", "P5 PASS  " + MANIFEST_SHA,
                    "P5 FAIL: x", "", " P5 PASS " + MANIFEST_SHA):
            self.assertNotEqual(fn(API, "p5_line_ok", out, MANIFEST_SHA).returncode, 0, out)

    def test_dropins(self):
        r = fn(API, 'release_dropin_body "$1" "R2 functions"', R2_REV).stdout.splitlines()
        self.assertEqual(r[1:], ["[Service]", "ExecStart=", "ExecStart=/opt/superso/owner/%s/api" % R2_REV])
        t = Path(tempfile.mkdtemp())
        try:
            f = t / "70.conf"
            body = fn(API, 'printf "%s\\n" "$FLAG_BODY"').stdout
            self.assertIn("Environment=FUNCTIONS_CONTROL_PLANE_ENABLED=true", body)
            self.assertNotIn("SUPERSO_BACKGROUND_WORKERS", body)
            f.write_text(body)
            self.assertEqual(fn(API, "flag_body_ok", str(f)).returncode, 0)
            f.write_text(body.replace("true", "false"))
            self.assertNotEqual(fn(API, "flag_body_ok", str(f)).returncode, 0)
        finally:
            shutil.rmtree(t)

    def test_minutes(self):
        for m in ("04", "07", "09", "34", "39"):
            self.assertEqual(fn(API, "minute_blocked", m).returncode, 0)
        for m in ("03", "10", "33", "40"):
            self.assertNotEqual(fn(API, "minute_blocked", m).returncode, 0)


class Guard(unittest.TestCase):
    def guard(self, arm, restore_rc, rc=3):
        code = ('R2_SOURCE_ONLY=1; source "$0"; hold_locks_for_operator(){ echo "HOLD $1"; }; '
                'restore_fn(){ echo RESTORE-RAN; return %d; }; retry_fn(){ :; }; %s; trap on_exit EXIT; exit %d'
                % (restore_rc, arm, rc))
        return run(BASH, "-c", code, str(API))

    def test_auto_restore_ok(self):
        r = self.guard("arm restore_fn 1 x retry_fn", 0)
        self.assertEqual(r.returncode, 3)
        self.assertIn("RESTORED and verified", r.stdout)
        self.assertNotIn("HOLD", r.stdout)

    def test_hold_uses_retry_fn(self):
        r = self.guard("arm restore_fn 1 x retry_fn", 1)
        self.assertIn("HOLD retry_fn", r.stdout)
        r = self.guard("arm restore_fn 0 x", 0)
        self.assertNotIn("RESTORE-RAN", r.stdout)
        self.assertIn("HOLD restore_fn", r.stdout)

    def test_disarmed(self):
        r = self.guard("arm restore_fn 1 x; disarm", 1)
        self.assertNotIn("RESTORE-RAN", r.stdout)
        self.assertNotIn("HOLD", r.stdout)


class RestoreGate(unittest.TestCase):
    def setUp(self):
        self.d = Path(tempfile.mkdtemp())

    def tearDown(self):
        shutil.rmtree(self.d)

    def cmp(self, live, restored):
        a, b = self.d / "l", self.d / "r"
        a.write_text(live); b.write_text(restored)
        return fn(GATE, "compare_counts", str(a), str(b))

    def test_compare(self):
        base = "public.a 1\npublic.b 20\n"
        self.assertEqual(self.cmp(base, "public.b 20\npublic.a 1\n").returncode, 0)
        r = self.cmp(base, "public.a 1\npublic.b 19\n")
        self.assertEqual(r.returncode, 3)
        self.assertIn("public.b 20 19", r.stdout)
        self.assertEqual(self.cmp(base, "public.a 1\n").returncode, 2)
        self.assertEqual(self.cmp(base, base + "public.c 0\n").returncode, 2)

    def test_safe_work_dir(self):
        self.assertEqual(fn(GATE, "safe_work_dir", "/var/lib/postgresql/superso-r2-restore-20261225T120000Z").returncode, 0)
        for p in ("/", "/var/lib/postgresql", "/var/lib/postgresql/16/main", "/var/lib/postgresql/superso-r2-restore-x",
                  "/var/lib/postgresql/superso-r2-restore-20261225T120000Z/../16"):
            self.assertNotEqual(fn(GATE, "safe_work_dir", p).returncode, 0, p)

    def test_strip_passwords(self):
        g = self.d / "globals.sql"
        g.write_text("CREATE ROLE superso_live;\nALTER ROLE superso_live WITH NOSUPERUSER LOGIN PASSWORD 'SCRAM-SHA-256$4096:abc$def:ghi';\n"
                     "ALTER ROLE x WITH LOGIN PASSWORD NULL;\nGRANT a TO b;\n")
        r = fn(GATE, "strip_passwords", str(g))
        self.assertEqual(r.returncode, 0)
        self.assertNotIn("PASSWORD", r.stdout)
        self.assertNotIn("SCRAM", r.stdout)
        self.assertIn("ALTER ROLE superso_live WITH NOSUPERUSER LOGIN;", r.stdout)
        self.assertIn("GRANT a TO b;", r.stdout)
        g.write_text("ALTER ROLE y PASSWORD 'it''s';\n")      # cannot be stripped cleanly -> refuse
        self.assertNotEqual(fn(GATE, "strip_passwords", str(g)).returncode, 0)

    def test_locale(self):
        for v in ("UTF8", "C.UTF-8", "en_US.UTF-8", "C"):
            self.assertEqual(fn(GATE, "valid_locale", v).returncode, 0)
        for v in ("x'; drop", "a b", ""):
            self.assertNotEqual(fn(GATE, "valid_locale", v).returncode, 0)


class BuildPins(unittest.TestCase):
    API_PIN = "263f904d8dda7fda2288abdce245f91b07958216da9596fe1e61996b6bbae28d"
    MIG_PIN = "1117fe505b8ef7706c2d0791ded6fdcb248e940619d5457028eecc287cf87ae8"

    def test_pins(self):
        api = API.read_text()
        self.assertIn("readonly R2_API_PIN=" + self.API_PIN, api)
        self.assertIn("readonly R2_MIGRATE_PIN=" + self.MIG_PIN, api)
        m = api[api.index("migrate_run(){"):]
        self.assertLess(m.index('"$R2_MIGRATE_PIN"'), m.index("systemd-run"))   # pinned before every run
        ex = (HERE / "params.example").read_text()
        self.assertIn("R2_API_SHA=" + self.API_PIN, ex)
        self.assertIn("R2_MIGRATE_SHA=" + self.MIG_PIN, ex)

    def test_params_must_match_pins(self):
        t = Path(tempfile.mkdtemp())
        try:
            f = t / "p"
            f.write_text((HERE / "params.example").read_text().replace(self.API_PIN, "e" * 64))
            self.assertNotEqual(fn(API, 'load_params "$1" && params_pins_ok', str(f)).returncode, 0)
        finally:
            shutil.rmtree(t)


class ReviewFixes(unittest.TestCase):
    def test_b1_unfreeze_before_promote(self):
        api = API.read_text()
        p = api[api.index("promote_and_gate(){"):api.index("start_r2(){")]
        self.assertLess(p.index("API unit still stopped"), p.index("unfreeze"))
        self.assertLess(p.index("unfreeze"), p.index("superso_live can log in (promote fence)"))
        self.assertLess(p.index("superso_live can log in (promote fence)"), p.index("superso_live not connected"))
        self.assertLess(p.index("superso_live not connected"), p.index('ddl_sql "$P_PROMOTE_SQL"'))
        # the RETRY paths reach promote only through promote_and_gate (which unfreezes first)
        r = api[api.index("promote_gate_then_start(){"):]
        r = r[:r.index("\n}\n")]
        self.assertEqual(r.count("promote_and_gate"), 1)   # the only forward path reaches promote via promote_and_gate
        self.assertEqual(api.count('ddl_sql "$P_PROMOTE_SQL"'), 1)
        self.assertIn('GRANTS COMMITTED', p)

    def test_s1_s2_s3(self):
        api = API.read_text()
        pre = api[api.index("do_preflight(){"):api.index("do_backup(){")]
        self.assertIn("backup_identity_check", pre)
        chk = api[api.index("backup_identity_check(){"):]
        chk = chk[:chk.index("\n}\n")]
        for n in ("User=superso-backup", "EnvironmentFile=$LOCAL_BACKUP_ENV", "PGHOST=/var/run/postgresql", "select 1"):
            self.assertIn(n, chk)
        for f in ("do_preflight(){", "start_r2(){", "rollback_b(){"):
            body = api[api.index(f):]
            body = body[:body.index("\n}\n")]
            self.assertIn("functions_flags_not_in_env_files", body, f)
        self.assertIn('systemd-run --unit="$MIGRATE_UNIT"', api)
        for f in ("restore_by_ledger(){", "recover_frozen(){"):
            body = api[api.index(f):]
            self.assertIn("migration_quiet", body[:body.index("\n}\n")], f)
        q = api[api.index("migration_quiet(){"):]
        q = q[:q.index("\n}\n")]
        self.assertIn("objid=74321051", q)
        self.assertIn("superso_production_ddl", q)

    def test_s5_n1_n3_n4_n7(self):
        api = API.read_text()
        w = api[api.index("do_window(){"):api.index("do_verify(){")]
        self.assertIn('head -n1 "$d/restore-gate.pass"', w)
        self.assertLess(w.index("wait_window"), w.index("approval still valid"))
        self.assertLess(w.index("approval still valid"), w.index("freeze"))
        self.assertIn("\"0 600\"", api[api.index("params(){"):])
        a = api[api.index("do_approve(){"):api.index("# ---------------------------------------------------------------- failure guard")]
        self.assertIn("root_dir_ok", a)
        self.assertNotRegex(a, r"install -d -m 0700 -o root -g root /etc/superso/production /etc")
        h = api[api.index("hold_advice(){"):api.index("# ---------------------------------------------------------------- window steps")]
        self.assertIn("rolcanlogin", h)
        self.assertIn("ALTER ROLE superso_live LOGIN", h)

    def test_current_infra_pins(self):
        api = API.read_text()
        for pin in ("86ba303d587b6239db71c42fa414089b183c9a56f5266767dc3366560222f1f9",
                    "3673ce27f0d4756939f8a7cc5ed3fa5ed9bdb54a53498cc560373b0a9f124c66",
                    "f9e54fddd4337c9978ec908ea1503b74036337a970a52e2228f387b5a77d2bde",
                    "b765cd21da9f9b8173bb9a2ada314ab16d610a3c93500368d01e1d73fbda45b0"):
            self.assertIn(pin, api)
        self.assertNotIn("9a9e1a86", api)
        t = Path(tempfile.mkdtemp())
        try:
            f = t / "p"
            f.write_text((HERE / "params.example").read_text().replace("3673ce27f0d4756939f8a7cc5ed3fa5ed9bdb54a53498cc560373b0a9f124c66", "9" * 64))
            self.assertNotEqual(fn(API, 'load_params "$1" && params_pins_ok', str(f)).returncode, 0)
        finally:
            shutil.rmtree(t)

    def test_gate_nits(self):
        gate = GATE.read_text()
        self.assertIn("'la=' || current_setting('listen_addresses')", gate)
        self.assertIn('= "la="', gate)
        d = Path(tempfile.mkdtemp())
        try:
            g = d / "g.sql"
            g.write_text("CREATE ROLE a;\n")
            self.assertEqual(fn(GATE, "no_tablespaces", str(g)).returncode, 0)
            g.write_text("CREATE ROLE a;\nCREATE TABLESPACE fast OWNER postgres LOCATION '/x';\n")
            self.assertNotEqual(fn(GATE, "no_tablespaces", str(g)).returncode, 0)
        finally:
            shutil.rmtree(d)
        pas = gate[gate.index("    0) sha_file"):]
        self.assertTrue(pas.startswith('    0) sha_file "$d/superso_production.dump" > "$d/restore-gate.pass"'))


class ReReview(unittest.TestCase):
    """5f67afa re-review: RETRY wedge, partial approvals, env-file regex, hold advice."""
    def test_retry_wedge_goes_to_rollback_b(self):
        # STATE is a readonly /root path, so this is checked structurally: with promote committed
        # and the unit not stopped, RETRY goes straight to rollback B and never reruns promote.
        api = API.read_text()
        body = api[api.index("promote_gate_then_start(){"):]
        body = body[:body.index("\n}\n")]
        self.assertLess(body.index('-f "$STATE/promote-committed" ] && ! unit_stopped'), body.index("promote_and_gate"))
        self.assertIn("rollback_b; return", body)

    def test_unit_stopped_states(self):
        for state, ok in (("inactive", 0), ("failed", 0), ("activating", 1), ("active", 1), ("deactivating", 1)):
            r = run(BASH, "-c", 'R2_SOURCE_ONLY=1; source "$0"; systemctl(){ echo "$S"; }; unit_stopped',
                    str(API), env={"S": state})
            self.assertEqual(r.returncode != 0, bool(ok), state)
        api = API.read_text()
        p = api[api.index("promote_and_gate(){"):api.index("start_r2(){")]
        self.assertIn("unit_stopped", p)

    def test_partial_approval(self):
        d = Path(tempfile.mkdtemp())
        try:
            now = int(time.time())
            pl = d / "plan.json"
            pl.write_text(json.dumps(plan(["functions_%03d_x" % i for i in range(8, 11)])))
            ap = d / "a.json"
            ap.write_text(fn(API, "compose_approval", str(pl), "b" * 64, str(now - 60)).stdout)
            ok = lambda n: fn(API, "check_approval", str(ap), str(pl), "b" * 64, str(now), "600", *n).returncode
            self.assertEqual(ok(["3"]), 0)
            self.assertNotEqual(ok([]), 0)          # default still requires 10
            self.assertNotEqual(ok(["4"]), 0)
            pl.write_text(json.dumps(plan(["functions_%03d_x" % i for i in (7, 8, 10)])))   # not the tail
            ap.write_text(fn(API, "compose_approval", str(pl), "b" * 64, str(now - 60)).stdout)
            self.assertNotEqual(ok(["3"]), 0)
            pl.write_text(json.dumps(plan()))
            ap.write_text(fn(API, "compose_approval", str(pl), "b" * 64, str(now - 60)).stdout)
            self.assertEqual(ok([]), 0)
            self.assertEqual(ok(["10"]), 0)
        finally:
            shutil.rmtree(d)

    def test_env_file_regex(self):
        d = Path(tempfile.mkdtemp())
        try:
            f = d / "env"
            for text, absent in (("A=1\nB=2\n", True),
                                 ("FUNCTIONS_CONTROL_PLANE_ENABLED=true\n", False),
                                 ("  export   FUNCTIONS_CONTROL_PLANE_ENABLED = true\n", False),
                                 ("\tFUNCTIONS_CONTROL_PLANE_ENABLED=false\n", False),
                                 ("# FUNCTIONS_CONTROL_PLANE_ENABLED=true\nX_FUNCTIONS_CONTROL_PLANE_ENABLED=1\n", True)):
                f.write_text(text)
                r = run(BASH, "-c", 'R2_SOURCE_ONLY=1; source "$0"; env_files(){ echo "$F"; }; '
                        'env_files_key_absent FUNCTIONS_CONTROL_PLANE_ENABLED', str(API), env={"F": str(f)})
                self.assertEqual(r.returncode == 0, absent, text)
        finally:
            shutil.rmtree(d)

    def test_hold_advice(self):
        for ledger, needle in (("113", "start R1"), ("123", "rollback-b"), ("117", "PARTIAL"), ("99", "unexpected")):
            r = fn(API, "hold_advice", ledger)
            self.assertIn(needle, r.stdout, ledger)
        rb = RUNBOOK.read_text()
        sec = rb[rb.index("**Partial ledger (114–122).**"):]
        for needle in ("commits each migration separately", "schema_migration_attempts", "pg_dump -Fc",
                       "migrate_run -plan", "compose_approval", 'check_approval', '"$((123 - N))"',
                       "migrate_run -approval", "RETRY", "Do not RELEASE"):
            self.assertIn(needle, sec)


class Consistency(unittest.TestCase):
    def test_pins_and_rules(self):
        api, gate = API.read_text(), GATE.read_text()
        for pin in (R2_REV, R1_SHA, PROMOTE_SHA, MANIFEST_SHA,
                    "0c44053befaa3d0ea102e3ce1fc1d7ef7abf93470bccb34de6926f5a8e3df03e",
                    "211d538c98cb09a3fb96c832ed0e810b372a6af5fd85b58e08f258df97f09ea0",
                    "8a0da396ae893a9e8f025c24f1ff86f4f1e154a4f095638e80c1ddfbd5a34e62"):
            self.assertIn(pin, api)
        rb = RUNBOOK.read_text()
        for pin in (R2_REV, R1_SHA, PROMOTE_SHA, MANIFEST_SHA):
            self.assertIn(pin, rb)
        for t in (api, gate):
            self.assertNotRegex(t, r"psql[^\n]*\s-f\s")
            self.assertNotRegex(t, r"(source|cat|grep|awk)[^\n]*\$MIGRATION_ENV")
            self.assertNotRegex(t, r"SUPERSO_BACKGROUND_WORKERS=[a-z]")
        self.assertNotIn("api.env", api)
        # the password reaches psql through the environment, never argv
        self.assertIn("PGPASSWORD=u.unquote(t.password)", api)
        self.assertIn("-U','superso_production_ddl'", api)

    def test_host_facts(self):
        api, gate = API.read_text(), GATE.read_text()
        proof = api[api.index("backup_grant_proof(){"):]
        proof = proof[:proof.index("\n}\n")]
        for needle in ("User=superso-backup", "Group=superso-backup", "EnvironmentFile=$LOCAL_BACKUP_ENV",
                       "Environment=PGHOST=/var/run/postgresql", "ProtectSystem=strict", "PrivateTmp=yes",
                       "pg_dump --schema-only --no-password -d superso_production -f /dev/null"):
            self.assertIn(needle, proof)
        self.assertIn("readonly LOCAL_BACKUP_ENV=/etc/superso/local-backup.env", api)
        self.assertNotIn("PGPASSFILE=", api)
        helper = api[api.index("readonly DDL_HELPER="):api.index("ddl_sql(){")]
        self.assertIn("t.path!='/'+db", helper)
        self.assertIn("'-d',db", helper)
        self.assertNotIn("template", helper)
        self.assertIn("readonly DDL_DB=superso_production", api)
        self.assertIn("readonly BIN=/usr/lib/postgresql/$PG_MAJOR/bin", gate)
        self.assertIn("readonly PG_MAJOR=18", gate)
        self.assertIn("--encoding=UTF8 --locale-provider=libc --locale=C.UTF-8", gate)
        self.assertNotIn("en_US", gate)
        self.assertNotIn("icu", gate.lower().replace("--locale-provider=libc", ""))
        self.assertNotIn('< "$d/globals.sql"', gate)       # globals only through strip_passwords

    def test_window_order(self):
        api = API.read_text()
        w = api[api.index("do_window(){"):api.index("do_verify(){")]
        order = ["take_locks", "do_preflight", "restore-gate.pass", "check_approval", "arm restore_by_ledger 1",
                 "freeze", "migrate_run -approval", "arm promote_gate_then_start 0", "promote_and_gate",
                 "arm rollback_b 1", "start_r2", "disarm"]
        idx = [w.index(o) for o in order]
        self.assertEqual(idx, sorted(idx), order)
        p = api[api.index("promote_and_gate(){"):api.index("start_r2(){")]
        self.assertLess(p.index("superso_live not connected"), p.index("ddl_sql"))
        self.assertLess(p.index("ddl_sql"), p.index("p5_gate first"))
        self.assertLess(p.index("p5_gate first"), p.index("backup_grant_proof"))
        s = api[api.index("start_r2(){"):api.index("recover_frozen(){")]
        for a, b in (("FLAG_DROPIN", "systemctl restart"), ("systemctl restart", "wait_ready"),
                     ("wait_ready", 'sleep "$SETTLE"'), ('sleep "$SETTLE"', "p5_gate second")):
            self.assertLess(s.index(a), s.index(b), (a, b))
        b = api[api.index("rollback_b(){"):api.index("promote_and_gate(){")]
        self.assertIn('"$LEDGER_AFTER"', b)
        self.assertIn("FLAG_BODY", b)
        self.assertIn("promote-committed", b)
        self.assertNotIn("ddl_sql", b)                  # no SQL in rollback B
        self.assertNotIn("ROLLBACK_GRANTS_SQL\"", b)
        pre = api[api.index("restore_pre(){"):api.index("restore_by_ledger(){")]
        self.assertLess(pre.index('"$LEDGER_BEFORE"'), pre.index("systemctl restart"))
        self.assertNotIn("ddl_sql \"$P_ROLLBACK_GRANTS_SQL\"", api)
        for t in (api, GATE.read_text()):
            import re
            for m in re.finditer(r"\bsleep [0-9.\"$A-Z{}]+[^\n;]*", t):
                self.assertIn("8>&- 9>&-", m.group(0), m.group(0))


TOOLS = os.environ.get("R2_TOOLS")


@unittest.skipUnless(TOOLS, "set R2_TOOLS to check infra files")
class InfraFiles(unittest.TestCase):
    def test_pins(self):
        h = lambda n: hashlib.sha256((Path(TOOLS) / n).read_bytes()).hexdigest()
        self.assertEqual(h("promote.sql"), PROMOTE_SHA)
        self.assertEqual(h("p5_manifest.json"), MANIFEST_SHA)
        gate = (Path(TOOLS) / "p5_gate.sql").read_text()
        self.assertIn("\\echo 'P5 PASS %s'" % MANIFEST_SHA, gate)


if __name__ == "__main__":
    unittest.main(verbosity=2)
