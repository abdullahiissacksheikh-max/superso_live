"""Schema comparison stays limited to the established PostgreSQL16 rendering."""
import importlib.util
import ast
import contextlib
import hashlib
import io
import json
import os
import pathlib
import tempfile
import types
from unittest import mock
import unittest

SCRIPT = pathlib.Path(__file__).resolve().parents[1] / 'qualify-stages.py'
ORIGINAL_CHECK_COUNT = 31
ORIGINAL_CHECK_SHA = '2efa8ae2881d3544eb29a358abdcca7bcf2faf900dd2a50dad70d98bd5c109ce'
ORIGINAL_DART_SHA = 'c9cab7bd7d8f683a40f8b1159ec6cc5e30fa5dbdd474e2847aa8940f8acf89fe'
spec = importlib.util.spec_from_file_location('synthetic_stage_qualifier', SCRIPT)
qualifier = importlib.util.module_from_spec(spec)
spec.loader.exec_module(qualifier)


class SchemaComparisonTests(unittest.TestCase):
    def test_exact_functions_between_reparse_preserves_bounds(self):
        source = b'    CONSTRAINT functions_c205 CHECK ((((max_concurrency >= 1) AND (max_concurrency <= 4)) AND ((max_queue >= 1) AND (max_queue <= 100)) AND ((max_storage_bytes >= 1048576) AND (max_storage_bytes <= 1073741824))))'
        restored = source.replace(b"((max_concurrency >= 1) AND (max_concurrency <= 4))",
                                  b"(max_concurrency >= 1) AND (max_concurrency <= 4)")
        self.assertEqual(qualifier.canonical_schema(source), qualifier.canonical_schema(restored))
        for drift in (restored.replace(b"<= 4", b"<= 5"), restored.replace(b" AND ", b" OR ", 1)):
            self.assertNotEqual(qualifier.canonical_schema(source), qualifier.canonical_schema(drift))

    def test_known_reparse_and_dump_guard_tokens_compare_equal(self):
        source = b"\\restrict source-token\nCHECK (status = ANY ((ARRAY['active'::character varying, 'archived'::character varying])::text[]));\n\\unrestrict source-token\n"
        restored = b"\\restrict restored-token\nCHECK (status = ANY (ARRAY[('active'::character varying)::text, ('archived'::character varying)::text]));\n\\unrestrict restored-token\n"
        self.assertEqual(qualifier.canonical_schema(source), qualifier.canonical_schema(restored))

    def test_unrelated_schema_changes_are_not_normalized_away(self):
        source = b"CREATE TABLE fixture(id uuid NOT NULL, amount integer);\nCHECK (status = ANY ((ARRAY['active'::character varying])::text[]));\n"
        for changed in (source.replace(b'NOT NULL', b'NULL'), source.replace(b'amount integer', b'amount bigint'), source.replace(b"'active'", b"'archived'"), source + b'CREATE INDEX extra ON fixture(id);\n'):
            with self.subTest(change=changed):
                self.assertNotEqual(qualifier.canonical_schema(source), qualifier.canonical_schema(changed))


class FixtureEnvironmentTests(unittest.TestCase):
    def test_postgres_paths_are_private_absent_and_ambient_authority_is_dropped(self):
        qualifier.FIXTURES.mkdir(parents=True, exist_ok=True)
        with tempfile.TemporaryDirectory(prefix='env-only-', dir=qualifier.FIXTURES) as directory:
            work = pathlib.Path(directory)
            work.chmod(0o700)
            ambient = {'PATH': 'synthetic-path', 'HOME': '/synthetic-home-not-read',
                       'TMPDIR': str(work), 'PGPASSFILE': '/forbidden/.pgpass',
                       'PGSERVICEFILE': '/forbidden/.pg_service.conf',
                       'PGSYSCONFDIR': '/forbidden/system', 'PGPASSWORD': 'must-not-pass',
                       'PGSERVICE': 'must-not-pass', 'PGOPTIONS': 'must-not-pass',
                       'DATABASE_URL': 'must-not-pass', 'INFISICAL_TOKEN': 'must-not-pass'}
            with mock.patch.dict(qualifier.os.environ, ambient, clear=True), \
                 mock.patch.object(pathlib.Path, 'read_text', side_effect=AssertionError('no file reads')), \
                 mock.patch.object(pathlib.Path, 'read_bytes', side_effect=AssertionError('no file reads')), \
                 mock.patch.object(qualifier.subprocess, 'run', side_effect=AssertionError('no command execution')):
                before = dict(qualifier.os.environ)
                clean = qualifier.fixture_environment(work)
                self.assertEqual(dict(qualifier.os.environ), before)
            self.assertEqual(clean['HOME'], ambient['HOME'])
            self.assertEqual(clean['PATH'], ambient['PATH'])
            self.assertEqual(clean['TMPDIR'], str(work))
            self.assertEqual(clean['PGUSER'], 'postgres')
            self.assertEqual(clean['GOPROXY'], 'off')
            self.assertEqual(clean['GOFLAGS'], '-mod=readonly')
            for key in ('PGPASSFILE', 'PGSERVICEFILE', 'PGSYSCONFDIR'):
                path = pathlib.Path(clean[key])
                self.assertEqual(path.parent, work)
                self.assertFalse(path.exists())
                self.assertFalse(path.is_symlink())
                self.assertNotEqual(clean[key], ambient[key])
            for key in ('PGPASSWORD', 'PGSERVICE', 'PGOPTIONS', 'DATABASE_URL', 'INFISICAL_TOKEN'):
                self.assertNotIn(key, clean)

    def test_reserved_pg_configuration_paths_fail_closed_if_not_absent(self):
        qualifier.FIXTURES.mkdir(parents=True, exist_ok=True)
        for name in ('absent-pgpass', 'absent-pgservice.conf', 'absent-pg-system-config'):
            with self.subTest(path=name), tempfile.TemporaryDirectory(prefix='env-only-', dir=qualifier.FIXTURES) as directory:
                work = pathlib.Path(directory)
                (work / name).write_text('synthetic')
                with self.assertRaisesRegex(RuntimeError, 'must be absent'):
                    qualifier.fixture_environment(work)
        with tempfile.TemporaryDirectory(prefix='env-only-', dir=qualifier.FIXTURES) as directory:
            work = pathlib.Path(directory)
            (work / 'absent-pgpass').symlink_to(work / 'missing-target')
            with self.assertRaisesRegex(RuntimeError, 'must be absent'):
                qualifier.fixture_environment(work)


