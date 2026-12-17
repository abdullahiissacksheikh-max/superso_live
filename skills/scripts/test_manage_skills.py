"""Disposable repository-local fixtures for release validation and immutable packaging."""
import importlib.util
import json
import sys
from pathlib import Path
import tempfile
import unittest
import zipfile

ROOT = Path(__file__).resolve().parents[2]
spec = importlib.util.spec_from_file_location('skill_release', Path(__file__).with_name('manage_skills.py'))
tool = importlib.util.module_from_spec(spec); spec.loader.exec_module(tool)
DOC = tool.doc_helpers(ROOT)

class ReleaseChecks(unittest.TestCase):
    def setUp(self):
        parent = ROOT / '.run/sdk-skills/release-tests'; parent.mkdir(parents=True, exist_ok=True)
        self.temp = tempfile.TemporaryDirectory(dir=parent)
        self.root = Path(self.temp.name); self.skills = self.root / 'skills'; self.skills.mkdir()
        self.manifest = {'skills': {}}
        for name in tool.SKILLS:
            folder = self.skills / name; folder.mkdir()
            (folder / 'inventories').mkdir(); (folder / 'references').mkdir(); (folder / 'examples').mkdir()
            (folder / 'SKILL.md').write_text(f'---\nname: {name}\ndescription: Use the synthetic fixture.\n---\n# Fixture\n[Guide](references/guide.md)\n')
            (folder / 'references/guide.md').write_text('# Guide\n[Example](../examples/example.txt)\n')
            (folder / 'examples/example.txt').write_text('synthetic local example\n')
            version = {'skillId': name, 'sdkPackage': 'supersosdk' if name == 'superso-sdk' else 'superso_flutter_sdk', 'sdkVersion': '0.5.2', 'skillRevision': 1, 'releaseStatus': 'candidate', 'status': 'candidate', 'date': '2026-12-07', 'coverageInventoryVersion': 1, 'packageSha256': 'synthetic-digest'}
            (folder / 'VERSION.json').write_text(json.dumps(version))
            row = {k: 'documented fixture' for k in tool.REQUIRED}
            row.update(id='Example.run', signature='run(): void', reference='references/guide.md', example='examples/example.txt', endpointIds=['one'])
            coverage = {'sdkVersion': '0.5.2', 'skillRevision': 1, 'methods': [row], 'endpoints': [{'id': 'one', 'method': 'POST', 'path': '/example', 'classification': 'synthetic', 'methodIds': ['Example.run']}], 'examples': [{'path': 'examples/example.txt', 'status': 'synthetic', 'evidence': 'references/guide.md'}]}
            (folder / 'inventories/coverage-manifest.json').write_text(json.dumps(coverage))
            files = tool.source_files(folder)
            version['checksum'] = {'value': tool.digest(''.join(files[n] + '  ' + n + '\n' for n in sorted(files) if n != 'VERSION.json').encode())}
            (folder / 'VERSION.json').write_text(json.dumps(version))
            self.manifest['skills'][name] = {'sdkVersion': '0.5.2', 'skillRevision': 1}
        self.write_manifest()
    def tearDown(self):
        self.temp.cleanup()
    def write_manifest(self):
        (self.skills / 'release-manifest.json').write_text(json.dumps(self.manifest))
    def folder(self):
        return self.skills / 'superso-sdk'
    def check(self):
        return tool.validate_skill(self.folder(), 'superso-sdk', DOC)[0]
    def mutate(self, filename, change):
        path = self.folder() / filename; value = json.loads(path.read_text()); change(value); path.write_text(json.dumps(value))
    def report(self):
        return {'skills': {n: tool.validate_skill(self.skills / n, n, DOC)[1] for n in tool.SKILLS}}
    def test_valid_skill(self):
        self.assertEqual(self.check(), [])
    def test_version_drift(self):
        self.mutate('VERSION.json', lambda d: d.update(sdkVersion='0.5.3'))
        self.assertTrue(any('version mismatch' in e for e in self.check()))
    def test_metadata_wrong_identity(self):
        (self.folder() / 'SKILL.md').write_text('---\nname: wrong\ndescription: Fixture\n---\n')
        self.assertTrue(any('frontmatter' in e for e in self.check()))
    def test_stale_embedded_content_checksum(self):
        (self.folder() / 'examples/example.txt').write_text('changed guide fixture')
        self.assertTrue(any('content checksum mismatch' in e for e in self.check()))
    def test_wrong_version_package_identity(self):
        self.mutate('VERSION.json', lambda d: d.update(skillId='different', sdkPackage='different'))
        errors = self.check()
        self.assertTrue(any('skillId mismatch' in e for e in errors))
        self.assertTrue(any('sdkPackage mismatch' in e for e in errors))
    def test_fetch_rejects_stale_extraction_before_network(self):
        from unittest.mock import patch
        self.manifest['packageInputs'] = [{'kind': 'js', 'version': '0.5.2', 'archiveUrl': 'https://registry.npmjs.org/synthetic.tgz', 'archiveSha256': 'unused'}]
        self.write_manifest()
        existing = self.root / 'packages/js/0.5.2/extracted'; existing.mkdir(parents=True)
        (existing / 'stale.txt').write_text('old package file')
        with patch.object(tool.urllib.request, 'urlopen', side_effect=AssertionError('network must not be called')):
            with self.assertRaisesRegex(ValueError, 'fresh/empty'):
                tool.fetch(self.root, self.root / 'packages')
    def test_missing_public_method_documentation(self):
        self.mutate('inventories/coverage-manifest.json', lambda d: d['methods'][0].pop('signature'))
        self.assertTrue(any('missing contract fields' in e for e in self.check()))
    def test_missing_endpoint_classification(self):
        self.mutate('inventories/coverage-manifest.json', lambda d: d['endpoints'][0].pop('classification'))
        self.assertTrue(any('classification' in e for e in self.check()))
    def test_foreign_endpoint_relationship(self):
        self.mutate('inventories/coverage-manifest.json', lambda d: d['methods'][0].update(endpointIds=['foreign']))
        self.assertTrue(any('unknown endpoint' in e for e in self.check()))
    def test_broken_local_reference(self):
        self.mutate('inventories/coverage-manifest.json', lambda d: d['methods'][0].update(reference='missing.md'))
        self.assertTrue(any('reference/example' in e for e in self.check()))
    def test_broken_anchor(self):
        (self.folder() / 'SKILL.md').write_text((self.folder() / 'SKILL.md').read_text() + '[bad](references/guide.md#absent)\n')
        self.assertTrue(any('broken anchor' in e for e in self.check()))
    def test_private_infrastructure_not_distributed(self):
        (self.folder() / 'examples/example.txt').write_text('host /home/deploy is not portable')
        self.assertTrue(any('private infrastructure' in e for e in self.check()))
    def test_generic_security_scanner_pattern_is_not_private_infrastructure(self):
        self.assertIsNone(tool.PRIVATE.search(r'/Users/[^/\s]+/'))
        self.assertIsNotNone(tool.PRIVATE.search('/Users/example-owner/private/project'))
    def test_environment_and_dependency_files_rejected(self):
        for name in ['.env', 'node_modules/private.txt']:
            target = self.folder() / name; target.parent.mkdir(exist_ok=True); target.write_text('synthetic')
            self.assertTrue(any('unexpected distribution file' in e for e in self.check()))
            target.unlink()
    def test_symlink_rejected_without_reading(self):
        (self.folder() / 'foreign.txt').symlink_to('/definitely-not-readable')
        self.assertTrue(any('symlink forbidden' in e for e in self.check()))
    def test_source_fingerprint_detects_changed_contract(self):
        sdk = self.root / 'supersosdk'; (sdk / 'src').mkdir(parents=True)
        (sdk / 'package.json').write_text('{"version":"0.5.2"}')
        source = sdk / 'src/index.ts'; source.write_text('export function before(): void {}')
        before = tool.sdk_fingerprint(self.root, 'js'); source.write_text('export function after(value:string): void {}')
        self.assertNotEqual(before, tool.sdk_fingerprint(self.root, 'js'))
    def test_pack_and_verify_exact_content(self):
        first = tool.pack(self.root, self.report()); self.assertEqual(tool.verify_dist(self.root), [])
        self.assertEqual(first, tool.pack(self.root, self.report()))
    def test_immutable_archive_refuses_changed_source(self):
        tool.pack(self.root, self.report()); (self.folder() / 'examples/example.txt').write_text('changed synthetic example')
        with self.assertRaisesRegex(ValueError, 'immutable archive'):
            tool.pack(self.root, self.report())
    def test_archive_source_mismatch(self):
        tool.pack(self.root, self.report()); (self.folder() / 'examples/example.txt').write_text('changed')
        self.assertTrue(any('mismatch' in e for e in tool.verify_dist(self.root)))
    def test_new_revision_preserves_old_archive_and_checksum_history(self):
        first = tool.pack(self.root, self.report())
        manifest = tool.read_json(self.skills / 'release-manifest.json')
        for name in tool.SKILLS:
            manifest['skills'][name]['skillRevision'] = 2
            for relative in ['VERSION.json', 'inventories/coverage-manifest.json']:
                p = self.skills / name / relative
                d = json.loads(p.read_text()); d['skillRevision'] = 2; p.write_text(json.dumps(d))
            folder = self.skills / name
            v = json.loads((folder / 'VERSION.json').read_text()); files = tool.source_files(folder)
            v['checksum']['value'] = tool.digest(''.join(files[n] + '  ' + n + '\n' for n in sorted(files) if n != 'VERSION.json').encode())
            (folder / 'VERSION.json').write_text(json.dumps(v))
        (self.skills / 'release-manifest.json').write_text(json.dumps(manifest))
        tool.pack(self.root, self.report())
        history = tool.read_json(self.skills / 'release-manifest.json')['releaseHistory']
        self.assertEqual(len(history), 4)
        for old in first.values():
            self.assertEqual(tool.digest((self.root / old['path']).read_bytes()), old['sha256'])
            self.assertIn(old['sha256'], (self.skills / 'dist/SHA256SUMS').read_text())
    def test_archive_checksum_tampering(self):
        outputs = tool.pack(self.root, self.report())
        archive = self.root / outputs['superso-sdk']['path']; archive.write_bytes(b'synthetic invalid archive')
        self.assertTrue(any('checksum mismatch' in e for e in tool.verify_dist(self.root)))
    def test_unsafe_archive_members(self):
        outputs = tool.pack(self.root, self.report()); path = self.root / outputs['superso-sdk']['path']
        with zipfile.ZipFile(path, 'w') as archive:
            archive.writestr('../outside.txt', 'synthetic')
        manifest = tool.read_json(self.skills / 'release-manifest.json')
        manifest['distributions']['superso-sdk']['sha256'] = tool.digest(path.read_bytes())
        (self.skills / 'release-manifest.json').write_text(json.dumps(manifest))
        self.assertTrue(any('unsafe archive' in e for e in tool.verify_dist(self.root)))

