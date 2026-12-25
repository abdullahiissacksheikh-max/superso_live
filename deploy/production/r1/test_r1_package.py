#!/usr/bin/env python3
"""Offline self-test for the R1 deploy package. Touches no server and needs no root.

Run: python3 -I deploy/production/r1/test_r1_package.py
Optional: R1_ARTIFACTS=<repo>/.run/eng048/r1-bf98b84 also checks the real binary and dist
against the pinned digests.
"""
import hashlib
import os
import re
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

HERE = Path(__file__).resolve().parent
API = HERE / "r1_api_swap.sh"
UI = HERE / "r1_ui_deploy.sh"
RUNBOOK = HERE / "R1-RUNBOOK.md"
NEW_REV = "bf98b84c5edb28744bd4ef2b308cae6fd1699f22"
NEW_SHA = "89c84fe25a84fc345142fad1d8b1b17d0a8589ddd0875a189551a1aac4a17ddb"
OLD_REV = "3b1b40010ebc0d70bad5cfe122edcffceaae843c"
OLD_SHA = "381ed21d918a7f3f5c8e389f5d21516b820c93a6c7751790ec481e649a8e930b"
MANIFEST_SHA = "ecc6347b59682944f2b1c482139e3f7dc61b95a2495dd4433aa00ef56022fa67"
BASH = shutil.which("bash")


def run(*args, env=None):
    e = dict(os.environ)
    e.update(env or {})
    return subprocess.run(args, capture_output=True, text=True, env=e, timeout=60, stdin=subprocess.DEVNULL)


def fn(script, call, *args):
    """Source a script without running main, then call one function. Returns exit code."""
    code = 'R1_SOURCE_ONLY=1; source "$0"; ' + call + ' "$@"'
    return run(BASH, "-c", code, str(script), *args).returncode


def sha(b):
    return hashlib.sha256(b).hexdigest()


class Cli(unittest.TestCase):
    def test_syntax(self):
        for s in (API, UI):
            self.assertEqual(run(BASH, "-n", str(s)).returncode, 0, s)

    def test_shellcheck(self):
        if not shutil.which("shellcheck"):
            self.skipTest("shellcheck not installed")
        r = run("shellcheck", "-x", str(API), str(UI))
        self.assertEqual(r.returncode, 0, r.stdout)

    def test_usage_and_bad_commands(self):
        for s in (API, UI):
            for args in ([], ["bogus"], ["--dry-run"], ["--dry-run", "bogus"]):
                r = run(BASH, str(s), *args)
                self.assertEqual(r.returncode, 2, (s, args))
                self.assertIn("Usage:", r.stderr)

    def test_dry_run_needs_no_root_and_shows_pins(self):
        for cmd in ("preflight", "backup", "apply", "verify", "rollback", "check12-off", "check12-on", "secret-fp"):
            r = run(BASH, str(API), "--dry-run", cmd)
            self.assertEqual(r.returncode, 0, (cmd, r.stderr))
            self.assertIn("DRY RUN", r.stdout)
        a = run(BASH, str(API), "--dry-run", "apply").stdout
        for pin in (NEW_REV, NEW_SHA, OLD_SHA, "8a0da396ae893a9e8f025c24f1ff86f4f1e154a4f095638e80c1ddfbd5a34e62", "113", "8443"):
            self.assertIn(pin, a)
        for cmd in ("preflight", "apply", "verify", "rollback"):
            r = run(BASH, str(UI), "--dry-run", cmd)
            self.assertEqual(r.returncode, 0, cmd)
        self.assertIn(MANIFEST_SHA, run(BASH, str(UI), "--dry-run", "apply").stdout)

    @unittest.skipIf(os.geteuid() == 0, "running as root")
    def test_real_commands_refuse_without_root(self):
        for s, cmds in ((API, ["preflight", "apply", "verify", "rollback", "backup"]), (UI, ["preflight", "apply", "rollback"])):
            for c in cmds:
                r = run(BASH, str(s), c)
                self.assertEqual(r.returncode, 1, (s, c))
                self.assertIn("run as root", r.stderr)