class SDKApplicationBoundaryTests(unittest.TestCase):
    def test_opt_in_workers_and_environment_never_inherit_authority(self):
        self.assertEqual(qualifier.sdk_worker_selection(False), 'none')
        self.assertEqual(qualifier.sdk_worker_selection(True), 'management')
        clean={'PATH':'synthetic','HOME':'synthetic','JWT_SECRET':'must-not-pass','DATABASE_URL':'must-not-pass','SUPERSO_BACKGROUND_WORKERS':'all','INFISICAL_TOKEN':'must-not-pass'}
        tooling=qualifier.sdk_child_environment(clean)
        for forbidden in ('JWT_SECRET','DATABASE_URL','SUPERSO_BACKGROUND_WORKERS','INFISICAL_TOKEN','SUPERSO_API_KEY'):
            self.assertNotIn(forbidden,tooling)
        runtime=qualifier.sdk_child_environment(clean,'http://127.0.0.1:1/v1','synthetic-public-key')
        self.assertEqual(runtime['SUPERSO_BASE_URL'],'http://127.0.0.1:1/v1')
        self.assertEqual(runtime['SUPERSO_API_KEY'],'synthetic-public-key')

    def test_owner_approvals_bind_known_scope_and_action(self):
        project='11111111-1111-4111-8111-111111111111'
        resource='22222222-2222-4222-8222-222222222222'
        paths=['node_private','node_shared','node_roles']
        plan={'project_id':project,'status':'prepared','commands':[{'id':'collection-'+str(__import__('uuid').uuid5(__import__('uuid').UUID(project),'superso:managed-collection:v1:'+path)),'method':'POST','route':'/database/collections','spec':{'path':path}} for i,path in enumerate(paths)]}
        self.assertTrue(qualifier.known_sdk_plan(plan,project,paths,'initial'))
        self.assertFalse(qualifier.known_sdk_plan(plan,'other-project',paths,'initial'))
        plan['commands'][0]['spec']['path']='unrelated'
        self.assertFalse(qualifier.known_sdk_plan(plan,project,paths,'initial'))
        plan['commands']=[{'method':'DELETE','route':'/database/collections/'+resource,'spec':{'mode':'soft_delete','confirmation_name':paths[1]}}]
        self.assertFalse(qualifier.known_sdk_plan(plan,project,paths,'delete'))
        self.assertTrue(qualifier.known_sdk_plan(plan,project,paths,'delete',resource))
        self.assertFalse(qualifier.known_sdk_plan(plan,project,paths,'restore',resource))
        plan['commands']=[{'method':'PUT','route':'/security/enforcement','spec':{'services':{'ai':'report_only'}}}]
        self.assertFalse(qualifier.known_sdk_plan(plan,project,paths,'initial'))

    def test_fixture_policy_cannot_approve_public_or_unrelated_rules(self):
        project='fixture-project';resource='fixture-resource';paths=['a','b','roles']
        plan={'project_id':project,'status':'prepared','commands':[{'method':'PUT','route':'/database/rules/'+resource+'/draft','spec':{'rules':{'read':True,'write':'auth'}}}]}
        self.assertFalse(qualifier.known_sdk_plan(plan,project,paths,'initial'))
        plan['commands'][0]['spec']['rules']['read']='auth'
        self.assertTrue(qualifier.known_sdk_plan(plan,project,paths,'after_restore',resource))
        self.assertFalse(qualifier.known_sdk_plan(plan,project,paths,'after_restore','different'))

    def test_initial_approval_rejects_unbound_rules_and_indexes(self):
        import copy, uuid
        project='11111111-1111-4111-8111-111111111111';paths=['private','shared','roles']
        ids=[str(uuid.uuid5(uuid.UUID(project),'superso:managed-collection:v1:'+path))for path in paths]
        commands=[{'id':'collection-'+identifier,'method':'POST','route':'/database/collections','spec':{'path':path}}for identifier,path in zip(ids,paths)]
        rules={'method':'PUT','route':'/database/rules/'+ids[0]+'/draft','spec':{'rules':{'read':'owner','write':'auth'}}}
        index={'method':'POST','route':'/database/indexes','spec':{'collection_id':ids[1],'name':'unique_title','index_type':'unique','fields':[{'field':'title','type':'string','order':'asc'}]}}
        plan={'project_id':project,'status':'prepared','commands':commands+[rules,index]}
        self.assertTrue(qualifier.known_sdk_plan(plan,project,paths,'initial'))
        forged=copy.deepcopy(plan)
        foreign=[str(uuid.UUID(int=n))for n in (1,2,3)]
        for command,identifier in zip(forged['commands'],foreign):command['id']='collection-'+identifier
        forged['commands'][-2]['route']='/database/rules/'+foreign[0]+'/draft'
        forged['commands'][-1]['spec']['collection_id']=foreign[1]
        self.assertFalse(qualifier.known_sdk_plan(forged,project,paths,'initial'))
        for scope in ('_default',str(uuid.UUID(int=99))):
            changed=copy.deepcopy(plan);changed['commands'][-2]['route']='/database/rules/'+scope+'/draft'
            self.assertFalse(qualifier.known_sdk_plan(changed,project,paths,'initial'))
        for key,value in (('collection_id',ids[0]),('name','unrelated'),('index_type','single_field'),('fields',[{'field':'other','type':'number','order':'desc'}])):
            changed=copy.deepcopy(plan);changed['commands'][-1]['spec'][key]=value
            self.assertFalse(qualifier.known_sdk_plan(changed,project,paths,'initial'))
        for identifier in ('collection-invalid','collection-'+ids[0].upper(),'unprefixed-'+ids[0]):
            changed=copy.deepcopy(plan);changed['commands'][1]['id']=identifier
            self.assertFalse(qualifier.known_sdk_plan(changed,project,paths,'initial'))
        changed=copy.deepcopy(plan);changed['commands'][1]['spec']['path']='unrelated'
        self.assertFalse(qualifier.known_sdk_plan(changed,project,paths,'initial'))

    def test_owner_confirmation_order_rejects_repeats_and_skips(self):
        sequence=['initial','delete','restore','after_restore']
        for count,purpose in enumerate(sequence):
            self.assertTrue(qualifier.next_sdk_purpose(sequence[:count],purpose))
            for wrong in sequence:
                if wrong!=purpose:self.assertFalse(qualifier.next_sdk_purpose(sequence[:count],wrong))
        self.assertFalse(qualifier.next_sdk_purpose(sequence,'initial'))
        self.assertFalse(qualifier.next_sdk_purpose(['delete'],'restore'))

    def test_provider_inventory_accepts_only_documented_empty_placeholders(self):
        placeholder={'id':'00000000-0000-0000-0000-000000000000','enabled':False,'config':{}}
        self.assertTrue(qualifier.sdk_provider_free('integrations',{'integrations':[placeholder]}))
        self.assertTrue(qualifier.sdk_provider_free('webhooks',[]))
        for changed in ({**placeholder,'enabled':True},{**placeholder,'id':'stored-record'},{**placeholder,'config':{'from_email':'synthetic'}}):
            self.assertFalse(qualifier.sdk_provider_free('integrations',{'integrations':[changed]}))
        self.assertFalse(qualifier.sdk_provider_free('integrations',[]))
        self.assertFalse(qualifier.sdk_provider_free('webhooks',[{'enabled':False}]))

