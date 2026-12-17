#!/usr/bin/env python3
"""Disposable local Development/Staging API qualification; never loads stage envs."""
import argparse, select, uuid, base64, hashlib, json, os, pathlib, re, resource, secrets, shutil, signal, socket, subprocess, tempfile, time, types, urllib.request, urllib.error
ROOT = pathlib.Path(__file__).resolve().parents[2]
if ROOT not in (pathlib.Path('/Users/abdullahi/Desktop') / 'superso_live', pathlib.Path('/Users/abdullahi/Desktop') / 'superso_final_core', pathlib.Path('/Users/abdullahi/Desktop') / 'superso_final_integration'):
    raise RuntimeError('isolated qualification requires an authorized checkout')
FIXTURES = ROOT / '.run' / 'ops-readiness' / 'stages'
BROWSER_CONTROLLER = ROOT / '.run/browser-readiness/dashboard-fixture-controller'
BROWSER_FREEZE_SHA = 'b35092490ea1c461d836d853b447a36d48a12cbd136d08c76cacfafb3c41ffb9'
BROWSER_ADAPTER_SHA = '3b964c762579da0f3fc4b9bcca94fe7b26a4c9183fffd621f46d876e746b4469'
BROWSER_SCOPE2_CONTROLLER = ROOT / '.run/browser-readiness/dashboard-index-policy-controller'
BROWSER_SCOPE2_FREEZE_SHA = 'd36f03d24eede725635ec3b7ab8e8147fae4e7d76d105a33d931fca3b363a864'
BROWSER_SCOPE2_ADAPTER_SHA = '420c036f85c792aaa591b2c1c3545ca1f6f20175f04a8ffa96f2385d36c8f9af'
BROWSER_LSOF = pathlib.Path('/usr/sbin/lsof')
BROWSER_LSOF_SHA = '1c7ea75ae284bfb569f693ce50ad25c04a780dfe5ae80ae93a5d2ed285c6b456'

def browser_pinned_bytes(path, expected, cap):
    path = pathlib.Path(path)
    if any(p.is_symlink() for p in (path, *path.parents)):
        raise RuntimeError('browser source symlink refused')
    before = path.stat()
    if not path.is_file() or before.st_size > cap:
        raise RuntimeError('browser source bounds invalid')
    fd = os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_CLOEXEC)
    with os.fdopen(fd, 'rb') as stream:
        opened = os.fstat(stream.fileno())
        raw = stream.read(cap + 1)
        after = os.fstat(stream.fileno())
    fields = lambda s: (s.st_dev,s.st_ino,s.st_size,s.st_mtime_ns,s.st_ctime_ns)
    if fields(before) != fields(opened) or fields(opened) != fields(after) or len(raw) != before.st_size or hashlib.sha256(raw).hexdigest() != expected:
        raise RuntimeError('browser frozen source changed')
    return raw

def load_browser_controller(scope2=False):
    # Runtime root-go is a separate, exact-freeze stage authorization. It cannot
    # select another module or change this canonical source identity.
    directory = BROWSER_SCOPE2_CONTROLLER if scope2 else BROWSER_CONTROLLER
    freeze_sha = BROWSER_SCOPE2_FREEZE_SHA if scope2 else BROWSER_FREEZE_SHA
    adapter_sha = BROWSER_SCOPE2_ADAPTER_SHA if scope2 else BROWSER_ADAPTER_SHA
    browser_pinned_bytes(directory/'source-freeze.json', freeze_sha, 1048576)
    raw = browser_pinned_bytes(directory/'adapter.py', adapter_sha, 65536)
    browser_pinned_bytes(BROWSER_LSOF, BROWSER_LSOF_SHA, 1048576)
    module = types.ModuleType('qualified_private_dashboard_controller')
    module.__file__ = str(directory/'adapter.py')
    exec(compile(raw, module.__file__, 'exec'), module.__dict__)
    _, pin = module.verify_freeze()
    if pin != freeze_sha:
        raise RuntimeError('browser controller freeze mismatch')
    return module

def browser_metadata_query(args, deadline):
    # ps/lsof observe one actual Popen PID. Do not inherit owner configuration.
    env={'PATH':'/usr/bin:/bin','HOME':str(BROWSER_CONTROLLER),'TMPDIR':str(BROWSER_CONTROLLER),'LANG':'C','LC_ALL':'C'}
    child=subprocess.Popen(args,stdin=subprocess.DEVNULL,stdout=subprocess.PIPE,stderr=subprocess.DEVNULL,env=env,close_fds=True)
    raw=bytearray()
    try:
        while True:
            remaining=min(.25,deadline-time.monotonic())
            if remaining<=0: raise RuntimeError('browser API metadata deadline')
            ready,_,_=select.select([child.stdout],[],[],remaining)
            if ready:
                part=os.read(child.stdout.fileno(),1024)
                if not part: break
                raw.extend(part)
                if len(raw)>8192: raise RuntimeError('browser API metadata output bound')
        child.wait(timeout=max(.01,min(.25,deadline-time.monotonic())))
        if child.returncode not in (0,1): raise RuntimeError('browser API metadata query failed')
        return bytes(raw)
    finally:
        if child.poll() is None: child.kill()
        child.wait(timeout=1)
        child.stdout.close()

def verify_browser_api_listener(controller, process, api_port):
    if type(api_port) is not int or not 1024 <= api_port <= 65535 or api_port == 5175 or process.poll() is not None:
        raise RuntimeError('browser owned API unavailable')
    browser_pinned_bytes(BROWSER_LSOF, BROWSER_LSOF_SHA, 1048576)
    common = controller.load_common()
    # Fresh in-memory module only; reviewed helper files remain unchanged.
    common.bounded_query = browser_metadata_query
    deadline = time.monotonic() + 2
    before = common.identity(process.pid, deadline)
    if not before or before['pid'] != process.pid or before['ppid'] != os.getpid():
        raise RuntimeError('browser API Popen identity mismatch')
    raw = common.bounded_query([str(BROWSER_LSOF),'-nP','-a','-p',str(process.pid),'-iTCP','-sTCP:LISTEN','-F','n'], deadline)
    common.parse_listener(raw, process.pid, api_port)
    after = common.identity(process.pid, deadline)
    if process.poll() is not None or before != after:
        raise RuntimeError('browser API identity changed during listener proof')
    return True

def browser_revision(value):
    if type(value) is not str or not re.fullmatch(r'[1-9][0-9]{0,18}',value) or int(value) > 9223372036854775807:
        raise RuntimeError('browser rule revision invalid')
    return value

def seed_browser_rules(call, account):
    path = '/api/v1/projects/'+account['project']+'/database/rules'
    current = call(path+'/collection/node_shared','browser inspect fixture rules',token=account['owner_token'])
    if current.get('collection') != 'node_shared':
        raise RuntimeError('browser fixture rule scope mismatch')
    head = browser_revision(current.get('head_revision'))
    rules = {'read':False,'write':False}
    saved = call(path,'browser seed deny draft','PUT',{'collection':'node_shared','rules':rules},account['owner_token'],{'If-Match':'"'+head+'"'})
    saved_head = browser_revision(saved.get('head_revision'))
    draft = browser_revision(saved.get('draft_revision'))
    if saved.get('collection') != 'node_shared' or saved.get('rules') != rules or int(saved_head) != int(head)+1:
        raise RuntimeError('browser seed draft mismatch')
    call(path+'/deploy','browser deploy deny seed','POST',{'collection':'node_shared'},account['owner_token'],{'If-Match':'"'+saved_head+'"'})
    live = call(path+'/collection/node_shared','browser verify deny seed',token=account['owner_token'])
    if live.get('collection') != 'node_shared' or live.get('rules') != rules or live.get('live_rules') != rules or live.get('draft_revision') != draft or live.get('live_revision') != draft or live.get('is_deployed') is not True or browser_revision(live.get('head_revision')) != str(int(saved_head)+1):
        raise RuntimeError('browser simple seed/live mismatch')
    return {'head':live['head_revision'],'draft':draft,'live':draft}

BROWSER_BOUNDARY_PHASES = frozenset(('input','deny-seed','ui','rules-sdk','rules-sdk-result',
    'numeric-seed','auth-event','auth-node','auth-dart','auth-deadline','auth-observation',
    'index-list','index-dashboard','index-management','policy-reset','reset-revision',
    'metadata-hash','post-reset-node','post-reset-dart','native-catalog','result','cleanup'))

class BrowserBoundaryFailure(RuntimeError):
    """Only fixed operation identities may cross the credential-bearing boundary."""
    def __init__(self, phase):
        if type(phase) is not str or phase not in BROWSER_BOUNDARY_PHASES:
            phase = 'input'
        self.phase = phase
        super().__init__('synthetic browser boundary failed at '+phase+'; payload suppressed')

def make_browser_callback(login, shared_doc, account, other, call, runtime, cleanup):
    """One private in-memory continuation, never part of SDK/report dictionaries."""
    state = {'login':login,'doc':shared_doc,'account':account,'other':other,'call':call,'runtime':runtime,'cleanup':cleanup}
    def clear():
        try:
            if state.get('cleanup'): state['cleanup']()
        finally:
            state.get('login',{}).clear()
            state.clear()
    def safe_clear():
        try:clear()
        except BaseException:raise BrowserBoundaryFailure('cleanup') from None
    def run(ui):
        payload = {};phase = 'input'
        try:
            if not state or set(state['login']) != {'generatedEmail','currentPassword','projectId','collectionPath'} or state['login']['projectId'] != state['account']['project'] or state['login']['collectionPath'] != 'node_shared' or type(state['doc']) is not str or not re.fullmatch(r'[A-Za-z0-9_-]{1,128}',state['doc']):
                raise RuntimeError('browser private continuation invalid')
            phase = 'deny-seed'
            seeded = seed_browser_rules(state['call'],state['account'])
            payload = dict(state['login'])
            phase = 'ui'
            public = ui(payload)
            payload.clear()
            phase = 'rules-sdk'
            probe = state['runtime'](state['account'],state['other'],state['doc'],'browser_rules')
            phase = 'rules-sdk-result'
            expected = {'event':'runtime_done','browser_rules':{'authenticated_get':True,'update403':True,'guest_get403':True,'document_unchanged':True}}
            if probe != expected or any(type(value) is not bool for value in probe.get('browser_rules',{}).values()):
                raise RuntimeError('browser SDK rules probe failed')
            return public, {'scope':'official JS SDK separate synthetic runtime probe','checks':list(expected['browser_rules']),'passed':4,'seed_revisions':seeded}
        except BaseException as error:
            raise BrowserBoundaryFailure(error.phase if isinstance(error,BrowserBoundaryFailure) else phase) from None
        finally:
            payload.clear()
            safe_clear()
    return run, safe_clear

def browser_scope2_uuid(value):
    if type(value) is not str or not re.fullmatch(r'[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}',value):
        raise RuntimeError('scope2 resource identity invalid')
    return value

def browser_scope2_hash(value):
    return hashlib.sha256(json.dumps(value,sort_keys=True,separators=(',',':')).encode()).hexdigest()

def capture_browser_policy_default(call, account):
    rows=call('/api/v1/projects/'+browser_scope2_uuid(account['project'])+'/security/policies','scope2 capture preinitial default',token=account['owner_token'])
    selected=[x for x in rows if type(x) is dict and x.get('name')=='users.read'] if type(rows) is list else []
    if len(selected)!=1 or selected[0].get('is_default') is not True or type(selected[0].get('version')) is not int or selected[0]['version']!=0 or selected[0].get('expression') is not False:
        # Observe the actual preinitial value; never infer a hidden default from
        # the later role override. This fixture's qualified default is deny.
        raise RuntimeError('scope2 preinitial default fixture changed')
    return {'name':'users.read','expression':False,'version':0}

def inspect_browser_scope2(call, account, baseline):
    phase='index-list'
    try:
        project=browser_scope2_uuid(account['project']);prefix='/api/v1/projects/'+project
        name='qa_ui_n_'+project.replace('-','')[:12]
        rows=call(prefix+'/database/indexes','scope2 observe index list',token=account['owner_token'])
        selected=[x for x in rows if type(x) is dict and x.get('name')==name] if type(rows) is list else []
        if len(selected)!=1: raise RuntimeError('scope2 named index missing or ambiguous')
        phase='index-dashboard'
        value=call(prefix+'/database/indexes/'+browser_scope2_uuid(selected[0].get('id')),'scope2 verify index status',token=account['owner_token'])
        fields=[{'field':'n','type':'number','order':'asc'}]
        if type(value) is not dict or value.get('id')!=selected[0]['id'] or value.get('name')!=name or value.get('collection')!='node_shared' or value.get('index_type')!='single_field' or value.get('fields')!=fields or any(value.get(k)!=v for k,v in {'state':'ready','status':'ready','implementation_state':'managed'}.items()) or value.get('physical_verified') is not True or value.get('constraint_enforced') is not False:
            raise RuntimeError('scope2 physical index metadata invalid')
        revision=browser_revision(value.get('revision'));generation=browser_revision(value.get('generation'))
        phase='index-management'
        managed=call('/v1/management/projects/'+project+'/database/indexes/'+value['id'],'scope2 observe management index',token=account['grant'])
        fingerprint=managed.get('definition_fingerprint') if type(managed) is dict else None
        if type(fingerprint) is not str or not re.fullmatch('[0-9a-f]{64}',fingerprint): raise RuntimeError('scope2 index fingerprint invalid')
        expected={'id':value['id'],'collection_id':browser_scope2_uuid(account['shared_collection_id']),'name':name,'index_type':'single_field','fields':fields,'revision':revision,'generation':generation,'definition_fingerprint':fingerprint,'state':'ready','status':'ready','implementation_state':'managed','physical_verified':True,'constraint_enforced':False}
        if type(managed) is not dict or any(managed.get(k)!=v for k,v in expected.items()) or managed.get('physical_verified') is not True or managed.get('constraint_enforced') is not False:
            raise RuntimeError('scope2 management/dashboard index binding invalid')
        phase='policy-reset'
        policies=call(prefix+'/security/policies','scope2 observe reset default',token=account['owner_token'])
        policy=[x for x in policies if type(x) is dict and x.get('name')=='users.read'] if type(policies) is list else []
        if baseline!={'name':'users.read','expression':False,'version':0} or len(policy)!=1 or policy[0].get('is_default') is not True or policy[0].get('expression')!=baseline['expression'] or type(policy[0].get('version')) is not int or not 3<=policy[0]['version']<=2147483647:
            raise RuntimeError('scope2 reset differs from captured preinitial default')
        return expected, {'name':'users.read','expression':baseline['expression'],'effective_default':baseline['expression'],'explicit':False,'revision':str(policy[0]['version'])}
    except BaseException:
        raise BrowserBoundaryFailure(phase) from None

