"""Routes called by the Flutter SDK (superso_flutter_sdk), from Dart source.

Reuses the skill inventory extractor
(skills/superso-flutter-sdk/scripts/inventory_tool, Dart analyzer AST) to get
every HTTP dispatch (`_client`/`client` .get/.post/.put/.patch/.delete/
.postMultipart/.send), every private helper call and every transport site
(resolveUrl, WebSocketChannel.connect, package:http). The tool is copied to a
temporary directory and run with `dart pub get --offline`, so nothing is
written to the skill tree and no network is used.

Path expressions are then resolved generically (render.py did this with a
fixed helper table for 0.5.4): path helpers (`String _x(...) => '...'`) are
inlined from source, encoded segments become `:p`, and raw parameters of a
private wrapper (`_act`, `_self`, `_host`, `_decide`, `_join`, `_item`,
`_list`) are resolved through each recorded caller.
"""
from __future__ import annotations

import json
import re
import shutil
import subprocess
import tempfile
from pathlib import Path

ENCODERS = ('encodeSegment', 'Uri.encodeComponent', 'Uri.encodeQueryComponent')


class Unresolved(Exception):
    pass


def run_inventory_tool(tool: Path, sdk: Path, dart: str = 'dart') -> dict:
    with tempfile.TemporaryDirectory(prefix='superso-parity-') as tmp:
        work = Path(tmp) / 'tool'
        work.mkdir()
        for name in ('pubspec.yaml', 'pubspec.lock'):
            source = Path(__file__).with_name(name) if name == 'pubspec.lock' else tool / name
            shutil.copy2(source, work / name)
        shutil.copytree(tool / 'bin', work / 'bin')
        out = Path(tmp) / 'out'
        for cmd in ([dart, 'pub', 'get', '--offline', '--enforce-lockfile'], [dart, 'run', 'bin/extract.dart', str(sdk), str(out)]):
            proc = subprocess.run(cmd, cwd=work, capture_output=True, text=True)
            if proc.returncode != 0:
                raise RuntimeError(f'{" ".join(cmd[:3])} failed:\n{proc.stdout[-2000:]}\n{proc.stderr[-2000:]}')
        return {name: json.loads((out / f'{name}.json').read_text())
                for name in ('http-dispatches', 'dispatch-helper-calls', 'transport-sites')}


def compact(s: str) -> str:
    return ' '.join(s.split())


def balanced(s: str, start: int, open_c='(', close_c=')') -> int:
    depth, i = 0, start
    while i < len(s):
        c = s[i]
        if c in '\'"':
            i = skip_string(s, i)
            continue
        if c == open_c:
            depth += 1
        elif c == close_c:
            depth -= 1
            if depth == 0:
                return i
        i += 1
    raise Unresolved(f'unbalanced {open_c} in {s[start:start + 60]}')


def skip_string(s: str, i: int) -> int:
    q = s[i]
    triple = s.startswith(q * 3, i)
    end_tok = q * 3 if triple else q
    j = i + (3 if triple else 1)
    while j < len(s):
        if s[j] == '\\':
            j += 2
            continue
        if s.startswith('${', j):
            j = balanced(s, j + 1, '{', '}') + 1
            continue
        if s.startswith(end_tok, j):
            return j + len(end_tok)
        j += 1
    raise Unresolved('unterminated string')


def split_top(s: str) -> list[str]:
    parts, depth, start, i = [], 0, 0, 0
    while i < len(s):
        c = s[i]
        if c in '\'"':
            i = skip_string(s, i)
            continue
        if c in '([{':
            depth += 1
        if c in ')]}':
            depth -= 1
        if c == ',' and depth == 0:
            parts.append(s[start:i].strip())
            start = i + 1
        i += 1
    if s[start:].strip():
        parts.append(s[start:].strip())
    return parts


