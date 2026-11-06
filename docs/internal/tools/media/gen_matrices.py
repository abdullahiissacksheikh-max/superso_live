"""Builds docs/internal/media-api-matrix.md and media-event-matrix.md by
static analysis of every layer (backend routes → handler → service →
repository → tables; JS SDK; Flutter SDK; frontend; docs; Go tests)."""
import glob, json, os, re, sys

ROOT = sys.argv[1]
SPEC = json.load(open(sys.argv[2]))
BE = f"{ROOT}/backend/internal/modules/media"
rd = lambda p: open(p).read()

ROUTES = rd(f"{ROOT}/docs/internal/media-routes.txt").splitlines()
SDK = {l.replace("/v1/media", "", 1) for l in ROUTES if " /v1/media" in l}
ADM = {l.replace("/api/v1/projects/:projectId/media", "", 1) for l in ROUTES if " /api/v1/projects/" in l}
ALL = sorted(SDK | ADM, key=lambda k: (k.split(" ")[1], k.split(" ")[0]))


def to_re(p):
    return re.compile("^" + "/".join("[^/]+" if s.startswith(":") else re.escape(s) for s in p.split("/")) + "$")


def match(method, concrete, pool=ALL):
    hits = [k for k in pool if k.split(" ")[0] == method and to_re(k.split(" ")[1]).match(concrete)]
    lit = [h for h in hits if h.split(" ")[1].count(":") == min(x.split(" ")[1].count(":") for x in hits)] if hits else []
    return lit[0] if lit else None


# ── backend: route → handler ────────────────────────────────────────────────
routes_go = rd(f"{BE}/api/routes.go")
handler = {}
for m in re.finditer(r'm\.(Get|Post|Put|Patch|Delete)\(("[^"]+"|pp\+"/"\+a|vp\+"/"\+a|pp\+"[^"]+"|vp\+"[^"]+"|pp|vp),\s*(.*?)\)(?:\.\.\.)?\n', routes_go):
    meth = m.group(1).upper(); raw = m.group(2); chain = m.group(3)
    h = re.findall(r"h\.(\w+)", chain)
    hname = h[-1] if h else "?"
    pp, vp = "/sessions/:sessionId/participants/:participantId", "/voice-rooms/:roomId/participants/:participantId"
    if "+a" in raw:
        base = pp if raw.startswith("pp") else vp
        body = routes_go[:m.start()]
        lst = re.findall(r"range service\.(\w+)", body)[-1]
        acts = re.search(r"var " + lst + r" = \[\]string\{(.*?)\}", "".join(rd(f) for f in glob.glob(f"{BE}/service/*.go")), re.S).group(1)
        consts = dict(re.findall(r"(\w+)\s*=\s*\"([a-z-]+)\"", "".join(rd(f) for f in glob.glob(f"{BE}/service/*.go"))))
        for c in re.findall(r"\w+", acts):
            handler[f"{meth} {base}/{consts[c]}"] = f"{hname}({consts[c]})"
    else:
        if raw.startswith('"'):
            path = raw.strip('"')
        else:
            path = (pp if raw.startswith("pp") else vp) + (raw.split("+", 1)[1].strip('"') if "+" in raw else "")
        handler[f"{meth} {path}"] = hname
handler["GET /signal"] = "SignalUpgrade→SignalHandle"

# handler → service methods
hsrc = "".join(rd(f) for f in glob.glob(f"{BE}/api/*.go"))
def fn_bodies(src, recv_re):
    out = {}
    for m in re.finditer(r"\nfunc " + recv_re + r"(\w+)\(", src):
        s = m.end(); e = src.find("\nfunc ", s)
        out[m.group(1)] = src[s:e if e > 0 else len(src)]
    return out
hbodies = fn_bodies(hsrc, r"\(h \*Handlers\) ")
ssrc = "".join(rd(f) for f in glob.glob(f"{BE}/service/*.go") if not f.endswith("_test.go"))
sbodies = fn_bodies(ssrc, r"(?:\([a-z]+ \*?\w+\) )?")
rsrc = "".join(rd(f) for f in glob.glob(f"{BE}/repository/*.go"))
rbodies = fn_bodies(rsrc, r"\(s \*Store\) ")


