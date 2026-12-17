"""Static extraction of the public SDK-facing backend routes (/v1/...).

Deterministic and offline: reads Go source only. Discovery starts at
cmd/api/main.go: every registrar called with the root `app` (the SDK router,
not the `/api/v1` dashboard group) is located in its package and evaluated
with a small block-structured interpreter that understands what the route
files actually use: router groups, string variables and concatenation,
`for ... range` over package string slices or map literals, `if <bool param>`
blocks, and calls to local helpers that take a router (media `register`).

A completeness guard fails when any non-test Go file registers a `/v1`
route or group but was not reached from main.go.
"""
from __future__ import annotations

import re
from dataclasses import dataclass, field
from pathlib import Path

VERBS = {'Get': 'GET', 'Post': 'POST', 'Put': 'PUT', 'Patch': 'PATCH', 'Delete': 'DELETE',
         'Head': 'HEAD', 'Options': 'OPTIONS', 'All': 'ALL'}
MODULE = 'superso.io/core'


class ParseError(Exception):
    pass


def normalize(path: str) -> str:
    """`/v1/x/:id/y` -> `/v1/x/:p/y`; trailing slash removed (Fiber non-strict)."""
    path = path.split('?', 1)[0]
    path = re.sub(r':[A-Za-z_][A-Za-z0-9_]*\??', ':p', path)
    path = re.sub(r'/+', '/', path)
    if len(path) > 1:
        path = path.rstrip('/')
    return path


def strip_comments(src: str) -> str:
    """Blank // and /* */ comments, keeping strings, runes and raw strings."""
    out, i, n = [], 0, len(src)
    while i < n:
        c = src[i]
        if c in '"\'`':
            j = i + 1
            while j < n and src[j] != c:
                if src[j] == '\\' and c != '`':
                    j += 1
                j += 1
            out.append(src[i:j + 1])
            i = j + 1
        elif src.startswith('//', i):
            j = src.find('\n', i)
            j = n if j < 0 else j
            out.append(' ' * (j - i))
            i = j
        elif src.startswith('/*', i):
            j = src.find('*/', i + 2)
            j = n if j < 0 else j + 2
            out.append(re.sub(r'[^\n]', ' ', src[i:j]))
            i = j
        else:
            out.append(c)
            i += 1
    return ''.join(out)


def matching(src: str, start: int, open_c: str, close_c: str) -> int:
    """Index of the bracket closing the one at `start` (string aware)."""
    depth, i, n = 0, start, len(src)
    while i < n:
        c = src[i]
        if c in '"\'`':
            j = i + 1
            while j < n and src[j] != c:
                if src[j] == '\\' and c != '`':
                    j += 1
                j += 1
            i = j + 1
            continue
        if c == open_c:
            depth += 1
        elif c == close_c:
            depth -= 1
            if depth == 0:
                return i
        i += 1
    raise ParseError(f'unbalanced {open_c} at {start}')


def split_top(s: str, sep: str = ',') -> list[str]:
    parts, depth, cur, i = [], 0, [], 0
    while i < len(s):
        c = s[i]
        if c in '"\'`':
            j = i + 1
            while j < len(s) and s[j] != c:
                if s[j] == '\\' and c != '`':
                    j += 1
                j += 1
            cur.append(s[i:j + 1])
            i = j + 1
            continue
        if c in '([{':
            depth += 1
        elif c in ')]}':
            depth -= 1
        if c == sep and depth == 0:
            parts.append(''.join(cur).strip())
            cur = []
        else:
            cur.append(c)
        i += 1
    if ''.join(cur).strip():
        parts.append(''.join(cur).strip())
    return parts


@dataclass
class Func:
    name: str
    params: list[tuple[str, str]]  # (name, type)
    body: str
    body_offset: int
    file: Path
    src: str


@dataclass
class Package:
    dir: Path
    funcs: dict[str, Func] = field(default_factory=dict)
    consts: dict[str, str] = field(default_factory=dict)
    slices: dict[str, list[str]] = field(default_factory=dict)
    imports: dict[str, dict[str, str]] = field(default_factory=dict)  # file -> alias -> path


