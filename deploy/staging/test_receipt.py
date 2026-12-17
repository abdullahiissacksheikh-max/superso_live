"""Independent protocol vectors for a future protected switch, no external access."""
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parent))
import eligibility as gate


class Receipts(unittest.TestCase):
    def setUp(self):
        self.rev='b'*40
        self.ci=dict(revision=self.rev,run=17,job=31,attempt=2,checked=1001,result='eligible')
        self.args=[self.rev,'17','2','31','0']
        self.snapshot='c'*64
        self.dump='d'*64

    def vector(self, **updates):
        record=dict(version=1,ci=self.ci,initial_unix=1002,backup_unix=1030,
                    validated_unix=1180,snapshot=self.snapshot,backup_sha256=self.dump)
        record.update(updates)
        sidecar=(json.dumps(record)+'\n').encode()
        digest=hashlib.sha256(sidecar).hexdigest()
        driver=f'SWITCH_CI {json.dumps(self.ci)}\nSWITCH_BINDING {digest}\nPrivate staging switch passed. Full promotion held.\n'
        restore=f'snapshot={self.snapshot} backup_sha256={self.dump} backup_unix=1030 elapsed=9s\n'
        return [sidecar,driver.encode(),restore.encode(),f'verified {self.rev} 1300 {digest}\n'.encode()]

    def invoke(self, values, args=None):
        with tempfile.TemporaryDirectory() as d:
            paths=[]
            for i,v in enumerate(values):
                p=Path(d)/str(i)
                p.write_bytes(v)
                paths.append(str(p))
            return gate.command(['audit-switch',*(args or self.args),*paths])

    def test_audit_is_offline_and_never_permission(self):
        with patch.object(subprocess,'run',side_effect=AssertionError):
            result=self.invoke(self.vector())
        self.assertEqual(result['elapsed_seconds'],179)
        self.assertIs(result['authorized_to_deploy'],False)
        self.assertEqual(result['checked'],1001)

    def test_freshness_and_types(self):
        for fields in [dict(validated_unix=1181),dict(initial_unix=1000),dict(initial_unix=1031),
                       dict(validated_unix=1029),dict(backup_unix=True),dict(version=True),
                       dict(ci={**self.ci,'job':True}),dict(ci={**self.ci,'checked':1001.0})]:
            with self.subTest(fields=fields), self.assertRaises(ValueError):
                self.invoke(self.vector(**fields))

    def test_wrong_identity_and_failed_controller(self):
        for i,v in enumerate(['a'*40,'16','1','30','1']):
            args=self.args.copy()
            args[i]=v
            with self.assertRaises(ValueError):
                self.invoke(self.vector(),args)

    def test_mixed_duplicate_missing_and_modified(self):
        raw,driver,restore,host=self.vector()
        for i,bad in [(0,raw.rstrip()),(0,raw.replace(b'"version":',b'"version": 1,"version":')),
                      (1,driver+driver),(1,driver.replace(b'SWITCH_BINDING',b'OTHER')),
                      (1,driver.replace(b'passed.',b'failed.')),(2,restore+restore),
                      (2,restore.replace(b'd'*64,b'e'*64)),(3,host.replace(b'verified',b'failed')),
                      (3,host.replace(b'1300',b'1179'))]:
            items=self.vector()
            items[i]=bad
            with self.assertRaises(ValueError):
                self.invoke(items)

    def test_cli(self):
        with tempfile.TemporaryDirectory() as d:
            files=[]
            for i,data in enumerate(self.vector()):
                p=Path(d)/str(i)
                p.write_bytes(data)
                files.append(str(p))
            cmd=[sys.executable,'-I','-B',str(Path(gate.__file__).resolve()),'audit-switch',*self.args,*files]
            good=subprocess.run(cmd,capture_output=True)
            self.assertEqual(good.returncode,0)
            self.assertFalse(json.loads(good.stdout)['authorized_to_deploy'])
            Path(files[1]).write_text('not a valid transcript')
            bad=subprocess.run(cmd,capture_output=True)
            self.assertNotEqual(bad.returncode,0)
            self.assertEqual(bad.stdout,b'')
            self.assertNotIn(b'not a valid transcript',bad.stderr)


if __name__=='__main__':
    unittest.main()