class CandidateEntrypointChecks(unittest.TestCase):
    """Parent-tool classification tests, not SDK or generated-skill coverage."""
    def setUp(self):
        parent = ROOT / '.run/sdk-skills/release-tests'
        parent.mkdir(parents=True, exist_ok=True)
        self.temp = tempfile.TemporaryDirectory(dir=parent)
        self.root = Path(self.temp.name)
        self.package = self.root / 'package'
        self.inventory = self.root / 'inventory'
        self.package.mkdir(); self.inventory.mkdir()

    def tearDown(self):
        self.temp.cleanup()

    def file(self, relative, text='synthetic declaration\n'):
        target = self.package / relative
        target.parent.mkdir(parents=True, exist_ok=True)
        target.write_text(text)

    def write(self, name, value):
        (self.inventory / (name + '.json')).write_text(json.dumps(value))

    def js(self, management=True, shared=False):
        for filename in ('dist/index.js', 'dist/index.d.ts', 'dist/runtime.d.ts', 'dist/management.js', 'dist/management.d.ts'):
            self.file(filename)
        manifest = {'name': 'supersosdk', 'version': '0.7.0', 'types': 'dist/index.d.ts', 'main': 'dist/index.js'}
        if management:
            manifest['exports'] = {'.': {'types': './dist/index.d.ts', 'default': './dist/index.js'}, './management': {'types': './dist/management.d.ts', 'default': './dist/management.js'}}
        self.file('package.json', json.dumps(manifest))
        declaration = {'file': 'dist/runtime.d.ts', 'line': 1, 'signature': 'export declare class Runtime {}', 'kind': 'ClassDeclaration', 'members': []}
        self.write('declaration-diagnostics', [])
        self.write('public-exports', [{'name': 'Runtime', 'runtime': 'function', 'declarations': [declaration]}])
        control = {'file': 'dist/management.d.ts', 'line': 1, 'signature': 'export declare class SupersoManagement { plan(): void; }', 'members': [{'name': 'plan', 'signature': 'plan(): void;', 'file': 'dist/management.d.ts', 'line': 1}]}
        self.write('deep-only', [{'name': 'SupersoManagement', 'runtime': 'function', 'declarations': [control]}])
        exports = [{'name': 'SupersoManagement', 'evidence': [{'file': 'dist/management.d.ts', 'line': 1}]}]
        if shared:
            exports.append({'name': 'Runtime', 'evidence': [{'file': 'dist/runtime.d.ts', 'line': 1}]})
        self.write('subpaths', [{'runtime': 'dist/management.js', 'declarations': 'dist/management.d.ts', 'exports': exports}])
        return manifest

    def dart(self, management=True):
        self.file('pubspec.yaml', 'name: superso_flutter_sdk\nversion: 0.7.0\n')
        libraries = []
        declarations = []
        for name in ['Runtime', 'Shared'] + (['Control'] if management else []):
            filename = 'lib/src/' + name.lower() + '.dart'
            self.file(filename)
            declarations.append({'name': name, 'file': filename, 'line': 1, 'kind': 'class', 'signature': 'class ' + name, 'members': []})
            libraries.append({'file': filename, 'entrypoint': False, 'exports': [], 'publicDeclarations': [name], 'exportNamespace': [name]})
        for filename, names in [('lib/superso_flutter_sdk.dart', ['Runtime', 'Shared'])] + ([('lib/superso_management.dart', ['Control', 'Shared'])] if management else []):
            self.file(filename)
            libraries.append({'file': filename, 'entrypoint': True, 'exports': [{'target': 'lib/src/' + name.lower() + '.dart', 'combinators': []} for name in names], 'publicDeclarations': [], 'exportNamespace': sorted(names)})
        self.write('libraries', libraries)
        self.write('public-api', declarations)
        self.write('internal-library-declarations', [])

    def inspect(self, kind='js', name='output'):
        output = self.root / name
        result = tool.candidate_entrypoints(ROOT, kind, self.package, self.inventory, output)
        report = json.loads((output / 'entrypoint-partitions.json').read_text())
        return result, report

    def test_explicit_js_entrypoint_and_raw_members_never_claim_methods(self):
        self.js()
        _, report = self.inspect()
        self.assertEqual(report['counts'], {'runtime': 1, 'trusted-tooling': 1, 'shared': 0})
        self.assertEqual(report['entrypoints'][1]['specifier'], 'supersosdk/management')
        self.assertEqual(report['entrypoints'][1]['exports'][0]['declarations'][0]['members'][0]['name'], 'plan')
        self.assertTrue(any('not a verified callable-method inventory' in x for x in report['limitations']))
        self.assertNotIn('methods', report['counts'])
        self.assertEqual(report['releaseStatus'], 'candidate-inspection-only')

    def test_shared_declaration_identity_and_deterministic_bytes(self):
        self.js(shared=True)
        self.inspect(name='one'); self.inspect(name='two')
        a = (self.root / 'one/entrypoint-partitions.json').read_bytes()
        b = (self.root / 'two/entrypoint-partitions.json').read_bytes()
        self.assertEqual(a, b)
        self.assertEqual(json.loads(a)['counts']['shared'], 1)

    def test_private_file_or_wildcard_does_not_advertise_management(self):
        manifest = self.js(False)
        manifest['exports'] = {'.': {'types': './dist/index.d.ts', 'default': './dist/index.js'}, './*': './*'}
        self.file('package.json', json.dumps(manifest))
        _, report = self.inspect()
        self.assertEqual(len(report['entrypoints']), 1)
        self.assertEqual(report['counts']['trusted-tooling'], 0)

    def test_missing_ambiguous_and_escaping_js_exports_fail_closed(self):
        manifest = self.js()
        manifest['exports']['./management']['types'] = './../escape.d.ts'
        self.file('package.json', json.dumps(manifest))
        with self.assertRaisesRegex(ValueError, 'escapes'):
            self.inspect()
        manifest['exports']['./management']['types'] = './dist/missing.d.ts'
        self.file('package.json', json.dumps(manifest))
        with self.assertRaisesRegex(ValueError, 'missing'):
            self.inspect()
        self.js()
        deep = json.loads((self.inventory / 'deep-only.json').read_text())
        second = json.loads(json.dumps(deep[0])); second['declarations'][0]['signature'] += ' conflicting'
        self.write('deep-only', deep + [second])
        with self.assertRaisesRegex(ValueError, 'ambiguous'):
            self.inspect()

    def test_dart_public_libraries_partition_with_shared_identity(self):
        self.dart()
        _, report = self.inspect('flutter')
        self.assertEqual(report['counts'], {'runtime': 1, 'trusted-tooling': 1, 'shared': 1})
        self.assertEqual(report['entrypoints'][1]['library'], 'lib/superso_management.dart')

    def test_runtime_only_dart_unchanged_and_namespace_ambiguity_denied(self):
        self.dart(False)
        _, report = self.inspect('flutter', 'old')
        self.assertEqual(len(report['entrypoints']), 1)
        self.dart()
        libraries = json.loads((self.inventory / 'libraries.json').read_text())
        libraries[-1]['exportNamespace'].append('Invented')
        self.write('libraries', libraries)
        with self.assertRaisesRegex(ValueError, 'disagrees'):
            self.inspect('flutter')

    def test_dart_requires_public_entrypoint_and_contained_targets(self):
        self.dart()
        libraries = json.loads((self.inventory / 'libraries.json').read_text())
        libraries[-1]['entrypoint'] = False
        self.write('libraries', libraries)
        with self.assertRaisesRegex(ValueError, 'entrypoint'):
            self.inspect('flutter')
        self.dart()
        libraries = json.loads((self.inventory / 'libraries.json').read_text())
        libraries[0]['file'] = '../outside.dart'
        self.write('libraries', libraries)
        with self.assertRaisesRegex(ValueError, 'escapes'):
            self.inspect('flutter')

    def test_reject_output_reuse_protected_paths_symlinks_and_dirty_package(self):
        self.js(); self.inspect()
        with self.assertRaisesRegex(ValueError, 'fresh'):
            self.inspect()
        with self.assertRaisesRegex(ValueError, 'contained'):
            tool.candidate_entrypoints(ROOT, 'js', self.package, self.inventory, ROOT / 'skills/generated')
        (self.package / 'dist/linked.d.ts').symlink_to(self.package / 'dist/index.d.ts')
        with self.assertRaisesRegex(ValueError, 'symlink'):
            self.inspect(name='links')
        (self.package / 'dist/linked.d.ts').unlink()
        self.file('.env.fixture', 'must-not-be-read')
        with self.assertRaisesRegex(ValueError, 'clean package'):
            self.inspect(name='dirty')

    def test_nonrelative_explicit_export_and_declaration_diagnostics_denied(self):
        manifest = self.js()
        manifest['exports']['./management']['default'] = 'dist/management.js'
        self.file('package.json', json.dumps(manifest))
        with self.assertRaisesRegex(ValueError, 'require ./'):
            self.inspect()
        self.js()
        self.write('declaration-diagnostics', [{'code': 123, 'message': 'synthetic'}])
        with self.assertRaisesRegex(ValueError, 'diagnostics'):
            self.inspect()

    def test_dart_conflicting_same_name_exports_are_not_guessed(self):
        self.dart()
        declarations = json.loads((self.inventory / 'public-api.json').read_text())
        declarations[-1]['name'] = 'Shared'
        self.write('public-api', declarations)
        libraries = json.loads((self.inventory / 'libraries.json').read_text())
        libraries[2]['publicDeclarations'] = ['Shared']
        libraries[2]['exportNamespace'] = ['Shared']
        libraries[-1]['exportNamespace'] = ['Shared']
        self.write('libraries', libraries)
        with self.assertRaisesRegex(ValueError, 'ambiguous'):
            self.inspect('flutter')

    def test_candidate_options_never_change_default_commands(self):
        import subprocess
        result = subprocess.run([sys.executable,
            str(ROOT / 'skills/scripts/manage_skills.py'), 'verify-dist', '--kind', 'js'],
            cwd=ROOT, capture_output=True, text=True)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('candidate options require explicit', result.stdout)

    def test_explicit_disabled_or_malformed_root_never_falls_back(self):
        manifest = self.js()
        manifest['types'] = './dist/index.d.ts'
        manifest['main'] = './dist/index.js'
        for index, malformed in enumerate([None, '', [], {}]):
            with self.subTest(root=malformed):
                manifest['exports']['.'] = malformed
                self.file('package.json', json.dumps(manifest))
                with self.assertRaises(ValueError):
                    self.inspect(name='disabled-' + str(index))

    def test_run_boundary_cannot_resolve_outside_synthetic_repository(self):
        repo = self.root / 'authoritative'
        repo.mkdir()
        # Both sides stay inside the real workspace; no external location is
        # created or read. The target is outside only this synthetic repository.
        outside = self.root / 'other-fixture'
        outside.mkdir()
        (repo / '.run').symlink_to(outside, target_is_directory=True)
        with self.assertRaisesRegex(ValueError, 'boundary'):
            tool._candidate_path(repo, outside / 'never-read')

if __name__ == '__main__':
    unittest.main()
