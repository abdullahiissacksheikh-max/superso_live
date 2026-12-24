"""Start a clean local app-server and ask for its skill index; no model turn."""
import json
import os
import pathlib
import selectors
import subprocess
import sys
import tempfile
import time

expected = pathlib.Path(sys.argv[1]).resolve()
with tempfile.TemporaryDirectory(prefix="superso-codex-discovery-") as cwd:
    proc = subprocess.Popen(["codex", "app-server"], cwd=cwd, stdin=subprocess.PIPE,
                            stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, bufsize=0)
    sel = selectors.DefaultSelector()
    sel.register(proc.stdout, selectors.EVENT_READ)
    pending = b""
    def send(data):
        proc.stdin.write((json.dumps(data) + "\n").encode())
    def response(identifier):
        global pending
        end = time.monotonic() + 15
        while time.monotonic() < end:
            if b"\n" in pending:
                line, pending = pending.split(b"\n", 1)
                obj = json.loads(line)
                if obj.get("id") == identifier:
                    if "error" in obj:
                        raise RuntimeError(obj["error"])
                    return obj["result"]
                continue
            if not sel.select(max(0, end - time.monotonic())):
                break
            data = os.read(proc.stdout.fileno(), 65536)
            if not data:
                raise RuntimeError("App server closed stdout")
            pending += data
        raise RuntimeError("Timed out waiting for app server")
    try:
        send({"id":1,"method":"initialize","params":{"clientInfo":{"name":"superso_flutter_skill_check","version":"1.0.0"}}})
        response(1)
        send({"method":"initialized"})
        send({"id":2,"method":"skills/list","params":{"cwds":[cwd],"forceReload":True}})
        result = response(2)
        matches = [s for e in result["data"] for s in e["skills"] if s.get("name") == expected.parent.name]
        assert len(matches) == 1, f"Expected one {expected.parent.name} entry, found {len(matches)}"
        skill = matches[0]
        assert pathlib.Path(skill["path"]).resolve() == expected
        assert skill["enabled"] and "v0.8.0" in skill["description"]
        print("PASS: fresh Codex app-server discovers enabled user skill from an unrelated directory")
    finally:
        proc.terminate()
        try:
            proc.wait(timeout=2)
        except subprocess.TimeoutExpired:
            proc.kill()
            proc.wait()
