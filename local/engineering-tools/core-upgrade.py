"""Local baseline → candidate → baseline rehearsal on newly created clusters only."""
import base64
import hashlib
import importlib.util
import json
import os
from pathlib import Path
import secrets
import shutil
import socket
import subprocess
import tempfile
import time
import urllib.request

TOOLS=Path(__file__).resolve().parent
spec=importlib.util.spec_from_file_location('stages',TOOLS/'qualify-stages.py')
stages=importlib.util.module_from_spec(spec)
spec.loader.exec_module(stages)
BASE='1339630f05629d5cc7144b2f3f96e7d51ac114aa'


def rehearse_switch(work, stage, env, profile, scalar, local):
    """Test the real release pointer and both API binaries after migration replay."""
    spec=importlib.util.spec_from_file_location('gate',stages.ROOT/'ci/qualification.py')
    gate=importlib.util.module_from_spec(spec)
    spec.loader.exec_module(gate)
    root=work/('switch-'+stage)
    root.mkdir(mode=0o700)
    # Use content-derived release IDs in this disposable rehearsal only.
    pins={}
    for label in ('compatibility-probe','candidate'):
        src=work/label
        digest=hashlib.sha256(src.read_bytes()).hexdigest()
        key=digest[:40]
        (root/key).mkdir()
        shutil.copy2(src,root/key/'api')
        pins[key]=digest
    prior,target=pins
    current=root/'current'
    current.symlink_to(prior)
    observed=[]
    def boot(version):
        binary=current/'api'
        if os.readlink(current)!=version or hashlib.sha256(binary.read_bytes()).hexdigest()!=pins[version]:
            raise RuntimeError('release pointer or bytes changed')
        args=['sandbox-exec','-f',profile,binary]
        observed.append(version)
        if version==target and len(observed)==1:
            # Force a real bind failure without taking down any existing listener.
            with socket.socket() as reserved:
                reserved.bind(('127.0.0.1',0))
                reserved.listen()
                failed=subprocess.run(args,cwd=work,env=dict(env,PORT=str(reserved.getsockname()[1])),
                                      capture_output=True,timeout=45)
                if failed.returncode!=1 or b'address already in use' not in (failed.stdout+failed.stderr).lower():
                    raise RuntimeError('candidate did not reject occupied listener')
                return False
        proc=subprocess.Popen(args,cwd=work,env=env,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
        try:
            url='http://127.0.0.1:'+env['PORT']
            for _ in range(150):
                if proc.poll() is not None:
                    return False
                try:
                    with local.open(url+'/ready',timeout=1) as ready, local.open(url+'/health',timeout=1) as health:
                        if ready.status==health.status==200:
                            return (proc.poll() is None and scalar('SELECT count(*) FROM schema_migrations')==b'113'
                                    and scalar("SELECT count(*) FROM admins WHERE username='prior'")==b'1')
                except OSError:
                    time.sleep(.1)
            return False
        finally:
            stages.stop_api(proc)
    if gate.switch(root,target,boot) or observed!=[target,prior] or os.readlink(current)!=prior:
        raise RuntimeError('failed switch did not restore previous API')
    if not gate.switch(root,target,boot) or observed!=[target,prior,target] or os.readlink(current)!=target:
        raise RuntimeError('retry did not commit candidate')
    print(stage,'bind failure, pointer rollback to read-only probe, probe health, candidate retry and ledger preservation passed',flush=True)


def qualify():
    local=urllib.request.build_opener(urllib.request.ProxyHandler({}))
    root=stages.ROOT
    with tempfile.TemporaryDirectory(prefix='upgrade-',dir=root/'.run') as tmp:
        work=Path(tmp)
        clean=stages.fixture_environment(work)
        def run(*args,cwd=work,data=None):
            proc=subprocess.run(args,cwd=cwd,env=clean,input=data,capture_output=True,timeout=180)
            if proc.returncode:
                raise RuntimeError(f'{args[0]} failed')
            return proc.stdout
        prior=work/'prior'
        prior.mkdir()
        run('git','archive','--output',str(work/'source.tar'),BASE,'backend',cwd=root)
        run('tar','xf',str(work/'source.tar'),cwd=prior)
        for label,src in [('baseline',prior),('candidate',root)]:
            run('go','build','-o',str(work/label),'./cmd/api',cwd=src/'backend')
            print(label,hashlib.sha256((work/label).read_bytes()).hexdigest(),flush=True)
        # The untouched baseline remains a negative control. This second
        # temporary build changes only its DDL entry point, modelling the
        # minimum read-only compatibility backport. Never package this probe.
        runner=prior/'backend/internal/migrations/runner.go'
        text=runner.read_text()
        begin=text.index('func (r *Runner) Run(')
        end=text.index('// ensureTable',begin)
        inventory="""SELECT encode(sha256(convert_to(string_agg(name||':'||source_sha256,',' ORDER BY id),'UTF8')),'hex') FROM public.schema_migrations"""
        guard="""func (r *Runner) Run(ctx context.Context, migrations []Migration) error {
            var actual string
            if err:=r.db.QueryRowContext(ctx,`""" + inventory + """`).Scan(&actual);err!=nil||len(actual)!=64||actual!=os.Getenv("FIXTURE_UPGRADED_INVENTORY"){
                return fmt.Errorf("unapproved fixture schema")
            }
            for _,m:=range migrations{
                if ok,err:=r.isApplied(ctx,m.Name);err!=nil||!ok{return fmt.Errorf("missing schema")}
            }
            return nil
        }

        """
        runner.write_text((text[:begin]+guard+text[end:]).replace('"log/slog"','"os"'))
        run('go','build','-o',str(work/'compatibility-probe'),'./cmd/api',cwd=prior/'backend')
        print('disposable compatibility probe only',hashlib.sha256((work/'compatibility-probe').read_bytes()).hexdigest(),flush=True)
        run('go','build','-o',str(work/'migrate'),'./cmd/migrate',cwd=root/'backend')
        rev=run('git','rev-parse','HEAD',cwd=root).decode().strip()
        profile=work/'local.sb'
        profile.write_text('(version 1) (allow default) (deny network*) (allow network-inbound (local ip "localhost:*")) (allow network-outbound (remote ip "localhost:*"))')
        for stage in ('development','staging'):
            pg=work/stage
            dbport=str(stages.port())
            ddl_pw,api_pw=secrets.token_hex(32),secrets.token_hex(32)
            with tempfile.NamedTemporaryFile(dir=work) as private:
                private.write((ddl_pw+'\n').encode())
                private.flush()
                run('initdb','-D',pg,'--no-locale','-E','UTF8','--auth-local=trust','--auth-host=scram-sha-256',
                    '--pwfile='+private.name,'-U','postgres')
            run('pg_ctl','-D',pg,'-o',f'-k {work} -h 127.0.0.1 -p {dbport} -c log_min_error_statement=panic -c log_statement=none','-l',work/'db.log','start')
            try:
                run('createdb','-h',work,'-p',dbport,'upgrade')
                def scalar(sql):
                    return run('psql','-XAt','-h',work,'-p',dbport,'-d','upgrade','-v','ON_ERROR_STOP=1','-c',sql).strip()
                port=str(stages.port())
                env=dict(clean,APP_ENV=stage,BIND_ADDRESS='127.0.0.1',PORT=port,DATABASE_EXPECTED_HOST='127.0.0.1',
                         DATABASE_URL=f'postgres://postgres:{ddl_pw}@127.0.0.1:{dbport}/upgrade?sslmode=disable',
                         SUPERSO_BACKGROUND_WORKERS='none',JWT_SECRET=secrets.token_hex(32),
                         API_KEY_ENCRYPTION_KEY=base64.b64encode(secrets.token_bytes(32)).decode())
                ddl_url=env['DATABASE_URL']
                runtime='superso_dev_local' if stage=='development' else 'superso_stage_local'
                migrate_env={k:v for k,v in clean.items() if not k.startswith('PG')}
                migrate_env['MIGRATION_DATABASE_URL']=ddl_url
                for step,label in enumerate(['baseline','candidate','candidate','baseline']):
                    start=time.monotonic()
                    args=['sandbox-exec','-f',profile,work/label]
                    probe=subprocess.run(args+['--preflight'],env=env,cwd=work,capture_output=True,timeout=40)
                    if probe.returncode:
                        raise RuntimeError(f'{stage} {step} preflight failed')
                    report=json.loads(probe.stdout)
                    pending=report['pending_names']
                    if step==1 and pending!=['media_032','media_033','media_034','storage_002_resumable','storage_003_upload_intents','ai_002_chat_admissions']:
                        raise RuntimeError('unexpected baseline delta')
                    if step>1 and pending:
                        raise RuntimeError('replay has pending migrations')
                    if label=='candidate':
                        migrate_args=['sandbox-exec','-f',profile,work/'migrate','-stage',stage,
                                      '-fixture-root',pg,'-revision',rev]
                        if step==1:
                            invalid=secrets.token_hex(32)
                            refused=subprocess.run(migrate_args+['-plan'],cwd=work,env=dict(migrate_env,
                                MIGRATION_DATABASE_URL=ddl_url.replace(ddl_pw,invalid)),capture_output=True,timeout=20)
                            if (refused.returncode!=1 or refused.stdout or
                                    refused.stderr.strip()!=b'migration target, history or approval rejected'):
                                raise RuntimeError('invalid authentication was not safely refused')
                            print(stage,'SCRAM authentication refusal emitted only the generic diagnostic',flush=True)
                        migration=subprocess.run(migrate_args,cwd=work,env=migrate_env,
                                                 capture_output=True,timeout=120)
                        if migration.returncode:
                            raise RuntimeError(f'{stage} dedicated migration refused')
                        record=json.loads(migration.stdout)
                        if record['legacy']!=(step==1) or record['pending']!=pending:
                            raise RuntimeError('preflight and approved migration plans differ')
                        if step==1:
                            run('psql','-Xq','-h',work,'-p',dbport,'-d','upgrade','-v','ON_ERROR_STOP=1',
                                data=f"ALTER ROLE {runtime} PASSWORD '{api_pw}';".encode())
                        env['DATABASE_URL']=ddl_url.replace(f'://postgres:{ddl_pw}@',f'://{runtime}:{api_pw}@')
                    if step==3:
                        rejected=subprocess.run(args,env=env,cwd=work,capture_output=True,timeout=30)
                        evidence=(rejected.stdout+rejected.stderr).lower()
                        if rejected.returncode!=1 or b'migration failed' not in evidence or b'permission denied' not in evidence:
                            raise RuntimeError('unexpected baseline restricted-role response')
                        print(stage,'unmodified baseline DDL rejected, rollback requires an approved compatible release',flush=True)
                        label='compatibility-probe'
                        env['FIXTURE_UPGRADED_INVENTORY']=scalar(inventory).decode()
                        args=['sandbox-exec','-f',profile,work/label]
                    process=subprocess.Popen(args,env=env,cwd=work,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
                    try:
                        for _ in range(150):
                            if process.poll() is not None:
                                raise RuntimeError('fixture stopped')
                            try:
                                with local.open(f'http://127.0.0.1:{port}/ready',timeout=1) as response:
                                    if response.status==200:
                                        break
                            except OSError:
                                time.sleep(.1)
                        else:
                            raise RuntimeError('readiness timeout')
                        if step==0:
                            scalar("INSERT INTO admins(username,email,password_hash,full_name,role) VALUES('prior','prior@example.invalid','fixture','Previous Owner','developer')")
                        if scalar("SELECT count(*) FROM admins WHERE username='prior'")!=b'1':
                            raise RuntimeError('prior row lost')
                        count=int(scalar('SELECT count(*) FROM schema_migrations'))
                        if count!=(107 if step==0 else 113):
                            raise RuntimeError('unexpected ledger size')
                        print(stage,step,label,'ready',count,'ledger entries',len(pending),'pending before startup',round(time.monotonic()-start,2),'seconds',flush=True)
                    finally:
                        stages.stop_api(process)
                rehearse_switch(work,stage,env,profile,scalar,local)
            finally:
                run('pg_ctl','-D',pg,'-m','fast','stop')


if __name__=='__main__':
    qualify()
