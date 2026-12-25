#!/usr/bin/env python3
"""Offline tests for prod_lifecycle.py against a small local mock of the Functions API (pattern of sig2c test/mock_api.py).
No network beyond 127.0.0.1, no real token. Run: python3 -I test_prod_lifecycle.py"""
import hashlib, io, json, os, re, stat, subprocess, sys, tempfile, threading, zipfile
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path as P

HERE = P(__file__).resolve().parent
DRIVER = HERE / "prod_lifecycle.py"
TOKEN = "eyJtb2NrIjoxfQ.eyJzdWIiOiJvd25lciJ9.c2lnbmF0dXJlLW1vY2s"
PROJECT = "11111111-1111-4111-8111-111111111111"
ok = lambda d: json.dumps({"success": True, "data": d}).encode()


class Mock:
    def __init__(self):
        self.reset()

    def reset(self, **kw):
        self.env = "development"; self.fail_build_poll = None; self.wrong_output = False; self.extra_log = False
        self.redirect_env = False; self.deny_first_invoke = False
        self.posts = []; self.reqs = []; self.build_polls = 0; self.handler = b""; self.invokes = 0
        self.__dict__.update(kw)


M = Mock()


class H(BaseHTTPRequestHandler):
    def log_message(self, *a):
        pass

    def send(self, code, b, extra=None):
        self.send_response(code); self.send_header("Content-Type", "application/json")
        for k, v in (extra or {}).items():
            self.send_header(k, v)
        self.end_headers(); self.wfile.write(b)

    def auth(self):
        M.reqs.append((self.command, self.path))
        if self.headers.get("Authorization") != "Bearer " + TOKEN:
            self.send(401, b'{"success":false}'); return False
        return True

    def do_POST(self):
        if not self.auth():
            return
        n = int(self.headers.get("Content-Length", 0)); body = self.rfile.read(n); k = self.headers.get("Idempotency-Key")
        p = self.path; M.posts.append((p.split("/")[-1], k))
        assert k, "every POST carries an Idempotency-Key"
        if p.endswith("/functions"):
            b = json.loads(body); assert re.fullmatch(r"prod-accept-[0-9a-f]{8}", b["name"]) and b["runtime_id"] == "python-v1"
            return self.send(201, ok({"id": "f1", "state": "draft"}))
        if p.endswith("/sources"):
            assert b'name="archive"; filename="source.zip"' in body and b'name="manifest"' in body and b'name="sha256"' in body
            z = body.split(b"application/zip\r\n\r\n")[1].split(b"\r\n--superso")[0]
            M.handler = zipfile.ZipFile(io.BytesIO(z)).read("handler.py")
            return self.send(201, ok({"id": "s1", "state": "quarantined", "sha256": hashlib.sha256(z).hexdigest()}))
        if p.endswith("/validate"):
            return self.send(200, ok({"valid": True, "diagnostics": []}))
        if p.endswith("/builds"):
            assert json.loads(body) == {"source_id": "s1"}
            return self.send(201, ok({"id": "b1", "state": "queued"}))
        if p.endswith("/configurations"):
            c = json.loads(body); assert c["invocation_policy"]["mode"] == "authenticated" and c["limits"]["deadline_seconds"] <= 60
            return self.send(201, ok({"id": "c1"}))
        if p.endswith("/deployments"):
            return self.send(201, ok({"id": "d1", "state": "preparing"}))
        if p.endswith("/activate"):
            assert json.loads(body) == {"expected_generation": 3}
            return self.send(200, ok({"id": "d1", "state": "active"}))
        if p.endswith("/invoke"):
            M.invokes += 1
            if M.deny_first_invoke and M.invokes == 1:
                return self.send(503, json.dumps({"success": False, "error": {"code": "UNAVAILABLE", "message": "observer record pending"}}).encode())
            i = json.loads(body)["input"]; assert json.loads(body)["mode"] == "sync"
            ns = {}; exec(M.handler, ns)  # the uploaded fixture handler, run locally (mock runtime)
            import contextlib
            with contextlib.redirect_stdout(io.StringIO()):
                out = ns["handler"](i, None)
            if M.wrong_output:
                out["sum"] += 1
            return self.send(200, ok({"kind": "completed", "execution": {"id": "e1"}, "result": {"state": "succeeded", "output": out}}))
        self.send(404, b"{}")

    def do_GET(self):
        if not self.auth():
            return
        p = self.path
        if p.endswith(f"/projects/{PROJECT}"):
            if M.redirect_env:
                return self.send(302, b"", {"Location": "http://127.0.0.1:9/elsewhere"})
            return self.send(200, ok({"id": PROJECT, "environment": M.env, "name": "acceptance"}))
        if "/builds/b1" in p:
            M.build_polls += 1
            if M.fail_build_poll == M.build_polls:
                return self.send(500, json.dumps({"success": False, "error": {"code": "INTERNAL", "message": "injected outage"}}).encode())
            return self.send(200, ok({"id": "b1", "state": "succeeded" if M.build_polls > 3 else "running", "version_id": "v1"}))
        if "/versions/v1" in p:
            return self.send(200, ok({"runtime_id": "python-v1", "build_id": "b1", "artifact_id": "a1", "sha256": "ab" * 32}))
        if "/deployments/d1" in p:
            return self.send(200, ok({"id": "d1", "state": "ready"}))
        if p.endswith("/executions/e1/logs"):
            line = re.search(rb"print\('([^']*)'\)", M.handler).group(1).decode()
            items = [{"timestamp": "2026-12-26T10:00:00.250Z", "message": line}, {"timestamp": "2026-12-26T10:00:01Z", "message": "runtime: done"}]
            if M.extra_log:
                items.append({"timestamp": "2026-12-26T10:00:01.5Z", "message": line})
            return self.send(200, ok({"items": items, "complete": True}))
        if p.endswith("/executions/e1"):
            return self.send(200, ok({"id": "e1", "created_at": "2026-12-26T10:00:00Z", "state": "succeeded"}))
        if p.endswith("/functions/f1"):
            return self.send(200, ok({"id": "f1", "generation": 3}))
        self.send(404, b"{}")


