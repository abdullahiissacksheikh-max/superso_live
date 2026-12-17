// Independent Stage A presentation regressions. No Axios/Blob parser or live HTTP.
import assert from 'node:assert/strict';
import {test} from 'node:test';
import {act} from 'react';
import {createRoot} from 'react-dom/client';
import {MemoryRouter,Outlet,Routes,Route,useNavigate,useParams,type NavigateFunction} from 'react-router-dom';
import {ApiError} from '../../src/services/api';
import {captureProblem} from '../../src/components/functions/shared';
import FunctionsOverview from '../../src/pages/projects/functions/FunctionsOverview';
import {functionsService as svc,type FunctionDefinition,type FunctionRuntime,type FunctionCreate,type FunctionFilters} from '../../src/services/functions.service';
const A='aaaaaaaa-1111-4000-8000-000000000001',B='bbbbbbbb-2222-4000-8000-000000000002';
const runtime={id:'independent-error-runtime-v1',language:'JavaScript',toolchain_version:'review',image_digest:'a'.repeat(64),adapter_digest:'b'.repeat(64),os:'linux',arch:'amd64',protocol:'superso.functions/1',family:'node',status:'qualified',capabilities:[]}as FunctionRuntime;
const row=(p:string,name='fixture')=>({id:'cccccccc-3333-4000-8000-000000000003',project_id:p,name,description:'',environment:p===B?'production':'development',runtime_id:runtime.id,state:'draft',enabled:false,generation:0,active_deployment_id:null,created_at:'2026-12-12T00:00:00Z',updated_at:'2026-12-12T00:00:00Z'}as FunctionDefinition);
const page=(p=A,next:string|null=null)=>({items:[row(p)],page:{next_cursor:next,has_more:next!==null}});
const registry=()=>({items:[runtime],page:{next_cursor:null,has_more:false}});
const deferred=<T,>()=>{let resolve!:(v:T)=>void,reject!:(e:unknown)=>void;const promise=new Promise<T>((a,b)=>{resolve=a;reject=b;});return{promise,resolve,reject};};
async function settle(){for(let i=0;i<5;i++)await act(async()=>{await Promise.resolve();});}
let navigate:NavigateFunction;
function Parent(){const{id=''}=useParams();navigate=useNavigate();return <Outlet context={{project:{id,name:id===B?'Actual B':'Actual A',environment:id===B?'production':'development'}}}/>;}
async function mount(){const el=document.createElement('div');document.body.replaceChildren(el);const root=createRoot(el);await act(async()=>root.render(<MemoryRouter initialEntries={[`/dashboard/projects/${A}/functions`]}><Routes><Route element={<Parent/>}><Route path="/dashboard/projects/:id/functions" element={<FunctionsOverview createInitially/>}/></Route></Routes></MemoryRouter>));await settle();return{el,go:async(id:string)=>{await act(async()=>navigate(`/dashboard/projects/${id}/functions`));await settle();},close:()=>act(()=>root.unmount())};}
function control(el:Element,label:string){const c=[...el.querySelectorAll('label')].find(x=>x.textContent?.startsWith(label))?.querySelector('input,textarea,select');assert.ok(c,label);return c as HTMLInputElement|HTMLTextAreaElement|HTMLSelectElement;}
async function fill(el:Element,label:string,value:string){const c=control(el,label);const proto=c instanceof HTMLTextAreaElement?HTMLTextAreaElement.prototype:HTMLInputElement.prototype;await act(async()=>{Object.getOwnPropertyDescriptor(proto,'value')!.set!.call(c,value);c.dispatchEvent(new Event('input',{bubbles:true}));});await settle();}
async function status(el:Element,value:string){const c=control(el,'Function state');await act(async()=>{c.value=value;c.dispatchEvent(new Event('change',{bubbles:true}));});await settle();}
async function submit(el:Element){const f=el.querySelector('form');assert.ok(f);await act(async()=>f.dispatchEvent(new Event('submit',{bubbles:true,cancelable:true})));await settle();}
async function click(el:Element,label:string){const c=[...el.querySelectorAll('button')].find(x=>x.textContent===label);assert.ok(c,label);await act(async()=>c.click());await settle();}
const alerts=(el:Element)=>[...el.querySelectorAll('[role="alert"]')];
const ids=(el:Element)=>alerts(el).flatMap(x=>[...x.querySelectorAll('code')].map(c=>c.textContent));
function fixture(){const original={list:svc.list,runtimes:svc.runtimes,create:svc.create};const calls={list:[]as {p:string;q:FunctionFilters;signal?:AbortSignal}[],registry:0,create:[]as {p:string;body:FunctionCreate;key:string}[]};const hooks:{list?:(p:string,q:FunctionFilters)=>Promise<ReturnType<typeof page>>;runtimes?:()=>Promise<ReturnType<typeof registry>>;create?:(p:string,b:FunctionCreate,k:string)=>Promise<FunctionDefinition>}={};svc.list=async(p,q={},signal)=>{calls.list.push({p,q:{...q},signal});return hooks.list?hooks.list(p,q):page(p);};svc.runtimes=async()=>{calls.registry++;return hooks.runtimes?hooks.runtimes():registry();};svc.create=async(p,b,k)=>{calls.create.push({p,body:{...b},key:k});return hooks.create?hooks.create(p,b,k):row(p,b.name);};return{calls,hooks,restore:()=>Object.assign(svc,original)};}

