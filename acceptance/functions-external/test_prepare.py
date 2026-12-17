"""Synthetic owned archives only; no SDK/build/device/network commands."""
import contextlib
import gzip
import importlib.util
import io
import json
import os
from pathlib import Path
import stat
import sys
import tarfile
import tempfile
import unittest
from unittest import mock

MODULE_PATH = Path(__file__).with_name('prepare.py')
spec = importlib.util.spec_from_file_location('candidate_preparer', MODULE_PATH)
p = importlib.util.module_from_spec(spec)
sys.modules[spec.name] = p
spec.loader.exec_module(p)


def packed(entries, fmt=tarfile.USTAR_FORMAT):
    stream = io.BytesIO()
    with tarfile.open(fileobj=stream, mode='w', format=fmt) as archive:
        for name, data, kind in entries:
            item = tarfile.TarInfo(name)
            item.type = kind
            item.mode = 0o7777
            item.uid = 999
            item.gid = 999
            item.mtime = 0
            item.linkname = 'outside'
            item.size = len(data) if kind == tarfile.REGTYPE else 0
            archive.addfile(item, io.BytesIO(data) if kind == tarfile.REGTYPE else None)
    return gzip.compress(stream.getvalue(), mtime=0)


def npm(extra=()):
    return packed([('package/package.json', b'{"name":"supersosdk","version":"0.5.2"}', tarfile.REGTYPE)] + list(extra))


def flutter(extra=()):
    return packed([('pubspec.yaml', b'name: superso_flutter_sdk\nversion: 0.7.0\n', tarfile.REGTYPE),
                   ('lib/main.dart', b'// static synthetic candidate, never executed\n', tarfile.REGTYPE)] + list(extra))


def pax_record(value=b'1234567890.123456789', key=b'mtime'):
    body = key + b'=' + value + b'\n'
    n = len(body) + 2
    while n != len(str(n)) + 1 + len(body):
        n = len(str(n)) + 1 + len(body)
    return str(n).encode() + b' ' + body


def pax_block(payload, name='././@PaxHeader', kind=tarfile.XHDTYPE):
    carrier = tarfile.TarInfo(name)
    carrier.type = kind
    carrier.size = len(payload)
    header = carrier.tobuf(format=tarfile.USTAR_FORMAT, encoding='utf-8')
    return header + payload + bytes((-len(payload)) % 512)