class BrowserDashboardBoundaryTests(unittest.TestCase):
    project='11111111-1111-4111-8111-111111111111'

    def login(self):
        return {'generatedEmail':'private-browser-canary@example.invalid','currentPassword':'private-browser-password-canary-123','projectId':self.project,'collectionPath':'node_shared'}

    def test_flag_requires_sdk_before_any_fixture_or_controller_action(self):
        self.assertFalse(qualifier.parse_arguments([]).browser_dashboard)
        self.assertFalse(qualifier.parse_arguments([]).sdk_applications)
        args=qualifier.parse_arguments(['--sdk-applications','--browser-dashboard'])
        self.assertTrue(args.sdk_applications and args.browser_dashboard)
        with contextlib.redirect_stderr(io.StringIO()),self.assertRaises(SystemExit):
            qualifier.parse_arguments(['--browser-dashboard'])
        with mock.patch.object(qualifier,'load_browser_controller',side_effect=AssertionError('no controller load')),mock.patch.object(pathlib.Path,'mkdir',side_effect=AssertionError('no fixture writes')):
            with self.assertRaisesRegex(RuntimeError,'requires --sdk-applications'):
                qualifier.qualify(browser_dashboard=True)

    def test_sdk_default_report_and_exception_clear_private_capture(self):
        evidence={'scope':'original SDK report'}
        with mock.patch.object(qualifier,'_run_sdk_applications',return_value=evidence) as run:
            self.assertIs(qualifier.run_sdk_applications(None,None,None,None,None,None,None),evidence)
            self.assertIsNone(run.call_args.args[-1])
        captured=[]
        def failed(*args):
            args[-1].update(self.login());captured.append(args[-1]);raise RuntimeError('fixed setup failure')
        with mock.patch.object(qualifier,'_run_sdk_applications',side_effect=failed):
            with self.assertRaisesRegex(RuntimeError,'fixed setup failure'):
                qualifier.run_sdk_applications(None,None,None,None,None,None,None,browser_dashboard=True)
        self.assertEqual(captured,[{}])

    def test_seed_removes_every_override_and_quotes_observed_CAS(self):
        initial={'collection':'node_shared','head_revision':'9007199254740993'}
        saved={'collection':'node_shared','head_revision':'9007199254740994','draft_revision':'8','rules':{'read':False,'write':False}}
        live={**saved,'head_revision':'9007199254740995','live_revision':'8','live_rules':saved['rules'],'is_deployed':True}
        call=mock.Mock(side_effect=[initial,saved,None,live])
        result=qualifier.seed_browser_rules(call,{'project':self.project,'owner_token':'parent-only-owner-canary'})
        self.assertEqual(result,{'head':'9007199254740995','draft':'8','live':'8'})
        self.assertEqual(list(call.call_args_list[1].args[2:]),['PUT',{'collection':'node_shared','rules':{'read':False,'write':False}},'parent-only-owner-canary',{'If-Match':'"9007199254740993"'}])
        self.assertEqual(list(call.call_args_list[2].args[2:]),['POST',{'collection':'node_shared'},'parent-only-owner-canary',{'If-Match':'"9007199254740994"'}])
        bad={**live,'live_rules':{'read':False,'write':False,'update':'auth'}}
        with self.assertRaisesRegex(RuntimeError,'simple seed/live mismatch'):
            qualifier.seed_browser_rules(mock.Mock(side_effect=[initial,saved,None,bad]),{'project':self.project,'owner_token':'parent-only'})
        with self.assertRaisesRegex(RuntimeError,'scope mismatch'):
            qualifier.seed_browser_rules(mock.Mock(return_value={**initial,'collection':'foreign'}),{'project':self.project,'owner_token':'parent-only'})

    def test_one_shot_callback_four_fields_only_and_all_secrets_cleared(self):
        login=self.login();events=[];seen=[]
        account={'project':self.project,'owner_token':'owner-only-canary','key':'app-key-parent-only'}
        probe={'event':'runtime_done','browser_rules':{'authenticated_get':True,'update403':True,'guest_get403':True,'document_unchanged':True}}
        def ui(value):
            events.append('ui');self.assertEqual(set(value),{'generatedEmail','currentPassword','projectId','collectionPath'});seen.append(value);return {'status':'pass'}
        def runtime(a,b,doc,purpose):
            events.append('probe');self.assertIs(a,account);self.assertEqual(doc,'owned_doc');self.assertEqual(purpose,'browser_rules');self.assertEqual(seen[0],{});return probe
        with mock.patch.object(qualifier,'seed_browser_rules',side_effect=lambda *args:events.append('seed') or {'head':'5','draft':'3','live':'3'}):
            invoke,clear=qualifier.make_browser_callback(login,'owned_doc',account,{},None,runtime,lambda:events.append('cleanup'))
            result=invoke(ui)
        self.assertEqual(events,['seed','ui','probe','cleanup']);self.assertEqual(login,{})
        encoded=json.dumps(result)
        for secret in ('private-browser','owner-only-canary','app-key-parent-only','generatedEmail','currentPassword'):
            self.assertNotIn(secret,encoded)
        clear();self.assertEqual(events.count('cleanup'),1)
        with self.assertRaisesRegex(RuntimeError,'payload suppressed'):invoke(ui)

    def test_callback_cleanup_when_ui_probe_or_cleanup_fails_and_if_unused(self):
        for failure in ('ui','probe','cleanup','unused'):
            with self.subTest(failure=failure):
                login=self.login();seen=[];cleaned=[]
                def ui(value):
                    seen.append(value)
                    if failure=='ui':raise ValueError('private-browser-canary')
                    return {'status':'pass'}
                def runtime(*args):
                    if failure=='probe':raise ValueError('private-browser-canary')
                    return {'event':'runtime_done','browser_rules':{'authenticated_get':True,'update403':True,'guest_get403':True,'document_unchanged':True}}
                def cleanup():
                    cleaned.append(True)
                    if failure=='cleanup':raise RuntimeError('fixed cleanup failure')
                with mock.patch.object(qualifier,'seed_browser_rules',return_value={}):
                    invoke,clear=qualifier.make_browser_callback(login,'doc',{'project':self.project},{},None,runtime,cleanup)
                    if failure=='unused':clear()
                    else:
                        with self.assertRaises((RuntimeError,ValueError)):invoke(ui)
                self.assertEqual(login,{});self.assertTrue(cleaned)
                for value in seen:self.assertEqual(value,{})
                clear()

    def test_private_probe_refuses_nonboolean_or_extra_protocol_without_echo(self):
        values={'authenticated_get':True,'update403':True,'guest_get403':True,'document_unchanged':True}
        for wrong in ({**values,'update403':1},{**values,'private':'private-browser-canary'}):
            login=self.login();cleanup=mock.Mock()
            with mock.patch.object(qualifier,'seed_browser_rules',return_value={}):
                invoke,_=qualifier.make_browser_callback(login,'doc',{'project':self.project},{},None,lambda *args:{'event':'runtime_done','browser_rules':wrong},cleanup)
                with self.assertRaisesRegex(RuntimeError,'payload suppressed') as caught:invoke(lambda value:{'status':'pass'})
            self.assertNotIn('private-browser-canary',str(caught.exception));self.assertEqual(login,{});cleanup.assert_called_once()

    def test_frozen_source_loader_ignores_runtime_module_override(self):
        qualifier.FIXTURES.mkdir(parents=True,exist_ok=True)
        with tempfile.TemporaryDirectory(prefix='browser-source-only-',dir=qualifier.FIXTURES) as directory:
            work=pathlib.Path(directory);freeze=b'{"runtime_authorized":false}'
            pin=hashlib.sha256(freeze).hexdigest();source=('SOURCE_TAG="pinned"\ndef verify_freeze(): return {},"'+pin+'"\n').encode()
            (work/'source-freeze.json').write_bytes(freeze);(work/'adapter.py').write_bytes(source);(work/'lsof').write_bytes(b'pinned-tool')
            (work/'root-go.json').write_text('{"approved":true,"module":"unapproved-outside-module"}')
            with mock.patch.multiple(qualifier,BROWSER_CONTROLLER=work,BROWSER_FREEZE_SHA=pin,BROWSER_ADAPTER_SHA=hashlib.sha256(source).hexdigest(),BROWSER_LSOF=work/'lsof',BROWSER_LSOF_SHA=hashlib.sha256(b'pinned-tool').hexdigest()):
                self.assertEqual(qualifier.load_browser_controller().SOURCE_TAG,'pinned')
                (work/'adapter.py').write_text('raise AssertionError("must not execute")')
                with self.assertRaisesRegex(RuntimeError,'frozen source changed'):qualifier.load_browser_controller()

    def test_listener_is_exact_owned_PID_with_stable_identity_and_strict_parser(self):
        proc=mock.Mock(pid=123);proc.poll.return_value=None
        identity={'pid':123,'ppid':os.getpid(),'pgid':321,'start':'owned-start'}
        common=types.SimpleNamespace(identity=mock.Mock(side_effect=[identity,dict(identity)]),parse_listener=mock.Mock())
        controller=types.SimpleNamespace(load_common=lambda:common)
        raw=b'p123\nf7\nn127.0.0.1:17880\n'
        with mock.patch.object(qualifier,'browser_pinned_bytes',return_value=b'tool'),mock.patch.object(qualifier,'browser_metadata_query',return_value=raw) as query:
            self.assertTrue(qualifier.verify_browser_api_listener(controller,proc,17880))
        self.assertEqual(query.call_args.args[0],[str(qualifier.BROWSER_LSOF),'-nP','-a','-p','123','-iTCP','-sTCP:LISTEN','-F','n'])
        common.parse_listener.assert_called_once_with(raw,123,17880)
        for changed in ({**identity,'ppid':os.getpid()+1},{**identity,'start':'reused-start'}):
            common.identity=mock.Mock(side_effect=[identity,changed]);common.parse_listener=mock.Mock()
            with mock.patch.object(qualifier,'browser_pinned_bytes',return_value=b'tool'),mock.patch.object(qualifier,'browser_metadata_query',return_value=raw):
                with self.assertRaisesRegex(RuntimeError,'identity changed'):qualifier.verify_browser_api_listener(controller,proc,17880)
        common.identity=mock.Mock(return_value=identity);common.parse_listener=mock.Mock(side_effect=ValueError('LISTENER_LOOPBACK'))
        with mock.patch.object(qualifier,'browser_pinned_bytes',return_value=b'tool'),mock.patch.object(qualifier,'browser_metadata_query',return_value=b'p123\nf7\nn*:17880\n'):
            with self.assertRaisesRegex(ValueError,'LISTENER_LOOPBACK'):qualifier.verify_browser_api_listener(controller,proc,17880)

    def test_metadata_queries_drop_ambient_authority_and_bound_output_on_every_exit(self):
        stream=mock.Mock();stream.fileno.return_value=7
        child=mock.Mock(stdout=stream,returncode=0);child.poll.return_value=0
        with mock.patch.dict(qualifier.os.environ,{'HOME':'forbidden-owner-home','PGPASSWORD':'private-canary','INFISICAL_TOKEN':'private-canary'},clear=True),mock.patch.object(qualifier.subprocess,'Popen',return_value=child) as spawn,mock.patch.object(qualifier.select,'select',return_value=([stream],[],[])),mock.patch.object(qualifier.os,'read',side_effect=[b'p123\nf7\nn127.0.0.1:17880\n',b'']):
            raw=qualifier.browser_metadata_query(['/usr/sbin/lsof','-p','123'],qualifier.time.monotonic()+2)
        self.assertTrue(raw.startswith(b'p123\n'))
        env=spawn.call_args.kwargs['env']
        self.assertEqual(set(env),{'PATH','HOME','TMPDIR','LANG','LC_ALL'})
        self.assertEqual(env['HOME'],str(qualifier.BROWSER_CONTROLLER))
        self.assertNotIn('private-canary',json.dumps(env));stream.close.assert_called_once();child.kill.assert_not_called()
        for mode in ('oversized','expired'):
            child=mock.Mock(stdout=mock.Mock(),returncode=None);child.poll.return_value=None;child.stdout.fileno.return_value=8
            with mock.patch.object(qualifier.subprocess,'Popen',return_value=child),mock.patch.object(qualifier.select,'select',return_value=([child.stdout],[],[])),mock.patch.object(qualifier.os,'read',return_value=b'x'*1024):
                deadline=qualifier.time.monotonic()+2 if mode=='oversized' else qualifier.time.monotonic()-1
                with self.assertRaisesRegex(RuntimeError,'output bound|deadline'):qualifier.browser_metadata_query(['/usr/sbin/lsof','-p','123'],deadline)
            child.kill.assert_called_once();child.wait.assert_called();child.stdout.close.assert_called_once()

    def test_browser_report_is_separate_and_verifies_listener_before_UI(self):
        public={'status':'pass','checks':['fixed-ui-check-'+str(i) for i in range(13)]}
        controller=types.SimpleNamespace(run_ui=mock.Mock(return_value=public),safe_result=lambda raw:json.loads(raw))
        payload=self.login();prepared={'stage':'development','api_port':17880};process=object()
        def invoke(ui):return ui(payload),{'passed':4}
        with mock.patch.object(qualifier,'verify_browser_api_listener',return_value=True) as verify:
            result=qualifier.run_browser_dashboard(controller,prepared,process,invoke)
        self.assertEqual(verify.call_count,2);self.assertEqual(result['passed'],13);self.assertEqual(result['sdk_runtime_probe'],{'passed':4})
        self.assertNotIn('currentPassword',json.dumps(result));self.assertNotIn('generatedEmail',json.dumps(result))
        with mock.patch.object(qualifier,'verify_browser_api_listener',side_effect=RuntimeError('owned API failed')):
            failed=mock.Mock()
            with self.assertRaisesRegex(RuntimeError,'owned API failed'):qualifier.run_browser_dashboard(controller,prepared,process,failed)
            failed.assert_not_called()

    def test_default_check_contract_and_browser_restore_order_remain_explicit(self):
        source=SCRIPT.read_text();tree=ast.parse(source)
        calls=sorted(ast.dump(n,include_attributes=False) for n in ast.walk(tree) if isinstance(n,ast.Call) and isinstance(n.func,ast.Name) and n.func.id=='check')
        self.assertEqual(len(calls),ORIGINAL_CHECK_COUNT)
        self.assertEqual(hashlib.sha256('\n'.join(calls).encode()).hexdigest(),ORIGINAL_CHECK_SHA)
        self.assertEqual(hashlib.sha256(qualifier.SDK_APPLICATION_DART.encode()).hexdigest(),ORIGINAL_DART_SHA)
        self.assertLess(source.index("check(stage+' cross-stage bearer refusal'"),source.index('evidence=run_browser_dashboard('))
        self.assertLess(source.index('evidence=run_browser_dashboard('),source.index('persist_browser_stage_evidence(work,evidence,digest,'))
        self.assertLess(source.index('persist_browser_stage_evidence(work,evidence,digest,'),source.index('# Quiesce both synthetic stages'))
        self.assertLess(source.index('# Quiesce both synthetic stages'),source.index("dump=work/(stage+'.synthetic.dump')"))
        self.assertIn("const after=(await owner.database.documents.get(p.shared,p.shared_doc)).data;check(JSON.stringify(after)===JSON.stringify(before));",qualifier.SDK_APPLICATION_JS)

