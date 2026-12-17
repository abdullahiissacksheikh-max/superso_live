"""Disposable Linux rehearsal. Run without any shared environment or credentials."""
import base64
import hashlib
import json
import os
from pathlib import Path
import re
import secrets
import signal
import socket
import subprocess
import sys
import tempfile
import time
import urllib.request
import urllib.error

STAGE = 'staging'
DB = 'ops_staging'


def require(condition):
    if not condition:
        raise RuntimeError('qualification failed')


def port():
    with socket.socket() as s:
        s.bind(('127.0.0.1', 0))
        return s.getsockname()[1]


def qualify(root, revision, checks):
    require(sys.platform == 'linux' and os.geteuid() != 0 and re.fullmatch('[a-f0-9]{40}', revision))
    require(not set(os.environ).difference({'HOME','PATH','LC_ALL','LANG','TMPDIR','PWD','SHLVL','_'}))
    require((root/'REVISION').read_text().strip() == revision)
    os.umask(0o077)
    parent = root/'.run/ops-readiness/stages'
    parent.mkdir(parents=True,exist_ok=True)
    require(parent.resolve() == parent and root.stat().st_uid == os.getuid())
    with tempfile.TemporaryDirectory(dir=parent,prefix='run-') as name:
        work = Path(name)
        pg = work/'pg'
        clean = dict(PATH='/usr/lib/postgresql/18/bin:/usr/bin:/bin', HOME=name, TMPDIR=name, LANG='C.UTF-8')
        children = []
        def run(*args,env=clean,data=None,success=True):
            c=subprocess.run(args,cwd=work,env=env,input=data,capture_output=True,timeout=120)
            require((c.returncode==0)==success)
            return c.stdout
        def start(binary,env,*args):
            p=subprocess.Popen([root/binary,*args],cwd=work,env=env,stdin=subprocess.DEVNULL,
                               stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
            children.append(p)
            return p
        def passed(label):
            checks.append(label)
        dbport=port()
        require(dbport not in (5432,6432))
        pw=secrets.token_hex(32)
        runtime=secrets.token_hex(32)
        media=secrets.token_hex(32)
        index=secrets.token_hex(32)
        def dsn(role,password,database=DB):
            return f'postgres://{role}:{password}@127.0.0.1:{dbport}/{database}?sslmode=disable'
        def sql(statement,role='postgres',password=pw,db=DB,success=True):
            return run('psql','-XqAt','-v','ON_ERROR_STOP=1','-h','127.0.0.1','-p',str(dbport),
                       '-U',role,'-d',db,env=dict(clean,PGPASSWORD=password),data=statement.encode(),
                       success=success).strip()
        require(b'18.' in run('initdb','--version'))
        with tempfile.NamedTemporaryFile(dir=work) as private:
            private.write((pw+'\n').encode())
            private.flush()
            run('initdb','-D',pg,'-U','postgres','-A','scram-sha-256','--pwfile='+private.name,'--no-locale','-E','UTF8')
        opts=f"-h 127.0.0.1 -p {dbport} -c unix_socket_directories= -c log_min_error_statement=panic -c log_statement=none"
        run('pg_ctl','-D',pg,'-l',work/'pg.log','-o',opts,'-w','start')
        try:
            require(sql('SHOW data_directory',db='postgres').decode()==str(pg))
            sql('CREATE DATABASE ops_staging;',db='postgres')
            passed('private PostgreSQL 18 with SCRAM')
            args=(root/'migrate','-stage',STAGE,'-revision',revision,'-functions','-fixture-root',pg)
            mig=dict(clean,MIGRATION_DATABASE_URL=dsn('postgres',pw))
            plan=json.loads(run(*args,'-plan',env=mig))
            require(len(plan['pending'])>0 and sql("SELECT to_regclass('public.schema_migrations') IS NULL")==b't')
            passed('plan does not mutate')
            run(*args,env=mig)
            require(not json.loads(run(*args,'-plan',env=mig))['pending'])
            run(*args,env=mig)
            passed('direct migration and replay')
            sql(f"""
            ALTER ROLE superso_stage_local PASSWORD '{runtime}';
            CREATE ROLE superso_stage_media LOGIN PASSWORD '{media}';
            GRANT USAGE ON SCHEMA public TO superso_stage_media;
            GRANT SELECT ON schema_migrations TO superso_stage_media;
            GRANT SELECT, UPDATE ON live_processing_jobs TO superso_stage_media;
            GRANT SELECT, INSERT ON media_worker_events TO superso_stage_media;
            GRANT USAGE ON SEQUENCE media_worker_events_seq_seq TO superso_stage_media;
            CREATE ROLE superso_stage_index LOGIN NOINHERIT PASSWORD '{index}';
            CREATE ROLE superso_stage_index_owner NOLOGIN;
            GRANT superso_stage_index_owner TO superso_stage_index;
            GRANT USAGE,CREATE ON SCHEMA public TO superso_stage_index_owner;
            ALTER TABLE public.db_documents OWNER TO superso_stage_index_owner;
            GRANT USAGE ON SCHEMA public TO superso_stage_index;
            GRANT SELECT ON db_indexes,db_index_jobs,db_project_index_maintenance TO superso_stage_index;
            """)
            require(sql("SELECT current_user", 'superso_stage_local',runtime)==b'superso_stage_local')
            sql('CREATE TABLE public.unexpected_ddl(i integer)','superso_stage_local',runtime,success=False)
            sql('SELECT 1 FROM admins LIMIT 1','superso_stage_media',media,success=False)
            passed('API DDL and Media admin read denied')
            mediaenv=dict(clean,APP_ENV=STAGE,MEDIA_WORKER_DATABASE_URL=dsn('superso_stage_media',media),
                          MEDIA_WORKER_ID='staging-proof',FUNCTIONS_CONTROL_PLANE_ENABLED='true')
            run(root/'media-worker','--check',env=mediaenv)
            passed('restricted Media preflight')
            with tempfile.TemporaryDirectory(prefix='ss-index-') as sd:
                sock=Path(sd)/'index.sock'
                child=start('index-worker',dict(clean,SUPERSO_INDEX_WORKER_DSN=dsn('superso_stage_index',index)),
                    '-socket',str(sock),'-api-uid',str(os.getuid()),'-worker-role','superso_stage_index',
                    '-owner-role','superso_stage_index_owner','-api-role','superso_stage_local')
                for _ in range(100):
                    if sock.is_socket():break
                    require(child.poll() is None)
                    time.sleep(.05)
                require(sock.is_socket())
                passed('private index worker')
                appport=port()
                code=secrets.token_hex(32)
                api=dict(clean,APP_ENV=STAGE,PORT=str(appport),BIND_ADDRESS='127.0.0.1',
                         DATABASE_EXPECTED_HOST='127.0.0.1',DATABASE_URL=dsn('superso_stage_local',runtime),
                         SUPERSO_INDEX_WORKER_SOCKET=str(sock),FUNCTIONS_CONTROL_PLANE_ENABLED='true',
                         SUPERSO_BACKGROUND_WORKERS='management',JWT_SECRET=secrets.token_hex(32),
                         API_KEY_ENCRYPTION_KEY=base64.b64encode(secrets.token_bytes(32)).decode(),
                         SUPER_ADMIN_SETUP_SHA256=hashlib.sha256(code.encode()).hexdigest())
                pre=json.loads(run(root/'api','--preflight',env=api))
                require(pre['ledger_compatible'] and pre['pending_names']==[])
                passed('restricted API preflight')
                app=start('api',api)
                base=f'http://127.0.0.1:{appport}'
                class NoRedirect(urllib.request.HTTPRedirectHandler):
                    def redirect_request(self, *args):
                        return None
                client=urllib.request.build_opener(urllib.request.ProxyHandler({}),NoRedirect())
                def request(path,body=None,token=None):
                    headers={'Content-Type':'application/json'}
                    if token:headers['Authorization']='Bearer '+token
                    req=urllib.request.Request(base+path,headers=headers,data=None if body is None else json.dumps(body).encode())
                    try:
                        with client.open(req,timeout=4) as response:
                            return response.status,json.load(response)
                    except urllib.error.HTTPError as e:
                        return e.code,{}
                for _ in range(120):
                    require(app.poll() is None)
                    try:
                        if request('/ready')[0]==200:break
                    except urllib.error.URLError:pass
                    time.sleep(.1)
                require(request('/ready')[0]==200 and request('/health')[0]==200)
                passed('API readiness and health')
                password=secrets.token_hex(20)+'-A9'
                if '--wait' in sys.argv:
                    import select
                    require(select.select([sys.stdin],[],[],60)[0])
                    password=sys.stdin.readline(48).strip()
                    require(re.fullmatch('[a-f0-9]{40}-A9', password))
                user=dict(full_name='Synthetic Owner',username='stage_owner',email='stage@example.invalid',
                          phone='+252615000001',password=password,confirm_password=password,setup_code=code)
                require(request('/api/v1/admin/setup/',user)[0]==201)
                require(request('/api/v1/admin/setup/',user)[0]==409)
                status,response=request('/api/v1/admin/login',dict(email=user['email'],password=password))
                require(status==200 and request('/api/v1/admin/me')[0]==401)
                require(request('/api/v1/admin/me',token=response['data']['token'])[0]==200)
                passed('owner bootstrap, session and denial')
                require(child.poll() is None)
                # Optional SDK driver uses a dedicated private SSH forwarding session.
                if '--wait' in sys.argv:
                    print(json.dumps(dict(ready=appport)),flush=True)
                    import select
                    require(select.select([sys.stdin],[],[],480)[0] and sys.stdin.readline()=='finish\n')
                    require(app.poll() is None and request('/ready')[0]==200)
                for proc in (app,child):
                    proc.send_signal(signal.SIGTERM)
                    proc.wait(timeout=20)
                passed('service drain')
            run('pg_dump','-h','127.0.0.1','-p',str(dbport),'-U','postgres','-Fc','-f',work/'backup',DB,env=dict(clean,PGPASSWORD=pw))
            sql('CREATE DATABASE ops_staging_restored;',db='postgres')
            run('pg_restore','-h','127.0.0.1','-p',str(dbport),'-U','postgres','--exit-on-error','-d','ops_staging_restored',work/'backup',env=dict(clean,PGPASSWORD=pw))
            for q in ['SELECT count(*) FROM admins','SELECT name,source_sha256 FROM schema_migrations ORDER BY id']:
                expected=sql(q)
                require(expected and expected==sql(q,db='ops_staging_restored'))
            restored=dict(clean,MIGRATION_DATABASE_URL=dsn('postgres',pw,'ops_staging_restored'))
            require(not json.loads(run(*args,'-plan',env=restored))['pending'])
            passed('logical restore and ledger equality')
        finally:
            for child in reversed(children):
                if child.poll() is None:
                    child.terminate()
                    try:child.wait(timeout=10)
                    except subprocess.TimeoutExpired:
                        child.kill()
                        child.wait()
            run('pg_ctl','-D',pg,'-m','fast','-w','stop')
            passed('private cluster stopped')


if __name__=='__main__':
    receipt=[]
    try:
        qualify(Path.cwd(),sys.argv[1],receipt)
    except Exception as error:
        print(json.dumps(dict(passed=receipt,failed=type(error).__name__,lines=[f.lineno for f in __import__("traceback").extract_tb(error.__traceback__)])),flush=True)
        sys.exit(1)
    print(json.dumps(dict(revision=sys.argv[1],passed=receipt,complete=True)))
