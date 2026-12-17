import copy
import sys
import unittest
import uuid
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import fresh_application as fresh


class FreshApprovalTests(unittest.TestCase):
    def setUp(self):
        self.project = str(uuid.uuid4())
        self.path = 'fresh_node_notes'
        scope = str(uuid.uuid5(uuid.UUID(self.project), 'superso:managed-collection:v1:' + self.path))
        collection, save = 'collection-' + scope, 'rule-save-' + scope
        route = '/database/rules/' + scope
        self.plan = {'project_id': self.project, 'status': 'prepared',
                     'impact': {'destructive': False, 'confirmation_names': []},
                     'commands': [
                         {'id': collection, 'method': 'POST', 'route': '/database/collections',
                          'spec': {'path': self.path, 'name': self.path}, 'dependencies': []},
                         {'id': save, 'method': 'PUT', 'route': route + '/draft',
                          'spec': {'rules': copy.deepcopy(fresh.RULE)}, 'dependencies': [collection],
                          'expected_revision': '2'},
                         {'id': 'rule-deploy-' + scope, 'method': 'POST', 'route': route + '/deploy',
                          'spec': {'draft_revision': '2'}, 'dependencies': [save], 'expected_revision': '3'},
                     ]}

    def test_allowed(self):
        self.assertTrue(fresh.approved_shape(self.plan, self.project, self.path))

    def test_foreign_project_rejected(self):
        self.assertFalse(fresh.approved_shape(self.plan, str(uuid.uuid4()), self.path))

    def test_unknown_extra_and_reordered_commands_rejected(self):
        for commands in (self.plan['commands'][::-1], self.plan['commands'] * 2, self.plan['commands'][:1]):
            with self.subTest():
                self.assertFalse(fresh.approved_shape(dict(self.plan, commands=commands), self.project, self.path))

    def test_mutations_refused(self):
        for index, field, value in [(0, 'spec', {'path': self.path, 'adopt_rule_head_revision': '4'}),
                                    (1, 'dependencies', []), (2, 'method', 'DELETE'),
                                    (2, 'expected_revision', '100'),
                                    (1, 'spec', {'rules': dict(fresh.RULE, list=0)}),
                                    (1, 'spec', {'rules': dict(fresh.RULE, write=True)})]:
            with self.subTest(field=field):
                plan = copy.deepcopy(self.plan)
                plan['commands'][index][field] = value
                self.assertFalse(fresh.approved_shape(plan, self.project, self.path))
