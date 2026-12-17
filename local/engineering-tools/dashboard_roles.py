"""Opt-in browser qualification, only from the disposable stage fixture."""
import json
from pathlib import Path
import re
import shutil
import subprocess

ROOT = Path(__file__).resolve().parents[2]
CHECKS = ('guest', 'owner', 'node-admin', 'node-foreign', 'node-rules', 'node-index', 'node-functions', 'node-storage-lifecycle', 'node-services',
          'dart-admin', 'dart-foreign', 'dart-rules', 'dart-index', 'dart-functions', 'dart-storage-lifecycle', 'dart-services', 'developer-policy')


def verify(work, stage, base, clean, owner, developers, check, approval=None, drafts=False):
    if (stage not in ('development', 'staging') or not re.fullmatch(r'http://127\.0\.0\.1:[0-9]{1,5}', base)
            or work.resolve().parent != ROOT / '.run/ops-readiness/stages'
            or owner['email'] != stage + '@example.invalid'
            or [p['label'] for p in developers] != ['node', 'dart']
            or len({p['project'] for p in developers}) != 2
            or not all(re.fullmatch(r'sdk-[a-f0-9]{12}@example\.invalid', p['email']) for p in developers)):
        raise RuntimeError('invalid synthetic browser scope')
    checks = CHECKS
    payload = dict(owner=owner, developers=developers)
    if drafts:
        payload['drafts'] = True
        checks = tuple(p['label']+'-draft-'+phase for p in developers for phase in ('start','submit','saved','isolated','opened','filled','status-200','updated','conflict','activation-denied','configuration','revision','payment-created','payment-preserved','payment-disabled'))
    if approval:
        matches = [p for p in developers if (p['project'], p['label']) == (approval['project'], approval['label'])]
        if len(matches) != 1:
            raise RuntimeError('unknown fixture plan owner')
        payload = dict(approval=approval, identity=matches[0])
        checks = (approval['label']+'-leave', approval['label']+'-confirm')
    app = work / 'role-ui'
    runner = work / 'role-browser'
    profile = ['sandbox-exec', '-f', str(work/'network.sb')]
    try:
        if not app.exists():
            runner.mkdir(mode=0o700)
            for name in ('package.json', 'package-lock.json', 'verify.mjs'):
                shutil.copyfile(ROOT/'frontend/tests/dashboard-roles'/name, runner/name)
            subprocess.run(profile+['npm','ci','--offline','--ignore-scripts','--no-audit','--no-fund'],
                           cwd=runner, env=clean, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL,
                           check=True, timeout=60)
            app.mkdir(mode=0o700)
            source = ROOT/'frontend'
            for name in ('src', 'public'):
                shutil.copytree(source/name, app/name)
            for name in ('index.html', 'vite.config.ts', 'package.json', 'tsconfig.json',
                         'tsconfig.node.json', 'tsconfig.app.json'):
                shutil.copyfile(source/name, app/name)
            (app/'node_modules').symlink_to(source/'node_modules', target_is_directory=True)
            subprocess.run(profile+['npm', 'run', 'build'], cwd=app,
                           env=dict(clean, VITE_API_URL='/api/v1', VITE_FUNCTIONS_ENABLED='true'),
                           stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL, check=True, timeout=120)
        # Chrome creates a private Unix singleton socket. TCP remains loopback-only.
        browser_profile = (work/'network.sb').read_text()+'(allow network* (local unix-socket) (remote unix-socket))'
        result = subprocess.run(['sandbox-exec','-p',browser_profile,'node', str(runner/'verify.mjs')],
                                cwd=app, env=clean, input=json.dumps(dict(base=base, stage=stage,
                                **payload)).encode(), timeout=140,
                                stdout=subprocess.PIPE, stderr=subprocess.DEVNULL)
    except (OSError, subprocess.SubprocessError):
        raise RuntimeError('isolated dashboard tooling failed') from None
    completed = result.stdout.splitlines()
    for index, step in enumerate(checks):
        if len(completed)>index and re.fullmatch(rb'(node|dart)-draft-(status-[0-9]{3}|screen-[0-6])',completed[index]) and completed[index]!=step.encode():
            raise RuntimeError('unexpected fixture response '+completed[index].decode())
        check(stage+' dashboard '+step, len(completed)>index and completed[index] == step.encode())
    check(stage+' dashboard completed without page errors', result.returncode == 0 and len(completed)==len(checks))


def dart_role_probe(source):
    marker = "  if(p['probe']!=null)"
    if source.count(marker) != 1:
        raise RuntimeError('unknown Dart fixture')
    return source.replace(marker, """  if(p['probe']=='browser_rules'){
   phase='browser_rules';
   final collection=p['shared'] as String,id=p['shared_doc'] as String;
   final before=(await owner.database.documents.get(collection,id)).data;
   check(before.data['title']=='stable_value'&&before.data['body']=='after');
   await denied(()=>owner.database.documents.update(collection,id,{'body':'forbidden_browser_write'}),[403]);
   final guest=Superso(baseUrl:base,apiKey:key);
   await denied(()=>guest.database.documents.get(collection,id),[403]);
   final after=(await owner.database.documents.get(collection,id)).data;
   check(before.id==after.id&&before.version==after.version&&before.updatedAt==after.updatedAt&&jsonEncode(before.data)==jsonEncode(after.data));
   emit({'event':'runtime_done','browser_rules':{'authenticated_get':true,'update403':true,'guest_get403':true,'document_unchanged':true}});
  }else if(p['probe']!=null)""")


