"""Independent synthetic frozen-plan and no-follow integration checks."""
import json
import contextlib
import io
from unittest import mock
from pathlib import Path
import unittest
import test_prepare as fixtures
p=fixtures.p
class RootCorrection(unittest.TestCase):
    def fixture(self):
        f=fixtures.PreparerTests();f.setUp();self.addCleanup(f.doCleanups);return f
    def test_json_string_delimiters_and_escaped_quotes_remain_data(self):
        value={'text':'[{'*1000+'"\\quoted '+']}'*1000,'emoji':'😀'}
        self.assertEqual(p.strict_json(json.dumps(value).encode()),value)
    def test_plan_stages_frozen_bytes_not_later_input_changes(self):
        f=self.fixture();plan=f.plan();original=(f.root/'inputs/npm.tgz').read_bytes()
        (f.root/'inputs/npm.tgz').write_bytes(b'changed after validated plan')
        p.apply(plan)
        self.assertEqual((f.root/'.run/functions/fresh/archives/npm-candidate.tgz').read_bytes(),original)
        self.assertEqual(plan.manifest['packages']['npm']['sha256'],p.sha(original))
    def test_output_parent_swapped_for_symlink_after_plan_fails_closed(self):
        f=self.fixture();plan=f.plan();parent=f.root/'.run/functions';parent.rename(f.root/'.run/kept')
        outside=f.root/'outside';outside.mkdir();parent.symlink_to(outside,target_is_directory=True)
        with self.assertRaises((p.SafetyError,OSError)):p.apply(plan)
        self.assertEqual(list(outside.iterdir()),[])
    def test_cli_catches_deep_archive_manifest_without_printing_payload(self):
        f=self.fixture();source=f.root/'inputs/npm.tgz'
        source.write_bytes(fixtures.packed([('package/package.json',b'{"name":"supersosdk","version":"0.5.2","private":'+b'['*65+b'0'+b']'*65+b'}',fixtures.tarfile.REGTYPE)]))
        output=io.StringIO()
        with mock.patch.object(p,'__file__',str(f.root/'acceptance/functions-external/prepare.py')),contextlib.redirect_stdout(output):
            code=p.main(['--npm-archive','inputs/npm.tgz','--flutter-archive','inputs/flutter.tgz','--output','.run/functions/fresh'])
        self.assertEqual(code,1)
        self.assertEqual(json.loads(output.getvalue()),{'error':'CANDIDATE_STAGING_UNAVAILABLE'})
        self.assertFalse((f.root/'.run/functions/fresh').exists())
