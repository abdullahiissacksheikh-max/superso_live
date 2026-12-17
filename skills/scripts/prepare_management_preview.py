"""Prepare portable, unpublished SDK skill directories for an isolated consumer trial."""
import argparse
import hashlib
import json
import tempfile
from io import BytesIO
from pathlib import Path
from zipfile import ZipFile

ROOT = Path(__file__).resolve().parents[2]
SKILLS = ROOT / 'skills'
ORIGINAL_JS = 'c0179f2e04f4c0c8a078658800eed44575689240b68b40002f85cd4c1251f397'
ENFORCEMENT_JS = '3592f0df1155031fc53141c8cd0f8c5a1f6f69205b2d8ba2bc4a108952663be8'
ENFORCEMENT_DART = '89110a466d94fdb06b49f3b707ae25750a446351ee2c1e30605ba3c015e49eb0'
SUMMARY_JS = '7b0d8828461400ea7013c19872c4f4ea1e36644be76b8264425f157d69fb7ed1'
SUMMARY_DART = 'd6fc47d226b993e7988c94e090951255bcc172b99534dd2b38278439f59fb8a1'
# Each accepted Dart fingerprint identifies one exact JS archive and its Dart payment API.
CORE_DART = 'af92fedcbd7a82419da2eaef45c5a91d363d5f97d19b33432831bb231e05007d'
CORE_JS = 'b087e54f8b5b43f9bd48a9425d9708559b19b7955aed39b622fe68b89b2e95de'
INTEGRATED_DART = '032d96d1b4ad4c473cb1d4d5b0904a5935a4849d0e15296058c4575c05592681'
INTEGRATED_PUBSPEC = '16728b279f698580772c0e74f3f1e30645d681fa2c54d03ed43e729e3a9052d9'
PAIRED_PACKAGES = {
    INTEGRATED_DART: ('0db86efdd46722305722096be5a5775a226d5668f52e8da7362dad66dc39b92d', True),
    CORE_DART: (CORE_JS, True),
    '85c9fa495234c4050d085873d75dabd5ae1fe1c4717b65fa68589650e2d47138': (ORIGINAL_JS, False),
    'b1bad9ef26741acd4bf8d835e5c2eb24ea3a733633a9d2eb18710003beebc04a': (ORIGINAL_JS, True),
    ENFORCEMENT_DART: (ENFORCEMENT_JS, True),
    SUMMARY_DART: (SUMMARY_JS, True),
}
DART_PUBSPEC = '48c7f996a04c4915d6b4e056a4db229bc933f69e8a5a8fd69838958e5fb0e391'
TOOLING = {
    'superso-sdk': ('supersosdk/examples/management.ts',
                    '73292464b8f3a347eba746970e54d4174d93d4dcbd86ecf34c93f27fcda505ce',
                    'ed2e4a802000ff7f665b16db3b6580c877eabc9a04e9802bc6af5b5e669fbcb8'),
    'superso-flutter-sdk': ('superso_flutter_sdk/example/tool/management.dart',
                            'f92577e742bb1336186479464e543b80f7706794dbb69114e5d07bde7854ff08',
                            '171ac43fd8bbd469432924fa30bfa6b8d1248a58d2d44f8cddd1349d2c2b0cf4'),
}


def digest(data):
    return hashlib.sha256(data).hexdigest()


def bound_file(path, expected):
    if path.is_symlink() or not path.resolve().is_relative_to(ROOT):
        raise ValueError(f'Candidate input outside the permitted source tree: {path.name}')
    data = path.read_bytes()
    if digest(data) != expected:
        raise ValueError(f'Candidate input changed: {path.name}')
    return data