def with_pax(payload=None, base=None, carrier='././@PaxHeader'):
    raw = gzip.decompress(flutter() if base is None else base)
    out = bytearray()
    offset = 0
    while raw[offset:offset + 512] != bytes(512):
        info = tarfile.TarInfo.frombuf(raw[offset:offset + 512], 'utf-8', 'strict')
        end = offset + 512 + ((info.size + 511) // 512) * 512
        out.extend(pax_block(pax_record() if payload is None else payload, carrier))
        out.extend(raw[offset:end])
        offset = end
    out.extend(raw[offset:])
    return gzip.compress(bytes(out), mtime=0)


class PreparerTests(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(prefix='sdk-preparer-synthetic-')
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        (self.root / '.run/functions').mkdir(parents=True)
        (self.root / 'inputs').mkdir()
        (self.root / 'inputs/npm.tgz').write_bytes(npm())
        (self.root / 'inputs/flutter.tgz').write_bytes(flutter())
        source = self.root / 'acceptance/functions-external'
        for name in p.CONSUMERS:
            path = source / name
            path.parent.mkdir(parents=True, exist_ok=True)
            path.write_bytes(b'{"private":true,"dependencies":{"react":"synthetic"}}' if name == 'react/package.json' else b'// synthetic consumer\n')

    def plan(self, output='.run/functions/fresh'):
        return p.make_plan(self.root, 'inputs/npm.tgz', 'inputs/flutter.tgz', output)

    def snapshot(self):
        return {str(q.relative_to(self.root)): (stat.S_IMODE(q.lstat().st_mode), q.read_bytes() if q.is_file() and not q.is_symlink() else None)
                for q in self.root.rglob('*')}

    def test_import_has_no_actions(self):
        with mock.patch('os.mkdir', side_effect=AssertionError('write')), mock.patch('builtins.print') as printed:
            s = importlib.util.spec_from_file_location('preparer_import_fixture', MODULE_PATH)
            m = importlib.util.module_from_spec(s)
            sys.modules[s.name] = m
            self.addCleanup(sys.modules.pop, s.name, None)
            s.loader.exec_module(m)
            printed.assert_not_called()
        self.assertNotIn('subprocess', p.__dict__)

    def test_default_plan_creates_nothing(self):
        before = self.snapshot()
        plan = self.plan()
        self.assertEqual(before, self.snapshot())
        self.assertFalse((self.root / '.run/functions/fresh').exists())
        self.assertEqual(plan.manifest['packages']['npm']['version'], '0.5.2')
        self.assertEqual(plan.manifest['packages']['flutter']['version'], '0.7.0')

    def test_apply_exact_artifacts_relative_dependencies_and_modes(self):
        plan = self.plan()
        p.apply(plan)
        out = self.root / '.run/functions/fresh'
        self.assertEqual((out / 'archives/npm-candidate.tgz').read_bytes(), (self.root / 'inputs/npm.tgz').read_bytes())
        self.assertEqual((out / 'archives/flutter-candidate.tar.gz').read_bytes(), (self.root / 'inputs/flutter.tgz').read_bytes())
        self.assertEqual(json.loads((out / 'react/package.json').read_text())['dependencies']['supersosdk'], 'file:../archives/npm-candidate.tgz')
        self.assertIn('path: ../flutter-package', (out / 'flutter-app/pubspec.yaml').read_text())
        self.assertIn('publish_to: none', (out / 'flutter-app/pubspec.yaml').read_text())
        self.assertFalse((out / 'flutter-app/android').exists())
        self.assertEqual((out / '.functions-sdk-staged').read_text().strip(), p.sha((out / 'staging-manifest.json').read_bytes()))
        for q in out.rglob('*'):
            self.assertEqual(stat.S_IMODE(q.stat().st_mode), 0o700 if q.is_dir() else 0o600 if q.name == '.functions-sdk-staged' else 0o644)
        manifest = (out / 'staging-manifest.json').read_text()
        self.assertNotIn(str(self.root), manifest)
        self.assertNotIn('mtime', manifest)

    def test_reproducible_outputs(self):
        first, second = self.plan('.run/functions/one'), self.plan('.run/functions/two')
        self.assertEqual(first.files, second.files)
        self.assertEqual(first.manifest, second.manifest)
        p.apply(first)
        p.apply(second)
        for name in first.files:
            self.assertEqual((self.root / '.run/functions/one' / name).read_bytes(), (self.root / '.run/functions/two' / name).read_bytes())

    def test_existing_destination_never_overwritten(self):
        plan = self.plan()
        p.apply(plan)
        before = self.snapshot()
        with self.assertRaises((p.SafetyError, OSError)):
            self.plan()
        with self.assertRaises(FileExistsError):
            p.apply(plan)
        self.assertEqual(before, self.snapshot())

    def test_output_scope_and_input_symlinks(self):
        for name in ['outside', '.run/functions/../escape', '.run/functions/a/b', '.run/functions/.hidden', '.run/functions/a\\b']:
            with self.subTest(name=name), self.assertRaises(p.SafetyError):
                self.plan(name)
        (self.root / 'inputs/link.tgz').symlink_to(self.root / 'inputs/npm.tgz')
        with self.assertRaises(OSError):
            p.make_plan(self.root, 'inputs/link.tgz', 'inputs/flutter.tgz', '.run/functions/fresh')
        (self.root / 'linkdir').symlink_to(self.root / 'inputs', target_is_directory=True)
        with self.assertRaises(OSError):
            p.make_plan(self.root, 'linkdir/npm.tgz', 'inputs/flutter.tgz', '.run/functions/fresh')
        with self.assertRaises(p.SafetyError):
            p.make_plan(self.root, '/outside/npm.tgz', 'inputs/flutter.tgz', '.run/functions/fresh')

    def test_output_parent_symlink_and_existing_link_denied(self):
        (self.root / '.run/functions/link').symlink_to(self.root / 'inputs')
        with self.assertRaises(p.SafetyError):
            self.plan('.run/functions/link')
        # A separately owned empty worktree demonstrates the actual parent walk.
        with tempfile.TemporaryDirectory(prefix='sdk-preparer-parent-') as other:
            fake = Path(other)
            (fake / '.run').mkdir()
            (fake / '.run/functions').symlink_to(self.root / '.run/functions')
            with self.assertRaises(OSError):
                p.make_plan(fake, 'inputs/npm.tgz', 'inputs/flutter.tgz', '.run/functions/fresh')

    def test_world_writable_ancestors_denied(self):
        (self.root / 'inputs').chmod(0o777)
        try:
            with self.assertRaises(p.SafetyError):
                self.plan()
        finally:
            (self.root / 'inputs').chmod(0o755)

    def test_apply_failure_has_no_accepted_marker(self):
        plan = self.plan()
        original = os.fsync
        count = 0
        def fail(fd):
            nonlocal count
            count += 1
            if count == 2:
                raise OSError('synthetic disk failure')
            return original(fd)
        with mock.patch.object(os, 'fsync', side_effect=fail), self.assertRaises(OSError):
            p.apply(plan)
        self.assertFalse((self.root / '.run/functions/fresh/.functions-sdk-staged').exists())
        with self.assertRaises(p.SafetyError):
            self.plan()

    def test_apply_cancellation_baseexception_retires_marker(self):
        plan = self.plan()
        original = os.fsync
        def fail(fd):
            if stat.S_ISDIR(os.fstat(fd).st_mode):
                raise KeyboardInterrupt()
            return original(fd)
        with mock.patch.object(os, 'fsync', side_effect=fail), self.assertRaises(KeyboardInterrupt):
            p.apply(plan)
        self.assertFalse((self.root / '.run/functions/fresh/.functions-sdk-staged').exists())

    def test_invalid_plan_leaves_no_output(self):
        (self.root / 'inputs/npm.tgz').write_bytes(b'not a candidate archive')
        before = self.snapshot()
        with self.assertRaises(p.SafetyError):
            self.plan()
        self.assertEqual(before, self.snapshot())

    def test_combined_content_limit(self):
        # Each synthetic archive fits this lowered boundary independently; their
        # combined staged package content does not.
        npm_size = sum(len(v) for v in p.archive(npm(), 'npm').files.values())
        flutter_size = sum(len(v) for v in p.archive(flutter(), 'flutter').files.values())
        limit = max(npm_size, flutter_size)
        with mock.patch.object(p, 'CONTENT', limit), self.assertRaisesRegex(p.SafetyError, 'CONTENT_LIMIT'):
            self.plan()

    def test_approved_limits(self):
        self.assertEqual(p.LIMITS, dict(compressed=16 << 20, expanded=128 << 20, content=64 << 20, entries=10000, file=8 << 20, path_bytes=1024, depth=20,
                                      json_depth=64, json_nodes=40000, json_number_chars=1024,
                                      flutter_pax_header=1024, flutter_pax_total=1 << 20, flutter_pax_value=64))

    def test_flutter_pax_inert_before_files_and_directories(self):
        base = flutter([('lib/sub/', b'', tarfile.DIRTYPE)])
        data = with_pax(base=base)
        plain = p.archive(base, 'flutter')
        extended = p.archive(data, 'flutter')
        self.assertEqual(plain.files, extended.files)
        self.assertEqual(extended.data, data)
        self.assertEqual(extended.package_version, '0.7.0')
        (self.root / 'inputs/flutter.tgz').write_bytes(data)
        plan = self.plan()
        p.apply(plan)
        out = self.root / '.run/functions/fresh'
        self.assertEqual((out / 'archives/flutter-candidate.tar.gz').read_bytes(), data)
        self.assertEqual((out / 'flutter-package/lib/main.dart').read_bytes(), plain.files['lib/main.dart'])
        self.assertEqual(stat.S_IMODE((out / 'flutter-package/lib/main.dart').stat().st_mode), 0o644)
        self.assertFalse(any('@PaxHeader' in str(q) for q in out.rglob('*')))
        self.assertNotIn('1234567890.123456789', (out / 'staging-manifest.json').read_text())

    def test_pax_keys_and_types_remain_closed(self):
        for key in [b'path', b'linkpath', b'size', b'uid', b'gid', b'mode', b'atime', b'GNU.sparse.map', b'SCHILY.xattr.foo']:
            with self.subTest(key=key), self.assertRaises(p.SafetyError):
                p.archive(with_pax(pax_record(b'1', key)), 'flutter')
        for kind in [tarfile.XGLTYPE, tarfile.GNUTYPE_LONGNAME, tarfile.GNUTYPE_LONGLINK, tarfile.GNUTYPE_SPARSE, tarfile.SYMTYPE]:
            data = gzip.compress(pax_block(pax_record(), kind=kind) + gzip.decompress(flutter()), mtime=0)
            with self.subTest(kind=kind), self.assertRaises(p.SafetyError):
                p.archive(data, 'flutter')
        with self.assertRaises(p.SafetyError):
            p.archive(with_pax(base=npm()), 'npm')

    def test_pax_record_grammar_and_value_boundaries(self):
        for value in [b'0', b'-1', b'+1.25', b'9' * 64]:
            self.assertIsNone(p.inert_mtime(pax_record(value)))
        for value in [b'', b'9' * 65, b'1e9', b' 1', b'1 ', b'.1', b'1.', b'1\nmtime=2', b'1\x00', b'\xff']:
            with self.subTest(value=value), self.assertRaises(p.SafetyError):
                p.inert_mtime(pax_record(value))
        valid = pax_record()
        for bad in [b'0' + valid, b'+' + valid, valid[1:], valid[:-1], valid + b' ', valid + pax_record(), b'0001 mtime=1\n', b'9999 mtime=1\n']:
            with self.subTest(length=len(bad)), self.assertRaises(p.SafetyError):
                p.archive(with_pax(bad), 'flutter')

    def test_pax_prefix_order_limits_and_termination(self):
        raw = gzip.decompress(flutter())
        block = pax_block(pax_record())
        with self.assertRaisesRegex(p.SafetyError, 'PAX_CONSECUTIVE'):
            p.archive(gzip.compress(block + block + raw, mtime=0), 'flutter')
        offset = 0
        while raw[offset:offset + 512] != bytes(512):
            info = tarfile.TarInfo.frombuf(raw[offset:offset + 512], 'utf-8', 'strict')
            offset += 512 + ((info.size + 511) // 512) * 512
        with self.assertRaises(p.SafetyError):
            p.archive(gzip.compress(raw[:offset] + block + raw[offset:], mtime=0), 'flutter')
        with self.assertRaisesRegex(p.SafetyError, 'PAX_LIMIT'):
            p.archive(with_pax(b'x' * 1025), 'flutter')
        with mock.patch.object(p, 'PAX_TOTAL', len(pax_record())), self.assertRaisesRegex(p.SafetyError, 'PAX_LIMIT'):
            p.archive(with_pax(), 'flutter')
        with mock.patch.object(p, 'ENTRIES', 2), self.assertRaisesRegex(p.SafetyError, 'ENTRY_LIMIT'):
            p.archive(with_pax(), 'flutter')
        with mock.patch.object(p, 'EXPANDED', 512), mock.patch.object(p, 'inert_mtime', side_effect=AssertionError('extension reached')):
            with self.assertRaisesRegex(p.SafetyError, 'EXPANDED_LIMIT'):
                p.archive(with_pax(), 'flutter')

    def test_pax_carrier_never_relaxes_member_paths(self):
        for carrier in ['', 'a\u200db', 'a\u2028b', 'e\u0301']:
            with self.subTest(carrier=carrier), self.assertRaises(p.SafetyError):
                p.archive(with_pax(carrier=carrier), 'flutter')
        with self.assertRaises(p.SafetyError):
            p.carrier_name('x' * 1025)
        for name in ['../outside', '/absolute', 'lib/a/../b', 'lib//bad', 'lib/a\\b']:
            with self.subTest(name=name), self.assertRaises(p.SafetyError):
                p.archive(with_pax(base=flutter([(name, b'x', tarfile.REGTYPE)])), 'flutter')
        with self.assertRaises(p.SafetyError):
            p.archive(with_pax(base=flutter([('lib/A.dart', b'x', tarfile.REGTYPE), ('lib/a.dart', b'x', tarfile.REGTYPE)])), 'flutter')

    def test_json_predecode_depth_and_node_boundaries(self):
        self.assertIsInstance(p.strict_json(b'[' * 64 + b'0' + b']' * 64), list)
        for data, reason in [(b'[' * 65 + b'0' + b']' * 65, 'JSON_DEPTH'),
                             (b'[' + b','.join([b'0'] * 40000) + b']', 'JSON_NODES')]:
            with mock.patch.object(p.json, 'loads', side_effect=AssertionError('decoder reached')):
                with self.assertRaisesRegex(p.SafetyError, reason):
                    p.strict_json(data)
        self.assertEqual(len(p.strict_json(b'[' + b','.join([b'0'] * 39999) + b']')), 39999)

    def test_json_finite_numbers_and_surrogates(self):
        for data in [b'1e999', b'-1e999', b'NaN', b'Infinity', b'-Infinity',
                     b'{"\\ud800":0}', b'{"x":"\\udfff"}', b'["\\ud800x"]']:
            with self.subTest(data=data), self.assertRaises(p.SafetyError):
                p.strict_json(data)
        self.assertEqual(p.strict_json(b'{"x":"\\ud83d\\ude00"}')['x'], '\U0001f600')
        self.assertEqual(p.strict_json(b'1e308'), 1e308)

    def test_json_numeric_token_bound_and_diagnostics(self):
        self.assertEqual(len(str(p.strict_json(b'9' * 1024))), 1024)
        for data in [b'9' * 1025, b'1e' + b'9' * 1024, b'[{"canary":"\\ud800"}]']:
            with self.subTest(length=len(data)):
                try:
                    p.strict_json(data)
                except p.SafetyError as error:
                    self.assertNotIn('canary', str(error))
                    self.assertLess(len(str(error)), 40)
                else:
                    self.fail('invalid numeric/Unicode JSON accepted')

    def test_decompression_bound_precedes_metadata(self):
        bomb = gzip.compress(b'x' * 4096, mtime=0)
        with mock.patch.object(p, 'EXPANDED', 512), mock.patch.object(tarfile.TarInfo, 'frombuf', side_effect=AssertionError('metadata reached')):
            with self.assertRaisesRegex(p.SafetyError, 'EXPANDED_LIMIT'):
                p.archive(bomb, 'npm')
        with mock.patch.object(p, 'COMPRESSED', 1), self.assertRaisesRegex(p.SafetyError, 'COMPRESSED_LIMIT'):
            p.archive(npm(), 'npm')

    def test_strict_gzip_and_tar_eof(self):
        data = npm()
        for bad in [data[:-1], data + b'junk', data + gzip.compress(b'', mtime=0), b'not gzip', gzip.compress(b'', mtime=0)]:
            with self.subTest(length=len(bad)), self.assertRaises(p.SafetyError):
                p.archive(bad, 'npm')
        raw = gzip.decompress(data)
        for bad in [raw[:-1], raw + b'x' * 512, raw[:1024], bytes(512)]:
            with self.subTest(raw_length=len(bad)), self.assertRaises(p.SafetyError):
                p.archive(gzip.compress(bad, mtime=0), 'npm')

    def test_links_special_extensions_and_sparse_rejected(self):
        for kind in [tarfile.SYMTYPE, tarfile.LNKTYPE, tarfile.CHRTYPE, tarfile.BLKTYPE, tarfile.FIFOTYPE,
                     tarfile.XHDTYPE, tarfile.XGLTYPE, tarfile.GNUTYPE_LONGNAME, tarfile.GNUTYPE_LONGLINK, tarfile.GNUTYPE_SPARSE]:
            with self.subTest(kind=kind), self.assertRaises(p.SafetyError):
                p.archive(npm([('package/unsafe', b'', kind)]), 'npm')
        with self.assertRaises(p.SafetyError):
            p.archive(packed([('package/' + 'x' * 200, b'x', tarfile.REGTYPE)], tarfile.PAX_FORMAT), 'npm')

    def test_traversal_aliases_duplicate_and_collisions(self):
        names = ['/absolute', '../escape', 'package/../escape', 'package//bad', 'package/./bad',
                 'C:/drive', '\\\\server\\share', 'package/a\\b', 'package/a\u200db', 'package/a\u2028b',
                 'package/e\u0301', '/UNC/path']
        for name in names:
            with self.subTest(name=name), self.assertRaises(p.SafetyError):
                p.archive(npm([(name, b'x', tarfile.REGTYPE)]), 'npm')
        for entries in [[('package/a', b'x', tarfile.REGTYPE)] * 2,
                        [('package/A', b'x', tarfile.REGTYPE), ('package/a', b'x', tarfile.REGTYPE)],
                        [('package/A/x', b'x', tarfile.REGTYPE), ('package/a/y', b'y', tarfile.REGTYPE)],
                        [('package/a', b'x', tarfile.REGTYPE), ('package/a/b', b'x', tarfile.REGTYPE)],
                        [('package/a/b', b'x', tarfile.REGTYPE), ('package/a', b'x', tarfile.REGTYPE)]]:
            with self.subTest(entries=entries), self.assertRaises(p.SafetyError):
                p.archive(npm(entries), 'npm')

    def test_entry_content_file_and_path_bounds(self):
        with mock.patch.object(p, 'ENTRIES', 1), self.assertRaisesRegex(p.SafetyError, 'ENTRY_LIMIT'):
            p.archive(npm([('package/a', b'x', tarfile.REGTYPE)]), 'npm')
        with mock.patch.object(p, 'CONTENT', 1), self.assertRaisesRegex(p.SafetyError, 'CONTENT_LIMIT'):
            p.archive(npm(), 'npm')
        with mock.patch.object(p, 'FILE', 1), self.assertRaisesRegex(p.SafetyError, 'FILE_LIMIT'):
            p.archive(npm(), 'npm')
        for name in ['x' * 1025, '/'.join('x' for _ in range(21))]:
            with self.assertRaises(p.SafetyError):
                p.path_parts(name)
        self.assertEqual(len(p.path_parts('/'.join('x' for _ in range(20)))), 20)
        self.assertEqual(p.path_parts('x' * 1024), ('x' * 1024,))

    def test_identity_and_supported_pubspec_subset(self):
        for manifest in [b'{"name":"other","version":"0.5.2"}', b'{"name":"supersosdk","name":"supersosdk","version":"0.5.2"}',
                         b'{"name":"supersosdk","version":NaN}', b'{"name":"supersosdk","version":"../bad"}', b'null']:
            with self.subTest(manifest=manifest), self.assertRaises(p.SafetyError):
                p.archive(packed([('package/package.json', manifest, tarfile.REGTYPE)]), 'npm')
        for manifest in [b'name: other\nversion: 0.7.0\n', b'name: superso_flutter_sdk\nname: superso_flutter_sdk\nversion: 0.7.0\n',
                         b'"name": superso_flutter_sdk\nversion: 0.7.0\n', b'name: &anchor superso_flutter_sdk\nversion: 0.7.0\n',
                         b'name: superso_flutter_sdk\nversion: "0.7.0"\n', b'\xff']:
            with self.subTest(manifest=manifest), self.assertRaises(p.SafetyError):
                p.flutter_identity(manifest)
        self.assertEqual(p.flutter_identity(b'name: superso_flutter_sdk\ndescription: >-\n  synthetic metadata\nversion: 0.7.0\ndependencies:\n  flutter:\n    sdk: flutter\n'), '0.7.0')

    def test_wrong_root_layout_and_unsupported_directory(self):
        for bad in [packed([('package.json', b'{}', tarfile.REGTYPE)]), npm([('outside/', b'', tarfile.DIRTYPE)])]:
            with self.assertRaises(p.SafetyError):
                p.archive(bad, 'npm')
        with self.assertRaises(p.SafetyError):
            p.archive(flutter([('extra/', b'', tarfile.DIRTYPE)]), 'flutter')

    def test_cli_default_is_dryrun_and_errors_redacted(self):
        with mock.patch.object(p, '__file__', str(self.root / 'acceptance/functions-external/prepare.py')):
            output = io.StringIO()
            with contextlib.redirect_stdout(output):
                self.assertEqual(p.main(['--npm-archive', 'inputs/npm.tgz', '--flutter-archive', 'inputs/flutter.tgz', '--output', '.run/functions/fresh']), 0)
            self.assertEqual(json.loads(output.getvalue())['mode'], 'dry-run')
            self.assertFalse((self.root / '.run/functions/fresh').exists())
            output = io.StringIO()
            with contextlib.redirect_stdout(output):
                self.assertEqual(p.main(['--npm-archive', 'inputs/npm.tgz', '--flutter-archive', 'inputs/flutter.tgz', '--output', '.run/functions/fresh', '--apply']), 0)
            self.assertEqual(json.loads(output.getvalue())['mode'], 'staged')
            self.assertTrue((self.root / '.run/functions/fresh/.functions-sdk-staged').is_file())
            output = io.StringIO()
            with contextlib.redirect_stdout(output):
                self.assertEqual(p.main(['--npm-archive', 'inputs/secret-canary', '--flutter-archive', 'inputs/flutter.tgz', '--output', '.run/functions/fresh']), 1)
            self.assertNotIn('secret-canary', output.getvalue())


if __name__ == '__main__':
    unittest.main()
