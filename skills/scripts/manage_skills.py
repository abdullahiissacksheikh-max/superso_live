#!/usr/bin/env python3
"""Read-only skill validation; explicit fetch/immutable pack commands. Standard library only."""
import argparse
import hashlib
import importlib.util
import io
import json
from pathlib import Path, PurePosixPath
import re
import tarfile
import tempfile
import urllib.request
import zipfile

ROOT = Path(__file__).resolve().parents[2]
SKILLS = ('superso-sdk', 'superso-flutter-sdk')
KINDS = {'superso-sdk': 'js', 'superso-flutter-sdk': 'flutter'}
REQUIRED = ('id', 'kind', 'service', 'signature', 'parameters', 'requestSchema', 'responseSchema',
            'authentication', 'permissions', 'errorBehavior', 'platforms', 'example', 'source',
            'reference', 'verification', 'endpointIds')
EXCLUDED = {'.git', '.DS_Store', '__pycache__', 'node_modules', '.dart_tool', 'build', 'dist', '.venv'}
PRIVATE = re.compile(r'/Users/[A-Za-z0-9_.-]+/|/home/deploy|13\.140\.213\.128|SUPERSO_PRODUCTION_INFRASTRUCTURE_MASTER_RUNBOOK|BEGIN (?:RSA |OPENSSH |EC )?PRIVATE KEY|superso_production')

def digest(data):
    return hashlib.sha256(data).hexdigest()

def read_json(path):
    return json.loads(path.read_text())

def source_files(folder):
    result = {}
    for p in sorted(folder.rglob('*')):
        if p.is_symlink():
            raise ValueError('symlink forbidden: ' + str(p))
        if not p.is_file():
            continue
        relative = p.relative_to(folder).as_posix()
        if set(p.relative_to(folder).parts) & EXCLUDED or p.name.startswith('.env') or p.suffix in ('.pyc', '.tgz', '.zip'):
            raise ValueError('unexpected distribution file: ' + relative)
        result[relative] = digest(p.read_bytes())
    return result

def sdk_fingerprint(repo, kind):
    sdk = repo / ('supersosdk' if kind == 'js' else 'superso_flutter_sdk')
    prefix, suffix = ('src', '.ts') if kind == 'js' else ('lib', '.dart')
    files = {p.relative_to(sdk).as_posix(): digest(p.read_bytes()) for p in sorted((sdk / prefix).rglob('*' + suffix))}
    manifest = sdk / ('package.json' if kind == 'js' else 'pubspec.yaml')
    files[manifest.name] = digest(manifest.read_bytes())
    return {'files': len(files), 'sha256': digest(json.dumps(files, sort_keys=True).encode())}

def doc_helpers(repo):
    spec = importlib.util.spec_from_file_location('superso_documentation_checks', repo / 'local/engineering-tools/check-docs.py')
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module

def local_reference(folder, value):
    if isinstance(value, dict):
        value = value.get('path') or value.get('file') or value.get('reference')
    if not isinstance(value, str):
        return False
    value = value.split('#')[0]
    p = (folder / value).resolve()
    return p.is_relative_to(folder.resolve()) and p.is_file()

