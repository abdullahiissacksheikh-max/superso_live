#!/usr/bin/env python3
"""ARCH-10 external-API parity gate (backend /v1 routes vs JS and Flutter SDKs).

Deterministic and offline. Extracts, from source:
  * backend  — every public SDK-facing route (incl. WebSocket) reachable from
               backend/cmd/api/main.go (backend_routes.py);
  * JS       — every route supersosdk calls (js_routes.mjs, TypeScript AST,
               using supersosdk/node_modules/typescript);
  * Flutter  — every route superso_flutter_sdk calls (flutter_routes.py, the
               skill's Dart inventory extractor run with `pub get --offline`).
Then compares backend∖JS, backend∖Flutter, JS∖Flutter, Flutter∖JS and
SDK∖backend. Differences must be explained by an *approved* entry in
exceptions.json; unexplained differences, stale exceptions, unresolved SDK
paths, unreached backend route files, unexplained dynamic URLs or a
WebSocket/verb mismatch make the gate exit 1.

Usage (from the repository root):
  python3 local/engineering-tools/parity/parity_gate.py            # run + write evidence
  python3 local/engineering-tools/parity/parity_gate.py --no-write # run only
  python3 local/engineering-tools/parity/parity_gate.py --self-test
  python3 local/engineering-tools/parity/parity_gate.py --exercise-protocols --name parity_gate_080

Static comparison alone continues to reject pending exceptions. The opt-in
protocol run additionally proves both SDK URL handoffs and the trusted worker
contract against private PostgreSQL and loopback services. Direct method
differences and owner decisions are reported separately.
"""
from __future__ import annotations

import argparse
import hashlib
import json
import re
import shutil
import subprocess
import sys
from pathlib import Path

sys.dont_write_bytecode = True  # keep the tool directory free of __pycache__
HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))

import protocols  # noqa: E402
import backend_routes  # noqa: E402
import flutter_routes  # noqa: E402
import management_backend  # noqa: E402
import management_sdk  # noqa: E402

REPO = HERE.parents[2]
DEFAULT_OUT = REPO / 'audits/superso_general_purpose_architecture/implementation/evidence'
DIFFS = ['backend_minus_js', 'backend_minus_flutter', 'js_minus_flutter', 'flutter_minus_js',
         'js_minus_backend', 'flutter_minus_backend']


def key(r):
    return f"{r[0]} {r[1]}"


def sdk_route(path: str) -> str:
    """SDK paths are relative to the versioned base URL (…/v1)."""
    return backend_routes.normalize('/v1' + (path if path.startswith('/') else '/' + path))


def run_js(repo: Path) -> dict:
    node = shutil.which('node')
    if not node:
        raise RuntimeError('node not found (needed for the JS extractor)')
    ts = repo / 'supersosdk/node_modules/typescript'
    if not ts.exists():
        raise RuntimeError(f'{ts} missing: install supersosdk dev dependencies (offline cache) first')
    proc = subprocess.run([node, str(HERE / 'js_routes.mjs'), str(repo / 'supersosdk/src'), str(ts)],
                          capture_output=True, text=True)
    if proc.returncode != 0:
        raise RuntimeError('JS extractor failed:\n' + proc.stderr[-3000:])
    return json.loads(proc.stdout)


def collapse(rows, sdk: str) -> dict:
    """(method, normalized path) -> {kinds, sites, operations}."""
    out: dict = {}
    for r in rows:
        k = (r['method'], sdk_route(r['path']) if sdk != 'backend' else r['path'])
        e = out.setdefault(k, {'kinds': set(), 'sites': set(), 'operations': set()})
        if sdk == 'backend':
            e['kinds'].add('websocket' if r['websocket'] else 'http')
            e['sites'].add(r['source'])
        else:
            e['kinds'].add(r['kind'])
            e['sites'].add(r['site'] if not r.get('dispatch') else f"{r['site']} via {r['dispatch'][0]}")
            if r.get('operation'):
                e['operations'].add(r['operation'])
    return out


