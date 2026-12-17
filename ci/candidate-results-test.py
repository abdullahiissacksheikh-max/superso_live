"""Negative controls for release candidate test receipts."""
import json
from pathlib import Path
import runpy
import unittest

checks = runpy.run_path(str(Path(__file__).with_name('candidate-check.py')))


class CandidateResults(unittest.TestCase):
    def test_go(self):
        def row(action, **kw):
            return json.dumps(dict(Action=action, Package='p', **kw)).encode() + b'\n'

        ok = row('pass', Test='T') + row('pass')
        checks['go_results'](ok, ['p'])
        for raw in (b'', row('pass'), row('pass', Test='T'), ok + row('fail'),
                    ok + row('skip', Test='S'), ok + row('build-fail')):
            with self.assertRaises(SystemExit):
                checks['go_results'](raw, ['p'])
        with self.assertRaises(SystemExit):
            checks['go_results'](ok, ['p', 'q'])

    def test_node(self):
        ok = b'# tests 2\n# pass 2\n# fail 0\n# cancelled 0\n# skipped 0\n# todo 0\n'
        checks['node_results'](ok, 2)
        for raw in (b'', ok + ok, ok.replace(b'2', b'1'), ok.replace(b'pass 2', b'pass 1'),
                    ok.split(b'# todo')[0], *(ok.replace(k + b' 0', k + b' 1')
                    for k in (b'fail', b'cancelled', b'skipped', b'todo'))):
            with self.assertRaises(SystemExit):
                checks['node_results'](raw, 2)


if __name__ == '__main__':
    unittest.main()
