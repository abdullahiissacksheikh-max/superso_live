// Independent React/router/jsdom regressions. Services are entirely mocked;
// no browser, backend, provider, runtime or readiness qualification.
import assert from 'node:assert/strict';
import {test} from 'node:test';
import {act} from 'react';
import {createRoot} from 'react-dom/client';
import {MemoryRouter,Outlet,Routes,Route,useParams,useNavigate,type NavigateFunction} from 'react-router-dom';
import FunctionsOverview from '../../src/pages/projects/functions/FunctionsOverview';
import {functionsService as svc,functionsWorkspaceService as workspace,type FunctionRuntime,type FunctionDefinition,type FunctionCreate} from '../../src/services/functions.service';
const A='aaaaaaaa-1111-4000-8000-000000000001',B='bbbbbbbb-2222-4000-8000-000000000002';
const contextA={id:A,name:'Independent tenant A',environment:'development' as const};
const contextB={id:B,name:'Independent tenant B',environment:'production' as const};
const rtA={id:'review-python-key-v1',language:'Python',toolchain_version:'review-python-tool-A',image_digest:'a'.repeat(64),adapter_digest:'b'.repeat(64),os:'linux',arch:'amd64',protocol:'superso.functions/1',status:'qualified',family:'python',capabilities:['ACTUAL_INITIAL_CAPABILITY']} as FunctionRuntime;
const rtB={...rtA,id:'review-go-key-v1',language:'Go',toolchain_version:'review-go-tool-B',arch:'arm64',family:'go',capabilities:[]} as FunctionRuntime;
const page=<T,>(items:T[]=[])=>({items,page:{next_cursor:null,has_more:false}});
const receipt=(project:string,name:string,runtime=rtA.id)=>({id:'cccccccc-3333-4000-8000-000000000003',project_id:project,name,description:'',environment:project===B?'production':'development',runtime_id:runtime,state:'draft',enabled:false,generation:0,active_deployment_id:null,created_at:'2026-12-12T00:00:00Z',updated_at:'2026-12-12T00:00:00Z'} as FunctionDefinition);
const deferred=<T,>()=>{let resolve!:(v:T)=>void,reject!:(e:Error)=>void;const promise=new Promise<T>((a,b)=>{resolve=a;reject=b;});return{promise,resolve,reject};};
async function settle(){for(let i=0;i<5;i++)await act(async()=>{await Promise.resolve();});}
type Resolver=(id:string)=>unknown;
const standard:Resolver=id=>id.toLowerCase()===A?contextA:id.toLowerCase()===B?contextB:undefined;
let navigate:NavigateFunction;
function Parent({resolve}:{resolve:Resolver}){const{id=''}=useParams();navigate=useNavigate();const project=resolve(id);return <Outlet context={project===undefined?undefined:{project}}/>;}
async function mounted(){const el=document.createElement('div');document.body.replaceChildren(el);const root=createRoot(el);const render=async(resolve:Resolver=standard)=>{await act(async()=>root.render(<MemoryRouter initialEntries={[`/dashboard/projects/${A}/functions`]}><Routes><Route element={<Parent resolve={resolve}/>}><Route path="/dashboard/projects/:id/functions" element={<FunctionsOverview createInitially/>}/></Route></Routes></MemoryRouter>));await settle();};await render();return{el,render,go:async(id:string)=>{await act(async()=>navigate(`/dashboard/projects/${id}/functions`));await settle();},close:()=>act(()=>root.unmount())};}
function field(el:Element,label:string){const e=[...el.querySelectorAll('label')].find(x=>x.textContent?.startsWith(label))?.querySelector('input,textarea,select');assert.ok(e,label);return e as HTMLInputElement|HTMLTextAreaElement|HTMLSelectElement;}
async function input(el:Element,label:string,value:string){const e=field(el,label);const proto=e instanceof HTMLTextAreaElement?HTMLTextAreaElement.prototype:HTMLInputElement.prototype;await act(async()=>{Object.getOwnPropertyDescriptor(proto,'value')!.set!.call(e,value);e.dispatchEvent(new Event('input',{bubbles:true}));});await settle();}
async function choose(el:Element,label:string,value:string){const e=field(el,label)as HTMLSelectElement;await act(async()=>{e.value=value;e.dispatchEvent(new Event('change',{bubbles:true}));});await settle();}
async function submit(el:Element){const f=el.querySelector('form');assert.ok(f);await act(async()=>f.dispatchEvent(new Event('submit',{bubbles:true,cancelable:true})));await settle();}
async function click(el:Element,text:string){const b=[...el.querySelectorAll('button')].find(x=>x.textContent===text);assert.ok(b,text);await act(async()=>b.click());await settle();}
function setup(){
 const originals={svc:{...svc},workspace:{...workspace}};
 const calls={list:[]as {project:string;q:unknown}[],registry:[]as {project:string;signal?:AbortSignal}[],create:[]as {project:string;body:FunctionCreate;key:string}[],unexpected:[]as string[]};
 const hooks:{list?:(p:string)=>Promise<ReturnType<typeof page<FunctionDefinition>>>;registry?:(p:string)=>Promise<ReturnType<typeof page<FunctionRuntime>>>;create?:(p:string,b:FunctionCreate,k:string)=>Promise<FunctionDefinition>}={};
 for(const [label,service]of [['svc',svc],['workspace',workspace]]as const){const bag=service as unknown as Record<string,unknown>;for(const [key,v]of Object.entries(bag))if(typeof v==='function')bag[key]=async()=>{calls.unexpected.push(`${label}.${key}`);throw Error('Unexpected guidance request');};}
 svc.list=async(project,q={})=>{calls.list.push({project,q});return hooks.list?hooks.list(project):page([receipt(project,'retained-list-row')]);};
 svc.runtimes=async(project,_q={},signal)=>{calls.registry.push({project,signal});return hooks.registry?hooks.registry(project):page([rtA,rtB]);};
 svc.create=async(project,body,key)=>{calls.create.push({project,body:{...body},key});return hooks.create?hooks.create(project,body,key):receipt(project,body.name,body.runtime_id);};
 return{calls,hooks,restore:()=>{Object.assign(svc,originals.svc);Object.assign(workspace,originals.workspace);}};
}

