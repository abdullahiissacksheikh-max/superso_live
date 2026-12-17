"""Rebind the reviewed local WRTC R3 harness to the integrated candidate.

Prepare emits an unsigned per-attempt freeze. Only the review coordinator may
invoke run with the nonce and both independently accepted SHA-256 digests.
The sibling harness itself validates all three and consumes the approval once.
"""
import hashlib
import json
import os
from pathlib import Path
import re
import secrets
import stat
import subprocess
import sys

ROOT = Path('/Users/abdullahi/Desktop/superso_final_integration')
OLD = ROOT.with_name('superso_live')
BASE = ROOT / '.run/finish/wrtc'
W = OLD / '.run/wrtc-qualification'
FIX = W / 'interop-fixture'
R3 = FIX / 'sibling-cleanup-r3-candidate'
H = FIX / 'sibling-harness'
RUNTIME = 'runtime-206f6e88089845aa9e8ff9d647d9ad74'
DIAG = 'diagnostic-input-candidate-3a40466135ca471e9738666718982661/receiver_schema.py'
FREEZE = 'de5b93102de9964d44fd888001e99c080d73711f3754fdbb371e2e80624ea621'
PG = Path('/opt/homebrew/opt/postgresql@16/bin')
PYTHON = '/opt/homebrew/bin/python3'
ENV = dict(PATH='/usr/local/go/bin:/opt/homebrew/bin:/usr/bin:/bin', LANG='C', LC_ALL='C')


def require(condition, message):
    if not condition:
        raise RuntimeError(message)


def digest(raw):
    return hashlib.sha256(raw).hexdigest()


def read(path, expected=None):
    require(path.resolve() == path and path.is_file(), 'noncanonical input')
    raw = path.read_bytes()
    require(expected is None or digest(raw) == expected, 'input pin mismatch: ' + path.name)
    return raw


def put(path, raw):
    require(path.is_relative_to(BASE) and path.resolve() == path, 'output boundary')
    path.parent.mkdir(parents=True, exist_ok=True)
    with path.open('xb') as f:
        f.write(raw)
    return digest(raw)


def save(path, data):
    return put(path, json.dumps(data, sort_keys=True, indent=2).encode())


def locations(nonce):
    require(re.fullmatch('[0-9a-f]{32}', nonce), 'invalid nonce')
    work = BASE / nonce[:12]
    fix = work / FIX.name
    return work, fix, fix / R3.name, fix / H.name


