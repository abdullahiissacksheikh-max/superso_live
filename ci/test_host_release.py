import base64
import json
import os
from pathlib import Path
import tempfile
import time
import unittest
from unittest.mock import patch

from cryptography.exceptions import InvalidSignature
from cryptography.hazmat.primitives import hashes, serialization
from cryptography.hazmat.primitives.asymmetric import ec
import sys
sys.path.insert(0, str(Path(__file__).resolve().parent))
import host_release as h
from release_tree import inventory

OLD, NEW = 'a'*40, 'b'*40


class Fixture:
    def current(self):
        return os.readlink(self.root/'current')

    def switch(self, rev):
        (self.root/'next').symlink_to(rev)
        os.replace(self.root/'next', self.root/'current')

    def healthy(self, rev):
        return self.current() == rev and rev not in self.failed

    def monitor(self, rev):
        return rev != self.alarm

    def safe_to_restore(self, prior, rev):
        return self.safe

    def restore_verified_and_writes_fenced(self, prior, rev):
        return self.fenced

    def acceptance_digest(self, stage, rev, prior):
        return 'd'*64

    def artifact_digest(self):
        return h.digest((self.root/'release.tar').read_bytes())

    def api(self, path):
        if path == 'git/ref/heads/main':
            return {'object': {'type':'commit','sha':self.head}}
        return dict(encoding='base64', type='file', content=base64.b64encode(self.workflow).decode())

    def evidence(self, branch, sha, run, read, *, switch):
        if not switch or not self.success:
            raise ValueError()
        return dict(revision=sha,run=int(run),attempt=self.attempt,job=3,
                    checked=int(time.time())-self.age,result='eligible')