class ApiHelpers(unittest.TestCase):
    def setUp(self):
        self.d = Path(tempfile.mkdtemp())

    def tearDown(self):
        shutil.rmtree(self.d)

    def test_hex_and_uuid(self):
        self.assertEqual(fn(API, "is_hex40", NEW_REV), 0)
        self.assertNotEqual(fn(API, "is_hex40", NEW_REV[:-1]), 0)
        self.assertNotEqual(fn(API, "is_hex40", NEW_REV.upper()), 0)
        self.assertEqual(fn(API, "is_hex64", NEW_SHA), 0)
        self.assertNotEqual(fn(API, "is_hex64", NEW_SHA + "0"), 0)
        self.assertEqual(fn(API, "is_uuid", "0b6f2b8e-1c2d-4e5f-8a9b-0c1d2e3f4a5b"), 0)
        self.assertNotEqual(fn(API, "is_uuid", "x'; drop table projects; --"), 0)

    def test_sha_ok(self):
        f = self.d / "api"
        f.write_bytes(b"binary")
        good = sha(b"binary")
        self.assertEqual(fn(API, "sha_ok", str(f), good), 0)
        self.assertNotEqual(fn(API, "sha_ok", str(f), NEW_SHA), 0)
        self.assertNotEqual(fn(API, "sha_ok", str(f), good[:63]), 0)
        self.assertNotEqual(fn(API, "sha_ok", str(self.d / "missing"), good), 0)
        link = self.d / "link"
        link.symlink_to(f)
        self.assertNotEqual(fn(API, "sha_ok", str(link), good), 0)

    def test_parse_execstart(self):
        line = ("{ path=/opt/superso/owner/%s/api ; argv[]=/opt/superso/owner/%s/api ; ignore_errors=no ; "
                "start_time=[n/a] ; stop_time=[n/a] ; pid=0 ; code=(null) ; status=0/0 }") % (OLD_REV, OLD_REV)
        out = run(BASH, "-c", 'R1_SOURCE_ONLY=1; source "$0"; parse_execstart', str(API)).stdout  # empty stdin
        self.assertEqual(out, "")
        r = subprocess.run([BASH, "-c", 'R1_SOURCE_ONLY=1; source "$0"; parse_execstart', str(API)],
                           input=line + "\n", capture_output=True, text=True)
        self.assertEqual(r.stdout.strip(), "/opt/superso/owner/%s/api" % OLD_REV)

    def test_minute_window(self):
        for m in ("04", "05", "07", "09", "34", "37", "39"):
            self.assertEqual(fn(API, "minute_blocked", m), 0, m)
        for m in ("00", "03", "10", "20", "33", "40", "59"):
            self.assertNotEqual(fn(API, "minute_blocked", m), 0, m)

    def test_storage_body(self):
        f = self.d / "storage.conf"
        # exactly what storage-golive.sh wrote
        f.write_bytes(b"[Service]\nEnvironment=SUPERSO_STORAGE_ENABLED=true\n")
        self.assertEqual(fn(API, "storage_body_ok", str(f)), 0)
        f.write_bytes(b"[Service]\nEnvironment=SUPERSO_STORAGE_ENABLED=false\n")
        self.assertNotEqual(fn(API, "storage_body_ok", str(f)), 0)
        f.write_bytes(b"[Service]\nEnvironment=SUPERSO_STORAGE_ENABLED=true\nExecStart=\n")
        self.assertNotEqual(fn(API, "storage_body_ok", str(f)), 0)

    def test_nft_rule(self):
        base = (" chain local_out {\n  meta skuid 997 tcp dport { 443, 465, 587 } accept\n"
                "  meta skuid 997 ip daddr @denied4 counter reject\n }\n")
        f = self.d / "full.nft"
        f.write_text(base)
        self.assertNotEqual(fn(API, "nft_file_has_rule", str(f)), 0)
        f.write_text(base.replace("  meta skuid 997 ip daddr @denied4",
                                  "  meta skuid 997 ip daddr 84.247.188.51 tcp dport 8443 accept\n  meta skuid 997 ip daddr @denied4"))
        self.assertEqual(fn(API, "nft_file_has_rule", str(f)), 0)

    def test_release_dropin(self):
        out = run(BASH, "-c", 'R1_SOURCE_ONLY=1; source "$0"; release_dropin_body "$1"', str(API), NEW_REV).stdout
        lines = out.splitlines()
        self.assertEqual(lines[1:], ["[Service]", "ExecStart=", "ExecStart=/opt/superso/owner/%s/api" % NEW_REV])
        self.assertNotIn("Environment", out)