test('review: refreshed revocation removes formerly selected runtime and handler rejects injected retired option',async()=>{
 const f=setup();let reads=0;f.hooks.registry=async()=>++reads===1?page([rtA,rtB]):page([rtA,{...rtB,status:'revoked'}]);const h=await mounted();try{
  await input(h.el,'Function name','kept-draft');await choose(h.el,'Runtime',rtB.id);assert.ok(h.el.textContent?.includes(rtB.toolchain_version));await choose(h.el,'Function state','draft');assert.equal(field(h.el,'Function name').value,'kept-draft');assert.ok(!h.el.querySelector('[aria-label="Selected runtime registry facts"]')?.textContent?.includes(rtB.toolchain_version));
  const select=field(h.el,'Runtime')as HTMLSelectElement;assert.deepEqual([...select.options].map(x=>x.value),[rtA.id]);const retired=document.createElement('option');retired.value=rtB.id;select.append(retired);await choose(h.el,'Runtime',rtB.id);await submit(h.el);assert.equal(f.calls.create.length,0);assert.equal(h.el.querySelector('[aria-label="Selected runtime registry facts"]'),null);
  assert.equal(f.calls.registry.length,2);await choose(h.el,'Runtime',rtA.id);await submit(h.el);assert.deepEqual(f.calls.create[0].body,{name:'kept-draft',description:'',runtime_id:rtA.id});assert.equal(f.calls.registry.length,3);assert.deepEqual(f.calls.unexpected,[]);
 }finally{f.restore();await h.close();}
});

