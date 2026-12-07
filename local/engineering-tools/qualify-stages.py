#!/usr/bin/env python3
"""Disposable local Development/Staging API qualification; never loads stage envs."""
import base64, hashlib, json, os, pathlib, secrets, shutil, socket, subprocess, tempfile, time, urllib.request, urllib.error
ROOT = pathlib.Path(__file__).resolve().parents[2]
assert str(ROOT) == '/Users/abdullahi/Desktop/superso_live'
FIXTURES = ROOT / '.run' / 'ops-readiness' / 'stages'

def port():
    with socket.socket() as s:
        s.bind(('127.0.0.1', 0)); return s.getsockname()[1]

def qualify():
    FIXTURES.mkdir(parents=True, exist_ok=True)
    work = pathlib.Path(tempfile.mkdtemp(prefix='run-', dir=FIXTURES))
    clean = {k: os.environ[k] for k in ('PATH','HOME','TMPDIR') if k in os.environ}
    clean.update({'LC_ALL':'C','PGUSER':'postgres','GOPROXY':'off','GOFLAGS':'-mod=readonly','GOTOOLCHAIN':'auto'})
    def cmd(args, **kwargs):
        return subprocess.run(args, env=clean, stdout=subprocess.PIPE, stderr=subprocess.PIPE, check=True, timeout=180, **kwargs)
    for tool in ('go','initdb','pg_ctl','createdb','sandbox-exec'):
        if not shutil.which(tool): raise RuntimeError('required local tool unavailable: '+tool)
    # Isolated cwd prevents dotenv from reading backend/.env or repository envs.
    binary = work / 'api'
    cmd(['go','build','-o',str(binary),'./cmd/api'], cwd=ROOT/'backend')
    digest=hashlib.sha256(binary.read_bytes()).hexdigest()
    dbport=port(); processes=[]; logs=[]; started=False
    profile=work/'network.sb'
    profile.write_text('(version 1)\n(allow default)\n(deny network*)\n(allow network-inbound (local ip "localhost:*"))\n(allow network-outbound (remote ip "localhost:*"))\n')
    results=[]
    def check(name, condition):
        if not condition: raise RuntimeError('failed check: '+name)
        results.append(name)
    def request(base, path, method='GET', data=None, token=None):
        headers={'Content-Type':'application/json'}
        if token: headers['Authorization']='Bearer '+token
        req=urllib.request.Request(base+path,data=json.dumps(data).encode() if data is not None else None,headers=headers,method=method)
        try:
            with urllib.request.urlopen(req,timeout=5) as r: return r.status,json.loads(r.read()),r.headers
        except urllib.error.HTTPError as r: return r.code,json.loads(r.read()),r.headers
    try:
        cmd(['initdb','-D',str(work/'pg'),'-A','trust','-U','postgres','--no-locale'])
        cmd(['pg_ctl','-D',str(work/'pg'),'-l',str(work/'postgres.log'),'-o',f'-F -h 127.0.0.1 -k {work} -p {dbport}','-w','start']);started=True
        stages=[]
        for stage in ('development','staging'):
            name='ops_'+stage
            cmd(['createdb','-h','127.0.0.1','-p',str(dbport),name])
            apiport=port(); code=secrets.token_hex(32)
            env=dict(clean, APP_ENV=stage,PORT=str(apiport),BIND_ADDRESS='127.0.0.1',DATABASE_EXPECTED_HOST='127.0.0.1',DATABASE_URL=f'postgres://postgres@127.0.0.1:{dbport}/{name}?sslmode=disable',JWT_SECRET=secrets.token_hex(32),API_KEY_ENCRYPTION_KEY=base64.b64encode(secrets.token_bytes(32)).decode(),SUPER_ADMIN_SETUP_SHA256=hashlib.sha256(code.encode()).hexdigest())
            log=open(work/(stage+'.log'),'wb');logs.append(log)
            proc=subprocess.Popen(['sandbox-exec','-f',str(profile),str(binary)],cwd=work,env=env,stdout=log,stderr=log);processes.append(proc)
            base=f'http://127.0.0.1:{apiport}'
            for _ in range(100):
                if proc.poll() is not None:
                    log.flush()
                    detail=(work/(stage+'.log')).read_text(errors='replace')
                    known=next((line for line in detail.splitlines() if 'fatal:' in line or 'sandbox-exec:' in line), 'unclassified startup failure')
                    raise RuntimeError(stage+' API startup: '+known[:300])
                try:
                    status,_,_=request(base,'/ready')
                    if status==200: break
                except (OSError,ValueError): pass
                time.sleep(.1)
            else: raise RuntimeError(stage+' readiness timeout')
            check(stage+' health',request(base,'/health')[0]==200)
            check(stage+' readiness',request(base,'/ready')[0]==200)
            check(stage+' unauthenticated admin denial',request(base,'/api/v1/admin/me')[0]==401)
            password=secrets.token_urlsafe(20)+'-A9'
            body={'full_name':'OPS Synthetic Owner','username':'ops_owner','email':stage+'@example.invalid','phone':'+252615000001','password':password,'confirm_password':password,'setup_code':code}
            check(stage+' owner setup',request(base,'/api/v1/admin/setup/','POST',body)[0]==201)
            status,response,headers=request(base,'/api/v1/admin/login','POST',{'email':body['email'],'password':password})
            check(stage+' login',status==200)
            token=response['data']['token']
            check(stage+' protected own session',request(base,'/api/v1/admin/me',token=token)[0]==200)
            expected='superso_session_staging=' if stage=='staging' else 'superso_session='
            check(stage+' cookie separation',expected in (headers.get('Set-Cookie') or ''))
            check(stage+' closed owner setup',request(base,'/api/v1/admin/setup/','POST',body)[0]==409)
            stages.append((stage,base,token))
        for stage,base,token in stages:
            other=next(t for s,b,t in stages if s!=stage)
            check(stage+' cross-stage bearer refusal',request(base,'/api/v1/admin/me',token=other)[0]==401)
        # Source artifact identity is the same binary for both isolated stages.
        report={'scope':'disposable local API stages, synthetic identities; no shared stage access','binary_sha256':digest,'checks':results,'passed':len(results),'network':'sandbox-exec localhost-only API networking','provider_credentials':'none','work':str(work.relative_to(ROOT))}
        (work/'result.json').write_text(json.dumps(report,indent=2)+'\n')
        print(json.dumps(report))
    finally:
        for proc in reversed(processes):
            if proc.poll() is None:
                proc.terminate()
                try: proc.wait(timeout=10)
                except subprocess.TimeoutExpired: proc.kill();proc.wait()
        for log in logs: log.close()
        if started: subprocess.run(['pg_ctl','-D',str(work/'pg'),'-m','immediate','-w','stop'],env=clean,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL,timeout=30)
        # Logs can contain synthetic identity/session details. Retain result and
        # source artifact identity only; remove synthetic DB/logs after stop.
        for item in ('pg','postgres.log','development.log','staging.log'):
            p=work/item
            if p.is_dir(): shutil.rmtree(p)
            elif p.exists(): p.unlink()
if __name__=='__main__':
    try: qualify()
    except Exception as e:
        # Never echo subprocess arguments/environment or HTTP payloads.
        print(json.dumps({'success':False,'error':type(e).__name__,'message':str(e) if isinstance(e,RuntimeError) else 'local qualification failed; no payload logged'}));raise SystemExit(1)