class BrowserPartialEvidenceTests(unittest.TestCase):
    def evidence(self):
        checks=['csp-before-login','developer-login','owned-project','two-tabs-same-head',
                'dirty-deploy-disabled','save-quoted-if-match','draft-live-separated',
                'deploy-quoted-if-match','saved-draft-live','stale-quoted-if-match-409',
                'stale-state-unchanged','conflict-reload-converged','contained-requests']
        consumer={'status':'pass','stage':'complete','checks':checks,
                  'revisions':{'initialHead':'10','savedHead':'11','deployedHead':'12','draft':'6','live':'6'},
                  'ruleHashes':{'draft':'a'*64,'live':'a'*64},
                  'counts':{'googleFontCSPBlocked':3,'googleFontRoutesBlocked':0,'nodeDenied':0,
                            'unexpectedCSPBlocked':0,'unknownOriginsBlocked':0,'webSocketsBlocked':0,'wireRejected':0},
                  'firstSliceOnly':True}
        return {'stage':'development','scope':'synthetic Rules login/draft/live/CAS first slice only; no shared stage or kernel egress proof',
                'passed':13,'checks':checks,'consumer':consumer,
                'sdk_runtime_probe':{'scope':'official JS SDK separate synthetic runtime probe',
                    'checks':['authenticated_get','update403','guest_get403','document_unchanged'],
                    'passed':4,'seed_revisions':{'head':'10','draft':'5','live':'5'}},
                'api_listener_loopback_verified':True,'controller_freeze_sha256':qualifier.BROWSER_FREEZE_SHA}

    def controller(self):
        return types.SimpleNamespace(safe_result=mock.Mock(side_effect=lambda raw:json.loads(raw)))

    def test_completed_component_survives_later_failure_without_overall_success(self):
        qualifier.FIXTURES.mkdir(parents=True,exist_ok=True)
        with tempfile.TemporaryDirectory(prefix='browser-proof-pure-',dir=qualifier.FIXTURES) as directory:
            evidence=self.evidence();controller=self.controller();path=None
            with self.assertRaisesRegex(RuntimeError,'later stage failed'):
                path=qualifier.persist_browser_stage_evidence(directory,evidence,'b'*64,controller)
                raise RuntimeError('later stage failed')
            saved=json.loads(path.read_text())
            self.assertTrue(saved['component_only'])
            self.assertFalse(saved['overall_run_complete'])
            self.assertFalse(saved['full_restore_passed'])
            self.assertEqual(saved['sdk_runtime_probe']['passed'],4)
            self.assertEqual(saved['consumer'],evidence['consumer'])
            controller.safe_result.assert_called_once_with(json.dumps(evidence['consumer'],separators=(',',':')).encode())
            self.assertFalse((path.parent/'result.json').exists())

    def test_evidence_is_private_exclusive_and_never_overwrites_previous_result(self):
        with tempfile.TemporaryDirectory(prefix='browser-proof-pure-',dir=qualifier.FIXTURES) as directory:
            evidence=self.evidence();path=qualifier.persist_browser_stage_evidence(directory,evidence,'b'*64,self.controller())
            before=path.read_bytes();self.assertEqual(path.stat().st_mode&0o777,0o600)
            with self.assertRaises(FileExistsError):
                qualifier.persist_browser_stage_evidence(directory,evidence,'b'*64,self.controller())
            self.assertEqual(path.read_bytes(),before)

    def test_bad_schema_scope_and_secret_canaries_fail_before_any_file(self):
        with tempfile.TemporaryDirectory(prefix='browser-proof-pure-',dir=qualifier.FIXTURES) as directory:
            changes=[lambda x:x.update(owner_token='secret-canary'),
                     lambda x:x.update(scope='secret-canary'),
                     lambda x:x['consumer'].update(currentPassword='secret-canary'),
                     lambda x:x['sdk_runtime_probe'].update(management_grant='secret-canary'),
                     lambda x:x['sdk_runtime_probe'].update(scope='secret-canary'),
                     lambda x:x['sdk_runtime_probe']['seed_revisions'].update(live='2147483648'),
                     lambda x:x.update(stage='../secret-canary'),
                     lambda x:x.update(passed=True)]
            for change in changes:
                with self.subTest(change=changes.index(change)):
                    evidence=self.evidence();change(evidence)
                    with self.assertRaises(RuntimeError):
                        qualifier.persist_browser_stage_evidence(directory,evidence,'b'*64,self.controller())
                    self.assertEqual(list(pathlib.Path(directory).iterdir()),[])

    def test_outside_fixture_and_symlink_directory_refused(self):
        with tempfile.TemporaryDirectory(prefix='browser-proof-pure-',dir=qualifier.ROOT/'.run') as outside:
            with self.assertRaisesRegex(RuntimeError,'directory invalid'):
                qualifier.persist_browser_stage_evidence(outside,self.evidence(),'b'*64,self.controller())
            self.assertEqual(list(pathlib.Path(outside).iterdir()),[])
        with tempfile.TemporaryDirectory(prefix='browser-proof-pure-',dir=qualifier.FIXTURES) as directory:
            alias=pathlib.Path(directory)/'alias';alias.symlink_to(directory,target_is_directory=True)
            with self.assertRaisesRegex(RuntimeError,'directory invalid'):
                qualifier.persist_browser_stage_evidence(alias,self.evidence(),'b'*64,self.controller())

    def test_authoritative_consumer_validation_failure_never_writes(self):
        with tempfile.TemporaryDirectory(prefix='browser-proof-pure-',dir=qualifier.FIXTURES) as directory:
            controller=types.SimpleNamespace(safe_result=mock.Mock(side_effect=ValueError('invalid consumer')))
            with self.assertRaises(ValueError):
                qualifier.persist_browser_stage_evidence(directory,self.evidence(),'b'*64,controller)
            self.assertEqual(list(pathlib.Path(directory).iterdir()),[])