def param_names(params: str) -> list[tuple[str, bool, str | None]]:
    """[(name, named, default)] from a Dart parameter list body."""
    # Mark the optional ([...]) / named ({...}) group, then split.
    chars, depth, group, named_from = list(params), 0, None, None
    i = 0
    while i < len(params):
        c = params[i]
        if c in '\'"':
            i = skip_string(params, i)
            continue
        if c == '(':
            depth += 1
        elif c == ')':
            depth -= 1
        elif depth == 0 and group is None and c in '[{':
            group = (c, ']' if c == '[' else '}', 0)
            chars[i] = ','
            if c == '{':
                named_from = i
        elif group is not None and c == group[0]:
            group = (group[0], group[1], group[2] + 1)
        elif group is not None and c == group[1]:
            if group[2] == 0:
                chars[i] = ','
            else:
                group = (group[0], group[1], group[2] - 1)
        i += 1
    text = ''.join(chars)
    out, pos = [], 0
    for part in split_top(text):
        offset = text.find(part, pos)
        pos = offset + len(part)
        p = part.strip()
        if not p:
            continue
        default = None
        if '=' in p:
            p, default = p.split('=', 1)
            default = default.strip()
        name = re.findall(r'(?:this\.|super\.)?(\w+)\s*$', p.strip())
        if name:
            out.append((name[0], named_from is not None and offset > named_from, default))
    return out