def prepare():
    nonce = secrets.token_hex(16)
    work, fix, runner, sibling = locations(nonce)
    work.mkdir()
    for name in ('tmp', 'home', 'db'):
        (work/name).mkdir()
    for name in ('parent-home', 'parent-tmp'):
        (runner/name).mkdir(parents=True)
    env = dict(ENV, HOME=str(work/'home'), TMPDIR=str(work/'tmp'))
    prior = json.loads(read(R3/'execution-source-freeze.json', FREEZE))
    pins = {Path(o['path']): o['sha256'] for o in prior['bindings']}

    def source(path):
        mode = path.stat()
        require(mode.st_uid == os.getuid() and mode.st_nlink == 1, 'source ownership')
        return read(path, pins[path])

    tools = [Path('/opt/homebrew/Cellar/node/24.7.0/bin/node'), Path('/usr/local/go/bin/go')]
    for tool in tools:
        read(tool, pins[tool])
    plan = json.loads(source(R3/'plan.json'))
    registry = json.loads(source(FIX/'assertion-preservation.json'))
    require(registry['original_check_calls'] == 49 and registry['original_arguments_preserved_in_order'] is True,
            'missing historical check inventory')
    for name in ('local-network-guard.cjs', 'webrtc-interop.cjs'):
        rel = Path('supersosdk/tests/interop')/name
        read(ROOT/rel, pins[OLD/rel])
    original = json.loads(source(FIX/'sdk-build-provenance.json'))
    for name, sha in original['compiler_files'].items():
        read(ROOT/'supersosdk'/name, sha)
    require(json.loads(read(ROOT/'supersosdk/package.json'))['version'] == '0.8.0', 'SDK version')
    assembly = json.loads(source(W/RUNTIME/'assembly.json'))
    expected = {x['path'] for x in assembly['files']} | {'assembly.json'}
    put(work/RUNTIME/'assembly.json', source(W/RUNTIME/'assembly.json'))
    actual = {'assembly.json'}
    for d, dirs, files in os.walk(W/RUNTIME/'node_modules', followlinks=False):
        directory = Path(d)
        require(directory.resolve() == directory and directory.stat().st_uid == os.getuid()
                and stat.S_IMODE(directory.stat().st_mode) == 0o700, 'module directory')
        for item in dirs:
            require(not (directory/item).is_symlink(), 'module symlink')
        for item in files:
            p = directory/item
            rel = str(p.relative_to(W/RUNTIME))
            require(rel in expected and stat.S_IMODE(p.stat().st_mode) == 0o600, 'module candidate')
            actual.add(rel)
            put(work/RUNTIME/rel, source(p))
    require(actual == expected, 'module inventory')

    # Topological rebinding. Only paths, fresh nonce and transitive SHA pins
    # change. The original assembly, assertion code and network guards stay fixed.
    substitutions = {
        str(OLD): str(ROOT), '.run/wrtc-qualification': str(work.relative_to(ROOT)),
        '.run/p10/socket': str((work/'db').relative_to(ROOT)),
        'workspace=root.parents[2]': 'workspace=root.parents[4]',
        plan['nonce']: nonce,
    }

    def render(raw):
        text = raw.decode()
        for old, new in substitutions.items():
            text = text.replace(old, new)
        return text.encode()

    def copy(path, dst):
        raw = source(path)
        sha = put(dst, render(raw))
        if digest(raw) != sha:
            substitutions[digest(raw)] = sha
        return sha

    for name in ('assertion-preservation.json', 'native-network.sb', 'check-names.json', DIAG):
        put(fix/name, source(FIX/name))
    profile = work/'network.sb'
    go_hash = copy(Path(plan['go_profile']), profile)
    copy(FIX/'build_sdk.py', fix/'build_sdk.py')
    result = subprocess.run([PYTHON, '-I', '-B', fix/'build_sdk.py'], env=env, cwd=work,
                            capture_output=True, timeout=90)
    require(result.returncode == 0, 'fresh SDK compilation failed')
    build = read(fix/'sdk-build-provenance.json')
    require(json.loads(build)['compiler_files'] == original['compiler_files'], 'compiler inventory')
    substitutions[pins[FIX/'sdk-build-provenance.json']] = digest(build)
    copy(FIX/'ownership_supervision.py', fix/'ownership_supervision.py')
    for name in ('source_loader', 'ipc', 'context', 'native_exec', 'go_env', 'go_exec', 'owner_adapter'):
        copy(H/(name+'.py'), sibling/(name+'.py'))
    for name in ('attempt_gate', 'owner_adapter', 'bridge', 'supervisor', 'go_guardian', 'run'):
        copy(R3/(name+'.py'), runner/(name+'.py'))
    guard = runner/'qa_media_guard_test.go'
    guard_hash = copy(R3/guard.name, guard)
    tests = ROOT/'backend/internal/modules/media/tests'
    js = tests/'js_interop_test.go'
    raw = read(js)
    require(raw.count(str(BASE).encode()) == 2, 'unexpected Go fixture constants')
    put(runner/js.name, raw.replace(str(BASE).encode(), str(work).encode()))
    # The integrated SFU uses its own LoopbackOnly path. Never overlay it with
    # the historical engine. Only the fixture paths and HTTP/DNS guard change.
    require(b'NetworkConfig{LoopbackOnly: true}' in read(tests/'harness_test.go'), 'loopback SFU required')
    overlay = runner/'overlay.json'
    overlay_hash = save(overlay, {'Replace': {
        str(tests/guard.name): str(guard), str(js): str(runner/js.name)}})
    output = sibling/('attempt-'+nonce)
    plan.update(nonce=nonce, database='prog_qa_wrtc_sibling_'+nonce,
                root_approval_reference='ROOT-GO-WRTC-DIAGNOSTIC-'+nonce+'-R3',
                output=str(output), socket=str(work/'db'), go_profile=str(profile),
                go_profile_sha256=go_hash, native_profile=str(fix/'native-network.sb'),
                overlay_path=str(overlay), overlay_sha256=overlay_hash, new_guard_sha256=guard_hash,
                metadata_inputs=[dict(path=str(overlay), limit=16384, sha256=overlay_hash)])
    paths = {p for p in work.rglob('*') if p.is_file()}
    paths.update([Path(__file__).resolve(), ROOT/'backend/go.mod', ROOT/'backend/go.sum'])
    paths.update((ROOT/'backend/internal/modules/media').rglob('*.go'))
    paths.update(ROOT/k for k in json.loads(build)['source_files'])
    paths.update(ROOT/'supersosdk'/k for k in original['compiler_files'])
    paths.update(ROOT/'supersosdk/tests/interop'/n for n in ('webrtc-interop.cjs','local-network-guard.cjs'))
    manifest = {str(p.relative_to(ROOT)): digest(read(p)) for p in sorted(paths)}
    meta = runner/'source-manifest.json'
    plan['source_manifest_sha256'] = save(meta, manifest)
    plan_sha = save(runner/'plan.json', plan)
    paths.update([meta, runner/'plan.json', *tools])
    rows = [dict(path=str(p), size=p.stat().st_size, sha256=digest(read(p))) for p in sorted(paths)]
    require(len(rows) <= 1200, 'R3 binding ceiling')
    freeze_sha = save(runner/'execution-source-freeze.json', dict(
        candidate_ready=True, runtime_authorized=False, bindings=rows, original_freeze=FREEZE))
    print(nonce, plan_sha, freeze_sha, len(rows))