class BrowserScope2Tests(unittest.TestCase):
    project='11111111-1111-4111-8111-111111111111'
    index_id='22222222-2222-4222-8222-222222222222'
    collection_id='33333333-3333-4333-8333-333333333333'

    def account(self):
        return {'project':self.project,'shared_collection_id':self.collection_id,'owner_token':'scope2-owner-private-canary','grant':'scope2-grant-private-canary','key':'scope2-app-key-private-canary'}

    def index(self):
        return {'id':self.index_id,'name':'qa_ui_n_'+self.project.replace('-','')[:12],'collection':'node_shared','index_type':'single_field','fields':[{'field':'n','type':'number','order':'asc'}],'revision':'7','generation':'2','definition_fingerprint':'a'*64,'state':'ready','status':'ready','implementation_state':'managed','physical_verified':True,'constraint_enforced':False}

    def controller(self):
        path=qualifier.BROWSER_SCOPE2_CONTROLLER/'adapter.py'
        raw=qualifier.browser_pinned_bytes(path,qualifier.BROWSER_SCOPE2_ADAPTER_SHA,65536)
        module=types.ModuleType('scope2_pure_contract');module.__file__=str(path)
        exec(compile(raw,str(path),'exec'),module.__dict__)
        return module

    def test_explicit_selection_is_exclusive_requires_sdk_and_default_unchanged(self):
        args=qualifier.parse_arguments(['--sdk-applications','--browser-dashboard-scope2'])
        self.assertTrue(args.browser_scope2);self.assertFalse(args.browser_dashboard)
        self.assertFalse(qualifier.parse_arguments([]).browser_scope2)
        for argv in [['--browser-dashboard-scope2'],['--sdk-applications','--browser-dashboard','--browser-dashboard-scope2']]:
            with contextlib.redirect_stderr(io.StringIO()),self.assertRaises(SystemExit):qualifier.parse_arguments(argv)
        with mock.patch.object(qualifier,'load_browser_controller',side_effect=AssertionError('must not load')),mock.patch.object(pathlib.Path,'mkdir',side_effect=AssertionError('must not write')):
            with self.assertRaisesRegex(RuntimeError,'requires --sdk-applications'):qualifier.qualify(browser_scope2=True)
            with self.assertRaisesRegex(RuntimeError,'excludes --browser-dashboard'):qualifier.qualify(True,True,True)

    def test_preinitial_default_is_observed_not_hidden_or_guessed(self):
        row={'name':'users.read','expression':False,'is_default':True,'version':0}
        call=mock.Mock(return_value=[row]);self.assertEqual(qualifier.capture_browser_policy_default(call,self.account()),{'name':'users.read','expression':False,'version':0})
        self.assertEqual(call.call_args.kwargs,{'token':'scope2-owner-private-canary'})
        for changed in [{**row,'is_default':False},{**row,'expression':{'role':{}}},{**row,'version':True},{**row,'version':1},{**row,'expression':True}]:
            with self.assertRaisesRegex(RuntimeError,'preinitial default'):qualifier.capture_browser_policy_default(mock.Mock(return_value=[changed]),self.account())

    def test_scope2_owner_metadata_binds_definition_and_observed_reset(self):
        baseline={'name':'users.read','expression':False,'version':0};index=self.index()
        def call_for(value,policy=None):
            managed={k:v for k,v in index.items() if k!='collection'};managed['collection_id']=self.collection_id
            return mock.Mock(side_effect=[[index],value,managed,[policy or {'name':'users.read','expression':False,'is_default':True,'version':3}]])
        expected,policy=qualifier.inspect_browser_scope2(call_for(index),self.account(),baseline)
        self.assertEqual(expected['collection_id'],self.collection_id);self.assertEqual(policy,{'name':'users.read','expression':False,'effective_default':False,'explicit':False,'revision':'3'})
        for delta in [{'name':'foreign'},{'collection':'foreign'},{'index_type':'unique'},{'generation':'0'},{'physical_verified':1},{'constraint_enforced':True}]:
            with self.assertRaises(RuntimeError):qualifier.inspect_browser_scope2(call_for({**index,**delta}),self.account(),baseline)
        for bad in [{'name':'users.read','expression':'auth','is_default':False,'version':3},{'name':'users.read','expression':True,'is_default':True,'version':3}]:
            with self.assertRaises(RuntimeError):qualifier.inspect_browser_scope2(call_for(index,bad),self.account(),baseline)

    def test_catalog_uses_bound_ids_and_persisted_names_not_compiler_guesses(self):
        expected={k:v for k,v in self.index().items() if k!='collection'};expected['collection_id']=self.collection_id
        row={**self.index(),'project':self.project,'artifact_count':2,'distinct_artifacts':2,'catalog_verified':True}
        cmd=mock.Mock(return_value=types.SimpleNamespace(stdout=json.dumps(row).encode()))
        proof=qualifier.browser_scope2_catalog(cmd,18765,'ops_development',self.project,expected)
        self.assertTrue(proof['catalog_verified']);self.assertEqual(proof['artifact_count'],2)
        argv=cmd.call_args.args[0];self.assertIn('project_id='+self.project,argv);self.assertIn('index_id='+self.index_id,argv)
        sql=cmd.call_args.kwargs['input'].decode();self.assertIn('BEGIN READ ONLY',sql);self.assertIn("x.project_id=:'project_id'::uuid",sql);self.assertIn('jsonb_array_elements_text(x.physical_names)',sql);self.assertIn('c.relname=p.name AND i.indisvalid AND i.indisready',sql);self.assertIn("i.indrelid='db_documents'::regclass",sql);self.assertIn('ns.nspname=current_schema()',sql);self.assertNotIn(self.index_id,sql)
        for delta in [{'project':self.index_id},{'generation':'3'},{'definition_fingerprint':'b'*64},{'artifact_count':0},{'distinct_artifacts':1},{'catalog_verified':False},{'physical_verified':1}]:
            cmd.return_value=types.SimpleNamespace(stdout=json.dumps({**row,**delta}).encode())
            with self.assertRaises(RuntimeError):qualifier.browser_scope2_catalog(cmd,18765,'ops_development',self.project,expected)
        cmd.reset_mock()
        with self.assertRaises(RuntimeError):qualifier.browser_scope2_catalog(cmd,18765,'ops_development',"'; DROP TABLE forbidden;--",expected)
        cmd.assert_not_called()

    def test_real_dashboard_shape_gets_fingerprint_from_bound_management_read(self):
        dashboard=self.index();dashboard.pop('definition_fingerprint')
        managed={k:v for k,v in self.index().items() if k!='collection'};managed['collection_id']=self.collection_id
        baseline={'name':'users.read','expression':False,'version':0}
        reset={'name':'users.read','expression':False,'is_default':True,'version':3}
        call=mock.Mock(side_effect=[[dashboard],dashboard,managed,[reset]])
        expected,_=qualifier.inspect_browser_scope2(call,self.account(),baseline)
        self.assertEqual(expected,managed)
        self.assertEqual(call.call_args_list[2].args[0],'/v1/management/projects/'+self.project+'/database/indexes/'+self.index_id)
        self.assertEqual(call.call_args_list[2].kwargs,{'token':'scope2-grant-private-canary'})
        for delta in [{'id':self.project},{'collection_id':self.project},{'name':'foreign'},
                      {'fields':[]},{'revision':'8'},{'generation':'3'},
                      {'definition_fingerprint':'private-canary'},{'physical_verified':1},
                      {'constraint_enforced':0},{'state':'building'}]:
            with self.subTest(delta=delta):
                call=mock.Mock(side_effect=[[dashboard],dashboard,{**managed,**delta},[reset]])
                with self.assertRaisesRegex(qualifier.BrowserBoundaryFailure,'^synthetic browser boundary failed at index-management; payload suppressed$') as caught:
                    qualifier.inspect_browser_scope2(call,self.account(),dict(baseline))
                self.assertNotIn('private-canary',str(caught.exception));self.assertEqual(call.call_count,3)

    def test_metadata_diagnostics_are_fixed_and_never_emit_response_or_error(self):
        dashboard=self.index();dashboard.pop('definition_fingerprint')
        managed={k:v for k,v in self.index().items() if k!='collection'};managed['collection_id']=self.collection_id
        responses=[[dashboard],dashboard,managed,[]]
        for position,phase in enumerate(('index-list','index-dashboard','index-management','policy-reset')):
            sequence=list(responses);sequence[position]=ValueError('private-response-token-canary')
            with self.subTest(phase=phase),self.assertRaises(qualifier.BrowserBoundaryFailure) as caught:
                qualifier.inspect_browser_scope2(mock.Mock(side_effect=sequence),self.account(),{'name':'users.read','expression':False,'version':0})
            self.assertEqual(caught.exception.phase,phase)
            self.assertNotIn('private-response-token-canary',str(caught.exception))

    def test_optional_sdk_source_generation_keeps_default_constants(self):
        original_js=qualifier.SDK_APPLICATION_JS;original_dart=qualifier.SDK_APPLICATION_DART
        js,dart=qualifier.scope2_sdk_sources()
        self.assertEqual(original_js,qualifier.SDK_APPLICATION_JS);self.assertEqual(original_dart,qualifier.SDK_APPLICATION_DART)
        self.assertEqual(js.count("if(p.mode==='browser_scope2')"),1);self.assertEqual(dart.count("if(p['mode']=='browser_scope2')"),1)
        self.assertIn("p.probe==='browser_numeric_seed'",js);self.assertIn('tool.policies.get(ManagementPolicyName.usersRead)',dart)
        for source in (js,dart):
            self.assertIn('tool.database.indexes.get(',source);self.assertIn('tool.database.indexes.status(',source);self.assertIn('matched_metadata_sha256',source)

    def test_capture_occurs_before_manager_and_seed_before_deny_by_source(self):
        source=SCRIPT.read_text();start=source.index('    browser_shared_doc=None');end=source.index('    finally:\n        cleanup_children()',start)
        loop=source[start:end];self.assertLess(loop.index('capture_browser_policy_default('),loop.index('manager=spawn('))
        node=next(n for n in ast.parse(source).body if isinstance(n,ast.FunctionDef) and n.name=='make_browser_scope2_callback')
        text=ast.get_source_segment(source,node);self.assertLess(text.index("'browser_numeric_seed'"),text.index('public,rules=first('))

    def test_scope2_callback_is_memory_only_one_shot_and_requires_auth_phase(self):
        events=[];login=BrowserDashboardBoundaryTests().login();baseline={'name':'users.read','expression':False,'version':0};account=self.account()
        expected={k:v for k,v in self.index().items() if k!='collection'};expected['collection_id']=self.collection_id
        policy={'name':'users.read','expression':False,'effective_default':False,'explicit':False,'revision':'3'}
        def runtime(a,b,doc,probe):
            events.append(probe)
            return {'event':'runtime_done','numeric_seed':True,'document_stable':True} if probe=='browser_numeric_seed' else {'event':'runtime_done','browser_rules':{'authenticated_get':True,'update403':True,'guest_get403':True,'document_unchanged':True}}
        def observe(language,*args,**kwargs):
            if kwargs:
                events.append('auth-'+language);self.assertLessEqual(kwargs['timeout'],5);return {'event':'scope2_auth_done','version':kwargs['phase_version'],'checks':qualifier.SCOPE2_AUTH_CHECKS}
            events.append(language);return {'event':'scope2_done','checks':qualifier.SCOPE2_SDK_CHECKS,'matched_metadata_sha256':args[-1]}
        def ui(payload,on_phase):
            events.append('ui');self.assertEqual(set(payload),{'generatedEmail','currentPassword','projectId','collectionPath'});self.assertEqual(on_phase({'phase':'policy-auth-saved','sequence':1,'policy':'users.read','version':2}),{'phase':'policy-auth-saved','sequence':1,'status':'pass'});return {'status':'pass'}
        cleanup=mock.Mock()
        with mock.patch.object(qualifier,'seed_browser_rules',side_effect=lambda *a:events.append('deny') or {'head':'3','draft':'2','live':'2'}),mock.patch.object(qualifier,'inspect_browser_scope2',return_value=(expected,policy)):
            invoke,clear=qualifier.make_browser_scope2_callback(login,'doc',account,{},mock.Mock(),runtime,cleanup,baseline,observe)
            public,proof=invoke(ui,lambda *a:{'catalog_verified':True})
        self.assertEqual(events,['browser_numeric_seed','deny','ui','auth-node','auth-dart','browser_rules','node','dart']);self.assertEqual(login,{});self.assertEqual(baseline,{})
        self.assertTrue(proof['acceptance_complete']);self.assertEqual(proof['open_requirements'],[]);self.assertEqual(proof['auth_save_sdk']['version'],2)
        wire=json.dumps(proof);self.assertNotIn('private-canary',wire);self.assertNotIn('password',wire);clear()
        with self.assertRaisesRegex(RuntimeError,'payload suppressed'):invoke(ui,lambda *a:None)

    def test_scope2_failure_clears_login_and_baseline_without_secret_echo(self):
        phases={'numeric':'numeric-seed','ui':'ui','metadata':'index-list','sdk':'auth-node',
                'post-node':'post-reset-node','post-dart':'post-reset-dart','catalog':'native-catalog'}
        for failure,phase in phases.items():
            login=BrowserDashboardBoundaryTests().login();baseline={'name':'users.read','expression':False,'version':0}
            def runtime(*args):
                if args[-1]=='browser_numeric_seed':
                    if failure=='numeric':raise ValueError('private-canary')
                    return {'event':'runtime_done','numeric_seed':True,'document_stable':True}
                return {'event':'runtime_done','browser_rules':{'authenticated_get':True,'update403':True,'guest_get403':True,'document_unchanged':True}}
            def ui(p,on_phase):
                if failure=='ui':raise ValueError('private-canary')
                on_phase({'phase':'policy-auth-saved','sequence':1,'policy':'users.read','version':2});return {}
            def inspect(*args):
                if failure=='metadata':raise ValueError('private-canary')
                return {},{'revision':'3'}
            def observe(*args,**kwargs):
                if failure=='sdk':raise ValueError('private-canary')
                if kwargs:return {'event':'scope2_auth_done','version':kwargs['phase_version'],'checks':qualifier.SCOPE2_AUTH_CHECKS}
                if failure=='post-'+args[0]:raise ValueError('private-canary')
                return {'event':'scope2_done','checks':qualifier.SCOPE2_SDK_CHECKS,'matched_metadata_sha256':args[-1]}
            def catalog(*args):raise ValueError('private-canary')
            cleanup=mock.Mock()
            with mock.patch.object(qualifier,'seed_browser_rules',return_value={}),mock.patch.object(qualifier,'inspect_browser_scope2',side_effect=inspect):
                invoke,clear=qualifier.make_browser_scope2_callback(login,'doc',self.account(),{},mock.Mock(),runtime,cleanup,baseline,observe)
                with self.assertRaises(qualifier.BrowserBoundaryFailure) as caught:invoke(ui,catalog)
                self.assertEqual(caught.exception.phase,phase);self.assertNotIn('private-canary',str(caught.exception))
            self.assertEqual(login,{});self.assertEqual(baseline,{});self.assertTrue(cleanup.called)

    def evidence(self):
        controller=self.controller();checks=list(controller.CHECKS)
        consumer={'status':'pass','stage':'complete','checks':checks,'revisions':{'initialHead':'1','savedHead':'2','deployedHead':'3','draft':'2','live':'2'},'ruleHashes':{'draft':'a'*64,'live':'a'*64},'counts':dict.fromkeys(controller.COUNTS,0),'scopeVersion':2};consumer['counts']['googleFontCSPBlocked']=1
        rules={'scope':'official JS SDK separate synthetic runtime probe','checks':['authenticated_get','update403','guest_get403','document_unchanged'],'passed':4,'seed_revisions':{'head':'3','draft':'2','live':'2'}}
        probes=[{'language':language,'checks':list(qualifier.SCOPE2_SDK_CHECKS),'passed':9,'matched_metadata_sha256':'a'*64}for language in ('JavaScript','Dart')]
        probe={'scopeVersion':2,'rules':rules,'numeric_seed':True,'auth_save_sdk':{'version':2,'sdk':[{'language':language,'checks':list(qualifier.SCOPE2_AUTH_CHECKS),'passed':6}for language in ('JavaScript','Dart')]},'post_reset_sdk':probes,'native_catalog':{'catalog_verified':True,'artifact_count':2,'generation':'2','revision':'7','definition_fingerprint':'a'*64},'default_baseline_sha256':'b'*64,'acceptance_complete':True,'open_requirements':[]}
        return {'stage':'development','scope':'synthetic scope2 Rules/index/policy convergence; local fixture only','scopeVersion':2,'passed':24,'checks':checks,'consumer':consumer,'sdk_runtime_probe':probe,'api_listener_loopback_verified':True,'controller_freeze_sha256':qualifier.BROWSER_SCOPE2_FREEZE_SHA,'acceptance_complete':True}

    def test_scope2_persistence_cannot_claim_whole_acceptance_or_overwrite(self):
        with tempfile.TemporaryDirectory(prefix='scope2-pure-',dir=qualifier.FIXTURES) as directory:
            pathlib.Path(directory).chmod(0o700)
            path=qualifier.persist_browser_scope2_evidence(directory,self.evidence(),'b'*64,self.controller());value=json.loads(path.read_bytes())
            self.assertTrue(value['component_only']);self.assertTrue(value['acceptance_complete']);self.assertFalse(value['overall_run_complete']);self.assertEqual(value['scopeVersion'],2)
            self.assertNotIn('private-canary',path.read_text())
            with self.assertRaises(FileExistsError):qualifier.persist_browser_scope2_evidence(directory,self.evidence(),'b'*64,self.controller())

    def test_scope2_evidence_rejects_claimed_completion_privileged_extras_and_bad_proofs(self):
        changes=[lambda x:x.update(acceptance_complete=False),lambda x:x.update(scopeVersion=True),lambda x:x['consumer'].update(currentPassword='private-canary'),lambda x:x['sdk_runtime_probe'].update(grant='private-canary'),lambda x:x['sdk_runtime_probe'].update(open_requirements=['missing-phase']),lambda x:x['sdk_runtime_probe']['post_reset_sdk'][1].update(matched_metadata_sha256='b'*64),lambda x:x['sdk_runtime_probe']['native_catalog'].update(artifact_count=0),lambda x:x['sdk_runtime_probe']['rules']['seed_revisions'].update(live='2147483648')]
        with tempfile.TemporaryDirectory(prefix='scope2-pure-',dir=qualifier.FIXTURES) as directory:
            pathlib.Path(directory).chmod(0o700)
            for change in changes:
                value=self.evidence();change(value)
                with self.assertRaises((RuntimeError,ValueError)):qualifier.persist_browser_scope2_evidence(directory,value,'b'*64,self.controller())
                self.assertEqual(list(pathlib.Path(directory).iterdir()),[])