def validate_skill(folder, expected_id, doc, expected_package_sha=None):
    errors = []
    try:
        files = source_files(folder)
        version = read_json(folder / 'VERSION.json')
        coverage = read_json(folder / 'inventories/coverage-manifest.json')
        text = (folder / 'SKILL.md').read_text()
    except (OSError, ValueError) as exc:
        return [type(exc).__name__ + ': ' + str(exc)], {}
    header = re.match(r'^---\n(.*?)\n---(?:\n|$)', text, re.S)
    if not header or not re.search(r'^name:\s*' + re.escape(expected_id) + r'\s*$', header[1], re.M) or not re.search(r'^description:\s*\S', header[1], re.M):
        errors.append('invalid skill frontmatter/name/description')
    if version.get('sdkVersion') != coverage.get('sdkVersion'):
        errors.append('inventory/skill SDK version mismatch')
    if version.get('skillRevision') != coverage.get('skillRevision'):
        errors.append('inventory/skill revision mismatch')
    if not re.fullmatch(r'\d+\.\d+\.\d+(?:[-+][\w.-]+)?', str(version.get('sdkVersion', ''))):
        errors.append('invalid SDK version')
    if not isinstance(version.get('skillRevision'), int) or version['skillRevision'] < 1:
        errors.append('invalid skill revision')
    if expected_package_sha and expected_package_sha not in json.dumps(version):
        errors.append('VERSION missing verified published package checksum')
    if version.get('skillId') != expected_id:
        errors.append('VERSION skillId mismatch')
    expected_package = 'supersosdk' if expected_id == 'superso-sdk' else 'superso_flutter_sdk'
    if version.get('sdkPackage') != expected_package:
        errors.append('VERSION sdkPackage mismatch')
    if not version.get('coverageInventoryVersion') or not version.get('date') or not version.get('status'):
        errors.append('VERSION missing inventory version/date/verification status')
    lines = ''.join(files[n] + '  ' + n + '\n' for n in sorted(files) if n != 'VERSION.json')
    if version.get('checksum', {}).get('value') != digest(lines.encode()):
        errors.append('VERSION content checksum mismatch; refresh after reviewed skill changes')
    methods = coverage.get('methods', [])
    endpoints = coverage.get('endpoints', [])
    examples = coverage.get('examples', [])
    if not methods or not endpoints or not examples:
        errors.append('missing methods/endpoints/examples inventory')
    ids = [m.get('id') for m in methods]
    endpoint_ids = [e.get('id') for e in endpoints]
    if len(set(ids)) != len(ids) or None in ids:
        errors.append('duplicate/missing callable ID')
    if len(set(endpoint_ids)) != len(endpoint_ids) or None in endpoint_ids:
        errors.append('duplicate/missing endpoint ID')
    for m in methods:
        missing = [key for key in REQUIRED if key not in m]
        if missing:
            errors.append(str(m.get('id')) + ' missing contract fields: ' + ','.join(missing))
        if not local_reference(folder, m.get('reference')) or not local_reference(folder, m.get('example')):
            errors.append(str(m.get('id')) + ' missing local reference/example')
        if not set(m.get('endpointIds', [])) <= set(endpoint_ids):
            errors.append(str(m.get('id')) + ' references unknown endpoint')
    for e in endpoints:
        if not e.get('classification') or not e.get('method') or not e.get('path'):
            errors.append(str(e.get('id')) + ' missing endpoint classification/method/path')
        if not set(e.get('methodIds', [])) <= set(ids):
            errors.append(str(e.get('id')) + ' references unknown callable')
    for e in examples:
        if not local_reference(folder, e.get('path')) or not e.get('status') or not e.get('evidence'):
            errors.append('example missing path/status/evidence')
    for name in files:
        p = folder / name
        try:
            data = p.read_text()
        except UnicodeError:
            errors.append('non-text distribution file: ' + name)
            continue
        if PRIVATE.search(data):
            errors.append('private infrastructure/absolute path/key material: ' + name)
        if p.suffix.lower() != '.md':
            continue
        for line, target in doc.links(data):
            if '://' in target or target.startswith(('mailto:', 'data:')):
                continue
            part, _, anchor = target.partition('#')
            linked = (p.parent / part).resolve() if part else p.resolve()
            if not linked.is_relative_to(folder.resolve()) or not linked.exists():
                errors.append(f'{name}:{line} broken/nonportable link {target}')
            elif anchor and linked.suffix.lower() == '.md' and anchor not in doc.anchors(linked.read_text()):
                errors.append(f'{name}:{line} broken anchor {target}')
    return errors, {'files': len(files), 'bytes': sum((folder / n).stat().st_size for n in files),
                    'methods': len(methods), 'endpoints': len(endpoints), 'examples': len(examples),
                    'skillEntrypointBytes': len(text.encode()), 'sourceTreeSha256': digest(json.dumps(files, sort_keys=True).encode())}

