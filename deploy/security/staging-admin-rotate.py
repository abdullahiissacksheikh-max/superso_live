#!/usr/bin/env python3
"""G1: owner-run rotation of the single STAGING Super Admin password (ENG-050).

One command, run by the owner on the Mac:

    python3 -I deploy/security/staging-admin-rotate.py [--since 2026-12-24]

What it does (superso_staging only; superso_production is refused at three layers):
  0. Proves the loopback API on 127.0.0.1:18080 is superso-stg-api.service and reads the
     single active staging Super Admin row (nothing about it is printed).
  1. Asks for the CURRENT (exposed) password (hidden), checks it locally against the stored
     bcrypt hash, and opens one pre-rotation session with it (token kept in memory only).
  2. Asks for the NEW password twice (hidden), hashes it HERE (bcrypt cost 12); only the hash
     crosses SSH. One guarded UPDATE sets password_hash and bumps session_version, which the
     backend checks on every dashboard request (internal/middleware/auth.go:103), stream
     (DashboardSessionActive) and management grant/principal (managementauth CurrentOwner):
     every existing session and management grant for this admin stops working. Admin
     sessions have no refresh token (pkg/auth/jwt.go: single 24 h access JWT).
  3. Verifies and prints status codes only: pre-rotation session refused (401), old password
     refused (401), new password accepted (200) and /admin/me with the new session (200).
  4. Prints read-only COUNTS of objects that survive a password rotation (API keys and admin
     accounts created since --since) so the owner can review them in the dashboard.

Passwords, hashes, tokens and the admin email are never printed, logged, written to disk or
placed in any process argv (local or remote): they travel only on SSH stdin.
Requires: python3 with the `bcrypt` module and the existing operator SSH key.
"""
import argparse
import datetime
import getpass
import json
import os
import re
import subprocess
import sys

STAGING_DB = "superso_staging"
FORBIDDEN_DBS = ("superso_production", "superso_development")
STAGING_UNIT = "superso-stg-api.service"
STAGING_PORT = "18080"
KEY = os.path.expanduser(os.environ.get("SUPERSO_VDS_KEY", "~/.ssh/superso_vds_ed25519"))
HOST = os.environ.get("SUPERSO_VDS_HOST", "root@84.247.188.51")
UUID_RE = re.compile(r"^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$")
HASH_RE = re.compile(r"^\$2[aby]\$1[0-4]\$[./A-Za-z0-9]{53}$")


def psql(db):
    """Remote psql command for the staging DB only. Raises on anything else."""
    if db != STAGING_DB or db in FORBIDDEN_DBS:
        raise SystemExit("Refused: this tool only targets %s." % STAGING_DB)
    return "cd /tmp && sudo -u postgres psql -XAtq -v ON_ERROR_STOP=1 -d " + STAGING_DB


def guard_sql():
    return ("DO $g$ BEGIN IF current_database() <> '%s' THEN "
            "RAISE EXCEPTION 'not staging; nothing changed'; END IF; END $g$;\n" % STAGING_DB)


def rotation_sql(admin_id, old_hash, new_hash, version):
    """Single guarded transaction. Optimistic: refuses if the row changed since it was read."""
    if not UUID_RE.match(admin_id) or not HASH_RE.match(old_hash) or not HASH_RE.match(new_hash):
        raise SystemExit("Refused: unexpected id/hash shape. Nothing changed.")
    if not isinstance(version, int) or version < 0:
        raise SystemExit("Refused: unexpected session_version. Nothing changed.")
    return ("BEGIN;\n" + guard_sql() +
            "DO $g$ BEGIN\n"
            "  IF (SELECT count(*) FROM public.admins WHERE role='super_admin' AND status='active'"
            " AND deactivated_at IS NULL) <> 1\n"
            "     OR (SELECT count(*) FROM public.admins WHERE id='%s' AND role='super_admin'"
            " AND status='active' AND deactivated_at IS NULL AND session_version=%d"
            " AND password_hash='%s') <> 1\n"
            "  THEN RAISE EXCEPTION 'unexpected admin state; nothing changed'; END IF;\n"
            "END $g$;\n"
            "UPDATE public.admins SET password_hash='%s', session_version=session_version+1,"
            " updated_at=now() WHERE id='%s';\n"
            "COMMIT;\n"
            "SELECT 'rotated|'||session_version FROM public.admins WHERE id='%s';\n"
            % (admin_id, version, old_hash, new_hash, admin_id, admin_id))


def ssh(cmd, data=b""):
    return subprocess.run(["ssh", "-o", "IdentitiesOnly=yes", "-o", "BatchMode=yes", "-i", KEY, HOST, cmd],
                          input=data, capture_output=True, timeout=60)


def query(sql):
    r = ssh(psql(STAGING_DB), (guard_sql() + sql).encode())
    if r.returncode:
        raise SystemExit("Staging query failed (exit %d). Nothing changed." % r.returncode)
    return r.stdout.decode().strip()


