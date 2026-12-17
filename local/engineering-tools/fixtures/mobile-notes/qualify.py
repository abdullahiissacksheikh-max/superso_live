"""Build and test the notes runner for a generic iOS simulator, fully offline."""
import hashlib
import json
import os
import pathlib
import plistlib
import shutil
import subprocess
import tempfile
from urllib.parse import unquote, urlparse

HERE = pathlib.Path(__file__).resolve().parent
ROOT = HERE.parents[3]
CANDIDATE = ROOT / ".run/enforcement-sdk-candidate/dart"
LIBRARY_SHA = "89110a466d94fdb06b49f3b707ae25750a446351ee2c1e30605ba3c015e49eb0"
PUBSPEC_SHA = "48c7f996a04c4915d6b4e056a4db229bc933f69e8a5a8fd69838958e5fb0e391"
NO_NETWORK = "(version 1)(allow default)(deny network*)"
LOCAL_BUILD = NO_NETWORK + '(allow network* (local unix-socket) (remote unix-socket) (local ip "localhost:*") (remote ip "localhost:*"))'


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def tree_hash(root, paths):
    members = {str(p.relative_to(root)): sha(p) for p in paths if p.is_file()}
    data = json.dumps(members, sort_keys=True, separators=(",", ":")).encode()
    return {"files": len(members), "sha256": hashlib.sha256(data).hexdigest()}


def verify_package(package):
    library = tree_hash(package, (package / "lib").rglob("*"))
    if library != {"files": 61, "sha256": LIBRARY_SHA} or sha(package / "pubspec.yaml") != PUBSPEC_SHA:
        raise RuntimeError("Unexpected Dart candidate package")
    return library


def link_existing_dependencies(directory):
    # These are already resolved public dependencies of the SDK's Flutter tests.
    # Link only the hosted package roots already present in its package config.
    config = ROOT / "superso_flutter_sdk/.dart_tool/package_config.json"
    hosted = directory / "hosted/pub.dev"
    hosted.mkdir(parents=True)
    for entry in json.loads(config.read_text())["packages"]:
        uri = urlparse(entry["rootUri"])
        path = pathlib.Path(unquote(uri.path))
        if uri.scheme == "file" and path.parent.name == "pub.dev" and path.parent.parent.name == "hosted":
            if not (path / "pubspec.yaml").is_file():
                raise RuntimeError("A cached dependency is missing")
            (hosted / path.name).symlink_to(path, target_is_directory=True)


def main():
    os.umask(0o077)
    if pathlib.Path.cwd() != ROOT:
        raise RuntimeError("Run from the Superso Git root")
    library = verify_package(CANDIDATE)
    work = pathlib.Path(tempfile.mkdtemp(dir=ROOT / ".run", prefix="mobile-notes-candidate-"))
    print(work.relative_to(ROOT), flush=True)
    app = work / "app"
    package = work / "sdk"
    shutil.copytree(CANDIDATE / "lib", package / "lib")
    shutil.copyfile(CANDIDATE / "pubspec.yaml", package / "pubspec.yaml")
    verify_package(package)
    home, tmp, cache = (work / name for name in ("home", "tmp", "cache"))
    home.mkdir()
    tmp.mkdir()
    link_existing_dependencies(cache)
    env = {"HOME": str(home), "CFFIXED_USER_HOME": str(home), "TMPDIR": str(tmp),
           "PUB_CACHE": str(cache), "PATH": "/opt/homebrew/bin:/usr/bin:/bin",
           "LANG": "en_US.UTF-8", "LC_ALL": "en_US.UTF-8",
           "CI": "true", "FLUTTER_SUPPRESS_ANALYTICS": "true"}
    flutter = shutil.which("flutter")
    if not flutter:
        raise RuntimeError("An existing Flutter installation is required")

    def run(label, args, cwd, profile):
        with (work / (label + ".log")).open("xb") as output:
            subprocess.run(["/usr/bin/sandbox-exec", "-p", profile, flutter, *args],
                           cwd=cwd, env=env, stdout=output, stderr=subprocess.STDOUT,
                           timeout=240, check=True)

    run("create", ["create", "--empty", "--no-pub", "--platforms=ios", "--project-name",
                   "superso_fixture_notes", "--org", "local.superso", str(app)], work, NO_NETWORK)
    (app / "pubspec.yaml").write_text("""name: superso_fixture_notes
description: Disposable Flutter mobile notes acceptance fixture
publish_to: none
version: 0.1.0
environment:
  sdk: '>=3.8.0 <4.0.0'
dependencies:
  flutter:
    sdk: flutter
  superso_flutter_sdk:
    path: ../sdk
dev_dependencies:
  flutter_test:
    sdk: flutter
flutter:
  uses-material-design: true
""")
    (app / "analysis_options.yaml").write_text("analyzer:\n  language:\n    strict-casts: true\n")
    (app / "test").mkdir(exist_ok=True)
    sources = {HERE / "main.dart": app / "lib/main.dart",
               HERE / "app_test.dart": app / "test/app_test.dart",
               HERE.parent / "fresh-application/runtime.dart": app / "lib/runtime.dart"}
    for src, dest in sources.items():
        shutil.copyfile(src, dest)
    run("resolve", ["pub", "get", "--offline"], app, NO_NETWORK)
    run("analyze", ["analyze", "--no-pub"], app, LOCAL_BUILD)
    run("widgets", ["test", "--no-pub", "--reporter=expanded"], app, LOCAL_BUILD)
    run("compile", ["build", "ios", "--simulator", "--debug", "--no-pub"], app, LOCAL_BUILD)
    verify_package(package)
    verify_package(CANDIDATE)
    for src, dest in sources.items():
        if sha(src) != sha(dest):
            raise RuntimeError("Fixture source changed during the build")
    bundle = app / "build/ios/iphonesimulator/Runner.app"
    info = plistlib.loads((bundle / "Info.plist").read_bytes())
    if info["DTPlatformName"] != "iphonesimulator" or info["CFBundleIdentifier"] != "local.superso.supersoFixtureNotes":
        raise RuntimeError("Unexpected simulator bundle")
    archs = subprocess.check_output(["/usr/bin/lipo", "-archs", str(bundle / "Runner")], env=env, text=True).split()
    sources_report = {str(src.relative_to(ROOT)): sha(src) for src in [*sources, pathlib.Path(__file__).resolve()]}
    result = {"scope": "generic simulator compile and host Flutter widget tests",
              "dart_library": library, "dart_pubspec_sha256": PUBSPEC_SHA,
              "sources": sources_report, "lock_sha256": sha(app / "pubspec.lock"),
              "bundle": tree_hash(bundle, bundle.rglob("*")), "architectures": archs,
              "platform": info["DTPlatformName"], "bundle_id": info["CFBundleIdentifier"],
              "logs": {p.name: sha(p) for p in work.glob("*.log")},
              "widget_tests": "passed", "analysis": "passed", "simulator_build": "passed",
              "simulator_launch": "unverified", "mobile_http_acceptance": "unverified"}
    (work / "result.json").write_text(json.dumps(result, indent=2) + "\n")
    print("PASS", sha(work / "result.json"))


if __name__ == "__main__":
    main()
