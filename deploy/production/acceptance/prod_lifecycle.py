#!/usr/bin/env python3
"""Production Functions lifecycle acceptance (ENG-048 Agent 07; owner-only, development-environment projects only).

Adapted from the staging owner-run driver (sig2c owner_run.fixed2.py). Run it on the owner's Mac, after R2 is live:

  python3 -I prod_lifecycle.py <project-id> [--base URL] [--client-cert PEM --client-key PEM]  < jwt.txt
  python3 -I prod_lifecycle.py <project-id> --dry-run          (prints the plan; no network, no token)
  python3 -I prod_lifecycle.py <project-id> --new-run < jwt.txt (keeps the old state file as <project>.json.<UTC>)

* Base URL allowlist: https://api.superso.live/api/v1 (default) or a local tunnel http://127.0.0.1:<port>/api/v1 or
  http://localhost:<port>/api/v1. Any other value is refused. Redirects are refused (the bearer token never follows one).
* The owner JWT is read from the first line of stdin. It is never printed, logged or stored.
* The project must be a DEVELOPMENT-environment project: GET /projects/<id> is read before any write, on every run.
  A production-environment project (or any other value) is refused and nothing is written.
* Steps: function -> source (multipart) -> validate -> build (poll) -> version (artifact) -> configuration ->
  deployment (readiness, poll to ready) -> activate -> invoke (sync) -> result -> logs.
* Fresh fixture per run: a unique function name and a unique log line (run nonce). The handler must return
  {"fixture": "superso-prod-acceptance/1", "sum": 42, "product": 440} for {"a": 20, "b": 22}, and the execution logs must
  contain the run's fixture log line exactly once.
* Resumable: ~/.superso-prod-acceptance/<project>.json (0600; ids, states, idempotency keys, nonce, timings; no token).
  A rerun continues after the last completed step and every POST reuses its stored Idempotency-Key.
* Output: ids, states, timings and the result only. Exit 0 = ACCEPTANCE PASS; any other exit = HOLD/REFUSED (rerun to resume).
"""
import argparse, datetime, hashlib, io, json, re, ssl, sys, time, urllib.error, urllib.parse, urllib.request, uuid, zipfile
from pathlib import Path as P

PROD_BASE = "https://api.superso.live/api/v1"
FIXTURE = "superso-prod-acceptance/1"
INPUT = {"a": 20, "b": 22}
EXPECTED = {"fixture": FIXTURE, "product": 440, "sum": 42}
STEPS = ["environment", "function", "source", "validate", "build", "version", "configuration", "deployment", "activate", "invoke", "logs"]
WAIT_BUILD = ["queued", "leased", "running", "retry_wait"]
WAIT_EXEC = ["queued", "leased", "running", "retry_wait"]
MANIFEST = {"runtime_id": "python-v1", "entry_point": "handler.py", "dependency_manifest": "requirements.txt", "lockfile": "requirements.txt", "protocol": "superso.functions/1"}
CONFIG = {"environment_variables": {}, "secrets": [], "grants": [],
          "limits": {"memory_mib": 256, "cpu_millis": 1000, "deadline_seconds": 60, "tmp_mib": 64},
          "invocation_policy": {"mode": "authenticated", "allowed_key_ids": [], "max_per_minute": 10},
          "retry_policy": {"mode": "none", "max_attempts": 1, "side_effects": "none"}}


class Hold(SystemExit):
    pass


def allowed_base(url):
    """Return the normalised base URL if it is on the allowlist, else None."""
    if url.rstrip("/") == PROD_BASE:
        return PROD_BASE
    u = urllib.parse.urlsplit(url)
    if u.scheme == "http" and u.hostname in ("127.0.0.1", "localhost") and u.port and u.path.rstrip("/") == "/api/v1" \
            and not u.username and not u.password and not u.query and not u.fragment and u.netloc == f"{u.hostname}:{u.port}":
        return f"http://{u.hostname}:{u.port}/api/v1"
    return None


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        raise Hold(f"HOLD refused redirect HTTP {code} (the bearer token never follows a redirect)")