SCOPE2_CATALOG_SQL = r"""BEGIN READ ONLY;
SET LOCAL statement_timeout='5s';
SELECT json_build_object('project',x.project_id::text,'id',x.id::text,
 'revision',x.revision::text,'generation',x.generation::text,
 'definition_fingerprint',x.definition_fingerprint,
 'name',x.name,'collection',x.collection,'index_type',x.index_type,'fields',x.fields,
 'state',x.state,'status',x.status,'implementation_state',x.implementation_state,
 'physical_verified',x.physical_verified,'constraint_enforced',x.constraint_enforced,
 'artifact_count',jsonb_array_length(x.physical_names),
 'distinct_artifacts',(SELECT count(DISTINCT p.name) FROM jsonb_array_elements_text(x.physical_names) AS p(name)),
 'catalog_verified',NOT EXISTS(SELECT 1 FROM jsonb_array_elements_text(x.physical_names) AS p(name)
   WHERE NOT EXISTS(SELECT 1 FROM pg_index i JOIN pg_class c ON c.oid=i.indexrelid
     JOIN pg_namespace ns ON ns.oid=c.relnamespace
     WHERE i.indrelid='db_documents'::regclass AND ns.nspname=current_schema()
       AND c.relname=p.name AND i.indisvalid AND i.indisready)))
FROM db_indexes x WHERE x.project_id=:'project_id'::uuid AND x.id=:'index_id'::uuid;
COMMIT;
"""

def browser_scope2_catalog(cmd, dbport, database, project, expected):
    project=browser_scope2_uuid(project);index=browser_scope2_uuid(expected.get('id'))
    if type(dbport) is not int or not 1024<=dbport<=65535 or not re.fullmatch(r'ops_(development|staging)',database):
        raise RuntimeError('scope2 owned catalog transport invalid')
    result=cmd(['psql','-h','127.0.0.1','-p',str(dbport),'-d',database,'-X','-qAt','-v','ON_ERROR_STOP=1','-v','project_id='+project,'-v','index_id='+index],input=SCOPE2_CATALOG_SQL.encode(),label='scope2 owned native catalog')
    if len(result.stdout)>8192: raise RuntimeError('scope2 catalog output bound')
    try: value=json.loads(result.stdout)
    except (ValueError,UnicodeError): raise RuntimeError('scope2 catalog protocol invalid') from None
    comparison={k:expected[k] for k in ('id','revision','generation','definition_fingerprint','name','index_type','fields','state','status','implementation_state','physical_verified','constraint_enforced')}
    if type(value) is not dict or value.get('project')!=project or value.get('collection')!='node_shared' or any(value.get(k)!=v for k,v in comparison.items()) or value.get('physical_verified') is not True or value.get('constraint_enforced') is not False or type(value.get('artifact_count')) is not int or not 1<=value['artifact_count']<=16 or type(value.get('distinct_artifacts')) is not int or value['distinct_artifacts']!=value['artifact_count'] or value.get('catalog_verified') is not True:
        raise RuntimeError('scope2 exact native catalog mismatch')
    return {'catalog_verified':True,'artifact_count':value['artifact_count'],'generation':expected['generation'],'revision':expected['revision'],'definition_fingerprint':expected['definition_fingerprint']}

SCOPE2_SDK_CHECKS = ['index-list','index-get','index-status','policy-reset-default','numeric-query','document-stable','reset-owner403','reset-other403','guest-auth-denied']
SCOPE2_AUTH_CHECKS = ['policy-auth-expression','policy-explicit','policy-revision','authenticated-owner-allow','authenticated-other-allow','guest-auth-denied']

def browser_policy_auth_event(value):
    if type(value) is not dict or set(value)!={'phase','sequence','policy','version'} or value['phase']!='policy-auth-saved' or type(value['sequence']) is not int or value['sequence']!=1 or value['policy']!='users.read' or type(value['version']) is not int or not 1<=value['version']<=2147483647:
        raise RuntimeError('scope2 policy phase event invalid')
    return value['version']

def finish_browser_phase_child(child, deadline, natural=False):
    # Fresh start_new_session handle, default SIGCHLD and exclusive reaping.
    # A valid closed frame may use a bounded natural wait first. Failed paths
    # sweep only a proven-unreaped leader before wait; never signal after reap.
    def present():
        try:os.killpg(child.pid,0);return True
        except ProcessLookupError:return False
    if type(child.pid) is not int or child.pid<=1:raise RuntimeError('scope2 phase Popen identity invalid')
    failed=False;joined=False;absent=False;unreaped=child.returncode is None
    try:
        if natural and unreaped:
            # Split the existing .5s reserve: <=.15s natural direct wait,
            # leaving >=.35s for a failed-path reserved-leader cleanup.
            wait_budget=min(.15,max(0,deadline-time.monotonic()-.35))
            if wait_budget<=0:failed=True
            else:
                try:
                    code=child.wait(timeout=wait_budget)
                    joined=type(code) is int and type(child.returncode) is int and child.returncode==code
                    failed=not joined or code!=0
                    unreaped=False
                except subprocess.TimeoutExpired:
                    # A timeout is never accepted, even if cleanup later works.
                    failed=True;unreaped=child.returncode is None
                except BaseException:
                    # Uncertain wait/reap state grants no signaling authority.
                    failed=True;unreaped=False
        if not unreaped:
            # Defensive observation-only branch if another caller reaped it.
            joined=joined or type(child.returncode) is int and child.returncode==0
            try:absent=not present()
            except BaseException:failed=True
        else:
            for sig in (signal.SIGTERM,signal.SIGKILL):
                try:os.killpg(child.pid,sig)
                except ProcessLookupError:pass
                except BaseException:failed=True
                if sig==signal.SIGTERM:
                    remaining=min(.05,max(0,deadline-time.monotonic()-.25))
                    if remaining:time.sleep(remaining)
            try:child.wait(timeout=max(.01,min(.2,deadline-time.monotonic())));joined=True
            except BaseException:failed=True
            try:
                while present() and time.monotonic()<deadline:time.sleep(.01)
                absent=not present()
            except BaseException:failed=True
    finally:
        for stream in (child.stdin,child.stdout):
            try:
                if stream:stream.close()
            except BaseException:failed=True
    if failed or not joined or not absent:raise RuntimeError('scope2 phase owned cleanup failed')
    return True

def read_browser_phase_frame(child, deadline):
    # No poll/wait/communicate here: the owner must keep its leader unreaped.
    raw=bytearray();eof=False
    while time.monotonic()<deadline:
        ready,_,_=select.select([child.stdout],[],[],min(.1,max(0,deadline-time.monotonic())))
        if not ready:continue
        part=os.read(child.stdout.fileno(),1024)
        if not part:eof=True;break
        raw.extend(part)
        if len(raw)>4096:raise RuntimeError('scope2 phase SDK frame bound')
    if not eof or not raw.endswith(b'\n') or raw.count(b'\n')!=1:raise RuntimeError('scope2 phase SDK frame incomplete')
    def unique(pairs):
        value={}
        for key,item in pairs:
            if key in value:raise RuntimeError('scope2 phase SDK duplicate field')
            value[key]=item
        return value
    try:value=json.loads(raw,object_pairs_hook=unique)
    except (ValueError,UnicodeError):raise RuntimeError('scope2 phase SDK frame invalid') from None
    if type(value) is not dict or set(value)!={'event','version','checks'} or value['event']!='scope2_auth_done' or type(value['version']) is not int or not 1<=value['version']<=2147483647 or value['checks']!=SCOPE2_AUTH_CHECKS:raise RuntimeError('scope2 phase SDK frame schema invalid')
    return value

def make_browser_scope2_callback(login, shared_doc, account, other, call, runtime, cleanup, baseline, observe):
    first,first_clear=make_browser_callback(login,shared_doc,account,other,call,runtime,cleanup)
    state={'baseline':baseline,'observe':observe,'runtime':runtime,'account':account,'other':other,'call':call,'doc':shared_doc,'cleanup':cleanup,'phase_started':False,'auth_save':None}
    def clear():
        try:
            try: first_clear()
            finally:
                try:
                    if state.get('cleanup'):state['cleanup']()
                finally:
                    state.get('baseline',{}).clear();state.clear()
        except BaseException:
            raise BrowserBoundaryFailure('cleanup') from None
    def run(ui,catalog):
        phase='input'
        try:
            if not state or not callable(catalog):raise RuntimeError('scope2 private continuation invalid')
            phase='numeric-seed'
            numeric=state['runtime'](state['account'],state['other'],state['doc'],'browser_numeric_seed')
            if numeric!={'event':'runtime_done','numeric_seed':True,'document_stable':True} or any(type(numeric[k]) is not bool for k in ('numeric_seed','document_stable')):
                raise RuntimeError('scope2 numeric seed failed')
            def auth_saved_impl(event):
                nonlocal phase
                phase='auth-event'
                if not state:raise RuntimeError('scope2 policy phase repeated')
                if state['phase_started']:
                    state['auth_save']=None
                    raise RuntimeError('scope2 policy phase repeated')
                state['phase_started']=True
                version=browser_policy_auth_event(event);deadline=time.monotonic()+10;rows=[]
                for language in ('node','dart'):
                    phase='auth-node' if language=='node' else 'auth-dart'
                    timeout=min(5,deadline-time.monotonic())
                    if timeout<=0:raise RuntimeError('scope2 policy phase deadline')
                    proof=state['observe'](language,state['account'],state['doc'],None,None,None,phase_version=version,timeout=timeout)
                    if proof!={'event':'scope2_auth_done','version':version,'checks':SCOPE2_AUTH_CHECKS} or type(proof.get('version')) is not int:
                        raise RuntimeError('scope2 policy phase SDK mismatch')
                    rows.append({'language':'JavaScript' if language=='node' else 'Dart','checks':list(SCOPE2_AUTH_CHECKS),'passed':len(SCOPE2_AUTH_CHECKS)})
                phase='auth-deadline'
                if time.monotonic()>deadline:raise RuntimeError('scope2 policy phase deadline')
                state['auth_save']={'version':version,'sdk':rows}
                return {'phase':'policy-auth-saved','sequence':1,'status':'pass'}
            def auth_saved(event):
                try:return auth_saved_impl(event)
                except BaseException:
                    raise BrowserBoundaryFailure(phase) from None
            phase='ui'
            public,rules=first(lambda payload:ui(payload,auth_saved))
            phase='auth-observation'
            if state['auth_save'] is None:raise RuntimeError('scope2 policy phase observation missing')
            phase='index-list'
            index,policy=inspect_browser_scope2(state['call'],state['account'],state['baseline'])
            phase='reset-revision'
            if policy['revision']!=str(state['auth_save']['version']+1):raise RuntimeError('scope2 reset revision not bound to auth phase')
            phase='metadata-hash'
            metadata_hash=browser_scope2_hash({'index':index,'policy':policy})
            proofs=[]
            for language in ('node','dart'):
                phase='post-reset-node' if language=='node' else 'post-reset-dart'
                proof=state['observe'](language,state['account'],state['doc'],index,policy,metadata_hash)
                if proof!={'event':'scope2_done','checks':SCOPE2_SDK_CHECKS,'matched_metadata_sha256':metadata_hash}:
                    raise RuntimeError('scope2 official SDK metadata/runtime mismatch')
                proofs.append({'language':'JavaScript' if language=='node' else 'Dart','checks':list(SCOPE2_SDK_CHECKS),'passed':len(SCOPE2_SDK_CHECKS),'matched_metadata_sha256':metadata_hash})
            phase='native-catalog'
            native=catalog(state['account']['project'],index)
            phase='result'
            return public,{'scopeVersion':2,'rules':rules,'numeric_seed':True,'auth_save_sdk':state['auth_save'],'post_reset_sdk':proofs,'native_catalog':native,'default_baseline_sha256':browser_scope2_hash(state['baseline']),'acceptance_complete':True,'open_requirements':[]}
        except BaseException as error:
            raise BrowserBoundaryFailure(error.phase if isinstance(error,BrowserBoundaryFailure) else phase) from None
        finally:
            try:clear()
            except BaseException:raise BrowserBoundaryFailure('cleanup') from None
    return run,clear

def fixture_environment(work):
    # HOME remains available to Go's existing cache. PostgreSQL configuration
    # discovery is independently pinned to absent paths in this private fixture.
    work = pathlib.Path(work)
    pg_paths = {'PGPASSFILE': work / 'absent-pgpass',
                'PGSERVICEFILE': work / 'absent-pgservice.conf',
                'PGSYSCONFDIR': work / 'absent-pg-system-config'}
    if any(path.is_symlink() or path.exists() for path in pg_paths.values()):
        raise RuntimeError('private PostgreSQL configuration paths must be absent')
    clean = {key: os.environ[key] for key in ('PATH', 'HOME', 'TMPDIR') if key in os.environ}
    clean.update({'LC_ALL': 'C', 'PGUSER': 'postgres', 'GOPROXY': 'off',
                  'GOFLAGS': '-mod=readonly', 'GOTOOLCHAIN': 'auto'})
    clean.update({key: str(path) for key, path in pg_paths.items()})
    return clean

def port():
    with socket.socket() as s:
        s.bind(('127.0.0.1', 0)); return s.getsockname()[1]

FUNCTION_REPARSE = {
    "a96c274d694bc9966c154a97cf015f532da59f478c1f2409b2b2166ee5cb3ed4": ("max_concurrency", 4),
    "7e9cb36f6f734152c529f0a6f714b40240192c8817fe542664f8318f0d93a213": ("response_reserved_bytes", 262144),
    "12ad2337f5682ff3a2eea575aa86d3b9f579c466a79163c926adecb743d85b33": ("octet_length(signed_manifest)", 1048576),
}

def canonical_schema(raw):
    # Exact PostgreSQL16 varchar[] reparse normalization from the canonical
    # synthetic rehearsal; do not mask other schema differences.
    text = "\n".join(line for line in raw.decode().splitlines()
                     if not line.startswith(('\\restrict ', '\\unrestrict ')))
    # PostgreSQL 16 expands the leading BETWEEN clause into a nested AND,
    # then flattens just that conjunction on restore. Restrict the equivalence
    # to exact reviewed constraint lines. Preserve every predicate and bound.
    lines = text.split("\n")
    for i, line in enumerate(lines):
        pair = FUNCTION_REPARSE.get(hashlib.sha256(line.encode()).hexdigest())
        if pair:
            column, maximum = pair
            bounds = f"({column} >= 1) AND ({column} <= {maximum})"
            lines[i] = line.replace(f"({bounds}) AND ", f"{bounds} AND ", 1)
    text = "\n".join(lines)
    literal = r"'[a-z_0-9]+'::character varying"
    pattern = r"\(ARRAY\[(" + literal + r"(?:, " + literal + r")*)\]\)::text\[\]"
    return re.sub(pattern, lambda match: "ARRAY[" + ", ".join(
        "(" + value + ")::text" for value in match[1].split(", ")
    ) + "]", text).encode()

def stop_api(proc):
    if proc.poll() is None:
        proc.terminate()
        try: proc.wait(timeout=10)
        except subprocess.TimeoutExpired: proc.kill(); proc.wait(timeout=5)

