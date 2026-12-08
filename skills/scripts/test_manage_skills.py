"""Disposable repository-local fixtures for release validation and immutable packaging."""
import importlib.util
import json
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

if __name__ == '__main__':
    unittest.main()
