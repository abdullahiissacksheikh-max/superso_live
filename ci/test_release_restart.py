import os
import sys
import unittest
from pathlib import Path
from unittest.mock import patch
sys.path.insert(0, str(Path(__file__).resolve().parent))
import test_host_release as suite
from test_host_release import OLD, NEW, h


class Restart(unittest.TestCase, suite.Fixture):
    setUp = suite.TestPromotion.setUp
    tree = suite.TestPromotion.tree
    execute = suite.TestPromotion.execute

    def interrupt(self):
        pid = os.fork()
        if not pid:
            try:
                with patch.object(self, 'healthy', side_effect=lambda rev: os._exit(71)):
                    self.execute()
            finally:
                os._exit(72)
        self.assertEqual(os.waitstatus_to_exitcode(os.waitpid(pid, 0)[1]), 71)
        self.assertEqual(self.current(), NEW)

    def recover(self):
        return h.recover(self.root, 'production', self, releases=self.root,
                         current_link=self.root/'current', manifests=self.manifests)

    def test_killed_after_real_selection(self):
        self.interrupt()
        self.assertEqual(self.recover(), 'restored')
        self.assertEqual(self.current(), OLD)
        self.assertEqual(self.recover(), 'idle')
        with self.assertRaises(FileExistsError):
            self.execute()

    def test_live_writes_or_drift_hold(self):
        self.interrupt()
        self.fenced = False
        with self.assertRaises(ValueError):
            self.recover()
        self.fenced = True
        suite.TestPromotion.drift(self, OLD)
        with self.assertRaises(ValueError):
            self.recover()
        self.assertEqual(self.current(), NEW)

    def test_operator_hold_stays_held(self):
        self.safe = False
        self.failed.add(NEW)
        with self.assertRaises(ValueError):
            self.execute()
        self.safe = True
        with self.assertRaises(ValueError):
            self.recover()
        self.assertEqual(self.current(), NEW)
        self.assertTrue((self.root/'pending').exists())

    def test_death_at_receipt_publication(self):
        self.interrupt()
        pid = os.fork()
        if not pid:
            try:
                with patch.object(os, 'link', side_effect=lambda *args: os._exit(73)):
                    self.recover()
            finally:
                os._exit(74)
        self.assertEqual(os.waitstatus_to_exitcode(os.waitpid(pid, 0)[1]), 73)
        self.assertFalse(list(self.root.glob('*.result')))
        self.assertEqual(self.recover(), 'restored')

    def test_killed_after_receipt_link_never_replays_switch(self):
        self.interrupt()
        pid = os.fork()
        if not pid:
            try:
                link = os.link
                def publish(src, dst):
                    link(src, dst)
                    os._exit(75)
                with patch.object(os, 'link', side_effect=publish):
                    self.recover()
            finally:
                os._exit(76)
        self.assertEqual(os.waitstatus_to_exitcode(os.waitpid(pid, 0)[1]), 75)
        with patch.object(self, 'switch', side_effect=AssertionError):
            self.assertEqual(self.recover(), 'restored')
