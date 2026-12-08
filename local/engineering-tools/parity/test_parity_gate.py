"""Self-test for the parity gate: python3 parity_gate.py --self-test (or python3 -m unittest)."""
import json
import shutil
import subprocess
import sys
import tempfile
import textwrap
import unittest
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))

import backend_routes  # noqa: E402
import flutter_routes  # noqa: E402
import parity_gate  # noqa: E402

MAIN = '''package main

import (
\txr "superso.io/core/internal/x/routes"
)

func main() {
\tapp := fiber.New()
\tapi := app.Group("/api/v1")
\txr.RegisterAdmin(api, nil)
\txr.RegisterSDK(app, nil)
}
'''
ROUTES = '''package routes

import (
\t"superso.io/core/internal/x/service"
)

// RegisterSDK mounts /v1/x. "/v1/commented" in a comment is ignored.
func RegisterSDK(app *fiber.App, svc any) {
\tapp.Get("/v1/x/ws", read, websocket.New(h.Handle))
\tg := app.Group("/v1/x")
\tg.Get("/", h.List)
\tg.Post("/:id/run", h.Run)
\tfor name, p := range map[string]fiber.Handler{"a": pa, "b": pb} {
\t\tg.Post("/"+name+"/start", p)
\t\tg.Get("/"+name, func(c *fiber.Ctx) error {
\t\t\treturn c.Next()
\t\t}, p)
\t}
\tregister(g, false)
}

func RegisterAdmin(api fiber.Router, svc any) {
\tregister(api.Group("/projects/:projectId/x"), true)
}

func register(m fiber.Router, admin bool) {
\tR := func(hs ...fiber.Handler) []fiber.Handler {
\t\treturn hs
\t}
\tif admin {
\t\tm.Get("/audit", h.Audit)
\t}
\tpp := "/items/:itemId"
\tfor _, a := range service.Actions {
\t\tm.Post(pp+"/"+a, R(h.Act(a))...)
\t}
}
'''
SERVICE = '''package service

const (
\tActOne = "one"
\tActTwo = "two"
)

var Actions = []string{ActOne, ActTwo}
'''


class Normalize(unittest.TestCase):
    def test_normalize(self):
        n = backend_routes.normalize
        self.assertEqual(n('/v1/users/'), '/v1/users')
        self.assertEqual(n('/v1/a/:id/b/:docId?'), '/v1/a/:p/b/:p')
        self.assertEqual(n('/v1/a?x=1'), '/v1/a')
        self.assertEqual(parity_gate.sdk_route('/media/sessions/:sessionId'), '/v1/media/sessions/:p')


class BackendExtraction(unittest.TestCase):
    def test_fixture_backend(self):
        with tempfile.TemporaryDirectory() as tmp:
            be = Path(tmp) / 'backend'
            for rel, text in {'cmd/api/main.go': MAIN, 'internal/x/routes/r.go': ROUTES,
                              'internal/x/service/s.go': SERVICE,
                              'internal/y/stray.go': 'package y\nfunc F(app any) { app.Get("/v1/stray", h) }\n'}.items():
                (be / rel).parent.mkdir(parents=True, exist_ok=True)
                (be / rel).write_text(text)
            res = backend_routes.extract(be)
            got = {(r['method'], r['path'], r['websocket']) for r in res['routes']}
            self.assertEqual(got, {
                ('GET', '/v1/x/ws', True), ('GET', '/v1/x', False), ('POST', '/v1/x/:p/run', False),
                ('POST', '/v1/x/a/start', False), ('GET', '/v1/x/a', False),
                ('POST', '/v1/x/b/start', False), ('GET', '/v1/x/b', False),
                ('POST', '/v1/x/items/:p/one', False), ('POST', '/v1/x/items/:p/two', False),
            })  # no /audit (admin-only), no /api/v1 dashboard routes
            self.assertEqual(res['unreached_files'], ['backend/internal/y/stray.go'])


def rows(*routes, kind='http'):
    return {(m, p): {'kinds': {kind}, 'sites': {'s:1'}, 'operations': set()} for m, p in routes}


class Compare(unittest.TestCase):
    def ex(self, status='approved', diffs=('backend_minus_js', 'backend_minus_flutter')):
        return {'route_exceptions': [{'method': 'POST', 'path': '/v1/hook', 'diffs': list(diffs),
                                      'disposition': 'webhook', 'reason': 'r', 'status': status}],
                'dynamic_url_exceptions': [{'sdk': 'flutter', 'operation': 'F.dl', 'expression': 'Uri.parse(x)',
                                            'disposition': 'dynamic-cdn', 'reason': 'r', 'status': 'approved'}]}

    def run_cmp(self, ex, js_extra=(), fl_dyn=None):
        b = rows(('GET', '/v1/a'), ('POST', '/v1/hook'))
        j = rows(('GET', '/v1/a'), *js_extra)
        f = rows(('GET', '/v1/a'))
        dyn = fl_dyn if fl_dyn is not None else [{'method': 'GET', 'expression': 'Uri.parse(x)', 'site': 'f:1', 'operation': 'F.dl'}]
        return parity_gate.compare(b, j, f, ex, [], dyn)

    def test_approved_exception_passes(self):
        self.assertEqual(self.run_cmp(self.ex())['failures'], [])

    def test_pending_exception_still_fails(self):
        fails = self.run_cmp(self.ex(status='pending-owner-decision'))['failures']
        self.assertEqual({f['type'] for f in fails}, {'unexplained-difference'})
        self.assertTrue(all('pending_exception' in f for f in fails))

    def test_unexplained_and_sdk_only_route_fail(self):
        fails = self.run_cmp(self.ex(), js_extra=[('GET', '/v1/missing')])['failures']
        diffs = {f['diff'] for f in fails if f['type'] == 'unexplained-difference'}
        self.assertEqual(diffs, {'js_minus_flutter', 'js_minus_backend'})

    def test_stale_exception_fails(self):
        ex = self.ex()
        ex['route_exceptions'].append({'method': 'GET', 'path': '/v1/gone', 'diffs': ['backend_minus_js'],
                                       'disposition': 'x', 'reason': 'r', 'status': 'approved'})
        fails = self.run_cmp(ex, fl_dyn=[])['failures']
        self.assertEqual(sorted(f['type'] for f in fails), ['stale-exception', 'stale-exception'])

    def test_unexplained_dynamic_url_fails(self):
        dyn = [{'method': 'GET', 'expression': 'Uri.parse(other)', 'site': 'f:2', 'operation': 'F.other'}]
        types = sorted(f['type'] for f in self.run_cmp(self.ex(), fl_dyn=dyn)['failures'])
        self.assertEqual(types, ['stale-exception', 'unexplained-dynamic-url'])

    def test_websocket_mismatch(self):
        b = rows(('GET', '/v1/ws'))
        j = rows(('GET', '/v1/ws'), kind='websocket')
        res = parity_gate.compare(b, j, dict(j), {'route_exceptions': [], 'dynamic_url_exceptions': []}, [], [])
        self.assertEqual({f['type'] for f in res['failures']}, {'transport-mismatch'})


