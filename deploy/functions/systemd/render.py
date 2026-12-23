"""Prepare reviewed unit text in a new directory only. No service actions."""
import hashlib
import ipaddress
import json
from pathlib import Path
import re
import sys

ROLES = {"worker": "worker@", "launcher": "launcher@", "gateway": "artifact-gateway", "authority": "authority@"}
MAINTENANCE = ("superso-functions-maintenance.service", "superso-functions-maintenance.timer")
TOKEN = re.compile(r"@([A-Z][A-Z_0-9]+)@")
DIGEST = re.compile("[0-9a-f]{64}")


def require(condition):
    if not condition:
        raise ValueError("unapproved input")


def unique(items):
    d = dict(items)
    require(len(items) == len(d))
    return d


def sha(raw):
    return hashlib.sha256(raw).hexdigest()


def validate(key, value):
    require(isinstance(value, str) and 0 < len(value) <= 4096)
    if key == "PRIVATE_CONTROL_CIDR":
        # No extra private route is required on a single-host deployment.
        if value in ("127.0.0.1/32", "::1/128"):
            return value
        net = ipaddress.ip_network(value)
        ranges = ("10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7")
        require(net.prefixlen == net.max_prefixlen and str(net) == value and
                any(net.version == n.version and net.subnet_of(n) for n in map(ipaddress.ip_network, ranges)))
    elif key == "OBSERVATION_ROOT":
        prefix = "/var/lib/superso-functions/observations/"
        require(re.fullmatch(prefix + "[a-f0-9]{8}-(?:[a-f0-9]{4}-){3}[a-f0-9]{12}", value))
        require(value != prefix + "00000000-0000-0000-0000-000000000000")
    elif key.endswith("_ROOT"):
        require(re.fullmatch(r"/(?:srv|var/lib|run)/[a-zA-Z0-9_-]+(?:/[a-zA-Z0-9_-]+)*", value))
    elif key in ("ROLE_UNIX_GROUP", "GATEWAY_UNIX_USER"):
        require(re.fullmatch("[1-9][0-9]{0,9}", value) and 0 < int(value) < 4294967295)
    else:
        rules = {
            "DEPLOYMENT_STAGE": "development|staging|production",
            "EXPLICIT_OPERATOR_APPROVED_ACTIVATION_TARGET": "superso-functions-[a-z0-9-]+[.]target",
            "REVIEWED_ACTIVATION_RUNBOOK_PATH": "usr/share/doc/superso/functions/ACTIVATION_RUNBOOK[.]md",
            "QUALIFIED_JAILER_ONLY_CAPABILITIES": "CAP_[A-Z0-9_]+( CAP_[A-Z0-9_]+)*",
            "QUALIFIED_JAILER_ONLY_SYSCALLS": "[a-z][a-z_0-9]*( [a-z][a-z_0-9]*)*",
            "QUALIFIED_ROLE_FD_LIMIT": "[1-9][0-9]{0,6}",
            "QUALIFIED_ROLE_HOST_TASK_LIMIT": "[1-9][0-9]{0,6}",
            "MEASURED_ROLE_MEMORY_MAX": "[1-9][0-9]{0,6}M",
            "MEASURED_ROLE_CPU_QUOTA_PERCENT": "[1-9][0-9]{0,4}%",
        }
        require(key in rules and re.fullmatch(rules[key], value))
    return value


def render(raw, pin, binaries):
    require(len(raw) <= 65536 and sha(raw) == pin)
    spec = json.loads(raw, object_pairs_hook=unique)
    require(set(spec) == set(ROLES))
    files = {}
    for role, suffix in ROLES.items():
        entry = spec[role]
        require(set(entry) == {"binary", "template", "values"} | ({"maintenance"} if role == "gateway" else set()))
        name = f"superso-functions-{suffix}.service"
        src = Path(__file__).with_name(name + ".in").read_bytes()
        exe = binaries / ("functions-" + role)
        require(entry["template"] == sha(src) and not exe.is_symlink() and exe.is_file())
        require(DIGEST.fullmatch(entry["binary"]) and sha(exe.read_bytes()) == entry["binary"])
        values = entry["values"]
        require(set(TOKEN.findall(src.decode())) == set(values))
        result = TOKEN.sub(lambda m: validate(m[1], values[m[1]]), src.decode())
        require(not TOKEN.search(result))
        if role == "launcher":
            # The Jailer requests no-file=256. Never rely on CAP_SYS_RESOURCE
            # to raise the hard limit inherited from the launcher service.
            require(int(values["QUALIFIED_ROLE_FD_LIMIT"]) >= 256)
        # Staging and production each run the API under their own unit name.
        api = {"staging": "superso-stg-api", "production": "superso-owner"}
        if role == "authority" and values["DEPLOYMENT_STAGE"] in api:
            previous = "\nBefore=superso-api.service\n"
            require(result.count(previous) == 1)
            result = result.replace(previous, "\nBefore=" + api[values["DEPLOYMENT_STAGE"]] + ".service\n")
        files[name] = result.encode()
    w, l, g, a = (spec[k]["values"] for k in ROLES)
    require(w["DEPLOYMENT_STAGE"] == g["DEPLOYMENT_STAGE"] == a["DEPLOYMENT_STAGE"])
    require(w["ROLE_UNIX_GROUP"] != g["ROLE_UNIX_GROUP"])
    pins = spec["gateway"]["maintenance"]
    require(isinstance(pins, dict) and set(pins) == set(MAINTENANCE))
    for name in MAINTENANCE:
        src = Path(__file__).with_name(name + ".in").read_bytes()
        require(pins[name] == sha(src))
        require(set(TOKEN.findall(src.decode())) <= set(g))
        result = TOKEN.sub(lambda m: validate(m[1], g[m[1]]), src.decode())
        require(not TOKEN.search(result))
        files[name] = result.encode()
    roots = [Path(v) for entry in (w, l, g) for k, v in entry.items() if k.endswith("_ROOT")]
    for stage in ('development','staging','production'):
        roots.extend((Path('/run/superso-functions-approval-'+stage),
                      Path('/var/lib/superso-functions-maintenance-'+stage)))
    for i, root in enumerate(roots):
        for other in roots[:i]:
            require(other != root and other not in root.parents and root not in other.parents)
    short = {"staging": "stg", "production": "prod"}.get(a["DEPLOYMENT_STAGE"])
    if short:
        # Only the physical observer may read launcher records. Never add
        # the reader group to the template shared by both authorities.
        files["superso-functions-authority@" + short + "-physical.service.d/20-observer.conf"] = (
            b"[Service]\nSupplementaryGroups=sfn-" + short.encode() + b"-observers\n")
    return files


if __name__ == "__main__":
    try:
        _, config, digest, directory, destination = sys.argv
        with open(config, "rb") as f:
            output = render(f.read(65537), digest, Path(directory))
        target = Path(destination)
        target.mkdir(mode=0o700)
        for filename, data in output.items():
            dest = target / filename
            if dest.parent != target:
                dest.parent.mkdir(mode=0o700)
            with dest.open("xb") as f:
                f.write(data)
        print("Review copies only. Activation and Linux qualification remain required.")
    except (OSError, ValueError, KeyError, TypeError, RecursionError):
        sys.exit("Rendering refused")