class TestPromotion(unittest.TestCase, Fixture):
    def setUp(self):
        d = tempfile.TemporaryDirectory()
        self.addCleanup(d.cleanup)
        self.root = Path(d.name).resolve()
        self.manifests = {}
        for rev in (OLD, NEW):
            tree = self.root/rev
            tree.mkdir()
            artifact = tree/'artifact'
            data = ('test only ' + rev).encode()
            artifact.write_bytes(data)
            artifact.chmod(0o444)
            tree.chmod(0o555)
            self.manifests[rev] = ({'artifact': h.digest(data)}, set())
            self.addCleanup(tree.chmod, 0o700)
        self.switch(OLD)
        (self.root/'release.tar').write_bytes(b'pinned archive fixture')
        self.key = ec.generate_private_key(ec.SECP256R1())
        self.pub = self.key.public_key().public_bytes(serialization.Encoding.DER,
                                                     serialization.PublicFormat.SubjectPublicKeyInfo)
        self.workflow = b'test workflow'
        self.head = NEW
        self.failed = set()
        self.alarm = None
        self.age = 0
        self.safe = self.fenced = self.success = True
        self.attempt = 1
        now = int(time.time())
        evidence = h.evidence_digest(self.acceptance_digest('production', NEW, OLD),
                                     self.tree(NEW), self.tree(OLD))
        self.a = dict(repository=h.REPO,stage='production',revision=NEW,prior=OLD,
                      artifact=self.artifact_digest(),evidence=evidence,workflow=h.digest(self.workflow),
                      run=2,attempt=1,job=3,issued=now-1,expires=now+300,nonce='e'*64)

    def tree(self, rev):
        return inventory(self.root/rev, *self.manifests[rev])

    def drift(self, rev):
        artifact = self.root/rev/'artifact'
        artifact.chmod(0o644)
        artifact.write_bytes(b'changed after startup')
        artifact.chmod(0o444)

    def execute(self, tamper=False):
        raw = h.canonical(self.a)
        sig = self.key.sign(h.DOMAIN+raw,ec.ECDSA(hashes.SHA256()))
        with patch.object(h,'WORKFLOW',self.a['workflow']), patch.object(h,'OWNER',h.digest(self.pub)):
            return h.promote(self.root,'production',raw+b' ' if tamper else raw,sig,
                             self.pub, self, self, releases=self.root,
                             current_link=self.root/'current', manifests=self.manifests)

    def test_reject_replaced_controller_module(self):
        with patch.object(Path, 'read_bytes', return_value=b'raise RuntimeError()'):
            with self.assertRaises(ValueError):
                h.installed_inventory()

    def test_signed(self):
        self.assertTrue(self.execute())
        self.assertEqual(self.current(),NEW)
        receipt = json.loads(next(self.root.glob('*.result')).read_bytes())
        self.assertEqual(receipt['outcome'], 'healthy')
        self.assertEqual(receipt['candidate_tree'], self.tree(NEW))
        self.assertEqual(receipt['prior_tree'], self.tree(OLD))
        self.assertEqual(receipt['evidence'], self.a['evidence'])

    def test_replay(self):
        self.failed.add(NEW)
        self.assertFalse(self.execute())
        self.assertEqual(self.current(),OLD)
        with patch.object(self,"restore_verified_and_writes_fenced",side_effect=AssertionError),self.assertRaises(FileExistsError):
            self.execute()

    def test_fence_lost_during_ci(self):
        with patch.object(self,'restore_verified_and_writes_fenced',side_effect=[True,False]):
            with self.assertRaises(ValueError):
                self.execute()
        self.assertEqual(self.current(),OLD)
        self.assertFalse((self.root/'pending').exists())

    def test_drift_during_monitoring(self):
        def monitor(revision):
            if revision == NEW:
                self.drift(NEW)
            return True
        with patch.object(self, 'monitor', side_effect=monitor):
            self.assertFalse(self.execute())
        self.assertEqual(self.current(), OLD)
        self.assertEqual(json.loads(next(self.root.glob('*.result')).read_bytes())['outcome'], 'restored')

    def test_changed_prior_manifest_cannot_rebind_evidence(self):
        self.drift(OLD)
        self.manifests[OLD][0]['artifact'] = h.digest((self.root/OLD/'artifact').read_bytes())
        with self.assertRaises(ValueError):
            self.execute()
        self.assertEqual(self.current(), OLD)
        self.assertFalse(list(self.root.glob('*.reserved')))

    def test_candidate_drift_during_ci_blocks_switch(self):
        evidence = self.evidence

        def observe(*args, **kwargs):
            result = evidence(*args, **kwargs)
            self.drift(NEW)
            return result

        with patch.object(self, 'evidence', side_effect=observe), self.assertRaises(ValueError):
            self.execute()
        self.assertEqual(self.current(), OLD)
        self.assertFalse(list(self.root.glob('*.reserved')))

    def test_candidate_drift_after_reservation_stays_held(self):
        record = h.record

        def persist(root, name, obj):
            record(root, name, obj)
            if name == 'pending':
                self.drift(NEW)

        with (patch.object(h, 'record', side_effect=persist),
              patch.object(self, 'switch', wraps=self.switch) as switch,
              self.assertRaises(ValueError)):
            self.execute()
        switch.assert_not_called()
        self.assertEqual(self.current(), OLD)
        self.assertTrue((self.root/'pending').exists())

    def test_fence_lost_during_monitoring_prevents_fallback(self):
        def monitor(revision):
            self.fenced = False
            return True

        with (patch.object(self, 'monitor', side_effect=monitor),
              patch.object(self, 'switch', wraps=self.switch) as switch,
              self.assertRaises(ValueError)):
            self.execute()
        switch.assert_called_once_with(NEW)
        self.assertEqual(self.current(), NEW)
        self.assertTrue((self.root/'pending').exists())

    def test_rollback_tree_drift_prevents_fallback(self):
        def monitor(revision):
            self.assertEqual(revision, NEW)
            self.drift(OLD)
            return False

        with (patch.object(self, 'monitor', side_effect=monitor),
              patch.object(self, 'switch', wraps=self.switch) as switch,
              self.assertRaises(ValueError)):
            self.execute()
        switch.assert_called_once_with(NEW)
        self.assertEqual(self.current(), NEW)
        self.assertTrue((self.root/'pending').exists())
        self.assertEqual(json.loads(next(self.root.glob('*.result')).read_bytes())['outcome'], 'held')

    def test_rollback_tree_drift_after_start_stays_held(self):
        def monitor(revision):
            if revision == OLD:
                self.drift(OLD)
            return revision == OLD

        with patch.object(self, 'monitor', side_effect=monitor), self.assertRaises(ValueError):
            self.execute()
        self.assertEqual(self.current(), OLD)
        self.assertTrue((self.root/'pending').exists())

    def test_current_link_must_select_measured_directory(self):
        (self.root/'unreviewed').mkdir()
        self.switch('unreviewed')
        with patch.object(self, 'current', return_value=OLD), self.assertRaises(ValueError):
            self.execute()
        self.assertFalse(list(self.root.glob('*.reserved')))

    def test_pending_dangling_link_blocks_promotion(self):
        (self.root/'pending').symlink_to('missing')
        with self.assertRaises(ValueError):
            self.execute()
        self.assertEqual(self.current(), OLD)
        self.assertFalse(list(self.root.glob('*.reserved')))

    def test_alarm(self):
        self.alarm = NEW
        self.assertFalse(self.execute())
        self.assertEqual(self.current(),OLD)

    def test_write_uncertainty(self):
        self.safe = False
        self.failed.add(NEW)
        with self.assertRaises(ValueError):
            self.execute()
        self.assertTrue((self.root/'pending').exists())
        self.assertEqual(self.current(),NEW)

    def test_interrupted_switch_retains_pending(self):
        def switch(revision):
            Fixture.switch(self, revision)
            raise KeyboardInterrupt

        with patch.object(self, 'switch', side_effect=switch), self.assertRaises(KeyboardInterrupt):
            self.execute()
        self.assertEqual(self.current(), NEW)
        self.assertTrue((self.root/'pending').exists())
        self.assertEqual(json.loads(next(self.root.glob('*.result')).read_bytes())['outcome'], 'held')
        with self.assertRaises(ValueError):
            self.execute()

    def test_failed_recovery(self):
        self.failed.update([OLD,NEW])
        with self.assertRaises(ValueError):
            self.execute()
        self.assertTrue((self.root/'pending').exists())

    def test_signature(self):
        with self.assertRaises(InvalidSignature):
            self.execute(True)

    def test_rejections(self):
        for name,value in [('head',OLD),('workflow',b'changed'),('success',False),
                           ('age',181),('attempt',2),('fenced',False)]:
            with self.subTest(name=name),patch.object(self,name,value),self.assertRaises(ValueError):
                self.execute()
        for name,value in [('stage','staging'),('expires',0),('prior',NEW),('evidence','0'*64),
                           ('artifact','f'*64),('repository','fork')]:
            with self.subTest(name=name),patch.dict(self.a,{name:value}),self.assertRaises(ValueError):
                self.execute()
        self.assertFalse(list(self.root.glob('*.reserved')))
        self.assertEqual(self.current(),OLD)


if __name__ == '__main__':
    unittest.main()