test('review: context A-invalid-A while mounted discards late error and gives identical new intent a fresh key',async()=>{
 const f=setup(),old=deferred<FunctionDefinition>();let writes=0;f.hooks.create=async(p,b)=>++writes===1?old.promise:receipt(p,b.name);const h=await mounted();try{
  await input(h.el,'Function name','same-intent');await submit(h.el);const original=f.calls.create[0];const reads=f.calls.list.length,registries=f.calls.registry.length;await h.render(()=>null);assert.equal(h.el.querySelector('form'),null);await h.render();assert.equal(field(h.el,'Function name').value,'');await input(h.el,'Function name','same-intent');
  await act(async()=>old.reject(Error('LATE_RETIRED_CONTEXT_ERROR')));await settle();assert.ok(!h.el.textContent?.includes('LATE_RETIRED_CONTEXT_ERROR'));assert.equal(field(h.el,'Function name').value,'same-intent');assert.equal(f.calls.list.length,reads);assert.equal(f.calls.registry.length,registries);
  await submit(h.el);assert.equal(f.calls.create.length,2);assert.deepEqual(f.calls.create[1].body,original.body);assert.notEqual(f.calls.create[1].key,original.key);assert.deepEqual(f.calls.unexpected,[]);
 }finally{f.restore();await h.close();}
});

test('review: canonical ID case and name update preserve current uncertain-create replay without guidance fetches',async()=>{
 const f=setup(),pending=deferred<FunctionDefinition>();let writes=0;f.hooks.create=async()=>{if(++writes===1)return pending.promise;throw Error('CURRENT_UNCERTAIN');};const h=await mounted();try{
  await input(h.el,'Function name','retry-intent');await submit(h.el);const reads=f.calls.list.length,registries=f.calls.registry.length;await h.render(()=>({...contextA,id:A.toUpperCase(),name:'Actual renamed A'}));assert.ok(h.el.textContent?.includes('Actual renamed A'));assert.equal(f.calls.list.length,reads);assert.equal(f.calls.registry.length,registries);
  await act(async()=>pending.reject(Error('CURRENT_UNCERTAIN')));await settle();assert.ok(h.el.textContent?.includes('CURRENT_UNCERTAIN'));await click(h.el,'Retry');await submit(h.el);assert.equal(f.calls.create.length,2);assert.deepEqual(f.calls.create[0],f.calls.create[1]);assert.equal(f.calls.create[1].project,A);assert.deepEqual(f.calls.unexpected,[]);
 }finally{f.restore();await h.close();}
});

test('review: late tenant A registry cannot replace current tenant B facts or create binding',async()=>{
 const f=setup(),old=deferred<ReturnType<typeof page<FunctionRuntime>>>();f.hooks.registry=async p=>p===A?old.promise:page([rtB]);const h=await mounted();try{
  assert.equal(h.el.querySelector('[aria-label="Selected runtime registry facts"]'),null);await h.go(B);assert.ok(h.el.textContent?.includes(`Independent tenant B (${B}) — production`));assert.ok(h.el.querySelector('[aria-label="Selected runtime registry facts"]')?.textContent?.includes(rtB.toolchain_version));assert.equal(f.calls.registry[0].signal?.aborted,true);
  await act(async()=>old.resolve(page([rtA])));await settle();assert.ok(!h.el.querySelector('[aria-label="Selected runtime registry facts"]')?.textContent?.includes(rtA.toolchain_version));assert.deepEqual(f.calls.registry.map(x=>x.project),[A,B]);await input(h.el,'Function name','tenant-b-only');await submit(h.el);assert.equal(f.calls.create.length,1);assert.equal(f.calls.create[0].project,B);assert.equal(f.calls.create[0].body.runtime_id,rtB.id);assert.deepEqual(f.calls.registry.map(x=>x.project),[A,B,B]);assert.deepEqual(f.calls.unexpected,[]);
 }finally{f.restore();await h.close();}
});

