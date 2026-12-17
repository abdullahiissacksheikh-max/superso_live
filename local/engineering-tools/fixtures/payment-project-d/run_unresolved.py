"""Run the isolated Direct-only replay regression using the qualified financial guard."""
import json
import os
import sys
import subprocess
import uuid

from run import FINANCIAL, HERE, PROFILE, ROOT, RUNS, pinned, replace_once, sha


def launch():
    if not __debug__ or str(ROOT.resolve()) != '/Users/abdullahi/Desktop/superso_live':
        raise ValueError('requires the designated workspace and assertions')
    os.umask(0o077)
    pinned(PROFILE, '3bd0f1ba08d203b703637ccdd331ce153aefad8c56fc94f3aa3bd41a57317dfe')
    original = FINANCIAL / 'qa_loopback_guard_test.go'
    guard = pinned(original, '10b5a0549ae03e1057c9bc0a18966987da11242ab193e3eb011d851dced2a795').decode()
    runner = pinned(FINANCIAL / 'execute.py', '7fa473a1108b9a616c0c9680bc38d9032bb8200b41b16fe6d967dffed6d15989').decode()
    runner = replace_once(runner, "counts['pass']==8", "counts['pass']==1")
    runner = replace_once(runner, "{'TestARCH07IncompleteProviderEvidenceKeepsReservation','TestARCH07UnknownOutcome'}",
                          "{'TestDirectOnlyUnresolvedReplay'}")
    work = RUNS / ('direct-unresolved-' + uuid.uuid4().hex)
    work.mkdir(mode=0o700)
    (work / 'tmp').mkdir(mode=0o700)
    copied = work / original.name
    copied.write_text(replace_once(guard, str(FINANCIAL), str(work)))
    tests = ROOT / 'backend/internal/modules/extauth/tests'
    (work / 'overlay.json').write_text(json.dumps({'Replace': {str(tests / copied.name): str(copied)}}))
    (work / 'selector.txt').write_text('^TestDirectOnlyUnresolvedReplay$')
    sources = [ROOT / k for k in json.loads((FINANCIAL / 'source-manifest.json').read_text())
               if not k.startswith('.run/')]
    sources.extend([PROFILE, copied, HERE / 'run.py', HERE / 'run_unresolved.py', tests / 'direct_only_replay_test.go'])
    (work / 'source-manifest.json').write_text(json.dumps({str(p.relative_to(ROOT)): sha(p.read_bytes()) for p in sources}))
    (work / 'checkpoint.json').write_text(json.dumps({
        'database': 'prog_qa_extauth_' + uuid.uuid4().hex, 'port': 55510, 'socket': str(ROOT / '.run/p10/socket'),
        'user': 'postgres', 'created': False, 'task': 'PROG-17.DIRECT-UNRESOLVED-REPLAY', 'status': 'pending'}))
    (work / 'execute.py').write_text(runner)
    return subprocess.run([sys.executable, '-IB', str(work / 'execute.py')]).returncode


if __name__ == '__main__':
    sys.exit(launch())
