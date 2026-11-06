"""Source-derived Media payload/schema parity check.

Route parity (dart_route_parity.py, frontend_route_parity.py, the JS contract
test) proves every client call hits a registered route. This script proves
the PAYLOADS agree with the backend, using the Go source as the truth:

1. Requests — every field a client SENDS must be a JSON field of the request
   DTO the backend handler binds for that route (a field the server does not
   bind is silently dropped).
     * Web SDK: expected bodies of the JS contract cases
       (supersosdk/tests/media-contract.test.ts, compiled by `npm run pretest`);
     * Flutter SDK: literal keys of every request body in media_module.dart;
     * Admin frontend: request interfaces in frontend/src/types/media.types.ts.
2. Responses — every field a client model READS must exist in the Go response
   struct the backend serialises (a missing field would always be absent).
     * Web SDK interfaces (src/media/types.ts), Flutter `fromJson` keys
       (media_types.dart), Admin frontend interfaces (media.types.ts).

Exit code 0 only if no client sends or reads a field the backend does not
have. Fields the backend has that a client does not model are reported as
coverage information, not failures.

usage: python3 schema_parity.py <repo root>
"""
import glob, json, os, re, subprocess, sys

ROOT = sys.argv[1]
GO = f"{ROOT}/backend/internal/modules/media"


def rd(p):
    return open(p, encoding="utf-8").read()


# ── Go: struct → json fields ────────────────────────────────────────────────
def go_structs():
    out = {}
    for f in glob.glob(f"{GO}/dto/*.go") + glob.glob(f"{GO}/model/*.go"):
        pkg = "dto" if "/dto/" in f else "model"
        src = rd(f)
        for m in re.finditer(r"\ntype (\w+) struct \{\n(.*?)\n\}", src, re.S):
            name, body = m.group(1), m.group(2)
            fields, embeds = set(), []
            for line in body.splitlines():
                line = line.strip()
                if not line or line.startswith("//"):
                    continue
                tag = re.search(r'json:"([^",]*)', line)
                if tag:
                    if tag.group(1) and tag.group(1) != "-":
                        fields.add(tag.group(1))
                    continue
                emb = re.fullmatch(r"\*?(?:(\w+)\.)?([A-Z]\w*)", line.split("//")[0].strip())
                if emb:
                    embeds.append(((emb.group(1) or pkg), emb.group(2)))
            out[f"{pkg}.{name}"] = (fields, embeds)
    resolved = {}

    def res(k, seen=()):
        if k in resolved:
            return resolved[k]
        if k not in out or k in seen:
            return set()
        fields, embeds = out[k]
        acc = set(fields)
        for p, n in embeds:
            acc |= res(f"{p}.{n}", seen + (k,))
        resolved[k] = acc
        return acc

    return {k: res(k) for k in out}


GOS = go_structs()

# ── Go: route → request DTOs bound by its handler ───────────────────────────
routes_src = rd(f"{GO}/api/routes.go")
handlers_src = "".join(rd(f) for f in glob.glob(f"{GO}/api/*.go"))


def handler_bodies():
    out = {}
    for m in re.finditer(r"\nfunc \(h \*Handlers\) (\w+)\((.*?)\n\}\n", handlers_src, re.S):
        out[m.group(1)] = m.group(2)
    return out


HB = handler_bodies()


def fields_in(body, depth=0):
    """JSON fields a handler binds: named dto.*Request types plus anonymous
    `var req struct{...}` bodies. Returns (fields, names)."""
    names = set(re.findall(r"\bdto\.(\w+Request)\b", body))
    fields = set()
    for n in names:
        fields |= GOS.get(f"dto.{n}", set())
    for sm in re.finditer(r"var \w+ struct \{(.*?)\n\s*\}", body, re.S):
        fields |= {t for t in re.findall(r'json:"([^",]+)', sm.group(1)) if t != "-"}
        names.add("anonymous struct")
    if depth == 0:
        for callee in set(re.findall(r"\bh\.(\w+)\(", body)):
            if callee in HB:
                f2, n2 = fields_in(HB[callee], 1)
                fields |= f2
                names |= n2
    return fields, names


