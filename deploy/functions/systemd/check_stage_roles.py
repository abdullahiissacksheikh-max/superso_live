"""Check the reviewed vmi3850216 staging identity map without starting a unit."""
import grp
import json
import os
from pathlib import Path
import pwd
import runpy
import sys

renderer = runpy.run_path(str(Path(__file__).with_name("render.py")))
require = renderer["require"]
identities = {
    "sfn-stg-build": (979, 970), "sfn-stg-readiness": (978, 969),
    "sfn-stg-execution": (977, 968), "sfn-stg-jail-build": (976, 967),
    "sfn-stg-jail-readiness": (975, 966), "sfn-stg-jail-execution": (974, 965),
    "sfn-stg-gateway": (973, 964), "superso-authority-stg-physical": (972, 963),
    "superso-authority-stg-policy": (971, 962),
}
groups = {"superso-authority-client": 971, "sfn-stg-observers": 972, "sfn-stg-workers": 973}


def host():
    for name, (uid, gid) in identities.items():
        row = pwd.getpwnam(name)
        require((row.pw_uid, row.pw_gid) == (uid, gid) and pwd.getpwuid(uid).pw_name == name)
        require(row.pw_shell in ("/sbin/nologin", "/usr/sbin/nologin") and row.pw_dir == "/nonexistent")
        require(set(os.getgrouplist(name, gid)) == {gid})
    for name, gid in groups.items():
        row = grp.getgrnam(name)
        require(row.gr_gid == gid and not row.gr_mem and grp.getgrgid(gid).gr_name == name)
    require(not any(row.pw_gid in groups.values() for row in pwd.getpwall()))


def verify(raw, pin, binaries, units):
    expected = renderer["render"](raw, pin, binaries)
    spec = json.loads(raw)
    require(spec["authority"]["values"]["DEPLOYMENT_STAGE"] == "staging")
    require(spec["worker"]["values"]["ROLE_UNIX_GROUP"] == "973")
    gateway = spec["gateway"]["values"]
    require((gateway["GATEWAY_UNIX_USER"], gateway["ROLE_UNIX_GROUP"]) == ("973", "964"))
    require(units.is_dir() and not units.is_symlink())
    require({p.relative_to(units).as_posix() for p in units.rglob("*")} ==
            set(expected) | {"superso-functions-authority@stg-physical.service.d"})
    require(all(not p.is_symlink() for p in units.rglob("*")))
    for name, data in expected.items():
        file = units / name
        require(file.is_file() and file.stat().st_size == len(data) and file.read_bytes() == data)
    for role in ("stg-physical", "stg-policy"):
        name = "superso-functions-authority@.service"
        body = expected[name].decode().replace("%i", role)
        require("User=superso-authority-" + role in body.splitlines())
        require("Group=superso-authority-client" in body.splitlines())
        require("SupplementaryGroups=" not in body)
        drop = name.replace("@.", "@" + role + ".") + ".d/20-observer.conf"
        require(expected.get(drop) == (b"[Service]\nSupplementaryGroups=sfn-stg-observers\n"
                                      if role == "stg-physical" else None))


if __name__ == "__main__":
    try:
        _, config, digest, directory, destination = sys.argv
        host()
        with open(config, "rb") as f:
            verify(f.read(65537), digest, Path(directory), Path(destination))
        print("Staging identities and rendered review files matched. Activation not authorized.")
    except (OSError, KeyError, ValueError, TypeError, RecursionError):
        sys.exit("Staging identity or render mismatch")
