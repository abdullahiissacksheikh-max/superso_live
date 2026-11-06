"""Static check: every Media Admin API call in frontend/src/services/media.service.ts
resolves to a registered admin route (docs/internal/media-routes.txt)."""
import re, sys
ROOT = sys.argv[1]
src = open(f"{ROOT}/frontend/src/services/media.service.ts").read()
routes = [l.split(" ", 1) for l in open(f"{ROOT}/docs/internal/media-routes.txt").read().splitlines() if l.split(" ")[1].startswith("/api/v1/projects")]
calls = []
for m in re.finditer(r"\b(get|getPage|post|put|patch|del|remove|request)\s*<[^>]*?>\s*\(\s*`([^`]+)`", src, re.S):
    verb = {"get": "GET", "getPage": "GET", "post": "POST", "put": "PUT", "patch": "PATCH", "del": "DELETE", "remove": "DELETE"}.get(m.group(1), "?")
    calls.append((verb, m.group(2), src[:m.start()].count("\n") + 1))
for m in re.finditer(r"\b(get|getPage|post|put|patch|del|remove)\s*\(\s*`([^`]+)`", src):
    verb = {"get": "GET", "getPage": "GET", "post": "POST", "put": "PUT", "patch": "PATCH", "del": "DELETE", "remove": "DELETE"}[m.group(1)]
    calls.append((verb, m.group(2), src[:m.start()].count("\n") + 1))
types = open(f"{ROOT}/frontend/src/types/media.types.ts").read()
def union(name):
    m = re.search(r"export type " + name + r"\s*=([^;]+);", types, re.S)
    return re.findall(r"'([a-z-]+)'", m.group(1)) if m else []
DISPATCH = {"${action}": None, "${decision}": union("WaitingDecision")}
def variants(tmpl, fn_src):
    for var in ("${action}", "${decision}"):
        if tmpl.endswith("/" + var):
            if var == "${decision}": vals = union("WaitingDecision")
            else:
                typ = re.search(r"action: (\w+)", fn_src).group(1)
                vals = union(typ)
            return [tmpl[: -len(var)] + v for v in vals]
    return [tmpl]
for m in re.finditer(r"\b(get|getPage|post|put|patch|del)\s*<[^>]*?>\s*\(\s*sess\(projectId, sessionId\)\s*,", src):
    verb = {"get": "GET", "getPage": "GET", "post": "POST", "put": "PUT", "patch": "PATCH", "del": "DELETE"}[m.group(1)]
    calls.append((verb, "${sess(projectId, sessionId)}", src[:m.start()].count("\n") + 1))
def expand(t):
    t = t.replace("${base(projectId)}", "/projects/X/media").replace("${sess(projectId, sessionId)}", "/projects/X/media/sessions/X")
    return re.sub(r"\$\{[^}]*\}", "X", t)
def to_re(p): return re.compile("^" + "/".join("[^/]+" if s.startswith(":") else re.escape(s) for s in p.split("/")) + "$")
comp = [(m, p, to_re(p)) for m, p in routes]
bad = []; covered = set()
for verb, tmpl, line in calls:
    lines = src.split("\n"); fn_src = "\n".join(lines[max(0, line - 12):line])
    for v in variants(tmpl, fn_src):
        full = "/api/v1" + expand(v)
        hits = [(m, p) for m, p, r in comp if m == verb and r.match(full)]
        if not hits: bad.append(f"line {line}: {verb} {full}")
        lit = [h for h in hits if not h[1].endswith(":participantId") or "/X/" not in full]
        for h in hits: covered.add(h)
print(f"frontend admin calls: {len(calls)}; admin routes: {len(routes)}; routes used by dashboard: {len(covered)}")
for b in bad: print("NO ROUTE", b)
print("admin routes not used by the dashboard:")
for m, p in routes:
    if (m, p) not in covered: print("  ", m, p)
sys.exit(1 if bad else 0)