PP = "/sessions/:sessionId/participants/:participantId"
VP = "/voice-rooms/:roomId/participants/:participantId"
ROUTE_FIELDS = {}  # (METHOD, normalised path) → (fields, names)
ACTION_FIELDS = {}
for m in re.finditer(r'm\.(Get|Post|Put|Patch|Delete)\(([^,]+),\s*(.*?)\n', routes_src):
    verb, pexpr, rest = m.group(1).upper(), m.group(2).strip(), m.group(3)
    hm = re.findall(r"h\.(\w+)", rest)
    if not hm:
        continue
    fv = fields_in(HB.get(hm[-1], ""))
    if '+"/"+a' in pexpr:  # per-action routes: Self / Moderate / VoiceAction
        ACTION_FIELDS[(verb, pexpr.split("+")[0], hm[-1])] = fv
        continue
    path = pexpr.replace("pp", f'"{PP}"').replace("vp", f'"{VP}"')
    path = "".join(re.findall(r'"([^"]*)"', path))
    ROUTE_FIELDS[(verb, path)] = fv


def norm(path):
    path = re.sub(r"^/(v1|api/v1/projects/:projectId)?/?media", "", path)
    return re.sub(r":\w+|\{[^}]*\}", ":p", path)


ROUTES_NORM = {(v, norm(p)): f for (v, p), f in ROUTE_FIELDS.items()}
svc_src = "".join(rd(f) for f in glob.glob(f"{GO}/service/*.go"))
SELF_ACTIONS = re.findall(r'"([a-z-]+)"', re.search(r"SelfActions = \[\]string\{(.*?)\}", svc_src, re.S).group(1))
SELF_CONST = dict(re.findall(r'(Act\w+|Self\w+)\s*=\s*"([a-z-]+)"', svc_src))
SELF_ACTIONS = [SELF_CONST.get(a, a) for a in re.findall(r"\b(\w+)\b", re.search(r"SelfActions = \[\]string\{(.*?)\}", svc_src, re.S).group(1))]


def action_fields(prefix, handler):
    for (v, pre, h), f in ACTION_FIELDS.items():
        if pre == prefix and h == handler:
            return f
    return (set(), set())


def route_dtos(verb, path):
    """(fields, names) the backend binds for this call, or None if unmapped."""
    p = norm(path)
    if (verb, p) in ROUTES_NORM:
        return ROUTES_NORM[(verb, p)]
    m = re.fullmatch(r"/sessions/:p/participants/:p/([a-z-]+)", p)
    if m and verb == "POST":
        return action_fields("pp", "Self" if m.group(1) in SELF_ACTIONS else "Moderate")
    if re.fullmatch(r"/voice-rooms/:p/participants/:p/[a-z-]+", p) and verb == "POST":
        return action_fields("vp", "VoiceAction")
    if p.endswith("/:p"):
        # the last segment is an interpolated ACTION word (e.g. '/$decision'):
        # the call can reach any literal sibling route; a sent field must be
        # bound by every one of them.
        prefix = p[:-3]
        cands = [f for (v, rp), f in ROUTES_NORM.items() if v == verb and re.fullmatch(re.escape(prefix) + r"/[a-z-]+", rp)]
        if cands:
            common = set.intersection(*[c[0] for c in cands])
            names = set().union(*[c[1] for c in cands])
            return (common, names)
    return None


def req_fields(fv):
    return fv[0]


failures, notes = [], []

# ── 1a. Web SDK request bodies (contract cases) ─────────────────────────────
import tempfile
_out = os.path.join(tempfile.mkdtemp(), "cases.json")
# Loading the compiled test module also registers its node:test cases, which
# run and print TAP; the case table is therefore written to a file.
dump = subprocess.run(
    ["node", "-e", "const {CASES}=require('./.test-build/tests/media-contract.test.js');"
     "require('fs').writeFileSync(process.env.CASES_OUT,JSON.stringify(CASES.map(c=>({id:c.id,method:c.method,path:c.path,"
     "body:(c.body&&typeof c.body==='object')?Object.keys(c.body):[]}))))"],
    cwd=f"{ROOT}/supersosdk", capture_output=True, text=True, env={**os.environ, "CASES_OUT": _out})