def compare(backend: dict, js: dict, flutter: dict, exceptions: dict, js_dynamic: list, fl_dynamic: list) -> dict:
    sets = {'backend': set(backend), 'js': set(js), 'flutter': set(flutter)}
    diffs = {
        'backend_minus_js': sets['backend'] - sets['js'],
        'backend_minus_flutter': sets['backend'] - sets['flutter'],
        'js_minus_flutter': sets['js'] - sets['flutter'],
        'flutter_minus_js': sets['flutter'] - sets['js'],
        'js_minus_backend': sets['js'] - sets['backend'],
        'flutter_minus_backend': sets['flutter'] - sets['backend'],
    }
    approved, pending = {}, {}
    for e in exceptions.get('route_exceptions', []):
        bucket = approved if e.get('status') == 'approved' else pending
        for d in e['diffs']:
            if d not in DIFFS:
                raise ValueError(f'unknown diff name {d} in exceptions.json')
            bucket[(d, e['method'], e['path'])] = e
    failures, explained, used = [], [], set()
    for name in DIFFS:
        for r in sorted(diffs[name]):
            ex = approved.get((name, *r))
            if ex:
                explained.append({'diff': name, 'route': key(r), 'disposition': ex['disposition'], 'reason': ex['reason']})
                used.add((name, *r))
                continue
            src = backend.get(r) or js.get(r) or flutter.get(r) or {}
            item = {'type': 'unexplained-difference', 'diff': name, 'route': key(r),
                    'sites': sorted(src.get('sites', []))}
            p = pending.get((name, *r))
            if p:
                item['pending_exception'] = {'disposition': p['disposition'], 'reason': p['reason']}
                used.add((name, *r))
            failures.append(item)
    for k, e in {**approved, **pending}.items():
        if k not in used:
            failures.append({'type': 'stale-exception', 'diff': k[0], 'route': f'{k[1]} {k[2]}',
                             'status': e.get('status'), 'reason': 'exception matches no current difference'})
    # Transport kinds: an SDK WebSocket must hit a backend WebSocket route; an
    # SDK HTTP call must not hit a WebSocket-only route.
    for sdk_name, sdk in (('js', js), ('flutter', flutter)):
        for r, e in sorted(sdk.items()):
            b = backend.get(r)
            if not b:
                continue
            if 'websocket' in e['kinds'] and 'websocket' not in b['kinds']:
                failures.append({'type': 'transport-mismatch', 'sdk': sdk_name, 'route': key(r),
                                 'reason': 'SDK opens a WebSocket but the backend route is not a WebSocket upgrade',
                                 'sites': sorted(e['sites'])})
            if 'http' in e['kinds'] and b['kinds'] == {'websocket'}:
                failures.append({'type': 'transport-mismatch', 'sdk': sdk_name, 'route': key(r),
                                 'reason': 'SDK sends HTTP to a WebSocket-only route', 'sites': sorted(e['sites'])})
    # Dynamic (absolute) URLs.
    dyn_ok = [d for d in exceptions.get('dynamic_url_exceptions', []) if d.get('status') == 'approved']
    dyn_used, dynamic = set(), []
    for sdk_name, rows in (('js', js_dynamic), ('flutter', fl_dynamic)):
        for d in rows:
            match = next((i for i, x in enumerate(dyn_ok) if x['sdk'] == sdk_name and x['operation'] == d['operation']
                          and ' '.join(x['expression'].split()) == ' '.join(d['expression'].split())), None)
            dynamic.append({**d, 'sdk': sdk_name, 'explained': match is not None,
                            **({'disposition': dyn_ok[match]['disposition'], 'reason': dyn_ok[match]['reason']} if match is not None else {})})
            if match is None:
                failures.append({'type': 'unexplained-dynamic-url', 'sdk': sdk_name, 'route': d['expression'],
                                 'sites': [d['site']]})
            else:
                dyn_used.add(match)
    for i, d in enumerate(dyn_ok):
        if i not in dyn_used:
            failures.append({'type': 'stale-exception', 'route': d['expression'], 'sdk': d['sdk'],
                             'reason': 'dynamic URL exception matches no current call site'})
    return {'diffs': {k: [key(r) for r in sorted(v)] for k, v in diffs.items()},
            'explained': explained, 'dynamic': dynamic, 'failures': failures}