def svc_of(hname):
    base = hname.split("(")[0]
    if base == "SignalUpgrade→SignalHandle":
        return ["PrepareConnection", "ConnectionOpened", "ConnectionClosed"]
    body = hbodies.get(base, "")
    # handler factories return closures; include their bodies
    return sorted(set(re.findall(r"h\.svcs\.(\w+)\(", body)) - {"SFU", "Tokens"})


def repo_of(svcs, depth=3):
    seen, out = set(), set()
    def walk(fn, d):
        if fn in seen or d < 0: return
        seen.add(fn)
        b = sbodies.get(fn, "")
        out.update(re.findall(r"(?:s\.store|tx|st)\.(\w+)\(", b))
        for c in re.findall(r"\bs\.(\w+)\(", b):
            walk(c, d - 1)
    for s in svcs:
        walk(s, depth)
    return sorted(x for x in out if x in rbodies)


MEDIA_TABLES = {"live_sessions", "live_participants", "live_tracks", "live_session_events", "live_logs", "live_usage",
                "media_settings", "permission_requests", "permission_audit_log", "breakout_rooms",
                "breakout_room_participants", "waiting_room_queue", "attendance_records", "speaker_queue_entries"}


def tables_of(repos):
    t = set()
    for r in repos:
        t.update(x for x in re.findall(r"(?:FROM|INTO|UPDATE|JOIN)\s+([a-z_]+)", rbodies[r]) if x in MEDIA_TABLES)
    return sorted(t)


# ── JS SDK: contract cases (exported CASES, dumped by node) ────────────────
HERE = os.path.dirname(os.path.abspath(__file__))
jsmap = {}
for c in json.load(open(f"{HERE}/js_cases.json")):
    k = match(c["method"], c["path"].replace("/media", "", 1))
    if k: jsmap.setdefault(k, []).append(c["id"])

# ── Flutter: owners from the static resolver (dart_route_parity.py) ───────────
fl = {}
for k, v in json.load(open(f"{HERE}/dart_owners.json")).items():
    fl[k.replace("/v1/media", "", 1)] = [("media" if x.startswith("MediaModule.") else x.replace("Media", "", 1).replace("Module.", ".")).replace("media", "media.", 1) if x.startswith("MediaModule.") else x.replace("Media", "", 1).replace("Module.", ".") for x in v]

# ── Frontend ────────────────────────────────────────────────────────────────
fe = rd(f"{ROOT}/frontend/src/services/media.service.ts")
fetypes = rd(f"{ROOT}/frontend/src/types/media.types.ts")
def union(name):
    m = re.search(r"export type " + name + r"\s*=([^;]+);", fetypes, re.S)
    return re.findall(r"'([a-z-]+)'", m.group(1)) if m else []
femap = {}
for m in re.finditer(r"\n  (\w+): \([^)]*\)[^=]*=>\s*\n?\s*(get|getPage|post|put|patch|del)\s*<[^>]*?>\s*\(\s*(`[^`]+`|sess\(projectId, sessionId\))", fe):
    name, v, t = m.group(1), m.group(2), m.group(3)
    verb = {"get": "GET", "getPage": "GET", "post": "POST", "put": "PUT", "patch": "PATCH", "del": "DELETE"}[v]
    t = t.strip("`").replace("${base(projectId)}", "").replace("${sess(projectId, sessionId)}", "/sessions/X").replace("sess(projectId, sessionId)", "/sessions/X")
    variants = [t]
    for var, typ in (("${action}", None), ("${decision}", "WaitingDecision")):
        if t.endswith("/" + var):
            if typ is None:
                typ = re.search(r"action: (\w+)", fe[m.start():m.end() + 200]).group(1)
            variants = [t[: -len(var)] + a for a in union(typ)]
    for vt in variants:
        k = match(verb, re.sub(r"\$\{[^}]*\}", "X", vt))
        if k: femap.setdefault(k, []).append(name)
for k in ("GET /events", "GET /sessions/:sessionId/events"):
    femap.setdefault(k, []).append("useMediaEvents (SSE)")