srv = ThreadingHTTPServer(("127.0.0.1", 0), H); threading.Thread(target=srv.serve_forever, daemon=True).start()
BASE = f"http://127.0.0.1:{srv.server_address[1]}/api/v1"
FAILS = []


def run(sd, *extra, stdin=TOKEN + "\n", base=BASE, project=PROJECT):
    args = [sys.executable, "-I", str(DRIVER), project, "--base", base, "--state-dir", str(sd), "--poll-interval", "0.01", "--retry-wait", "0.01", *extra]
    return subprocess.run(args, input=stdin, capture_output=True, text=True, timeout=60)


def check(name, cond, detail=""):
    print(("pass: " if cond else "FAIL: ") + name)
    if not cond:
        FAILS.append(name); print(detail[-2000:])


def no_token(sd, *outs):
    blob = "".join(outs) + "".join(f.read_text() for f in P(sd).glob("*"))
    return TOKEN not in blob and TOKEN.split(".")[2] not in blob


tmp = P(tempfile.mkdtemp(prefix="prodacc-"))

# 1. dry run: plan only, no request, no token needed
M.reset(); sd = tmp / "dry"; r = run(sd, "--dry-run", stdin="")
check("dry-run prints the plan, sends no request and needs no token", r.returncode == 0 and "PLAN" in r.stdout and "logs" in r.stdout and M.reqs == [] and not sd.exists(), r.stdout + r.stderr)

# 2. base URL allowlist
bad = ["https://evil.example/api/v1", "http://api.superso.live/api/v1", "https://api.superso.live.evil.example/api/v1", "http://10.0.0.1:8080/api/v1",
       "http://127.0.0.1/api/v1", "http://user@127.0.0.1:1/api/v1", "http://127.0.0.1:1/other"]
res = [run(tmp / "bad", base=b) for b in bad]
check("base URL outside the allowlist is refused before any request", all(x.returncode != 0 and "REFUSED base URL" in x.stderr for x in res) and M.reqs == [], "\n".join(x.stderr for x in res))
r = run(tmp / "dry2", "--dry-run", base="https://api.superso.live/api/v1/", stdin="")
check("production base https://api.superso.live/api/v1 is allowed", r.returncode == 0 and "https://api.superso.live/api/v1" in r.stdout, r.stderr)

# 3. token required on stdin; bad project id
r = run(tmp / "nt", stdin="\n")
check("missing JWT on stdin is refused", r.returncode != 0 and "JWT" in r.stderr and M.reqs == [], r.stderr)
r = run(tmp / "np", project="not-a-uuid")
check("non-UUID project is refused", r.returncode != 0 and "UUID" in r.stderr, r.stderr)