class BrowserScope2PhaseTests(unittest.TestCase):
    event={'phase':'policy-auth-saved','sequence':1,'policy':'users.read','version':2}

    def test_reviewed_controller_pins_bind_each_exact_adapter_and_descriptor(self):
        rows=[(qualifier.BROWSER_CONTROLLER,qualifier.BROWSER_FREEZE_SHA,qualifier.BROWSER_ADAPTER_SHA,'b35092490ea1c461d836d853b447a36d48a12cbd136d08c76cacfafb3c41ffb9','3b964c762579da0f3fc4b9bcca94fe7b26a4c9183fffd621f46d876e746b4469'),(qualifier.BROWSER_SCOPE2_CONTROLLER,qualifier.BROWSER_SCOPE2_FREEZE_SHA,qualifier.BROWSER_SCOPE2_ADAPTER_SHA,'d36f03d24eede725635ec3b7ab8e8147fae4e7d76d105a33d931fca3b363a864','420c036f85c792aaa591b2c1c3545ca1f6f20175f04a8ffa96f2385d36c8f9af')]
        for directory,pin,adapter,expected,expected_adapter in rows:
            self.assertEqual(pin,expected);self.assertEqual(adapter,expected_adapter)
            qualifier.browser_pinned_bytes(directory/'source-freeze.json',pin,1048576)
            qualifier.browser_pinned_bytes(directory/'adapter.py',adapter,65536)
        self.assertNotEqual(rows[0][1],rows[1][1])

    def test_exact_event_schema_rejects_extras_boolean_versions_and_identity_substitution(self):
        self.assertEqual(qualifier.browser_policy_auth_event(self.event),2)
        for delta in [{'sequence':True},{'sequence':2},{'version':True},{'version':0},{'version':2147483648},{'policy':'users.update'},{'project':'forbidden'},{'token':'phase-private-canary'},{'phase':'other'}]:
            with self.assertRaises(RuntimeError):qualifier.browser_policy_auth_event({**self.event,**delta})
        for value in [None,[],{'phase':'policy-auth-saved'}]:
            with self.assertRaises(RuntimeError):qualifier.browser_policy_auth_event(value)

    def fixture(self,ui,observe):
        case=BrowserScope2Tests();account=case.account();baseline={'name':'users.read','expression':False,'version':0};login=BrowserDashboardBoundaryTests().login()
        index={k:v for k,v in case.index().items() if k!='collection'};index['collection_id']=case.collection_id
        policy={'name':'users.read','expression':False,'effective_default':False,'explicit':False,'revision':'3'}
        runtime=mock.Mock(side_effect=lambda *a:{'event':'runtime_done','numeric_seed':True,'document_stable':True}if a[-1]=='browser_numeric_seed' else {'event':'runtime_done','browser_rules':{'authenticated_get':True,'update403':True,'guest_get403':True,'document_unchanged':True}})
        with mock.patch.object(qualifier,'seed_browser_rules',return_value={'head':'3','draft':'2','live':'2'}),mock.patch.object(qualifier,'inspect_browser_scope2',return_value=(index,policy)):
            invoke,clear=qualifier.make_browser_scope2_callback(login,'doc',account,{'project':case.index_id},mock.Mock(),runtime,mock.Mock(),baseline,observe)
            try:return invoke(ui,lambda *a:{'catalog_verified':True}),account
            finally:self.assertEqual(login,{});self.assertEqual(baseline,{})

    def observer(self,language,account,doc,index,policy,digest,**kwargs):
        self.assertEqual(account['project'],BrowserScope2Tests.project)
        if kwargs:
            self.assertEqual(kwargs['phase_version'],2);self.assertLessEqual(kwargs['timeout'],5)
            return {'event':'scope2_auth_done','version':2,'checks':qualifier.SCOPE2_AUTH_CHECKS}
        return {'event':'scope2_done','checks':qualifier.SCOPE2_SDK_CHECKS,'matched_metadata_sha256':digest}

    def test_ack_only_after_both_same_project_official_sdk_proofs(self):
        calls=[];reset=[]
        def observer(*a,**kw):calls.append((a[0],a[1]['project'],bool(kw)));return self.observer(*a,**kw)
        def ui(payload,callback):
            self.assertEqual(callback(dict(self.event)),{'phase':'policy-auth-saved','sequence':1,'status':'pass'});reset.append(True);return {'status':'pass'}
        (public,proof),account=self.fixture(ui,observer)
        self.assertEqual(calls,[('node',account['project'],True),('dart',account['project'],True),('node',account['project'],False),('dart',account['project'],False)])
        self.assertEqual(reset,[True]);self.assertTrue(proof['acceptance_complete']);self.assertEqual(len(proof['auth_save_sdk']['sdk']),2)
        self.assertNotIn('private-canary',json.dumps(proof));self.assertNotIn('owner_token',json.dumps(proof))

    def test_scope2_result_survives_shared_rules_callback_without_rules_only_shape(self):
        # The common callback may carry scope2's public shape; only the outer
        # authoritative scope2 controller validates its 24 checks/seven keys.
        public=BrowserScope2Tests().evidence()['consumer']
        def ui(payload,callback):callback(dict(self.event));return public
        (actual,proof),_=self.fixture(ui,self.observer)
        self.assertIs(actual,public);self.assertEqual(actual['scopeVersion'],2)
        self.assertEqual(len(actual['checks']),24);self.assertTrue(proof['acceptance_complete'])

    def test_boundary_diagnostics_are_closed_even_for_cleanup_and_invalid_identity(self):
        self.assertEqual(qualifier.BrowserBoundaryFailure('private-secret-canary').phase,'input')
        for failure,phase in [('seed','deny-seed'),('ui','ui'),('probe','rules-sdk'),('result','rules-sdk-result'),('cleanup','cleanup')]:
            login=BrowserDashboardBoundaryTests().login()
            probe={'event':'runtime_done','browser_rules':{'authenticated_get':True,'update403':True,'guest_get403':True,'document_unchanged':True}}
            def operation(name,value):
                if name==failure:raise ValueError('private-secret-canary')
                return value
            runtime=lambda *a:operation('probe',{} if failure=='result' else probe)
            with mock.patch.object(qualifier,'seed_browser_rules',side_effect=lambda *a:operation('seed',{})):
                invoke,_=qualifier.make_browser_callback(login,'doc',{'project':BrowserScope2Tests.project},{},None,runtime,lambda:operation('cleanup',None))
                with self.assertRaises(qualifier.BrowserBoundaryFailure) as caught:invoke(lambda p:operation('ui',{}))
            self.assertEqual(caught.exception.phase,phase);self.assertNotIn('private-secret-canary',str(caught.exception));self.assertEqual(login,{})

    def test_missing_repeated_invalid_or_failed_sdk_phase_never_accepts(self):
        for mode in ('missing','repeat','invalid','SDK-error','SDK-substitution','SDK-extra'):
            reset=[]
            def observe(*args,**kwargs):
                if kwargs and args[0]=='dart':
                    if mode=='SDK-error':raise RuntimeError('phase-private-canary')
                    if mode=='SDK-substitution':return {'event':'scope2_auth_done','version':3,'checks':qualifier.SCOPE2_AUTH_CHECKS}
                    if mode=='SDK-extra':return {'event':'scope2_auth_done','version':2,'checks':qualifier.SCOPE2_AUTH_CHECKS,'token':'phase-private-canary'}
                return self.observer(*args,**kwargs)
            def ui(payload,callback):
                if mode=='missing':return {'status':'pass'}
                if mode=='invalid':callback({**self.event,'policy':'users.update'})
                else:
                    callback(dict(self.event))
                    if mode=='repeat':
                        # Even a controller that swallowed the second failure
                        # cannot make this parent continuation accept it.
                        try:callback(dict(self.event))
                        except RuntimeError:pass
                        return {'status':'pass'}
                reset.append(True);return {'status':'pass'}
            with self.assertRaisesRegex(RuntimeError,'^synthetic browser boundary failed at [a-z-]+; payload suppressed$'):self.fixture(ui,observe)
            self.assertEqual(reset,[])

    def test_combined_phase_deadline_prevents_ack(self):
        reset=[]
        def ui(payload,callback):callback(dict(self.event));reset.append(True);return {}
        with mock.patch.object(qualifier.time,'monotonic',side_effect=[0,0,9,11]):
            with self.assertRaisesRegex(RuntimeError,'payload suppressed'):self.fixture(ui,self.observer)
        self.assertEqual(reset,[])

    def test_owned_phase_cleanup_targets_only_actual_popen_group(self):
        child=mock.Mock(pid=123456,returncode=None);calls=[]
        def kill(pid,sig):
            self.assertEqual(pid,child.pid);calls.append(sig)
            if child.returncode is not None:
                self.assertEqual(sig,0);raise ProcessLookupError()
        def wait(**kwargs):calls.append('wait');child.returncode=0;return 0
        child.wait.side_effect=wait
        with mock.patch.object(qualifier.os,'killpg',side_effect=kill),mock.patch.object(qualifier.time,'monotonic',return_value=0),mock.patch.object(qualifier.time,'sleep'):
            self.assertTrue(qualifier.finish_browser_phase_child(child,1))
        self.assertEqual(calls[:3],[qualifier.signal.SIGTERM,qualifier.signal.SIGKILL,'wait']);self.assertTrue(all(x==0 for x in calls[3:]));child.wait.assert_called_once();child.stdin.close.assert_called_once();child.stdout.close.assert_called_once()

    def test_owned_phase_failed_wait_or_lingering_group_still_closes_both_streams(self):
        for mode in ('wait','linger','stdin-close'):
            child=mock.Mock(pid=123456,returncode=None)
            if mode=='wait':child.wait.side_effect=TimeoutError('phase-private-canary')
            if mode=='stdin-close':child.stdin.close.side_effect=RuntimeError('phase-private-canary')
            def kill(pid,sig):
                self.assertEqual(pid,child.pid)
                if mode!='linger' and sig==0:raise ProcessLookupError()
            with mock.patch.object(qualifier.os,'killpg',side_effect=kill),mock.patch.object(qualifier.time,'monotonic',return_value=2):
                with self.assertRaisesRegex(RuntimeError,'scope2 phase owned cleanup failed'):qualifier.finish_browser_phase_child(child,1)
            child.stdin.close.assert_called_once();child.stdout.close.assert_called_once()

    def test_reaped_leader_group_observation_never_authorizes_a_signal(self):
        for present in (False,True):
            child=mock.Mock(pid=123456,returncode=0)
            def kill(pid,sig):
                self.assertEqual((pid,sig),(child.pid,0))
                if not present:raise ProcessLookupError()
            with mock.patch.object(qualifier.os,'killpg',side_effect=kill),mock.patch.object(qualifier.time,'monotonic',return_value=2):
                if present:
                    with self.assertRaisesRegex(RuntimeError,'cleanup failed'):qualifier.finish_browser_phase_child(child,1)
                else:self.assertTrue(qualifier.finish_browser_phase_child(child,1))
            child.wait.assert_not_called()

    def test_group_id_reuse_after_wait_fails_without_signaling_replacement(self):
        child=mock.Mock(pid=123456,returncode=None);sequence=[]
        def kill(pid,sig):
            self.assertEqual(pid,child.pid);sequence.append(sig)
            if child.returncode is not None:self.assertEqual(sig,0)
        def wait(**kwargs):child.returncode=0;sequence.append('wait');return 0
        child.wait.side_effect=wait
        with mock.patch.object(qualifier.os,'killpg',side_effect=kill),mock.patch.object(qualifier.time,'monotonic',return_value=2):
            with self.assertRaisesRegex(RuntimeError,'cleanup failed'):qualifier.finish_browser_phase_child(child,1)
        self.assertEqual(sequence[:3],[qualifier.signal.SIGTERM,qualifier.signal.SIGKILL,'wait']);self.assertTrue(all(x==0 for x in sequence[3:]));child.stdout.close.assert_called_once()

    def test_phase_reader_requires_one_closed_frame_and_never_reaps(self):
        good={'event':'scope2_auth_done','version':2,'checks':qualifier.SCOPE2_AUTH_CHECKS}
        child=mock.Mock();child.stdout.fileno.return_value=42
        with mock.patch.object(qualifier.select,'select',return_value=([child.stdout],[],[])),mock.patch.object(qualifier.os,'read',side_effect=[(json.dumps(good)+'\n').encode(),b'']),mock.patch.object(qualifier.time,'monotonic',return_value=0):
            self.assertEqual(qualifier.read_browser_phase_frame(child,1),good)
        for name in ('poll','wait','communicate','terminate','kill'):getattr(child,name).assert_not_called()
        raw=json.dumps(good)+'\n'
        cases=[raw+raw,raw.rstrip(),raw.replace('"version": 2','"version": true'),raw.replace('"version": 2','"version": 2,"version": 2'),raw.replace('"version": 2','"version": 2,"token":"phase-private-canary"'),'x'*4097]
        for data in cases:
            with mock.patch.object(qualifier.select,'select',return_value=([child.stdout],[],[])),mock.patch.object(qualifier.os,'read',side_effect=[data.encode(),b'']),mock.patch.object(qualifier.time,'monotonic',return_value=0):
                with self.assertRaises(RuntimeError):qualifier.read_browser_phase_frame(child,1)
        for name in ('poll','wait','communicate','terminate','kill'):getattr(child,name).assert_not_called()

    def test_phase_spawn_write_failure_keeps_cleanup_owner_and_sigchld_guard(self):
        tree=ast.parse(SCRIPT.read_text());outer=next(n for n in tree.body if isinstance(n,ast.FunctionDef) and n.name=='_run_sdk_applications');spawn=next(n for n in outer.body if isinstance(n,ast.FunctionDef) and n.name=='spawn')
        namespace=dict(qualifier.__dict__,js=pathlib.Path('/private/js'),dart=pathlib.Path('/private/dart'),work=pathlib.Path('/private/work'),clean={},base='http://127.0.0.1:18765',processes=[])
        namespace['sdk_child_environment']=mock.Mock(return_value={'PATH':'/usr/bin:/bin','HOME':'private','TMPDIR':'private','LANG':'C','LC_ALL':'C'})
        cleanup=mock.Mock();namespace['finish_browser_phase_child']=cleanup
        exec(compile(ast.Module(body=[spawn],type_ignores=[]),'exact-owned-spawn','exec'),namespace)
        child=mock.Mock(pid=123456,returncode=None);child.stdin.write.side_effect=BrokenPipeError('phase-private-canary')
        with mock.patch.object(qualifier.signal,'getsignal',return_value=qualifier.signal.SIG_DFL),mock.patch.object(qualifier.resource,'setrlimit'),mock.patch.object(qualifier.subprocess,'Popen',return_value=child) as launch:
            with self.assertRaises(BrokenPipeError):namespace['spawn']({'label':'node','key':'phase-private-canary'},{'mode':'browser_scope2_auth'},True,owned_session=True,owned_deadline=5)
        self.assertTrue(launch.call_args.kwargs['start_new_session']);cleanup.assert_called_once_with(child,5);self.assertEqual(namespace['processes'],[])
        with mock.patch.object(qualifier.signal,'getsignal',return_value=qualifier.signal.SIG_IGN),mock.patch.object(qualifier.subprocess,'Popen') as launch:
            with self.assertRaisesRegex(RuntimeError,'default SIGCHLD'):namespace['spawn']({'label':'node','key':'private'},{},True,owned_session=True,owned_deadline=5)
        launch.assert_not_called()

    def test_phase_schema_missing_proofs_cannot_persist_completion(self):
        case=BrowserScope2Tests()
        changes=[lambda x:x['sdk_runtime_probe'].pop('auth_save_sdk'),lambda x:x['sdk_runtime_probe']['auth_save_sdk'].update(version=True),lambda x:x['sdk_runtime_probe']['auth_save_sdk'].update(version=0),lambda x:x['sdk_runtime_probe']['auth_save_sdk']['sdk'].pop(),lambda x:x['sdk_runtime_probe']['auth_save_sdk']['sdk'][1].update(passed=True),lambda x:x['sdk_runtime_probe']['auth_save_sdk']['sdk'][0].update(token='phase-private-canary')]
        with tempfile.TemporaryDirectory(prefix='scope2-phase-pure-',dir=qualifier.FIXTURES) as directory:
            pathlib.Path(directory).chmod(0o700)
            for change in changes:
                evidence=case.evidence();change(evidence)
                with self.assertRaises(RuntimeError):qualifier.persist_browser_scope2_evidence(directory,evidence,'b'*64,case.controller())
                self.assertEqual(list(pathlib.Path(directory).iterdir()),[])

    def test_synchronous_callback_keyword_is_required_on_scope2_controller(self):
        case=BrowserScope2Tests();public=case.evidence()['consumer'];callback=mock.Mock(return_value={'phase':'policy-auth-saved','sequence':1,'status':'pass'})
        controller=case.controller();controller.run_ui=mock.Mock(return_value=public)
        def invoke(ui,catalog):return ui({'four':'private-memory-only'},callback),case.evidence()['sdk_runtime_probe']
        with mock.patch.object(qualifier,'verify_browser_api_listener',return_value=True):
            result=qualifier.run_browser_dashboard_scope2(controller,{'stage':'development','api_port':18765},mock.Mock(),invoke,mock.Mock())
        self.assertTrue(result['acceptance_complete']);self.assertIs(controller.run_ui.call_args.kwargs['on_policy_auth_saved'],callback)

