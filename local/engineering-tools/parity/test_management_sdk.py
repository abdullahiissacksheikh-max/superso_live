"""Offline source mutations for management dispatch inventory."""
from pathlib import Path
import sys
import unittest
from unittest.mock import patch

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
import management_sdk  # noqa: E402

ROOT = HERE.parents[2]


class ManagementSdkTest(unittest.TestCase):
    def changed(self, sdk, old, new, transport=False):
        path = ROOT / management_sdk.CLIENTS[sdk]
        if transport:
            path = path.with_name('transport' + path.suffix)
        read = Path.read_text
        original = read(path)
        self.assertIn(old, original)
        changed = original.replace(old, new, 1)

        def mutate(p, **kwargs):
            return changed if p == path else read(p, **kwargs)

        with patch.object(Path, 'read_text', mutate):
            return management_sdk.extract(ROOT)

    def test_full_clients(self):
        result = management_sdk.extract(ROOT)
        self.assertEqual(result['failures'], [])
        keys = {}
        for sdk in management_sdk.CLIENTS:
            keys[sdk] = {(r['method'], r['path']) for r in result[sdk]}
            self.assertEqual(len(keys[sdk]), 49)
            self.assertTrue(all(r['kind'] == 'http' and r['site'] for r in result[sdk]))
            self.assertIn(('PATCH', '/management/projects/:p/database/indexes/:p/ttl'), keys[sdk])
            self.assertIn(('GET', '/management/projects/:p/security/would-deny/summary'), keys[sdk])
            self.assertEqual({k for k in keys[sdk] if not k[1].startswith('/management/projects/:p/')},
                             {('POST', '/management/' + p) for p in ('authorizations', 'token', 'revoke')})
        self.assertEqual(keys['js'], keys['flutter'])

    def test_missing_dynamic_and_duplicate_calls(self):
        for sdk in management_sdk.CLIENTS:
            for old, new in [
                ('.request', '.other'),
                ("'GET'", 'method'),
                ("'/audit'", 'path'),
                ("'/audit'", "'/audit' + suffix"),
                ("'/audit'", "'/configuration'"),
                ("'/revoke'", "'/other'"),
            ]:
                with self.subTest(sdk=sdk, old=old, new=new):
                    self.assertTrue(self.changed(sdk, old, new)['failures'])

    def test_transport_and_scope_drift(self):
        for sdk in management_sdk.CLIENTS:
            for old, new in [('/projects/', '/project/'), ('/management', '/admin'),
                             ('global = false', 'global = true')]:
                with self.subTest(sdk=sdk, new=new):
                    self.assertTrue(self.changed(sdk, old, new, transport=True)['failures'])
        self.assertTrue(self.changed('js', 'false, true);', 'false, false);')['failures'])
        self.assertTrue(self.changed('flutter', 'global: true', 'global: flag')['failures'])

    def test_parameter_drift(self):
        self.assertTrue(self.changed('js', '${id(resourceId)}', '${resourceId}')['failures'])
        self.assertTrue(self.changed('flutter', '${managementId(id)}', '${id}')['failures'])

    def test_literal_parameter_marker_is_rejected(self):
        for sdk, template in [('js', '${id(resourceId)}'), ('flutter', '${managementId(id)}')]:
            with self.subTest(sdk=sdk):
                self.assertTrue(self.changed(sdk, template, ':p')['failures'])

    def test_literal_drift_is_visible_for_backend_comparison(self):
        for sdk in management_sdk.CLIENTS:
            result = self.changed(sdk, "'/audit'", "'/audit-v2'")
            self.assertEqual(result['failures'], [])
            self.assertIn('/management/projects/:p/audit-v2', [r['path'] for r in result[sdk]])


if __name__ == '__main__':
    unittest.main()