def staging_api_identity():
    """The loopback listener on :18080 must be the MainPID of superso-stg-api.service."""
    cmd = ("pid=$(systemctl show -p MainPID --value %s); [ \"${pid:-0}\" -gt 0 ] && "
           "ss -Hltnp 'sport = :%s' | grep -q \"pid=$pid,\" && echo STAGING_API_OK" % (STAGING_UNIT, STAGING_PORT))
    return "STAGING_API_OK" in ssh(cmd).stdout.decode()


def login(email, password):
    """Returns (http_code, token). Body (with password) goes over stdin only."""
    body = json.dumps({"email": email, "password": password}).encode()
    r = ssh("curl -sS -o - -w '\\n%%{http_code}' -X POST http://127.0.0.1:%s/api/v1/admin/login "
            "-H 'Content-Type: application/json' --data-binary @-" % STAGING_PORT, body)
    out = r.stdout.decode().rsplit("\n", 1)
    code = out[-1].strip() if len(out) == 2 else "?"
    try:
        token = (json.loads(out[0]).get("data") or {}).get("token", "")
    except Exception:
        token = ""
    return code, token


def me(token):
    """HTTP status of GET /admin/me; the Authorization header is read by curl from stdin."""
    r = ssh("curl -sS -o /dev/null -w '%%{http_code}' -H @- http://127.0.0.1:%s/api/v1/admin/me" % STAGING_PORT,
            ("Authorization: Bearer %s\n" % token).encode())
    return r.stdout.decode().strip() or "?"


def main():
    import bcrypt  # local only

    ap = argparse.ArgumentParser(description="Rotate the staging Super Admin password (superso_staging only).")
    ap.add_argument("--since", default=(datetime.date.today() - datetime.timedelta(days=7)).isoformat(),
                    help="exposure date (YYYY-MM-DD) for the surviving-object counts")
    a = ap.parse_args()
    if not re.match(r"^\d{4}-\d{2}-\d{2}$", a.since):
        sys.exit("--since must be YYYY-MM-DD")

    if not staging_api_identity():
        sys.exit("0) Refused: 127.0.0.1:%s is not owned by %s. Nothing changed." % (STAGING_PORT, STAGING_UNIT))
    rows = [l for l in query("SELECT id||'|'||email||'|'||password_hash||'|'||session_version FROM public.admins "
                             "WHERE role='super_admin' AND status='active' AND deactivated_at IS NULL;").splitlines()
            if l.count("|") == 3]
    if len(rows) != 1:
        sys.exit("0) Expected exactly one active staging Super Admin; found %d. Nothing changed." % len(rows))
    admin_id, email, stored, version = rows[0].split("|")
    version = int(version)
    print("0) Staging API identity and single staging Super Admin: OK")

    old = getpass.getpass("Current (exposed) staging password: ")
    if not bcrypt.checkpw(old.encode(), stored.encode()):
        sys.exit("1) Does not match the stored staging hash. Nothing changed. "
                 "(If it is unknown, use the staging reset path instead.)")
    code, pre_token = login(email, old)
    if code != "200" or not pre_token or me(pre_token) != "200":
        sys.exit("1) Could not open the pre-rotation session (HTTP %s). Nothing changed." % code)
    print("1) Current password verified; pre-rotation session open")

    new = getpass.getpass("New staging password (12-72 bytes, unique to staging): ")
    if new != getpass.getpass("Repeat: "):
        sys.exit("2) Passwords differ. Nothing changed.")
    if not 12 <= len(new.encode()) <= 72 or new == old or new.lower() == email.lower():
        sys.exit("2) New password must be 12-72 bytes and differ from the old one and the email. Nothing changed.")
    new_hash = "$2a$" + bcrypt.hashpw(new.encode(), bcrypt.gensalt(12)).decode()[4:]
    out = query(rotation_sql(admin_id, stored, new_hash, version))
    if ("rotated|%d" % (version + 1)) not in out:
        sys.exit("2) Rotation not confirmed; the transaction was refused or rolled back. Nothing changed.")
    print("2) Password hash replaced; session_version %d -> %d (all existing sessions revoked)" % (version, version + 1))

    results = []
    results.append(("pre-rotation session refused", me(pre_token), "401"))
    del pre_token
    results.append(("old password refused", login(email, old)[0], "401"))
    del old
    code, new_token = login(email, new)
    del new
    results.append(("new password accepted", code, "200"))
    results.append(("new session /admin/me", me(new_token) if new_token else "?", "200"))
    del new_token
    ok = True
    for name, got, want in results:
        ok &= got == want
        print("3) %-30s HTTP %s  %s" % (name, got, "PASS" if got == want else "FAIL (expected %s)" % want))

    counts = query("SELECT (SELECT count(*) FROM public.api_keys WHERE is_active AND created_at >= DATE '%s')"
                   "||'|'||(SELECT count(*) FROM public.admins WHERE created_at >= DATE '%s');" % (a.since, a.since))
    keys, admins = (counts.split("|") + ["?", "?"])[:2]
    print("4) Survive rotation, created since %s: active API keys %s, admin accounts %s "
          "(review in the staging dashboard; revoke anything you did not create)" % (a.since, keys, admins))
    print("RESULT:", "PASS" if ok else "FAIL")
    sys.exit(0 if ok else 1)


if __name__ == "__main__":
    main()