test('review: actual ApiError uses safe status formatting and snapshots only its validated correlation field',()=>{
 let forbidden=0;for(const status of [401,403,404]){const error=new ApiError('PRIVATE_MESSAGE','PRIVATE_CODE',status,`actual-${status}`);for(const key of ['details','response','headers','config','cause'])Object.defineProperty(error,key,{get(){forbidden++;throw Error('must not inspect');},configurable:true});const out=captureProblem(error,'static');assert.equal(out.requestId,`actual-${status}`);assert.ok(!out.error.includes('PRIVATE'));assert.deepEqual(Object.keys(out).sort(),['error','requestId']);assert.ok(!JSON.stringify(out).includes('details'));}
 const state=captureProblem(new ApiError('Cannot change','REVISION_CONFLICT',409,'actual-409'),'static');assert.deepEqual(state,{error:'REVISION_CONFLICT: Cannot change Refresh and review the current revision before trying again.',requestId:'actual-409'});assert.equal(forbidden,0);
});

test('review: Error identity is required and unknown/accessor lookalikes cannot expose identifiers or stringify',()=>{
 let touched=0;const hidden=()=>{touched++;throw Error('forbidden property read');};const unknown=Object.create(null);for(const key of ['message','requestId','request_id','headers','response','details','toString','toJSON'])Object.defineProperty(unknown,key,{get:hidden});Object.defineProperty(unknown,Symbol.toPrimitive,{get:hidden});
 const plain=new Error('ordinary permitted message');for(const key of ['requestId','status','code','headers','response','details'])Object.defineProperty(plain,key,{get:hidden});const old=crypto.randomUUID;crypto.randomUUID=()=>{throw Error('no correlation generation');};try{assert.deepEqual(captureProblem(unknown,'FIXED_FALLBACK'),{error:'FIXED_FALLBACK',requestId:undefined});assert.deepEqual(captureProblem(plain,'FIXED_FALLBACK'),{error:'ordinary permitted message',requestId:undefined});assert.deepEqual(captureProblem('UNTRUSTED_STRING','FIXED_FALLBACK'),{error:'FIXED_FALLBACK',requestId:undefined});assert.equal(touched,0);}finally{crypto.randomUUID=old;}
});

test('review: current M06 error correlates once and retry clears before unknown registry fallback without ID leakage',async()=>{
 const f=fixture(),pending=deferred<ReturnType<typeof registry>>();let reads=0;f.hooks.runtimes=async()=>{if(++reads===1)throw new ApiError('Registry unavailable','REGISTRY',503,'registry-real-id');return pending.promise;};const h=await mount();try{assert.deepEqual(ids(h.el),['registry-real-id']);assert.ok(alerts(h.el)[0].textContent?.includes('REGISTRY: Registry unavailable'));await submit(h.el);assert.equal(f.calls.create.length,0);await click(h.el,'Retry');assert.deepEqual(ids(h.el),[]);assert.equal(alerts(h.el).length,0);
  const unknown={message:'UNKNOWN_MESSAGE_CANARY',requestId:'SPOOF_ID',toString(){throw Error('must not stringify');}};await act(async()=>pending.reject(unknown));await settle();assert.deepEqual(ids(h.el),[]);assert.ok(alerts(h.el)[0].textContent?.includes('Functions service unavailable'));assert.ok(!h.el.textContent?.includes('UNKNOWN_MESSAGE_CANARY'));assert.ok(!h.el.textContent?.includes('SPOOF_ID'));
 }finally{f.restore();await h.close();}
});