def run(nonce, plan_sha, freeze_sha):
    work, fix, runner, sibling = locations(nonce)
    plan = json.loads(read(runner/'plan.json', plan_sha))
    freeze = json.loads(read(runner/'execution-source-freeze.json', freeze_sha))
    require(freeze['original_freeze'] == FREEZE and plan['nonce'] == nonce, 'freeze mismatch')
    for row in freeze['bindings']:
        read(Path(row['path']), row['sha256'])
    require(not (sibling/('attempt-'+nonce)).exists() and not (work/'pg').exists(), 'attempt consumed')
    save(runner/'root-runtime-go.json', dict(decision='approved-one-attempt',
         reference=plan['root_approval_reference'], nonce=nonce, output=plan['output'],
         plan_sha256=plan_sha, freeze_sha256=freeze_sha))
    env = dict(ENV, HOME=str(work/'home'), TMPDIR=str(work/'tmp'))
    pg = work/'pg'

    def private_pg(command, *args):
        subprocess.run([PG/command, '-D', pg, *args], cwd=work, env=env, check=True,
                       stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, timeout=45)

    private_pg('initdb', '--no-locale', '-E', 'UTF8', '-A', 'trust', '-U', 'postgres')
    private_pg('pg_ctl', '-o', f"-k {work/'db'} -p 55510 -c listen_addresses=''", '-l', work/'pg.log', 'start')
    try:
        result = subprocess.run([PYTHON, '-I', '-B', runner/'run.py', '--execute',
                                 '--root-approval-reference', plan['root_approval_reference']],
                                cwd=work, env=env, stdin=subprocess.DEVNULL, capture_output=True)
        output = Path(plan['output'])
        print('R3 exit', result.returncode)
        require(result.returncode == 0, 'R3 attempt failed. Inspect only validated metadata.')
        completion = json.loads(read(output/'completion.json'))
        bridge = json.loads(read(output/'bridge-result.json'))
        native = json.loads(read(output/'safe-native-result.json'))
        require(completion['cleanup_actual_absence_verified'] and bridge['success'] and native['ok']
                and bridge['counts'] == {'pass':1, 'skip':0, 'fail':0} and not native['failed'],
                'incomplete evidence')
        print('PASS TestWebSDKInterop', len(native['passed']), 'observations; database absence verified')
    finally:
        private_pg('pg_ctl', '-m', 'fast', 'stop')


if __name__ == '__main__':
    os.umask(0o077)
    require(Path(__file__).resolve().parents[2] == ROOT and os.getuid() == OLD.stat().st_uid == ROOT.stat().st_uid,
            'worktree or owner mismatch')
    BASE.mkdir(parents=True, exist_ok=True)
    require(BASE.resolve() == BASE and BASE.stat().st_uid == os.getuid(), 'fixture root rejected')
    if sys.argv[1:] == ['prepare']:
        prepare()
    elif len(sys.argv) == 5 and sys.argv[1] == 'run':
        run(*sys.argv[2:])
    else:
        raise SystemExit('wrtc.py prepare | run NONCE PLAN_SHA256 FREEZE_SHA256')
