"""Rebuild isolated 0.8.0 preview archives from an actual native pipeline receipt."""
from pathlib import Path
from io import BytesIO
import hashlib
import json
import os
import re
import runpy
import shutil
import subprocess
import sys
import tarfile
import tempfile
import zipfile

ROOT = Path(__file__).resolve().parents[2]
SKILLS = ROOT / 'skills'
LEDGER = ROOT / 'work/initiatives/SUPERSO-FUNCTIONS/DUAL_SDK_NATIVE_PIPELINE.json'


def require(condition, message):
    if not condition:
        raise ValueError(message)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def pack(source, target):
    members = {}
    with zipfile.ZipFile(target, 'x') as archive:
        for path in sorted(source.rglob('*')):
            require(not path.is_symlink(), 'Unexpected link in preview')
            if path.is_file():
                name = path.relative_to(source.parent).as_posix()
                data = path.read_bytes()
                require(str(ROOT).encode() not in data and not re.search(rb'/(?:Users|home)/[A-Za-z0-9_.-]+/', data), 'Nonportable reference')
                info = zipfile.ZipInfo(name, (2026, 12, 17, 0, 0, 0))
                info.external_attr = (0o100755 if path.suffix == '.sh' else 0o100644) << 16
                archive.writestr(info, data, compress_type=zipfile.ZIP_DEFLATED)
                members[name] = digest(data)
    with zipfile.ZipFile(target) as archive:
        require(archive.testzip() is None and len(archive.namelist()) == len(members)
                and {n: digest(archive.read(n)) for n in archive.namelist()} == members,
                'Archive contents changed')
    return len(members)


