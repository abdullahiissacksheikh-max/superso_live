"""Offline inventory of the two public management registrars, excluding dashboard.

Accept only the current router wiring and literal route-table forms. Every use
of a public router must be consumed, including helper arguments and aliases.
"""
from pathlib import Path
import re

from backend_routes import ParseError, VERBS, matching, split_top, strip_comments

AUTH = 'internal/managementauth/http.go'
API = 'internal/management/http.go'
RESOURCES = 'internal/management/resources_http.go'
HISTORY = 'internal/management/history_http.go'
BASE = '/v1/management'
PROJECT = BASE + '/projects/:projectId'


def require(ok, message):
    if not ok:
        raise ParseError(message)


def statements(body, start):
    """Split only at top level, keeping callback bodies opaque and line offsets exact."""
    pos = 0
    for statement in split_top(body, '\n'):
        if statement:
            pos = body.index(statement, pos)
            yield statement, start + pos
            pos += len(statement)


def function_bounds(source, signature):
    hits = list(re.finditer(r'^func ' + signature + r'[^\n{]*\{', source, re.M))
    require(len(hits) == 1, 'missing or ambiguous registrar ' + signature)
    start = hits[0].end()
    return start, matching(source, start - 1, '{', '}')


def function(source, signature):
    start, end = function_bounds(source, signature)
    return statements(source[start:end], start)


def linkage(backend):
    main = strip_comments((backend / 'cmd/api/main.go').read_text())
    wiring = strip_comments((backend / 'cmd/api/management.go').read_text())
    for package in ('management', 'managementauth'):
        require(re.search(r'^\s*"superso.io/core/internal/' + package + r'"$', wiring, re.M),
                'missing import: ' + package)
    entry = [s for s, _ in function(main, r'main\(\)')]
    calls = [s for s in entry if 'registerManagement' in s]
    require(calls == ['managementCoordinator, err := registerManagement(app, api, db, cfg, dbSvcs, authzStore)'],
            'missing or unexpected registerManagement call')
    require(any(s.startswith('app := fiber.New(') for s in entry) and
            'api := app.Group("/api/v1")' in entry, 'unexpected root or dashboard')
    body = [s for s, _ in function(wiring, r'registerManagement\(app, api fiber.Router,')]
    require(any(s.startswith('identity, e := managementauth.New(') for s in body),
            'missing managementauth binding')
    links = [s for s in body if re.search(r'\bapp\b', s)]
    require(len(links) == 2 and links[0] == 'identity.Register(app, api)' and
            links[1].startswith('management.Register(app, api, coordinator, management.HTTPAuth{') and
            links[1].count('app') == 1, 'unexpected management registration')


def literal(text):
    require(re.fullmatch(r'"[a-zA-Z0-9./:_-]+"', text), 'dynamic or invalid route literal')
    return text[1:-1]


def table(expr, header, width):
    require(expr.startswith(header + '{') and expr.endswith('}'), 'unknown table shape')
    rows = []
    for entry in split_top(expr[len(header) + 1:-1]):
        if width == 1:
            rows.append([literal(entry)])
        else:
            require(entry.startswith('{') and entry.endswith('}'), 'unknown route row')
            row = [literal(v) for v in split_top(entry[1:-1])]
            require(len(row) == width, 'unexpected route columns')
            rows.append(row)
    require(rows, 'empty route table')
    return rows