def management_inventory(be, clients, expected, runtime):
    """Check management independently so runtime exceptions cannot explain its drift."""
    failures = []
    planes = {}
    for source, rows in [('backend', be['routes']), ('js', clients['js']), ('flutter', clients['flutter'])]:
        def reject(reason, route):
            failures.append({'type': 'management-inventory', 'sdk': source,
                             'route': route, 'reason': reason})

        for row in runtime[source]:
            path = row['path'] if source == 'backend' else sdk_route(row['path'])
            if backend_routes.normalize(path).split('/')[:3] == ['', 'v1', 'management']:
                reject('runtime inventory crosses management boundary', path)
        if source == 'backend':
            for reason in be['failures']:
                reject(reason, 'registration')
        normalized = []
        seen = set()
        for row in rows:
            path = row['path']
            full = path if source == 'backend' else '/v1' + path
            route = (row['method'], backend_routes.normalize(full))
            if full.split('/')[1:3] != ['v1', 'management'] or any(
                    x in full for x in ('//', '?', '#', '..', '\\')):
                reject('invalid management path', key(route))
            if route in seen:
                reject('duplicate method and path', key(route))
            seen.add(route)
            normalized.append(dict(row, path=route[1]) if source == 'backend' else row)
        planes[source] = normalized
        for missing in sorted(expected - seen):
            reject('missing registered contract', key(missing))
        for extra in sorted(seen - expected):
            reject('outside reviewed contract', key(extra))
    for reason in clients['failures']:
        failures.append({'type': 'management-inventory', 'route': 'SDK dispatch', 'reason': reason})
    # Never suppress a completeness finding on partial registration evidence.
    reached = set(be['reached']) if not failures else set()
    return planes, reached, failures


def management_contract(path):
    lines = path.read_text().splitlines()
    if not lines or lines != sorted(set(lines)) or any(
            not re.fullmatch(r'(GET|POST|PUT|PATCH|DELETE) /v1/management/(?:[a-z0-9-]+|:p)(?:/(?:[a-z0-9-]+|:p))*', line)
            for line in lines):
        raise ValueError('invalid management contract snapshot')
    return {tuple(line.split()) for line in lines}


def digest(paths) -> str:
    h = hashlib.sha256()
    for p in sorted(paths):
        h.update(str(p.relative_to(REPO)).encode())
        h.update(p.read_bytes())
    return h.hexdigest()


def git_head(repo: Path) -> str:
    try:
        return subprocess.run(['git', 'rev-parse', 'HEAD'], cwd=repo, capture_output=True, text=True).stdout.strip()
    except OSError:
        return 'unknown'


def render_md(result: dict) -> str:
    c = result['counts']
    lines = [
        '# ARCH-10 external-API parity gate — supersosdk {js} / superso_flutter_sdk {fl}'.format(
            js=result['versions']['js'], fl=result['versions']['flutter']),
        '',
        f"Result: **{'PASS' if result['passed'] else 'FAIL'}** (exit {0 if result['passed'] else 1}). "
        f"Generated by `{result['command']}`. The adjacent JSON holds the full inventory.",
        '',
        f"Inputs: git HEAD `{result['inputs']['git_head']}` (working tree as found; content digests in the JSON).",
        '',
        'Paths are normalized: `/v1` prefix, every parameter `:p`, no trailing slash. WebSocket upgrades and '
        'browser-navigation URLs (`resolveUrl`) count as `GET`.',
        '',
        '## Counts',
        '',
        '| Set | Routes |',
        '|---|---:|',
        f"| Backend public `/v1` routes (incl. {c['backend_websocket']} WebSocket) | {c['backend']} |",
        f"| JS SDK routes called ({c['js_call_sites']} call sites) | {c['js']} |",
        f"| Flutter SDK routes called ({c['flutter_call_sites']} call sites) | {c['flutter']} |",
        f"| Shared management operations (included above) | {c['management_common']} |",
        f"| Backend ∩ JS ∩ Flutter | {c['common_all']} |",
        '',
        '| Difference | Count | Approved exceptions | Executed protocol | Unexplained |',
        '|---|---:|---:|---:|---:|',
    ]
    for name in DIFFS:
        total = len(result['comparison']['diffs'][name])
        exp = sum(1 for e in result['comparison']['explained'] if e['diff'] == name)
        live = sum(1 for e in result['comparison'].get('protocol_coverage', []) if e['diff'] == name)
        lines.append(f'| {name} | {total} | {exp} | {live} | {total - exp - live} |')
    if 'protocol_results' in result['comparison']:
        evidence = result['comparison']['protocol_results']
        lines += ['', '## Executed protocol contracts', '', evidence['scope'] + '.', '',
                  'These remain differences in direct methods. No worker method is offered by either SDK. '
                  'No pending exception was approved. The static-only command still requires owner disposition.',
                  '', 'Executed tests include ' + ', '.join(evidence['tests']) + '.', '']
    lines += ['', '## Approved exceptions', '', '| Route | Diffs | Disposition | Reason |', '|---|---|---|---|']
    for e in result['exceptions']['route_exceptions']:
        if e['status'] == 'approved':
            lines.append(f"| `{e['method']} {e['path']}` | {', '.join(e['diffs'])} | {e['disposition']} | {e['reason']} |")
    for d in result['exceptions']['dynamic_url_exceptions']:
        if d['status'] == 'approved':
            lines.append(f"| `{d['expression']}` ({d['sdk']} {d['operation']}) | sdk_minus_backend (dynamic URL) | {d['disposition']} | {d['reason']} |")
    pend = [e for e in result['exceptions']['route_exceptions'] if e['status'] != 'approved']
    if pend:
        lines += ['', '## Pending owner decisions for direct method differences (no exceptions granted)', '',
                  '| Route | Proposed disposition | Reason |', '|---|---|---|']
        for e in pend:
            lines.append(f"| `{e['method']} {e['path']}` | {e['disposition']} | {e['reason']} |")
    lines += ['', '## Failures', '']
    if not result['failures']:
        lines.append('None.')
    else:
        lines += ['| Type | Diff/SDK | Route | Source | Note |', '|---|---|---|---|---|']
        for f in result['failures']:
            note = f.get('pending_exception', {}).get('disposition', '') and \
                f"pending: {f['pending_exception']['disposition']}" or f.get('reason', '')
            lines.append(f"| {f['type']} | {f.get('diff') or f.get('sdk', '')} | `{f['route']}` | "
                         f"{'<br>'.join(f.get('sites', []))} | {note} |")
    lines += ['', '## Extraction notes', '']
    for n in result['notes']:
        lines.append(f'- {n}')
    return '\n'.join(lines) + '\n'


