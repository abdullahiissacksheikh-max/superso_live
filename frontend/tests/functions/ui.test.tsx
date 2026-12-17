import assert from 'node:assert/strict';
import { test } from 'node:test';
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { MemoryRouter, Route, Routes, Link, Outlet, useParams } from 'react-router-dom';
import { execFileSync } from 'node:child_process';
import api, { ApiError } from '../../src/services/api';
import { functionsService, functionsWorkspaceService as svc, type FunctionDefinition, type FunctionRuntime } from '../../src/services/functions.service';
import FunctionsOverview from '../../src/pages/projects/functions/FunctionsOverview';
import OperationStatus from '../../src/components/functions/OperationStatus';
import FunctionsProjectSettings from '../../src/pages/projects/functions/FunctionsProjectSettings';
import FunctionsWorkspace from '../../src/pages/projects/functions/FunctionsWorkspace';
import { FunctionsProjectPanel } from '../../src/pages/projects/functions/FunctionsWorkspace';
import { useAction, FunctionButton, ActionStatus } from '../../src/components/functions/shared';
import { useState } from 'react';
import { SecretsPanel } from '../../src/pages/projects/functions/panels/ConfigurationPanels';
import { packageSource } from '../../src/pages/projects/functions/sourceArchive';
import { parseFunctionInput } from '../../src/pages/projects/functions/panels/ExecutionPanels';
import { BuildsPanel, VersionsPanel, DeploymentsPanel } from '../../src/pages/projects/functions/panels/LifecyclePanels';
const fid='00000000-0000-4000-8000-000000000001', eid='00000000-0000-4000-8000-000000000002', key='00000000-0000-4000-8000-000000000003';
const fn:FunctionDefinition={id:fid,project_id:'A',environment:'development',name:'hello',runtime_id:'node-js-qualified-v1-linux-amd64',enabled:true,state:'enabled',generation:2,active_deployment_id:eid,created_at:'2026-12-11T00:00:00Z',updated_at:'2026-12-11T00:00:00Z'};
const runtime:FunctionRuntime={id:fn.runtime_id,language:'JavaScript',toolchain_version:'qualified-test',image_digest:'sha256:'+ 'a'.repeat(64),adapter_digest:'sha256:'+'b'.repeat(64),os:'linux',arch:'amd64',protocol:'superso.functions/1',status:'qualified',capabilities:[],family:'node'};
const page=<T,>(items:T[]=[])=>({items,page:{next_cursor:null,has_more:false}});
const execution={id:eid,project_id:'A',environment:'development' as const,created_at:'2026-12-11T00:00:00Z',function_id:fid,deployment_id:eid,state:'queued' as const,attempt_count:0,deadline_at:'2026-12-11T00:01:00Z',cancel_requested:false};
function deferred<T>(){let resolve!:(value:T)=>void;const promise=new Promise<T>(r=>{resolve=r;});return{promise,resolve};}
async function flush(){for(let i=0;i<5;i++)await act(async()=>{await Promise.resolve();});}
async function mount(element:React.ReactNode,path='/dashboard/projects/A/functions',projectContext?:{project:{id:string;name?:string;environment:'development'|'production'}},navigation:{A:string;B:string}={A:'A',B:'B'}) {
  const el=document.createElement('div');document.body.replaceChildren(el);const root=createRoot(el);
  await act(async()=>root.render(<MemoryRouter initialEntries={[path]}><nav><Link to={`/dashboard/projects/${navigation.A}/functions`}>Project A</Link><Link to={`/dashboard/projects/${navigation.B}/functions`}>Project B</Link><Link to={`/dashboard/projects/${navigation.A}/functions/${fid}/versions`}>Project A function</Link><Link to={`/dashboard/projects/${navigation.B}/functions/${fid}/versions`}>Project B function</Link></nav><Routes><Route element={<Outlet context={projectContext}/>}><Route path="/dashboard/projects/:id/functions" element={element}/><Route path="/dashboard/projects/:id/functions/:functionId/*" element={element}/></Route></Routes></MemoryRouter>));
  await flush();return{el,unmount:()=>act(()=>root.unmount())};
}
function button(el:Element,label:string){const b=[...el.querySelectorAll('button')].find(b=>b.textContent?.trim()===label);assert.ok(b,`Missing button ${label}`);return b;}
async function click(el:Element){await act(async()=>{el.dispatchEvent(new MouseEvent('click',{bubbles:true,cancelable:true}));});await flush();}
async function fill(el:HTMLInputElement|HTMLTextAreaElement,value:string){const proto=el instanceof HTMLInputElement?HTMLInputElement.prototype:HTMLTextAreaElement.prototype;await act(async()=>{Object.getOwnPropertyDescriptor(proto,'value')!.set!.call(el,value);el.dispatchEvent(new Event('input',{bubbles:true}));});await flush();}
async function submit(form:HTMLFormElement){await act(async()=>{form.dispatchEvent(new Event('submit',{bubbles:true,cancelable:true}));});await flush();}
function resetMetadata(){functionsService.list=async()=>page();functionsService.runtimes=async()=>page([runtime]);functionsService.get=async()=>fn;}
async function createForm(el:Element){await click(button(el,'Create function'));const form=el.querySelector('form')!;await fill(form.querySelector('input')!,'hello');return form;}

