"""Exercise the actual offline regression summarizer without touching a database."""
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest


class RegressionAccounting(unittest.TestCase):
    def test_required_shards(self):
        runner = (Path(__file__).resolve().parents[1] / 'qualify-backend.sh').read_text()
        summary = runner.split("<<'PY' | tee", 1)[1].split('\n', 1)[1].split('\nPY\n', 1)[0]
        db = 'superso.io/core/internal/modules/database/'
        cases = {
            'backend': [(db+'service', 'TestPROG10InitializationPreservesConfiguredRules'),
                        (db+'service', 'TestPROG10DefaultLookupFailureCannotProvisionWeakerRules'),
                        (db+'handler', 'TestPROG10RulesDeploymentBindsTypedDeveloperIdentity')],
            'purge': [(db+'repository', 'TestCollectionPurgeOwnedPostgres'),
                      (db+'repository', 'TestPROG10IndexStatusRejectsKnownForeignUUID'),
                      (db+'repository', 'TestPROG10CollectionDeletionUsesLiteralPrefix')],
            'heartbeat': [('superso.io/core/internal/managementcore',
                           'TestPGPreparedNativeDefaultHeartbeatAndPhysicalCompletion')],
            'api': [('api', 'TestAPI')], 'custody': [('custody', 'TestCustody')],
        }
        with tempfile.TemporaryDirectory() as work:
            def check(change=''):
                for shard, items in cases.items():
                    events = [dict(Action='pass', Package=p, Test=t) for p,t in items]
                    if shard == 'backend' and change == 'missing':
                        events.pop()
                    if shard == 'backend' and change == 'failed':
                        events.insert(0, dict(events[0], Action='fail'))
                    if shard == 'heartbeat' and change == 'wrong':
                        events[0]['Test'] = 'TestOther'
                    if shard == 'purge' and change == 'wrong':
                        p, t = cases['heartbeat'][0]
                        events.append(dict(Action='pass', Package=p, Test=t))
                    Path(work, shard+'.jsonl').write_text('\n'.join(map(json.dumps, events)))
                result = subprocess.run([sys.executable, '-I', '-', work], input=summary,
                                        text=True, capture_output=True)
                self.assertEqual(result.returncode == 0, not change, result.stderr)
            for change in ['', 'missing', 'failed', 'wrong']:
                with self.subTest(change=change):
                    check(change)


if __name__ == '__main__':
    unittest.main()