class Resolver:
    def __init__(self, sdk: Path, inv: dict):
        self.sdk = sdk
        self.inv = inv
        self.sources: dict[str, str] = {}
        self.warnings: list[str] = []

    def src(self, file: str) -> str:
        if file not in self.sources:
            self.sources[file] = (self.sdk / file).read_text()
        return self.sources[file]

    def all_sources(self):
        for f in sorted((self.sdk / 'lib').rglob('*.dart')):
            yield str(f.relative_to(self.sdk)), self.src(str(f.relative_to(self.sdk)))

    # Path helpers: `String _name(params) => expr;` (top level or member).
    def helper(self, file: str, name: str):
        s = self.src(file)
        m = re.search(r'\bString\s+' + re.escape(name) + r'\s*\(', s)
        if not m:
            return None
        end = balanced(s, m.end() - 1)
        arrow = s[end + 1:].lstrip()
        if not arrow.startswith('=>'):
            return None
        body_start = s.index('=>', end) + 2
        i, depth = body_start, 0
        while i < len(s):
            c = s[i]
            if c in '\'"':
                i = skip_string(s, i)
                continue
            if c in '([{':
                depth += 1
            elif c in ')]}':
                depth -= 1
            elif c == ';' and depth == 0:
                break
            i += 1
        return param_names(s[m.end():end]), s[body_start:i].strip()

    def wrapper_params(self, file: str, op: str, line: int):
        """Parameter list of the definition of `op` enclosing `line`."""
        s = self.src(file)
        best = None
        for m in re.finditer(r'[>\w?]\s+' + re.escape(op) + r'\s*\(', s):
            if s.count('\n', 0, m.start()) + 1 <= line:
                best = m
        if not best:
            raise Unresolved(f'definition of {op} not found in {file}')
        end = balanced(s, best.end() - 1)
        return param_names(s[best.end():end])

    def local_var(self, file: str, line: int, name: str):
        lines = self.src(file).split('\n')
        window = '\n'.join(lines[max(0, line - 40):line])
        found = re.findall(r'(?:final|var|String)\s+' + re.escape(name) + r'\s*=\s*(.+?);', window, re.S)
        return found[-1] if found else None

    def field(self, file: str, owner: str, name: str):
        """Values of a class field assigned through `this.<name>` in a constructor."""
        s = self.src(file)
        decl = s.find('class ' + owner)
        m = re.search(r'\b' + re.escape(owner) + r'\s*\(', s[decl:]) if decl >= 0 else None
        if not m:
            return None
        open_at = decl + m.end() - 1
        ctor_params = s[open_at + 1:balanced(s, open_at)]
        params = param_names(ctor_params)
        idx = next((i for i, p in enumerate(params) if p[0] == name), None)
        if idx is None:
            return None
        pname, named, default = params[idx]
        positional = [p for p in params if not p[1]]
        values = [default] if default else []
        for _, text in self.all_sources():
            # Subclass constructors forwarding to super(...), and direct constructions.
            for sm in re.finditer(r'class\s+\w+\s+extends\s+' + re.escape(owner) + r'\b', text):
                sup = text.find('super(', sm.end())
                if sup >= 0:
                    args = split_top(text[sup + 6:balanced(text, sup + 5)])
                    values += self._pick(args, named, pname, positional.index(params[idx]) if not named else None)
            for cm in re.finditer(r'(?<![\w.])' + re.escape(owner) + r'\s*\(', text):
                close = balanced(text, cm.end() - 1)
                args = split_top(text[cm.end():close])
                if text[cm.end():close].lstrip().startswith(('this.', 'SupersoHttpClient ')):
                    continue  # the constructor declaration itself
                values += self._pick(args, named, pname, positional.index(params[idx]) if not named else None)
        return values

    @staticmethod
    def _pick(args, named, pname, index):
        if named:
            return [a.split(':', 1)[1].strip() for a in args if re.match(re.escape(pname) + r'\s*:', a)]
        pos = [a for a in args if not re.match(r'\w+\s*:', a)]
        return [pos[index]] if index is not None and index < len(pos) else []

    # ── evaluation ─────────────────────────────────────────────────────
    def evaluate(self, expr: str, ctx: dict, depth=0) -> list[tuple[str, list[str]]]:
        """Every string value of `expr`, with the dispatch chain that produced it."""
        if depth > 15:
            raise Unresolved('recursion')
        e = expr.strip()
        if e.startswith(("'", '"', "r'", 'r"')):
            return self.strings(e, ctx, depth)
        m = re.fullmatch(r'([\w.]+)\s*\((.*)\)', e, re.S)
        if m:
            name, args = m.group(1), m.group(2)
            if name in ENCODERS or (name == '_id' and ctx['file'].endswith('functions/functions_module.dart')):
                return [(':p', [])]
            h = self.helper(ctx['file'], name)
            if h:
                params, body = h
                arglist = [a for a in split_top(args) if a]
                b = {}
                for i, (pname, named, default) in enumerate(params):
                    if i < len(arglist):
                        b[pname] = (arglist[i], ctx)
                    else:
                        b[pname] = (default or "''", ctx)
                return self.evaluate(body, {**ctx, 'bindings': b, 'site': None}, depth + 1)
            raise Unresolved(f'call {name}')
        if re.fullmatch(r'\w+', e):
            return self.identifier(e, ctx, depth)
        if re.fullmatch(r'[\w.]+', e):
            return [(':p', [])]  # e.g. file.id — a dynamic value used as a segment
        raise Unresolved(f'expression {e[:60]}')

    def strings(self, e: str, ctx, depth):
        results = [('', [])]
        i = 0
        while i < len(e):
            if e[i].isspace():
                i += 1
                continue
            raw = e[i] == 'r'
            if raw:
                i += 1
            end = skip_string(e, i)
            q = 3 if e.startswith(e[i] * 3, i) else 1
            body = e[i + q:end - q]
            for part in self.pieces(body, raw):
                if isinstance(part, str):
                    results = [(v + part, via) for v, via in results]
                else:
                    vals = self.evaluate(part[0], ctx, depth + 1)
                    results = [(v + w, via + via2) for v, via in results for w, via2 in vals]
            i = end
        return results

    @staticmethod
    def pieces(body: str, raw: bool):
        out, i, buf = [], 0, ''
        while i < len(body):
            if not raw and body.startswith('${', i):
                close = balanced(body, i + 1, '{', '}')
                out.append(buf)
                buf = ''
                out.append((body[i + 2:close],))
                i = close + 1
            elif not raw and body[i] == '$':
                m = re.match(r'\$(\w+)', body[i:])
                out.append(buf)
                buf = ''
                out.append((m.group(1),))
                i += len(m.group(0))
            elif not raw and body[i] == '\\':
                buf += body[i + 1]
                i += 2
            else:
                buf += body[i]
                i += 1
        out.append(buf)
        return out

    def identifier(self, name: str, ctx, depth):
        b = ctx.get('bindings') or {}
        if name in b:
            expr, octx = b[name]
            return self.evaluate(expr, octx, depth + 1)
        site = ctx.get('site')
        if site:
            local = self.local_var(site['file'], site['line'], name)
            if local:
                return self.evaluate(local, ctx, depth + 1)
            op = site['operation']
            if op.startswith('_'):
                params = self.wrapper_params(site['file'], op, site['line'])
                names = [p[0] for p in params]
                if name in names:
                    idx = names.index(name)
                    callers = [c for c in self.inv['dispatch-helper-calls']
                               if c['file'] == site['file'] and c['callee'] == op
                               and (site['owner'] is None or c['owner'] == site['owner'])]
                    if not callers:
                        raise Unresolved(f'no callers of {op}')
                    out = []
                    for c in callers:
                        args = [a for a in c['arguments'] if not re.match(r'\w+\s*:', a)]
                        if 'method' in names:
                            m_arg = args[names.index('method')]
                            if m_arg.strip("'\"") != site['method'] and site['method'] != 'PATCH':
                                continue
                            if site['method'] == 'PATCH' and m_arg.strip("'\"") in ('GET', 'POST'):
                                continue
                        arg = args[idx] if idx < len(args) else (params[idx][2] or "''")
                        cctx = {'file': c['file'], 'bindings': {}, 'site': {
                            'file': c['file'], 'line': c['line'], 'operation': c['operation'],
                            'owner': c['owner'], 'method': site['method']}}
                        here = f"{c['file']}:{c['line']}"
                        out += [(v, [here] + via) for v, via in self.evaluate(arg, cctx, depth + 1)]
                    return out
            if site.get('owner'):
                vals = self.field(site['file'], site['owner'], name)
                if vals:
                    out = []
                    for v in vals:
                        out += self.evaluate(v, {'file': site['file'], 'bindings': {}, 'site': None}, depth + 1)
                    return out
        # A plain method parameter used raw in a path: a path parameter.
        self.warnings.append(f"raw identifier `{name}` treated as :p at {ctx.get('file')}")
        return [(':p', [])]


