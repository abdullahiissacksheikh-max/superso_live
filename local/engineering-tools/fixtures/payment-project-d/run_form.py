"""Exercise the actual Direct settings form against Core in one synthetic database."""
import json
import os
import subprocess
import sys
import uuid

from run import HERE, ROOT, RUNS, FINANCIAL, PROFILE, pinned, replace_once, sha


def launch():
    if not __debug__ or ROOT != ROOT.resolve() or str(ROOT) != '/Users/abdullahi/Desktop/superso_live':
        raise ValueError('requires the local project and enabled checks')
    os.umask(0o077)
    pinned(PROFILE, '3bd0f1ba08d203b703637ccdd331ce153aefad8c56fc94f3aa3bd41a57317dfe')
    original = FINANCIAL / 'qa_loopback_guard_test.go'
    guard = pinned(original, '10b5a0549ae03e1057c9bc0a18966987da11242ab193e3eb011d851dced2a795').decode()
    runner = pinned(FINANCIAL / 'execute.py', '7fa473a1108b9a616c0c9680bc38d9032bb8200b41b16fe6d967dffed6d15989').decode()
    runner = replace_once(runner, "ENV['MEDIA_TEST_DATABASE_URL']=dsn",
                          "ENV['MEDIA_TEST_DATABASE_URL']=dsn\n ENV['PROJECT_D_FIXTURE']=str(RUN)")
    runner = replace_once(runner, "counts['pass']==8", "counts['pass']==1")
    runner = replace_once(runner, "{'TestARCH07IncompleteProviderEvidenceKeepsReservation','TestARCH07UnknownOutcome'}",
                          "{'TestProjectDGatewayFormCore'}")
    # All form-Core calls travel over pipes to an in-process Fiber server.
    runner = replace_once(runner, "guard['allowed_loopback_requests']>0", "guard['allowed_loopback_requests']==0")
    work = RUNS / ('project-d-form-' + uuid.uuid4().hex)
    work.mkdir(mode=0o700)
    (work/'tmp').mkdir(mode=0o700)
    print(work.relative_to(ROOT), flush=True)
    subprocess.run(['/usr/bin/sandbox-exec', '-p', '(version 1)(allow default)(deny network*)',
                    '/opt/homebrew/bin/node', str(HERE/'build-form.cjs'), str(work)],
                   env={'PATH':'/opt/homebrew/bin:/usr/bin:/bin','HOME':str(work),'TMPDIR':str(work/'tmp')},
                   stdin=subprocess.DEVNULL, check=True, timeout=60)
    copied_guard = work/original.name
    copied_guard.write_text(replace_once(guard, str(FINANCIAL), str(work)))
    target = ROOT/'backend/internal/modules/extauth/tests'
    (work/'overlay.json').write_text(json.dumps({'Replace': {
        str(target/copied_guard.name): str(copied_guard),
        str(target/'qa_project_d_form_test.go'): str(HERE/'form_core_test.go')}}))
    (work/'selector.txt').write_text('^TestProjectDGatewayFormCore$')
    inputs = [ROOT/k for k in json.loads((FINANCIAL/'source-manifest.json').read_text()) if not k.startswith('.run/')]
    inputs.extend([PROFILE, copied_guard, HERE/'run_form.py', HERE/'run.py', HERE/'form_core_test.go',
                   HERE/'form.tsx', HERE/'build-form.cjs', work/'form.cjs', work/'dom.cjs',
                   ROOT/'frontend/src/pages/projects/payment/PaymentGateways.tsx', ROOT/'frontend/src/services/api.ts'])
    (work/'source-manifest.json').write_text(json.dumps({str(p.relative_to(ROOT)):sha(p.read_bytes()) for p in inputs}))
    (work/'checkpoint.json').write_text(json.dumps({
        'database':'prog_qa_extauth_'+uuid.uuid4().hex, 'port':55510, 'socket':str(ROOT/'.run/p10/socket'),
        'user':'postgres', 'created':False, 'task':'PROG-17.GATEWAY-FORM-CORE', 'status':'pending'}))
    (work/'execute.py').write_text(runner)
    return subprocess.run([sys.executable,'-IB',str(work/'execute.py')]).returncode


if __name__ == '__main__':
    sys.exit(launch())