test('metadata pending create remains busy during search refresh and uses one mutation',async()=>{
  resetMetadata();const pending=deferred<FunctionDefinition>();let calls=0;functionsService.create=async()=>{calls++;return pending.promise;};
  const projectA='00000000-0000-4000-8000-000000000010',projectB='00000000-0000-4000-8000-000000000011';
  const h=await mount(<FunctionsOverview/>,`/dashboard/projects/${projectA}/functions`,{project:{id:projectA,name:'Fixture A',environment:'development'}},{A:projectA,B:projectB});try{const form=await createForm(h.el);await submit(form);await fill(h.el.querySelector('input[type="search"]')!,'search');assert.equal(form.getAttribute('aria-busy'),'true');assert.equal((form.querySelector('button[type="submit"]') as HTMLButtonElement).disabled,true);await submit(form);assert.equal(calls,1);await act(async()=>pending.resolve({...fn,project_id:projectA}));await flush();assert.ok(h.el.textContent?.includes('Created hello.'));}finally{await h.unmount();}
});
test('late A create is rejected after A to B to A visit',async()=>{
  resetMetadata();const visits:string[]=[];functionsService.list=async project=>{visits.push(project);return page();};const pending=deferred<FunctionDefinition>();functionsService.create=async()=>pending.promise;
  const projectA='00000000-0000-4000-8000-000000000010',projectB='00000000-0000-4000-8000-000000000011';
  const h=await mount(<FunctionsOverview/>,`/dashboard/projects/${projectA}/functions`,{project:{id:projectA,name:'Fixture A',environment:'development'}},{A:projectA,B:projectB});try{await submit(await createForm(h.el));await click([...h.el.querySelectorAll('a')].find(a=>a.textContent==='Project B')!);await click([...h.el.querySelectorAll('a')].find(a=>a.textContent==='Project A')!);await act(async()=>pending.resolve({...fn,project_id:projectA,name:'stale-created'}));await flush();assert.ok(!h.el.textContent?.includes('Created stale-created.'));assert.ok(!h.el.querySelector('form'));assert.equal(button(h.el,'Create function').disabled,false);assert.deepEqual(visits,[projectA,projectB,projectA]);}finally{await h.unmount();}
});
test('synchronous bounded wait can return accepted without claiming completion',async()=>{
  resetMetadata();let request:unknown;const original=svc.invoke;svc.invoke=async(p,f,input,mode,k)=>{request={p,f,input,mode,k};return{kind:'accepted',execution};};
  const h=await mount(<FunctionsWorkspace/>,`/dashboard/projects/A/functions/${fid}/run`);try{await submit(h.el.querySelector('form')!);assert.ok(h.el.textContent?.includes('Execution accepted; completion pending'));assert.ok(!h.el.textContent?.includes('Execution completed'));assert.deepEqual({...request as object,k:undefined},{p:'A',f:fid,input:{},mode:'sync',k:undefined});assert.match((request as {k:string}).k,/^[a-f0-9-]{36}$/);}finally{svc.invoke=original;await h.unmount();}
});
test('hostile log text is escaped and incomplete collection remains visible',async()=>{
  resetMetadata();const oldExec=svc.execution,oldLogs=svc.executionLogs;svc.execution=async()=>execution;svc.executionLogs=async()=>({items:[{sequence:1,timestamp:'2026-12-11T00:00:00Z',source:'user',severity:'info',message:'<img src=x onerror="globalThis.hacked=true">'}],next_cursor:null,complete:false,truncated:true});
  const h=await mount(<FunctionsWorkspace/>,`/dashboard/projects/A/functions/${fid}/executions/${eid}/logs`);try{assert.equal(h.el.querySelector('img'),null);assert.ok(h.el.textContent?.includes('<img src=x'));assert.ok(h.el.textContent?.includes('Logs were truncated.'));assert.ok(h.el.textContent?.includes('Log collection remains open.'));}finally{svc.execution=oldExec;svc.executionLogs=oldLogs;await h.unmount();}
});
test('unavailable histories show error rather than successful empty state',async()=>{
  resetMetadata();const original=svc.versions;svc.versions=async()=>{throw new Error('Runtime service not qualified');};
  const h=await mount(<FunctionsWorkspace/>,`/dashboard/projects/A/functions/${fid}/versions`);try{assert.ok(h.el.querySelector('[role="alert"]'));assert.ok(h.el.textContent?.includes('Runtime service not qualified'));assert.ok(!h.el.textContent?.includes('No records have been returned.'));}finally{svc.versions=original;await h.unmount();}
});
test('secret value clears before submission resolves and after failure',async()=>{
  const oldSecrets=svc.secrets,oldCreate=svc.createSecret;
  svc.secrets=async()=>page();
  let started!:(value:string)=>void,release!:()=>void;
  const submitted=new Promise<string>(resolve=>{started=resolve;});
  const pending=new Promise<void>(resolve=>{release=resolve;});
  svc.createSecret=async(_p,_name,value)=>{started(value);await pending;throw new Error('Vault unavailable');};
  const h=await mount(<SecretsPanel projectId="A"/>);
  let timeout:ReturnType<typeof setTimeout>|undefined;
  try{
    const inputs=h.el.querySelectorAll('input');
    await fill(inputs[1],'API_TOKEN');
    const password=h.el.querySelector('input[type="password"]') as HTMLInputElement;
    await fill(password,'synthetic-secret-for-test');
    await submit(h.el.querySelector('form')!);
    assert.equal(password.value,'');
    // Web Crypto completes on a later turn. Keep the service pending until
    // the field and exact submitted value have both been checked.
    const received=await Promise.race([submitted,new Promise<never>((_,reject)=>{
      timeout=setTimeout(()=>reject(new Error('Secret request was not submitted')),5000);
    })]);
    assert.equal(received,'synthetic-secret-for-test');
    assert.equal(password.value,'');
    await act(async()=>{release();await pending;});
    await flush();
    assert.equal(password.value,'');
    assert.ok(!h.el.textContent?.includes('synthetic-secret-for-test'));
    assert.ok(h.el.querySelector('[role="alert"]'));
  }finally{
    clearTimeout(timeout);release();svc.secrets=oldSecrets;svc.createSecret=oldCreate;await h.unmount();
  }
});
test('source editor creates a bounded standard ZIP without executing source',()=>{
  const manifest={runtime_id:runtime.id,entry_point:'handler.mjs',dependency_manifest:'package.json',lockfile:'package-lock.json',protocol:'superso.functions/1' as const};
  const bytes=packageSource([{path:'handler.mjs',content:'throw new Error("must never execute")'},{path:'package.json',content:'{}'},{path:'package-lock.json',content:'{}'}],manifest);
  const report=JSON.parse(execFileSync('python3',['-c','import zipfile,io,sys,json; z=zipfile.ZipFile(io.BytesIO(sys.stdin.buffer.read())); print(json.dumps({"names":z.namelist(),"crc_error":z.testzip(),"handler":z.read("handler.mjs").decode()}))'],{input:bytes,encoding:'utf8'}));assert.equal(report.crc_error,null);assert.equal(report.names.length,4);assert.ok(report.handler.includes('must never execute'));
  for(const path of ['../escape','.env','nested.zip','superso/adapter.mjs'])assert.throws(()=>packageSource([{path,content:'x'}],manifest));
  assert.throws(()=>packageSource([{path:'handler.mjs',content:'x'},{path:'HANDLER.MJS',content:'x'}],manifest));
});
test('manual JSON input rejects nonfinite, unsafe and oversize data',()=>{assert.equal(parseFunctionInput('null'),null);for(const input of ['1e999','9007199254740992','"'+'a'.repeat(262144)+'"'])assert.throws(()=>parseFunctionInput(input));});
test('shared dashboard transport maps source/build/deploy/run operations and keeps deletion CAS in query',async()=>{
  const previous=api.defaults.adapter;const calls:{url:string;method:string;data:unknown;key:string;params:unknown;contentType:unknown}[]=[];
  api.defaults.adapter=async config=>{calls.push({url:config.url!,method:config.method!,data:typeof config.data==='string'?JSON.parse(config.data):config.data,key:config.headers.get('Idempotency-Key') as string,params:config.params,contentType:config.headers.get('Content-Type')});return{status:200,statusText:'OK',headers:{},config,data:{success:true,message:'',data:{id:fid}}};};
  try{await svc.createBuild('A',fid,eid,key);await svc.activateDeployment('A',fid,eid,2,key);await svc.rollback('A',fid,eid,2,key);await svc.invoke('A',fid,{hello:'Ada'},'async',key);await svc.deleteFunction('A',fid,2,key);assert.deepEqual(calls.map(c=>[c.method,c.url]),[['post',`/projects/A/functions/${fid}/builds`],['post',`/projects/A/functions/${fid}/deployments/${eid}/activate`],['post',`/projects/A/functions/${fid}/deployments/rollback`],['post',`/projects/A/functions/${fid}/invoke`],['delete',`/projects/A/functions/${fid}`]]);assert.deepEqual(calls[1].data,{expected_generation:2});assert.deepEqual(calls[4].params,{expected_generation:2});for(const c of calls)assert.equal(c.key,key);}finally{api.defaults.adapter=previous;}
});