test('review: same qualified ID refresh shows only new actual facts and malformed capability metadata is honest',async()=>{
 const f=setup();let reads=0;f.hooks.registry=async()=>page([++reads===1?rtA:{...rtA,toolchain_version:'REFRESHED_ACTUAL_TOOLCHAIN',capabilities:{not:'a string list'}}as unknown as FunctionRuntime]);const h=await mounted();try{
  await input(h.el,'Function name','preserved-intent');await choose(h.el,'Function state','enabled');const facts=h.el.querySelector('[aria-label="Selected runtime registry facts"]')!;assert.ok(facts.textContent?.includes('REFRESHED_ACTUAL_TOOLCHAIN'));assert.ok(!facts.textContent?.includes(rtA.toolchain_version));assert.ok(!facts.textContent?.includes('ACTUAL_INITIAL_CAPABILITY'));assert.ok(facts.textContent?.includes('Registry capability metadata is unavailable.'));assert.equal(field(h.el,'Function name').value,'preserved-intent');assert.equal(field(h.el,'Runtime').value,rtA.id);assert.equal(f.calls.create.length,0);assert.deepEqual(f.calls.unexpected,[]);assert.equal(f.calls.registry.length,2);
 }finally{f.restore();await h.close();}
});

test('review: failed list refresh blocks retained registry facts and synthetic create until honest retry completes',async()=>{
 const f=setup();let reads=0;f.hooks.list=async p=>{if(++reads===2)throw Error('CURRENT_LIST_FAILED');return page([receipt(p,'listed')]);};const h=await mounted();try{
  await input(h.el,'Function name','retained-draft');await choose(h.el,'Function state','disabled');assert.ok(h.el.textContent?.includes('CURRENT_LIST_FAILED'));assert.equal(h.el.querySelector('[aria-label="Selected runtime registry facts"]'),null);await submit(h.el);assert.equal(f.calls.create.length,0);assert.equal(field(h.el,'Function name').value,'retained-draft');await click(h.el,'Retry');assert.ok(h.el.querySelector('[aria-label="Selected runtime registry facts"]'));await submit(h.el);assert.equal(f.calls.create.length,1);assert.equal(f.calls.create[0].body.name,'retained-draft');assert.deepEqual(f.calls.unexpected,[]);
 }finally{f.restore();await h.close();}
});

test('review: valid A-B-A remains mounted and stale create success cannot close or refresh the new same-intent draft',async()=>{
 const f=setup(),old=deferred<FunctionDefinition>();let writes=0;f.hooks.create=async(p,b)=>++writes===1?old.promise:receipt(p,b.name,b.runtime_id);const h=await mounted();try{
  await input(h.el,'Function name','same-intent');await submit(h.el);const first=f.calls.create[0];await h.go(B);assert.ok(h.el.textContent?.includes('Independent tenant B'));assert.equal(field(h.el,'Function name').value,'');await input(h.el,'Function name','tenant-b-unsaved');await h.go(A);assert.ok(h.el.textContent?.includes('Independent tenant A'));assert.equal(field(h.el,'Function name').value,'');await input(h.el,'Function name','same-intent');const reads=f.calls.list.length,registries=f.calls.registry.length;
  await act(async()=>old.resolve(receipt(A,'LATE_A_SUCCESS')));await settle();assert.ok(!h.el.textContent?.includes('Created LATE_A_SUCCESS'));assert.ok(h.el.querySelector('form'));assert.equal(field(h.el,'Function name').value,'same-intent');assert.equal(f.calls.list.length,reads);assert.equal(f.calls.registry.length,registries);await submit(h.el);assert.equal(f.calls.create.length,2);assert.deepEqual(f.calls.create[1].body,first.body);assert.equal(f.calls.create[1].project,A);assert.notEqual(f.calls.create[1].key,first.key);assert.equal(f.calls.list.length,reads+1);assert.equal(f.calls.registry.length,registries+1);assert.deepEqual(f.calls.unexpected,[]);
 }finally{f.restore();await h.close();}
});