# 4. production-environment project refused, nothing written
for env in ("production", None, "staging"):
    M.reset(env=env); r = run(tmp / f"env-{env}")
    check(f"environment={env!r} project is refused with no write", r.returncode != 0 and "REFUSED project environment" in r.stderr and M.posts == [], r.stdout + r.stderr)

# 5. redirect refused (token never follows)
M.reset(redirect_env=True); r = run(tmp / "redir")
check("redirect is refused", r.returncode != 0 and "refused redirect" in r.stderr and M.posts == [] and len(M.reqs) == 1, r.stdout + r.stderr)

# 6. full lifecycle with an injected outage, then resume
M.reset(fail_build_poll=2, deny_first_invoke=True); sd = tmp / "full"
r1 = run(sd); first = list(M.posts)
check("run 1 HOLDs on the injected build-poll failure", r1.returncode != 0 and "HOLD GET" in r1.stderr and "HTTP 500" in r1.stderr, r1.stdout + r1.stderr)
M.fail_build_poll = None
r2 = run(sd); later = M.posts[len(first):]
check("run 2 resumes and passes", r2.returncode == 0 and "ACCEPTANCE PASS" in r2.stdout, r2.stdout + r2.stderr)
check("resume does not re-post function/source/validate", [x for x in later if x[0] in ("functions", "sources", "validate")] == [], str(later))
check("build POST happened once (key stored)", len([k for s, k in M.posts if s == "builds"]) == 1, str(M.posts))
check("result sum 42 / product 440 asserted", '"product": 440' in r2.stdout and '"sum": 42' in r2.stdout and "expected_match=True" in r2.stdout, r2.stdout)
check("exactly one fixture log line asserted", "fixture_log_lines=1" in r2.stdout and "log_after_start_ms=250" in r2.stdout, r2.stdout)
check("503 on first invoke retried with the same Idempotency-Key", len({k for s, k in M.posts if s == "invoke"}) == 1 and M.invokes == 2, str(M.posts))
st = json.loads((sd / f"{PROJECT}.json").read_text())
check("state file 0600, dir 0700", stat.S_IMODE((sd / f"{PROJECT}.json").stat().st_mode) == 0o600 and stat.S_IMODE(sd.stat().st_mode) == 0o700)
check("token never in stdout/stderr/state", no_token(sd, r1.stdout, r1.stderr, r2.stdout, r2.stderr))
check("fixture is unique per run (nonce in name and log line)", re.fullmatch(r"[0-9a-f]{32}", st["nonce"]) and st["nonce"].encode() in M.handler and st["function_name"] == "prod-accept-" + st["nonce"][:8])
check("only ids/states/timings/result printed (no project id)", PROJECT not in r1.stdout + r2.stdout + r1.stderr + r2.stderr, r2.stdout)
r3 = run(sd)
check("rerun after completion re-checks the environment and posts nothing", r3.returncode == 0 and len(M.posts) == len(first) + len(later), r3.stdout)
nonce1 = st["nonce"]; M.reset(); r4 = run(sd, "--new-run")
st4 = json.loads((sd / f"{PROJECT}.json").read_text())
check("--new-run keeps the old state and uses a fresh fixture", r4.returncode == 0 and st4["nonce"] != nonce1 and len(list(sd.glob(f"{PROJECT}.json.*"))) == 1, r4.stdout + r4.stderr)

# 7. wrong result and duplicate log line both HOLD
M.reset(wrong_output=True); r = run(tmp / "wrong")
check("wrong result HOLDs", r.returncode != 0 and "differs from the expected" in r.stderr and "expected_match=False" in r.stdout, r.stdout + r.stderr)
M.reset(extra_log=True); r = run(tmp / "dup")
check("two fixture log lines HOLD", r.returncode != 0 and "exactly one fixture log line, found 2" in r.stderr, r.stdout + r.stderr)

# 8. state recorded against another base is refused
M.reset(); r = run(tmp / "full", base=BASE.replace("127.0.0.1", "localhost"))
check("state recorded against another base is refused", r.returncode != 0 and "state was recorded against" in r.stderr, r.stderr)

srv.shutdown()
import shutil; shutil.rmtree(tmp, ignore_errors=True)
print(f"{'FAILED ' + str(len(FAILS)) if FAILS else 'ALL PASS'}")
sys.exit(1 if FAILS else 0)
