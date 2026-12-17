// In-memory React/service error fixtures only. No HTTP, browser or raw payload.
import assert from 'node:assert/strict';
import {test} from 'node:test';
import {act} from 'react';
import {createRoot} from 'react-dom/client';
import {MemoryRouter,Outlet,Route,Routes,useNavigate,useParams,type NavigateFunction} from 'react-router-dom';
import {ApiError} from '../../src/services/api';
import {captureProblem} from '../../src/components/functions/shared';
import FunctionsOverview from '../../src/pages/projects/functions/FunctionsOverview';
import {functionsService as svc,type FunctionDefinition,type FunctionRuntime,type FunctionFilters} from '../../src/services/functions.service';
const id=(n:number)=>`${n.toString(16).padStart(8,'0')}-abcd-4000-8000-abcdef${String(n).padStart(6,'0')}`;
const p=id(1),other=id(2);
const runtime={id:'node-js-correlation-fixture-v1-linux-amd64',language:'JavaScript',toolchain_version:'fixture',image_digest:'a'.repeat(64),adapter_digest:'b'.repeat(64),os:'linux',arch:'amd64',protocol:'superso.functions/1',status:'qualified',capabilities:[],family:'node'} as FunctionRuntime;
const row=(name='fixture',project=p)=>({id:id(3),project_id:project,environment:'development',name,runtime_id:runtime.id,state:'draft',enabled:false,generation:1,active_deployment_id:null,created_at:'2026-12-12T00:00:00Z',updated_at:'2026-12-12T00:00:00Z'} as FunctionDefinition);
const page=(items:FunctionDefinition[]=[],next:string|null=null)=>({items,page:{next_cursor:next,has_more:next!==null}});
const deferred=<T,>()=>{let resolve!:(v:T)=>void,reject!:(e:unknown)=>void;const promise=new Promise<T>((a,b)=>{resolve=a;reject=b;});return{promise,resolve,reject};};
let navigate:NavigateFunction;
function Scope({environment}:{environment:'development'|'production'}){const{id=''}=useParams();navigate=useNavigate();return <Outlet context={{project:{id,name:'Actual fixture project',environment}}}/>;}
async function flush(){for(let i=0;i<5;i++)await act(async()=>{await Promise.resolve();});}
async function mount(){const el=document.createElement('div');document.body.replaceChildren(el);const root=createRoot(el);const render=async(environment:'development'|'production'='development')=>{await act(async()=>root.render(<MemoryRouter initialEntries={[`/dashboard/projects/${p}/functions`]}><Routes><Route element={<Scope environment={environment}/>}><Route path="/dashboard/projects/:id/functions" element={<FunctionsOverview createInitially/>}/></Route></Routes></MemoryRouter>));await flush();};await render();return{el,render,go:async(project:string)=>{await act(async()=>navigate(`/dashboard/projects/${project}/functions`));await flush();},close:()=>act(()=>root.unmount())};}
function button(el:Element,label:string){const b=[...el.querySelectorAll('button')].find(e=>e.textContent===label);assert.ok(b,`Missing ${label}`);return b;}
async function click(el:Element,label:string){await act(async()=>button(el,label).click());await flush();}
async function fillName(el:Element,value:string){const input=el.querySelector('form input')!;await act(async()=>{Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value')!.set!.call(input,value);input.dispatchEvent(new Event('input',{bubbles:true}));});await flush();}
async function status(el:Element,value:string){const select=[...el.querySelectorAll('label')].find(l=>l.textContent?.startsWith('Function state'))!.querySelector('select')!;await act(async()=>{select.value=value;select.dispatchEvent(new Event('change',{bubbles:true}));});await flush();}
async function submit(el:Element){await act(async()=>el.querySelector('form')!.dispatchEvent(new Event('submit',{bubbles:true,cancelable:true})));await flush();}
const ids=(el:Element)=>[...el.querySelectorAll('[role="alert"] code')].map(e=>e.textContent);
function mocks(){const original={list:svc.list,runtimes:svc.runtimes,create:svc.create};svc.list=async()=>page();svc.runtimes=async()=>({items:[runtime],page:{next_cursor:null,has_more:false}});svc.create=async(project,body)=>row(body.name,project);return()=>Object.assign(svc,original);}

test('pure capture copies only actual ApiError presentation/validated ID and never retains details',()=>{
 const error=new ApiError('Failure','SAFE_CODE',503,'  opaque-é-id  ');Object.assign(error,{details:{private_canary:'not retained'}});Object.defineProperty(error,'response',{get(){throw Error('must not read response');}});const value=captureProblem(error,'static fallback');assert.deepEqual(value,{error:'SAFE_CODE: Failure',requestId:'  opaque-é-id  '});assert.deepEqual(Object.keys(value).sort(),['error','requestId']);assert.ok(!JSON.stringify(value).includes('private_canary'));error.requestId='changed';assert.equal(value.requestId,'  opaque-é-id  ');assert.equal(captureProblem(new ApiError('No ID','CODE',500,'\u202einvalid'),'fallback').requestId,undefined);
});
test('ordinary Error/raw lookalikes have no ID; unknown values use static fallback without stringification',()=>{
 const plain=Object.assign(new Error('ordinary message'),{requestId:'not-ApiError',response:{headers:{'X-Request-Id':'raw-header-canary'}},details:{request_id:'raw-body-canary'}});assert.deepEqual(captureProblem(plain,'fallback'),{error:'ordinary message',requestId:undefined});for(const value of ['raw-payload-canary',null,undefined,[],{message:'lookalike',requestId:'wrong'},{toString(){throw Error('no stringify');}}])assert.deepEqual(captureProblem(value,'static fallback'),{error:'static fallback',requestId:undefined});
});
test('pure presentation preserves existing safe auth/status formatting and generates no identifier',()=>{
 const original=crypto.randomUUID;let generated=0;crypto.randomUUID=()=>{generated++;throw Error('capture must not generate IDs');};try{for(const [status,message]of [[401,'Your session expired. Sign in to continue.'],[403,'You do not have permission to access this Functions resource.'],[404,'This Functions resource is unavailable.']] as [number,string][]){assert.deepEqual(captureProblem(new ApiError('raw','CODE',status,'actual-id'),'fallback'),{error:message,requestId:'actual-id'});}assert.equal(generated,0);}finally{crypto.randomUUID=original;}
});
test('initial read ID/code render atomically; Retry clears ID before completion and success removes it',async()=>{
 const restore=mocks(),pending=deferred<ReturnType<typeof page>>();let reads=0;svc.list=async()=>++reads===1?Promise.reject(new ApiError('Unavailable','LIST_UNAVAILABLE',503,'list-id')):pending.promise;const h=await mount();try{assert.deepEqual(ids(h.el),['list-id']);assert.ok(h.el.textContent?.includes('LIST_UNAVAILABLE: Unavailable'));await click(h.el,'Retry');assert.deepEqual(ids(h.el),[]);await act(async()=>pending.resolve(page([row('current')])));await flush();assert.equal(h.el.querySelector('[role="alert"]'),null);assert.deepEqual(ids(h.el),[]);}finally{restore();await h.close();}
});
test('new ordinary read error never inherits previous ApiError ID',async()=>{
 const restore=mocks();let reads=0;svc.list=async()=>{if(++reads===1)throw new ApiError('First','FIRST',503,'first-id');if(reads===2)return page();throw new Error('ordinary next error');};const h=await mount();try{assert.deepEqual(ids(h.el),['first-id']);await click(h.el,'Retry');await status(h.el,'disabled');assert.ok(h.el.textContent?.includes('ordinary next error'));assert.deepEqual(ids(h.el),[]);}finally{restore();await h.close();}
});
test('Load more preserves real ID and Retry requests current first page without old ID/cursor',async()=>{
 const restore=mocks(),queries:FunctionFilters[]=[];svc.list=async(_p,q={})=>{queries.push({...q});if(q.cursor)throw new ApiError('Page unavailable','PAGE_UNAVAILABLE',503,'more-id');return page([row()],'opaque-next');};const h=await mount();try{await click(h.el,'Load more');assert.deepEqual(ids(h.el),['more-id']);assert.ok(h.el.textContent?.includes('PAGE_UNAVAILABLE'));await click(h.el,'Retry');assert.deepEqual(queries.at(-1),{search:'',limit:20});assert.deepEqual(ids(h.el),[]);}finally{restore();await h.close();}
});
test('late prior-query/Load-more error IDs cannot replace newer read presentation',async()=>{
 const restore=mocks(),old=deferred<ReturnType<typeof page>>();svc.list=async(_p,q={})=>{if(q.cursor)return old.promise;if(q.status==='disabled')throw new ApiError('Current','CURRENT',503,'current-id');return page([row()],'old-page');};const h=await mount();try{await click(h.el,'Load more');await status(h.el,'disabled');assert.deepEqual(ids(h.el),['current-id']);await act(async()=>old.reject(new ApiError('Stale','STALE',503,'stale-id')));await flush();assert.deepEqual(ids(h.el),['current-id']);assert.ok(!h.el.textContent?.includes('stale-id'));}finally{restore();await h.close();}
});
test('create error ID clears on resubmit; unchanged key/body replay and successful notice stay intact',async()=>{
 const restore=mocks(),pending=deferred<FunctionDefinition>(),calls:any[]=[];svc.create=async(project,body,key)=>{calls.push({project,body,key});if(calls.length===1)throw new ApiError('Create unavailable','CREATE_UNAVAILABLE',503,'create-id');if(calls.length===2)return pending.promise;return row(body.name,project);};const h=await mount();try{await fillName(h.el,'same-body');await submit(h.el);assert.deepEqual(ids(h.el),['create-id']);assert.ok(h.el.textContent?.includes('CREATE_UNAVAILABLE'));await submit(h.el);assert.deepEqual(ids(h.el),[]);await act(async()=>pending.reject(new Error('plain next create error')));await flush();assert.deepEqual(ids(h.el),[]);assert.ok(h.el.textContent?.includes('plain next create error'));await submit(h.el);assert.deepEqual(calls[0],calls[1]);assert.deepEqual(calls[1],calls[2]);assert.ok(h.el.textContent?.includes('Created same-body.'));assert.deepEqual(ids(h.el),[]);}finally{restore();await h.close();}
});
test('creation scope environment change and project A-B-A/unmount retire late IDs',async()=>{
 const restore=mocks(),old=deferred<FunctionDefinition>();svc.create=async()=>old.promise;const h=await mount();let closed=false;try{await fillName(h.el,'old-intent');await submit(h.el);await h.render('production');await h.go(other);await h.go(p);assert.deepEqual(ids(h.el),[]);await h.close();closed=true;await act(async()=>old.reject(new ApiError('Old create','OLD',503,'old-create-id')));await flush();assert.ok(!h.el.textContent?.includes('old-create-id'));}finally{restore();if(!closed)await h.close();}
});

test('old initial read ID after project A-B-A cannot reappear beside current success',async()=>{
 const restore=mocks(),old=deferred<ReturnType<typeof page>>();let readsA=0;svc.list=async project=>{if(project===p&&++readsA===1)return old.promise;if(project===other)throw new ApiError('Project B read','B_ERROR',503,'b-read-id');return page([row('new A')]);};const h=await mount();try{await h.go(other);assert.deepEqual(ids(h.el),['b-read-id']);await h.go(p);assert.deepEqual(ids(h.el),[]);await act(async()=>old.reject(new ApiError('Old A read','OLD_A',503,'old-a-id')));await flush();assert.deepEqual(ids(h.el),[]);assert.ok(h.el.textContent?.includes('new A'));}finally{restore();await h.close();}
});
test('retired create failure cannot overwrite the new environment current error ID',async()=>{
 const restore=mocks(),old=deferred<FunctionDefinition>();let writes=0;svc.create=async()=>{if(++writes===1)return old.promise;throw new ApiError('Current environment','CURRENT_ENV',503,'current-env-id');};const h=await mount();try{await fillName(h.el,'old-body');await submit(h.el);await h.render('production');await fillName(h.el,'new-body');await submit(h.el);assert.deepEqual(ids(h.el),['current-env-id']);await act(async()=>old.reject(new ApiError('Retired environment','OLD_ENV',503,'retired-env-id')));await flush();assert.deepEqual(ids(h.el),['current-env-id']);assert.ok(!h.el.textContent?.includes('retired-env-id'));}finally{restore();await h.close();}
});