test('uncertain invocation reuses its idempotency key and preserves nonsecret input',async()=>{
  resetMetadata();const original=svc.invoke;const keys:string[]=[];svc.invoke=async(_p,_f,_input,_mode,k)=>{keys.push(k);if(keys.length===1)throw new Error('Request timeout');return{kind:'accepted',execution};};
  const h=await mount(<FunctionsWorkspace/>,`/dashboard/projects/A/functions/${fid}/run`);try{const form=h.el.querySelector('form')!;await fill(form.querySelector('textarea')!,'{"message":"keep me"}');await submit(form);assert.ok(h.el.textContent?.includes('may have been accepted'));assert.equal(form.querySelector('textarea')!.value,'{"message":"keep me"}');await submit(form);assert.equal(keys.length,2);assert.equal(keys[0],keys[1]);}finally{svc.invoke=original;await h.unmount();}
});
test('unqualified trigger mutation controls are disabled while metadata stays readable',async()=>{
  resetMetadata();const original=svc.triggers;svc.triggers=async()=>page();
  const h=await mount(<FunctionsWorkspace/>,`/dashboard/projects/A/functions/${fid}/triggers`);try{assert.equal(h.el.querySelector('fieldset')?.disabled,true);assert.ok(h.el.textContent?.includes('durable producer and ingress qualification'));}finally{svc.triggers=original;await h.unmount();}
});
test('activation confirmation passes the displayed generation and does not optimistically activate',async()=>{
  resetMetadata();const originalList=svc.deployments,originalActivate=svc.activateDeployment;const pending=deferred<Awaited<ReturnType<typeof svc.activateDeployment>>>();let body:unknown;
  const deployment={id:eid,project_id:'A',environment:'development' as const,created_at:'2026-12-11T00:00:00Z',function_id:fid,version_id:fid,configuration_id:fid,state:'ready' as const,cancel_requested:false};
  svc.deployments=async()=>page([deployment]);svc.activateDeployment=async(p,f,id,generation,k)=>{body={p,f,id,generation,k};return pending.promise;};
  const h=await mount(<FunctionsWorkspace/>,`/dashboard/projects/A/functions/${fid}/deployments`);try{await click(button(h.el,'Activate deployment'));assert.ok(h.el.querySelector('[role="dialog"]')?.textContent?.includes('Expected generation 2'));await click(button(h.el,'Activate'));assert.deepEqual({...body as object,k:undefined},{p:'A',f:fid,id:eid,generation:2,k:undefined});assert.ok(!h.el.textContent?.includes('Activation returned.'));await act(async()=>pending.resolve({...deployment,state:'active'}));await flush();assert.ok(!h.el.querySelector('[role="dialog"]'));}finally{svc.deployments=originalList;svc.activateDeployment=originalActivate;await h.unmount();}
});