def main(argv=None) -> int:
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument('--repo', type=Path, default=REPO)
    ap.add_argument('--exceptions', type=Path, default=HERE / 'exceptions.json')
    ap.add_argument('--out-dir', type=Path, default=DEFAULT_OUT)
    ap.add_argument('--name', default='parity_gate_060')
    ap.add_argument('--no-write', action='store_true')
    ap.add_argument('--dart', default='dart')
    ap.add_argument('--exercise-protocols', action='store_true',
                    help='require local SDK consumers and trusted worker HTTP lifecycle under race')
    ap.add_argument('--self-test', action='store_true')
    args = ap.parse_args(argv)
    if args.self_test:
        import unittest
        suite = unittest.defaultTestLoader.discover(str(HERE), pattern='test_*.py')
        return 0 if unittest.TextTestRunner(verbosity=1).run(suite).wasSuccessful() else 1

    repo = args.repo.resolve()
    exceptions = json.loads(args.exceptions.read_text())
    be = backend_routes.extract(repo / 'backend')
    js = run_js(repo)
    fl = flutter_routes.extract(repo / 'superso_flutter_sdk',
                                repo / 'skills/superso-flutter-sdk/scripts/inventory_tool', args.dart)
    contract = HERE / 'management_contract.txt'
    expected = management_contract(contract)
    mgmt, reached, issues = management_inventory(
        management_backend.extract(repo / 'backend'), management_sdk.extract(repo), expected,
        {'backend': be['routes'], 'js': js['routes'], 'flutter': fl['routes']})
    B = collapse(be['routes'] + mgmt['backend'], 'backend')
    J = collapse(js['routes'] + mgmt['js'], 'js')
    F = collapse(fl['routes'] + mgmt['flutter'], 'flutter')
    cmp = compare(B, J, F, exceptions, js.get('dynamic', []), fl['dynamic'])
    if args.exercise_protocols:
        protocols.bind(cmp, protocols.exercise(repo), J, F)
    failures = issues + cmp['failures']
    for f in sorted(set(be['unreached_files']) - reached):
        failures.append({'type': 'unreached-backend-route-file', 'route': f, 'reason': 'registers /v1 routes but is not reached from cmd/api/main.go'})
    for sdk_name, res in (('js', js), ('flutter', fl)):
        for u in res['unresolved']:
            failures.append({'type': 'unresolved-sdk-path', 'sdk': sdk_name, 'route': u['expression'],
                             'sites': [u['site']], 'reason': u['reason']})
    versions = {
        'js': json.loads((repo / 'supersosdk/package.json').read_text())['version'],
        'flutter': re.search(r'^version:\s*(\S+)', (repo / 'superso_flutter_sdk/pubspec.yaml').read_text(), re.M).group(1),
    }
    inputs = {
        'git_head': git_head(repo),
        'management_contract_sha256': hashlib.sha256(contract.read_bytes()).hexdigest(),
        'backend_sha256': digest([p for p in (repo / 'backend').rglob('*.go') if not p.name.endswith('_test.go')]),
        'js_src_sha256': digest([p for p in (repo / 'supersosdk/src').rglob('*.ts')]),
        'flutter_lib_sha256': digest([p for p in (repo / 'superso_flutter_sdk/lib').rglob('*.dart')]),
        'exceptions_sha256': hashlib.sha256(args.exceptions.read_bytes()).hexdigest(),
    }
    if args.exercise_protocols:
        inputs['protocol_sources_sha256'] = digest([
            HERE / path for path in ('protocols.py', 'protocol_client.dart', 'protocol_client.mjs')
        ] + [repo / 'backend/internal/modules/media/tests' / path for path in
             ('protocol_clients_test.go', 'storage_delivery_qualification_test.go', 'worker_http_contract_test.go')])
    notes = [f'Backend registrars reached from main.go: ' + '; '.join(be['registrars']) + '.',
             f"Runtime registrations evaluated: {be['raw_registrations']} (unique method+path: {len(be['routes'])}).",
             'Admin-only media routes (`if admin`) and the `/api/v1` dashboard router are excluded by construction.',
             'JS: TypeScript AST over supersosdk/src (adapted from skills/superso-sdk/scripts/extract.mjs); path helpers inlined, media act/self/decide and joinAndStore dispatched through callers.',
             'Flutter: skills/superso-flutter-sdk/scripts/inventory_tool (Dart analyzer, `pub get --offline`, temp copy) + generic helper/wrapper resolution (render.py approach).']
    notes += ['Management registrars traced separately: ' + ', '.join(sorted(reached)) + '.',
              'Management contract compares unique HTTP operations, excluding dashboard-only routes and convenience aliases.',
              'Static source parity does not prove authorization, published package availability or runtime behavior.']
    notes += [f'backend warning: {w}' for w in be['warnings'] if not w.startswith('main.go')]
    notes += [f'flutter warning: {w}' for w in fl['warnings']]

    def table(d):
        return [{'method': k[0], 'path': k[1], 'kinds': sorted(v['kinds']), 'sources': sorted(v['sites']),
                 **({'operations': sorted(v['operations'])} if v['operations'] else {})} for k, v in sorted(d.items())]

    result = {
        'gate': 'ARCH-10 external-API parity gate',
        'command': 'python3 local/engineering-tools/parity/parity_gate.py' + (' --exercise-protocols' if args.exercise_protocols else ''),
        'passed': not failures,
        'versions': versions,
        'inputs': inputs,
        'counts': {
            'backend': len(B), 'backend_websocket': sum(1 for v in B.values() if 'websocket' in v['kinds']),
            'js': len(J), 'flutter': len(F), 'js_call_sites': len(js['sites']) + len(mgmt['js']),
            'flutter_call_sites': fl['sites'] + len(mgmt['flutter']),
            'management_common': len(set(B) & set(J) & set(F) & expected),
            'common_all': len(set(B) & set(J) & set(F)),
            **{name: len(v) for name, v in cmp['diffs'].items()},
            **({'protocol_obligations': len(cmp['protocol_coverage'])} if args.exercise_protocols else {}),
            'explained': len(cmp['explained']), 'failures': len(failures),
        },
        'routes': {'backend': table(B), 'js': table(J), 'flutter': table(F)},
        'comparison': cmp,
        'failures': failures,
        'exceptions': exceptions,
        'notes': notes,
    }
    if not args.no_write:
        args.out_dir.mkdir(parents=True, exist_ok=True)
        (args.out_dir / f'{args.name}.json').write_text(json.dumps(result, indent=1, ensure_ascii=False) + '\n')
        (args.out_dir / f'{args.name}.md').write_text(render_md(result))
    c = result['counts']
    if args.exercise_protocols:
        print(f"parity gate: backend={c['backend']} js={c['js']} flutter={c['flutter']} common={c['common_all']} "
              f"approved={c['explained']} protocol={c['protocol_obligations']} failures={c['failures']} -> {'PASS' if result['passed'] else 'FAIL'}")
    else:
        print(f"parity gate: backend={c['backend']} js={c['js']} flutter={c['flutter']} common={c['common_all']} "
              f"explained={c['explained']} failures={c['failures']} -> {'PASS' if result['passed'] else 'FAIL'}")
    for f in failures:
        print(f"  FAIL {f['type']}: {f.get('diff') or f.get('sdk', '')} {f['route']} {' '.join(f.get('sites', []))}")
    return 0 if result['passed'] else 1


if __name__ == '__main__':
    sys.exit(main())