def archive(handler):
    buf = io.BytesIO()
    with zipfile.ZipFile(buf, "w", zipfile.ZIP_DEFLATED) as z:
        for n, b in (("handler.py", handler), ("manifest.json", json.dumps(MANIFEST, separators=(",", ":")).encode()), ("requirements.txt", b"# No dependencies.\n")):
            i = zipfile.ZipInfo(n, (2026, 1, 1, 0, 0, 0)); i.external_attr = 0o644 << 16; z.writestr(i, b)
    return buf.getvalue()


def handler_source(log_line):
    return (f'def handler(data, context):\n    print({log_line!r})\n    a, b = int(data["a"]), int(data["b"])\n'
            f'    return {{"fixture": {FIXTURE!r}, "sum": a + b, "product": a * b}}\n').encode()


def plan_text(project, base, state_path):
    lines = [f"PLAN production Functions lifecycle acceptance (no request is sent in --dry-run)",
             f"  base         {base}",
             f"  project      {project} (must read environment=development, else REFUSED before any write)",
             f"  state        {state_path} (0600; ids, idempotency keys, nonce, timings; never the token)",
             f"  fixture      {FIXTURE}; input {json.dumps(INPUT)}; expected {json.dumps(EXPECTED, sort_keys=True)}; one log line"]
    calls = [("environment", "GET  /projects/<project>"),
             ("function", "POST /projects/<project>/functions {name: prod-accept-<nonce8>, runtime_id: python-v1}"),
             ("source", "POST .../functions/<f>/sources (multipart: archive source.zip, manifest, sha256)"),
             ("validate", "POST .../sources/<s>/validate (valid must be true)"),
             ("build", "POST .../builds {source_id}; poll GET .../builds/<b> until terminal (must be succeeded)"),
             ("version", "GET  .../versions/<v> (runtime python-v1, build id, artifact id + sha256)"),
             ("configuration", "POST .../configurations (authenticated, 256 MiB, 60 s, no retries)"),
             ("deployment", "POST .../deployments {version_id, configuration_id}; poll until ready (<= 3 preparations)"),
             ("activate", "GET  .../functions/<f> (generation); POST .../deployments/<d>/activate {expected_generation}"),
             ("invoke", "POST .../invoke {input, mode: sync} (<= 3 attempts); GET .../executions/<e>/result if accepted"),
             ("logs", "GET  .../executions/<e>/logs (exactly one fixture log line); GET .../executions/<e>")]
    lines += [f"  {i:2d}. {s:13s} {c}" for i, (s, c) in enumerate(calls, 1)]
    return "\n".join(lines)


