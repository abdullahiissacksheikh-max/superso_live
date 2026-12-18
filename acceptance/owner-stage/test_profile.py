"""Offline renderer checks. Never start a listener or invoke systemd."""
import configparser
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import sys
import tempfile
import unittest

sys.path.insert(0,str(Path(__file__).resolve().parent))
import render_profile as profile


class Profile(unittest.TestCase):
    rev = "1"*40

    def setUp(self):
        work = tempfile.TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.base = Path(work.name)
        self.payload = self.base/"release"
        self.site = self.payload/"dashboard"
        (self.site/"assets").mkdir(parents=True)
        (self.site/"index.html").write_text('<script src="/assets/a.js"></script>')
        (self.site/"assets/a.js").write_text('void 0;')
        (self.payload/"api").write_text('nonexecutable fixture')
        self.out = self.base/"review"

    def generate(self):
        profile.render(self.rev,self.payload,self.out)
        return (self.out/"owner.conf.review").read_text()

    def test_bad_inputs_and_no_overwrite(self):
        for rev in ("0"*40,"aa","A"*40,"a"*40+"\n","../"):
            with self.assertRaises(ValueError):
                profile.render(rev,self.payload,self.out)
        for file in ("extra.txt","assets/no!de.js","assets/a.js.map"):
            path = self.site/file
            path.write_text("unexpected")
            with self.assertRaises(ValueError):
                self.generate()
            path.unlink()
        (self.site/"assets/b.js").symlink_to(self.site/"assets/a.js")
        with self.assertRaises(ValueError):
            self.generate()
        (self.site/"assets/b.js").unlink()
        self.generate()
        with self.assertRaises(ValueError):
            self.generate()

    def test_missing_referenced_asset_and_linked_api(self):
        (self.site/"index.html").write_text('<script src="/assets/absent.js"></script>')
        with self.assertRaises(ValueError):
            self.generate()
        (self.site/"index.html").write_text('<script src="/assets/a.js"></script>')
        os.link(self.payload/"api",self.base/"alias")
        with self.assertRaises(ValueError):
            self.generate()

    def test_denied_units_and_exact_pins(self):
        self.generate()
        record = json.loads((self.out/"review.json").read_text())
        self.assertIs(record["deployable"],False)
        self.assertEqual(self.rev,record["revision"])
        self.assertEqual(3,len(record["files"]))
        for name,pin in record["files"].items():
            self.assertTrue(name.endswith(".review"))
            self.assertEqual(hashlib.sha256((self.out/name).read_bytes()).hexdigest(),pin)
        self.assertEqual(3,len(record["inventory"]))
        for role,port in (("api",19001),("edge",19443)):
            unit = (self.out/f"{profile.UNIT}-{role}.service.review").read_text()
            parser = configparser.ConfigParser(strict=False,interpolation=None)
            parser.read_string(unit)
            self.assertEqual(["Unit","Service"],parser.sections())
            self.assertEqual("yes",parser["Unit"]["RefuseManualStart"])
            self.assertIn(record["inventory_sha256"],parser["Unit"]["AssertPathExists"])
            for k,v in {"ExecCondition":"/usr/bin/false","User":f"{profile.UNIT}-{role}",
                       "SocketBindDeny":"any","SocketBindAllow":f"ipv4:tcp:{port}",
                       "IPAddressDeny":"any","IPAddressAllow":"127.0.0.1/32",
                       "NoNewPrivileges":"yes","ProtectSystem":"strict"}.items():
                self.assertEqual(v,parser["Service"][k])
            self.assertNotRegex(unit,r'(?i)production|migrate|\.migration|worker|native.profile|database_url=')
            command = parser["Service"]["ExecStart"]
            if role=="api":
                self.assertTrue(command.endswith(f"/{self.rev}/api --owner-access"))
                for option in ("APP_ENV=staging","SUPERSO_LIMITED_SERVICE=owner-access",
                               "DATABASE_EXPECTED_HOST=127.0.0.1","FUNCTIONS_CONTROL_PLANE_ENABLED=false",
                               "FUNCTIONS_NATIVE_RUNTIME_ENABLED=false","PORT=19001","BIND_ADDRESS=127.0.0.1"):
                    self.assertIn(option,command.split())
            else:
                self.assertEqual(4,unit.count("LoadCredential="))
                self.assertIn("Requisite=superso-stg-owner-api.service",unit)
                self.assertIn(profile.CRED+"/owner.conf",command)

    def test_edge_allowlist_matches_application(self):
        text=self.generate()
        routes = re.findall(r"location = (\S+) \{ if \(\$request_method !~ \^\(([^)]+)\)\$\)",text)
        self.assertEqual(dict(routes),profile.ROUTES)
        pairs = {method+" "+url for url,methods in routes for method in methods.split("|")}
        go = (profile.ROOT/"backend/cmd/api/limited.go").read_text()
        self.assertEqual(pairs,set(re.findall(r'"([A-Z]+ /[^"]+)"',go)))
        self.assertEqual(len(routes),text.count("proxy_pass "))
        self.assertEqual(2,text.count("listen 127.0.0.1:19443 ssl"))
        self.assertNotIn("superso.live",text)
        for token in ("ssl_verify_client on;","ssl_reject_handshake on;","proxy_pass_request_headers off;",
                      "if ($http_host !=","if ($ssl_server_name !=","if ($request_uri != $uri)",
                      "if ($http_sec_fetch_site = cross-site)","write:https://owner-","location / { return 404; }"):
            self.assertIn(token,text)

    def test_nginx_syntax(self):
        # Substitute only disposable runtime and certificate paths. nginx -t exits
        # after parsing. Generate a fresh local certificate, never print it.
        command = shutil.which("nginx")
        self.assertIsNotNone(command,"nginx is required")
        draft=os.environ.get("OWNER_REVIEW_CONF")
        text=Path(draft).read_text() if draft else self.generate()
        text=text.replace(profile.RUN,str(self.base)).replace(profile.CRED,str(self.base))
        (self.base/"owner.conf").write_text(text)
        env={"HOME":str(self.base),"PATH":os.environ["PATH"]}
        subprocess.run(["openssl","req","-new","-x509","-newkey","rsa:2048","-nodes","-days","1",
                        "-subj","/CN=owner-fixture.invalid","-keyout","server.key","-out","server.pem"],
                       check=True,cwd=self.base,env=env,capture_output=True)
        shutil.copyfile(self.base/"server.pem",self.base/"client-ca.pem")
        result=subprocess.run([command,"-t","-e","stderr","-p",str(self.base)+"/","-c","owner.conf"],
                              cwd=self.base,env=env,capture_output=True)
        self.assertEqual(result.returncode,0,"nginx -t rejected offline template")


if __name__ == "__main__":
    unittest.main(verbosity=2)
