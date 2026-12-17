"""Synthetic render inputs, deliberately insufficient to run Jailer."""
import json
from pathlib import Path
import runpy
import tempfile
import unittest

here = Path(__file__).resolve().parent
module = runpy.run_path(str(here / "render.py"))
sha, render = module["sha"], module["render"]


def fixture(directory):
    values = dict(OBSERVATION_ROOT="/var/lib/superso-functions/observations/11111111-2222-4333-8444-555555555555", DEPLOYMENT_STAGE="staging", REVIEWED_ACTIVATION_RUNBOOK_PATH="usr/share/doc/superso/functions/ACTIVATION_RUNBOOK.md",
                  EXPLICIT_OPERATOR_APPROVED_ACTIVATION_TARGET="superso-functions-sample.target", PRIVATE_CONTROL_CIDR="10.1.2.3/32",
                  MEASURED_ROLE_MEMORY_MAX="128M", MEASURED_ROLE_CPU_QUOTA_PERCENT="100%", QUALIFIED_ROLE_FD_LIMIT="512",
                  QUALIFIED_ROLE_HOST_TASK_LIMIT="32", GATEWAY_UNIX_USER="2001", PINNED_ASSET_ROOT="/srv/assets",
                  PRIVATE_EXECUTABLE_TMPFS_ROOT="/run/jobs", PRIVATE_DATA_ROOT="/srv/data", REVOCATION_JOURNAL_ROOT="/srv/journal",
                  QUALIFIED_JAILER_ONLY_CAPABILITIES="CAP_CHOWN", QUALIFIED_JAILER_ONLY_SYSCALLS="read write")
    spec = {}
    for role, suffix in module["ROLES"].items():
        values["ROLE_UNIX_GROUP"] = "2001" if role == "gateway" else "2002"
        src = (here / f"superso-functions-{suffix}.service.in").read_bytes()
        binary = directory / ("functions-" + role)
        spec[role] = dict(template=sha(src), binary=sha(binary.read_bytes()),
                          values={k: values[k] for k in module["TOKEN"].findall(src.decode())})
    spec["gateway"]["maintenance"] = {n:sha((here/(n+".in")).read_bytes()) for n in module["MAINTENANCE"]}
    return spec


class Render(unittest.TestCase):
    def test_render(self):
        with tempfile.TemporaryDirectory() as d:
            path = Path(d)
            for k in module["ROLES"]:
                (path / ("functions-" + k)).write_bytes(k.encode())
            spec = fixture(path)
            raw = json.dumps(spec).encode()
            files = render(raw, sha(raw), path)
            self.assertEqual(len(files), 6)
            authority = "superso-functions-authority@.service"
            self.assertIn(b"Before=superso-stg-api.service\n", files[authority])
            self.assertNotIn(b"Before=superso-api.service\n", files[authority])
            development = fixture(path)
            for role in ("worker", "gateway", "authority"):
                development[role]["values"]["DEPLOYMENT_STAGE"] = "development"
            encoded = json.dumps(development).encode()
            self.assertIn(b"Before=superso-api.service\n", render(encoded, sha(encoded), path)[authority])
            self.assertIn(b" -/var/lib/superso-functions/observations/11111111-2222-4333-8444-555555555555", files["superso-functions-launcher@.service"])
            for invalid in ("/var/lib/superso-functions", "/srv/unsafe", "/var/lib/superso-functions/observations/00000000-0000-0000-0000-000000000000"):
                changed = fixture(path)
                changed["launcher"]["values"]["OBSERVATION_ROOT"] = invalid
                bad = json.dumps(changed).encode()
                with self.assertRaises(ValueError):
                    render(bad, sha(bad), path)
            self.assertIn(b"tick staging ", files[module["MAINTENANCE"][0]])
            for name in module["MAINTENANCE"]:
                changed = fixture(path)
                changed["gateway"]["maintenance"][name] = "0"*64
                raw_bad = json.dumps(changed).encode()
                with self.assertRaises(ValueError):
                    render(raw_bad, sha(raw_bad), path)
            self.assertIn(b"PrivateDevices=yes", files["superso-functions-worker@.service"])
            self.assertIn(b"User=root", files["superso-functions-launcher@.service"])
            with self.assertRaises(ValueError):
                render(raw, "0"*64, path)
            for role, name, val in [
                ("authority","DEPLOYMENT_STAGE","development"), ("gateway","DEPLOYMENT_STAGE","production"), ("gateway","PRIVATE_CONTROL_CIDR","0.0.0.0/0"),
                ("gateway","PRIVATE_DATA_ROOT","/run/superso-functions-approval-development"),
                ("gateway","REVOCATION_JOURNAL_ROOT","/var/lib/superso-functions-maintenance-staging/tmp"),
                ("gateway","GATEWAY_UNIX_USER","0"), ("gateway","REVOCATION_JOURNAL_ROOT","/srv/data/nested"),
                ("worker","ROLE_UNIX_GROUP","2001"), ("worker","ROLE_UNIX_GROUP","1000\nUser=root"),
                ("launcher","QUALIFIED_JAILER_ONLY_SYSCALLS","@system-service"),
                ("launcher","PINNED_ASSET_ROOT","/srv/../etc"), ("worker","EXTRA","anything")]:
                obj = fixture(path)
                obj[role]["values"][name] = val
                bad = json.dumps(obj).encode()
                with self.subTest(name=name), self.assertRaises(ValueError):
                    render(bad, sha(bad), path)
            (path / "functions-worker").write_bytes(b"changed")
            with self.assertRaises(ValueError):
                render(raw, sha(raw), path)


if __name__ == "__main__":
    unittest.main()
