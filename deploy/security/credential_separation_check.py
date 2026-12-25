#!/usr/bin/env python3
"""Read-only production vs staging credential separation check (ENG-050).

Run on the shared VDS as root by the Master:   python3 -I credential_separation_check.py
It reads unit metadata, env files and key files IN MEMORY, compares values inside this process
and prints only verdicts: DIFFERENT / SAME / MISSING / ABSENT / FAIL / OK. It never prints a
value, a hash of a value, a line of a file or an exception message (only its type), never
writes, never restarts anything and never connects to an API. Exit 1 if any check FAILs.

Paths come from code and records (deploy/staging/render.py, Master Runbook §11, ENG-048);
production API = superso-owner.service, staging API = superso-stg-api.service.
Override with --prod-unit / --stg-unit / --pair NAME=PROD_PATH,STG_PATH:KEY.
"""
import argparse
import glob
import hashlib
import hmac
import os
import re
import subprocess
import sys
from urllib.parse import urlsplit

PROD_UNIT, STG_UNIT = "superso-owner.service", "superso-stg-api.service"
PROD_MEDIA_UNIT, STG_MEDIA_UNIT = "superso-media-worker.service", "superso-stg-media.service"
FAILS = []


def say(verdict, name, note=""):
    if verdict == "FAIL" or verdict == "SAME":
        FAILS.append(name)
    print("%-6s %-46s %s" % (verdict, name, note))


def sh(argv):
    try:
        return subprocess.run(argv, capture_output=True, timeout=30).stdout.decode()
    except Exception:
        return ""


def unit_prop(unit, prop):
    return sh(["systemctl", "show", "-p", prop, "--value", unit]).strip()


def env_files(unit):
    """EnvironmentFiles= paths (systemd prints 'path (ignore_errors=..)')."""
    return [l.split(" (")[0].lstrip("-") for l in unit_prop(unit, "EnvironmentFiles").splitlines() if l.strip()]


def parse_env(paths):
    env = {}
    for p in paths:
        try:
            with open(p, "rb") as f:
                for raw in f.read().decode("utf-8", "replace").splitlines():
                    line = raw.strip()
                    if not line or line.startswith("#"):
                        continue
                    if line.startswith("export "):
                        line = line[7:]
                    k, sep, v = line.partition("=")
                    if not sep or not re.match(r"^[A-Za-z_][A-Za-z0-9_]*$", k.strip()):
                        continue
                    v = v.strip()
                    if len(v) >= 2 and v[0] == v[-1] and v[0] in "\"'":
                        v = v[1:-1]
                    env[k.strip()] = v
        except Exception:
            pass
    return env


def unit_env(unit):
    return parse_env(env_files(unit))


def eq(a, b):
    return hmac.compare_digest(hashlib.sha256(a.encode()).digest(), hashlib.sha256(b.encode()).digest())


def compare(name, a, b, required=True):
    if not a and not b:
        say("MISSING" if required else "ABSENT", name, "neither stage has a value")
        if required:
            FAILS.append(name)
    elif not a or not b:
        say("MISSING" if required else "ABSENT", name, "only %s has a value" % ("staging" if b else "production"))
        if required and not a:
            FAILS.append(name)
    else:
        say("SAME" if eq(a, b) else "DIFFERENT", name)


def db_password(url):
    try:
        return urlsplit(url).password or ""
    except Exception:
        return ""


def dsn_of(env):
    for k in ("MIGRATION_DATABASE_URL", "DATABASE_URL", "INDEX_DATABASE_URL"):
        if env.get(k):
            return env[k]
    return next((v for v in env.values() if v.startswith(("postgres://", "postgresql://"))), "")


def file_digest(path):
    try:
        with open(path, "rb") as f:
            return hashlib.sha256(f.read()).hexdigest()
    except Exception:
        return ""


def tree_digests(roots):
    out = {}
    for root in roots:
        for p in glob.glob(root):
            if os.path.isfile(p) and not os.path.islink(p):
                d = file_digest(p)
                if d:
                    out.setdefault(d, []).append(p)
            elif os.path.isdir(p):
                for dp, _, fs in os.walk(p):
                    for fn in fs:
                        full = os.path.join(dp, fn)
                        if os.path.isfile(full) and not os.path.islink(full) and os.path.getsize(full) <= 1 << 20:
                            d = file_digest(full)
                            if d:
                                out.setdefault(d, []).append(full)
    return out


def cross_duplicates(name, prod_roots, stg_roots):
    """Any byte-identical file shared between the stage trees is reported by PATH only."""
    p, s = tree_digests(prod_roots), tree_digests(stg_roots)
    if not p or not s:
        say("ABSENT", name, "production tree %s, staging tree %s" % ("present" if p else "absent", "present" if s else "absent"))
        return
    shared = sorted(set(p) & set(s))
    if not shared:
        say("DIFFERENT", name, "%d prod files, %d staging files, 0 identical" % (sum(map(len, p.values())), sum(map(len, s.values()))))
        return
    say("SAME", name, "%d identical file(s) across stages (review; public files may be legitimate):" % len(shared))
    for d in shared:
        print("         prod %s == staging %s" % (", ".join(p[d]), ", ".join(s[d])))