class UiHelpers(unittest.TestCase):
    def setUp(self):
        self.d = Path(tempfile.mkdtemp())
        self.dist = self.d / "dist"
        (self.dist / "assets").mkdir(parents=True)
        files = {"index.html": b"<html>", "assets/app.js": b"js", "favicon.svg": b"svg"}
        for k, v in files.items():
            (self.dist / k).write_bytes(v)
        self.man = self.d / "dist.sha256"
        self.man.write_text("".join("%s  ./%s\n" % (sha(v), k) for k, v in sorted(files.items())))
        self.msha = sha(self.man.read_bytes())

    def tearDown(self):
        shutil.rmtree(self.d)

    def vd(self, msha=None):
        return fn(UI, "verify_dist", str(self.dist), str(self.man), msha or self.msha)

    def test_good(self):
        self.assertEqual(self.vd(), 0)

    def test_wrong_manifest_sha(self):
        self.assertNotEqual(self.vd(MANIFEST_SHA), 0)

    def test_modified_file(self):
        (self.dist / "assets/app.js").write_bytes(b"evil")
        self.assertNotEqual(self.vd(), 0)

    def test_extra_file(self):
        (self.dist / "extra.js").write_bytes(b"x")
        self.assertNotEqual(self.vd(), 0)

    def test_symlink(self):
        (self.dist / "l").symlink_to(self.dist / "index.html")
        self.assertNotEqual(self.vd(), 0)

    def test_traversal_in_manifest(self):
        self.man.write_text(self.man.read_text() + "%s  ./../x\n" % ("0" * 64))
        self.assertNotEqual(self.vd(sha(self.man.read_bytes())), 0)

    def site(self, n_old, extra=""):
        old = "/opt/superso/owner/%s-ui-storage2/public" % OLD_REV
        body = "server {\n" + "".join("  location /x%d { root %s; }\n" % (i, old) for i in range(n_old)) + extra + "}\n"
        f = self.d / "site"
        f.write_text(body)
        return f, old

    def test_swap_root(self):
        new = "/opt/superso/owner/%s-ui-r1/public" % NEW_REV
        f, old = self.site(2)
        out = self.d / "next"
        self.assertEqual(fn(UI, "swap_root", str(f), old, new, str(out)), 0)
        self.assertEqual(out.read_text().count("root %s;" % new), 2)
        self.assertNotIn(old, out.read_text())
        back = self.d / "back"
        self.assertEqual(fn(UI, "swap_root", str(out), new, old, str(back)), 0)
        self.assertEqual(back.read_text(), f.read_text())
        for n in (0, 1, 3):
            f, old = self.site(n)
            self.assertNotEqual(fn(UI, "swap_root", str(f), old, new, str(out)), 0, n)
        f, old = self.site(2, "  root %s;\n" % new)
        self.assertNotEqual(fn(UI, "swap_root", str(f), old, new, str(out)), 0)


class Guard(unittest.TestCase):
    """on_exit: restore once when armed; hold the locks only if the restore does not verify."""
    def guard(self, restore_rc, auto="1", armed=True, rc=3):
        code = ('R1_SOURCE_ONLY=1; source "$0"; '
                'hold_locks_for_operator(){ echo "HOLD $1"; }; '
                'fake(){ echo RESTORE-RAN; return %d; }; ' % restore_rc +
                ('arm fake %s apply; ' % auto if armed else '') +
                'trap on_exit EXIT; exit %d' % rc)
        return run(BASH, "-c", code, str(API))

    def test_restore_ok(self):
        r = self.guard(0)
        self.assertEqual(r.returncode, 3)
        self.assertIn("RESTORE-RAN", r.stdout)
        self.assertIn("RESTORED and verified", r.stdout)
        self.assertNotIn("HOLD", r.stdout)

    def test_restore_fails_then_hold(self):
        r = self.guard(1)
        self.assertEqual(r.returncode, 3)
        self.assertIn("HOLD fake", r.stdout)

    def test_no_auto_goes_to_hold(self):
        r = self.guard(0, auto="0")
        self.assertNotIn("RESTORE-RAN", r.stdout)
        self.assertIn("HOLD fake", r.stdout)

    def test_disarmed_or_success_does_nothing(self):
        r = self.guard(1, armed=False)
        self.assertNotIn("RESTORE-RAN", r.stdout)
        self.assertNotIn("HOLD", r.stdout)
        r = self.guard(1, rc=0)
        self.assertEqual(r.returncode, 0)
        self.assertNotIn("RESTORE-RAN", r.stdout)