def extract(sdk: Path, tool: Path, dart: str = 'dart', inventory: dict | None = None) -> dict:
    inv = inventory or run_inventory_tool(tool, sdk, dart)
    r = Resolver(sdk, inv)
    routes, unresolved, dynamic = [], [], []
    for d in inv['http-dispatches']:
        site_id = f"{d['file']}:{d['line']}"
        op = f"{d['owner']}.{d['operation']}" if d['owner'] else d['operation']
        if d.get('transport') == 'absolute URL through package:http':
            dynamic.append({'method': d['method'], 'expression': compact(d['pathExpression']), 'site': site_id,
                            'operation': op, 'transport': d['transport']})
            continue
        method = d['method']
        if method is None or method.startswith(("'", '"')):
            method = (method or '').strip('\'"')
        site = {'file': d['file'], 'line': d['line'], 'operation': d['operation'], 'owner': d['owner'], 'method': method}
        try:
            for value, via in r.evaluate(d['pathExpression'], {'file': d['file'], 'bindings': {}, 'site': site}):
                routes.append({'method': method, 'path': value, 'kind': 'http', 'site': site_id,
                               'dispatch': via, 'operation': op})
        except Unresolved as exc:
            unresolved.append({'site': site_id, 'expression': compact(d['pathExpression']), 'reason': str(exc)})
    socket_owners = {t['owner'] for t in inv['transport-sites'] if t['callee'] == 'connect' and t['target'] == 'WebSocketChannel'}
    for t in inv['transport-sites']:
        if t['callee'] != 'resolveUrl' or t['owner'] == 'SupersoHttpClient':
            continue
        site_id = f"{t['file']}:{t['line']}"
        site = {'file': t['file'], 'line': t['line'], 'operation': t['operation'], 'owner': t['owner'], 'method': 'GET'}
        kind = 'websocket' if t['owner'] in socket_owners else 'navigation'
        try:
            for value, via in r.evaluate(t['arguments'][0], {'file': t['file'], 'bindings': {}, 'site': site}):
                routes.append({'method': 'GET', 'path': value, 'kind': kind, 'site': site_id,
                               'dispatch': via, 'operation': f"{t['owner']}.{t['operation']}"})
        except Unresolved as exc:
            unresolved.append({'site': site_id, 'expression': t['arguments'][0], 'reason': str(exc)})
    return {'sites': len(inv['http-dispatches']), 'routes': routes, 'unresolved': unresolved,
            'dynamic': dynamic, 'warnings': sorted(set(r.warnings))}
