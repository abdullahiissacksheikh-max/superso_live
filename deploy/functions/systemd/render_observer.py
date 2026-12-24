"""Render the per-instance drop-ins for superso-functions-observer@.service.
Usage: python3 -I render_observer.py SPEC.json OUTDIR
SPEC: {"stage": "stg", "instances": {"physical": {...}, "policy": {...}}} with, per role:
  user, group, config (abs path), config_sha256, spool, records, and for policy ONLY: tickets.
Only the policy instance may write a tickets directory (K2); physical has none."""
import json, re, sys
from pathlib import Path

ABS = re.compile(r"^/[A-Za-z0-9._/-]+$")
NAME = re.compile(r"^[a-z][a-z0-9-]{1,31}$")
HEX = re.compile(r"^[0-9a-f]{64}$")

def require(ok, msg):
    if not ok:
        raise SystemExit("refused: " + msg)

def render(spec):
    require(set(spec) == {"stage", "instances"} and spec["stage"] in ("dev", "stg", "prod"), "spec")
    inst = spec["instances"]
    require(set(inst) == {"physical", "policy"}, "instances")
    out, seen = {}, set()
    for role, v in sorted(inst.items()):
        want = {"user", "group", "config", "config_sha256", "spool", "records"} | ({"tickets"} if role == "policy" else set())
        require(set(v) == want, role + " keys (tickets only for policy)")
        require(NAME.match(v["user"]) and NAME.match(v["group"]) and HEX.match(v["config_sha256"]), role + " names")
        dirs = [v["spool"], v["records"]] + ([v["tickets"]] if role == "policy" else [])
        for d in dirs + [v["config"]]:
            require(ABS.match(d) and ".." not in d and d.rstrip("/") == d, role + " path " + d)
        for d in dirs:
            require(d not in seen, "shared path " + d)
            seen.add(d)
        name = "superso-functions-observer@%s-%s.service.d/20-instance.conf" % (spec["stage"], role)
        out[name] = ("[Service]\nUser=%s\nGroup=%s\nExecStart=/usr/libexec/superso/functions-observer run %s %s\nReadWritePaths=%s\n"
                     % (v["user"], v["group"], v["config"], v["config_sha256"], " ".join(dirs))).encode()
    return out

if __name__ == "__main__":
    _, spec, outdir = sys.argv
    files = render(json.loads(Path(spec).read_bytes()))
    target = Path(outdir)
    target.mkdir(mode=0o700)
    for n, b in files.items():
        (target / n).parent.mkdir(mode=0o700, exist_ok=True)
        with (target / n).open("xb") as f:
            f.write(b)
    print("rendered", len(files), "observer drop-ins")