def assemble(report):
    require(re.fullmatch(r'\.run/functions/external-npm-native-\d+/REPORT\.json', report),
            'Use the candidate report path from TestOfficialCandidateDualSDKNativeCipherPipeline')
    receipt = ROOT / report
    require(receipt.resolve() == receipt and receipt.is_file(), 'Invalid pipeline report')
    ledger = json.loads(LEDGER.read_text())
    pins = ledger['package_artifacts']
    for rel, expected in ledger['source_sha256'].items():
        path = ROOT / rel
        require(path.resolve() == path and path.is_relative_to(ROOT) and digest(path.read_bytes()) == expected,
                'Pipeline source mismatch')
    require(not subprocess.check_output(
        ['git', 'status', '--porcelain', '--', 'supersosdk', 'superso_flutter_sdk'], cwd=ROOT),
            'Commit SDK sources before issuing custody records')
    evidence = json.loads(receipt.read_text())
    required = ('artifact_sha256', 'flutter_artifact_sha256', 'candidate_version', 'npm_scenarios',
                'flutter_scenarios', 'physical_worker', 'scope', 'published', 'shared_staging_verified')
    require(evidence == {k: pins[k] for k in required} and evidence['candidate_version'] == '0.8.0'
            and evidence['published'] is False, 'Unexpected pair or pipeline scope')
    work = Path(tempfile.mkdtemp(prefix='preview-', dir=ROOT / '.run'))
    manifest = {'classification': 'Unpublished 0.8.0 preview', 'pipeline': evidence,
                'sdk_source_commit': subprocess.check_output(
                    ['git', 'log', '-1', '--format=%H', '--', 'supersosdk', 'superso_flutter_sdk'],
                    cwd=ROOT, text=True).strip()}
    manifest['pipelineSourceSHA256'] = ledger['source_sha256']
    pairs = [('js', 'superso-sdk', 'candidate/supersosdk-0.8.0.tgz', 'supersosdk-0.8.0.tgz', 'artifact_sha256'),
             ('flutter', 'superso-flutter-sdk', 'superso_flutter_sdk-candidate.tar.gz',
              'superso_flutter_sdk-0.8.0.tar.gz', 'flutter_artifact_sha256')]
    output = work / 'sdk'
    output.mkdir()
    totals = {}
    for kind, _, rel, dest, key in pairs:
        path = receipt.parent / rel
        require(path.resolve() == path and path.is_file(), 'Invalid package path')
        data = path.read_bytes()
        require(digest(data) == pins[key], 'Package digest mismatch')
        (output / dest).write_bytes(data)
        with tarfile.open(fileobj=BytesIO(data)) as archive:
            require(all(m.isfile() or m.isdir() for m in archive), 'Nonregular tar entry')
            archive.extractall(work if kind == 'js' else work / 'flutter', filter='data')
            totals[kind] = sum(m.isfile() for m in archive)
    build = runpy.run_path(str(SKILLS / 'scripts/prepare_management_preview.py'))['build']
    preview = build(output / pairs[0][3], work / 'flutter')
    env = {k: os.environ[k] for k in ('HOME', 'PATH', 'TMPDIR', 'LANG', 'PUB_CACHE') if k in os.environ}
    env.update(CI='true', DART_SUPPRESS_ANALYTICS='true')

    def run(*args, cwd=work):
        subprocess.run(args, env=env, cwd=cwd, check=True, timeout=180, stdout=subprocess.DEVNULL)

    tool = work / 'tool'
    shutil.copytree(SKILLS / 'superso-flutter-sdk/scripts/inventory_tool', tool,
                    ignore=shutil.ignore_patterns('.dart_tool', 'pubspec.lock'))
    shutil.copyfile(SKILLS / 'superso-sdk/scripts/extract.mjs', tool / 'extract.mjs')
    (tool / 'node_modules').symlink_to(ROOT / 'supersosdk/node_modules', target_is_directory=True)
    run('node', tool / 'extract.mjs', work / 'package', work / 'js-inventory')
    run('dart', 'pub', 'get', '--offline', cwd=tool)
    run('dart', 'run', 'bin/extract.dart', work / 'flutter', work / 'flutter-inventory', cwd=tool)
    for kind, name, _, dest, key in pairs:
        package = work / ('package' if kind == 'js' else 'flutter')
        run(sys.executable, '-I', SKILLS / 'scripts/manage_skills.py', 'candidate-entrypoints',
            '--kind', kind, '--candidate-package', package, '--inventory-dir', work / (kind+'-inventory'),
            '--output-dir', work / (kind+'-classification'), cwd=ROOT)
        payload = preview / name
        docs = {}
        sdk = 'supersosdk' if kind == 'js' else 'superso_flutter_sdk'
        for doc, member in [('README.md', 'candidate-readme.md'), ('CHANGELOG.md', 'candidate-changelog.md')]:
            rel = sdk + '/' + doc
            source = subprocess.check_output(['git', 'show', manifest['sdk_source_commit'] + ':' + rel], cwd=ROOT)
            require((payload / 'references' / member).read_bytes() == source, 'Uncommitted SDK documentation')
            if kind == 'flutter':
                require((package / doc).read_bytes() == source, 'Flutter package documentation mismatch')
            docs[rel] = digest(source)
        for part in ('inventory', 'classification'):
            shutil.copytree(work / (kind+'-'+part), payload / ('candidate-'+part))
        with (payload / 'SKILL.md').open('a') as entry:
            entry.write('\nRead the [candidate entrypoints](candidate-classification/entrypoint-partitions.json) '
                        'and candidate-inventory/ for this exact version.\n')
        target = output / (name+'-0.8.0-preview.zip')
        count = pack(payload, target)
        manifest[kind] = dict(package=dest, packageSHA256=pins[key], packageFiles=totals[kind], documentation=docs,
                              skill=target.name, skillSHA256=digest(target.read_bytes()), skillFiles=count,
                              inputs=json.loads((payload / 'candidate-input.json').read_text()))
    (output / 'CUSTODY.json').write_text(json.dumps(manifest, indent=2)+'\n')
    return output


if __name__ == '__main__':
    print(assemble(sys.argv[1]).relative_to(ROOT))
