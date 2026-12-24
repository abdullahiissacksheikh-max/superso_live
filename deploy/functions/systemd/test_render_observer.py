import json, unittest, copy
import render_observer as r

SPEC = {"stage": "stg", "instances": {
  "physical": {"user": "s9i-physical-observer", "group": "s9i-physical-observer", "config": "/etc/superso-functions/staging/observer/physical.json",
               "config_sha256": "a" * 64, "spool": "/var/lib/sfn-stg-spool-physical", "records": "/var/lib/superso-functions-authority-staging-stg-physical"},
  "policy": {"user": "s9i-policy-observer", "group": "s9i-policy-observer", "config": "/etc/superso-functions/staging/observer/policy.json",
             "config_sha256": "b" * 64, "spool": "/var/lib/sfn-stg-spool-policy", "records": "/var/lib/superso-functions-authority-staging-stg-policy",
             "tickets": "/var/lib/sfn-stg-observer-tickets"}}}

class T(unittest.TestCase):
    def test_policy_only_tickets(self):
        out = r.render(SPEC)
        pol = out["superso-functions-observer@stg-policy.service.d/20-instance.conf"].decode()
        phy = out["superso-functions-observer@stg-physical.service.d/20-instance.conf"].decode()
        self.assertIn("ReadWritePaths=/var/lib/sfn-stg-spool-policy /var/lib/superso-functions-authority-staging-stg-policy /var/lib/sfn-stg-observer-tickets\n", pol)
        self.assertNotIn("tickets", phy)
        self.assertIn("ReadWritePaths=/var/lib/sfn-stg-spool-physical /var/lib/superso-functions-authority-staging-stg-physical\n", phy)

    def test_refusals(self):
        bad = copy.deepcopy(SPEC); bad["instances"]["physical"]["tickets"] = "/var/lib/x"
        with self.assertRaises(SystemExit): r.render(bad)
        bad = copy.deepcopy(SPEC); del bad["instances"]["policy"]["tickets"]
        with self.assertRaises(SystemExit): r.render(bad)
        bad = copy.deepcopy(SPEC); bad["instances"]["policy"]["tickets"] = bad["instances"]["policy"]["spool"]
        with self.assertRaises(SystemExit): r.render(bad)
        bad = copy.deepcopy(SPEC); bad["instances"]["policy"]["spool"] = "relative/path"
        with self.assertRaises(SystemExit): r.render(bad)
        bad = copy.deepcopy(SPEC); bad["instances"]["policy"]["records"] = "/var/lib/../etc"
        with self.assertRaises(SystemExit): r.render(bad)

    def test_template_has_no_writable_paths(self):
        t = open("superso-functions-observer@.service.in").read()
        self.assertIn("UMask=0027", t)
        self.assertIn("ProtectSystem=strict", t)
        self.assertNotIn("ReadWritePaths=", t)

if __name__ == "__main__":
    unittest.main()