test('review: simultaneous current read/create failures retain separate matched tuples and retry clears both without changing replay',async()=>{
 const f=fixture(),write=deferred<FunctionDefinition>();let writes=0;f.hooks.create=async()=>{if(++writes===1)return write.promise;throw Object.assign(new Error('PLAIN_CURRENT_CREATE'),{requestId:'not-an-ApiError'});};const h=await mount();try{await fill(h.el,'Function name','same-intent');await submit(h.el);f.hooks.list=async()=>{throw new ApiError('Read failed','READ_CODE',503,'read-real-id');};await status(h.el,'disabled');await act(async()=>write.reject(new ApiError('Create failed','CREATE_CODE',503,'create-real-id')));await settle();assert.equal(alerts(h.el).length,2);const read=alerts(h.el).find(a=>a.textContent?.includes('READ_CODE'))!,create=alerts(h.el).find(a=>a.textContent?.includes('CREATE_CODE'))!;assert.equal(read.querySelector('code')?.textContent,'read-real-id');assert.equal(create.querySelector('code')?.textContent,'create-real-id');
  f.hooks.list=async p=>page(p);await click(create,'Retry');assert.equal(alerts(h.el).length,0);assert.deepEqual(ids(h.el),[]);await submit(h.el);assert.deepEqual(f.calls.create[0],f.calls.create[1]);assert.ok(h.el.textContent?.includes('PLAIN_CURRENT_CREATE'));assert.deepEqual(ids(h.el),[]);
 }finally{f.restore();await h.close();}
});

test('review: mounted A-B-A retires Load-more error tuple without overwriting current initial-read correlation',async()=>{
 const f=fixture(),old=deferred<ReturnType<typeof page>>();let readsA=0;f.hooks.list=async(p,q)=>{if(q.cursor)return old.promise;if(p===A&&++readsA===1)return page(A,'OLD_CURSOR');if(p===A)throw new ApiError('Current A failed','CURRENT_A',503,'new-a-id');return page(B);};const h=await mount();try{await click(h.el,'Load more');const more=f.calls.list.at(-1)!;await h.go(B);await h.go(A);assert.deepEqual(ids(h.el),['new-a-id']);assert.ok(h.el.textContent?.includes('CURRENT_A: Current A failed'));assert.equal(more.signal?.aborted,true);const reads=f.calls.list.length;await act(async()=>old.reject(new ApiError('Retired page','OLD_PAGE',503,'old-more-id')));await settle();assert.deepEqual(ids(h.el),['new-a-id']);assert.ok(!h.el.textContent?.includes('OLD_PAGE'));assert.ok(!h.el.textContent?.includes('old-more-id'));assert.equal(f.calls.list.length,reads);
 }finally{f.restore();await h.close();}
});

test('review: mounted A-B-A stale ApiError create cannot pollute a new ordinary error or reuse retired intent key',async()=>{
 const f=fixture(),old=deferred<FunctionDefinition>();let writes=0;f.hooks.create=async()=>{if(++writes===1)return old.promise;throw Object.assign(new Error('CURRENT_ORDINARY_CREATE'),{requestId:'spoof-local-id'});};const h=await mount();try{await fill(h.el,'Function name','same-intent');await submit(h.el);await h.go(B);await h.go(A);await fill(h.el,'Function name','same-intent');await submit(h.el);assert.ok(h.el.textContent?.includes('CURRENT_ORDINARY_CREATE'));assert.deepEqual(ids(h.el),[]);assert.deepEqual(f.calls.create[0].body,f.calls.create[1].body);assert.notEqual(f.calls.create[0].key,f.calls.create[1].key);const reads=f.calls.list.length;await act(async()=>old.reject(new ApiError('Retired create','OLD_CREATE',503,'retired-create-id')));await settle();assert.ok(h.el.textContent?.includes('CURRENT_ORDINARY_CREATE'));assert.ok(!h.el.textContent?.includes('OLD_CREATE'));assert.deepEqual(ids(h.el),[]);assert.equal(f.calls.list.length,reads);
 }finally{f.restore();await h.close();}
});

test('review: stored create presentation is detached from later mutation of the original ApiError instance',async()=>{
 const f=fixture(),error=new ApiError('Original readable message','ORIGINAL',503,'original-real-id');f.hooks.create=async()=>{throw error;};const h=await mount();try{await fill(h.el,'Function name','snapshot-intent');await submit(h.el);assert.deepEqual(ids(h.el),['original-real-id']);Object.assign(error,{message:'MUTATED_MESSAGE',code:'MUTATED_CODE',requestId:'mutated-id'});await fill(h.el,'Description','unrelated re-render');assert.deepEqual(ids(h.el),['original-real-id']);assert.ok(h.el.textContent?.includes('ORIGINAL: Original readable message'));assert.ok(!h.el.textContent?.includes('MUTATED'));assert.equal(f.calls.create.length,1);
 }finally{f.restore();await h.close();}
});