def validate(repo, package_dir):
    manifest = read_json(repo / 'skills/release-manifest.json')
    doc = doc_helpers(repo)
    errors, stats = [], {}
    for name in SKILLS:
        item = manifest['skills'][name]
        folder = repo / 'skills' / name
        version = read_json(folder / 'VERSION.json')
        if version.get('sdkVersion') != item['sdkVersion'] or version.get('skillRevision') != item['skillRevision']:
            errors.append(name + ': release/skill version mismatch')
        fingerprint = sdk_fingerprint(repo, KINDS[name])
        if fingerprint != item['canonicalSdkFingerprint']:
            errors.append(name + ': canonical SDK source changed; assess public contract/skill impact')
        sdk_manifest = repo / ('supersosdk/package.json' if KINDS[name] == 'js' else 'superso_flutter_sdk/pubspec.yaml')
        local_version = read_json(sdk_manifest).get('version') if KINDS[name] == 'js' else re.search(r'^version:\s*(\S+)', sdk_manifest.read_text(), re.M)[1]
        if local_version != item['sdkVersion']:
            errors.append(name + ': canonical SDK package version differs from skill')
        archive = package_dir / KINDS[name] / item['sdkVersion'] / 'package.tgz'
        if not archive.is_file() or digest(archive.read_bytes()) != item['packageSha256']:
            errors.append(name + ': published package missing/digest mismatch; run fetch with pinned manifest')
        findings, stats[name] = validate_skill(folder, name, doc, item['packageSha256'])
        errors.extend(name + ': ' + x for x in findings)
        # Saved discovery denominators prevent silently deleting documented rows alone.
        if stats[name].get('methods') != item['inventoryMethods'] or stats[name].get('endpoints') != item['inventoryEndpoints']:
            errors.append(name + ': inventory denominator drift; regenerate and independently review published surface')
    return {'errors': errors, 'skills': stats, 'coverageLimit': 'Structural/source drift only; semantic API, example execution and platform behavior require recorded independent tests.'}

def archive_name(name, version, revision):
    return f'{name}-v{version}' + (f'-r{revision}' if revision > 1 else '') + '.zip'

def pack(repo, report):
    manifest = read_json(repo / 'skills/release-manifest.json')
    dist = repo / 'skills/dist'; dist.mkdir(exist_ok=True)
    outputs = {}
    for name in SKILLS:
        item = manifest['skills'][name]; folder = repo / 'skills' / name
        files = source_files(folder)
        buffer = io.BytesIO()
        with zipfile.ZipFile(buffer, 'w', compression=zipfile.ZIP_DEFLATED, compresslevel=9) as archive:
            for relative in files:
                entry = zipfile.ZipInfo(name + '/' + relative, date_time=(2026, 12, 7, 0, 0, 0))
                entry.external_attr = 0o100644 << 16; entry.compress_type = zipfile.ZIP_DEFLATED
                archive.writestr(entry, (folder / relative).read_bytes())
        blob = buffer.getvalue(); path = dist / archive_name(name, item['sdkVersion'], item['skillRevision'])
        if path.exists() and path.read_bytes() != blob:
            raise ValueError('immutable archive exists with different contents; increment skillRevision: ' + path.name)
        if not path.exists():
            path.write_bytes(blob)
        outputs[name] = {'path': str(path.relative_to(repo)), 'sha256': digest(blob), 'bytes': len(blob), 'files': len(files), 'sourceTreeSha256': report['skills'][name]['sourceTreeSha256']}
    manifest['distributions'] = outputs
    history = manifest.setdefault('releaseHistory', [])
    for name, output in outputs.items():
        entry = {'skillId': name, 'sdkVersion': manifest['skills'][name]['sdkVersion'],
                 'skillRevision': manifest['skills'][name]['skillRevision'], **output}
        prior = next((x for x in history if (x['skillId'], x['sdkVersion'], x['skillRevision']) ==
                      (entry['skillId'], entry['sdkVersion'], entry['skillRevision'])), None)
        if prior is not None and prior != entry:
            raise ValueError('immutable release history differs: ' + name)
        if prior is None:
            history.append(entry)
    (repo / 'skills/release-manifest.json').write_text(json.dumps(manifest, indent=2) + '\n')
    (dist / 'SHA256SUMS').write_text(''.join(v['sha256'] + '  ' + Path(v['path']).name + '\n' for v in history))
    return outputs

