"""Run the focused Project D overlay with the retained, qualified financial fixture."""
import hashlib
import json
from pathlib import Path
import shutil
import subprocess
import sys
import tarfile
import uuid

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[3]
RUNS = ROOT / '.run/qa-skipped'
FINANCIAL = RUNS / 'extauth-financial-5ee61bb6d7bf424cb6ef4f2dc8000c39'
SDK = ROOT / '.run/enforcement-sdk-candidate'
PROFILE = ROOT / '.run/qa-network/extauth-uds-827af05f4c6648d997da360b0a006912/network.sb'


def sha(data):
    return hashlib.sha256(data).hexdigest()


def pinned(path, expected):
    raw = path.read_bytes()
    if sha(raw) != expected:
        raise ValueError('qualified fixture dependency changed: ' + path.name)
    return raw


def replace_once(text, old, new):
    if text.count(old) != 1:
        raise ValueError('qualified runner interface changed')
    return text.replace(old, new)


def launch():
    if ROOT != Path('/Users/abdullahi/Desktop/superso_live') or not __debug__:
        raise ValueError('requires designated workspace and enabled runner checks')
    pinned(PROFILE, '3bd0f1ba08d203b703637ccdd331ce153aefad8c56fc94f3aa3bd41a57317dfe')
    old_guard = FINANCIAL / 'qa_loopback_guard_test.go'
    guard = pinned(old_guard, '10b5a0549ae03e1057c9bc0a18966987da11242ab193e3eb011d851dced2a795').decode()
    runner = pinned(FINANCIAL / 'execute.py', '7fa473a1108b9a616c0c9680bc38d9032bb8200b41b16fe6d967dffed6d15989').decode()
    runner = replace_once(runner, "ENV['MEDIA_TEST_DATABASE_URL']=dsn",
                          "ENV['MEDIA_TEST_DATABASE_URL']=dsn\n ENV['PROJECT_D_FIXTURE']=str(RUN)")
    runner = replace_once(runner, "counts['pass']==8", "counts['pass']==7")
    runner = replace_once(runner, "{'TestARCH07IncompleteProviderEvidenceKeepsReservation','TestARCH07UnknownOutcome'}",
                          "{'TestProjectDExternalDirectPurchase'}")
    js = SDK / 'consumer/node_modules/supersosdk'
    archive = SDK / 'artifacts/supersosdk-0.7.0.tgz'
    pinned(archive, '3592f0df1155031fc53141c8cd0f8c5a1f6f69205b2d8ba2bc4a108952663be8')
    with tarfile.open(archive) as package:
        declared = {m.name.removeprefix('package/'): sha(package.extractfile(m).read())
                    for m in package if m.isfile()}
    installed = {p.relative_to(js).as_posix(): sha(p.read_bytes()) for p in js.rglob('*') if p.is_file()}
    if len(declared) != 741 or declared != installed:
        raise ValueError('candidate JavaScript installation differs from its archive')
    package_config = SDK / 'consumer/package_config.json'
    dart = SDK / 'dart'
    records = json.loads(package_config.read_text())['packages']
    if [x['rootUri'] for x in records if x['name'] == 'superso_flutter_sdk'] != [dart.as_uri() + '/']:
        raise ValueError('candidate Dart resolution differs')
    pinned(dart / 'pubspec.yaml', '48c7f996a04c4915d6b4e056a4db229bc933f69e8a5a8fd69838958e5fb0e391')
    libraries = {p.relative_to(dart).as_posix(): sha(p.read_bytes()) for p in (dart/'lib').rglob('*') if p.is_file()}
    fingerprint = sha(json.dumps(libraries, sort_keys=True, separators=(',', ':')).encode())
    if len(libraries) != 61 or fingerprint != '89110a466d94fdb06b49f3b707ae25750a446351ee2c1e30605ba3c015e49eb0':
        raise ValueError('candidate Dart libraries differ')

    new = RUNS / ('project-d-' + uuid.uuid4().hex)
    new.mkdir(mode=0o700)
    (new/'tmp').mkdir(mode=0o700)
    for name in ('app.mjs', 'app.dart'):
        shutil.copyfile(HERE / name, new / name)
    (new/'node_modules').symlink_to(js.parent, target_is_directory=True)
    (new/'package_config.json').symlink_to(package_config)
    copied_guard = new / old_guard.name
    copied_guard.write_text(replace_once(guard, str(FINANCIAL), str(new)))
    target = ROOT/'backend/internal/modules/extauth/tests'
    (new/'overlay.json').write_text(json.dumps({'Replace': {
        str(target / copied_guard.name): str(copied_guard),
        str(target / 'qa_project_d_test.go'): str(HERE / 'project_d_test.go')}}))
    (new/'selector.txt').write_text('^TestProjectDExternalDirectPurchase$')
    sources = [ROOT/k for k in json.loads((FINANCIAL/'source-manifest.json').read_text())
               if not k.startswith('.run/')]
    sources.extend([old_guard, copied_guard, PROFILE, archive, package_config, dart/'pubspec.yaml',
                    HERE/'app.mjs', HERE/'app.dart', HERE/'project_d_test.go', Path(__file__).resolve()])
    sources.extend(js/k for k in declared)
    sources.extend(dart/k for k in libraries)
    (new/'source-manifest.json').write_text(json.dumps(
        {str(p.relative_to(ROOT)): sha(p.read_bytes()) for p in sources}, sort_keys=True))
    checkpoint = {'database': 'prog_qa_extauth_' + uuid.uuid4().hex, 'port': 55510,
                  'socket': str(ROOT/'.run/p10/socket'), 'user': 'postgres', 'created': False,
                  'task': 'PROG-17.PROJECT-D-SDK', 'status': 'pending', 'dart_lib_sha256': fingerprint}
    (new/'checkpoint.json').write_text(json.dumps(checkpoint))
    (new/'execute.py').write_text(runner)
    print(new.relative_to(ROOT), flush=True)
    return subprocess.run([sys.executable, '-IB', str(new/'execute.py')], check=False).returncode


if __name__ == '__main__':
    sys.exit(launch())
