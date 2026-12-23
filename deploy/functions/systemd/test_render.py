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
    def test_launcher_descriptor_limit(self):
        with tempfile.TemporaryDirectory() as d:
            path = Path(d)
            for role in module["ROLES"]:
                (path / ("functions-" + role)).write_bytes(role.encode())
            spec = fixture(path)
            for limit in ("255", "256", "512"):
                spec["launcher"]["values"]["QUALIFIED_ROLE_FD_LIMIT"] = limit
                raw = json.dumps(spec).encode()
                if limit == "255":
                    with self.assertRaises(ValueError):
                        render(raw, sha(raw), path)
                else:
                    units = render(raw, sha(raw), path)
                    self.assertIn(f"LimitNOFILE={limit}\n", units["superso-functions-launcher@.service"].decode())
                    lines = units["superso-functions-launcher@.service"].decode().splitlines()
                    for item in ("Slice=system.slice", "Delegate=cpu memory io pids", "DelegateSubgroup=manager",
                                 "PrivateMounts=yes", "MountFlags=private", "MemorySwapMax=0", "DevicePolicy=closed"):
                        self.assertIn(item, lines)
                    self.assertEqual([v for v in lines if v.startswith("DeviceAllow=")],
                                     ["DeviceAllow=/dev/net/tun m", "DeviceAllow=/dev/kvm rwm"])
                    self.assertFalse(any("/sys/fs/cgroup" in line for line in lines))

    def test_local_control_only(self):
        with tempfile.TemporaryDirectory() as d:
            path = Path(d)
            for role in module["ROLES"]:
                (path / ("functions-" + role)).write_bytes(role.encode())
            spec = fixture(path)
            for addr in ("127.0.0.1/32", "::1/128", "127.0.0.0/8", "::/0",
                         "127.0.0.2/32", "::ffff:127.0.0.1/128", "169.254.1.1/32"):
                for role in ("worker", "gateway"):
                    spec[role]["values"]["PRIVATE_CONTROL_CIDR"] = addr
                raw = json.dumps(spec).encode()
                if addr not in ("127.0.0.1/32", "::1/128"):
                    with self.assertRaises(ValueError):
                        render(raw, sha(raw), path)
                    continue
                units = render(raw, sha(raw), path)
                for name in ("worker@", "artifact-gateway"):
                    body = units[f"superso-functions-{name}.service"].decode().splitlines()
                    self.assertIn("IPAddressDeny=any", body)
                    self.assertEqual([l for l in body if l.startswith("IPAddressAllow=")],
                                     ["IPAddressAllow=localhost", "IPAddressAllow=" + addr])

    def test_stage_identity_binding(self):
        check = runpy.run_path(str(here / "check_stage_roles.py"))["verify"]
        with tempfile.TemporaryDirectory() as d:
            path = Path(d)
            for k in module["ROLES"]:
                (path / ("functions-" + k)).write_bytes(k.encode())
            spec = fixture(path)
            spec["worker"]["values"]["ROLE_UNIX_GROUP"] = "973"
            spec["gateway"]["values"].update(GATEWAY_UNIX_USER="973", ROLE_UNIX_GROUP="964")
            for i, (role, field, value) in enumerate([
                ("worker", "ROLE_UNIX_GROUP", "973"), ("worker", "ROLE_UNIX_GROUP", "972"),
                ("gateway", "ROLE_UNIX_GROUP", "971"), ("gateway", "GATEWAY_UNIX_USER", "972")]):
                current = json.loads(json.dumps(spec))
                current[role]["values"][field] = value
                raw = json.dumps(current).encode()
                target = path / str(i)
                for name, data in render(raw, sha(raw), path).items():
                    file = target / name
                    file.parent.mkdir(parents=True, exist_ok=True)
                    file.write_bytes(data)
                if i == 0:
                    check(raw, sha(raw), path, target)
                    (target / "superso-functions-authority@stg-policy.service.d").mkdir()
                with self.assertRaises(ValueError):
                    check(raw, sha(raw), path, target)

    def test_render(self):
        with tempfile.TemporaryDirectory() as d:
            path = Path(d)
            for k in module["ROLES"]:
                (path / ("functions-" + k)).write_bytes(k.encode())
            spec = fixture(path)
            raw = json.dumps(spec).encode()
            files = render(raw, sha(raw), path)
            self.assertEqual(len(files), 7)
            reader = "superso-functions-authority@stg-physical.service.d/20-observer.conf"
            self.assertEqual(files[reader], b"[Service]\nSupplementaryGroups=sfn-stg-observers\n")
            self.assertEqual([name for name, data in files.items() if b"sfn-stg-observers" in data], [reader])
            authority = "superso-functions-authority@.service"
            self.assertIn(b"Before=superso-stg-api.service\n", files[authority])
            self.assertNotIn(b"Before=superso-api.service\n", files[authority])
            development = fixture(path)
            for role in ("worker", "gateway", "authority"):
                development[role]["values"]["DEPLOYMENT_STAGE"] = "development"
            encoded = json.dumps(development).encode()
            self.assertEqual(set(render(encoded, sha(encoded), path)), set(files) - {reader})
            self.assertIn(b"Before=superso-api.service\n", render(encoded, sha(encoded), path)[authority])
            self.assertIn(b" -/var/lib/superso-functions/observations/11111111-2222-4333-8444-555555555555", files["superso-functions-launcher@.service"])
            for invalid in ("/var/lib/superso-functions", "/srv/unsafe", "/var/lib/superso-functions/observations/00000000-0000-0000-0000-000000000000"):
                changed = fixture(path)
                changed["launcher"]["values"]["OBSERVATION_ROOT"] = invalid
                bad = json.dumps(changed).encode()
                with self.assertRaises(ValueError):
                    render(bad, sha(bad), path)
            self.assertIn(b"tick staging ", files[module["MAINTENANCE"][0]])
            production = fixture(path)
            for role in ("worker", "gateway", "authority"):
                production[role]["values"]["DEPLOYMENT_STAGE"] = "production"
            encoded = json.dumps(production).encode()
            units = render(encoded, sha(encoded), path)
            observer = "superso-functions-authority@prod-physical.service.d/20-observer.conf"
            self.assertEqual(units[observer], b"[Service]\nSupplementaryGroups=sfn-prod-observers\n")
            self.assertIn(b"Before=superso-owner.service\n", units[authority])
            self.assertIn(b"tick production ", units[module["MAINTENANCE"][0]])
            # The launcher is denied every stage's credentials, staging included.
            leaks = [line for data in units.values() for line in data.decode().splitlines()
                     if ("stg" in line.replace("postgresql", "") or "staging" in line) and not line.startswith("InaccessiblePaths=")]
            self.assertEqual(leaks, [])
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
