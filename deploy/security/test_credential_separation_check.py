"""Offline tests: the separation checker compares correctly and never prints values."""
import contextlib
import io
import os
import tempfile
import unittest

import credential_separation_check as c

SECRET = "s3cr3t-value-that-must-never-print-0123456789"


class Check(unittest.TestCase):
    def setUp(self):
        c.FAILS.clear()
        self.d = tempfile.mkdtemp()

    def write(self, name, text):
        p = os.path.join(self.d, name)
        os.makedirs(os.path.dirname(p), exist_ok=True)
        with open(p, "w") as f:
            f.write(text)
        return p

    def test_parse_env_and_dsn(self):
        p = self.write("a.env", 'export JWT_SECRET="%s"\n# c\nDATABASE_URL=postgresql://u:pw@127.0.0.1:5432/x?sslmode=disable\nbad line\n' % SECRET)
        env = c.parse_env([p, "/nonexistent"])
        self.assertEqual(env["JWT_SECRET"], SECRET)
        self.assertEqual(c.db_password(c.dsn_of(env)), "pw")

    def test_compare_outputs_no_values(self):
        out = io.StringIO()
        with contextlib.redirect_stdout(out):
            c.compare("same", SECRET, SECRET)
            c.compare("diff", SECRET, SECRET + "x")
            c.compare("missing", "", SECRET)
        text = out.getvalue()
        self.assertNotIn(SECRET, text)
        self.assertIn("SAME", text)
        self.assertIn("DIFFERENT", text)
        self.assertEqual(c.FAILS, ["same", "missing"])

    def test_cross_duplicates_reports_paths_only(self):
        self.write("prod/k1", SECRET)
        self.write("stg/k1", SECRET)
        self.write("stg/k2", "other")
        out = io.StringIO()
        with contextlib.redirect_stdout(out):
            c.cross_duplicates("t", [os.path.join(self.d, "prod")], [os.path.join(self.d, "stg")])
        self.assertNotIn(SECRET, out.getvalue())
        self.assertIn("prod/k1", out.getvalue())
        self.assertEqual(c.FAILS, ["t"])


if __name__ == "__main__":
    unittest.main()
