"""Read-only candidate checks. All generated files live in a disposable export."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile


def require(ok, reason):
    if not ok:
        raise SystemExit(reason)


def manifest(root):
    record = root / 'work/initiatives/SUPERSO-FUNCTIONS/DUAL_SDK_NATIVE_PIPELINE.json'
    pins = json.loads(record.read_bytes())
    pair = pins['package_artifacts']
    version = pair['candidate_version']
    pkg = json.loads((root / 'supersosdk/package.json').read_bytes())
    flutter = root / 'superso_flutter_sdk'
    require(pkg['name'] == 'supersosdk' and pkg['version'] == version and
            {'.', './management'} <= set(pkg['exports']) and
            f'version: {version}' in (flutter / 'pubspec.yaml').read_text().splitlines(),
            'SDK version or entrypoint mismatch')
    path = root / pair['flutter_source_manifest']
    require(path.resolve().parent == record.parent, 'unexpected manifest path')
    files = json.loads(path.read_bytes())
    require(pair['published'] is False and pair['flutter_artifact_sha256'] == files['archive_sha256']
            and len(files['files']) == pair['flutter_source_files'] == 70
            and len(pins['source_sha256']) == 6, 'incomplete candidate custody')
    for base, inventory in [(root, pins['source_sha256']), (flutter, files['files'])]:
        for name, digest in inventory.items():
            file = base / name
            require(file.resolve().is_relative_to(base) and file.is_file() and not file.is_symlink()
                    and hashlib.sha256(file.read_bytes()).hexdigest() == digest,
                    'SDK custody source mismatch')
    print(f'SDK {version} source pins matched (6 pipeline and 70 Flutter files)', flush=True)


def go_results(raw, suites):
    passed = set()
    tests = set()
    for line in raw.splitlines():
        row = json.loads(line)
        action, package = row['Action'], row.get('Package')
        require(action not in ('fail', 'build-fail', 'skip'), 'Go check failed or skipped')
        if action == 'pass':
            if 'Test' in row:
                tests.add(package)
            else:
                passed.add(package)
    require(tests == passed == set(suites), 'missing Go package or test results')


def node_results(raw, minimum):
    counts = {}
    for kind, value in re.findall(rb'^# (tests|pass|fail|cancelled|skipped|todo) (\d+)$', raw, re.M):
        require(kind not in counts, 'duplicate Node summary')
        counts[kind] = int(value)
    require(counts.get(b'tests', 0) >= minimum and counts.get(b'pass') == counts[b'tests']
            and all(counts.get(k) == 0 for k in (b'fail', b'cancelled', b'skipped', b'todo')),
            'missing, incomplete or skipped Node checks')
    print(f'Node tests passed {counts[b"pass"]}', flush=True)


def qualify(root, public):
    manifest(root)
    env = {key: os.environ[key] for key in ('HOME', 'PATH', 'TMPDIR') if key in os.environ}
    config = root / 'empty.npmrc'
    config.touch(exist_ok=False)
    env.update(CI='true', GOENV='off', GOPROXY='off', npm_config_userconfig=os.devnull,
               npm_config_globalconfig=str(config), npm_config_offline='true',
               npm_config_fund='false', npm_config_audit='false')
    network = dict(GOPROXY='https://proxy.golang.org', npm_config_offline='false') if public else {}

    if public and os.environ.get('SUPERSO_ISOLATED_PROXY') == '1':
        proxy = 'http://127.0.0.42:3128'
        network.update(HTTPS_PROXY=proxy, https_proxy=proxy, npm_config_https_proxy=proxy)

    def run(directory, *args, install=False):
        print(directory, *args, flush=True)
        proc = subprocess.run(args, cwd=root / directory, env={**env, **(network if install else {})},
                              stdout=subprocess.PIPE, stderr=subprocess.STDOUT, timeout=600)
        require(proc.returncode == 0, f'{directory} {args[0]} failed (exit {proc.returncode})')
        return proc.stdout

    # Exercise future stage receipt checks offline. CI cannot attest a later switch.
    for suite in ('test_stage.py', 'test_receipt.py'):
        run('deploy/staging', 'python3', '-I', '-B', suite)

    run('deploy/functions/systemd', 'python3', '-I', '-B', 'test_render.py')
    if public:
        run('backend', 'go', 'mod', 'download', install=True)
    run('backend', 'go', 'mod', 'verify')
    run('backend', 'go', 'build', '-mod=readonly', '-p', '2', './...')
    packages = ['superso.io/core/internal/modules/' + name for name in (
        'functions/artifact', 'functions/artifactclosure', 'functions/brokercap', 'storage/dto')]
    run('backend', 'go', 'vet', '-mod=readonly', *packages)
    go_results(run('backend', 'go', 'test', '-mod=readonly', '-count=1', '-json', *packages), packages)

    for directory in ('supersosdk', 'frontend'):
        run(directory, 'npm', 'ci', '--ignore-scripts', install=True)
    run('supersosdk', 'npm', 'run', 'typecheck')
    run('supersosdk', 'npm', 'run', 'build')
    run('supersosdk', 'npm', 'run', 'pretest')
    node_results(run('supersosdk', 'node', '--test', '--test-reporter=tap',
                     '.test-build/tests/**/*.test.js'), 316)
    node_results(run('supersosdk', 'node', '--test', '--test-reporter=tap',
                     'tests/interop/local-network-guard.test.cjs'), 9)
    node_results(run('frontend', 'node', '--experimental-strip-types', '--test', '--test-reporter=tap',
                     'tests/database/query-export.test.mjs', 'tests/notification/queue.test.mjs'), 7)
    run('frontend', 'npm', 'run', 'build')
    require((root / 'frontend/dist/index.html').stat().st_size > 0, 'dashboard missing')


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--public-dependencies', action='store_true',
                        help='Allow public dependency fetches during Go and npm installation only')
    options = parser.parse_args()
    repo = Path(__file__).resolve().parents[1]
    revision = subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=repo, text=True).strip()
    with tempfile.TemporaryDirectory(prefix='superso-rc-') as temp:
        archive = Path(temp) / 'source.tar'
        root = Path(temp).resolve() / 'source'
        root.mkdir()
        subprocess.run(['git', 'archive', '--output', archive, revision, 'backend', 'supersosdk',
                        'superso_flutter_sdk', 'frontend', 'docs/internal/media-routes.txt',
                        'local/engineering-tools', 'work/initiatives/SUPERSO-FUNCTIONS',
                        'deploy/staging', 'deploy/functions/systemd', 'deploy/production/api.superso.live.conf.example'],
                       cwd=repo, check=True)
        subprocess.run(['tar', '-xf', archive, '-C', root], check=True)
        qualify(root, options.public_dependencies)
    print(f'PASS candidate checks {revision}')
