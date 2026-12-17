"""Boundaries for the additional private dashboard test, without starting services."""
import importlib.util
from pathlib import Path
import unittest
from unittest.mock import patch

TOOLS = Path(__file__).resolve().parents[1]
SPEC = importlib.util.spec_from_file_location('dashboard_roles', TOOLS/'dashboard_roles.py')
roles = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(roles)


class DashboardRoles(unittest.TestCase):
    def test_foreign_or_unscoped_input_refused_before_tooling(self):
        work = roles.ROOT / '.run/ops-readiness/stages/owned'
        dev = [dict(project=str(i), label=label, email='sdk-'+str(i)*12+'@example.invalid')
               for i, label in enumerate(('node', 'dart'))]
        owner = dict(email='development@example.invalid')
        for folder, stage, base, developers in (
                (work, 'production', 'http://127.0.0.1:1', dev),
                (work, 'development', 'http://127.0.0.1:1@outside.invalid', dev),
                (work, 'development', 'https://outside.invalid', dev),
                (work, 'development', 'http://127.0.0.1:1', [dev[0], dev[0]]),
                (roles.ROOT, 'development', 'http://127.0.0.1:1', dev)):
            with patch.object(roles.subprocess, 'run') as run, self.assertRaises(RuntimeError):
                roles.verify(folder, stage, base, {}, owner, developers, None)
            run.assert_not_called()

    def test_unrecognized_dart_fixture_refused(self):
        with self.assertRaises(RuntimeError):
            roles.dart_role_probe('void main(){}')

    def test_both_languages_and_genuine_boolean_receipts_required(self):
        calls = []
        accounts = [dict(label='node'),dict(label='dart')]
        documents = {'node':'a', 'dart':'b'}

        def runtime(account, other, document, mode):
            calls.append((account['label'],other['label'],document,mode))
            return {'event':'runtime_done','browser_rules':dict(authenticated_get=True,
                    update403=True, guest_get403=True, document_unchanged=1 if document=='b' else True)}

        with self.assertRaises(AssertionError):
            roles.verify_effect(runtime, accounts, documents, 'staging', lambda _, ok: self.assertTrue(ok))
        self.assertEqual(calls, [('node','dart','a','browser_rules'),('dart','node','b','browser_rules')])

    def test_other_tenant_must_remain_unchanged(self):
        version = iter(('7', '8'))

        def request(base,path,*args,**kwargs):
            if 'developers' in path:
                return 403,{},{}
            if args:
                return 403,{'success':False},{}
            return 200,{'success':True,'data':{'head_revision':next(version)}},{}

        accounts = [dict(label=label, project=label, owner_token=None) for label in ('node','dart')]
        with self.assertRaises(AssertionError):
            roles.verify_boundaries(request, '', 'development', accounts, lambda _, ok:self.assertTrue(ok))