SDK_APPLICATION_JS = r"""import {Superso} from 'supersosdk';
import {SupersoManagement} from 'supersosdk/management';
import {randomUUID} from 'node:crypto';
import readline from 'node:readline';
import * as example from './management-example.js';
const lines=readline.createInterface({input:process.stdin,terminal:false});const input=lines[Symbol.asyncIterator]();
const next=async()=>{const v=await input.next();if(v.done)throw Error();return JSON.parse(v.value)};
const emit=v=>console.log(JSON.stringify(v));let phase='input';
const check=v=>{if(!v)throw Error()};
async function denied(call, statuses){try{await call()}catch(e){check(statuses.includes(e.status));return}throw Error()}
try{
 const p=await next();
 if(p.mode==='management'){
  const tool=new SupersoManagement({baseUrl:p.base,projectId:p.project,credentialProvider:()=>({projectId:p.project,accessToken:p.grant,expiresAt:p.expires})});
  const execute=async(plan,purpose)=>{emit({event:'plan',purpose,plan_id:plan.id,digest:plan.digest});check((await next()).event==='approved');const approval=await example.readOwnerApproval(tool,plan.id);check(approval);const op=await example.applyConfirmedPlan(tool,plan,approval,randomUUID());const finished=await example.observeOperation(tool,op.id??op.operation_id,120,250);check(finished.state==='succeeded');return finished};
  phase='provision';const original=(await tool.configuration.pull()).data;
  const rule=(scope,read,write,list,create,update,del)=>({scope,rules:{read,write,list,create,update,delete:del},deploy:true});
  /** @type {import('supersosdk/management').Configuration} */
  const desired={...original,collections:[{path:p.private},{path:p.shared},{path:p.roles}],rules:[...(original.rules??[]),rule('ref:'+p.private,'owner','auth',false,'auth','owner','owner'),rule('ref:'+p.shared,'auth','auth','auth','auth','auth','auth'),rule('ref:'+p.roles,false,false,false,false,false,false)],indexes:[{collection_id:'ref:'+p.shared,name:'unique_title',index_type:'unique',fields:[{field:'title',type:'string',order:'asc'}]}],policies:[...(original.policies??[]).filter(x=>x.name!=='users.read'),{name:'users.read',expression:{role:{collection:p.roles,field:'role',in:['app_admin']}}}]};
  await execute(await example.prepareConfiguration(tool,desired),'initial');
  const collection=(await tool.database.collections.list({path:p.shared})).data.items.find(x=>x.path===p.shared);check(collection);
  const index=(await tool.database.indexes.list({collection_id:collection.id})).data.items.find(x=>x.name==='unique_title');check(index);const physical=(await tool.database.indexes.status(index.id)).data;check(physical.physical_verified&&physical.constraint_enforced&&physical.state==='ready');
  const foreign=new SupersoManagement({baseUrl:p.base,projectId:p.other_project,credentialProvider:()=>({projectId:p.other_project,accessToken:p.grant})});await denied(()=>foreign.configuration.discover(),[403]);
  emit({event:'checkpoint',point:'initial'});check((await next()).event==='continue');
  phase='delete';let baseline=(await tool.configuration.pull()).data.baseline.project_revision;const current=(await tool.database.collections.get(collection.id)).data;
  await execute((await tool.configuration.plan({base_revision:baseline,commands:[{method:'DELETE',route:'/database/collections/'+collection.id,expected_revision:current.revision,spec:{mode:'soft_delete',confirmation_name:current.name}}]})).data,'delete');emit({event:'checkpoint',point:'deleted'});check((await next()).event==='continue');
  phase='restore';const tombstone=(await tool.database.collections.get(collection.id)).data;
  baseline=(await tool.configuration.pull()).data.baseline.project_revision;
  try{await tool.configuration.plan({base_revision:baseline,commands:[{method:'POST',route:'/database/collections/'+collection.id+'/restore',expected_revision:tombstone.revision,spec:{tombstone_revision:tombstone.revision}},{method:'POST',route:'/database/indexes',expected_revision:'0',spec:{collection_id:collection.id,name:'forbidden_mixed',index_type:'single_field',fields:[{field:'body',type:'string',order:'asc'}]}}]});throw Error('mixed accepted')}catch(e){check(e.code==='COLLECTION_RESTORE_REQUIRES_SEPARATE_PLAN')}
  await execute(await example.prepareRestore(tool,collection.id,tombstone.revision),'restore');emit({event:'checkpoint',point:'restored_denied'});check((await next()).event==='continue');
  phase='after_restore';const after=(await tool.configuration.pull()).data;
  check((after.rules??[]).filter(x=>[p.shared,'ref:'+p.shared,collection.id].includes(x.scope)).length===1);
  /** @type {import('supersosdk/management').Configuration} */
  const reopened={...after,rules:(after.rules??[]).map(x=>[p.shared,'ref:'+p.shared,collection.id].includes(x.scope)?rule(x.scope,'auth','auth','auth','auth','auth','auth'):x),indexes:[...(after.indexes??[]),{collection_id:collection.id,name:'after_restore_body',index_type:'single_field',fields:[{field:'body',type:'string',order:'asc'}]}]};
  // If export uses another explicit scope form, the observed collection rule is
  // the only binding accepted; never silently leave a different rule modified.
  check(reopened.rules.some(x=>x.deploy===true&&x.rules.read==='auth'));
  await execute(await example.prepareConfiguration(tool,reopened),'after_restore');emit({event:'checkpoint',point:'reopened'});check((await next()).event==='continue');
  phase='audit';const audit=(await example.readFilteredAudit(tool,{from:p.from,to:p.to,actor:p.owner,resource:'/database/indexes',limit:1})).data;check(audit.items.length===1);if(audit.next_cursor){const page=(await tool.audit.list({from:p.from,to:p.to,actor:p.owner,resource:'/database/indexes',limit:1,cursor:audit.next_cursor})).data;check(page.items.length>0)}
  const last=(await tool.configuration.pull()).data;check(last.base_url===original.base_url);check((await tool.configuration.verify(last.baseline.digest)).data.converged);
  emit({event:'done'});
 }else{
  const owner=new Superso({baseUrl:process.env.SUPERSO_BASE_URL,apiKey:process.env.SUPERSO_API_KEY});phase='login';const session=await owner.auth.login({email:p.users[0].email,password:p.users[0].password});check(session.success);check((await owner.auth.me()).success);
  if(p.probe){phase='probe';if(p.probe==='browser_rules'){
    const before=(await owner.database.documents.get(p.shared,p.shared_doc)).data;check(before.data.title==='stable_value'&&before.data.body==='after');
    await denied(()=>owner.database.documents.update(p.shared,p.shared_doc,{body:'forbidden_browser_write'}),[403]);
    const guest=new Superso({baseUrl:process.env.SUPERSO_BASE_URL,apiKey:process.env.SUPERSO_API_KEY});await denied(()=>guest.database.documents.get(p.shared,p.shared_doc),[403]);
    const after=(await owner.database.documents.get(p.shared,p.shared_doc)).data;check(JSON.stringify(after)===JSON.stringify(before));
    emit({event:'runtime_done',browser_rules:{authenticated_get:true,update403:true,guest_get403:true,document_unchanged:true}});
  }else{if(p.probe==='reopened'){check((await owner.database.documents.get(p.shared,p.shared_doc)).data.data.title==='stable_value')}else await denied(()=>owner.database.documents.get(p.shared,p.shared_doc),[403]);emit({event:'runtime_done'});}
  }else{
   const other=new Superso({baseUrl:process.env.SUPERSO_BASE_URL,apiKey:process.env.SUPERSO_API_KEY});await other.auth.login({email:p.users[1].email,password:p.users[1].password});
   phase='documents';const created=await owner.database.documents.create(p.private,{title:'private_value'});const privateId=created.data.doc_id;check((await owner.database.documents.get(p.private,privateId)).data.data.title==='private_value');await denied(()=>other.database.documents.get(p.private,privateId),[403]);await denied(()=>other.database.documents.create(p.roles,{role:'app_admin'},p.users[1].id),[403]);
   const guest=new Superso({baseUrl:process.env.SUPERSO_BASE_URL,apiKey:process.env.SUPERSO_API_KEY});await denied(()=>guest.database.documents.get(p.private,privateId),[403]);
   const shared=(await owner.database.documents.create(p.shared,{title:'stable_value',body:'before'})).data;await owner.database.documents.update(p.shared,shared.doc_id,{body:'after'});check((await owner.database.collection(p.shared).where('title','==','stable_value').get()).success);await denied(()=>other.database.documents.create(p.shared,{title:'stable_value'}),[409]);
   phase='policy';check((await owner.auth.users.list()).success);await denied(()=>other.auth.users.list(),[403]);
   phase='management_denial';for(const bad of [process.env.SUPERSO_API_KEY,session.data.access_token]){const m=new SupersoManagement({baseUrl:process.env.SUPERSO_BASE_URL,projectId:p.project,credentialProvider:()=>({projectId:p.project,accessToken:bad})});await denied(()=>m.configuration.discover(),[401])}
   const foreign=new Superso({baseUrl:process.env.SUPERSO_BASE_URL,apiKey:p.other_key});foreign.setAccessToken(session.data.access_token);await denied(()=>foreign.database.documents.get(p.private,privateId),[401,403,404]);
   emit({event:'runtime_done',shared_doc:shared.doc_id});
  }
  owner.realtime.disconnect();owner.media.disconnectRealtime();owner.storage.disconnectRealtime();
 }
}catch{emit({event:'failed',phase});process.exitCode=1}finally{lines.close()}
"""

SDK_APPLICATION_DART = r"""import 'dart:async';import 'dart:convert';import 'dart:io';import 'dart:math';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';
import 'package:superso_flutter_sdk/superso_management.dart';
import '../lib/management_example.dart' as example;
void check(bool value){if(!value)throw StateError('fixture check failed');}
Future<void> denied(Future<Object?>Function()call,List<int>statuses)async{try{await call();}catch(e){check(statuses.contains((e as dynamic).status));return;}throw StateError('operation was permitted');}
String uuid(){final r=Random.secure();final b=List<int>.generate(16,(_)=>r.nextInt(256));b[6]=(b[6]&15)|64;b[8]=(b[8]&63)|128;final s=b.map((v)=>v.toRadixString(16).padLeft(2,'0')).join();return '${s.substring(0,8)}-${s.substring(8,12)}-${s.substring(12,16)}-${s.substring(16,20)}-${s.substring(20)}';}
Future<void> main()async{
 final lines=StreamIterator<String>(stdin.transform(utf8.decoder).transform(const LineSplitter()));
 Future<Map<String,dynamic>>next()async{check(await lines.moveNext());return jsonDecode(lines.current)as Map<String,dynamic>;}
 void emit(Map<String,Object?>v)=>stdout.writeln(jsonEncode(v));var phase='input';
 try{
 final p=await next();
 if(p['mode']=='management'){
  final tool=SupersoManagement(baseUrl:p['base']as String,projectId:p['project']as String,credentialProvider:()=>ManagementCredential(projectId:p['project']as String,accessToken:p['grant']as String,expiresAt:DateTime.parse(p['expires']as String)));
  Future<ManagementOperation>execute(ManagementPlan plan,String purpose)async{emit({'event':'plan','purpose':purpose,'plan_id':plan.id,'digest':plan.digest});check((await next())['event']=='approved');final approval=await example.readOwnerApproval(tool,plan.id);check(approval!=null);final op=await example.applyConfirmedPlan(tool,plan,approval!,uuid());final end=await example.observeOperation(tool,op.id,maxReads:120,interval:const Duration(milliseconds:250));check(end.state=='succeeded');return end;}
  Map<String,Object?>rule(String scope,Object read,Object write,Object list,Object create,Object update,Object delete)=>{'scope':scope,'rules':{'read':read,'write':write,'list':list,'create':create,'update':update,'delete':delete},'deploy':true};
  phase='provision';final original=(await tool.configuration.pull()).data.toJson();
  final desired=ManagementConfiguration({...original,'collections':[{'path':p['private']},{'path':p['shared']},{'path':p['roles']}],'rules':[...?original['rules']as List?,rule('ref:${p['private']}','owner','auth',false,'auth','owner','owner'),rule('ref:${p['shared']}','auth','auth','auth','auth','auth','auth'),rule('ref:${p['roles']}',false,false,false,false,false,false)],'indexes':[{'collection_id':'ref:${p['shared']}','name':'unique_title','index_type':'unique','fields':[{'field':'title','type':'string','order':'asc'}]}],'policies':[...(original['policies']as List? ?? []).where((dynamic x)=>x['name']!='users.read'),{'name':'users.read','expression':{'role':{'collection':p['roles'],'field':'role','in':['app_admin']}}}]});
  await execute(await example.prepareConfiguration(tool,desired),'initial');
  final collections=(await tool.database.collections.list(path:p['shared']as String)).data.items;final collection=collections.firstWhere((c)=>c.path==p['shared']);final indexes=(await tool.database.indexes.list(collectionId:collection.id)).data.items;final index=indexes.firstWhere((x)=>x.fields['name']=='unique_title');final physical=(await tool.database.indexes.status(index.id)).data;check(physical.physicalVerified&&physical.constraintEnforced&&physical.state=='ready');
  final foreign=SupersoManagement(baseUrl:p['base']as String,projectId:p['other_project']as String,credentialProvider:()=>ManagementCredential(projectId:p['other_project']as String,accessToken:p['grant']as String));await denied(()=>foreign.configuration.discover(),[403]);
  emit({'event':'checkpoint','point':'initial'});check((await next())['event']=='continue');
  phase='delete';var pulled=(await tool.configuration.pull()).data.toJson();final current=(await tool.database.collections.get(collection.id)).data;
  await execute((await tool.configuration.plan(baseRevision:(pulled['baseline']as Map)['project_revision']as String,commands:[ManagementCommandRequest(method:ManagementCommandMethod.delete,route:'/database/collections/${collection.id}',expectedRevision:current.revision,spec:{'mode':'soft_delete','confirmation_name':current.string('name')})])).data,'delete');emit({'event':'checkpoint','point':'deleted'});check((await next())['event']=='continue');
  phase='restore';final tombstone=(await tool.database.collections.get(collection.id)).data;pulled=(await tool.configuration.pull()).data.toJson();
  try{await tool.configuration.plan(baseRevision:(pulled['baseline']as Map)['project_revision']as String,commands:[ManagementCommandRequest(method:ManagementCommandMethod.post,route:'/database/collections/${collection.id}/restore',expectedRevision:tombstone.revision,spec:{'tombstone_revision':tombstone.revision}),ManagementCommandRequest(method:ManagementCommandMethod.post,route:'/database/indexes',expectedRevision:'0',spec:{'collection_id':collection.id,'name':'forbidden_mixed','index_type':'single_field','fields':[{'field':'body','type':'string','order':'asc'}]})]);throw StateError('mixed accepted');}catch(e){check(e is ManagementError&&e.code=='COLLECTION_RESTORE_REQUIRES_SEPARATE_PLAN');}
  await execute(await example.prepareRestore(tool,collection.id,tombstone.revision),'restore');emit({'event':'checkpoint','point':'restored_denied'});check((await next())['event']=='continue');
  phase='after_restore';final after=(await tool.configuration.pull()).data.toJson();final scopes=[p['shared'],'ref:${p['shared']}',collection.id];check((after['rules']as List).where((dynamic x)=>scopes.contains(x['scope'])).length==1);
  final reopened=ManagementConfiguration({...after,'rules':(after['rules']as List).map((dynamic x)=>scopes.contains(x['scope'])?rule(x['scope']as String,'auth','auth','auth','auth','auth','auth'):x).toList(),'indexes':[...?after['indexes']as List?,{'collection_id':collection.id,'name':'after_restore_body','index_type':'single_field','fields':[{'field':'body','type':'string','order':'asc'}]}]});
  await execute(await example.prepareConfiguration(tool,reopened),'after_restore');emit({'event':'checkpoint','point':'reopened'});check((await next())['event']=='continue');
  phase='audit';final audit=(await example.readFilteredAudit(tool,from:p['from']as String,to:p['to']as String,actor:p['owner']as String,resource:'/database/indexes',limit:1)).data;check(audit.items.length==1);if(audit.nextCursor!=null){check((await example.readFilteredAudit(tool,from:p['from']as String,to:p['to']as String,actor:p['owner']as String,resource:'/database/indexes',limit:1,cursor:audit.nextCursor)).data.items.isNotEmpty);}
  final last=(await tool.configuration.pull()).data.toJson();check(last['base_url']==original['base_url']);check((await tool.configuration.verify((last['baseline']as Map)['digest']as String)).data.converged);emit({'event':'done'});
 }else{
  final base=Platform.environment['SUPERSO_BASE_URL']!,key=Platform.environment['SUPERSO_API_KEY']!;final owner=Superso(baseUrl:base,apiKey:key);final users=p['users']as List;phase='login';final session=await owner.auth.login(email:users[0]['email']as String,password:users[0]['password']as String);check(session.success);check((await owner.auth.me()).success);
  if(p['probe']!=null){phase='probe';if(p['probe']=='reopened'){check((await owner.database.documents.get(p['shared']as String,p['shared_doc']as String)).data.data['title']=='stable_value');}else{await denied(()=>owner.database.documents.get(p['shared']as String,p['shared_doc']as String),[403]);}emit({'event':'runtime_done'});
  }else{
   final other=Superso(baseUrl:base,apiKey:key);await other.auth.login(email:users[1]['email']as String,password:users[1]['password']as String);phase='documents';final created=(await owner.database.documents.create(p['private']as String,{'title':'private_value'})).data;check((await owner.database.documents.get(p['private']as String,created.docId)).data.data['title']=='private_value');await denied(()=>other.database.documents.get(p['private']as String,created.docId),[403]);await denied(()=>other.database.documents.create(p['roles']as String,{'role':'app_admin'},docId:users[1]['id']as String),[403]);final guest=Superso(baseUrl:base,apiKey:key);await denied(()=>guest.database.documents.get(p['private']as String,created.docId),[403]);
   final shared=(await owner.database.documents.create(p['shared']as String,{'title':'stable_value','body':'before'})).data;await owner.database.documents.update(p['shared']as String,shared.docId,{'body':'after'});check((await owner.database.collection(p['shared']as String).where('title',WhereOperator.equal,'stable_value').get()).success);await denied(()=>other.database.documents.create(p['shared']as String,{'title':'stable_value'}),[409]);phase='policy';check((await owner.auth.users.list()).success);await denied(()=>other.auth.users.list(),[403]);
   phase='management_denial';for(final bad in [key,session.data.accessToken]){final management=SupersoManagement(baseUrl:base,projectId:p['project']as String,credentialProvider:()=>ManagementCredential(projectId:p['project']as String,accessToken:bad));await denied(()=>management.configuration.discover(),[401]);}
   final foreign=Superso(baseUrl:base,apiKey:p['other_key']as String);foreign.setAccessToken(session.data.accessToken);await denied(()=>foreign.database.documents.get(p['private']as String,created.docId),[401,403,404]);emit({'event':'runtime_done','shared_doc':shared.docId});await foreign.dispose();await guest.dispose();await other.dispose();
  }
  await owner.dispose();
 }
 }catch(_){stdout.writeln(jsonEncode({'event':'failed','phase':phase}));exitCode=1;}finally{await lines.cancel();}
}
"""