# ── Go tests ────────────────────────────────────────────────────────────────
tests = {}
for f in glob.glob(f"{BE}/tests/*_test.go"):
    src = rd(f)
    for tm in re.finditer(r"\nfunc (Test\w+)\(t \*testing\.T\) \{(.*?)\n\}", src, re.S):
        tname, body = tm.group(1), tm.group(2)
        for c in re.finditer(r'Method: "(\w+)", Path: (sdk|adm)\((?:a, )?"([^"]+)"', body):
            p = re.sub(r"%s", "X", c.group(3).split("?")[0])
            k = match(c.group(1), p)
            if k: tests.setdefault(k, set()).add(tname)
        for c in re.finditer(r'moderate\([^"]*"([a-z-]+)"', body):
            tests.setdefault(f"POST /sessions/:sessionId/participants/:participantId/{c.group(1)}", set()).add(tname)
        for c in re.finditer(r'self\("([a-z-]+)"', body):
            tests.setdefault(f"POST /sessions/:sessionId/participants/:participantId/{c.group(1)}", set()).add(tname)
        for c in re.finditer(r'host2\("([a-z-]+)"', body):
            tests.setdefault(f"POST /sessions/:sessionId/participants/:participantId/{c.group(1)}", set()).add(tname)
        for c in re.finditer(r'\bact\([^,]+, [^,]+, "([a-z-]+)"\)', body):
            tests.setdefault(f"POST /voice-rooms/:roomId/participants/:participantId/{c.group(1)}", set()).add(tname)
        for c in re.finditer(r'(?:keys|open)\((sdk|adm)\((?:a, )?"([^"]+)"', body):
            k = match("GET", re.sub(r"%s", "X", c.group(2).split("?")[0]))
            if k: tests.setdefault(k, set()).add(tname)
        for c in re.finditer(r'for _, path := range \[\]string\{([^}]*)\}', body):
            for p2 in re.findall(r'adm\(a, "([^"]+)"', c.group(1)):
                k = match("GET", re.sub(r"%s", "X", p2))
                if k: tests.setdefault(k, set()).add(tname)
        for c in re.finditer(r'vp\(\w+, [^,]+, "([a-z-]+)"\)', body):
            tests.setdefault(f"POST /voice-rooms/:roomId/participants/:participantId/{c.group(1)}", set()).add(tname)
        if "mustJoin(" in body or "join(t," in body:
            tests.setdefault("POST /sessions/:sessionId/join", set()).add(tname)
        if "createLiveSession(" in body:
            tests.setdefault("POST /sessions", set()).add(tname); tests.setdefault("POST /sessions/:sessionId/start", set()).add(tname)
        if "/v1/media/signal" in body or "dialSignal(" in body:
            tests.setdefault("GET /signal", set()).add(tname)
        if "e.app.GetRoutes" in body:
            pass

# ── spec (docs + events) ────────────────────────────────────────────────────
spec = {f"{e['method']} {e['path']}": e for e in SPEC}
groups = []
for e in SPEC:
    if e["group"] not in groups: groups.append(e["group"])

rows = []
gaps = []
for k in ALL:
    meth, path = k.split(" ", 1)
    e = spec[k]
    surf = "Admin" if k not in SDK else ("SDK" if k not in ADM else "Admin+SDK")
    h = handler.get(k, "?")
    svcs = svc_of(h)
    repos = repo_of(svcs)
    tabs = tables_of(repos)
    ev = ", ".join(re.findall(r"`([a-z_.]+)`", e["notes"].split("Events")[-1] if "Event" in e["notes"] else "")) or "—"
    jsv = ", ".join(sorted(set(jsmap.get(k, [])))) or ("MediaConnection" if k == "GET /signal" else "—")
    flv = ", ".join(sorted(set(fl.get(k, [])))) or ("MediaSignalingConnection" if k == "GET /signal" else "—")
    fev = ", ".join(sorted(set(femap.get(k, [])))) or "—"
    tv = ", ".join(sorted(tests.get(k, []))) or "—"
    doc = f"media.md §8.{groups.index(e['group']) + 1}"
    if k in SDK and k != "GET /signal":
        if jsv == "—": gaps.append(f"JS SDK missing: {k}")
        if flv == "—": gaps.append(f"Flutter SDK missing: {k}")
    if h == "?": gaps.append(f"handler unresolved: {k}")
    rows.append([meth, f"`{path}`", surf, e["auth"], h, ", ".join(svcs) or "—", ", ".join(repos) or "—", ", ".join(tabs) or "—", jsv, flv, fev, ev, doc, tv])

