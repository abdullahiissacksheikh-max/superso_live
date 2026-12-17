import base64, hashlib, json, re, secrets, shutil, subprocess, uuid
from pathlib import Path

ROOT = Path(__file__).resolve().parents[4]

def observe_storage(call, request, base, prefix, owner, check):
    key = call(prefix + '/api-keys', 'fixture application key', 'POST', {
        'name': 'storage fixture', 'permissions': ['write'], 'allowed_domains': [],
        'allowed_ips': [], 'expires_in': 'never', 'trusted_server': False,
    }, owner, expected=201)
    check('storage key is public', key['api_key']['trusted_server'] is False)

    def transition(previous, target):
        modes = call(prefix + '/security/modes?versioned=1', 'mode snapshot', token=owner)
        storage = modes['storage']
        check('storage starting mode ' + previous, storage['mode'] == previous)
        call(prefix + '/security/modes/storage', 'storage transition', 'PUT',
             {'mode': target}, owner, {'If-Match': '"' + str(storage['version']) + '"'})

    def bucket(name):
        return request(base, '/v1/storage/buckets', 'POST',
                       {'name': name, 'provider': 'local', 'visibility': 'private'},
                       None, {'X-API-Key': key['plain_key']})

    transition('enforced', 'report_only')
    status, body, headers = bucket('observed')
    check('report-only allowed private bucket creation', status == 201 and body.get('success') is True)
    check('storage decision reported', headers.get('X-Superso-Policy') == 'would-deny storage.manage')
    transition('report_only', 'enforced')
    status, body, _ = bucket('enforced')
    check('enforced storage rejected the same operation',
          status == 403 and body.get('error', {}).get('code') == 'POLICY_DENIED')


def compare(work, stage, base, super_token, request, check, clean, cmd, dbport, sdk_child_environment):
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
        scopes=['security.read']
        verifier=secrets.token_urlsafe(48);challenge=base64.urlsafe_b64encode(hashlib.sha256(verifier.encode()).digest()).decode().rstrip('=')
        pending=call('/v1/management/authorizations','PKCE start','POST',{'project_id':pid,'requested_scopes':scopes,'client_label':'synthetic SDK application','code_challenge':challenge},expected=202)
        call(prefix+'/management/authorizations/'+pending['authorization_id']+'/confirm','separate owner device confirmation','POST',{'user_code':pending['user_code'],'scopes':scopes,'ttl_seconds':900,'decision':'approve'},owner_token)
        grant=call('/v1/management/token','PKCE complete','POST',{'grant_type':'device','device_code':pending['device_code'],'code_verifier':verifier})
        if grant.get('project_id')!=pid: raise RuntimeError('SDK grant project mismatch')
        expected = [{'policy':'storage.write','count':7}] if label=='node' else []
        if expected:
            cmd(['psql','-h','127.0.0.1','-p',str(dbport),'-d','ops_development','-X','-qAt','-v','ON_ERROR_STOP=1','-v','project='+str(uuid.UUID(pid))],
                input=b"INSERT INTO project_policy_would_deny(project_id,policy,day,count) VALUES (:'project','storage.write',(now() at time zone 'UTC')::date,7);")
            observe_storage(call, request, base, prefix, owner_token, check)
            expected.insert(0, {'policy': 'storage.manage', 'count': 1})
        owner_view=call(prefix+'/security/would-deny','owner dashboard aggregates',token=owner_token)
        if owner_view['policies'] != expected:
            raise RuntimeError('owner dashboard and fixture counters differ')
        package = ROOT / '.run/prog22-summary-typed/consumer'
        folder = work / ('consumer-' + label)
        folder.mkdir(mode=0o700)
        (folder / 'node_modules').symlink_to(package / 'node_modules', target_is_directory=True)
        for sdk in ('node','dart'):
            source=ROOT/'local/engineering-tools/fixtures/would-deny-summary'/('consumer.mjs' if sdk=='node' else 'consumer.dart')
            shutil.copyfile(source,folder/('convergence.mjs' if sdk=='node' else 'convergence.dart'))
            command=['node','convergence.mjs'] if sdk=='node' else ['dart','--packages=' + str(package / 'package_config.json'),'convergence.dart']
            result=subprocess.run(['sandbox-exec','-f',str(work/'network.sb'),*command],cwd=folder,env=sdk_child_environment(clean),input=json.dumps({'base':base+'/v1','project':pid,'grant':grant['access_token']}).encode(),capture_output=True,timeout=45)
            if result.returncode or json.loads(result.stdout)!=owner_view['policies']:raise RuntimeError('SDK and owner counters differ')
            check(('seeded' if expected else 'control')+' '+sdk+' equals dashboard',True)
    return {}