class Consistency(unittest.TestCase):
    def test_pins_agree(self):
        api, ui = API.read_text(), UI.read_text()
        for pin in (NEW_REV, OLD_REV):
            self.assertIn(pin, api)
            self.assertIn(pin, ui)
        self.assertIn(NEW_SHA, api)
        self.assertIn(OLD_SHA, api)
        self.assertIn(MANIFEST_SHA, ui)
        if RUNBOOK.exists():
            rb = RUNBOOK.read_text()
            for pin in (NEW_REV, NEW_SHA, OLD_SHA, MANIFEST_SHA):
                self.assertIn(pin, rb)

    def test_review_fixes_present(self):
        api, ui = API.read_text(), UI.read_text()
        watch = "0c44053befaa3d0ea102e3ce1fc1d7ef7abf93470bccb34de6926f5a8e3df03e"
        refresh = "211d538c98cb09a3fb96c832ed0e810b372a6af5fd85b58e08f258df97f09ea0"
        for t in (api, ui):
            self.assertIn(watch, t)
            self.assertIn(refresh, t)
            body = t[t.index("watch_check(){"):]
            body = body[:body.index("\n}\n")]
            # both pins are checked before the watchdog code is executed
            self.assertLess(body.index('sha_ok "$WATCH"'), body.index("exec(open"))
            self.assertLess(body.index('sha_ok "$REFRESH"'), body.index("exec(open"))
        crl = api[api.index("crl_ok_for(){"):]
        crl = crl[:crl.index("\n}\n")]
        for needle in ("new_ca_dir", "trust3a.json", "-verify -CAfile", "tail -c", "-crl_check"):
            self.assertIn(needle, api if needle == "trust3a.json" else crl)
        self.assertIn("dbsize * 3 + 2147483648", api)
        self.assertIn("pg_dumpall --globals-only", api)
        self.assertNotIn("--no-owner", api)
        c12 = api[api.index("restore_c12(){"):api.index("do_check12_off(){")]
        self.assertLess(c12.index("reset-failed"), c12.index('systemctl restart "$UNIT"'))
        self.assertLess(c12.index('systemctl restart "$UNIT"'), c12.index("check_invariants"))
        self.assertLess(c12.index("check_invariants"), c12.index('"$STATE/invocation"'))
        on = api[api.index("do_check12_on(){"):api.index("do_secret_fp(){")]
        self.assertIn("arm restore_c12 0 check12-on", on)
        self.assertIn("arm rollback_to_old 0 rollback", api)
        self.assertIn("arm rollback_to_old 1 apply", api)
        self.assertIn("arm restore_c12 1 check12-off", api)
        for c in ("apply", "rollback", "check12-off", "check12-on"):
            self.assertRegex(api, r"\n    %s\) trap on_exit EXIT; " % c)
        self.assertIn('rm -f "$STATE/invocation"', api[api.index("rollback_to_old(){"):])
        self.assertIn("NRestarts", api)
        hold = api[api.index("hold_locks_for_operator(){"):api.index("rollback_to_old(){")]
        for needle in ("RETRY)", "RELEASE)", "kill $$", "crl_deadline", "CANNOT run from another shell"):
            self.assertIn(needle, hold)
        # sleeps never keep the lock descriptors
        for t in (api, ui):
            for m in re.finditer(r"\bsleep [0-9.]+[^\n;]*", t):
                self.assertIn("8>&- 9>&-", m.group(0), m.group(0))
        sw = ui[ui.index("switch_site(){"):]
        self.assertIn("if ! systemctl reload nginx", sw[:sw.index("\n}\n")])

    def test_no_secret_reads(self):
        for s in (API, UI):
            t = s.read_text()
            self.assertNotRegex(t, r"(source|\.|cat|grep)\s+/etc/superso/(db|limited)/[a-z.-]*\.(env|runtime)")
            self.assertNotRegex(t, r"psql[^\n]*\s-f\s")
            self.assertNotIn("api.env", t)


ART = os.environ.get("R1_ARTIFACTS")


@unittest.skipUnless(ART, "set R1_ARTIFACTS to check the real artifacts")
class Artifacts(unittest.TestCase):
    def test_binary(self):
        p = Path(ART) / "out/api-vcs.1"
        self.assertEqual(fn(API, "sha_ok", str(p), NEW_SHA), 0)
        sums = (Path(ART) / "out/SHA256SUMS").read_text()
        self.assertRegex(sums, r"(?m)^%s  out/api-vcs\.1$" % NEW_SHA)

    def test_dist(self):
        self.assertEqual(fn(UI, "verify_dist", str(Path(ART) / "dist-fe1"), str(Path(ART) / "out/dist.sha256"), MANIFEST_SHA), 0)


if __name__ == "__main__":
    if not BASH:
        sys.exit("bash required")
    unittest.main(verbosity=2)