test('source upload uses multipart archive/manifest/digest and never sets a fixed JSON content type',async()=>{
  const previous=api.defaults.adapter;let configSeen:unknown;api.defaults.adapter=async config=>{configSeen=config;return{status:201,statusText:'Created',headers:{},config,data:{success:true,message:'',data:{id:fid}}};};
  try{const manifest={runtime_id:runtime.id,entry_point:'handler.mjs',dependency_manifest:'package.json',lockfile:'package-lock.json',protocol:'superso.functions/1' as const};await svc.uploadSource('A',fid,new File(['fixture'],'source.zip',{type:'application/zip'}),manifest,'a'.repeat(64),key);const config=configSeen as {data:FormData;headers:{get:(name:string)=>unknown};url:string};assert.equal(config.url,`/projects/A/functions/${fid}/sources`);assert.equal(config.data.get('sha256'),'a'.repeat(64));assert.equal(config.data.get('manifest'),JSON.stringify(manifest));assert.equal((config.data.get('archive') as File).name,'source.zip');assert.notEqual(config.headers.get('Content-Type'),'application/json');assert.equal(config.headers.get('Idempotency-Key'),key);}finally{api.defaults.adapter=previous;}
});


test('resource navigation hides previous tenant data immediately and rejects late old responses',async()=>{
  resetMetadata();const originalVersions=svc.versions;svc.versions=async()=>page();const pendingB=deferred<FunctionDefinition>(),pendingA2=deferred<FunctionDefinition>();let visitsA=0;
  functionsService.get=async(p)=>p==='B'?pendingB.promise:(++visitsA===1?{...fn,name:'tenant-a-old'}:pendingA2.promise);
  const h=await mount(<FunctionsWorkspace/>,`/dashboard/projects/A/functions/${fid}/versions`);try{
    assert.ok(h.el.textContent?.includes('tenant-a-old'));
    await click([...h.el.querySelectorAll('a')].find(a=>a.textContent==='Project B function')!);
    assert.ok(!h.el.textContent?.includes('tenant-a-old'));
    await click([...h.el.querySelectorAll('a')].find(a=>a.textContent==='Project A function')!);
    await act(async()=>pendingB.resolve({...fn,project_id:'B',name:'tenant-b-late'}));await flush();
    assert.ok(!h.el.textContent?.includes('tenant-b-late'));assert.ok(!h.el.textContent?.includes('tenant-a-old'));
    await act(async()=>pendingA2.resolve({...fn,name:'tenant-a-current'}));await flush();assert.ok(h.el.textContent?.includes('tenant-a-current'));
  }finally{svc.versions=originalVersions;resetMetadata();await h.unmount();}
});


test('source manifest paths must match Linux filename case exactly',()=>{
  const manifest={runtime_id:runtime.id,entry_point:'Handler.mjs',dependency_manifest:'package.json',lockfile:'package-lock.json',protocol:'superso.functions/1' as const};
  assert.throws(()=>packageSource([{path:'handler.mjs',content:'x'},{path:'package.json',content:'{}'},{path:'package-lock.json',content:'{}'}],manifest),/Handler.mjs/);
  assert.throws(()=>packageSource([{path:'src',content:'x'},{path:'src/handler.mjs',content:'x'}],manifest),/collision/);
});

test('log pages preserve duplicate per-lease sequence numbers and opaque server cursors',async()=>{
  resetMetadata();const original=svc.executionLogs,oldExec=svc.execution;svc.execution=async()=>execution;const cursors:unknown[]=[];
  svc.executionLogs=async(_p,_f,_id,q)=>{cursors.push(q.cursor);return{items:q.cursor?[{sequence:1,timestamp:'2026-12-11T00:01:00Z',source:'user',severity:'info',message:'third-lease'}]:[{sequence:1,timestamp:'2026-12-11T00:00:00Z',source:'user',severity:'info',message:'first-lease'},{sequence:1,timestamp:'2026-12-11T00:00:01Z',source:'user',severity:'info',message:'second-lease'}],next_cursor:q.cursor?null:'opaque-next',complete:true,truncated:false};};
  const h=await mount(<FunctionsWorkspace/>,`/dashboard/projects/A/functions/${fid}/executions/${eid}/logs`);try{assert.ok(h.el.textContent?.includes('first-lease'));assert.ok(h.el.textContent?.includes('second-lease'));await click(button(h.el,'Next log page'));assert.ok(h.el.textContent?.includes('third-lease'));assert.deepEqual(cursors,[undefined,'opaque-next']);await click(button(h.el,'Refresh logs'));assert.ok(h.el.textContent?.includes('first-lease'));}finally{svc.executionLogs=original;svc.execution=oldExec;await h.unmount();}
});

test('project navigation clears write-only secret form and selection',async()=>{
  const original=svc.secrets;svc.secrets=async()=>page();
  const h=await mount(<FunctionsProjectPanel panel="secrets"/>);try{const password=h.el.querySelector('input[type="password"]') as HTMLInputElement;await fill(password,'synthetic-unsent-value');await click([...h.el.querySelectorAll('a')].find(a=>a.textContent==='Project B')!);assert.equal((h.el.querySelector('input[type="password"]') as HTMLInputElement).value,'');}finally{svc.secrets=original;await h.unmount();}
});

test('action scope changes reset pending busy state and ignore old completion',async()=>{
  const pending=deferred<string>();let calls=0;
  function Harness(){const [scope,setScope]=useState('A');const action=useAction(scope);return <><FunctionButton onClick={()=>setScope(s=>s==='A'?'B':'A')}>Switch scope</FunctionButton><FunctionButton isLoading={action.busy} onClick={()=>void action.run('intent',async()=>{calls++;return scope==='A'?pending.promise:'B';},'finished '+scope)}>Submit scoped action</FunctionButton><ActionStatus action={action}/></>;}
  const h=await mount(<Harness/>);try{await click(button(h.el,'Submit scoped action'));assert.equal((h.el.querySelector('button[aria-label="Submit scoped action"]') as HTMLButtonElement).disabled,true);await click(button(h.el,'Switch scope'));assert.equal((h.el.querySelector('button[aria-label="Submit scoped action"]') as HTMLButtonElement).disabled,false);await click(button(h.el,'Submit scoped action'));assert.ok(h.el.textContent?.includes('finished B'));await act(async()=>pending.resolve('old A'));await flush();assert.ok(!h.el.textContent?.includes('finished A'));assert.ok(h.el.textContent?.includes('finished B'));assert.equal(calls,2);}finally{await h.unmount();}
});