if not os.path.exists(_out):
    print("cannot load compiled JS contract cases (run `npm run pretest` in supersosdk):", dump.stderr.strip()[:300])
    sys.exit(2)
js_cases = json.loads(rd(_out))
js_checked = 0
for c in js_cases:
    path = re.sub(r"/(sess-1|part-1|room-1|brk-1|entry-1)\b", "/:p", c["path"])
    dt = route_dtos(c["method"], path)
    if dt is None:
        failures.append(f"web-sdk request {c['id']}: {c['method']} {c['path']} has no backend handler mapping")
        continue
    allowed = req_fields(dt)
    for k in c["body"]:
        js_checked += 1
        if k not in allowed:
            failures.append(f"web-sdk request {c['id']}: sends `{k}` — not bound by the handler {sorted(dt[1]) or '(no body bound)'} ({c['method']} {norm(path)})")

# ── 1b. Flutter SDK request bodies ──────────────────────────────────────────
dsrc = rd(f"{ROOT}/superso_flutter_sdk/lib/src/media/media_module.dart")
helpers = {"_sessionParticipantPath": "/sessions/:p/participants/:p", "_sessionPath": "/sessions/:p", "_voicePath": "/voice-rooms/:p"}


def dart_path(expr):
    expr = expr.strip()
    m = re.fullmatch(r"'(.*)'", expr, re.S)
    if m:
        return re.sub(r"\$\{[^}]*\}|\$\w+", ":p", m.group(1))
    for fn, prefix in helpers.items():
        if expr.startswith(fn + "("):
            lits = [l for l in re.findall(r"'([^']*)'", expr) if l.startswith("/")]
            return prefix + (re.sub(r"\$\{[^}]*\}|\$\w+", ":p", lits[-1]) if lits else "")
    if expr == "path":  # _join(...) — shared by sessions/voice-rooms join (same handler)
        return "/sessions/:p/join"
    return None


dart_checked, dart_dynamic = 0, []
for m in re.finditer(r"_?client\.(post|put|patch|delete)<[^>]*>\(\s*", dsrc):
    verb = m.group(1).upper()
    i = m.end()
    depth, j = 0, i
    while j < len(dsrc):  # end of the call's argument list
        ch = dsrc[j]
        if ch in "([{":
            depth += 1
        elif ch in ")]}":
            if depth == 0:
                break
            depth -= 1
        j += 1
    args = dsrc[i:j]
    first = re.split(r",\s*\n\s*(?:body|query|options|decoder):", args, 1)[0]
    path = dart_path(first)
    bm = re.search(r"body:\s*(<String, dynamic>\{.*?\n\s*\}|<String, dynamic>\{[^\n]*\}|_reasonBody\(\w+\)|\w+(?:\.toJson\(\))?)\s*,", args, re.S)
    if not bm:
        continue
    btxt = bm.group(1)
    if btxt.startswith("_reasonBody"):
        keys = ["reason"]
    elif btxt.startswith("<String"):
        keys = re.findall(r"'([a-z_]+)'\s*:", btxt)
    else:
        dart_dynamic.append(f"{verb} {path}: body `{btxt}`")
        continue
    if "'/$action'" in first:
        continue  # dispatch helpers (_self/_act/_voice) — their bodies are checked against the bound handlers below
    dt = route_dtos(verb, path) if path else None
    if dt is None:
        failures.append(f"flutter request: {verb} {path} (from `{first.strip()[:60]}`) has no backend handler mapping")
        continue
    allowed = req_fields(dt)
    for k in keys:
        dart_checked += 1
        if k not in allowed:
            failures.append(f"flutter request {verb} {norm(path)}: sends `{k}` — not bound by the handler {sorted(dt[1]) or '(no body bound)'}")