def build(js_archive, dart_package):
    dart_files = sorted((dart_package / 'lib').rglob('*'))
    if any(p.is_symlink() or not p.resolve().is_relative_to(ROOT) for p in dart_files):
        raise ValueError('Dart candidate library boundary changed')
    libraries = {p.relative_to(dart_package).as_posix(): digest(p.read_bytes())
                 for p in dart_files if p.is_file()}
    fingerprint = digest(json.dumps(libraries, sort_keys=True, separators=(',', ':')).encode())
    pubspec = INTEGRATED_PUBSPEC if fingerprint == INTEGRATED_DART else DART_PUBSPEC
    bound_file(dart_package / 'pubspec.yaml', pubspec)
    if len(libraries) != (66 if fingerprint == INTEGRATED_DART else 64 if fingerprint == CORE_DART else 61) or fingerprint not in PAIRED_PACKAGES:
        raise ValueError('Dart candidate library differs from the paired consumer fixture')
    js_hash, has_payment_raw_status = PAIRED_PACKAGES[fingerprint]
    bound_file(js_archive, js_hash)
    guide = (SKILLS / 'candidates/programmable-platform/management.md.in').read_text()
    schema = bound_file(ROOT / 'docs/architecture/infrastructure-v1.schema.json',
                        '95bad2ee7198c324b2527a7f9ffbd30d89f8ddae3df951e4c73b3cf778683e72')
    manifest = json.loads((SKILLS / 'release-manifest.json').read_text())['distributions']
    outputs = {}
    for name, (example_path, example_sha, zip_sha) in TOOLING.items():
        example = bound_file(ROOT / example_path, example_sha)
        archive = SKILLS / 'dist' / f'{name}-v0.7.0-r3.zip'
        if manifest[name]['sha256'] != zip_sha:
            raise ValueError(f'Runtime distribution changed: {name}')
        # Read the verified bytes once. The immutable SHA pins every entry name and body.
        with ZipFile(BytesIO(bound_file(archive, zip_sha))) as z:
            files = {item.filename.removeprefix(name + '/'): z.read(item)
                     for item in z.infolist()}
        inputs = ({'npm_tarball_sha256': js_hash} if name == 'superso-sdk' else
                  {'lib_files': len(libraries), 'lib_sha256': fingerprint, 'pubspec_sha256': pubspec,
                   'lib_hash_algorithm': 'SHA256 compact sorted JSON map of package-relative paths to file SHA256'})
        files['references/infrastructure-v1.schema.json'] = schema
        inputs['configuration_schema_sha256'] = digest(schema)
        if name == 'superso-flutter-sdk' and has_payment_raw_status:
            files['references/payments.md'] += (
                '\n## Candidate purchase and transaction status\n\n'
                'In this candidate, PaymentResult.rawStatus and PaymentTransaction.rawStatus '
                'expose the exact status string from Core, or null when omitted. Treat pending, '
                'timeout and unknown outcomes as unresolved. Grant entitlements only after '
                'verified payment.\n').encode()
        inputs.update(runtime_skill_archive_sha256=zip_sha, example_sha256=example_sha,
                      channel='unpublished local candidate')
        example_name = 'management-example' + Path(example_path).suffix
        if fingerprint in (CORE_DART, INTEGRATED_DART):
            storage = (SKILLS / 'candidates/programmable-platform/storage.md.in').read_bytes()
            inputs['storage_candidate_sha256'] = digest(storage)
            files['references/storage-candidate.md'] = storage
            files['references/storage.md'] = storage + b'\n\n## Prior published reference\n\n' + files['references/storage.md']
        files['candidate-input.json'] = (json.dumps(inputs, indent=2) + '\n').encode()
        files['references/' + example_name] = example
        files['references/management-candidate.md'] = guide.replace('management-example.ext', example_name).encode()
        entry = files['SKILL.md'].decode()
        # Keep the original first-read instruction adjacent to the new candidate guidance.
        frontmatter, body = entry.split('\n---\n', 1)
        frontmatter = frontmatter.replace('description: ', 'description: Unpublished management candidate. ', 1)
        title = body.index('\n# ')
        note = ('\n## Unpublished management candidate\n\nFor the assigned disposable project, '
                'use the [trusted provisioning workflow](references/management-candidate.md) '
                'and the exact candidate package identified in [candidate-input.json](candidate-input.json). '
                'The runtime references below document the published 0.7.0 baseline.\n')
        if fingerprint in (ENFORCEMENT_DART, SUMMARY_DART, CORE_DART, INTEGRATED_DART):
            attribute = 'service_updated_at' if name == 'superso-sdk' else 'serviceUpdatedAt'
            files['references/management-candidate.md'] += (
                f'\nThe enforcement read result exposes per-service UTC timestamps through {attribute}. '
                'An implicit default has a null entry. Older servers may omit the field. '
                'A timestamp describes when the mode was stored. Verify application flows separately.\n').encode()
        if fingerprint in (SUMMARY_DART, CORE_DART, INTEGRATED_DART):
            revision = 'project_revision' if name == 'superso-sdk' else 'projectRevision'
            files['references/management-candidate.md'] += (
                f'\nRead security.wouldDeny.summary with a scoped management client. The result '
                f'includes from, to, {revision}, per-policy totals and coverage limits. Preserve '
                'the project revision as an opaque string. Use the date bounds when reporting '
                'counts. An empty set of counters does not establish which application flows were '
                'tested. Attach separate flow evidence when promoting enforcement.\n').encode()
        if fingerprint in (CORE_DART, INTEGRATED_DART):
            note += ('\nUse the [candidate Storage contract](references/storage-candidate.md) for '
                     'resumable sessions. The embedded published inventories describe the earlier '
                     'release and exclude these additions. Never select packages by version alone.\n')
        files['SKILL.md'] = (frontmatter + '\n---\n' + body[:title] + note + body[title:]).encode()
        files['MANDATORY_INTEGRATION_POLICY.md'] += (
            '\n## Candidate-only trusted provisioning\n\n'
            'The application integration rules above remain mandatory. An assigned engineering runner '
            'can provision the disposable candidate project using the separate official management '
            'entrypoint and its scoped grant. For candidate-only management methods, verify the '
            'contract against the RC package pinned in [candidate-input.json](candidate-input.json) '
            f'and the [trusted-tool example](references/{example_name}). The published inventories '
            'govern application runtime methods. Read the [candidate workflow](references/management-candidate.md) '
            'before planning changes. Owner approval is a separate operation.\n').encode()
        if fingerprint in (CORE_DART, INTEGRATED_DART):
            policy = files['MANDATORY_INTEGRATION_POLICY.md'].decode()
            policy = policy.replace('The published inventories govern application runtime methods.',
                                    'Published inventories govern released runtime methods.')
            files['MANDATORY_INTEGRATION_POLICY.md'] = (
                '## Unpublished Storage preview only\n\n'
                'For storage.uploads.putPart, complete and abort and the candidate session fields, '
                'verify calls against the exact [paired package](candidate-input.json) and '
                '[Storage guide](references/storage-candidate.md). For these additions only, '
                'that verification replaces published-method and inventory checks below. '
                'All other published integration requirements remain in force.\n\n' + policy
            ).encode()
        if fingerprint == INTEGRATED_DART:
            files['references/integrated.md'] = (SKILLS / 'candidates/programmable-platform/integrated.md.in').read_bytes()
            source = 'supersosdk' if name == 'superso-sdk' else 'superso_flutter_sdk'
            for doc in ('README.md', 'CHANGELOG.md'):
                path = ROOT / source / doc
                if path.resolve() != path or not path.is_file():
                    raise ValueError('SDK documentation must be a regular in-tree file')
            files['references/candidate-readme.md'] = (ROOT / source / 'README.md').read_bytes()
            files['SKILL.md'] = files['SKILL.md'].replace(
                b'description: Unpublished management candidate. ',
                b'description: Unpublished 0.8.0 integration candidate. Historical baseline follows. ', 1)
            files['references/candidate-changelog.md'] = (ROOT / source / 'CHANGELOG.md').read_bytes()
            files['SKILL.md'] += b'\nRead the [0.8.0 candidate changes](references/integrated.md), [package README](references/candidate-readme.md) and [changelog](references/candidate-changelog.md).\n'
            files['MANDATORY_INTEGRATION_POLICY.md'] = (
                b'## Unpublished 0.8.0 candidate only\n\nFor new or changed APIs, the paired package declarations and '
                b'[candidate guide](references/integrated.md) control. Do not apply candidate changes to published clients. '
                b'Preserve authorization and application versus trusted-tool separation.\n\n' +
                files['MANDATORY_INTEGRATION_POLICY.md'])
        outputs[name] = files
    scratch = ROOT / '.run/sdk-skills'
    if scratch.resolve() != scratch:
        raise ValueError('Candidate output root crosses a symlink')
    scratch.mkdir(parents=True, exist_ok=True)
    result = Path(tempfile.mkdtemp(prefix='portable-management-', dir=scratch))
    for name, files in outputs.items():
        for relative, data in files.items():
            target = result / name / relative
            target.parent.mkdir(parents=True, exist_ok=True)
            with target.open('xb') as stream:
                stream.write(data)
    return result


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--js-archive', type=Path, required=True)
    parser.add_argument('--dart-package', type=Path, required=True)
    args = parser.parse_args()
    print(build(args.js_archive, args.dart_package))
