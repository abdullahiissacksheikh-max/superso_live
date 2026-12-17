"""Restore the frozen 0.8.0 test inputs in a clean local checkout, offline.

From the repository root run
python3 -I work/initiatives/SUPERSO-FUNCTIONS/DUAL_SDK_RESTORE.py /path/to/sdk
Then in backend run
../local/go.sh test -count=1 -run '^TestDualSDKRecovery' ./internal/modules/functions/custody
Requires Python with tarfile data filters and cached npm and Flutter tooling.
If the final Flutter resolution is interrupted, rerun flutter pub get --offline
inside the created flutter-external directory in the frozen report's parent,
then rerun TestDualSDKRecovery. Never overwrite the private fixture.
This recreates installed bindings only. It never synthesizes a pipeline report.
"""
import hashlib
import io
import json
import os
from pathlib import Path
import re
import subprocess
import sys
import tarfile
import tempfile


def require(condition, message):
    if not condition:
        raise SystemExit(message)


def load(directory, filename, expected):
    path = directory / filename
    require(not path.is_symlink() and path.is_file(), "Missing regular candidate")
    data = path.read_bytes()
    require(hashlib.sha256(data).hexdigest() == expected, "Candidate digest mismatch")
    return data


def restore(directory):
    repo = Path(__file__).resolve().parents[3]
    ledger = Path(__file__).with_name("DUAL_SDK_NATIVE_PIPELINE.json")
    record = json.loads(ledger.read_text())
    require(re.fullmatch(r"\.run/functions/external-npm-native-\d+/REPORT\.json",
                         record["report_path"]), "Unexpected fixture location")
    target = (repo / record["report_path"]).parent
    pins = record["package_artifacts"]
    require(pins["candidate_version"] == "0.8.0", "Unexpected version")
    archive = "supersosdk-0.8.0.tgz"
    dart = "superso_flutter_sdk-0.8.0.tar.gz"
    npm_data = load(directory, archive, pins["artifact_sha256"])
    dart_data = load(directory, dart, pins["flutter_artifact_sha256"])
    require(target.resolve() == target and not target.exists(), "Fresh fixture path required")
    os.umask(0o077)
    target.parent.mkdir(parents=True, exist_ok=True)
    env = {k: os.environ[k] for k in ("PATH", "HOME")}
    with tempfile.TemporaryDirectory(dir=target.parent) as scratch:
        work = Path(scratch)
        for name in ("candidate", "external", "flutter-candidate", "flutter-external"):
            (work / name).mkdir()
        package = work / "candidate" / archive
        package.write_bytes(npm_data)
        (work / "external/package.json").write_text(json.dumps({"private": True, "type": "module"}))
        env["npm_config_cache"] = str(work / "npm-cache")
        (work / "superso_flutter_sdk-candidate.tar.gz").write_bytes(dart_data)
        with tarfile.open(fileobj=io.BytesIO(dart_data)) as tar:
            require(all(t.isfile() or t.isdir() for t in tar), "Unexpected archive type")
            tar.extractall(work / "flutter-candidate", filter="data")
        for name in ("user", "global"):
            config = work / (name + ".conf")
            config.touch()
            env["npm_config_" + name + "config"] = str(config)
        subprocess.run(["npm", "install", "--offline", "--ignore-scripts", "--no-audit",
                        "--no-fund", "--no-package-lock", str(package)],
                       cwd=work / "external", env=env, check=True)
        # Flutter writes an absolute root URI. Resolve after placing the final directory.
        (work / "flutter-external/pubspec.yaml").write_text("""name: isolated_restore
publish_to: none
environment:
  sdk: '>=3.3.0 <4.0.0'
dependencies:
  flutter:
    sdk: flutter
  superso_flutter_sdk:
    path: ../flutter-candidate
""")
        work.rename(target)
    subprocess.run(["flutter", "pub", "get", "--offline"],
                   cwd=target / "flutter-external", env=env, check=True)
    print("Installed pinned local candidates. Run TestDualSDKRecovery to verify bindings.")


if __name__ == "__main__":
    restore(Path(sys.argv[1]))