class BrowserPhaseNaturalExitTests(unittest.TestCase):
    def child(self):return mock.Mock(pid=123456,returncode=None)

    def absent(self,pid,sig):
        self.assertEqual((pid,sig),(123456,0));raise ProcessLookupError()

    def test_valid_closed_frame_zero_natural_exit_uses_only_postjoin_zero_signal(self):
        child=self.child();events=[]
        def wait(**kwargs):
            self.assertGreater(kwargs['timeout'],0);self.assertLessEqual(kwargs['timeout'],.15);events.append('wait');child.returncode=0;return 0
        child.wait.side_effect=wait
        def absent(pid,sig):events.append(sig);self.assertEqual(child.returncode,0);self.absent(pid,sig)
        with mock.patch.object(qualifier.os,'killpg',side_effect=absent),mock.patch.object(qualifier.time,'monotonic',return_value=0):
            self.assertTrue(qualifier.finish_browser_phase_child(child,.5,natural=True))
        self.assertEqual(events,['wait',0]);child.wait.assert_called_once();child.stdin.close.assert_called_once();child.stdout.close.assert_called_once()
        for name in ('poll','communicate','terminate','kill'):getattr(child,name).assert_not_called()

    def test_natural_nonzero_remaining_group_and_uncertain_wait_never_signal(self):
        for mode in ('nonzero','group-present','wait-error','inconsistent-wait','bool-status','bool-result'):
            child=self.child()
            def wait(**kwargs):
                if mode=='wait-error':raise OSError('private-canary')
                if mode!='inconsistent-wait':child.returncode=False if mode=='bool-status' else 1 if mode=='nonzero' else 0
                return False if mode=='bool-result' else 1 if mode=='nonzero' else 0
            child.wait.side_effect=wait
            def observe(pid,sig):
                self.assertEqual((pid,sig),(123456,0))
                if mode!='group-present':raise ProcessLookupError()
            with mock.patch.object(qualifier.os,'killpg',side_effect=observe),mock.patch.object(qualifier.time,'monotonic',return_value=0):
                with self.assertRaisesRegex(RuntimeError,'scope2 phase owned cleanup failed'):qualifier.finish_browser_phase_child(child,.5,natural=True)
            child.stdin.close.assert_called_once();child.stdout.close.assert_called_once()

    def test_natural_timeout_keeps_failure_after_only_proven_unreaped_cleanup(self):
        child=self.child();events=[];waits=0
        def wait(**kwargs):
            nonlocal waits
            waits+=1;events.append('wait'+str(waits))
            if waits==1:raise qualifier.subprocess.TimeoutExpired('owned',kwargs['timeout'])
            child.returncode=-9;return -9
        child.wait.side_effect=wait
        def kill(pid,sig):
            self.assertEqual(pid,child.pid);events.append(sig)
            if child.returncode is not None:self.assertEqual(sig,0);raise ProcessLookupError()
        with mock.patch.object(qualifier.os,'killpg',side_effect=kill),mock.patch.object(qualifier.time,'monotonic',return_value=0),mock.patch.object(qualifier.time,'sleep'):
            with self.assertRaisesRegex(RuntimeError,'cleanup failed'):qualifier.finish_browser_phase_child(child,.5,natural=True)
        self.assertEqual(events[:4],['wait1',qualifier.signal.SIGTERM,qualifier.signal.SIGKILL,'wait2']);self.assertTrue(all(x==0 for x in events[4:]));child.stdin.close.assert_called_once();child.stdout.close.assert_called_once()

    def test_timeout_with_reaped_state_never_signals_or_becomes_success(self):
        child=self.child()
        def wait(**kwargs):child.returncode=0;raise qualifier.subprocess.TimeoutExpired('owned',kwargs['timeout'])
        child.wait.side_effect=wait
        with mock.patch.object(qualifier.os,'killpg',side_effect=self.absent),mock.patch.object(qualifier.time,'monotonic',return_value=0):
            with self.assertRaisesRegex(RuntimeError,'cleanup failed'):qualifier.finish_browser_phase_child(child,.5,natural=True)
        child.wait.assert_called_once();child.stdin.close.assert_called_once();child.stdout.close.assert_called_once()

    def test_pipe_close_error_after_natural_join_attempts_both_and_fails(self):
        child=self.child()
        def wait(**kwargs):child.returncode=0;return 0
        child.wait.side_effect=wait;child.stdin.close.side_effect=OSError('private-canary')
        with mock.patch.object(qualifier.os,'killpg',side_effect=self.absent),mock.patch.object(qualifier.time,'monotonic',return_value=0):
            with self.assertRaisesRegex(RuntimeError,'cleanup failed'):qualifier.finish_browser_phase_child(child,.5,natural=True)
        child.stdin.close.assert_called_once();child.stdout.close.assert_called_once()

    def test_natural_failure_in_actual_parent_continuation_returns_no_ack_or_reset(self):
        case=BrowserScope2PhaseTests();reset=[]
        def ui(payload,callback):callback(dict(case.event));reset.append(True);return {}
        def observe(*args,**kwargs):
            if kwargs:
                child=self.child();child.wait.side_effect=OSError('private-canary')
                with mock.patch.object(qualifier.os,'killpg',side_effect=self.absent),mock.patch.object(qualifier.time,'monotonic',return_value=0):qualifier.finish_browser_phase_child(child,.5,natural=True)
            return case.observer(*args,**kwargs)
        with self.assertRaisesRegex(RuntimeError,'payload suppressed'):case.fixture(ui,observe)
        self.assertEqual(reset,[])

    def test_only_successful_closed_frame_selects_natural_wait_and_reserve_is_unchanged(self):
        tree=ast.parse(SCRIPT.read_text());outer=next(n for n in tree.body if isinstance(n,ast.FunctionDef) and n.name=='_run_sdk_applications');observe=next(n for n in outer.body if isinstance(n,ast.FunctionDef) and n.name=='observe_scope2')
        text=ast.get_source_segment(SCRIPT.read_text(),observe)
        self.assertIn('natural=result is not None',text);self.assertIn('-(.5 if auth else 0)',text)
        spawn=next(n for n in outer.body if isinstance(n,ast.FunctionDef) and n.name=='spawn');source=ast.get_source_segment(SCRIPT.read_text(),spawn)
        self.assertIn('if not owned_session:processes.append(process)',source)
        self.assertIn('if owned_session:finish_browser_phase_child(process,owned_deadline)',source)

if __name__ == '__main__':
    unittest.main()