hdr = ["Method", "Path", "Admin/SDK", "Auth", "Handler", "Service", "Repository", "Database", "JS SDK", "Flutter SDK", "Frontend", "Realtime", "Docs", "Tests"]
out = ["# Media API matrix (v0.4.0)", "",
       "Generated by static analysis of the source of every layer (no hand-maintained rows):",
       "routes from `docs/internal/media-routes.txt` (enforced by `TestRouteInventory`); handler from `api/routes.go`;",
       "service = `h.svcs.*` calls of the handler; repository = `Store` methods reached from those services;",
       "database = tables referenced by those repository methods; JS SDK = `supersosdk/tests/media-contract.test.ts` case ids",
       "(each asserts method, URL, query, body and headers); Flutter SDK = public method of `media_module.dart` issuing the request;",
       "frontend = `mediaService` function in `frontend/src/services/media.service.ts`; realtime = events emitted;",
       "tests = Go integration tests (`backend/internal/modules/media/tests`) that call the route.", "",
       f"Routes: {len(ALL)} distinct (SDK {len(SDK)}, Admin {len(ADM)}; {len(SDK & ADM)} on both). Gaps found: {len(gaps)}.", "",
       "| " + " | ".join(hdr) + " |", "|" + "---|" * len(hdr)]
for r in rows:
    out.append("| " + " | ".join(x.replace("|", "\\|") for x in r) + " |")
if gaps:
    out += ["", "## Gaps", ""] + [f"- {g}" for g in gaps]
open(f"{ROOT}/docs/internal/media-api-matrix.md", "w").write("\n".join(out) + "\n")
print(f"api matrix: {len(rows)} rows, gaps: {len(gaps)}")
for g in gaps: print("  GAP", g)
untested = [r for r in rows if r[-1] == "—"]
print(f"routes without a direct Go test call: {len(untested)}")
for r in untested: print("   ", r[0], r[1])

# ═══ Event matrix ═══════════════════════════════════════════════════════════
evgo = rd(f"{BE}/service/events.go")
consts = dict(re.findall(r'^\s*(Ev\w+)\s*=\s*"([^"]+)"', evgo, re.M))
body = evgo[evgo.index("var AllEvents = []string{"):]
body = body[body.index("{") + 1: body.index("}")]
order = [x for x in re.split(r"[\s,]+", body) if x]
jsev = rd(f"{ROOT}/supersosdk/src/media/events.ts")
pmap = jsev[jsev.index("export interface MediaEventPayloadMap"):]
pmap = pmap[: pmap.index("\n}\n")]
dartev = rd(f"{ROOT}/superso_flutter_sdk/lib/src/media/media_events.dart")
fesrc = "".join(rd(f) for f in glob.glob(f"{ROOT}/frontend/src/**/*.ts*", recursive=True))
testsrc = {f: rd(f) for f in glob.glob(f"{BE}/tests/*_test.go")}
svc_files = {f: rd(f) for f in glob.glob(f"{BE}/service/*.go") if not f.endswith("_test.go")}