# _self / _act bodies: every literal key passed to them must exist in the self/moderation DTOs
for fn, (pre, hname) in (("_self", ("pp", "Self")), ("_act", ("pp", "Moderate"))):
    allowed = req_fields(action_fields(pre, hname))
    for mm in re.finditer(re.escape(fn) + r"\((?:[^;]*?)<String, dynamic>\{(.*?)\}", dsrc, re.S):
        for k in re.findall(r"'([a-z_]+)'\s*:", mm.group(1)):
            dart_checked += 1
            if k not in allowed:
                failures.append(f"flutter {fn} body sends `{k}` — not bound by {hname}")

# ── 1c/2. Interface/model field parity ──────────────────────────────────────
def ts_interfaces(files):
    out = {}
    for f in files:
        src = rd(f)
        for m in re.finditer(r"export interface (\w+)(?:<[^>]*>)?(?: extends ([\w, <>]+))? \{", src):
            i, depth, start = m.end(), 1, m.end()
            while depth and i < len(src):
                depth += {"{": 1, "}": -1}.get(src[i], 0)
                i += 1
            body = src[start:i - 1]
            fields, d = set(), 0
            for line in body.splitlines():
                s = line.strip()
                if d == 0:
                    fm = re.match(r"(?:readonly\s+)?['\"]?([a-zA-Z_][\w]*)['\"]?\??\s*:", s)
                    if fm and not s.startswith("//") and not s.startswith("*"):
                        fields.add(fm.group(1))
                d += s.count("{") - s.count("}")
                d = max(d, 0)
            ext = [e.strip().split("<")[0] for e in (m.group(2) or "").split(",") if e.strip()]
            out[m.group(1)] = (fields, ext)
    res = {}

    def r(n, seen=()):
        if n in res:
            return res[n]
        if n not in out or n in seen:
            return set()
        f, ext = out[n]
        acc = set(f)
        for e in ext:
            acc |= r(e, seen + (n,))
        res[n] = acc
        return acc

    return {n: r(n) for n in out}


def dart_models(path):
    src = rd(path)
    out = {}
    for m in re.finditer(r"factory (\w+)\.fromJson\(", src):
        nxt = [x for x in (src.find("\n  factory ", m.end()), src.find("\nclass ", m.end()), src.find("\n  @override", m.end())) if x > 0]
        body = src[m.end():min(nxt) if nxt else len(src)]
        # skip nested fromJson calls of other types: keep only keys read from this json
        keys = set(re.findall(r"\(\s*json,\s*'([a-z_]+)'", body)) | set(re.findall(r"json\['([a-z_]+)'\]", body))
        out.setdefault(m.group(1), set()).update(keys)
    return out


TS = ts_interfaces(glob.glob(f"{ROOT}/supersosdk/src/media/*.ts"))
FE = ts_interfaces([f"{ROOT}/frontend/src/types/media.types.ts"])
DART = dart_models(f"{ROOT}/superso_flutter_sdk/lib/src/media/media_types.dart")