DART = """
String _p(String id, [String suffix = '']) => '/things/${encodeSegment(id)}$suffix';

abstract class Base {
  const Base(this._client, this.basePath, {this.x});
  final String basePath;
  Future<void> start() => _client.post<void>('$basePath/start');
}
class GoogleBase extends Base {
  const GoogleBase(SupersoHttpClient client) : super(client, '/auth/google');
}
class M {
  Future<void> a(String id) => _act(id, 'approve');
  Future<void> b(String id) => _act(id, 'reject');
  Future<void> _act(String id, String action) {
    return _client.post<void>(_p(id, '/$action'));
  }
}
"""


class FlutterResolution(unittest.TestCase):
    def test_helpers_wrappers_fields(self):
        with tempfile.TemporaryDirectory() as tmp:
            sdk = Path(tmp)
            (sdk / 'lib/src').mkdir(parents=True)
            (sdk / 'lib/src/m.dart').write_text(DART)
            f = 'lib/src/m.dart'
            line = lambda needle: next(i + 1 for i, l in enumerate(DART.split('\n')) if needle in l)  # noqa: E731
            inv = {
                'http-dispatches': [
                    {'file': f, 'line': line("_client.post<void>(_p("), 'owner': 'M', 'operation': '_act',
                     'method': 'POST', 'pathExpression': "_p(id, '/$action')"},
                    {'file': f, 'line': line("'$basePath/start'"), 'owner': 'Base', 'operation': 'start',
                     'method': 'POST', 'pathExpression': "'$basePath/start'"},
                    {'file': f, 'line': 1, 'owner': 'M', 'operation': 'dl', 'method': 'GET',
                     'pathExpression': 'Uri.parse(u)', 'transport': 'absolute URL through package:http'},
                ],
                'dispatch-helper-calls': [
                    {'file': f, 'line': line("'approve'"), 'owner': 'M', 'operation': 'a', 'callee': '_act', 'arguments': ['id', "'approve'"]},
                    {'file': f, 'line': line("'reject'"), 'owner': 'M', 'operation': 'b', 'callee': '_act', 'arguments': ['id', "'reject'"]},
                ],
                'transport-sites': [],
            }
            res = flutter_routes.extract(sdk, None, inventory=inv)
            self.assertEqual(res['unresolved'], [])
            self.assertEqual(sorted((r['method'], r['path']) for r in res['routes']),
                             [('POST', '/auth/google/start'), ('POST', '/things/:p/approve'), ('POST', '/things/:p/reject')])
            self.assertEqual(len(res['dynamic']), 1)


TS = """
import { seg } from './u.js';
export function itemPath(id: string, suffix = ''): string { return `/items/${seg(id)}${suffix}`; }
export class Mod {
  constructor(private client: any) {}
  async get(id: string) { return this.client.get(itemPath(id)); }
  async approve(id: string) { return this.act(id, 'approve'); }
  async reject(id: string) { return this.act(id, 'reject'); }
  private async act(id: string, action: string) { return this.client.post(itemPath(id, `/${action}`), {}); }
  url() { const u = this.client.resolveUrl('/realtime'); return u.replace(/^http/, 'ws'); }
}
"""


class JsExtraction(unittest.TestCase):
    def test_fixture_ts(self):
        ts = HERE.parents[2] / 'supersosdk/node_modules/typescript'
        if not shutil.which('node') or not ts.exists():
            self.skipTest('node or supersosdk typescript not available')
        with tempfile.TemporaryDirectory() as tmp:
            src = Path(tmp) / 'src'
            src.mkdir()
            (src / 'm.ts').write_text(TS)
            out = subprocess.run(['node', str(HERE / 'js_routes.mjs'), str(src), str(ts)], capture_output=True, text=True, check=True)
            res = json.loads(out.stdout)
            self.assertEqual(res['unresolved'], [])
            self.assertEqual(sorted({(r['method'], r['path'], r['kind']) for r in res['routes']}), [
                ('GET', '/items/:p', 'http'), ('GET', '/realtime', 'websocket'),
                ('POST', '/items/:p/approve', 'http'), ('POST', '/items/:p/reject', 'http')])


if __name__ == '__main__':
    unittest.main()