rows = []
for c in order:
    name = consts[c]
    trig = set()
    for f, src in svc_files.items():
        for m in re.finditer(r"\b" + c + r"\b", src):
            if f.endswith("events.go"):
                continue
            fdefs = list(re.finditer(r"\nfunc (?:\([^)]*\) )?(\w+)\(", src[: m.start()]))
            if fdefs:
                trig.add(fdefs[-1].group(1))
    audited = []
    callers = {fn for fn in sbodies if any(re.search(r"\bs\." + t + r"\(", sbodies[fn]) for t in trig)}
    for fn in set(trig) | callers:
        fb = sbodies.get(fn, "")
        called = re.findall(r"\bs\.(\w+)\(", fb)
        if re.search(r"s\.audit(Session)?\(", fb) or any(re.search(r"s\.audit(Session)?\(", sbodies.get(c, "")) for c in called):
            audited.append(fn)
    audited = sorted(set(audited))
    pm = re.search(r"\n\s*'?" + re.escape(name) + r"'?: (.+?);\n", pmap, re.S)
    payload = pm.group(1).strip() if pm else "?"
    participant = "participant_id + public view" if "ParticipantEventPayload" in payload or "WaitingDecisionEventPayload" in payload else ("participant_id" if "participant_id" in payload else "—")
    jm = re.findall(r"\n  (on\w+)\([^)]*\)[^{]*\{\n\s*return this\.(?:on|onAny)\(sessionId, (?:'" + re.escape(name) + r"'|\[[^\]]*'" + re.escape(name) + r"'[^\]]*\])", jsev)
    js_h = ", ".join(jm) or "on(…)"
    dm = re.search(r"class (\w+)[^{]*\{(?:(?!\nclass ).)*?static const String (\w+) =\s*'" + re.escape(name) + "'", dartev, re.S)
    d_h = f"{dm.group(1)}.{dm.group(2)}" if dm else "?"
    fe_files = sorted({os.path.basename(f) for f in glob.glob(f"{ROOT}/frontend/src/**/*.ts*", recursive=True) if f"'{name}'" in rd(f) or f'"{name}"' in rd(f)})
    fe_h = ", ".join(fe_files) if fe_files else "SSE live feed (refresh)"
    tnames = set()
    for f, src in testsrc.items():
        for tm in re.finditer(r"\nfunc (Test\w+)\(t \*testing\.T\) \{(.*?)\n\}", src, re.S):
            if f'"{name}"' in tm.group(2):
                tnames.add(tm.group(1))
    tnames.add("TestEventCatalogue")
    rows.append([f"`{name}`", ", ".join(sorted(trig)) or "?", "project-scoped (Hub)", "`media.<sessionId>`", participant,
                 f"`{payload}`".replace("|", "\\|"), ("live_logs via " + ", ".join(audited)) if audited else ("live_session_events (timeline)" if any(re.search(r"AddSessionEvent", sbodies.get(t, "")) for t in trig) else "state rows (live_sessions / live_participants / live_tracks)"),
                 js_h, d_h, fe_h, ", ".join(sorted(tnames)) + "; JS media-events.test"])
hdr = ["Event", "Trigger", "Project", "Session", "Participant", "Payload", "Persisted Audit", "JS SDK", "Flutter SDK", "Frontend", "Test"]
missing_trigger = [r[0] for r in rows if r[1] == "?"]
out = ["# Media event matrix (v0.4.0)", "",
       "Generated from source: event names and order from `service.AllEvents`; trigger = service functions that emit the",
       "constant; payload = `MediaEventPayloadMap` (JS SDK, kept identical to the Go emitters); audit = whether the triggering",
       "function writes `live_logs`; JS helper = `EventsModule` method; Flutter = catalogue constant; tests = Go tests that",
       "assert the event (`waitEvent`) plus the catalogue tests (`TestEventCatalogue`, JS `media-events.test`, Flutter",
       "`Realtime event catalogue`). Every event is published on channel `media.<sessionId>` with the session's project id",
       "(Realtime hub project scoping) and mirrored to the dashboard SSE feed.", "",
       f"Events: {len(rows)}. Without a resolved trigger: {len(missing_trigger)}.", "",
       "| " + " | ".join(hdr) + " |", "|" + "---|" * len(hdr)]
for r in rows:
    out.append("| " + " | ".join(r) + " |")
open(f"{ROOT}/docs/internal/media-event-matrix.md", "w").write("\n".join(out) + "\n")
print(f"event matrix: {len(rows)} events; unresolved triggers: {missing_trigger}")
noassert = [r[0] for r in rows if r[-1].split(";")[0].strip() == "TestEventCatalogue"]
print(f"events not asserted by a behavioural Go test: {len(noassert)}: {noassert}")