class Inventory:
    def __init__(self, backend):
        self.backend = backend
        self.routes = {}
        self.reached = []

    def registrar(self, file, signature, router, prefix):
        source = strip_comments((self.backend / file).read_text())
        label = 'backend/' + file
        # The general guard delegates the whole file. An unrelated registration
        # outside this registrar must not disappear with that delegation.
        expected = {AUTH: ['root.Group("/v1/management")'],
                    API: ['root.Group("/v1/management/projects/:projectId")'],
                    RESOURCES: ['prefix := "/v1/management/projects/" + c.Params("projectId")']}
        remaining = source
        for known in expected.get(file, []):
            remaining = remaining.replace(known, '', 1)
        require(not re.search(r'["`]/v1', remaining), 'unexpected /v1 literal in ' + label)
        require(len(re.findall(r'\bfiber\.Router\b', source)) == (2 if file == AUTH else 1),
                'unexpected router declaration in ' + label)
        start, end = function_bounds(source, signature)
        receivers = {router}
        if file in (AUTH, API):
            receivers.update({'root', 'dashboard'})
        if file == AUTH:
            receivers.add('d')
        verbs = '|'.join([*VERBS, 'Group', 'Mount', 'Add', 'Use', 'Route'])
        for call in re.finditer(r'\b(\w+)\s*\.\s*(' + verbs + r')\s*\(', source):
            receiver, verb = call.groups()
            if (receiver, verb) in {('c', 'Get'), ('c', 'Route'), ('To', 'Add'), ('From', 'Add')}:
                continue
            require(receiver in receivers and start <= call.start() < end,
                    'unexpected router receiver in ' + label)
        self.reached.append(label)
        bound = file in (RESOURCES, HISTORY)
        helpers = {
            'registerResources(g, s, auth, scoped)': (RESOURCES, r'registerResources\(g fiber.Router,'),
            'registerHistory(g, s, scoped)': (HISTORY, r'registerHistory\(g fiber.Router,'),
        } if file == API else {}
        inline_required = file != AUTH
        tables = {}
        used = set()
        initial = len(self.routes)
        router_use = re.compile(r'\b(?:root|' + router + r')\b')

        def emit(method, path, pos):
            require(method in VERBS.values() and path.startswith('/'), 'invalid method or path')
            key = (method, prefix + path)
            require(key not in self.routes, 'duplicate route ' + str(key))
            self.routes[key] = dict(method=method, path=key[1], raw_path=key[1], websocket=False,
                                    source=label + ':' + str(1 + source.count('\n', 0, pos)))

        for stmt, pos in statements(source[start:end], start):
            if stmt == f'{router} := root.Group("{prefix}")':
                require(not bound, 'duplicate public group')
                bound = True
                continue
            if file == RESOURCES and stmt.startswith(('reads := ', 'mutations := ')):
                name, expr = stmt.split(' := ', 1)
                require(name not in tables, 'duplicate table')
                header = '[]resourceRoute' if name == 'reads' else '[]struct{ method, path string }'
                tables[name] = table(expr, header, 2)
                continue
            if not router_use.search(stmt):
                require(not re.search(r'\b(reads|mutations)\b', stmt), 'unexpected table use')
                continue
            require(bound, 'unbound public router')
            if stmt in helpers:
                self.registrar(*helpers.pop(stmt), router, prefix)
                continue

            rows = None
            if stmt.startswith('for _, '):
                loop = re.fullmatch(r'for _, (path|v) := range (.+?) \{\n(.*)\}', stmt, re.S)
                require(loop, 'unsupported registration loop')
                variable, expr, body = loop.groups()
                if expr in tables:
                    require(expr not in used, 'reused route table')
                    used.add(expr)
                    rows = tables[expr]
                elif not inline_required:
                    raise ParseError('unexpected inline table')
                elif file == API:
                    rows = table(expr, '[]string', 1)
                elif file == HISTORY:
                    rows = table(expr, '[]struct{ path, scope, kind string }', 3)
                else:
                    rows = table(expr, '[]resourceRoute', 2)
                if expr not in tables:
                    inline_required = False
                steps = list(statements(body, pos + loop.start(3)))
                require(steps and variable == ('path' if file == API else 'v'), 'unknown loop variable')
                if variable == 'path':
                    require(steps.pop(0)[0] == 'endpoint := path', 'missing endpoint binding')
                else:
                    require(steps.pop(0)[0] == 'route := v', 'missing route binding')
                if expr == 'mutations':
                    require(len(steps) == 2 and steps[0][0].startswith('handlers := scoped(')
                            and not router_use.search(steps[0][0]), 'unexpected mutation handlers')
                    steps.pop(0)
                require(len(steps) == 1, 'unexpected loop statements')
                stmt, pos = steps[0]

            call = re.match(router + r'\.(\w+)\(', stmt)
            require(call and matching(stmt, call.end()-1, '(', ')') == len(stmt)-1
                    and not router_use.search(stmt[call.end():]), f'unrecognized router use in {label}')
            verb = call.group(1)
            args = split_top(stmt[call.end():-1])
            require(len(args) >= 2 and 'websocket.New' not in stmt, 'unexpected route handler')
            if rows is None:
                require(verb in VERBS, 'unknown route verb')
                emit(VERBS[verb], literal(args[0]), pos)
            elif expr == 'mutations':
                require(stmt == 'g.Add(route.method, route.path, handlers...)', 'unexpected mutation dispatch')
                for method, path in rows:
                    emit(method, path, pos)
            else:
                require(verb in VERBS and args[0] == ('path' if variable == 'path' else 'route.path'),
                        'unexpected table dispatch')
                for row in rows:
                    emit(VERBS[verb], row[0], pos)

        require(bound and not helpers and not inline_required and len(self.routes) > initial, 'missing group, helper or routes: ' + label)
        if file == RESOURCES:
            require(used == {'reads', 'mutations'} and 'type resourceRoute struct{ path, scope string }' in source,
                    'incomplete resource tables')


def extract(backend: Path) -> dict:
    inventory = Inventory(backend)
    try:
        linkage(backend)
        inventory.registrar(AUTH, r'\(s \*Service\) Register\(root fiber.Router, dashboard fiber.Router\)', 'b', BASE)
        inventory.registrar(API, r'Register\(root, dashboard fiber.Router,', 'g', PROJECT)
    except (OSError, ParseError, ValueError) as exc:
        return dict(routes=[], reached=inventory.reached, failures=[str(exc)])
    return dict(routes=list(inventory.routes.values()), reached=inventory.reached, failures=[])