def verify_dist(repo):
    manifest = read_json(repo / 'skills/release-manifest.json')
    errors = []
    for name in SKILLS:
        item = manifest.get('distributions', {}).get(name)
        if not item:
            errors.append(name + ': no distribution'); continue
        path = repo / item['path']
        if not path.is_file() or digest(path.read_bytes()) != item['sha256']:
            errors.append(name + ': archive checksum mismatch'); continue
        with zipfile.ZipFile(path) as archive:
            entries = archive.infolist()
            expected = {name + '/' + k: h for k, h in source_files(repo / 'skills' / name).items()}
            names = [i.filename for i in entries]
            if len(set(names)) != len(names) or set(names) != set(expected):
                errors.append(name + ': archive/source contents differ')
            for entry in entries:
                member = PurePosixPath(entry.filename)
                if member.is_absolute() or '..' in member.parts or not member.parts or member.parts[0] != name:
                    errors.append(name + ': unsafe archive path'); continue
                if digest(archive.read(entry)) != expected.get(entry.filename):
                    errors.append(name + ': source/archive content mismatch: ' + entry.filename)
            if not errors:
                scratch = repo / '.run/sdk-skills/extraction-checks'
                scratch.mkdir(parents=True, exist_ok=True)
                with tempfile.TemporaryDirectory(prefix=name + '-', dir=scratch) as temporary:
                    destination = Path(temporary)
                    for entry in entries:
                        target = destination / entry.filename
                        target.parent.mkdir(parents=True, exist_ok=True)
                        target.write_bytes(archive.read(entry))
                    extracted = destination / name
                    if source_files(extracted) != source_files(repo / 'skills' / name):
                        errors.append(name + ': extracted tree differs from canonical source')
                    findings, _ = validate_skill(extracted, name, doc_helpers(ROOT), manifest['skills'][name].get('packageSha256'))
                    errors.extend(name + ': extracted validation: ' + x for x in findings)
    return errors

def fetch(repo, package_dir):
    manifest = read_json(repo / 'skills/release-manifest.json')
    results = []
    for item in manifest['packageInputs']:
        url = item['archiveUrl']
        if not url.startswith(('https://registry.npmjs.org/', 'https://pub.dev/')):
            raise ValueError('unapproved public registry origin')
        destination = package_dir / item['kind'] / item['version']
        extracted = destination / 'extracted'
        if extracted.exists() and any(extracted.iterdir()):
            raise ValueError('package extraction must be fresh/empty; use a new --package-dir')
        with urllib.request.urlopen(url, timeout=45) as response:
            if not response.geturl().startswith(('https://registry.npmjs.org/', 'https://pub.dev/')):
                raise ValueError('unapproved registry redirect origin')
            blob = response.read(25_000_001)
        if len(blob) > 25_000_000 or digest(blob) != item['archiveSha256']:
            raise ValueError('published archive mismatch')
        destination.mkdir(parents=True, exist_ok=True)
        (destination / 'package.tgz').write_bytes(blob)
        extracted.mkdir(exist_ok=True)
        with tarfile.open(fileobj=io.BytesIO(blob), mode='r:gz') as archive:
            entries = archive.getmembers()
            if len(entries) > 5000 or sum(e.size for e in entries) > 30_000_000:
                raise ValueError('package expansion budget exceeded')
            for entry in entries:
                member = PurePosixPath(entry.name)
                if member.is_absolute() or '..' in member.parts or entry.issym() or entry.islnk():
                    raise ValueError('unsafe package member')
                if entry.isfile():
                    target = extracted / member; target.parent.mkdir(parents=True, exist_ok=True)
                    target.write_bytes(archive.extractfile(entry).read())
        results.append({'kind': item['kind'], 'version': item['version'], 'digestVerified': True})
    return results

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('command', choices=('validate', 'pack', 'verify-dist', 'fetch'))
    parser.add_argument('--package-dir', type=Path, default=ROOT / '.run/sdk-skills/packages')
    args = parser.parse_args()
    try:
        if args.command == 'fetch':
            result = {'fetched': fetch(ROOT, args.package_dir)}
        elif args.command == 'verify-dist':
            result = {'errors': verify_dist(ROOT)}
        else:
            result = validate(ROOT, args.package_dir)
            if args.command == 'pack' and not result['errors']:
                result['distributions'] = pack(ROOT, result)
        print(json.dumps(result, indent=2))
        return 1 if result.get('errors') else 0
    except (OSError, ValueError, KeyError, TypeError) as exc:
        print(json.dumps({'errors': [type(exc).__name__ + ': ' + str(exc)]}))
        return 1

if __name__ == '__main__':
    raise SystemExit(main())
