"""ARCH-10 live local transport checks. No stored or supplied pass receipts."""
from __future__ import annotations

import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile

HERE = Path(__file__).resolve().parent
REPO = HERE.parents[2]
ROUTES = {
    'GET /v1/storage/files/download': 'url-transport',
    'GET /v1/media/leases/:p/segments/:p': 'url-transport',
    'POST /v1/media/worker/claim': 'server-worker',
    **{'POST /v1/media/worker/jobs/:p/' + op: 'server-worker'
       for op in ('start', 'finish', 'fail')},
}
DIFFS = ('backend_minus_js', 'backend_minus_flutter')
STORAGE = 'TestStorageDeliveryQualification'
WORKER = 'TestMediaWorkerHTTPContract'
TESTS = {STORAGE, STORAGE+'/local', WORKER}


def receipts(stream):
    """Go test JSON, requiring fresh passing parent, subtest and package events."""
    passed = set()
    clients = set()
    package = 'superso.io/core/internal/modules/media/tests'
    for line in stream.splitlines():
        event = json.loads(line)
        if event.get('Package') != package or event['Action'] in ('fail', 'skip'):
            raise ValueError('Unexpected package, skip or failure in transport suite')
        test = event.get('Test')
        if event['Action'] == 'pass':
            if test in passed:
                raise ValueError('Duplicate transport receipt')
            passed.add(test)
        if test == STORAGE+'/local' and event['Action'] == 'output':
            for lang in ('js', 'flutter'):
                if event['Output'].strip().endswith(': PASS protocol-client '+lang):
                    clients.add(lang)
    if passed != TESTS | {None} or clients != {'js', 'flutter'}:
        raise ValueError('Incomplete transport or client evidence')
    return {'tests': sorted(TESTS), 'consumers': sorted(clients),
            'scope': 'Loopback PostgreSQL, local Storage, FFmpeg, SDK URL consumers and trusted worker HTTP lifecycle',
            'stream_sha256': hashlib.sha256(stream).hexdigest()}


def exercise(repo):
    if repo != REPO:
        raise ValueError('Protocol execution requires the colocated checkout')
    scratch = repo / '.run'
    if scratch.resolve() != scratch:
        raise ValueError('Expected local scratch directory')
    scratch.mkdir(exist_ok=True)
    with tempfile.TemporaryDirectory(prefix='pr-', dir=scratch) as tmp:
        work = Path(tmp)
        env = dict(PATH=os.environ['PATH'], HOME=os.environ['HOME'], LC_ALL='C',
                   CI='true', GOPROXY='off', PGHOST=tmp, PGPORT='55479',
                   PGUSER='postgres', PGDATABASE='postgres')

        def run(*args, cwd=work, timeout=120):
            result = subprocess.run(args, cwd=cwd, env=env, capture_output=True, timeout=timeout)
            if result.returncode:
                raise ValueError(f'Protocol fixture failed in {Path(args[0]).name}, exit {result.returncode}')
            return result.stdout

        for name in ('protocol_client.mjs', 'protocol_client.dart'):
            shutil.copyfile(HERE / name, work / name)
        js = repo / 'supersosdk'
        run(js/'node_modules/.bin/tsc', '-p', js/'tsconfig.json', '--outDir', work/'dist')
        (work/'dist/package.json').write_text('{"type":"module"}\n')
        (work/'pubspec.yaml').write_text("""name: local_protocol_consumer
publish_to: none
environment:
  sdk: '>=3.3.0 <4.0.0'
dependencies:
  flutter:
    sdk: flutter
  superso_flutter_sdk:
    path: ../../superso_flutter_sdk
dev_dependencies:
  flutter_test:
    sdk: flutter
""")
        run('flutter', 'pub', 'get', '--offline')
        run('dart', 'analyze', 'protocol_client.dart')
        run('initdb', '-D', 'db', '-U', 'postgres', '--no-locale', '-A', 'trust', '-E', 'UTF8')
        run('pg_ctl', '-D', 'db', '-l', 'pg.log', '-o',
            f"-k {tmp} -p 55479 -c listen_addresses=''", '-w', 'start')
        try:
            run('createdb', 'mediacheck')
            env.update(MEDIA_TEST_DATABASE_URL=f'postgres:///mediacheck?host={tmp}&port=55479&user=postgres&sslmode=disable',
                       SUPERSO_PROTOCOL_CONSUMERS=tmp)
            return receipts(run(repo/'local/go.sh', 'test', '-count=1', '-race', '-json',
                                './internal/modules/media/tests',
                                '-run', f'^({WORKER}|{STORAGE})$/^local$',
                                cwd=repo/'backend', timeout=360))
        finally:
            run('pg_ctl', '-D', 'db', '-m', 'fast', '-w', 'stop')


def bind(comparison, evidence, js, flutter):
    """Keep direct differences visible. Require exact coverage and forbid worker calls."""
    if evidence.get('tests') != sorted(TESTS) or evidence.get('consumers') != ['flutter', 'js']:
        raise ValueError('Missing fresh protocol results')
    if any(method+' '+path in ROUTES for method, path in set(js) | set(flutter)):
        raise ValueError('Protocol-only route exposed through application SDK')
    expected = {(d, r) for d in DIFFS for r in ROUTES}
    matched = []
    remaining = []
    for item in comparison['failures']:
        pair = (item.get('diff'), item.get('route'))
        pending = item.get('pending_exception', {})
        if (item['type'] == 'unexplained-difference' and pair in expected
                and pending.get('disposition') == ROUTES[pair[1]]):
            expected.remove(pair)
            matched.append({'diff': pair[0], 'route': pair[1],
                            'contract': ROUTES[pair[1]], 'sources': item['sites']})
        else:
            remaining.append(item)
    if expected:
        raise ValueError('Unmatched or changed protocol ownership')
    comparison.update(protocol_results=evidence, protocol_coverage=matched, failures=remaining)
