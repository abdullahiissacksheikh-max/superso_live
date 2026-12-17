"""Integration checks independent of the runtime exception list."""
import unittest
from pathlib import Path
from unittest.mock import Mock

import parity_gate as gate


class InventoryTests(unittest.TestCase):
    def setUp(self):
        self.expected = {('GET', '/v1/management/projects/:p/audit')}
        self.backend = dict(routes=[dict(method='GET', path='/v1/management/projects/:projectId/audit')],
                            reached=['registration.go'], failures=[])
        self.sdk = {name: [dict(method='GET', path='/management/projects/:p/audit')] for name in ('js', 'flutter')}
        self.sdk['failures'] = []
        self.runtime = dict(backend=[], js=[], flutter=[])

    def inventory(self):
        return gate.management_inventory(self.backend, self.sdk, self.expected, self.runtime)

    def assert_closed(self):
        _, reached, failures = self.inventory()
        self.assertTrue(failures)
        self.assertFalse(reached)

    def test_normalized_contract(self):
        planes, reached, failures = self.inventory()
        self.assertFalse(failures)
        self.assertEqual(reached, {'registration.go'})
        self.assertEqual(planes['backend'][0]['path'], '/v1/management/projects/:p/audit')

    def test_simultaneous_removal_is_still_a_failure(self):
        for rows in [self.backend['routes'], self.sdk['js'], self.sdk['flutter']]:
            rows.clear()
        self.assert_closed()

    def test_extra_runtime_dispatch_cannot_hide_behind_management(self):
        self.runtime['js'].extend(self.sdk['js'])
        self.assert_closed()

    def test_project_read_cannot_become_global(self):
        self.sdk['flutter'][0]['path'] = '/management/audit'
        self.assert_closed()

    def test_unresolved_registration_retains_completeness_failure(self):
        self.backend['failures'].append('missing registration')
        self.assert_closed()

    def test_duplicate_parameter_alias(self):
        self.backend['routes'].append(dict(method='GET', path='/v1/management/projects/:other/audit'))
        self.assert_closed()

    def test_contract_snapshot(self):
        snapshot = Path(__file__).with_name('management_contract.txt')
        self.assertEqual(len(gate.management_contract(snapshot)), 49)
        for text in ['', 'GET /api/v1/dashboard', 'GET /v1/management/foo\n' * 2]:
            with self.assertRaises(ValueError):
                gate.management_contract(Mock(read_text=Mock(return_value=text)))