SDK_BROWSER_SCOPE2_AUTH_JS = r"""if(p.mode==='browser_scope2_auth'){
 phase='browser_policy_auth';check(Number.isInteger(p.phase_version)&&p.phase_version>=1&&p.phase_version<=2147483647);
 const tool=new SupersoManagement({baseUrl:p.base,projectId:p.project,credentialProvider:()=>({projectId:p.project,accessToken:p.grant,expiresAt:p.expires})});
 const policy=(await tool.policies.get('users.read')).data;check(policy.name==='users.read'&&policy.expression==='auth'&&policy.explicit===true&&policy.revision===String(p.phase_version)&&policy.effective_default===false);
 const owner=new Superso({baseUrl:process.env.SUPERSO_BASE_URL,apiKey:process.env.SUPERSO_API_KEY});check((await owner.auth.login({email:p.users[0].email,password:p.users[0].password})).success);check((await owner.auth.users.list()).success);
 const other=new Superso({baseUrl:process.env.SUPERSO_BASE_URL,apiKey:process.env.SUPERSO_API_KEY});check((await other.auth.login({email:p.users[1].email,password:p.users[1].password})).success);check((await other.auth.users.list()).success);
 const guest=new Superso({baseUrl:process.env.SUPERSO_BASE_URL,apiKey:process.env.SUPERSO_API_KEY});await denied(()=>guest.auth.users.list(),[401,403]);
 for(const client of [owner,other,guest]){client.realtime.disconnect();client.media.disconnectRealtime();client.storage.disconnectRealtime();}
 emit({event:'scope2_auth_done',version:p.phase_version,checks:['policy-auth-expression','policy-explicit','policy-revision','authenticated-owner-allow','authenticated-other-allow','guest-auth-denied']});
}else """

SDK_BROWSER_SCOPE2_AUTH_DART = r"""if(p['mode']=='browser_scope2_auth'){
 phase='browser_policy_auth';final version=p['phase_version'];check(version is int&&version>=1&&version<=2147483647);
 final tool=SupersoManagement(baseUrl:p['base']as String,projectId:p['project']as String,credentialProvider:()=>ManagementCredential(projectId:p['project']as String,accessToken:p['grant']as String,expiresAt:DateTime.parse(p['expires']as String)));
 final policy=(await tool.policies.get(ManagementPolicyName.usersRead)).data;check(policy.name=='users.read'&&policy.expression=='auth'&&policy.fields['explicit']==true&&policy.revision==version.toString()&&policy.fields['effective_default']==false);
 final base=Platform.environment['SUPERSO_BASE_URL']!,key=Platform.environment['SUPERSO_API_KEY']!,users=p['users']as List;
 final owner=Superso(baseUrl:base,apiKey:key);check((await owner.auth.login(email:users[0]['email']as String,password:users[0]['password']as String)).success);check((await owner.auth.users.list()).success);
 final other=Superso(baseUrl:base,apiKey:key);check((await other.auth.login(email:users[1]['email']as String,password:users[1]['password']as String)).success);check((await other.auth.users.list()).success);
 final guest=Superso(baseUrl:base,apiKey:key);await denied(()=>guest.auth.users.list(),[401,403]);await guest.dispose();await other.dispose();await owner.dispose();
 emit({'event':'scope2_auth_done','version':version,'checks':['policy-auth-expression','policy-explicit','policy-revision','authenticated-owner-allow','authenticated-other-allow','guest-auth-denied']});
}else """

SDK_BROWSER_SCOPE2_JS = r"""if(p.mode==='browser_scope2'){
 const same=(a,b)=>{const c=x=>Array.isArray(x)?x.map(c):x&&typeof x==='object'?Object.fromEntries(Object.keys(x).sort().map(k=>[k,c(x[k])])):x;return JSON.stringify(c(a))===JSON.stringify(c(b))};
 const tool=new SupersoManagement({baseUrl:p.base,projectId:p.project,credentialProvider:()=>({projectId:p.project,accessToken:p.grant,expiresAt:p.expires})});
 const collection=(await tool.database.collections.list({path:'node_shared'})).data.items.find(x=>x.id===p.index.collection_id);check(collection?.path==='node_shared');
 const listed=(await tool.database.indexes.list({collection_id:collection.id})).data.items.filter(x=>x.name===p.index.name);check(listed.length===1);
 const get=(await tool.database.indexes.get(p.index.id)).data,status=(await tool.database.indexes.status(p.index.id)).data;
 for(const actual of [listed[0],get])for(const key of Object.keys(p.index))check(same(actual[key],p.index[key]));
 for(const key of ['generation','state','status','physical_verified','constraint_enforced'])check(same(status[key],p.index[key]));
 const policy=(await tool.policies.get('users.read')).data;for(const key of Object.keys(p.policy))check(same(policy[key],p.policy[key]));
 const owner=new Superso({baseUrl:process.env.SUPERSO_BASE_URL,apiKey:process.env.SUPERSO_API_KEY});check((await owner.auth.login({email:p.users[0].email,password:p.users[0].password})).success);
 const query=(await owner.database.collection('node_shared').where('n','==',17).get()).data;check(query.items.some(x=>x.doc_id===p.shared_doc&&x.data.n===17&&x.data.title==='stable_value'&&x.data.body==='after'));
 const doc=(await owner.database.documents.get('node_shared',p.shared_doc)).data;check(doc.data.n===17&&doc.data.title==='stable_value'&&doc.data.body==='after');await denied(()=>owner.auth.users.list(),[403]);
 const other=new Superso({baseUrl:process.env.SUPERSO_BASE_URL,apiKey:process.env.SUPERSO_API_KEY});check((await other.auth.login({email:p.users[1].email,password:p.users[1].password})).success);await denied(()=>other.auth.users.list(),[403]);
 const guest=new Superso({baseUrl:process.env.SUPERSO_BASE_URL,apiKey:process.env.SUPERSO_API_KEY});await denied(()=>guest.auth.users.list(),[401,403]);
 for(const client of [owner,other,guest]){client.realtime.disconnect();client.media.disconnectRealtime();client.storage.disconnectRealtime();}
 emit({event:'scope2_done',checks:['index-list','index-get','index-status','policy-reset-default','numeric-query','document-stable','reset-owner403','reset-other403','guest-auth-denied'],matched_metadata_sha256:p.metadata_hash});
}else """

SDK_BROWSER_SCOPE2_DART = r"""if(p['mode']=='browser_scope2'){
 dynamic canonical(dynamic x){if(x is List)return x.map(canonical).toList();if(x is Map){final keys=x.keys.cast<String>().toList()..sort();return {for(final k in keys)k:canonical(x[k])};}return x;}
 bool same(dynamic a,dynamic b)=>jsonEncode(canonical(a))==jsonEncode(canonical(b));
 final tool=SupersoManagement(baseUrl:p['base']as String,projectId:p['project']as String,credentialProvider:()=>ManagementCredential(projectId:p['project']as String,accessToken:p['grant']as String,expiresAt:DateTime.parse(p['expires']as String)));
 final expected=p['index']as Map;final collection=(await tool.database.collections.list(path:'node_shared')).data.items.firstWhere((x)=>x.id==expected['collection_id']);check(collection.path=='node_shared');
 final listed=(await tool.database.indexes.list(collectionId:collection.id)).data.items.where((x)=>x.fields['name']==expected['name']).toList();check(listed.length==1);
 final get=(await tool.database.indexes.get(expected['id']as String)).data;final status=(await tool.database.indexes.status(expected['id']as String)).data;
 for(final actual in [listed.single.fields,get.fields]){for(final key in expected.keys){check(same(actual[key],expected[key]));}}
 for(final key in ['generation','state','status','physical_verified','constraint_enforced']){check(same(status.fields[key],expected[key]));}
 final policy=(await tool.policies.get(ManagementPolicyName.usersRead)).data;final expectedPolicy=p['policy']as Map;for(final key in expectedPolicy.keys){check(same(policy.fields[key],expectedPolicy[key]));}
 final base=Platform.environment['SUPERSO_BASE_URL']!,key=Platform.environment['SUPERSO_API_KEY']!,users=p['users']as List;
 final owner=Superso(baseUrl:base,apiKey:key);check((await owner.auth.login(email:users[0]['email']as String,password:users[0]['password']as String)).success);
 final query=(await owner.database.collection('node_shared').where('n',WhereOperator.equal,17).get()).data;check(query.items.any((x)=>x.docId==p['shared_doc']&&x.data['n']==17&&x.data['title']=='stable_value'&&x.data['body']=='after'));
 final doc=(await owner.database.documents.get('node_shared',p['shared_doc']as String)).data;check(doc.data['n']==17&&doc.data['title']=='stable_value'&&doc.data['body']=='after');await denied(()=>owner.auth.users.list(),[403]);
 final other=Superso(baseUrl:base,apiKey:key);check((await other.auth.login(email:users[1]['email']as String,password:users[1]['password']as String)).success);await denied(()=>other.auth.users.list(),[403]);
 final guest=Superso(baseUrl:base,apiKey:key);await denied(()=>guest.auth.users.list(),[401,403]);await guest.dispose();await other.dispose();await owner.dispose();
 emit({'event':'scope2_done','checks':['index-list','index-get','index-status','policy-reset-default','numeric-query','document-stable','reset-owner403','reset-other403','guest-auth-denied'],'matched_metadata_sha256':p['metadata_hash']});
}else """

def scope2_sdk_sources():
    # The default SDK source constants remain byte-identical. These optional
    # branches use only existing official SDK methods and the same packages.
    js=SDK_APPLICATION_JS.replace("if(p.mode==='management'){",SDK_BROWSER_SCOPE2_AUTH_JS+SDK_BROWSER_SCOPE2_JS+"if(p.mode==='management'){")
    old="if(p.probe){phase='probe';if(p.probe==='browser_rules'){"
    seed="""if(p.probe){phase='probe';if(p.probe==='browser_numeric_seed'){
    const before=(await owner.database.documents.get(p.shared,p.shared_doc)).data;check(before.data.title==='stable_value'&&before.data.body==='after');
    await owner.database.documents.update(p.shared,p.shared_doc,{n:17});const after=(await owner.database.documents.get(p.shared,p.shared_doc)).data;check(after.data.n===17&&after.data.title===before.data.title&&after.data.body===before.data.body);emit({event:'runtime_done',numeric_seed:true,document_stable:true});
  }else if(p.probe==='browser_rules'){"""
    if js.count(old)!=1 or SDK_APPLICATION_DART.count("if(p['mode']=='management'){")!=1:
        raise RuntimeError('scope2 SDK insertion boundary changed')
    return js.replace(old,seed),SDK_APPLICATION_DART.replace("if(p['mode']=='management'){",SDK_BROWSER_SCOPE2_AUTH_DART+SDK_BROWSER_SCOPE2_DART+"if(p['mode']=='management'){")

def sdk_child_environment(clean, base=None, key=None):
    env = {name: clean[name] for name in ('PATH', 'HOME', 'TMPDIR', 'PUB_CACHE') if name in clean}
    if 'PUB_CACHE' in os.environ and 'PUB_CACHE' not in env: env['PUB_CACHE']=os.environ['PUB_CACHE']
    env.update({'LANG': 'C', 'CI': 'true', 'FLUTTER_SUPPRESS_ANALYTICS': 'true', 'DART_SUPPRESS_ANALYTICS': 'true'})
    if base is not None:
        env.update({'SUPERSO_BASE_URL': base, 'SUPERSO_API_KEY': key})
    return env

def sdk_worker_selection(enabled):
    return 'management' if enabled else 'none'

