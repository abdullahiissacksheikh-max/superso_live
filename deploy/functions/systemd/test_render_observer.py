import json, unittest, copy
import render_observer as r

SPEC = {"stage": "stg", "target": "superso-functions-staging.target", "instances": {
  "physical": {"user": "s9i-physical-observer", "group": "s9i-physical-observer", "config": "/etc/superso-functions/staging/observer/physical.json",
               "config_sha256": "a" * 64, "spool": "/var/lib/sfn-stg-spool-physical", "records": "/var/lib/superso-functions-authority-staging-stg-physical", "authority_profile_dir": "/etc/superso-functions/staging/authority"},
  "policy": {"user": "s9i-policy-observer", "group": "s9i-policy-observer", "config": "/etc/superso-functions/staging/observer/policy.json",
             "config_sha256": "b" * 64, "spool": "/var/lib/sfn-stg-spool-policy", "records": "/var/lib/superso-functions-authority-staging-stg-policy",
             "tickets": "/var/lib/sfn-stg-observer-tickets", "authority_profile_dir": "/etc/superso-functions/staging/authority"}}}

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

    def test_authority_profile_hidden_per_instance(self):
        out = r.render(SPEC)
        for role in ("physical", "policy"):
            self.assertIn("InaccessiblePaths=/etc/superso-functions/staging/authority\n", out["superso-functions-observer@stg-%s.service.d/20-instance.conf" % role].decode())
        bad = copy.deepcopy(SPEC); del bad["instances"]["physical"]["authority_profile_dir"]
        with self.assertRaises(SystemExit): r.render(bad)

    def test_activation_target_not_boot(self):
        out = r.render(SPEC)
        unit = out["superso-functions-observer@.service"].decode()
        self.assertIn("WantedBy=superso-functions-staging.target\n", unit)
        self.assertNotIn("multi-user.target", unit)
        bad = copy.deepcopy(SPEC); bad["target"] = "multi-user.target"
        with self.assertRaises(SystemExit): r.render(bad)

    def test_nested_paths_refused(self):
        for role, key, value in [("policy", "tickets", "/var/lib/superso-functions-authority-staging-stg-policy/tickets"),
                                 ("policy", "tickets", "/var/lib/superso-functions-authority-staging-stg-physical/t"),
                                 ("physical", "spool", "/etc/superso-functions/staging/observer/spool"),
                                 ("policy", "spool", "/etc/superso-functions/staging/authority/spool"),
                                 ("physical", "records", "/var/lib")]:
            bad = copy.deepcopy(SPEC); bad["instances"][role][key] = value
            with self.assertRaises(SystemExit, msg=value): r.render(bad)

    def test_template_has_no_writable_paths(self):
        t = open("superso-functions-observer@.service.in").read()
        self.assertIn("UMask=0027", t)
        self.assertIn("ProtectSystem=strict", t)
        self.assertNotIn("ReadWritePaths=", t)
        self.assertIn("WantedBy=@EXPLICIT_OPERATOR_APPROVED_ACTIVATION_TARGET@", t)
        self.assertIn("InaccessiblePaths=-/etc/superso-functions/launchers", t)

if __name__ == "__main__":
    unittest.main()
