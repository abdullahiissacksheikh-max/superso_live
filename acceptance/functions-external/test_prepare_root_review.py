"""Independent bounded JSON admission tests, synthetic bytes only."""
import unittest
import test_prepare as fixtures
p=fixtures.p
class RootReview(unittest.TestCase):
    def test_manifest_nesting_fails_with_bounded_diagnostic(self):
        with self.assertRaises(p.SafetyError):
            p.strict_json(b'['*1500+b'0'+b']'*1500)
    def test_manifest_numeric_overflow_is_not_strict_json(self):
        with self.assertRaises(p.SafetyError):
            p.strict_json(b'{"name":"supersosdk","version":"0.5.2","unused":1e999}')