def known_sdk_plan(plan, project, paths, purpose, collection_id=None):
    if not isinstance(plan, dict) or plan.get('project_id') != project or plan.get('status') != 'prepared':
        return False
    if purpose != 'initial' and collection_id is None: return False
    commands = plan.get('commands')
    if not isinstance(commands, list) or not commands or len(commands) > 30:
        return False
    collection_ids = {}
    if purpose == 'initial':
        for command in commands:
            if command.get('route') != '/database/collections' or command.get('method') != 'POST': continue
            spec = command.get('spec')
            if not isinstance(spec, dict) or spec.get('path') not in paths: return False
            identifier = command.get('id')
            if not isinstance(identifier, str) or not identifier.startswith('collection-'): return False
            raw_id = identifier[len('collection-'):]
            try:
                # Core repository.ManagedCollectionID, not caller-controlled command labels.
                expected_id = str(uuid.uuid5(uuid.UUID(project),'superso:managed-collection:v1:'+spec['path']))
                if raw_id != expected_id: return False
            except ValueError: return False
            if spec['path'] in collection_ids or raw_id in collection_ids.values(): return False
            collection_ids[spec['path']] = raw_id
        if set(collection_ids) != set(paths): return False
    for command in commands:
        route, method, spec = command.get('route', ''), command.get('method'), command.get('spec') or {}
        if not isinstance(spec, dict): return False
        if route == '/database/collections' and method == 'POST' and purpose == 'initial':
            if spec.get('path') not in paths: return False
        elif route.startswith('/database/rules/') and method in ('PUT', 'POST') and purpose in ('initial', 'after_restore'):
            if not route.endswith(('/draft', '/deploy')): return False
            allowed_scopes = collection_ids.values() if purpose=='initial' else [collection_id]
            if route not in ['/database/rules/'+scope+suffix for scope in allowed_scopes for suffix in ('/draft','/deploy')]: return False
            rules = spec.get('rules')
            if rules is not None and any(value not in ('owner', 'auth', False) for value in rules.values()): return False
        elif route == '/database/indexes' and method == 'POST' and purpose in ('initial', 'after_restore'):
            expected = {'collection_id':collection_ids[paths[1]] if purpose=='initial' else collection_id,
                        'name':'unique_title' if purpose=='initial' else 'after_restore_body',
                        'index_type':'unique' if purpose=='initial' else 'single_field',
                        'fields':[{'field':'title' if purpose=='initial' else 'body','type':'string','order':'asc'}]}
            if spec != expected: return False
        elif route == '/policies/users.read' and method == 'PUT' and purpose == 'initial':
            if spec.get('expression') != {'role': {'collection': paths[2], 'field': 'role', 'in': ['app_admin']}}: return False
        elif route.startswith('/database/collections/') and method == 'DELETE' and purpose == 'delete':
            if route!='/database/collections/'+collection_id or spec!={'mode':'soft_delete','confirmation_name':paths[1]}: return False
        elif route.startswith('/database/collections/') and route.endswith('/restore') and method == 'POST' and purpose == 'restore':
            if route!='/database/collections/'+collection_id+'/restore' or set(spec) != {'tombstone_revision'}: return False
        else: return False
    return True

def next_sdk_purpose(approved, purpose):
    expected = ['initial','delete','restore','after_restore']
    return isinstance(approved,list) and len(approved)<len(expected) and approved==expected[:len(approved)] and purpose==expected[len(approved)]

def sdk_provider_free(endpoint, response):
    if endpoint == 'webhooks': return response in (None, [])
    if endpoint != 'integrations' or not isinstance(response, dict): return False
    rows=response.get('integrations')
    return isinstance(rows,list) and all(isinstance(row,dict) and row.get('id')=='00000000-0000-0000-0000-000000000000' and row.get('enabled') is False and row.get('config')=={} for row in rows)

def run_sdk_applications(work, stage, base, super_token, request, check, clean, browser_dashboard=False, browser_scope2=False, published_runtime=False, fresh_apps=False, role_owner=None, role_db=None):
    login = {} if browser_dashboard else None
    scope2 = {} if browser_scope2 else None
    try:
        if browser_scope2 and not browser_dashboard:raise RuntimeError('scope2 SDK capture requires browser')
        extra = {'published_runtime': True} if published_runtime else {}
        if fresh_apps: extra['fresh_apps'] = True
        if role_owner is not None: extra.update(role_owner=role_owner,role_db=role_db)
        result = _run_sdk_applications(work,stage,base,super_token,request,check,clean,login,scope2,**extra) if browser_scope2 else _run_sdk_applications(work,stage,base,super_token,request,check,clean,login,**extra)
        if browser_dashboard and (type(result) is not tuple or len(result) != 3 or not callable(result[1]) or not callable(result[2])):
            raise RuntimeError('browser private continuation missing')
        return result
    except BaseException:
        if login is not None: login.clear()
        if scope2 is not None:
            scope2.get('default',{}).clear();scope2.clear()
        raise

