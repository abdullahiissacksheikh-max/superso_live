"""Offline tests for staging-admin-rotate.py (no SSH, no database, no secrets)."""
import importlib.util
import pathlib
import unittest
from unittest import mock

spec = importlib.util.spec_from_file_location("rot", pathlib.Path(__file__).with_name("staging-admin-rotate.py"))
rot = importlib.util.module_from_spec(spec)
spec.loader.exec_module(rot)

ID = "e29ca2f0-f621-4a8a-8ce6-ef46a388275e"
H1 = "$2a$12$" + "a" * 53
H2 = "$2a$12$" + "b" * 53


class Rotate(unittest.TestCase):
    def test_refuses_non_staging_databases(self):
        for db in ("superso_production", "superso_development", "postgres", "superso_staging2"):
            with self.assertRaises(SystemExit):
                rot.psql(db)
        self.assertTrue(rot.psql("superso_staging").endswith("-d superso_staging"))

    def test_sql_guards(self):
        sql = rot.rotation_sql(ID, H1, H2, 3)
        self.assertIn("current_database() <> 'superso_staging'", sql)
        self.assertIn("session_version=session_version+1", sql)
        self.assertIn("session_version=3", sql)          # optimistic version check
        self.assertIn("password_hash='%s') <> 1" % H1, sql)  # optimistic hash check
        self.assertNotIn("superso_production", sql)

    def test_sql_rejects_bad_shapes(self):
        for args in (("x' OR 1=1 --", H1, H2, 1), (ID, "plain", H2, 1), (ID, H1, H2 + "'", 1), (ID, H1, H2, -1)):
            with self.assertRaises(SystemExit):
                rot.rotation_sql(*args)

    def test_secrets_never_in_argv(self):
        calls = []

        def fake_run(argv, input=b"", capture_output=True, timeout=60):
            calls.append((argv, input))
            return mock.Mock(returncode=0, stdout=b'{"data":{"token":"TOKEN-XYZ"}}\n200', stderr=b"")

        with mock.patch.object(rot.subprocess, "run", fake_run):
            rot.login("owner@example.invalid", "PASSWORD-XYZ")
            rot.me("TOKEN-XYZ")
        for argv, data in calls:
            joined = " ".join(argv)
            self.assertNotIn("PASSWORD-XYZ", joined)
            self.assertNotIn("TOKEN-XYZ", joined)
        self.assertIn(b"PASSWORD-XYZ", calls[0][1])
        self.assertIn(b"TOKEN-XYZ", calls[1][1])


if __name__ == "__main__":
    unittest.main()