test('secret hashing is fenced before navigation and duplicate submission',async()=>{
  const oldDigest=crypto.subtle.digest.bind(crypto.subtle),oldCreate=svc.createSecret,oldSecrets=svc.secrets;const hash=deferred<ArrayBuffer>();let digestCalls=0,mutations=0;
  crypto.subtle.digest=(async()=>{digestCalls++;return hash.promise;}) as typeof crypto.subtle.digest;svc.secrets=async()=>page();svc.createSecret=async()=>{mutations++;return{id:fid,project_id:'A',environment:'development',created_at:'2026-12-11T00:00:00Z',name:'API_TOKEN',revoked:false};};
  const h=await mount(<FunctionsProjectPanel panel="secrets"/>);try{const form=h.el.querySelector('form')!;const inputs=form.querySelectorAll('input');await fill(inputs[1],'API_TOKEN');await fill(form.querySelector('input[type="password"]') as HTMLInputElement,'synthetic-value');await submit(form);await submit(form);assert.equal(digestCalls,1);await click([...h.el.querySelectorAll('a')].find(a=>a.textContent==='Project B')!);await act(async()=>hash.resolve(new ArrayBuffer(32)));await flush();assert.equal(mutations,0);assert.equal((h.el.querySelector('input[type="password"]') as HTMLInputElement).value,'');}finally{crypto.subtle.digest=oldDigest;svc.createSecret=oldCreate;svc.secrets=oldSecrets;await h.unmount();}
});


test('project settings discards old page cursor and selection on tenant navigation',async()=>{
  resetMetadata();const originalQuota=svc.quotas;svc.quotas=async()=>({max_concurrency:2,max_queue:20,max_storage_bytes:10485760,revision:1,running:0,queued:0,storage_bytes:0});
  const queries:unknown[]=[];functionsService.list=async(p,q)=>{queries.push([p,q?.cursor]);if(p==='B'&&q?.cursor)throw new Error('cross-project cursor');return {items:[{...fn,project_id:p}],page:{next_cursor:p==='A'&&!q?.cursor?'opaque-a-page2':null,has_more:p==='A'&&!q?.cursor}};};
  const h=await mount(<FunctionsProjectSettings/>);try{await click(button(h.el,'Next function page'));await click([...h.el.querySelectorAll('a')].find(a=>a.textContent==='Project B')!);assert.deepEqual(queries,[['A',undefined],['A','opaque-a-page2'],['B',undefined]]);assert.ok(!h.el.querySelector('[role="alert"]'));assert.equal((h.el.querySelector('select') as HTMLSelectElement).value,'');await click(button(h.el,'Load current project limits'));assert.equal((h.el.querySelector('input[type="number"]') as HTMLInputElement).value,'2');}finally{svc.quotas=originalQuota;resetMetadata();await h.unmount();}
});

test('mismatched immutable function and project environments block mutation panels',async()=>{
 resetMetadata();let calls=0;const original=svc.invoke;svc.invoke=async()=>{calls++;throw new Error('must not dispatch');};
 const h=await mount(<FunctionsWorkspace/>,`/dashboard/projects/A/functions/${fid}/run`,{project:{id:'A',environment:'production'}});
 try{assert.ok(h.el.querySelector('[role="alert"]')?.textContent?.includes('current project context does not match'));assert.equal(h.el.querySelector('form'),null);assert.ok(h.el.textContent?.includes('Reload project'));assert.equal(calls,0);}finally{svc.invoke=original;await h.unmount();}
});

function deferredRead<T>(){let resolve!:(value:T)=>void,reject!:(reason:Error)=>void;const promise=new Promise<T>((yes,no)=>{resolve=yes;reject=no;});return{promise,resolve,reject};}
function inspectedMetadata(el:Element,title:string){const heading=[...el.querySelectorAll('h2')].find(h=>h.textContent===title);assert.ok(heading,`Missing ${title}`);const pre=heading.closest('section')!.querySelector('pre');assert.ok(pre,`Missing ${title} metadata`);return JSON.parse(pre.textContent!);}
for(const workflow of ['builds','versions','deployments'] as const){
 for(const lateOutcome of ['response','rejection'] as const){test(`${workflow} inspection keeps latest selection after a late earlier ${lateOutcome}`,async()=>{
  resetMetadata();const original={builds:svc.builds,build:svc.build,buildLogs:svc.buildLogs,versions:svc.versions,version:svc.version,deployments:svc.deployments,deployment:svc.deployment,deploymentLogs:svc.deploymentLogs};
  const a=deferredRead<any>(),b=deferredRead<any>(),signals:AbortSignal[]=[];
  const inspectionProject=workflow==='versions'?'00000000-0000-4000-8000-000000000004':'A';
  if(workflow==='versions')functionsService.get=async()=>({...fn,project_id:inspectionProject});
  const common={project_id:inspectionProject,environment:'development' as const,created_at:fn.created_at,function_id:fid};
  const buildA={...common,id:eid,source_id:fid,state:'failed' as const,cancel_requested:false},buildB={...buildA,id:key};
  const versionA={...common,id:eid,build_id:fid,number:1,artifact_id:fid,runtime_id:runtime.id,sha256:'a'.repeat(64)},versionB={...versionA,id:key,number:2};
  const deploymentA={...common,id:eid,version_id:fid,configuration_id:fid,state:'ready' as const,cancel_requested:false},deploymentB={...deploymentA,id:key};
  const load=async(_p:string,_f:string,id:string,signal?:AbortSignal)=>{if(signal)signals.push(signal);return id===eid?a.promise:b.promise;};
  svc.builds=async()=>page([buildA,buildB]);svc.build=load;svc.buildLogs=async()=>({items:[],next_cursor:null,complete:true,truncated:false});
  svc.versions=async()=>page([versionA,versionB]);svc.version=load;
  svc.deployments=async()=>page([deploymentA,deploymentB]);svc.deployment=load;svc.deploymentLogs=async()=>({items:[],next_cursor:null,complete:true,truncated:false});
  const label=workflow==='builds'?'Inspect build and logs':workflow==='versions'?'Inspect version':'Readiness details and logs';const title=workflow==='builds'?'Build details':workflow==='versions'?'Version details':'Readiness details';
  const first=workflow==='builds'?buildA:workflow==='versions'?versionA:deploymentA,second=workflow==='builds'?buildB:workflow==='versions'?versionB:deploymentB;
  const h=await mount(<FunctionsWorkspace/>,`/dashboard/projects/${inspectionProject}/functions/${fid}/${workflow}`,workflow==='versions'?{project:{id:inspectionProject,environment:'development'}}:undefined);
  try{const buttons=[...h.el.querySelectorAll('button')].filter(v=>v.textContent?.trim()===label);assert.equal(buttons.length,2);await click(buttons[0]);await click(buttons[1]);await act(async()=>b.resolve(second));await flush();assert.equal(inspectedMetadata(h.el,title).id,key);
   await act(async()=>{if(lateOutcome==='response')a.resolve(first);else a.reject(new Error('STALE_INSPECTION_FAILURE'));});await flush();assert.equal(inspectedMetadata(h.el,title).id,key);assert.ok(!h.el.textContent?.includes('STALE_INSPECTION_FAILURE'));assert.equal(signals.length,2);assert.equal(signals[0].aborted,true);
  }finally{Object.assign(svc,original);resetMetadata();await h.unmount();}
 });}
}


