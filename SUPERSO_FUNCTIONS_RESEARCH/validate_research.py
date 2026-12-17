"""Fresh static engineering validation. Default --check is read-only; --report writes only research report.
No application, database, worker, binary transfer or security workload is executed.
"""
import sys
sys.dont_write_bytecode=True
from pathlib import Path
import argparse,ast,copy,hashlib,json,re,subprocess,math
import jsonschema
import research_tools
P=Path(__file__).resolve().parent;ROOT=P.parent

def main(argv=None):
 parser=argparse.ArgumentParser(description=__doc__);parser.add_argument('--check',action='store_true');parser.add_argument('--report',action='store_true');parser.add_argument('--final',action='store_true');args=parser.parse_args(argv)
 checks=[]
 def check(name,condition,detail):checks.append({'check':name,'passed':bool(condition),'detail':detail})
 def load(name):return json.loads((P/name).read_text())
 api=load('openapi.functions.proposed.json');S=api['components']['schemas'];E=load('ENDPOINT_INVENTORY.json');D=load('schema.proposed.json');C=load('DATABASE_CONSTRAINT_INVENTORY.json');T=load('TEST_CASE_INVENTORY.json');I=load('IMPLEMENTATION_TASK_INVENTORY.json');SDK=load('SDK_METHOD_INVENTORY.json');UI=load('DASHBOARD_SCREEN_INVENTORY.json');R=load('REQUIREMENT_INVENTORY.json')
 required=['README.md']+[next((f.name for f in P.glob(f'{i:02}_*.md')),f'MISSING{i}') for i in range(27)]
 check('Required substantive documents',len(set(required))==28 and all((P/n).is_file() and (P/n).stat().st_size>500 for n in required),required)
 identity=lambda data:{(x['id'],x['method'].upper(),x['path']) for x in data}
 actual={(op['operationId'],method.upper(),path) for path,methods in api['paths'].items() for method,op in methods.items()}
 check('Endpoint ID + method + exact path parity',identity(E)==actual and len(actual)==len(E)==79,{'operations':len(actual)})
 bad=copy.deepcopy(E);bad[0]['method']='GET';method_detected=identity(bad)!=actual;bad=copy.deepcopy(E);bad[0]['path']+='/wrong';path_detected=identity(bad)!=actual;bad=copy.deepcopy(E);bad[0]['id']='WRONG'
 check('Parity negative mutation fixtures',method_detected and path_detected and identity(bad)!=actual,'Independent ID/method/path mutations each detected, in memory only')
 schemas_ok=[];schema_errors=[];refs=[]
 def walk(v):
  if isinstance(v,dict):
   if '$ref' in v:
    cur=api
    try:
     if not v['$ref'].startswith('#/'):raise KeyError('nonlocal')
     for key in v['$ref'][2:].split('/'):cur=cur[key]
    except KeyError:refs.append(v['$ref'])
   for x in v.values():walk(x)
  elif isinstance(v,list):
   for x in v:walk(x)
 walk(api);check('All local schema references',not refs,refs)
 for name,schema in S.items():
  try:jsonschema.Draft202012Validator.check_schema(schema)
  except Exception as e:schema_errors.append(name+': '+str(e))
 def valid(schema,value):
  def finite(x,depth=0):
   if depth>32:return False
   if isinstance(x,float) and not math.isfinite(x):return False
   if isinstance(x,int) and not isinstance(x,bool) and abs(x)>9007199254740991:return False
   if isinstance(x,dict):return all(finite(k,depth+1) and finite(v,depth+1) for k,v in x.items())
   if isinstance(x,list):return all(finite(v,depth+1) for v in x)
   return True
  return finite(value) and not list(jsonschema.Draft202012Validator({**schema,'components':api['components']},format_checker=jsonschema.FormatChecker()).iter_errors(value))
 json_examples=0;binary_examples=0;binaryroutes=[];example_errors=[];params=[];auth=[];outcomes=[]
 for path,methods in api['paths'].items():
  for method,op in methods.items():
   id=op['operationId']
   expected=set(re.findall(r'{(\w+)}',path));declared={p['name'] for p in op['parameters'] if p['in']=='path'}
   if expected!=declared:params.append(id)
   if not op.get('security') or not op.get('x-authorization'):auth.append(id)
   for sec in op.get('security',[]):
    if set(sec)-set(api['components']['securitySchemes']):auth.append(id)
   contents=[('request',op.get('requestBody',{}).get('content',{}))]+[(status,r.get('content',{})) for status,r in op['responses'].items()]
   for side,content in contents:
    for media,c in content.items():
     examples=([c['example']] if 'example' in c else [])+[v['value'] for v in c.get('examples',{}).values() if 'value' in v]
     for value in examples:
      if media=='application/json':
       json_examples+=1
       if not valid(c['schema'],value):example_errors.append(id+' '+side)
       if side.startswith('2') and id in ['A01','M32']:
        data=value['data']
        if side=='200' and (data['kind']!='completed' or data['execution']['state']!=data['result']['state'] or data['execution']['id']!=data['result']['execution_id']):outcomes.append(id)
        if side=='202' and data['kind']!='accepted':outcomes.append(id)
      elif media=='application/octet-stream':
       binary_examples+=1;binaryroutes.append(id+' '+side)
       if c['schema']!={'type':'string','format':'binary'} or not isinstance(value,str):example_errors.append(id+' binary annotation')
 check('JSON Schema definitions',not schema_errors,schema_errors)
 check('Supported JSON examples',not example_errors,{'json_examples':json_examples,'errors':example_errors})
 check('Binary examples counted separately',binary_examples==4,{'binary_examples':binary_examples,'routes':binaryroutes,'scope':'schema/annotation only; future byte transfer/digest/caps tests remain pending'})
 check('Path parameter and auth coverage',not params and not auth,{'path_errors':params,'auth_errors':auth})
 check('Invocation response semantic examples',not outcomes,outcomes)
 # Public runtime fields have a single identifier type throughout the wire surface.
 runtime_errors=[]
 for name,schema in S.items():
  props=schema.get('properties',{})
  if 'runtime_id' in props and props['runtime_id']!={'$ref':'#/components/schemas/RuntimeKey'}:runtime_errors.append(name)
  if 'runtime_ids' in props and props['runtime_ids']['items']!={'$ref':'#/components/schemas/RuntimeKey'}:runtime_errors.append(name)
 check('Runtime public-key/internal-UUID semantics',not runtime_errors and S['Runtime']['properties']['id']=={'$ref':'#/components/schemas/RuntimeKey'} and not valid(S['RuntimeKey'],'00000000-0000-4000-8000-000000000001'),runtime_errors or 'RuntimeKey on wire, UUID internal; UUID fixture rejected')
 negative=[not valid(S['Finish'],{'outcome':'succeeded'}),not valid(S['ExecutionResult'],{'execution_id':'00000000-0000-4000-8000-000000000001','expires_at':'2026-12-06T14:00:00Z','state':'succeeded'}),not valid(S['RetryPolicy'],{'mode':'none','max_attempts':3,'side_effects':'none'})]
 negative += [not valid(S['JSONValue'],float('nan')),not valid(S['JSONValue'],float('inf')),not valid(S['JSONValue'],9007199254740992)]
 check('Impossible finish/result/retry/nonfinite JSON rejected',all(negative),negative)
 # All allowed broker action variants, not only the first example.
 broker_results=[];U='00000000-0000-4000-8000-000000000001'
 for action in S['BrokerCall']['properties']['action']['enum']:
  service=action.split('.')[0];resource={'database':'database/collections/notes/documents/example','storage':'storage/files/'+U,'realtime':'realtime/channels/example'}[service]
  body={'execution_id':U,'execution_attempt_id':U,'lease_generation':1,'operation_id':U,'service':service,'action':action,'resource':resource,'input':{'data':{}} if action.endswith(('.create','.update')) else {'event':'example','data':{}} if service=='realtime' else {}}
  good=valid(S['BrokerCall'],body);badresource=copy.deepcopy(body);badresource['resource']='storage/files/'+U if service!='storage' else 'database/collections/notes/documents/example';resource_denied=not valid(S['BrokerCall'],badresource);body['service']='storage' if service!='storage' else 'database';bad=not valid(S['BrokerCall'],body);broker_results.append({'action':action,'positive':good,'wrong_service_denied':bad,'wrong_resource_denied':resource_denied})
 check('Every broker action semantic fixture',all(x['positive'] and x['wrong_service_denied'] and x['wrong_resource_denied'] for x in broker_results),broker_results)
 check('Lease identity and CAS response fields',S['Lease']['properties']['generation']['minimum']>=1 and 'lease_id' in S['LeaseProof']['required'] and 'attempt_id' not in S['LeaseProof']['properties'] and 'revision' in S['Schedule']['required'] and 'expected_revision' not in S['Schedule']['properties'] and 'http_secret_version_id' in S['Trigger']['properties'],'Generic physical lease, execution-only attempt, schedule CAS and signed-trigger reference')
 # Concrete SQL inventory, same-parent FKs, column references and output parity.
 tables={t['name']:t for t in D};columns={t['name']:{x.split()[0] for x in t['columns']} for t in D};sqlerrors=[]
 for c in C:
  expr=c['expression'];table=c['table']
  if c['kind']=='FOREIGN KEY':
   m=re.match(r'FOREIGN KEY\(([^)]+)\) REFERENCES (\w+)\(([^)]+)\)',expr)
   if not m:sqlerrors.append(c['id']);continue
   local,target,remote=m.groups()
   if set(local.split(','))-columns[table]:sqlerrors.append(c['id']+' local missing')
   if target!='projects':
    if target not in tables or set(remote.split(','))-columns.get(target,set()):sqlerrors.append(c['id']+' target missing')
    elif remote!='id' and not any(x['table']==target and x['kind']=='UNIQUE' and x['expression']=='UNIQUE('+remote+')' for x in C):sqlerrors.append(c['id']+' target not unique')
  if c['kind']=='UNIQUE':
   fields=expr[7:-1].split(',')
   if set(fields)-columns[table]:sqlerrors.append(c['id']+' unique missing column')
 check('Concrete schema constraint references and keys',len(D)==31 and len({c['id'] for c in C})==len(C) and not sqlerrors,{'entities':len(D),'constraints':len(C),'errors':sqlerrors})
 check('Catalog expressions synchronized',all(t['keys']==';'.join(c['expression'] for c in C if c['table']==t['name']) and set(t['constraints'])=={c['id'] for c in C if c['table']==t['name']} for t in D),'No stale legacy FK/uniqueness/comment fields')
 target={e['id']:e for e in E}
 check('SDK exact endpoint mappings',len(SDK)==5 and all(m['endpoint_id'] in target and m['path']==target[m['endpoint_id']]['method']+' '+target[m['endpoint_id']]['path'] and m['endpoint_id'].startswith('A') for m in SDK),'5 public methods per SDK; all exact method/path mappings; no management/worker exports')
 ui_bad=[]
 for ui in UI:
  if not all(field in ui for field in ['api_dependencies','permissions','components','interactions','validation','responsive','states']):ui_bad.append(ui['id'])
  if set(ui['states'])!={'loading','empty','success','error','unauthorized','timeout','disconnected'}:ui_bad.append(ui['id'])
  if any(id not in target for id in research_tools.expand_ids(ui['api_dependencies'])):ui_bad.append(ui['id'])
 check('Dashboard complete workflow specifications',len(UI)==20 and not ui_bad,ui_bad or '20 workflows with exact APIs,permissions,components,validation,responsiveness,7states')
 testids={t['id'] for t in T};mapped={x for r in R for x in r['verification']};rids={r['id'] for r in R}
 check('Full requirement/test traceability',len(rids)==len(R) and mapped==testids and all(r['verification'] and r.get('document') and (P/r['document']).exists() for r in R),{'requirements':len(R),'tests':len(T),'unmapped':sorted(testids-mapped),'unknown':sorted(mapped-testids)})
 check('Every entity/constraint/control/runtime/task traced',all('DB:'+d['name'] in rids for d in D) and all('DB:'+c['id'] in rids for c in C) and all(f'SEC{i:02}' in rids for i in range(1,13)) and all('RUNTIME:'+n in rids for n in ['JAVASCRIPT','TYPESCRIPT','GO','PYTHON','DART']) and all(i['id'] in rids for i in I),'Database,security,5languages,implementation tasks all have test coverage')
 check('Trace constraint text matches catalog',all(next(r for r in R if r['id']=='DB:'+c['id'])['requirement']==c['expression'] for c in C),'Every constraint trace row carries the current expression')
 fields={'objective','scope','dependencies','source_modules','database','api','sdk','dashboard','security','tests','acceptance','rollback','approvals'};graph={t['id']:t['dependencies'] for t in I};visiting=set();visited=set()
 def visit(id):
  if id in visiting:return False
  if id in visited:return True
  if id not in graph:return False
  visiting.add(id)
  if not all(visit(d) for d in graph[id]):return False
  visiting.remove(id);visited.add(id);return True
 check('Implementation task graph and complete impacts',all(fields<=t.keys() for t in I) and all(visit(id) for id in graph),'Required fields + dependency DAG')
 check('Final full-platform acceptance gate',set(graph.get('IMP17',[]))=={'IMP14','IMP15','IMP16'} and 'T-PLATFORM-FULL' in testids,'First release cannot imply complete5language+trigger platform')
 check('Implementation lifecycle valid; full runtime specifications remain unevidenced',all(t['status']=='pending' for t in T) and all(t['status'] in {'pending','in-progress','approval','blocked'} for t in I),'Owner authorized implementation; no whole implementation task, runtime,security,infrastructure or release approval fabricated')
 rendered=research_tools.render();drift=[n for n,s in rendered.items() if not (P/n).exists() or (P/n).read_text()!=s]
 check('Generated artifacts exact check mode',not drift,drift)
 def fingerprints():return {str(f.relative_to(P)):hashlib.sha256(f.read_bytes()).hexdigest() for f in P.rglob('*') if f.is_file()}
 before=fingerprints();syntax=[]
 for file in P.glob('*.py'):
  try:ast.parse(file.read_text())
  except SyntaxError as e:syntax.append(str(e))
 helpers=[f.stem for f in P.glob('*.py')]
 program='import sys,importlib;sys.dont_write_bytecode=True;'+''.join('importlib.import_module('+repr(name)+');' for name in helpers)
 result=subprocess.run([sys.executable,'-B','-c',program],cwd=P,capture_output=True,text=True)
 after=fingerprints();check('All helper imports are read-only and syntax-valid',not syntax and result.returncode==0 and before==after,{'syntax':syntax,'returncode':result.returncode,'stderr':result.stderr,'changed_files':sorted(k for k in set(before)|set(after) if before.get(k)!=after.get(k))})
 # Inspect all Markdown links, including anchors; generated headings have conservative GitHub slug.
 links=[]
 for file in P.glob('*.md'):
  for raw in re.findall(r'\]\(([^)]+)\)',file.read_text()):
   dest=raw.strip().strip('<>')
   if dest.startswith(('http:','https:','mailto:')):continue
   path,sep,anchor=dest.partition('#');other=(file.parent/path) if path else file
   if not other.exists():links.append(file.name+': '+raw)
   elif anchor and other.suffix=='.md':
    headings=[re.sub(r'[^\w\- ]','',x.lower()).replace(' ','-') for x in re.findall(r'^#+\s+(.+)$',other.read_text(),re.M)]
    if anchor not in headings:links.append(file.name+': missing anchor '+raw)
 check('All local links and anchors resolve',not links,links)
 baseline=load('SOURCE_BASELINE.json');changed=[name for name,h in baseline.items() if not (ROOT/name).is_file() or hashlib.sha256((ROOT/name).read_bytes()).hexdigest()!=h]
 check('Existing source file fingerprints preserved',not changed,{'captured_files':len(baseline),'changed':changed,'exclusions':'Original ignored/dependency/local/env/credential-named exclusion policy; no credential values inspected'})
 gitbefore=[s for s in (P/'BASELINE_GIT_STATUS.txt').read_text().splitlines() if 'SUPERSO_FUNCTIONS_RESEARCH/' not in s];now=subprocess.check_output(['git','status','--short'],cwd=ROOT).decode().splitlines();now=[s for s in now if 'SUPERSO_FUNCTIONS_RESEARCH/' not in s]
 check('Pre-existing Git changes preserved',gitbefore==now,'Existing staged/unstaged/untracked status identical; research folder only added')
 if args.final:
  status=load('MISSION_STATUS.json');check('Documentation done; seven distinct tracks',status['research_documentation']['status']=='done' and status['documentation_validation']['status']=='done' and status['runtime_verification']['status']=='pending' and status['release_authorization']['status']=='pending' and all(status[k]['status'] in {'pending','in-progress','blocked'} for k in ['architecture_authorization','infrastructure_qualification','implementation']),'Research completion does not imply future approvals')
 if args.final:
  independent=load('INDEPENDENT_REVIEW.json');check('Independent static review accepted',independent['disposition'].startswith('Accepted') and 'not' in independent['disposition'].lower(),'Independent documentation review, no operational approval')
  proof=load('READ_ONLY_CHECK_EVIDENCE.json');check('Actual CLI check modes preserve all artifact bytes',proof.get('unchanged') is True and all(x['returncode']==0 for x in proof.get('commands',[])),proof)
  manifest=load('ARTIFACT_MANIFEST.json');merrors=[]
  for row in manifest.get('entries',[]):
   if row.get('sha256') and (not (P/row['path']).is_file() or hashlib.sha256((P/row['path']).read_bytes()).hexdigest()!=row['sha256']):merrors.append(row['path'])
  actualfiles={str(f.relative_to(P)) for f in P.rglob('*') if f.is_file()}
  check('Final artifact manifest exact coverage and hashes',not merrors and {r['path'] for r in manifest.get('entries',[])}==actualfiles,{'artifacts':len(actualfiles),'changed':merrors,'self_report_exclusions':manifest.get('hash_exclusions')})
 counts={'total_artifacts':sum(f.is_file() for f in P.rglob('*')),'markdown_documents':len(list(P.glob('*.md'))),'endpoints':len(E),'database_entities':len(D),'database_constraints':len(C),'npm_methods':len(SDK),'flutter_methods':len(SDK),'dashboard_screens':len(UI),'test_specifications':len(T),'implementation_tasks':len(I),'requirement_nodes':len(R),'json_examples':json_examples,'binary_examples':binary_examples}
 report={'date':'2026-12-06','kind':'Fresh static documentation/schema/semantic validation; independent static review separate','checks':checks,'passed':sum(x['passed'] for x in checks),'failed':sum(not x['passed'] for x in checks),'counts':counts,'limits':'No DB migration, runtime execution, binary transfer, isolation/provider security test, deploy or publication. SQL structural/reference/render validation only, not PostgreSQL execution/full grammar qualification. Supported JSON Schema Draft2020-12 + explicit semantic fixtures, not a full external OpenAPI-linter certification.'}
 if args.report:(P/'DOCUMENTATION_CHECKS.json').write_text(json.dumps(report,indent=2)+'\n')
 print(json.dumps(report,indent=2));return bool(report['failed'])
if __name__=='__main__':sys.exit(main())