def main(argv=None, stdin=None):
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("project")
    ap.add_argument("--base", default=PROD_BASE)
    ap.add_argument("--dry-run", action="store_true")
    ap.add_argument("--new-run", action="store_true", help="keep the existing state file aside and start a fresh fixture")
    ap.add_argument("--client-cert", help="owner client certificate (PEM), if the API endpoint requires it")
    ap.add_argument("--client-key", help="key for --client-cert (OpenSSL prompts on the terminal if it is encrypted)")
    ap.add_argument("--state-dir", default=str(P.home() / ".superso-prod-acceptance"))
    ap.add_argument("--poll-interval", type=float, default=2.0, help=argparse.SUPPRESS)
    ap.add_argument("--retry-wait", type=float, default=5.0, help=argparse.SUPPRESS)
    a = ap.parse_args(argv)
    stdin = stdin if stdin is not None else sys.stdin
    try:
        project = str(uuid.UUID(a.project))
    except ValueError:
        raise Hold("REFUSED project must be a UUID")
    base = allowed_base(a.base)
    if base is None:
        raise Hold(f"REFUSED base URL not allowed (only {PROD_BASE} or http://127.0.0.1:<port>/api/v1 / http://localhost:<port>/api/v1)")
    sdir = P(a.state_dir); state_path = sdir / (project + ".json")
    if a.dry_run:
        print(plan_text(project, base, state_path)); return 0
    jwt = stdin.readline().strip()
    if jwt.count(".") != 2 or any(c.isspace() for c in jwt):
        raise Hold("REFUSED a JWT is required on the first line of stdin")
    if bool(a.client_cert) != bool(a.client_key):
        raise Hold("REFUSED --client-cert and --client-key go together")

    sdir.mkdir(mode=0o700, parents=True, exist_ok=True); sdir.chmod(0o700)
    if a.new_run and state_path.exists():
        kept = state_path.with_name(state_path.name + "." + time.strftime("%Y%m%dT%H%M%SZ", time.gmtime()))
        state_path.rename(kept); print(f"previous state kept at {kept}")
    st = json.loads(state_path.read_text()) if state_path.exists() else {}
    st.setdefault("keys", {}); st.setdefault("t", {}); st.setdefault("done", [])
    if "nonce" not in st:
        st["nonce"] = uuid.uuid4().hex
    st.setdefault("base", base)
    if st["base"] != base:
        raise Hold(f"REFUSED state was recorded against {st['base']}; use --new-run or the same --base")
    nonce = st["nonce"]; log_line = f"{FIXTURE} log {nonce}"; fname = f"prod-accept-{nonce[:8]}"

    def save():
        tmp = state_path.with_name(state_path.name + ".tmp")
        tmp.write_text(json.dumps(st, indent=1, sort_keys=True)); tmp.chmod(0o600); tmp.replace(state_path)

    save()
    handlers = [NoRedirect()]
    if base.startswith("https://"):
        ctx = ssl.create_default_context()
        if a.client_cert:
            ctx.load_cert_chain(a.client_cert, a.client_key)
        handlers.append(urllib.request.HTTPSHandler(context=ctx))
    opener = urllib.request.build_opener(*handlers)

    def key(step):
        if step not in st["keys"]:
            st["keys"][step] = str(uuid.uuid4()); save()
        return st["keys"][step]

    def show(path):
        return path.replace(project, "<project>")

    def call(method, path, body=None, step=None, ctype="application/json"):
        data = body if isinstance(body, bytes) or body is None else json.dumps(body).encode()
        req = urllib.request.Request(base + path, data=data, method=method, headers={"Authorization": "Bearer " + jwt, "Accept": "application/json"})
        if data is not None:
            req.add_header("Content-Type", ctype)
        if step:
            req.add_header("Idempotency-Key", key(step))
        for attempt in range(1, 10):
            try:
                with opener.open(req, timeout=60) as r:
                    v = json.load(r)
                break
            except urllib.error.HTTPError as e:
                try:
                    err = json.load(e).get("error", {}) or {}
                    msg, code = str(err.get("message", ""))[:200], str(err.get("code", ""))[:64]
                except Exception:
                    msg, code = "", ""
                # observer-gated first sight: denied once, the record follows within ~5 s; retry the SAME request (same key)
                if attempt < 9 and (e.code == 503 or (e.code == 422 and code == "RUNTIME_UNSUPPORTED")):
                    print(f"  wait {method} {show(path)}: HTTP {e.code} {code}, retry {attempt}", flush=True)
                    time.sleep(a.retry_wait); continue
                raise Hold(f"HOLD {method} {show(path)}: HTTP {e.code} {code} {msg}".rstrip())
            except urllib.error.URLError as e:
                raise Hold(f"HOLD {method} {show(path)}: connection failed ({type(e.reason).__name__})")
        if not isinstance(v, dict) or not v.get("success"):
            raise Hold(f"HOLD {method} {show(path)}: unsuccessful response")
        return v["data"]

    def poll(path, waiting, limit=360):
        t0 = time.monotonic()
        while True:
            v = call("GET", path)
            if v.get("state") not in waiting:
                return v
            if time.monotonic() - t0 > limit:
                raise Hold(f"HOLD timeout waiting on {show(path)} (state {v.get('state')}); rerun to continue")
            time.sleep(a.poll_interval)

    def done(step, **kw):
        st.update(kw)
        if step not in st["done"]:
            st["done"].append(step)
        save()
        print(f"{step:13s} ok", " ".join(f"{k}={v}" for k, v in kw.items()), flush=True)

    def timed(step, fn):
        t0 = time.time(); out = fn(); st["t"][step] = round(time.time() - t0, 3); save(); return out

    is_done = lambda s: s in st["done"]
    F = lambda: f"/projects/{project}/functions/{st['function']}"
    st.setdefault("window_start", time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())); save()

    # 1. environment gate: every run, before any write
    proj = call("GET", f"/projects/{project}")
    env = proj.get("environment") if isinstance(proj, dict) else None
    if env != "development" or str(proj.get("id", project)) != project:
        raise Hold(f"REFUSED project environment is {env!r}: production Functions acceptance runs only on a development-environment project")
    done("environment", environment=env)

    if not is_done("function"):
        v = timed("function", lambda: call("POST", f"/projects/{project}/functions", {"name": fname, "runtime_id": "python-v1"}, "function"))
        done("function", function=v["id"], function_state=v.get("state"), function_name=fname)
    if not is_done("source"):
        z = archive(handler_source(log_line)); sha = hashlib.sha256(z).hexdigest(); bd = "superso" + uuid.uuid4().hex
        parts = [(b'Content-Disposition: form-data; name="archive"; filename="source.zip"\r\nContent-Type: application/zip\r\n\r\n', z),
                 (b'Content-Disposition: form-data; name="manifest"\r\nContent-Type: application/json\r\n\r\n', json.dumps(MANIFEST).encode()),
                 (b'Content-Disposition: form-data; name="sha256"\r\n\r\n', sha.encode())]
        body = b"".join(b"--" + bd.encode() + b"\r\n" + h + b + b"\r\n" for h, b in parts) + b"--" + bd.encode() + b"--\r\n"
        v = timed("source", lambda: call("POST", F() + "/sources", body, "source", "multipart/form-data; boundary=" + bd))
        if v.get("sha256") != sha:
            raise Hold("HOLD source sha256 returned by the API differs from the uploaded archive")
        done("source", source=v["id"], source_state=v.get("state"), source_sha256=sha[:16])
    if not is_done("validate"):
        v = timed("validate", lambda: call("POST", F() + f"/sources/{st['source']}/validate", None, "validate"))
        if v.get("valid") is not True:
            raise Hold(f"HOLD validation failed ({len(v.get('diagnostics') or [])} diagnostics)")
        done("validate", valid=True)
    if not is_done("build"):
        if "build" not in st:
            st["build"] = call("POST", F() + "/builds", {"source_id": st["source"]}, "build")["id"]; save()
        v = timed("build", lambda: poll(F() + f"/builds/{st['build']}", WAIT_BUILD))
        if v.get("state") != "succeeded":
            raise Hold(f"HOLD build {st['build']} ended {v.get('state')} ({v.get('error_code')})")
        done("build", build=v["id"], build_state=v["state"], version=v["version_id"])
    if not is_done("version"):
        v = call("GET", F() + f"/versions/{st['version']}")
        if v.get("runtime_id") != "python-v1" or v.get("build_id") != st["build"] or not v.get("artifact_id") or not re.fullmatch(r"[0-9a-f]{64}", str(v.get("sha256", ""))):
            raise Hold("HOLD version does not match the build (runtime, build id, artifact id or sha256)")
        done("version", artifact=v["artifact_id"], artifact_sha256=v["sha256"])
    if not is_done("configuration"):
        v = call("POST", F() + "/configurations", CONFIG, "configuration")
        done("configuration", configuration=v["id"])
    if not is_done("deployment"):
        v = {"state": None}
        for _ in range(3):  # readiness bindings are observer-gated per job: up to 3 preparations, all reported
            if "deployment" not in st:
                n = st.get("readiness_attempts", 0) + 1
                st["deployment"] = call("POST", F() + "/deployments", {"version_id": st["version"], "configuration_id": st["configuration"]}, "deployment" if n == 1 else f"deployment-{n}")["id"]
                st["readiness_attempts"] = n; save()
            v = timed("readiness", lambda: poll(F() + f"/deployments/{st['deployment']}", ["preparing"]))
            if v.get("state") == "ready":
                break
            print(f"readiness attempt {st['readiness_attempts']}: deployment {st['deployment']} {v.get('state')}", flush=True)
            del st["deployment"]; save()
        if v.get("state") != "ready":
            raise Hold(f"HOLD deployment not ready after {st.get('readiness_attempts')} preparations")
        done("deployment", deployment=v["id"], deployment_state=v["state"], readiness_attempts=st["readiness_attempts"])
    if not is_done("activate"):
        g = call("GET", F())["generation"]
        v = timed("activate", lambda: call("POST", F() + f"/deployments/{st['deployment']}/activate", {"expected_generation": g}, "activate"))
        if v.get("state") != "active":
            raise Hold(f"HOLD activation state {v.get('state')}")
        done("activate", deployment_state="active")
    if not is_done("invoke"):
        r, ex, t0 = {}, None, time.time()
        for _ in range(3):  # the execution cohort binding is denied on first sight; a later invocation finds the record
            t0 = time.time()
            st["invoke_attempts"] = st.get("invoke_attempts", 0) + 1; save()
            n = st["invoke_attempts"]
            o = call("POST", F() + "/invoke", {"input": INPUT, "mode": "sync"}, "invoke" if n == 1 else f"invoke-{n}")
            ex = o["execution"]["id"]
            r = o.get("result") if o.get("kind") == "completed" else None
            if r is None:
                poll(F() + f"/executions/{ex}", WAIT_EXEC, 120)
                r = call("GET", F() + f"/executions/{ex}/result")
            if r.get("state") == "succeeded":
                break
            print(f"invoke attempt {n}: execution {ex} {r.get('state')}", flush=True)
        st["t"]["invoke_to_result"] = round(time.time() - t0, 3); save()
        ok = r.get("state") == "succeeded" and r.get("output") == EXPECTED
        done("invoke", execution=ex, result_state=r.get("state"), output=json.dumps(r.get("output"), sort_keys=True), expected_match=ok)
        if not ok:
            raise Hold("HOLD the function result differs from the expected fixture result (sum 42, product 440)")
    if not is_done("logs"):
        def tsp(x):
            return datetime.datetime.fromisoformat(x.replace("Z", "+00:00")).timestamp()
        lg = call("GET", F() + f"/executions/{st['execution']}/logs")
        items = lg.get("items") or []
        mine = [i for i in items if str(i.get("message", "")).strip() == log_line]
        if len(mine) != 1:
            raise Hold(f"HOLD expected exactly one fixture log line, found {len(mine)} (of {len(items)} entries)")
        ex = call("GET", F() + f"/executions/{st['execution']}")
        n3 = round((tsp(mine[0]["timestamp"]) - tsp(ex["created_at"])) * 1000)
        done("logs", log_entries=len(items), log_complete=lg.get("complete"), fixture_log_lines=1, log_after_start_ms=n3)
    st.setdefault("window_end", time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())); save()
    print("TIMINGS (s)", json.dumps(st["t"], sort_keys=True))
    print("RESULT", st.get("output"), "expected_match=True")
    print("ACCEPTANCE PASS", json.dumps({k: st[k] for k in ("function", "source", "build", "version", "artifact", "configuration", "deployment", "execution", "window_start", "window_end") if k in st}, sort_keys=True))
    return 0


if __name__ == "__main__":
    sys.exit(main())