function InspectionRouteUnderTest({kind}:{kind:'builds'|'versions'|'deployments'}){const{id:p='',functionId=fid}=useParams();const value={...fn,id:functionId,project_id:p};const Panel=kind==='builds'?BuildsPanel:kind==='versions'?VersionsPanel:DeploymentsPanel;return <><Link to={`/dashboard/projects/A/functions/${key}/versions`}>Another function</Link><Panel projectId={p} value={value} changed={()=>{}}/></>;}
for(const workflow of ['builds','versions','deployments'] as const){for(const target of ['project','function'] as const){test(`${workflow} pending inspection cannot cross ${target} navigation`,async()=>{
 resetMetadata();const original={builds:svc.builds,build:svc.build,buildLogs:svc.buildLogs,versions:svc.versions,version:svc.version,deployments:svc.deployments,deployment:svc.deployment,deploymentLogs:svc.deploymentLogs};const pending=deferredRead<any>(),reads:string[]=[],signals:AbortSignal[]=[];
 const common={id:eid,project_id:'A',function_id:fid,environment:'development' as const,created_at:fn.created_at};const build={...common,source_id:fid,state:'failed' as const,cancel_requested:false},version={...common,build_id:fid,number:1,artifact_id:fid,runtime_id:runtime.id,sha256:'a'.repeat(64)},deployment={...common,version_id:fid,configuration_id:fid,state:'ready' as const,cancel_requested:false};
 const list=async(p:string,f:string)=>page(p==='A'&&f===fid?[workflow==='builds'?build:workflow==='versions'?version:deployment]:[]);
 svc.builds=list as typeof svc.builds;svc.versions=list as typeof svc.versions;svc.deployments=list as typeof svc.deployments;
 const get=async(p:string,f:string,_id:string,signal?:AbortSignal)=>{reads.push(p+':'+f);if(signal)signals.push(signal);return pending.promise;};svc.build=get;svc.version=get;svc.deployment=get;svc.buildLogs=async()=>({items:[],next_cursor:null,complete:true,truncated:false});svc.deploymentLogs=svc.buildLogs;
 const h=await mount(<InspectionRouteUnderTest kind={workflow}/>,`/dashboard/projects/A/functions/${fid}/versions`);try{await click(button(h.el,workflow==='builds'?'Inspect build and logs':workflow==='versions'?'Inspect version':'Readiness details and logs'));assert.ok(h.el.querySelector('[aria-busy="true"]'));
 await click([...h.el.querySelectorAll('a')].find(a=>a.textContent===(target==='project'?'Project B function':'Another function'))!);await act(async()=>pending.resolve(workflow==='builds'?build:workflow==='versions'?version:deployment));await flush();assert.ok(![...h.el.querySelectorAll('h2')].some(h=>['Build details','Version details','Readiness details'].includes(h.textContent??'')));assert.deepEqual(reads,['A:'+fid]);assert.equal(signals[0].aborted,true);
 }finally{Object.assign(svc,original);await h.unmount();}
 });}}
test('current lifecycle inspection errors expose reconnect without leaking mismatched ancestry or fetching logs',async()=>{
 resetMetadata();const original={builds:svc.builds,build:svc.build,buildLogs:svc.buildLogs};const row={id:eid,project_id:'A',function_id:fid,environment:'development' as const,created_at:fn.created_at,source_id:fid,state:'failed' as const,cancel_requested:false};let calls=0,logs=0;svc.builds=async()=>page([row]);svc.build=async()=>{calls++;if(calls===1)throw new Error('CURRENT_INSPECTION_UNAVAILABLE');return {...row,project_id:'B'};};svc.buildLogs=async()=>{logs++;return{items:[],next_cursor:null,complete:true,truncated:false};};
 const h=await mount(<FunctionsWorkspace/>,`/dashboard/projects/A/functions/${fid}/builds`);try{await click(button(h.el,'Inspect build and logs'));assert.ok(h.el.querySelector('[role="alert"]')?.textContent?.includes('CURRENT_INSPECTION_UNAVAILABLE'));await click(button(h.el,'Reconnect'));assert.ok(h.el.querySelector('[role="alert"]')?.textContent?.includes('unavailable in this function'));assert.equal(logs,0);assert.equal(h.el.querySelector('pre'),null);}finally{Object.assign(svc,original);await h.unmount();}
});


