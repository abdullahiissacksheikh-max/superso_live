"""Render the per-instance drop-ins for superso-functions-observer@.service.
Usage: python3 -I render_observer.py SPEC.json OUTDIR
SPEC: {"stage": "stg", "target": "superso-functions-<x>.target",
       "instances": {"physical": {...}, "policy": {...}}} with, per role:
  user, group, config (abs path), config_sha256, spool, records, authority_profile_dir
  (hidden from the observer: the authority profile holds its signing seed, U1),
  and for policy ONLY: tickets.
Only the policy instance may write a tickets directory (K2); physical has none.
No path may equal or lie inside another, across both instances, nor inside the
config directory (U3). The template is rendered with the approved activation
target (U2), so nothing starts at boot without an approved activation."""
import json, re, sys
from pathlib import Path

ABS = re.compile(r"^/[A-Za-z0-9._/-]+$")
NAME = re.compile(r"^[a-z][a-z0-9-]{1,31}$")
HEX = re.compile(r"^[0-9a-f]{64}$")

def require(ok, msg):
    if not ok:
        raise SystemExit("refused: " + msg)

def render(spec):
    require(set(spec) == {"stage", "target", "instances"} and spec["stage"] in ("dev", "stg", "prod"), "spec")
    require(re.fullmatch(r"superso-functions-[a-z0-9-]+[.]target", spec["target"]) is not None, "target")
    inst = spec["instances"]
    require(set(inst) == {"physical", "policy"}, "instances")
    out, seen = {}, set()
    for role, v in sorted(inst.items()):
        want = {"user", "group", "config", "config_sha256", "spool", "records", "authority_profile_dir"} | ({"tickets"} if role == "policy" else set())
        require(set(v) == want, role + " keys (tickets only for policy)")
        require(NAME.match(v["user"]) and NAME.match(v["group"]) and HEX.match(v["config_sha256"]), role + " names")
        dirs = [v["spool"], v["records"]] + ([v["tickets"]] if role == "policy" else [])
        for d in dirs + [v["config"], v["authority_profile_dir"]]:
            require(ABS.match(d) and ".." not in d and d.rstrip("/") == d and "//" not in d, role + " path " + d)
        config_dir = str(Path(v["config"]).parent)
        for d in dirs:
            for other in list(seen) + [config_dir, v["authority_profile_dir"]]:
                require(not nested(d, other), "nested or shared path " + d + " / " + other)
            seen.add(d)
        name = "superso-functions-observer@%s-%s.service.d/20-instance.conf" % (spec["stage"], role)
        out[name] = ("[Service]\nUser=%s\nGroup=%s\nExecStart=/usr/libexec/superso/functions-observer run %s %s\nReadWritePaths=%s\nInaccessiblePaths=%s\n"
                     % (v["user"], v["group"], v["config"], v["config_sha256"], " ".join(dirs), v["authority_profile_dir"])).encode()
    template = (Path(__file__).with_name("superso-functions-observer@.service.in")).read_text()
    require(template.count("@EXPLICIT_OPERATOR_APPROVED_ACTIVATION_TARGET@") == 1 and "multi-user.target" not in template, "template target")
    out["superso-functions-observer@.service"] = template.replace("@EXPLICIT_OPERATOR_APPROVED_ACTIVATION_TARGET@", spec["target"]).encode()
    return out


def nested(a, b):
    """True if a equals b or one lies inside the other."""
    pa, pb = Path(a), Path(b)
    return pa == pb or pb in pa.parents or pa in pb.parents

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
