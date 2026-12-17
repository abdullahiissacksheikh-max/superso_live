"""The live protocol comparison may only resolve the exact executed obligations."""
import copy
import json
from pathlib import Path
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parent))
import protocols
from parity_gate import compare


class TestProtocolEvidence(unittest.TestCase):
    def setUp(self):
        package = 'superso.io/core/internal/modules/media/tests'
        self.rows = [{'Action': 'output', 'Test': protocols.STORAGE+'/local',
                      'Output': f'    protocol_clients_test.go:54: PASS protocol-client {lang}\n'}
                     for lang in ('js', 'flutter')]
        self.rows.extend({'Action': 'pass', 'Test': name}
                         for name in sorted(protocols.TESTS))
        self.rows.append({'Action': 'pass'})
        for row in self.rows:
            row['Package'] = package

    def extract(self, rows):
        return protocols.receipts('\n'.join(json.dumps(r) for r in rows).encode())

    def test_receipts(self):
        self.extract(self.rows)
        for i in range(len(self.rows)):
            with self.assertRaises(ValueError):
                self.extract(self.rows[:i]+self.rows[i+1:])
        for change in ({'Action': 'skip'}, {'Action': 'fail'}, {'Package': 'other'}):
            rows = copy.deepcopy(self.rows)
            rows[-1].update(change)
            with self.assertRaises(ValueError):
                self.extract(rows)

    def test_scoped_coverage(self):
        backend = {tuple(route.split()): {'sites': {'fixture'}, 'kinds': {'http'}}
                   for route in protocols.ROUTES}
        backend['GET', '/v1/other'] = {'sites': {'fixture'}, 'kinds': {'http'}}
        entries = [{'method': method, 'path': path, 'diffs': list(protocols.DIFFS),
                    'status': 'pending-owner-decision', 'reason': 'fixture',
                    'disposition': protocols.ROUTES[method+' '+path]}
                   for method, path in backend if path != '/v1/other']
        raw = compare(backend, {}, {}, {'route_exceptions': entries}, [], [])
        self.assertEqual(14, len(raw['failures']))
        missing = copy.deepcopy(raw)
        missing['failures'] = [x for x in missing['failures']
                               if x['route'] != 'POST /v1/media/worker/claim']
        with self.assertRaises(ValueError):
            protocols.bind(missing, self.extract(self.rows), {}, {})
        for unexpected in ({('POST','/v1/media/worker/claim'): {}}, backend):
            with self.assertRaises(ValueError):
                protocols.bind(raw, self.extract(self.rows), unexpected, {})
        protocols.bind(raw, self.extract(self.rows), {}, {})
        self.assertEqual(12, len(raw['protocol_coverage']))
        self.assertEqual(2, len(raw['failures']))
        self.assertFalse(raw['explained'])
        self.assertTrue(all(f['route'] == 'GET /v1/other' for f in raw['failures']))