async function chooseExecutionFailureFilter(el:Element){const select=el.querySelector('select')!;await act(async()=>{select.value='failed';select.dispatchEvent(new Event('change',{bubbles:true}));});await flush();}
for(const recovery of ['Refresh execution history','Reconnect']){test(`history ${recovery} recovers expired page cursor without losing state filter`,async()=>{
 resetMetadata();const original=svc.executions;const queries:{cursor:unknown;status:unknown}[]=[];let firstPageReads=0;
 svc.executions=async(_p,_f,q)=>{if(q?.status!=='failed')return page();queries.push({cursor:q?.cursor,status:q?.status});if(q?.cursor)throw new ApiError('The cursor expired.','INVALID_CURSOR',400);firstPageReads++;return{items:[{...execution,id:firstPageReads===1?eid:key,state:'failed'}],page:{next_cursor:'expired-opaque-page-two',has_more:true}};};
 const h=await mount(<FunctionsWorkspace/>,`/dashboard/projects/A/functions/${fid}/executions`);try{await chooseExecutionFailureFilter(h.el);await click(button(h.el,'Next page'));assert.ok(h.el.querySelector('[role="alert"]')?.textContent?.includes('INVALID_CURSOR'));assert.ok(![...h.el.querySelectorAll('button')].some(b=>b.textContent==='First page'));await click(button(h.el,recovery));assert.deepEqual(queries,[{cursor:undefined,status:'failed'},{cursor:'expired-opaque-page-two',status:'failed'},{cursor:undefined,status:'failed'}]);assert.ok([...h.el.querySelectorAll('a')].some(a=>a.textContent===key));assert.equal((h.el.querySelector('select') as HTMLSelectElement).value,'failed');assert.equal(h.el.querySelector('[role="alert"]'),null);}finally{svc.executions=original;await h.unmount();}
 });}
test('history first-page refresh discards an in-flight older cursor response',async()=>{
 resetMetadata();const original=svc.executions;const pending=deferredRead<any>(),signals:AbortSignal[]=[];let first=0;
 svc.executions=async(_p,_f,q,signal)=>{if(q?.status!=='failed')return page();if(q.cursor){if(signal)signals.push(signal);return pending.promise;}first++;return{items:[{...execution,id:first===1?eid:key,state:'failed'}],page:{next_cursor:'opaque-pending-page-two',has_more:true}};};
 const h=await mount(<FunctionsWorkspace/>,`/dashboard/projects/A/functions/${fid}/executions`);try{await chooseExecutionFailureFilter(h.el);await click(button(h.el,'Next page'));await click(button(h.el,'Refresh execution history'));assert.ok([...h.el.querySelectorAll('a')].some(a=>a.textContent===key));await act(async()=>pending.resolve(page([{...execution,id:eid,state:'failed'}])));await flush();assert.ok([...h.el.querySelectorAll('a')].some(a=>a.textContent===key));assert.ok(![...h.el.querySelectorAll('a')].some(a=>a.textContent===eid));assert.equal(signals[0].aborted,true);}finally{svc.executions=original;await h.unmount();}
});

for(const kind of ['function','secret'] as const){for(const late of ['response','rejection'] as const){test(`${kind} deletion operation keeps latest terminal refresh after late pending ${late}`,async()=>{
 resetMetadata();const old={deleteFunction:svc.deleteFunction,secrets:svc.secrets,deleteSecret:svc.deleteSecret,operation:svc.operation};const op={id:key,project_id:'A',environment:'development' as const,created_at:fn.created_at,kind:kind==='function'?'function_delete' as const:'secret_delete' as const,resource_id:fid,state:'pending' as const};
 svc.deleteFunction=async()=>op;svc.deleteSecret=async()=>op;svc.secrets=async()=>page([{id:fid,project_id:'A',environment:'development',created_at:fn.created_at,name:'SERVICE_TOKEN',revoked:false,active_version_id:null}]);const a=deferredRead<any>(),b=deferredRead<any>(),signals:AbortSignal[]=[];let gets=0;svc.operation=async(_p,_id,signal)=>{gets++;if(signal)signals.push(signal);return gets===1?a.promise:b.promise;};
 const h=await mount(kind==='function'?<FunctionsWorkspace/>:<SecretsPanel projectId="A"/>,kind==='function'?`/dashboard/projects/A/functions/${fid}/settings`:'/dashboard/projects/A/functions');
 try{await click(button(h.el,kind==='function'?'Review function deletion':'Review secret deletion'));const dialog=h.el.querySelector('[role="dialog"]')!;await fill(dialog.querySelector('input')!,kind==='function'?fn.name:'SERVICE_TOKEN');await click(button(dialog,kind==='function'?'Drain and delete':'Request secret deletion'));const refresh=kind==='function'?'Refresh deletion operation':'Refresh secret deletion operation';assert.equal(gets,0,'accepted metadata must seed status without auto-polling');await click(button(h.el,refresh));await click(button(h.el,refresh));await act(async()=>b.resolve({...op,state:'succeeded'}));await flush();assert.equal(JSON.parse(h.el.querySelector('pre')!.textContent!).state,'succeeded');await act(async()=>{if(late==='response')a.resolve(op);else a.reject(new Error('STALE_OPERATION_FAILURE'));});await flush();assert.equal(JSON.parse(h.el.querySelector('pre')!.textContent!).state,'succeeded');assert.ok(!h.el.textContent?.includes('STALE_OPERATION_FAILURE'));assert.equal(signals[0].aborted,true);
 }finally{Object.assign(svc,old);await h.unmount();}
 });}}