def _run_sdk_applications(work, stage, base, super_token, request, check, clean, browser_login, scope2_context=None, published_runtime=False, fresh_apps=False, role_owner=None, role_db=None):
    """Owned synthetic HTTP acceptance only; no project/grant SQL or providers."""
    fixture = work / ('sdk-' + stage); fixture.mkdir(mode=0o700)
    def write(path, value):
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(value); path.chmod(0o600)
    def tool(args, cwd, label):
        try:
            return subprocess.run(['sandbox-exec','-f',str(work/'network.sb')]+args, cwd=cwd, env=sdk_child_environment(clean), input=None,
                                  stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=120, check=True).stdout
        except (subprocess.CalledProcessError, subprocess.TimeoutExpired):
            raise RuntimeError('SDK application tooling '+label+' failed; output suppressed') from None
    published_results = {}
    artifacts = fixture / 'artifacts'; artifacts.mkdir(mode=0o700)
    tool(['npm', 'run', 'build'], ROOT / 'supersosdk', 'build')
    pack = json.loads(tool(['npm','pack','--ignore-scripts','--json','--pack-destination',str(artifacts)], ROOT/'supersosdk', 'pack'))
    if len(pack) != 1 or pathlib.Path(pack[0]['filename']).name != pack[0]['filename']:
        raise RuntimeError('SDK application package identity invalid')
    artifact = artifacts / pack[0]['filename']
    js = fixture / 'javascript'; js.mkdir(mode=0o700)
    write(js/'package.json', '{"private":true,"type":"module"}')
    write(js/'empty.npmrc', ''); write(js/'empty-global.npmrc', '')
    js_source,dart_source=scope2_sdk_sources() if scope2_context is not None else (SDK_APPLICATION_JS,SDK_APPLICATION_DART)
    if role_owner is not None:
        from dashboard_roles import dart_role_probe
        dart_source=dart_role_probe(dart_source)
    write(js/'consumer.mjs', js_source)
    write(js/'management-example.ts', (ROOT/'supersosdk/examples/management.ts').read_text())
    tool(['npm','install','--offline','--ignore-scripts','--no-audit','--no-fund','--userconfig',str(js/'empty.npmrc'),'--globalconfig',str(js/'empty-global.npmrc'),str(artifact)],js,'offline install')
    tool([str(ROOT/'supersosdk/node_modules/.bin/tsc'),'--strict','--skipLibCheck','--target','ES2022','--module','NodeNext','--moduleResolution','NodeNext','--lib','ES2022,DOM','--declaration','--outDir','compiled','management-example.ts'],js,'example compile')
    shutil.copyfile(js/'compiled/management-example.js',js/'management-example.js')
    shutil.copyfile(js/'compiled/management-example.d.ts',js/'management-example.d.ts')
    tool([str(ROOT/'supersosdk/node_modules/.bin/tsc'),'--allowJs','--checkJs','--noEmit','--skipLibCheck','--target','ES2022','--module','NodeNext','--moduleResolution','NodeNext','--types','node','--typeRoots',str(ROOT/'frontend/node_modules/@types'),'consumer.mjs'],js,'JS consumer typecheck')
    from dart_candidate import freeze
    dart_package = fixture / 'dart-package'
    dart_fingerprint = freeze(ROOT / 'superso_flutter_sdk', dart_package)
    dart = fixture / 'dart'; dart.mkdir(mode=0o700)
    write(dart/'pubspec.yaml', "name: superso_native_application_fixture\nenvironment:\n  sdk: '>=3.8.0 <4.0.0'\ndependencies:\n  flutter:\n    sdk: flutter\n  superso_flutter_sdk:\n    path: "+str(dart_package)+'\n')
    write(dart/'lib/management_example.dart',(ROOT/'superso_flutter_sdk/example/tool/management.dart').read_text())
    write(dart/'bin/consumer.dart', dart_source)
    tool(['flutter','pub','get','--offline'],dart,'offline Dart resolution')
    tool(['dart','analyze','bin/consumer.dart','lib/management_example.dart'],dart,'Dart analyze')
    def call(path, label, method='GET', data=None, token=None, headers=None, expected=200):
        status, body, response_headers = request(base,path,method,data,token,headers)
        if status != expected or not isinstance(body,dict) or body.get('success') is not True:
            code=body.get('error',{}).get('code') if isinstance(body,dict) and isinstance(body.get('error'),dict) else ''
            safe=' '+code if isinstance(code,str) and re.fullmatch('[A-Z0-9_]{1,80}',code) else ''
            raise RuntimeError('SDK application '+label+' failed'+safe)
        return body.get('data')
    policy=call('/api/v1/admin/developer-login/','global developer policy',token=super_token)
    if policy.get('enabled') is not True:
        call('/api/v1/admin/developer-login/','enable owned-fixture developer login','PUT',{'enabled':True},super_token)
    check(stage+' SDK global developer policy enabled',call('/api/v1/admin/developer-login/','verify developer policy',token=super_token).get('enabled') is True)
    accounts=[]
    role_logins=[]; role_documents={}
    for label in ('node','dart'):
        suffix=secrets.token_hex(6);password=secrets.token_urlsafe(24)+'-A9'
        account={'full_name':'Synthetic SDK Developer','username':'sdk_'+suffix,'email':'sdk-'+suffix+'@example.invalid','phone':'+25261'+str(secrets.randbelow(10**7)).zfill(7),'password':password,'confirm_password':password}
        created=call('/api/v1/admin/developers/','create developer','POST',account,super_token,expected=201)
        if created.get('role')!='developer' or created.get('deactivated_at') is not None: raise RuntimeError('SDK developer account role/state unexpected')
        if created.get('status')!='active':
            call('/api/v1/admin/developers/'+created['id']+'/status','activate owned developer','PUT',{'enabled':True},super_token)
        signed=call('/api/v1/admin/login','developer login','POST',{'email':account['email'],'password':password})
        owner_token=signed['token']
        if signed.get('admin',{}).get('must_change_password'):
            changed=secrets.token_urlsafe(24)+'-B9'
            owner_token=call('/api/v1/admin/password','developer required password change','PUT',{'current_password':password,'new_password':changed,'confirm_password':changed},owner_token)['token']
            password=changed
        actual=call('/api/v1/admin/me','developer current identity',token=owner_token)
        if actual.get('role')!='developer' or actual.get('status')!='active' or actual.get('must_change_password') or actual.get('deactivated_at') is not None: raise RuntimeError('SDK developer account gate not satisfied')
        project=call('/api/v1/projects','project create','POST',{'name':'Synthetic SDK '+label,'environment':'development','region':'africa','timezone':'UTC','color':'blue'},owner_token,expected=201)
        pid=project['id'];prefix='/api/v1/projects/'+pid
        if role_owner is not None:
            role_logins.append(dict(email=account['email'], password=password, project=pid, label=label))
        if browser_login is not None and label == 'node':
            browser_login.update({'generatedEmail':account['email'],'currentPassword':password,'projectId':pid,'collectionPath':'node_shared'})
        notifications=call(prefix+'/auth/settings/notifications','notification policies',token=owner_token)
        if not isinstance(notifications,list): raise RuntimeError('SDK notification policy shape unexpected')
        for item in notifications:
            event=item['event_type']
            call(prefix+'/auth/settings/notifications/'+event,'disable owned-fixture delivery','PUT',{'send_email':False,'send_sms':False},owner_token)
        for endpoint in ('webhooks','integrations'):
            configured=call(prefix+'/auth/'+endpoint,'provider-free project inventory',token=owner_token)
            if not sdk_provider_free(endpoint,configured): raise RuntimeError('SDK fixture unexpectedly has provider integrations')
        key=call(prefix+'/api-keys','public key create','POST',{'name':'synthetic runtime','permissions':['read','write','delete'],'allowed_domains':[],'allowed_ips':[],'expires_in':'never','trusted_server':False},owner_token,expected=201)
        if key.get('api_key',{}).get('trusted_server') is not False: raise RuntimeError('SDK fixture key is not public')
        users=[]
        for n in range(2):
            email='user-'+secrets.token_hex(8)+'@example.invalid';user_password=secrets.token_urlsafe(24)+'-C9'
            user=call(prefix+'/auth/users','verified fixture user','POST',{'full_name':'Synthetic Runtime User','email':email,'password':user_password,'provider':'email','verified':True,'active':True},owner_token,expected=201)
            if user.get('verified') is not True or user.get('disabled') is not False or user.get('account_status')!='active': raise RuntimeError('SDK fixture user is not verified active')
            users.append({'id':user['id'],'email':email,'password':user_password})
        scopes=['configuration.read','configuration.plan','configuration.apply','collections.read','collections.write','rules.read','rules.write','rules.deploy','indexes.read','indexes.write','policies.read','policies.write','security.read','operations.read','operations.cancel','audit.read','resources.delete']
        if fresh_apps:
            # Discovery and validation require the full read vector. The notes
            # plan writes only a collection and its rule.
            scopes = ['configuration.read', 'configuration.plan', 'configuration.apply',
                      'collections.read', 'collections.write', 'rules.read', 'rules.write',
                      'rules.deploy', 'indexes.read', 'policies.read', 'security.read', 'operations.read']
        verifier=secrets.token_urlsafe(48);challenge=base64.urlsafe_b64encode(hashlib.sha256(verifier.encode()).digest()).decode().rstrip('=')
        pending=call('/v1/management/authorizations','PKCE start','POST',{'project_id':pid,'requested_scopes':scopes,'client_label':'synthetic SDK application','code_challenge':challenge},expected=202)
        call(prefix+'/management/authorizations/'+pending['authorization_id']+'/confirm','separate owner device confirmation','POST',{'user_code':pending['user_code'],'scopes':scopes,'ttl_seconds':900,'decision':'approve'},owner_token)
        grant=call('/v1/management/token','PKCE complete','POST',{'grant_type':'device','device_code':pending['device_code'],'code_verifier':verifier})
        if grant.get('project_id')!=pid: raise RuntimeError('SDK grant project mismatch')
        accounts.append({'label':label,'project':pid,'owner':created['id'],'owner_token':owner_token,'key':key['plain_key'],'users':users,'grant':grant['access_token'],'expires':grant['expires_at']})
        check(stage+' SDK '+label+' developer project/public key/verified users/PKCE',True)
    if fresh_apps:
        import fresh_application
        paired = fresh_application.verify(work, js, dart, accounts, base, call,
                                          lambda *args: sdk_child_environment(clean, *args), stage, check)
        return {'scope': 'synthetic fresh applications only', 'fresh_applications': paired,
                'dart_package': dart_fingerprint, 'npm_artifact_sha256': hashlib.sha256(artifact.read_bytes()).hexdigest()}
    processes=[]
    def cleanup_children():
        for child in processes:
            if child.poll() is None:
                child.terminate()
                try: child.wait(timeout=5)
                except subprocess.TimeoutExpired: child.kill();child.wait(timeout=5)
            for stream in (child.stdin,child.stdout):
                if stream: stream.close()
    def spawn(account, payload, runtime=False, owned_session=False, owned_deadline=None):
        directory=js if account['label']=='node' else dart
        args=['node',str(js/'consumer.mjs')] if account['label']=='node' else ['dart','--packages='+str(dart/'.dart_tool/package_config.json'),str(dart/'bin/consumer.dart')]
        if owned_session:
            if signal.getsignal(signal.SIGCHLD)!=signal.SIG_DFL:raise RuntimeError('scope2 phase requires default SIGCHLD')
            resource.setrlimit(resource.RLIMIT_CORE,(0,0))
        session={'start_new_session':True} if owned_session else {}
        process=subprocess.Popen(['sandbox-exec','-f',str(work/'network.sb')]+args,cwd=directory,env=sdk_child_environment(clean,base+'/v1' if runtime else None,account['key'] if runtime else None),stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=subprocess.DEVNULL,**session)
        # Auth handles have one dedicated finalizer. They must never fall back
        # to the legacy poll/terminate cleanup after an uncertain wait/reap.
        if not owned_session:processes.append(process)
        try:
            process.stdin.write((json.dumps(payload)+'\n').encode());process.stdin.flush();os.set_blocking(process.stdout.fileno(),False)
        except BaseException:
            if owned_session:finish_browser_phase_child(process,owned_deadline)
            raise
        return process
    def messages(process, timeout=120, child_label=None):
        buffer=b'';deadline=time.monotonic()+timeout
        while time.monotonic()<deadline:
            ready,_,_=select.select([process.stdout],[],[],.1)
            if ready:
                part=os.read(process.stdout.fileno(),4096)
                if part: buffer+=part
                elif process.poll() is not None: break
                if len(buffer)>65536: raise RuntimeError('SDK child protocol exceeded bound')
                while b'\n'in buffer:
                    line,buffer=buffer.split(b'\n',1)
                    try: message=json.loads(line)
                    except ValueError: raise RuntimeError('SDK child emitted nonprotocol output')from None
                    if not isinstance(message,dict): raise RuntimeError('SDK child protocol invalid')
                    if message.get('event')=='failed':
                        phase=message.get('phase','unknown');phase=phase if isinstance(phase,str)and re.fullmatch('[a-z_]{1,40}',phase)else'unknown'
                        raise RuntimeError('SDK '+(child_label or account['label'])+' child failed phase '+phase)
                    yield message
            if process.poll() is not None and not ready: break
        if process.poll() is None: raise RuntimeError('SDK child deadline exceeded')
        if process.wait(timeout=5)!=0 or buffer: raise RuntimeError('SDK child exited unsuccessfully')
    def runtime(account, other, shared_doc=None, probe=None):
        payload={'mode':'runtime','project':account['project'],'users':account['users'],'private':account['label']+'_private','shared':account['label']+'_shared','roles':account['label']+'_roles','other_key':other['key']}
        if probe: payload.update({'probe':probe,'shared_doc':shared_doc})
        result=None
        for message in messages(spawn(account,payload,True),child_label=account['label']):
            if message.get('event')!='runtime_done': raise RuntimeError('SDK runtime event unexpected')
            result=message
        if result is None: raise RuntimeError('SDK runtime did not complete')
        return result
    def observe_scope2(language,account,shared_doc,index,policy,metadata_hash,phase_version=None,timeout=120):
        if language not in ('node','dart'):raise RuntimeError('scope2 SDK language invalid')
        auth=phase_version is not None
        if auth and (type(phase_version) is not int or not 1<=phase_version<=2147483647 or type(timeout) not in (int,float) or not .5<timeout<=5):raise RuntimeError('scope2 phase SDK bounds invalid')
        payload={**{k:account[k]for k in ('project','grant','expires','users')},'mode':'browser_scope2_auth' if auth else 'browser_scope2','base':base+'/v1'}
        if auth:payload['phase_version']=phase_version
        else:payload.update({'shared_doc':shared_doc,'index':index,'policy':policy,'metadata_hash':metadata_hash})
        result=None;deadline=time.monotonic()+timeout
        child=spawn(dict(account,label=language),payload,True,owned_session=auth,owned_deadline=deadline if auth else None)
        try:
            read_timeout=max(.01,deadline-time.monotonic()-(.5 if auth else 0))
            if auth:result=read_browser_phase_frame(child,time.monotonic()+read_timeout)
            else:
                for message in messages(child,timeout=read_timeout,child_label='scope2_'+language):
                    if result is not None or message.get('event')!='scope2_done':raise RuntimeError('scope2 SDK result protocol invalid')
                    result=message
        finally:
            if auth:finish_browser_phase_child(child,deadline,natural=result is not None)
        if auth and time.monotonic()>deadline:raise RuntimeError('scope2 phase SDK deadline')
        if auth and child.returncode!=0:raise RuntimeError('scope2 phase SDK exit failed')
        if result is None:raise RuntimeError('scope2 SDK result missing')
        return result
    browser_shared_doc=None
    try:
        for account in accounts:
            other=next(a for a in accounts if a is not account);label=account['label'];pid=account['project'];paths=[label+'_private',label+'_shared',label+'_roles']
            payload={**{k:account[k]for k in ('project','owner','grant','expires')},'mode':'management','base':base+'/v1','other_project':other['project'],'private':paths[0],'shared':paths[1],'roles':paths[2],'from':'2000-01-01T00:00:00Z','to':'2000-01-02T00:00:00Z'}
            now=time.time();payload['from']=time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime(now-60));payload['to']=time.strftime('%Y-%m-%dT%H:%M:%SZ',time.gmtime(now+3600))
            if scope2_context is not None and label=='node':
                scope2_context['default']=capture_browser_policy_default(call,account)
            manager=spawn(account,payload);shared_doc=None;approved=[]
            for message in messages(manager,180):
                event=message.get('event')
                if event=='plan':
                    purpose=message.get('purpose');plan_id=message.get('plan_id')
                    if not next_sdk_purpose(approved,purpose) or not isinstance(plan_id,str)or not re.fullmatch('[a-f0-9-]{36}',plan_id): raise RuntimeError('SDK plan event invalid')
                    plan=call('/api/v1/projects/'+pid+'/management/plans/'+plan_id,'owner inspect known plan',token=account['owner_token'])
                    if plan.get('digest')!=message.get('digest') or not known_sdk_plan(plan,pid,paths,purpose,account.get('shared_collection_id')): raise RuntimeError('SDK fixture refused unknown plan')
                    names=plan.get('impact',{}).get('confirmation_names',[])
                    if not isinstance(names,list)or any(not isinstance(n,str)for n in names): raise RuntimeError('SDK confirmation names invalid')
                    if role_owner is not None and purpose == 'initial':
                        from dashboard_roles import verify
                        consent=dict(digest=plan['digest'],expected_revision=plan['base_revision'],decision='approve',confirmation_names=names)
                        verify(work,stage,base,clean,role_owner,role_logins,check,
                               approval=dict(label=label,project=pid,id=plan_id,consent=consent))
                    else:
                        call('/api/v1/projects/'+pid+'/management/plans/'+plan_id+'/confirm','separate known-plan owner confirmation','POST',{'digest':plan['digest'],'expected_revision':plan['base_revision'],'decision':'approve','confirmation_names':names},account['owner_token'])
                    approved.append(purpose);manager.stdin.write(b'{"event":"approved"}\n');manager.stdin.flush()
                elif event=='checkpoint':
                    point=message.get('point')
                    if point=='initial':
                        shared_collection=call('/api/v1/projects/'+pid+'/database/collections/'+paths[1],'owner inspect fixture collection',token=account['owner_token'])
                        account['shared_collection_id']=shared_collection['id']
                        call('/api/v1/projects/'+pid+'/database/collections/'+paths[2]+'/documents','owner seed protected role','POST',{'doc_id':account['users'][0]['id'],'data':{'role':'app_admin'}},account['owner_token'],expected=201)
                        result=runtime(account,other);shared_doc=result.get('shared_doc')
                        if not isinstance(shared_doc,str): raise RuntimeError('SDK shared document result absent')
                        if published_runtime:
                            import published_runtime as baseline
                            env = sdk_child_environment(clean, base+'/v1', account['key'])
                            published_results[label] = baseline.verify(ROOT, work, fixture, account, shared_doc, tool, env)
                        if role_owner is not None: role_documents[label]=shared_doc
                        if browser_login is not None and label == 'node': browser_shared_doc=shared_doc
                    elif point in ('deleted','restored_denied','reopened'):
                        if shared_doc is None: raise RuntimeError('SDK checkpoint order invalid')
                        runtime(account,other,shared_doc,point)
                    else: raise RuntimeError('SDK checkpoint unknown')
                    check(stage+' SDK '+label+' '+point+' application boundary',True);manager.stdin.write(b'{"event":"continue"}\n');manager.stdin.flush()
                elif event=='done': check(stage+' SDK '+label+' audit/filter/convergence and tenant checks',True)
                else: raise RuntimeError('SDK management event unexpected')
            if approved!=['initial','delete','restore','after_restore']: raise RuntimeError('SDK separate approval sequence incomplete')
            check(stage+' SDK '+label+' four separate owner approvals',True)
        if role_owner is not None:
            from dashboard_roles import verify, verify_effect, verify_boundaries
            verify_boundaries(request,base,stage,accounts,check)
            verify(work,stage,base,clean,role_owner,role_logins,check)
            verify_effect(runtime, accounts, role_documents, stage, check)
            from dashboard_roles import verify_drafts
            verify_drafts(work, stage, base, clean, role_owner, role_logins, check, *role_db)
    finally:
        cleanup_children()
        role_logins.clear(); role_documents.clear()
    evidence={'scope':'synthetic full-main external JS/Dart CLI runtime+management; not shared stage/browser/mobile/fresh-agent',
            'dart_package': dart_fingerprint, 'npm_artifact_sha256':hashlib.sha256(artifact.read_bytes()).hexdigest(),
            'registration_otp_delivery':'excluded; verified active users created through owner API',
            'workers':'management only; no recurring TTL/provider/realtime proof',
            'fixture_owner_approval':'separate parent known-plan confirmation; no child owner JWT'}
    if published_runtime:
        evidence['published_runtime_070'] = published_results
    if browser_login is not None:
        account=next(a for a in accounts if a['label']=='node')
        other=next(a for a in accounts if a['label']=='dart')
        if scope2_context is not None:
            baseline=scope2_context.pop('default');scope2_context.clear()
            invoke,clear=make_browser_scope2_callback(browser_login,browser_shared_doc,account,other,call,runtime,cleanup_children,baseline,observe_scope2)
        else:
            invoke,clear=make_browser_callback(browser_login,browser_shared_doc,account,other,call,runtime,cleanup_children)
        return evidence,invoke,clear
    return evidence


def run_browser_dashboard(controller, prepared, process, invoke):
    verify_browser_api_listener(controller,process,prepared['api_port'])
    def ui(payload):
        verify_browser_api_listener(controller,process,prepared['api_port'])
        public = controller.run_ui(prepared,payload)
        public = controller.safe_result(json.dumps(public,separators=(',',':')).encode())
        if public.get('status') != 'pass' or len(public.get('checks',[])) != 13:
            raise RuntimeError('synthetic dashboard checks failed')
        return public
    public,probe = invoke(ui)
    return {'stage':prepared['stage'],'scope':'synthetic Rules login/draft/live/CAS first slice only; no shared stage or kernel egress proof',
            'passed':len(public['checks']),'checks':public['checks'],'consumer':public,
            'sdk_runtime_probe':probe,'api_listener_loopback_verified':True,'controller_freeze_sha256':BROWSER_FREEZE_SHA}

def run_browser_dashboard_scope2(controller, prepared, process, invoke, catalog):
    verify_browser_api_listener(controller,process,prepared['api_port'])
    def ui(payload,on_policy_auth_saved):
        if not callable(on_policy_auth_saved):raise RuntimeError('scope2 synchronous observer missing')
        verify_browser_api_listener(controller,process,prepared['api_port'])
        public=controller.safe_result(json.dumps(controller.run_ui(prepared,payload,on_policy_auth_saved=on_policy_auth_saved),separators=(',',':')).encode())
        if public.get('status')!='pass' or public.get('scopeVersion')!=2 or len(public.get('checks',[]))!=24:
            raise RuntimeError('synthetic scope2 UI checks failed')
        return public
    public,probe=invoke(ui,catalog)
    return {'stage':prepared['stage'],'scope':'synthetic scope2 Rules/index/policy convergence; local fixture only',
            'scopeVersion':2,'passed':len(public['checks']),'checks':public['checks'],'consumer':public,
            'sdk_runtime_probe':probe,'api_listener_loopback_verified':True,'controller_freeze_sha256':BROWSER_SCOPE2_FREEZE_SHA,
            'acceptance_complete':True}

