"""Read-only tests against the checked-out Go registrars and in-memory mutations."""
from collections import Counter
from pathlib import Path
import sys
import unittest
from unittest.mock import patch

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
import management_backend as mgmt  # noqa: E402

BACKEND = HERE.parents[2] / 'backend'


class ManagementInventory(unittest.TestCase):
    def mutate(self, file, old, new):
        target = BACKEND / file
        text = target.read_text()
        self.assertIn(old, text)
        original = Path.read_text

        def read(path):
            return text.replace(old, new, 1) if path == target else original(path)

        with patch.object(Path, 'read_text', read):
            return mgmt.extract(BACKEND)

    def test_public_only(self):
        result = mgmt.extract(BACKEND)
        self.assertEqual(result['failures'], [])
        routes = result['routes']
        self.assertEqual(Counter(r['method'] for r in routes), dict(GET=20, POST=21, PUT=3, DELETE=4, PATCH=1))
        self.assertEqual(set(result['reached']), {'backend/' + f for f in
                         (mgmt.AUTH, mgmt.API, mgmt.RESOURCES, mgmt.HISTORY)})
        paths = {(r['method'], r['path']) for r in routes}
        self.assertEqual(len(paths), 49)
        self.assertIn(('POST', mgmt.BASE + '/token'), paths)
        for suffix in ('/configuration/export', '/audit', '/security/would-deny/summary'):
            self.assertIn(('GET', mgmt.PROJECT + suffix), paths)
        self.assertIn(('PATCH', mgmt.PROJECT + '/database/indexes/:id/ttl'), paths)
        for route in routes:
            self.assertFalse(route['websocket'])
            self.assertTrue(route['path'].startswith(mgmt.BASE + '/'))
            self.assertNotIn('/confirm', route['path'])
            file, line = route['source'].split(':')
            self.assertRegex((BACKEND.parent / file).read_text().splitlines()[int(line)-1],
                             r'^\s*[gb]\.\w+\(')

    def test_new_literal_table_member_discovered(self):
        result = self.mutate(mgmt.RESOURCES, '{"POST", "/database/collections"}',
                             '{"POST", "/extra/:id"}, {"POST", "/database/collections"}')
        self.assertEqual(result['failures'], [])
        self.assertIn(('POST', mgmt.PROJECT + '/extra/:id'),
                      [(r['method'], r['path']) for r in result['routes']])

    def test_reject_unresolved_or_disconnected_registration(self):
        for file, old, new in [
            ('cmd/api/main.go', 'registerManagement(app, api', 'registerManagement(api, app'),
            ('cmd/api/management.go', 'identity.Register(app, api)', '// identity.Register(app, api)'),
            ('cmd/api/management.go', 'management.Register(app, api', 'management.Register(api, app'),
            (mgmt.AUTH, 'b.Post("/token"', 'b.Post(dynamic'),
            (mgmt.AUTH, 'b.Post("/token"', 'b.Post("/revoke"'),
            (mgmt.API, 'registerHistory(g, s, scoped)', ''),
            (mgmt.API, 'registerResources(g, s, auth, scoped)', 'registerNew(g, s, auth, scoped)'),
            (mgmt.API, 'g := root.Group', 'g := dashboard.Group'),
            (mgmt.API, 'registerHistory(g, s, scoped)', 'registerHistory(g, s, scoped)\n\tg.Mount(extra)'),
            (mgmt.API, 'registerHistory(g, s, scoped)', 'registerHistory(g, s, scoped)\n\tother := g'),
            (mgmt.RESOURCES, 'g.Add(route.method', 'g.Add("GET"'),
            (mgmt.RESOURCES, '{"POST", "/database/collections"}', '{method, "/database/collections"}'),
            (mgmt.HISTORY, 'g.Get(route.path', 'g.Get(other.path'),
        ]:
            with self.subTest(file=file, replacement=new):
                result = self.mutate(file, old, new)
                self.assertTrue(result['failures'])
                self.assertEqual(result['routes'], [])

    def test_extra_file_registrations_fail_closed(self):
        for name in (mgmt.AUTH, mgmt.API, mgmt.RESOURCES, mgmt.HISTORY):
            for extra in ('other.Group("/v1/unrelated")', 'g.Get("/v1/management", handler)',
                          'g.Get("/other", handler)', 'other.Post(`/v1/new`, handler)'):
                with self.subTest(file=name, extra=extra):
                    old = (BACKEND / name).read_text()
                    result = self.mutate(name, old, old + '\nfunc extra() { ' + extra + ' }\n')
                    self.assertTrue(result['failures'])
                    self.assertEqual(result['routes'], [])


if __name__ == '__main__':
    unittest.main()