def parse_params(s: str) -> list[tuple[str, str]]:
    out, pending = [], []
    for part in split_top(s):
        bits = part.split(None, 1)
        if len(bits) == 1:
            pending.append(bits[0])
            continue
        for p in pending:
            out.append((p, bits[1]))
        pending = []
        out.append((bits[0], bits[1]))
    return out


class Backend:
    def __init__(self, root: Path):
        self.root = root.resolve()  # backend dir
        self.packages: dict[Path, Package] = {}
        self.routes: list[dict] = []
        self.visited_files: set[Path] = set()
        self.warnings: list[str] = []

    # ── package loading ────────────────────────────────────────────────
    def package(self, d: Path) -> Package:
        d = d.resolve()
        if d in self.packages:
            return self.packages[d]
        pkg = Package(d)
        for f in sorted(d.glob('*.go')):
            if f.name.endswith('_test.go'):
                continue
            src = strip_comments(f.read_text())
            imports = {}
            for block in re.findall(r'^import\s*\((.*?)\)', src, re.S | re.M) + re.findall(r'^import\s+(.+)$', src, re.M):
                for alias, path in re.findall(r'(?:(\w+)\s+)?"([^"]+)"', block):
                    imports[alias or path.rsplit('/', 1)[-1]] = path
            pkg.imports[str(f)] = imports
            for m in re.finditer(r'^func\s+(\w+)\s*\(', src, re.M):
                p_end = matching(src, m.end() - 1, '(', ')')
                brace = src.find('{', p_end)
                if brace < 0:
                    continue
                end = matching(src, brace, '{', '}')
                pkg.funcs[m.group(1)] = Func(m.group(1), parse_params(src[m.end():p_end]), src[brace + 1:end],
                                             brace + 1, f, src)
            for name, val in re.findall(r'^\s*(\w+)(?:\s+\w+)?\s*=\s*"([^"]*)"', src, re.M):
                pkg.consts.setdefault(name, val)
            for m in re.finditer(r'^var\s+(\w+)\s*=\s*\[\]string\s*\{', src, re.M):
                end = matching(src, m.end() - 1, '{', '}')
                pkg.slices[m.group(1)] = [x for x in split_top(src[m.end():end]) if x]
        self.packages[d] = pkg
        return pkg

    def import_dir(self, pkg: Package, file: Path, alias: str) -> Path:
        path = pkg.imports[str(file)].get(alias)
        if not path or not path.startswith(MODULE + '/'):
            raise ParseError(f'cannot resolve import {alias} in {file}')
        return self.root / path[len(MODULE) + 1:]

    def slice_values(self, pkg: Package, file: Path, expr: str) -> list[str]:
        alias, name = expr.split('.', 1)
        other = self.package(self.import_dir(pkg, file, alias))
        if name not in other.slices:
            raise ParseError(f'unknown slice {expr}')
        out = []
        for item in other.slices[name]:
            if item.startswith('"'):
                out.append(item.strip('"'))
            elif item in other.consts:
                out.append(other.consts[item])
            else:
                raise ParseError(f'unresolved constant {item} in {expr}')
        return out

    # ── interpreter ────────────────────────────────────────────────────
    def run_main(self, main_go: Path) -> list[dict]:
        main_go = main_go.resolve()
        pkg = self.package(main_go.parent)
        src = strip_comments(main_go.read_text())
        # Follow /v1 subrouters too. Leave dashboard and private routers out.
        roots = {'app': ''}
        roots.update(re.findall(r'^\s*(\w+)\s*:=\s*app\.Group\("(/v1(?:/[^"]*)?)"\)', src, re.M))
        calls = [(alias, fn, roots[var]) for alias, fn, var in
                 re.findall(r'^\s*(\w+)\.(Register\w*)\(\s*(\w+)\s*,', src, re.M)
                 if var in roots]
        if not calls:
            raise ParseError('no SDK registrars found in main.go')
        self.registrars = []
        for alias, fn, prefix in calls:
            d = self.import_dir(pkg, main_go, alias)
            other = self.package(d)
            if fn not in other.funcs:
                raise ParseError(f'{alias}.{fn} not found in {d}')
            func = other.funcs[fn]
            self.registrars.append(f'{alias}.{fn} ({func.file.relative_to(self.root)})')
            env = {func.params[0][0]: ('router', prefix)}
            self.exec_func(other, func, env)
        # Direct registrations on app inside main.go itself.
        main = pkg.funcs.get('main')
        if main:
            self.visited_files.add(main_go)
            self.exec_block(pkg, main, self.statements(main.body), {'app': ('router', '')}, main.body_offset, only_direct=True)
        return self.routes

    def exec_func(self, pkg: Package, func: Func, env: dict):
        self.visited_files.add(func.file.resolve())
        self.exec_block(pkg, func, self.statements(func.body), env, func.body_offset)

    def statements(self, body: str) -> list:
        """Split a body into statements and nested blocks (for/if/else/opaque)."""
        items, i, n = [], 0, len(body)
        stack = [items]
        cur_start = 0
        depth = 0
        while i < n:
            c = body[i]
            if c in '"\'`':
                j = i + 1
                while j < n and body[j] != c:
                    if body[j] == '\\' and c != '`':
                        j += 1
                    j += 1
                i = j + 1
                continue
            if c in '([':
                depth += 1
            elif c in ')]':
                depth -= 1
            elif c == '{' and depth == 0:
                header = body[cur_start:i].strip()
                eol = body.find('\n', i)
                rest = body[i + 1:(n if eol < 0 else eol)].strip()
                if rest:
                    # Composite or func literal on one line (block braces end the line in gofmt code).
                    i = matching(body, i, '{', '}') + 1
                    continue
                if header.startswith('for ') or header.startswith('if ') or header.startswith('} else') or header == 'else' or header.startswith('else'):
                    block = {'header': header, 'offset': cur_start, 'items': []}
                    stack[-1].append(block)
                    stack.append(block['items'])
                    cur_start = i + 1
                else:
                    # Func literal / composite literal: opaque, keep in statement.
                    end = matching(body, i, '{', '}')
                    i = end + 1
                    continue
            elif c == '}' and depth == 0:
                tail = body[cur_start:i].strip()
                if tail:
                    stack[-1].append((tail, cur_start))
                stack.pop()
                cur_start = i + 1
            elif c in '\n;' and depth == 0:
                stmt = body[cur_start:i].strip()
                if stmt:
                    stack[-1].append((stmt, cur_start))
                cur_start = i + 1
            i += 1
        stmt = body[cur_start:].strip()
        if stmt:
            stack[-1].append((stmt, cur_start))
        return items

    def eval_str(self, expr: str, env: dict) -> str | None:
        out = []
        for term in split_top(expr, '+'):
            term = term.strip()
            if re.fullmatch(r'"(?:[^"\\]|\\.)*"', term) or re.fullmatch(r'`[^`]*`', term):
                out.append(term[1:-1])
            elif term in env and env[term][0] == 'str':
                out.append(env[term][1])
            else:
                return None
        return ''.join(out)

    def line_of(self, func: Func, offset: int) -> int:
        return func.src.count('\n', 0, offset) + 1

    def exec_block(self, pkg: Package, func: Func, items: list, env: dict, base: int, only_direct=False):
        env = dict(env)
        skip_else = None
        for item in items:
            if isinstance(item, dict):
                header = item['header']
                m = re.match(r'for\s+(\w+)\s*,\s*(\w+)\s*:=\s*range\s+(.+)$', header)
                if m:
                    k, v, rng = m.groups()
                    if rng.startswith('map['):
                        lit = rng[rng.index('{') + 1:rng.rindex('}')]
                        keys = [split_top(e, ':')[0] for e in split_top(lit)]
                        values = []
                        for key in keys:
                            val = self.eval_str(key, env)
                            if val is None:
                                raise ParseError(f'unresolved map key {key} in {func.file}')
                            values.append(val)
                        var = k
                    else:
                        values = self.slice_values(pkg, func.file, rng.strip())
                        var = v
                    for val in values:
                        self.exec_block(pkg, func, item['items'], {**env, var: ('str', val)}, base, only_direct)
                    continue
                m = re.match(r'if\s+(!?)(\w+)$', header)
                if m:
                    neg, name = m.groups()
                    val = env.get(name)
                    if val and val[0] == 'bool':
                        cond = val[1] != bool(neg)
                        skip_else = cond
                        if cond:
                            self.exec_block(pkg, func, item['items'], env, base, only_direct)
                        continue
                if header.startswith('} else') or header.startswith('else'):
                    if skip_else is False:
                        self.exec_block(pkg, func, item['items'], env, base, only_direct)
                    skip_else = None
                    continue
                # Unknown condition: include conservatively.
                self.warnings.append(f'{func.file.name}: unevaluated block "{header}" included')
                self.exec_block(pkg, func, item['items'], env, base, only_direct)
                continue
            stmt, off = item
            self.exec_stmt(pkg, func, stmt, off + base, env, only_direct)

    def exec_stmt(self, pkg, func, stmt, offset, env, only_direct):
        m = re.match(r'(\w+)\s*:?=\s*(\w+)\.Group\((.*)\)$', stmt, re.S)
        if m:
            var, parent, args = m.groups()
            if parent in env and env[parent][0] == 'router':
                p = self.eval_str(split_top(args)[0], env)
                if p is None:
                    raise ParseError(f'unresolved group prefix in {func.file}: {stmt[:80]}')
                env[var] = ('router', env[parent][1] + p)
            return
        m = re.match(r'(\w+)\s*:?=\s*("(?:[^"\\]|\\.)*"(?:\s*\+\s*.+)?)$', stmt, re.S)
        if m:
            val = self.eval_str(m.group(2), env)
            if val is not None:
                env[m.group(1)] = ('str', val)
            return
        m = re.match(r'(\w+)\.(\w+)\((.*)\)$', stmt, re.S)
        if m and m.group(1) in env and env[m.group(1)][0] == 'router' and m.group(2) in VERBS:
            router, verb, args = m.groups()
            parts = split_top(args)
            p = self.eval_str(parts[0], env)
            if p is None:
                raise ParseError(f'unresolved route path in {func.file}:{self.line_of(func, offset)}: {parts[0]}')
            full = env[router][1] + p
            if full.startswith('/v1'):
                self.routes.append({
                    'method': VERBS[verb], 'path': normalize(full), 'raw_path': full,
                    'websocket': 'websocket.New' in args,
                    'source': f'{func.file.relative_to(self.root.parent)}:{self.line_of(func, offset)}',
                })
            return
        if only_direct:
            return
        m = re.match(r'(\w+)\((.*)\)$', stmt, re.S)
        if m and m.group(1) in pkg.funcs:
            callee = pkg.funcs[m.group(1)]
            args = split_top(m.group(2))
            new_env, has_router = {}, False
            for (pname, ptype), arg in zip(callee.params, args):
                if arg in env and env[arg][0] == 'router':
                    new_env[pname] = env[arg]
                    has_router = True
                elif arg in ('true', 'false'):
                    new_env[pname] = ('bool', arg == 'true')
                elif arg == 'nil':
                    new_env[pname] = ('nil', None)
                elif arg in env:
                    new_env[pname] = env[arg]
            if has_router:
                self.exec_func(pkg, callee, new_env)


def extract(backend: Path) -> dict:
    backend = backend.resolve()
    b = Backend(backend)
    routes = b.run_main(backend / 'cmd/api/main.go')
    # Completeness guard: every file registering /v1 must have been reached.
    unreached = []
    for f in sorted(backend.rglob('*.go')):
        if f.name.endswith('_test.go'):
            continue
        src = strip_comments(f.read_text())
        if re.search(r'\.(Group|Get|Post|Put|Patch|Delete|All|Add|Head|Options)\(\s*"/v1', src):
            if f.resolve() not in b.visited_files:
                unreached.append(str(f.relative_to(backend.parent)))
    seen, unique = set(), []
    for r in routes:
        key = (r['method'], r['path'])
        if key in seen:
            continue
        seen.add(key)
        unique.append(r)
    return {'routes': unique, 'registrars': b.registrars, 'unreached_files': unreached,
            'warnings': b.warnings, 'raw_registrations': len(routes)}