def persist_browser_scope2_evidence(work,evidence,binary_digest,controller):
    expected={'stage','scope','scopeVersion','passed','checks','consumer','sdk_runtime_probe','api_listener_loopback_verified','controller_freeze_sha256','acceptance_complete'}
    if type(evidence) is not dict or set(evidence)!=expected or evidence['stage'] not in ('development','staging') or type(evidence['scopeVersion']) is not int or evidence['scopeVersion']!=2 or evidence['acceptance_complete'] is not True or evidence['scope']!='synthetic scope2 Rules/index/policy convergence; local fixture only' or evidence['controller_freeze_sha256']!=BROWSER_SCOPE2_FREEZE_SHA or evidence['api_listener_loopback_verified'] is not True or type(binary_digest) is not str or not re.fullmatch('[0-9a-f]{64}',binary_digest):
        raise RuntimeError('scope2 component evidence identity invalid')
    public=controller.safe_result(json.dumps(evidence['consumer'],separators=(',',':')).encode())
    if public.get('status')!='pass' or public.get('scopeVersion')!=2 or len(public['checks'])!=24 or type(evidence['passed']) is not int or evidence['passed']!=24 or evidence['checks']!=public['checks']:
        raise RuntimeError('scope2 component consumer incomplete')
    probe=evidence['sdk_runtime_probe']
    if type(probe) is not dict or set(probe)!={'scopeVersion','rules','numeric_seed','auth_save_sdk','post_reset_sdk','native_catalog','default_baseline_sha256','acceptance_complete','open_requirements'} or type(probe['scopeVersion']) is not int or probe['scopeVersion']!=2 or probe['numeric_seed'] is not True or probe['acceptance_complete'] is not True or probe['open_requirements']!=[]:
        raise RuntimeError('scope2 component SDK schema invalid')
    auth=probe['auth_save_sdk']
    if type(auth) is not dict or set(auth)!={'version','sdk'} or type(auth['version']) is not int or not 1<=auth['version']<=2147483647 or type(auth['sdk']) is not list or len(auth['sdk'])!=2:raise RuntimeError('scope2 auth phase evidence invalid')
    for row,language in zip(auth['sdk'],('JavaScript','Dart')):
        if type(row) is not dict or set(row)!={'language','checks','passed'} or row['language']!=language or row['checks']!=SCOPE2_AUTH_CHECKS or type(row['passed']) is not int or row['passed']!=6:raise RuntimeError('scope2 auth phase SDK evidence invalid')
    rules=probe['rules'];rule_checks=['authenticated_get','update403','guest_get403','document_unchanged']
    if type(rules) is not dict or set(rules)!={'scope','checks','passed','seed_revisions'} or rules['scope']!='official JS SDK separate synthetic runtime probe' or rules['checks']!=rule_checks or type(rules['passed']) is not int or rules['passed']!=4 or type(rules['seed_revisions']) is not dict or set(rules['seed_revisions'])!={'head','draft','live'}:
        raise RuntimeError('scope2 component Rules evidence invalid')
    for key,value in rules['seed_revisions'].items():
        browser_revision(value)
        if key!='head' and int(value)>2147483647:raise RuntimeError('scope2 component seed revision invalid')
    if rules['seed_revisions']['draft']!=rules['seed_revisions']['live']:raise RuntimeError('scope2 component seed not deployed')
    proofs=probe['post_reset_sdk']
    if type(proofs) is not list or len(proofs)!=2:raise RuntimeError('scope2 SDK comparisons incomplete')
    for row,language in zip(proofs,('JavaScript','Dart')):
        if type(row) is not dict or set(row)!={'language','checks','passed','matched_metadata_sha256'} or row['language']!=language or row['checks']!=SCOPE2_SDK_CHECKS or type(row['passed']) is not int or row['passed']!=9 or type(row['matched_metadata_sha256']) is not str or not re.fullmatch('[0-9a-f]{64}',row['matched_metadata_sha256']):raise RuntimeError('scope2 SDK comparison invalid')
    if proofs[0]['matched_metadata_sha256']!=proofs[1]['matched_metadata_sha256']:raise RuntimeError('scope2 SDK comparison disagreement')
    native=probe['native_catalog']
    if type(native) is not dict or set(native)!={'catalog_verified','artifact_count','generation','revision','definition_fingerprint'} or native['catalog_verified'] is not True or type(native['artifact_count']) is not int or not 1<=native['artifact_count']<=16 or type(native['definition_fingerprint']) is not str or not re.fullmatch('[0-9a-f]{64}',native['definition_fingerprint']) or type(probe['default_baseline_sha256']) is not str or not re.fullmatch('[0-9a-f]{64}',probe['default_baseline_sha256']):raise RuntimeError('scope2 catalog component invalid')
    browser_revision(native['generation']);browser_revision(native['revision'])
    record={'component_only':True,'overall_run_complete':False,'full_restore_passed':False,'scopeVersion':2,'acceptance_complete':True,'open_requirements':[],'stage':evidence['stage'],'binary_sha256':binary_digest,'controller_freeze_sha256':BROWSER_SCOPE2_FREEZE_SHA,'consumer':public,'sdk_runtime_probe':probe}
    directory=pathlib.Path(work)
    if any(p.is_symlink() for p in (directory,*directory.parents)) or not directory.is_dir() or directory.stat().st_uid!=os.getuid() or directory.stat().st_mode&0o777!=0o700 or not directory.resolve().is_relative_to(FIXTURES.resolve()) or directory.resolve()==FIXTURES.resolve():raise RuntimeError('scope2 evidence directory invalid')
    path=directory/(evidence['stage']+'.browser-scope2-evidence.json')
    fd=os.open(path,os.O_WRONLY|os.O_CREAT|os.O_EXCL|os.O_NOFOLLOW,0o600)
    with os.fdopen(fd,'w') as stream:json.dump(record,stream,indent=2);stream.write('\n')
    return path

def persist_browser_stage_evidence(work, evidence, binary_digest, controller):
    """Save a validated completed component, never an overall-run success."""
    expected={'stage','scope','passed','checks','consumer','sdk_runtime_probe',
              'api_listener_loopback_verified','controller_freeze_sha256'}
    if type(evidence) is not dict or set(evidence)!=expected or evidence['stage'] not in ('development','staging'):
        raise RuntimeError('browser partial evidence schema invalid')
    if type(binary_digest) is not str or not re.fullmatch('[0-9a-f]{64}',binary_digest) or evidence['controller_freeze_sha256']!=BROWSER_FREEZE_SHA or evidence['api_listener_loopback_verified'] is not True:
        raise RuntimeError('browser partial evidence identity invalid')
    if evidence['scope']!='synthetic Rules login/draft/live/CAS first slice only; no shared stage or kernel egress proof':
        raise RuntimeError('browser partial evidence scope invalid')
    public=evidence['consumer']
    if type(public) is not dict or set(public)!={'status','stage','checks','revisions','ruleHashes','counts','firstSliceOnly'}:
        raise RuntimeError('browser partial consumer schema invalid')
    public=controller.safe_result(json.dumps(public,separators=(',',':')).encode())
    if public['status']!='pass' or len(public['checks'])!=13 or type(evidence['passed']) is not int or evidence['passed']!=13 or evidence['checks']!=public['checks']:
        raise RuntimeError('browser partial consumer incomplete')
    probe=evidence['sdk_runtime_probe']
    checks=['authenticated_get','update403','guest_get403','document_unchanged']
    if type(probe) is not dict or set(probe)!={'scope','checks','passed','seed_revisions'} or probe['scope']!='official JS SDK separate synthetic runtime probe' or probe['checks']!=checks or type(probe['passed']) is not int or probe['passed']!=4:
        raise RuntimeError('browser partial SDK evidence invalid')
    revisions=probe['seed_revisions']
    if type(revisions) is not dict or set(revisions)!={'head','draft','live'}:
        raise RuntimeError('browser partial seed evidence invalid')
    for key,value in revisions.items():
        browser_revision(value)
        if key!='head' and int(value)>2147483647:
            raise RuntimeError('browser partial seed revision invalid')
    if revisions['draft']!=revisions['live']:
        raise RuntimeError('browser partial seed evidence invalid')
    # Reconstruct fixed metadata instead of forwarding free-form scope strings.
    record={'scope':'completed synthetic Rules component only; overall run and restore still pending',
            'component_only':True,'overall_run_complete':False,'full_restore_passed':False,
            'stage':evidence['stage'],'binary_sha256':binary_digest,
            'controller_freeze_sha256':BROWSER_FREEZE_SHA,'consumer':public,
            'sdk_runtime_probe':{'checks':checks,'passed':4,'seed_revisions':dict(revisions)}}
    directory=pathlib.Path(work)
    if any(p.is_symlink() for p in (directory,*directory.parents)) or not directory.is_dir() or directory.stat().st_uid!=os.getuid() or directory.stat().st_mode&0o777!=0o700 or not directory.resolve().is_relative_to(FIXTURES.resolve()) or directory.resolve()==FIXTURES.resolve():
        raise RuntimeError('browser partial evidence directory invalid')
    path=directory/(evidence['stage']+'.browser-evidence.json')
    fd=os.open(path,os.O_WRONLY|os.O_CREAT|os.O_EXCL|os.O_NOFOLLOW,0o600)
    with os.fdopen(fd,'w') as stream:
        json.dump(record,stream,indent=2);stream.write('\n')
    return path