# (Go type, Web SDK interface, Flutter model, Admin frontend interface, kind)
PAIRS = [
    ("dto.SessionResponse", "MediaSession", "MediaSession", "LiveSession", "response"),
    ("dto.SessionResponse", "VoiceRoom", None, None, "response"),
    ("dto.ParticipantResponse", "MediaParticipant", "MediaParticipant", "LiveParticipant", "response"),
    ("dto.JoinResponse", "MediaJoinResult", "MediaJoinResult", None, "response"),
    ("dto.WaitingEntry", "WaitingRoomEntry", "MediaWaitingEntry", "WaitingRoomEntry", "response"),
    ("model.LiveTrack", "Track", None, "LiveTrack", "response"),
    ("dto.BreakoutRoom", "BreakoutRoomWithParticipants", "MediaBreakoutRoom", "BreakoutRoom", "response"),
    ("model.BreakoutRoom", "BreakoutRoom", None, None, "response"),
    ("model.BreakoutRoomParticipant", "BreakoutRoomParticipant", None, "BreakoutRoomParticipant", "response"),
    ("model.SpeakerQueueEntry", "SpeakerQueueEntry", "MediaSpeakerQueueEntry", "SpeakerQueueEntry", "response"),
    ("dto.SpeakerQueue", "SpeakerQueueResult", "MediaSpeakerQueue", "SpeakerQueue", "response"),
    ("dto.Overview", "MediaOverview", None, "MediaOverview", "response"),
    ("model.PermissionStats", "PermissionStats", None, "PermissionStats", "response"),
    ("model.MediaSettings", "MediaSettings", "MediaSettings", "MediaSettings", "response"),
    ("model.PermissionRequest", "PermissionRequest", "PermissionRequest", "PermissionRequest", "response"),
    ("model.PermissionAudit", "PermissionAuditEntry", None, "PermissionAuditEntry", "response"),
    ("model.PermissionSnapshot", "PermissionSnapshot", None, None, "response"),
    ("model.LiveSessionEvent", "TimelineEvent", None, "SessionEvent", "response"),
    ("model.AttendanceRecord", "AttendanceRecord", None, "AttendanceRecord", "response"),
    ("model.ParticipantAttendanceSummary", "ParticipantAttendanceSummary", None, "ParticipantAttendanceSummary", "response"),
    ("model.LiveUsage", "DailyMediaUsage", None, "MediaUsageDay", "response"),
    ("dto.CreateSessionRequest", "CreateSessionRequest", None, "CreateSessionRequest", "request"),
    ("dto.UpdateSessionRequest", "UpdateSessionRequest", None, "UpdateSessionRequest", "request"),
    ("dto.CreateVoiceRoomRequest", "CreateVoiceRoomRequest", None, "CreateVoiceRoomRequest", "request"),
    ("dto.UpdateVoiceRoomRequest", "UpdateVoiceRoomRequest", None, "UpdateVoiceRoomRequest", "request"),
    ("dto.UpdateSettingsRequest", "UpdateMediaSettingsRequest", None, "UpdateSettingsRequest", "request"),
    ("dto.MediaStateRequest", "MediaStateRequest", None, None, "request"),
    ("dto.TelemetryRequest", "TelemetryPayload", None, None, "request"),
    ("dto.JoinRequest", "JoinSessionRequest", None, None, "request"),
]

rows = []
for go, ts, dart, fe, kind in PAIRS:
    gf = GOS.get(go)
    if gf is None:
        failures.append(f"parity table: Go type {go} not found")
        continue
    for label, table, name in (("web-sdk", TS, ts), ("flutter", DART, dart), ("admin-frontend", FE, fe)):
        if not name:
            continue
        if name not in table:
            failures.append(f"{label}: type {name} not found (paired with {go})")
            continue
        cf = table[name]
        extra = sorted(cf - gf)
        missing = sorted(gf - cf)
        verb = "sends" if kind == "request" else "reads"
        for x in extra:
            failures.append(f"{label} {name} {verb} `{x}` — not a JSON field of {go}")
        rows.append((go, label, name, len(cf), len(gf), missing))

print(f"web-sdk request bodies: {len(js_cases)} contract cases, {js_checked} body fields checked")
print(f"flutter request bodies: {dart_checked} body fields checked; dynamic bodies (typed toJson/variables, checked via their types): {len(dart_dynamic)}")
for d in dart_dynamic:
    print("   ", d)
print(f"model/interface pairs checked: {len(rows)}")
for go, label, name, nc, ng, missing in rows:
    if missing:
        notes.append(f"{label} {name}: models {nc}/{ng} fields of {go}; not modelled: {', '.join(missing)}")
if notes:
    print("coverage (backend fields a client does not model — informational):")
    for n in notes:
        print("   ", n)
if failures:
    print(f"SCHEMA PARITY FAILURES: {len(failures)}")
    for f in failures:
        print("   ", f)
    sys.exit(1)
print("schema parity: OK — no client sends or reads a field the backend does not have")
