"""Offline authoring vectors for the candidate infrastructure JSON Schema."""
import json
from pathlib import Path
import unittest

from jsonschema import Draft202012Validator, FormatChecker


ROOT = Path(__file__).resolve().parents[3]
SCHEMA = json.loads((ROOT / "docs/architecture/infrastructure-v1.schema.json").read_text())
BASE = {"schema": "superso.infrastructure/v1",
        "project_id": "12345678-1234-4123-8123-123456789abc", "base_url": "https://example.invalid/v1"}
OWNER = {"read": "owner", "write": False, "create": "auth", "list": False}
FIELD = {"field": "expires", "type": "timestamp", "order": "ASC"}
INDEX = {"collection_id": "ref:notes", "name": "expires", "fields": [FIELD]}


class InfrastructureSchemaTest(unittest.TestCase):
    def setUp(self):
        self.validate = Draft202012Validator(SCHEMA, format_checker=FormatChecker()).is_valid

    def test_offline_authoring(self):
        Draft202012Validator.check_schema(SCHEMA)
        shared = ROOT / "backend/internal/managementcore/testdata/infrastructure-v1.json"
        self.assertTrue(self.validate(json.loads(shared.read_text())))
        variants = [
            {},
            {"baseline": {"project_revision": "5", "digest": "e" * 64}, "observed": {}},
            {"collections": [{"path": "notes", "name": "notes"}],
             "rules": [{"scope": "ref:notes", "rules": OWNER, "deploy": True}]},
            {"rules": [{"scope": "default", "rules": {"read": {"any": ["owner", {"owner_field": "uid"}]}, "write": False}}]},
            {"policies": [{"name": "users.read", "expression": {"role": {"collection": "members", "field": "roles", "in": ["editor"]}}}]},
            {"enforcement": {"services": {"ai": "enforced"}, "coverage_evidence_ids": ["acceptance-suite-23"]}},
            {"indexes": [dict(INDEX, index_type="ttl", expire_after_seconds=0,
                              ttl={"state": "active", "grace_seconds": 86400})]},
            {"deletions": [{"resource_type": "index", "id": BASE["project_id"], "reason": "Retire unused index", "expected_revision": "2"}]},
        ]
        for variant in variants:
            with self.subTest(variant=variant):
                self.assertTrue(self.validate(BASE | variant))

    def test_invalid_candidates(self):
        variants = [
            {"project_id": "missing"}, {"schema": "unknown"}, {"secret": "placeholder"},
            {"collections": [{"path": "notes", "adopt_rule_head_revision": "0"}]},
            {"enforcement": {"services": {"media": "enforced"}}},
            {"policies": [{"name": "users.read", "expression": {"all": ["owner"]}}]},
            {"policies": [{"name": "users.unknown", "expression": True}]},
            {"indexes": [dict(INDEX, index_type="text")]},
            {"indexes": [dict(INDEX, index_type="single_field", fields=[{"field": "name", "type": "string"}])]},
            {"indexes": [dict(INDEX, index_type="ttl")]},
            {"indexes": [dict(INDEX, index_type="ttl", expire_after_seconds=3,
                              ttl={"state": "paused", "grace_seconds": 86400, "catch_up_through": "2026-01-01T00:00:00Z"})]},
            {"deletions": [{"resource_type": "collection", "id": BASE["project_id"], "expected_revision": "2", "reason": "test"}]},
        ]
        for variant in variants:
            with self.subTest(variant=variant):
                self.assertFalse(self.validate(BASE | variant))