def psql(sql, db="postgres"):
    return sh(["runuser", "-u", "postgres", "--", "psql", "-XAtq", "-d", db, "-c", sql]).strip()


def readable_by(user, path):
    if not user or not os.path.exists(path):
        return None
    return subprocess.run(["runuser", "-u", user, "--", "test", "-r", path], capture_output=True).returncode == 0


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--prod-unit", default=PROD_UNIT)
    ap.add_argument("--stg-unit", default=STG_UNIT)
    ap.add_argument("--pair", action="append", default=[], help="NAME=PROD_FILE,STG_FILE[:ENVKEY]  extra comparison")
    a = ap.parse_args()
    if os.geteuid() != 0:
        sys.exit("run as root (read-only)")

    print("== 1. Service identity and env-file wiring")
    pf, sf = env_files(a.prod_unit), env_files(a.stg_unit)
    pu, su = unit_prop(a.prod_unit, "User") or "root", unit_prop(a.stg_unit, "User") or "root"
    say("OK" if pf else "FAIL", "production unit has EnvironmentFiles", a.prod_unit)
    say("OK" if sf else "FAIL", "staging unit has EnvironmentFiles", a.stg_unit)
    say("OK" if pu != su else "FAIL", "distinct service users", "%s vs %s" % (pu, su))
    say("FAIL" if any("staging" in p or "/stg" in p for p in pf) else "OK", "production reads no staging env path")
    say("FAIL" if set(pf) & set(sf) else "OK", "no env file shared by both units")
    for p in sf:
        r = readable_by(pu, p)
        if r is not None:
            say("FAIL" if r else "OK", "prod user cannot read staging env", p)
    for p in pf:
        r = readable_by(su, p)
        if r is not None:
            say("FAIL" if r else "OK", "staging user cannot read prod env", p)

    print("== 2. API secrets (values compared in memory)")
    pe, se = parse_env(pf), parse_env(sf)
    compare("JWT_SECRET (tokens + provider-credential key)", pe.get("JWT_SECRET", ""), se.get("JWT_SECRET", ""))
    compare("API_KEY_ENCRYPTION_KEY", pe.get("API_KEY_ENCRYPTION_KEY", ""), se.get("API_KEY_ENCRYPTION_KEY", ""), required=False)
    compare("SUPER_ADMIN_SETUP_SHA256", pe.get("SUPER_ADMIN_SETUP_SHA256", ""), se.get("SUPER_ADMIN_SETUP_SHA256", ""), required=False)
    for k in sorted(set(pe) & set(se)):
        if re.search(r"(SECRET|PASSWORD|TOKEN|PRIVATE|_KEY$)", k) and k not in ("JWT_SECRET", "API_KEY_ENCRYPTION_KEY"):
            compare(k, pe[k], se[k], required=False)

    print("== 3. Database credentials and roles")
    compare("API DATABASE_URL password", db_password(pe.get("DATABASE_URL", "")), db_password(se.get("DATABASE_URL", "")))
    try:
        pr, sr = urlsplit(pe.get("DATABASE_URL", "")), urlsplit(se.get("DATABASE_URL", ""))
        say("OK" if (pr.username, pr.path) == ("superso_live", "/superso_production") else "FAIL", "prod API role/db = superso_live/superso_production")
        say("OK" if pr.username != sr.username and pr.path != sr.path else "FAIL", "staging API role and db differ from prod")
    except Exception as e:
        say("FAIL", "DATABASE_URL parse", type(e).__name__)
    me, ste = unit_env(PROD_MEDIA_UNIT), unit_env(STG_MEDIA_UNIT)
    compare("Media DATABASE_URL password", db_password(me.get("DATABASE_URL", "")), db_password(ste.get("DATABASE_URL", "")), required=False)
    for stg_file in ("/etc/superso/db/staging.migration", "/etc/superso/db/staging.index"):
        sp = db_password(dsn_of(parse_env([stg_file])))
        say("ABSENT" if not sp else ("SAME" if eq(sp, db_password(pe.get("DATABASE_URL", ""))) else "DIFFERENT"),
            "%s password vs prod API" % os.path.basename(stg_file))
    for role in ("superso_stage_local", "superso_staging_ddl", "superso_stage_media", "superso_stage_index"):
        got = psql("SELECT CASE WHEN NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname='%s') THEN 'none' ELSE "
                   "has_database_privilege('%s','superso_production','CONNECT')::text||'|'||"
                   "pg_has_role('%s','superso_live','MEMBER')::text END" % (role, role, role))
        if got == "none":
            say("ABSENT", "role %s" % role)
        else:
            say("OK" if got == "false|false" else "FAIL", "%s: no CONNECT/membership on prod" % role, got.replace("|", " / "))
    for role in ("superso_live", "superso_production_ddl", "superso_production_media"):
        got = psql("SELECT CASE WHEN NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname='%s') THEN 'none' ELSE "
                   "has_database_privilege('%s','superso_staging','CONNECT')::text END" % (role, role))
        say("ABSENT" if got == "none" else ("OK" if got == "false" else "FAIL"), "%s: no CONNECT on staging" % role)
    # Dashboard JWTs are not stage-bound (aud superso:dashboard; key = HKDF(JWT_SECRET)): a shared
    # secret plus a shared admin UUID would make a staging session valid on production.
    pa = set(psql("SELECT id FROM public.admins", "superso_production").split())
    sa = set(psql("SELECT id FROM public.admins", "superso_staging").split())
    say("ABSENT" if not (pa and sa) else ("WARN" if pa & sa else "OK"), "admin UUIDs disjoint across stage DBs",
        "%d shared" % len(pa & sa) if pa and sa else "")
    hba = psql("SELECT count(*) FROM pg_hba_file_rules WHERE 'all' = ANY(database) AND type <> 'local' AND auth_method NOT IN ('reject')")
    say("OK" if hba == "0" else "WARN", "pg_hba has no host rule for database 'all'", "rules=%s" % (hba or "?"))

    print("== 4. Functions native profiles, authority/observer and listener material")
    cross_duplicates("native profiles", ["/etc/superso/production/functions"], ["/etc/superso/staging/functions"])
    cross_duplicates("/etc/superso-functions/<stage>", ["/etc/superso-functions/production"], ["/etc/superso-functions/staging"])
    cross_duplicates("stage config trees (keys, tls, pins)", ["/etc/superso/production"], ["/etc/superso/staging"])
    cross_duplicates("authority/observer state", ["/var/lib/superso-functions-authority-production*", "/var/lib/sfn-prd-*"],
                     ["/var/lib/superso-functions-authority-staging*", "/var/lib/sfn-stg-*"])
    cross_duplicates("staging edge TLS vs prod LE keys", ["/etc/letsencrypt/live/*/privkey.pem"], ["/etc/superso/staging/tls"])

    print("== 5. Alarm keys")
    alarm = sorted(glob.glob("/etc/superso/alarm/*"))
    if not alarm:
        say("ABSENT", "alarm keys", "/etc/superso/alarm empty or missing")
    elif len(alarm) == 1:
        say("WARN", "alarm key shared by both stages", "one file; production needs its own sending key or explicit owner acceptance")
    else:
        cross_duplicates("alarm keys", [p for p in alarm if "prod" in p or "prd" in p], [p for p in alarm if "stg" in p or "staging" in p])

    print("== 6. Garage (storage) keys")
    pk, sk = "/etc/garage/keys/superso-prod.txt", "/etc/garage/keys/superso-stg.txt"
    pd, sd = file_digest(pk), file_digest(sk)
    say("MISSING" if not (pd and sd) else ("SAME" if pd == sd else "DIFFERENT"), "garage key files prod vs stg")

    def key_ids(path):
        try:
            return set(re.findall(r"\bGK[0-9a-f]{24}\b", open(path).read()))
        except Exception:
            return set()
    pids, sids = key_ids(pk), key_ids(sk)
    if pids and sids:
        say("FAIL" if pids & sids else "OK", "garage key ids disjoint")
        prod_bucket, stg_bucket = sh(["garage", "bucket", "info", "superso-prod"]), sh(["garage", "bucket", "info", "superso-stg"])
        if prod_bucket and stg_bucket:
            say("FAIL" if any(i in prod_bucket for i in sids) else "OK", "staging key has no grant on superso-prod")
            say("FAIL" if any(i in stg_bucket for i in pids) else "OK", "prod key has no grant on superso-stg")
        else:
            say("ABSENT", "garage bucket info", "garage CLI unavailable to root")
    else:
        say("ABSENT", "garage key ids", "key id not parseable; rely on file comparison")

    for spec in a.pair:
        try:
            n, rest = spec.split("=", 1)
            files, _, key = rest.partition(":")
            p, s = files.split(",", 1)
            if key:
                compare(n, parse_env([p]).get(key, ""), parse_env([s]).get(key, ""))
            else:
                d1, d2 = file_digest(p), file_digest(s)
                say("MISSING" if not (d1 and d2) else ("SAME" if d1 == d2 else "DIFFERENT"), n)
        except Exception as e:
            say("FAIL", "pair %s" % spec.split("=")[0], type(e).__name__)

    print("== RESULT: %s" % ("FAIL (%d): %s" % (len(FAILS), ", ".join(FAILS)) if FAILS else "PASS"))
    sys.exit(1 if FAILS else 0)


if __name__ == "__main__":
    main()