function OperationReceiptHarness({focusOnReceipt=false}:{focusOnReceipt?:boolean}={}){const{id:p=''}=useParams();const[receipt,setReceipt]=useState({id:key,project_id:'A',environment:'development' as const,created_at:fn.created_at,kind:'function_delete' as const,resource_id:fid,state:'pending' as 'pending'|'failed'});return <><button onClick={()=>setReceipt(old=>({...old,state:'failed'}))}>Replace receipt</button><OperationStatus focusOnReceipt={focusOnReceipt} projectId={p} operation={receipt} kind="function_delete" resourceId={fid} environment="development" title="Operation receipt" refreshLabel="Refresh receipt"/></>;}
for(const change of ['receipt','project'] as const){test(`operation pending read retires on ${change} change without automatic polling`,async()=>{
 const original=svc.operation;const pending=deferredRead<any>(),calls:string[]=[],signals:AbortSignal[]=[];svc.operation=async(p,id,signal)=>{calls.push(p+':'+id);if(signal)signals.push(signal);return pending.promise;};const h=await mount(<OperationReceiptHarness/>);
 try{assert.equal(calls.length,0);await click(button(h.el,'Refresh receipt'));if(change==='receipt')await click(button(h.el,'Replace receipt'));else await click([...h.el.querySelectorAll('a')].find(a=>a.textContent==='Project B')!);assert.equal(calls.length,1);await act(async()=>pending.resolve({id:key,project_id:'A',environment:'development',created_at:fn.created_at,kind:'function_delete',resource_id:fid,state:'succeeded'}));await flush();if(change==='receipt')assert.equal(JSON.parse(h.el.querySelector('pre')!.textContent!).state,'failed');else{assert.equal(h.el.querySelector('pre'),null);assert.ok(h.el.querySelector('[role="alert"]'));}assert.equal(signals[0].aborted,true);
 }finally{svc.operation=original;await h.unmount();}
 });}
test('operation reconnect validates actual known ancestry before displaying metadata',async()=>{
 const original=svc.operation;let calls=0;svc.operation=async()=>{calls++;if(calls===1)throw new ApiError('Disconnected status read','SERVICE_UNAVAILABLE',503);return{id:key,project_id:'A',environment:'development',created_at:fn.created_at,kind:'function_delete',resource_id:eid,state:'succeeded'};};const h=await mount(<OperationReceiptHarness/>);
 try{await click(button(h.el,'Refresh receipt'));assert.ok(h.el.querySelector('[role="alert"]')?.textContent?.includes('Disconnected'));await click(button(h.el,'Reconnect'));assert.equal(calls,2);assert.ok(h.el.querySelector('[role="alert"]')?.textContent?.includes('unavailable in the current scope'));assert.equal(h.el.querySelector('pre'),null);}finally{svc.operation=original;await h.unmount();}
});


for(const kind of ['function','secret'] as const){test(`${kind} accepted deletion moves keyboard focus to status once without stealing later focus`,async()=>{
 resetMetadata();const original={deleteFunction:svc.deleteFunction,secrets:svc.secrets,deleteSecret:svc.deleteSecret,operation:svc.operation};const receipt={id:key,project_id:'A',environment:'development' as const,created_at:fn.created_at,kind:kind==='function'?'function_delete' as const:'secret_delete' as const,resource_id:fid,state:'pending' as const};svc.deleteFunction=async()=>receipt;svc.deleteSecret=async()=>receipt;svc.secrets=async()=>page([{id:fid,project_id:'A',environment:'development',created_at:fn.created_at,name:'SERVICE_TOKEN',revoked:false,active_version_id:null}]);svc.operation=async()=>({...receipt,state:'succeeded'});
 const h=await mount(kind==='function'?<FunctionsWorkspace/>:<SecretsPanel projectId="A"/>,kind==='function'?`/dashboard/projects/A/functions/${fid}/settings`:'/dashboard/projects/A/functions');
 try{const trigger=button(h.el,kind==='function'?'Review function deletion':'Review secret deletion');trigger.focus();await click(trigger);const dialog=h.el.querySelector('[role="dialog"]')!;assert.ok(dialog.contains(document.activeElement));const input=dialog.querySelector('input')!;assert.equal(document.activeElement,input);await fill(input,kind==='function'?fn.name:'SERVICE_TOKEN');const confirm=button(dialog,kind==='function'?'Drain and delete':'Request secret deletion');confirm.focus();await click(confirm);const title=kind==='function'?'Function deletion operation':'Secret deletion operation';const heading=[...h.el.querySelectorAll('h2')].find(v=>v.textContent===title)!;assert.equal(document.activeElement,heading);assert.equal(JSON.parse(h.el.querySelector('pre')!.textContent!).state,'pending');assert.ok(!document.body.contains(trigger)||trigger.disabled);
 const refresh=button(h.el,kind==='function'?'Refresh deletion operation':'Refresh secret deletion operation');refresh.focus();await click(refresh);assert.equal(document.activeElement,refresh);assert.equal(JSON.parse(h.el.querySelector('pre')!.textContent!).state,'succeeded');
 }finally{Object.assign(svc,original);await h.unmount();}
 });}


test('retired tenant operation read cannot steal keyboard focus from the new scope',async()=>{
 const old=svc.operation;const pending=deferredRead<any>();svc.operation=async()=>pending.promise;const h=await mount(<OperationReceiptHarness focusOnReceipt/>);
 try{await click(button(h.el,'Refresh receipt'));const next=[...h.el.querySelectorAll('a')].find(a=>a.textContent==='Project B')!;next.focus();await click(next);assert.equal(document.activeElement,next);await act(async()=>pending.resolve({id:key,project_id:'A',environment:'development',created_at:fn.created_at,kind:'function_delete',resource_id:fid,state:'succeeded'}));await flush();assert.equal(document.activeElement,next);assert.equal(h.el.querySelector('pre'),null);}finally{svc.operation=old;await h.unmount();}
});