def verify_effect(runtime, accounts, role_documents, stage, check):
    expected = {'event': 'runtime_done', 'browser_rules': {
        'authenticated_get': True, 'update403': True, 'guest_get403': True, 'document_unchanged': True}}
    for account, other in (accounts, accounts[::-1]):
        label = account['label']
        probe = runtime(account, other, role_documents[label], 'browser_rules')
        check(stage+' '+label+' SDK after browser rule activation: authenticated read, update denied, guest denied, unchanged',
              probe == expected and all(value is True for value in probe['browser_rules'].values()))

def verify_boundaries(request, base, stage, accounts, check):
    for account, other in (accounts, accounts[::-1]):
        prefix = stage + ' ' + account['label']
        check(prefix+' developer denied administrator inventory',
              request(base, '/api/v1/admin/developers/', token=account['owner_token'])[0] == 403)
        path = '/api/v1/projects/' + other['project'] + '/database/rules'
        collection = other['label'] + '_shared'
        def read():
            status, body, _ = request(base, path+'/collection/'+collection, token=other['owner_token'])
            if status != 200 or body.get('success') is not True:
                raise RuntimeError('role fixture policy unavailable')
            return body['data']
        before = read()
        status, body, _ = request(base, path, 'PUT', {'collection': collection, 'rules': {'read': False, 'write': False}},
                                  account['owner_token'], {'If-Match': '"'+before['head_revision']+'"'})
        check(prefix+' foreign mutation rejected without changing rules',
              status in (403, 404) and body.get('success') is False and before == read())


def verify_drafts(work, stage, base, clean, owner, developers, check, cmd, port):
    """Synthetic registry metadata in the owned cluster, never a worker qualification."""
    if stage not in ('development','staging') or work.resolve().parent != ROOT / '.run/ops-readiness/stages':
        raise RuntimeError('unexpected draft fixture')
    def query(sql):
        return cmd(['psql','-XAtq','-v','ON_ERROR_STOP=1','-h','127.0.0.1','-p',str(port),
                    '-d','ops_'+stage,'-c',sql]).stdout.decode().strip()
    check(stage+' draft private database', Path(query('SHOW data_directory')).resolve() == (work/'pg').resolve())
    query("""INSERT INTO functions_runtimes(runtime_key,language,toolchain_version,image_digest,
             adapter_digest,os,arch,protocol,capabilities,status,family)
             VALUES('browser-fixture','javascript','fixture',repeat('a',64),repeat('b',64),
             'linux','arm64','superso.functions/1','{}','qualified','node')""")
    # Disposable witness records a boolean only. No encrypted material leaves PostgreSQL.
    query("""CREATE TABLE fixture_payment_preserved (project_id uuid PRIMARY KEY, preserved boolean);
             CREATE FUNCTION fixture_observe_payment() RETURNS trigger LANGUAGE plpgsql AS $$
             BEGIN
               INSERT INTO fixture_payment_preserved VALUES
                 (NEW.project_id, length(OLD.api_key_encrypted)>36 AND OLD.api_key_encrypted=NEW.api_key_encrypted);
               RETURN NEW;
             END $$;
             CREATE TRIGGER fixture_verify_payment AFTER UPDATE ON payment_gateways
             FOR EACH ROW WHEN (OLD.api_user_id IS DISTINCT FROM NEW.api_user_id)
             EXECUTE FUNCTION fixture_observe_payment()""")
    # The observer is added after migration and runs as the application role.
    # Give it INSERT alone on this disposable boolean witness.
    runtime={'development':'superso_dev_local','staging':'superso_stage_local'}[stage]
    query('GRANT INSERT ON fixture_payment_preserved TO '+runtime)
    verify(work,stage,base,clean,owner,developers,check,drafts=True)
    configs=query("""SELECT c.project_id,c.revision,c.environment_variables->>'CLIENT_CASE'
                      FROM functions_configurations c JOIN functions_functions f ON f.id=c.function_id
                      WHERE f.project_id=c.project_id AND f.state='draft' AND NOT f.enabled""")
    check(stage+' isolated configuration revisions',sorted(configs.splitlines())==
          sorted(p['project']+'|1|'+p['label'] for p in developers))
    payments=query("""SELECT project_id,merchant_uid FROM payment_gateways
                      JOIN fixture_payment_preserved USING(project_id)
                      WHERE preserved AND gateway='waafipay' AND status='inactive'
                      AND environment='sandbox' AND api_user_id='3030303'""")
    check(stage+' disabled sandbox gateways preserve encrypted fixture',sorted(payments.splitlines())==
          sorted(p['project']+'|M'+n for p,n in zip(developers,['1010101','2020202'])))
    rows=query("""SELECT project_id,name,description,state,enabled FROM functions_functions f
                  JOIN functions_runtimes r ON r.id=f.runtime_id WHERE r.runtime_key='browser-fixture'""")
    want=sorted('|'.join([p['project'],'draft-'+p['label'],stage+' reviewed','draft','f']) for p in developers)
    check(stage+' two isolated persisted drafts', sorted(rows.splitlines()) == want)