def qualify(sdk_applications=False, browser_dashboard=False, browser_scope2=False, published_runtime=False, fresh_apps=False, dashboard_roles=False):
    if dashboard_roles and (not sdk_applications or browser_dashboard or browser_scope2 or published_runtime or fresh_apps):
        raise RuntimeError('dashboard roles require standalone SDK qualification')
    if fresh_apps and (not sdk_applications or browser_dashboard or browser_scope2 or published_runtime):
        raise RuntimeError('fresh applications require the standalone SDK fixture')
    if published_runtime and not sdk_applications:
        raise RuntimeError('--published-runtime-070 requires --sdk-applications')
    runtime_options = {'published_runtime': True} if published_runtime else {}
    if fresh_apps: runtime_options['fresh_apps'] = True
    if browser_scope2 and (not sdk_applications or browser_dashboard):
        raise RuntimeError('--browser-dashboard-scope2 requires --sdk-applications and excludes --browser-dashboard')
    if browser_dashboard and not sdk_applications:
        raise RuntimeError('--browser-dashboard requires --sdk-applications')
    browser_controller = load_browser_controller(True) if browser_scope2 else load_browser_controller() if browser_dashboard else None
    browser_dashboard = browser_dashboard or browser_scope2
    FIXTURES.mkdir(parents=True, exist_ok=True)
    work = pathlib.Path(tempfile.mkdtemp(prefix='run-', dir=FIXTURES))
    work.chmod(0o700)
    clean = fixture_environment(work)
    def cmd(args, label='local fixture command', **kwargs):
        try:
            return subprocess.run(args, env=clean, stdout=subprocess.PIPE, stderr=subprocess.PIPE, check=True, timeout=180, **kwargs)
        except subprocess.CalledProcessError:
            # Labels are fixed call-site categories, never arguments/diagnostics.
            raise RuntimeError(label+' '+pathlib.Path(args[0]).name+' failed') from None
    for tool in ('go','initdb','pg_ctl','createdb','psql','pg_dump','pg_restore','sandbox-exec'):
        if not shutil.which(tool): raise RuntimeError('required local tool unavailable: '+tool)
    # Isolated cwd prevents dotenv from reading backend/.env or repository envs.
    binary = work / 'api'
    cmd(['go','build','-o',str(binary),'./cmd/api'], cwd=ROOT/'backend')
    if sdk_applications:
        cmd(['go','build','-o',str(work/'index-worker'),'./cmd/index-worker'], cwd=ROOT/'backend')
    migrator = work / 'migrate'
    cmd(['go','build','-o',str(migrator),'./cmd/migrate'], cwd=ROOT/'backend')
    revision=cmd(['git','rev-parse','HEAD'], cwd=ROOT).stdout.decode().strip()
    digest=hashlib.sha256(binary.read_bytes()).hexdigest()
    dbport=port(); processes=[]; logs=[]; started=False
    profile=work/'network.sb'
    profile.write_text('(version 1)\n(allow default)\n(deny network*)\n(allow network-inbound (local ip "localhost:*"))\n(allow network-outbound (remote ip "localhost:*"))\n')
    results=[]; restore_evidence=[]; restore_fixtures=[]; application_evidence=[]; browser_pending=[]; browser_evidence=[]
    def check(name, condition):
        if not condition: raise RuntimeError('failed check: '+name)
        results.append(name)
    def migrate_disposable(stage, database_name):
        if stage not in ('development','staging') or database_name not in ('ops_'+stage,'ops_'+stage+'_restored'):
            raise RuntimeError('unexpected disposable target')
        url=f'postgres://postgres@127.0.0.1:{dbport}/{database_name}?sslmode=disable'
        child=dict(PATH=clean['PATH'], HOME=str(work), TMPDIR=str(work), MIGRATION_DATABASE_URL=url)
        args=['sandbox-exec','-f',str(profile),str(migrator),'-stage',stage,
              '-fixture-root',str(work/'pg'),'-revision',revision]
        if dashboard_roles: args.append('-functions')
        result=subprocess.run(args,cwd=work,env=child,capture_output=True,timeout=120)
        check(database_name+' migration process',result.returncode==0)
        runtime='superso_dev_local' if stage=='development' else 'superso_stage_local'
        dsn=url.replace('postgres@',runtime+'@')
        verified=cmd(['psql','-X','-At','-v','ON_ERROR_STOP=1','-h','127.0.0.1','-p',str(dbport),
                      '-U',runtime,'-d',database_name,'-c',"""SELECT NOT has_schema_privilege('public','CREATE')
                       AND has_table_privilege('schema_migrations','SELECT')
                       AND NOT has_table_privilege('schema_migrations','INSERT,UPDATE,DELETE,TRUNCATE')
                       AND NOT rolsuper AND NOT rolcreaterole AND NOT rolcreatedb
                       FROM pg_roles WHERE rolname=current_user"""])
        check(database_name+' restricted runtime',verified.stdout.strip()==b't')
        return dsn
    def index_network(path):
        # Both processes may use this one local control socket only.
        exact=json.dumps(str(path))
        return profile.read_text()+f'(allow network* (local unix-socket (literal {exact})) (remote unix-socket (literal {exact})))'
    def index_worker(stage, name, runtime_url):
        if name != 'ops_'+stage or stage not in ('development','staging'):
            raise RuntimeError('unexpected index fixture')
        prefix='superso_stage' if stage=='staging' else 'superso_dev'
        worker=prefix+'_index'
        owner=worker+'_owner'
        runtime=prefix+'_local'
        cmd(['psql','-X','-v','ON_ERROR_STOP=1','-h','127.0.0.1','-p',str(dbport),
             '-d',name,'-c',f"""CREATE ROLE {worker} LOGIN NOINHERIT;
             CREATE ROLE {owner} NOLOGIN;
             GRANT {owner} TO {worker};
             GRANT USAGE,CREATE ON SCHEMA public TO {owner};
             ALTER TABLE public.db_documents OWNER TO {owner};
             GRANT USAGE ON SCHEMA public TO {worker};
             GRANT SELECT ON public.db_indexes, public.db_index_jobs, public.db_project_index_maintenance TO {worker};"""])
        path=work/('i-'+stage[0])
        child=dict(PATH=clean['PATH'], HOME=str(work), TMPDIR=str(work),
                   SUPERSO_INDEX_WORKER_DSN=runtime_url.replace(runtime+'@',worker+'@'))
        proc=subprocess.Popen(['sandbox-exec','-p',index_network(path),
                   str(work/'index-worker'),'-api-uid',str(os.getuid()),'-socket',str(path),
                   '-worker-role',worker,'-owner-role',owner,'-api-role',runtime],
                   cwd=work,env=child,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
        processes.append(proc)
        for _ in range(100):
            if proc.poll() is not None: raise RuntimeError('separate index worker startup failed')
            if path.is_socket(): return str(path)
            time.sleep(.05)
        raise RuntimeError('index worker unavailable')
    def request(base, path, method='GET', data=None, token=None, extra_headers=None):
        headers={'Content-Type':'application/json'}
        if token: headers['Authorization']='Bearer '+token
        if extra_headers: headers.update(extra_headers)
        req=urllib.request.Request(base+path,data=json.dumps(data).encode() if data is not None else None,headers=headers,method=method)
        try:
            with urllib.request.urlopen(req,timeout=5) as r: return r.status,json.loads(r.read()),r.headers
        except urllib.error.HTTPError as r: return r.code,json.loads(r.read()),r.headers
    try:
        cmd(['initdb','-D',str(work/'pg'),'-A','trust','-U','postgres','--no-locale'])
        cmd(['pg_ctl','-D',str(work/'pg'),'-l',str(work/'postgres.log'),'-o',f'-F -h 127.0.0.1 -c unix_socket_directories= -p {dbport}','-w','start']);started=True
        stages=[]
        for stage in ('development','staging'):
            name='ops_'+stage
            cmd(['createdb','-h','127.0.0.1','-p',str(dbport),name])
            prepared = browser_controller.prepare_frontend(stage) if browser_dashboard else None
            apiport = prepared['api_port'] if browser_dashboard else port()
            if browser_dashboard:
                browser_controller.csp(apiport)
                if prepared['stage'] != stage: raise RuntimeError('browser prepared stage mismatch')
            code=secrets.token_hex(32)
            env=dict(clean, APP_ENV=stage,PORT=str(apiport),BIND_ADDRESS='127.0.0.1',DATABASE_EXPECTED_HOST='127.0.0.1',DATABASE_URL=f'postgres://postgres@127.0.0.1:{dbport}/{name}?sslmode=disable',JWT_SECRET=secrets.token_hex(32),API_KEY_ENCRYPTION_KEY=base64.b64encode(secrets.token_bytes(32)).decode(),SUPER_ADMIN_SETUP_SHA256=hashlib.sha256(code.encode()).hexdigest())
            if dashboard_roles: env['FUNCTIONS_CONTROL_PLANE_ENABLED']='true'
            # The exact candidate must prove --preflight exits without creating
            # the migration ledger or any application table before API startup.
            before = subprocess.run(['sandbox-exec','-f',str(profile),str(binary),'--preflight'],cwd=work,env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=35)
            check(stage+' readonly preflight exits',before.returncode==0)
            report=json.loads(before.stdout)
            check(stage+' readonly capability and pending catalog',report.get('capability')=='SUPERSO_STAGE_PREFLIGHT_READONLY_V1' and report.get('ledger_present') is False and len(report.get('pending_names',[]))>0)
            count=cmd(['psql','-h','127.0.0.1','-p',str(dbport),'-d',name,'-Atc',"SELECT count(*) FROM pg_tables WHERE schemaname='public'"])
            check(stage+' preflight creates no tables',count.stdout.strip()==b'0')
            env['DATABASE_URL']=migrate_disposable(stage,name)
            if sdk_applications:
                env['SUPERSO_INDEX_WORKER_SOCKET']=index_worker(stage,name,env['DATABASE_URL'])
            env['SUPERSO_BACKGROUND_WORKERS']=sdk_worker_selection(sdk_applications)
            log=open(work/(stage+'.log'),'wb');logs.append(log)
            proc=subprocess.Popen(['sandbox-exec','-p',index_network(env['SUPERSO_INDEX_WORKER_SOCKET']) if sdk_applications else profile.read_text(),str(binary)],cwd=work,env=env,stdout=log,stderr=log);processes.append(proc)
            base=f'http://127.0.0.1:{apiport}'
            for _ in range(100):
                if proc.poll() is not None:
                    raise RuntimeError(stage+' API startup failed')
                try:
                    status,_,_=request(base,'/ready')
                    if status==200: break
                except (OSError,ValueError): pass
                time.sleep(.1)
            else: raise RuntimeError(stage+' readiness timeout')
            if browser_dashboard:
                verify_browser_api_listener(browser_controller,proc,apiport)
            check(stage+' health',request(base,'/health')[0]==200)
            check(stage+' readiness',request(base,'/ready')[0]==200)
            after=subprocess.run(['sandbox-exec','-f',str(profile),str(binary),'--preflight'],cwd=work,env=env,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=35)
            check(stage+' migrated readonly preflight exits',after.returncode==0)
            ready_report=json.loads(after.stdout)
            check(stage+' migrated catalog has no pending migrations',ready_report.get('ledger_compatible') is True and ready_report.get('pending_names')==[])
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
            restore_fixtures.append((stage,name,env,body['email'],password))
            if sdk_applications:
                if browser_dashboard:
                    if browser_scope2:
                        evidence,invoke,clear=run_sdk_applications(work,stage,base,token,request,check,clean,browser_dashboard=True,browser_scope2=True,**runtime_options)
                    else:
                        evidence,invoke,clear=run_sdk_applications(work,stage,base,token,request,check,clean,browser_dashboard=True,**runtime_options)
                    browser_pending.append((prepared,proc,invoke,clear))
                    application_evidence.append(evidence)
                else:
                    options=dict(runtime_options)
                    if dashboard_roles: options.update(role_owner=dict(email=body['email'],password=password),role_db=(cmd,dbport))
                    application_evidence.append(run_sdk_applications(work,stage,base,token,request,check,clean,**options))
                    options.clear()
        for stage,base,token in stages:
            other=next(t for s,b,t in stages if s!=stage)
            check(stage+' cross-stage bearer refusal',request(base,'/api/v1/admin/me',token=other)[0]==401)
        # Both SDK application sequences and cross-stage checks finish first.
        # Browser mutations precede quiescing/dumps; the existing restore checks
        # still complete the original 82-check SDK report afterward.
        for prepared,proc,invoke,clear in browser_pending:
            try:
                if browser_scope2:
                    catalog=lambda project,index,database='ops_'+prepared['stage']:browser_scope2_catalog(cmd,dbport,database,project,index)
                    evidence=run_browser_dashboard_scope2(browser_controller,prepared,proc,invoke,catalog)
                    persist_browser_scope2_evidence(work,evidence,digest,browser_controller)
                else:
                    evidence=run_browser_dashboard(browser_controller,prepared,proc,invoke)
                    persist_browser_stage_evidence(work,evidence,digest,browser_controller)
                browser_evidence.append(evidence)
            finally:
                clear()
        # Quiesce both synthetic stages before dumping rows and sequence state.
        for proc in processes: stop_api(proc)
        for stage,name,source_env,email,password in restore_fixtures:
            pgargs=['-h','127.0.0.1','-p',str(dbport)]
            def sql(dbname, text):
                return cmd(['psql',*pgargs,'-d',dbname,'-X','-qAt','-v','ON_ERROR_STOP=1'],input=text.encode(),label=stage+' synthetic SQL').stdout
            # Fixed synthetic rows only, never application dotenv or shared data.
            sql(name, """INSERT INTO projects(developer_id,name,slug,timezone)
                SELECT id,'Synthetic Restore Fixture','restore-fixture','UTC' FROM admins WHERE email='"""+email+"""';
              INSERT INTO db_collections(project_id,path,name)
                SELECT id,'restore_items','restore_items' FROM projects WHERE slug='restore-fixture';
              INSERT INTO db_documents(project_id,collection,doc_id,path,data,size_bytes)
                SELECT id,'restore_items','one','restore_items/one','{"value":"synthetic restore fixture","number":7}',48 FROM projects WHERE slug='restore-fixture';
              CREATE SEQUENCE synthetic_restore_sequence START 11;
              SELECT nextval('synthetic_restore_sequence');""")
            dump=work/(stage+'.synthetic.dump')
            cmd(['pg_dump',*pgargs,'--format=custom','--no-owner','--no-acl','--file',str(dump),name],label=stage+' synthetic dump')
            dump.chmod(0o600)
            check(stage+' synthetic custom backup created',dump.stat().st_size>0 and dump.read_bytes()[:5]==b'PGDMP')
            restored=name+'_restored'
            cmd(['createdb',*pgargs,'-T','template0',restored])
            cmd(['pg_restore',*pgargs,'--exit-on-error','--single-transaction','--no-owner','--no-acl','--dbname',restored,str(dump)],label=stage+' synthetic restore')
            check(stage+' isolated single-transaction restore exits',True)
            snapshots=[]
            for database_name in (name,restored):
                schema=canonical_schema(cmd(['pg_dump',*pgargs,'--schema-only','--no-owner','--no-acl',database_name],label=stage+' synthetic schema dump').stdout)
                manifest=cmd(['psql',*pgargs,'-d',database_name,'-X','-qAt','-v','ON_ERROR_STOP=1','-f',str(ROOT/'deploy/production/restore-data-manifest.sql')]).stdout
                rows=[json.loads(line) for line in manifest.splitlines() if line.strip()]
                ledger=sql(database_name,'SELECT name FROM schema_migrations ORDER BY name;')
                ownership=sql(database_name,"SELECT count(*) FROM projects p JOIN admins a ON a.id=p.developer_id WHERE p.slug='restore-fixture' AND a.email='"+email+"';")
                snapshots.append((schema,manifest,rows,ledger,ownership))
            original,copy=snapshots
            check(stage+' restored canonical schema matches',original[0]==copy[0])
            tables=lambda rows:[row for row in rows if row[0]=='table']
            sequences=lambda rows:[row for row in rows if row[0]=='sequence']
            check(stage+' restored table counts and row hashes match',bool(tables(original[2])) and tables(original[2])==tables(copy[2]))
            check(stage+' restored sequence state matches',sequences(original[2])==sequences(copy[2]) and any(row[2]=='synthetic_restore_sequence' and row[3:]==[11,True] for row in copy[2]))
            check(stage+' restored migration ledger matches',bool(original[3].strip()) and original[3]==copy[3])
            check(stage+' restored project ownership matches',original[4].strip()==b'1' and copy[4].strip()==b'1')
            restored_env=dict(source_env,DATABASE_URL=migrate_disposable(stage,restored),PORT=str(port()))
            restored_env.pop('SUPERSO_INDEX_WORKER_SOCKET',None)
            if sdk_applications: restored_env['SUPERSO_BACKGROUND_WORKERS']='none'
            before=subprocess.run(['sandbox-exec','-f',str(profile),str(binary),'--preflight'],cwd=work,env=restored_env,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=35)
            check(stage+' restored same-binary readonly preflight exits',before.returncode==0)
            restored_report=json.loads(before.stdout)
            check(stage+' restored readonly catalog has no pending migrations',restored_report.get('capability')=='SUPERSO_STAGE_PREFLIGHT_READONLY_V1' and restored_report.get('ledger_compatible') is True and restored_report.get('pending_names')==[])
            log=open(work/(stage+'_restored.log'),'wb');logs.append(log)
            proc=subprocess.Popen(['sandbox-exec','-f',str(profile),str(binary)],cwd=work,env=restored_env,stdout=log,stderr=log);processes.append(proc)
            base='http://127.0.0.1:'+restored_env['PORT']
            for _ in range(100):
                if proc.poll() is not None: raise RuntimeError(stage+' restored API startup failed')
                try:
                    if request(base,'/ready')[0]==200: break
                except (OSError,ValueError): pass
                time.sleep(.1)
            else: raise RuntimeError(stage+' restored readiness timeout')
            check(stage+' restored same-binary health',request(base,'/health')[0]==200)
            status,response,_=request(base,'/api/v1/admin/login','POST',{'email':email,'password':password})
            check(stage+' restored synthetic owner login',status==200)
            restored_token=response['data']['token']
            check(stage+' restored protected owner session',request(base,'/api/v1/admin/me',token=restored_token)[0]==200)
            stop_api(proc)
            restore_evidence.append({'stage':stage,'scope':'synthetic logical backup and isolated restore only',
                'dump_sha256':hashlib.sha256(dump.read_bytes()).hexdigest(),
                'schema_sha256':hashlib.sha256(copy[0]).hexdigest(),
                'data_manifest_sha256':hashlib.sha256(copy[1]).hexdigest(),
                'table_count':len(tables(copy[2])),'sequence_count':len(sequences(copy[2]))})
        # Source artifact identity is the same binary for both isolated stages.
        report={'scope':'disposable local API stages, synthetic identities; no shared stage access','binary_sha256':digest,'checks':results,'passed':len(results),'network':'sandbox-exec localhost-only API networking','provider_credentials':'none','worker_selection':'none for isolated API startup; not a live-worker acceptance result','readonly_preflight':'same binary before and after synthetic migrations','work':str(work.relative_to(ROOT)),'synthetic_backup_restore':restore_evidence}
        if sdk_applications:
            if any(application_evidence[0][key] != application_evidence[1][key]
                   for key in ('dart_package', 'npm_artifact_sha256')):
                raise RuntimeError('SDK candidate changed between disposable stages')
            report['sdk_applications']=application_evidence
            report['worker_selection']='management only for application phase; none for restored smoke'
        if browser_dashboard:
            report['browser_dashboard']=browser_evidence
            report['browser_passed']=sum(item['passed'] for item in browser_evidence)
        if browser_scope2:
            # Each component was validated including synchronous auth-Save SDK
            # proof before ACK, reset/default/catalog proof, and owned cleanup.
            report.update({'browser_scope_version':2,'scope2_acceptance_complete':True,'open_requirements':[]})
        (work/'result.json').write_text(json.dumps(report,indent=2)+'\n')
        print(json.dumps(report))
    except Exception as error:
        if sdk_applications:
            category=str(error) if isinstance(error,RuntimeError) else 'synthetic SDK qualification failed; no payload retained'
            failure={'scope':'synthetic SDK application qualification only','binary_sha256':digest,'category':category,'completed_checks':len(results),'provider_credentials':'none'}
            failure_path=work/'sdk-failure.json';failure_path.write_text(json.dumps(failure,indent=2)+'\n');failure_path.chmod(0o600)
        raise
    finally:
        browser_clear_failed=False
        for _,_,_,clear in browser_pending:
            try: clear()
            except BaseException: browser_clear_failed=True
        for proc in reversed(processes):
            stop_api(proc)
        for log in logs: log.close()
        if started: subprocess.run(['pg_ctl','-D',str(work/'pg'),'-m','immediate','-w','stop'],env=clean,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL,timeout=30)
        # Logs can contain synthetic identity/session details. Retain result and
        # source artifact identity only; remove synthetic DB/logs after stop.
        for item in ('pg','postgres.log','development.log','staging.log','development_restored.log','staging_restored.log','development.synthetic.dump','staging.synthetic.dump'):
            p=work/item
            if p.is_dir(): shutil.rmtree(p)
            elif p.exists(): p.unlink()
        if browser_clear_failed: raise RuntimeError('browser private continuation cleanup failed')

def parse_arguments(argv=None):
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--sdk-applications',action='store_true',help='opt in to synthetic full-main official SDK applications; no shared-stage proof')
    parser.add_argument('--browser-dashboard',action='store_true',help='opt in to private synthetic Rules UI after SDK applications; separate runtime approval required')
    parser.add_argument('--browser-dashboard-scope2',dest='browser_scope2',action='store_true',help='opt in to synthetic Rules/index/policy UI with synchronous official SDK phase proofs; separate runtime approval required')
    parser.add_argument('--published-runtime-070', action='store_true', help='verify pinned published application SDKs against both disposable stages')
    parser.add_argument('--fresh-applications', action='store_true', help='run independently authored apps in isolated candidate SDK projects')
    parser.add_argument('--dashboard-roles',action='store_true',help='synthetic browser roles and SDK checks in disposable local stages')
    args=parser.parse_args(argv)
    if args.dashboard_roles and (not args.sdk_applications or args.browser_dashboard or args.browser_scope2 or args.published_runtime_070 or args.fresh_applications):
        parser.error('--dashboard-roles requires --sdk-applications alone')
    if args.fresh_applications and (not args.sdk_applications or args.browser_dashboard or args.browser_scope2 or args.published_runtime_070):
        parser.error('--fresh-applications requires --sdk-applications alone')
    if args.published_runtime_070 and not args.sdk_applications:
        parser.error('--published-runtime-070 requires --sdk-applications')
    if args.browser_dashboard and not args.sdk_applications:
        parser.error('--browser-dashboard requires --sdk-applications')
    if args.browser_scope2 and (not args.sdk_applications or args.browser_dashboard):
        parser.error('--browser-dashboard-scope2 requires --sdk-applications and excludes --browser-dashboard')
    return args

if __name__=='__main__':
    args=parse_arguments()
    try: qualify(args.sdk_applications,args.browser_dashboard,args.browser_scope2,args.published_runtime_070,args.fresh_applications,args.dashboard_roles)
    except Exception as e:
        # Never echo subprocess arguments/environment or HTTP payloads.
        print(json.dumps({'success':False,'error':type(e).__name__,'message':str(e) if isinstance(e,RuntimeError) else 'local qualification failed; no payload logged'}));raise SystemExit(1)
