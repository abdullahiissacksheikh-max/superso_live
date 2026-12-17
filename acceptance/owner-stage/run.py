"""Local macOS-only staging. Synthetic proof in memory, isolated cluster, no remote URL input."""
from pathlib import Path
import base64, concurrent.futures, hashlib, http.client, json, os, secrets, socket, subprocess, tempfile, time, traceback
root=Path(__file__).resolve().parents[2]
binary=root/'.run/owner'
os.umask(0o077)
def require(ok):
    if not ok:
        raise RuntimeError('check failed')
def port():
    with socket.socket() as s:
        s.bind(('127.0.0.1',0))
        return s.getsockname()[1]

def run(w,browser,limited=False,edge=False):
    env=dict(HOME=str(w),TMPDIR=str(w),PATH='/Library/PostgreSQL/18/bin:/opt/homebrew/bin:/usr/bin:/bin',LC_ALL='C')
    def cmd(*args, child=env, data=None):
        p=subprocess.run(args,input=data,cwd=w,env=child,capture_output=True,timeout=100)
        if p.returncode: raise RuntimeError(Path(args[0]).name+' failed')
        return p.stdout.strip()
    revision=cmd('git','-C',root,'rev-parse','HEAD').decode()
    dbport=str(port())
    pg=w/'pg'
    pwd=secrets.token_hex(32)
    runtime=secrets.token_hex(32)
    auth=dict(env,PGPASSWORD=pwd)
    cmd('initdb','--no-locale','-E','UTF8','-D',pg,'-U','postgres','-A','scram-sha-256','--pwfile=/dev/stdin',data=(pwd+'\n').encode())
    cmd('pg_ctl','-D',pg,'-l',w/'pg.log','-o',f'-h 127.0.0.1 -p {dbport} -c unix_socket_directories= -c log_statement=none -c log_min_error_statement=panic','-w','start')
    def sql(stmt,db='ops_staging'):
        return cmd('psql','-XqAt','-v','ON_ERROR_STOP=1','-h','127.0.0.1','-p',dbport,'-U','postgres','-d',db,child=auth,data=stmt.encode())
    def dsn(user,p):
        return f'postgres://{user}:{p}@127.0.0.1:{dbport}/ops_staging?sslmode=disable'
    proof=secrets.token_hex(32)
    password=secrets.token_hex(20)+'!Ab1'
    profile=dict(full_name='Synthetic Owner',username='test_owner',email='owner@example.invalid',phone='+252615000001',password=password,confirm_password=password,setup_code=proof)
    sandbox=['sandbox-exec','-p','(version 1)(allow default)(deny network*)(allow network-inbound (local ip "localhost:*"))(allow network-outbound (remote ip "localhost:*"))']
    processes=[]
    def start(digest,restricted=limited):
        n=port()
        cfg=dict(env,APP_ENV='staging',TRUSTED_PROXIES='127.0.0.1',DATABASE_EXPECTED_HOST='127.0.0.1',PORT=str(n),BIND_ADDRESS='127.0.0.1',SUPERSO_BACKGROUND_WORKERS='none',DATABASE_URL=dsn('superso_stage_local',runtime),JWT_SECRET=jwt,API_KEY_ENCRYPTION_KEY=key,SUPER_ADMIN_SETUP_SHA256=digest)
        if restricted:
            del cfg['SUPERSO_BACKGROUND_WORKERS']
            cfg.update(SUPERSO_LIMITED_SERVICE='owner-access', FUNCTIONS_NATIVE_RUNTIME_ENABLED='false', FUNCTIONS_CONTROL_PLANE_ENABLED='false')
        args=[*sandbox,binary/'api']
        if restricted:
            for conflicting, command in ((cfg,args), ({k:v for k,v in cfg.items() if k!='SUPERSO_LIMITED_SERVICE'},args+['--owner-access'])):
                refusal=subprocess.run(command,cwd=w,env=conflicting,capture_output=True,timeout=5)
                require(refusal.returncode==1 and b'invalid limited service configuration' in refusal.stderr)
            args.append('--owner-access')
        app=subprocess.Popen(args,cwd=w,env=cfg,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
        processes.append(app)
        for _ in range(120):
            require(app.poll() is None)
            try:
                if call(n)[0]==200:return n
            except OSError: pass
            time.sleep(.1)
        raise RuntimeError('setup unavailable')
    def call(n,body=None):
        c=http.client.HTTPConnection('127.0.0.1',n,timeout=10)
        try:
            c.request('POST' if body else 'GET','/api/v1/admin/setup',json.dumps(body) if body else None,{'Content-Type':'application/json'})
            r=c.getresponse()
            raw=r.read()
            require(r.getheader('Cache-Control')=='no-store' and all(x.encode() not in raw for x in (proof,password)))
            return r.status,json.loads(raw).get('data')
        finally:c.close()
    def stop():
        for p in processes:
            if p.poll() is None:p.terminate()
            p.wait(timeout=20)
    jwt=secrets.token_hex(32)
    key=base64.b64encode(secrets.token_bytes(32)).decode()
    try:
        sql('CREATE DATABASE ops_staging;', 'postgres')
        cmd(*sandbox,binary/'migrate','-stage','staging','-fixture-root',pg,'-revision',revision,child=dict(env,MIGRATION_DATABASE_URL=dsn('postgres',pwd)))
        sql(f"ALTER ROLE superso_stage_local PASSWORD '{runtime}';")
        grants=(Path(__file__).parent/'restrict.sql').read_text()
        sql(grants)
        ordinary="GRANT SELECT,UPDATE ON admins,projects,api_keys,db_documents TO superso_stage_local;"
        no_audit="REVOKE INSERT(actor_id,target_id,action) ON admin_access_audit FROM superso_stage_local;"
        if not limited:sql(ordinary+no_audit)
        require(sql("SELECT NOT has_schema_privilege('superso_stage_local','public','CREATE') AND NOT has_table_privilege('superso_stage_local','admins','DELETE,INSERT') AND NOT has_table_privilege('superso_stage_local','admin_access_audit','DELETE,UPDATE')")==b't')
        print('restricted fixture ready',flush=True)
        digest=hashlib.sha256(proof.encode()).hexdigest()
        a,b=start(digest),start(digest)
        if limited:
            c=http.client.HTTPConnection('127.0.0.1',a,timeout=5)
            try:
                for method,path,status in [('GET','/health',200),('GET','/ready',200),
                    ('GET','/api/v1/projects',401),('GET','/v1/storage/files',503),
                    ('GET','/v1/media/signal',503),('POST','/v1/functions/x',503),
                    ('PUT','/api/v1/projects/x/storage/providers',503),
                    ('POST','/api/v1/admin/website-settings/assets',503)]:
                    c.request(method,path)
                    r=c.getresponse()
                    r.read()
                    require(r.status==status and r.getheader("X-Superso-Profile")=="owner-access")
            finally:c.close()
            print("limited readiness, authorization and excluded routes verified",flush=True)
        require(call(a)[1]==dict(available=True,reason='ready'))
        require(call(a,dict(profile,setup_code=secrets.token_hex(32)))[0]==403)
        def ready_status(expected):
            for n in (a,b):
                conn=http.client.HTTPConnection('127.0.0.1',n,timeout=5)
                try:
                    conn.request('GET','/ready')
                    reply=conn.getresponse()
                    reply.read()
                    require(reply.status==expected)
                finally:conn.close()
        if limited:
            sql(no_audit)
            ready_status(503)
        require(call(a,profile)[0]==500 and sql('SELECT count(*) FROM admins')==b'0')
        print('missing audit write rolls back creation',flush=True)
        sql('GRANT INSERT(actor_id,target_id,action) ON admin_access_audit TO superso_stage_local;')
        if limited:ready_status(200)
        if edge:
            import sys
            sys.path.insert(0,str(Path(__file__).resolve().parent))
            from edge_test import exercise
            exercise(w,cmd,env,a,profile,port(),require)
            require(call(b,profile)[0]==409)
            require(sql("SELECT session_version FROM admins WHERE role='super_admin'")==b'2')
        elif browser:
            cmd('openssl','req','-new','-x509','-newkey','rsa:2048','-nodes','-days','1','-subj','/CN=stage.superso.invalid','-addext','subjectAltName=DNS:stage.superso.invalid','-keyout','edge.key','-out','edge.pem')
            child=subprocess.run(['node',Path(__file__).with_name('browser.cjs')],input=json.dumps(dict(profile=profile,api=a,limited=limited)).encode(),cwd=w,env=env,capture_output=True,timeout=65)
            require(child.returncode==0)
            require(call(b,profile)[0]==409)
            require(sql("SELECT session_version FROM admins WHERE role='super_admin'")==b'1')
            print('React setup, closure, secure session and persistent logout passed')
        else:
            other=dict(profile,username='other_owner',email='second@example.invalid')
            with concurrent.futures.ThreadPoolExecutor(2) as ex:
                results=list(ex.map(call,(a,b),(profile,other)))
            codes=[r[0] for r in results]
            print('distinct-owner race',sorted(codes),flush=True)
            require(sorted(codes)==[201,409])
            require(call(b,(profile,other)[codes.index(409)])[0]==409)
        require(sql("SELECT count(*) FROM admins")==b'1')
        require(sql("SELECT count(*) FROM admin_access_audit WHERE action='super_admin_bootstrapped'")==b'1')
        require(sql("SELECT count(*) FROM admins WHERE role='super_admin' AND status='active'")==b'1')
        require(sql("SELECT count(*) FROM admin_access_audit JOIN admins ON admins.id=actor_id WHERE actor_id=target_id AND action='super_admin_bootstrapped' AND role='super_admin'")==b'1')
        stop()
        c=start(digest)
        require(call(c)[1]==dict(available=False,reason='complete') and call(c,profile)[0]==409)
        sql("UPDATE admins SET role='admin' WHERE role='super_admin';")
        require(call(c,profile)[0]==409)
        if limited:
            sql("UPDATE admin_developer_login_policy SET enabled=TRUE; UPDATE admins SET role='developer';")
            stop()
            sql(ordinary)
            # Positive normal-login control reads policy metadata after owner-only checks.
            sql("GRANT SELECT(updated_at) ON admin_developer_login_policy TO superso_stage_local")
            standard=start('',restricted=False)
            def request(n,path,bearer=None):
                h={'Content-Type':'application/json'}
                if bearer: h['Authorization']='Bearer '+bearer
                conn=http.client.HTTPConnection('127.0.0.1',n,timeout=5)
                try:
                    login=path=='admin/login'
                    conn.request('POST' if login or path=='admin/logout' else 'GET','/api/v1/'+path,
                        json.dumps(dict(email=profile['email'],password=password)) if login else None,h)
                    response=conn.getresponse()
                    return response.status,json.loads(response.read()).get('data')
                finally:conn.close()
            code,session=request(standard,'admin/login')
            require(code==200 and session['token'])
            require(request(standard,'admin/me',session['token'])[0]==200)
            require(request(standard,'session',session['token'])[1]['role']=='developer')
            stop()
            sql(grants)
            c=start(digest)
            require(request(c,'admin/login')[0]==403)
            for path in ('admin/me','projects'):
                require(request(c,path,session['token'])[0]==403)
            require(request(c,'session',session['token'])==(200,None))
            require(request(c,'admin/logout',session['token'])[0]==200)
            stop()
            sql(ordinary+"GRANT SELECT(updated_at) ON admin_developer_login_policy TO superso_stage_local;")
            standard=start('',restricted=False)
            require(request(standard,'admin/me',session['token'])[0]==401)
            print('enabled developer and existing session denied in limited profile only',flush=True)
        stop()
        if limited:
            sql("UPDATE admins SET role='super_admin';")
            sql(grants+no_audit+"REVOKE INSERT(id,username,email,password_hash,full_name,phone,role,status) ON admins FROM superso_stage_local;")
        d=start('')
        require(call(d)[1]['reason']=='complete' and call(d,profile)[0]==404)
        print('restart, demotion and proof removal preserve closure')
    finally:
        try:stop()
        finally:cmd('pg_ctl','-D',pg,'-m','fast','-w','stop')

if __name__=='__main__':
    base=root/'.run/ops-readiness/stages'
    base.mkdir(parents=True,exist_ok=True)
    try:
        for browser,limited in ((False,False),(True,False),(True,True)):
            with tempfile.TemporaryDirectory(dir=base,prefix='run-') as tmp:run(Path(tmp),browser,limited)
        require((binary/'limited'/'index.html').is_file())
        with tempfile.TemporaryDirectory(dir=base,prefix='run-edge-') as tmp:run(Path(tmp),True,True,True)
    except Exception as e:
        print(type(e).__name__,[f.lineno for f in traceback.extract_tb(e.__traceback__)])
        raise SystemExit(1)
