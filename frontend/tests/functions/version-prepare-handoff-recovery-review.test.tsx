// Independent adversarial UI fixtures; services mocked or in-memory Axios only.
import assert from 'node:assert/strict';
import {test} from 'node:test';
import {act} from 'react';
import {createRoot} from 'react-dom/client';
import {MemoryRouter,Route,Routes,useNavigate,useParams,type NavigateFunction} from 'react-router-dom';
import api,{ApiError} from '../../src/services/api';
import {functionsWorkspaceService as svc,type FunctionDefinition,type FunctionsVersion,type FunctionsDeployment} from '../../src/services/functions.service';
import {VersionsPanel,DeploymentsPanel,prepareVersionHint} from '../../src/pages/projects/functions/panels/LifecyclePanels';
const id=(n:number)=>`${n.toString(16).padStart(8,'0')}-abcd-4000-8000-abcdef${String(n).padStart(6,'0')}`;
const p=id(1),f=id(2),v=id(3),c=id(4),other=id(5),base=`/dashboard/projects/${p}/functions/${f}`;
const hint=(overrides:Record<string,unknown>={})=>({kind:'functions.prepare-from-version/1',projectId:p,functionId:f,environment:'development',versionId:v,...overrides});
const version=(versionId=v,project=p,fn=f,environment='development')=>({id:versionId,project_id:project,function_id:fn,environment,created_at:'2026-12-12T00:00:00Z',build_id:id(10),number:1,artifact_id:id(11),runtime_id:'node-js-fixture-v1-linux-amd64',sha256:'a'.repeat(64)} as FunctionsVersion);
const deployment=(project=p,fn=f,versionId=v,configuration=c)=>({id:id(20),project_id:project,function_id:fn,environment:'development',version_id:versionId,configuration_id:configuration,state:'preparing',cancel_requested:false,created_at:'2026-12-12T00:00:00Z'} as FunctionsDeployment);
const page=<T,>(items:T[]=[])=>({items,page:{next_cursor:null,has_more:false}});
const deferred=<T,>()=>{let resolve!:(v:T)=>void,reject!:(e:Error)=>void;const promise=new Promise<T>((a,b)=>{resolve=a;reject=b;});return{promise,resolve,reject};};
let navigate:NavigateFunction,changed=0;
function Page({environment}:{environment:'development'|'production'}){navigate=useNavigate();const{id:project='',functionId='',panel=''}=useParams();const fn={id:functionId,project_id:project,environment,name:'fixture',generation:2} as FunctionDefinition;const Component=panel==='versions'?VersionsPanel:DeploymentsPanel;return <Component projectId={project} value={fn} changed={()=>{changed++;}}/>;}
async function flush(){for(let i=0;i<5;i++)await act(async()=>{await Promise.resolve();});}
async function mount(path=base+'/deployments',state:unknown=undefined){const el=document.createElement('div');document.body.replaceChildren(el);const root=createRoot(el);const render=async(environment:'development'|'production'='development')=>{await act(async()=>root.render(<MemoryRouter initialEntries={[{pathname:path,state}]}><Routes><Route path="/dashboard/projects/:id/functions/:functionId/:panel" element={<Page environment={environment}/>}/></Routes></MemoryRouter>));await flush();};await render();return{el,render,go:async(path:string|number,state?:unknown,replace=false)=>{await act(async()=>{if(typeof path==='number')navigate(path);else navigate(path,{state,replace});});await flush();},close:()=>act(()=>root.unmount())};}
function button(el:Element,label:string){const b=[...el.querySelectorAll('button')].find(e=>e.textContent===label);assert.ok(b,`Missing ${label}`);return b;}
async function click(el:Element){await act(async()=>el.dispatchEvent(new MouseEvent('click',{bubbles:true,cancelable:true,button:0})));await flush();}
function field(el:Element,label:string){const input=[...el.querySelectorAll('label')].find(e=>e.textContent?.startsWith(label))?.querySelector('input');assert.ok(input,`Missing ${label}`);return input;}
async function fill(el:Element,label:string,value:string){const input=field(el,label);await act(async()=>{Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value')!.set!.call(input,value);input.dispatchEvent(new Event('input',{bubbles:true}));});await flush();}
async function submit(el:Element){await act(async()=>el.querySelector('form')!.dispatchEvent(new Event('submit',{bubbles:true,cancelable:true})));await flush();}
const handoff=(el:Element)=>[...el.querySelectorAll('a')].find(a=>a.textContent==='Prepare deployment from this version');
function mocks(){const original={versions:svc.versions,version:svc.version,deployments:svc.deployments,prepareDeployment:svc.prepareDeployment,activateDeployment:svc.activateDeployment};svc.versions=async()=>page([version()]);svc.version=async(project,fn,versionId)=>version(versionId,project,fn);svc.deployments=async()=>page();svc.prepareDeployment=async(project,fn,versionId,configuration)=>deployment(project,fn,versionId,configuration);changed=0;return()=>Object.assign(svc,original);}


test('review hint parser never invokes accessors and accepts only own fixed data fields',()=>{
 let calls=0;const getter=hint();Object.defineProperty(getter,'versionId',{get(){calls++;throw Error('must not read');},enumerable:true});assert.equal(prepareVersionHint(getter,p,f,'development'),null);assert.equal(calls,0);
 const inherited=Object.create(hint());assert.equal(prepareVersionHint(inherited,p,f,'development'),null);
 const nullProto=Object.assign(Object.create(null),hint());assert.deepEqual(prepareVersionHint(nullProto,p,f,'development'),hint());
 const extra=hint();Object.defineProperty(extra,'configuration',{value:c,enumerable:false});assert.equal(prepareVersionHint(extra,p,f,'development'),null);
});
test('review actual M20 and M24 Axios seam sends canonical explicit IDs and reports only accepted request',async()=>{
 const original=api.defaults.adapter,calls:any[]=[];changed=0;api.defaults.adapter=async config=>{calls.push({method:config.method,url:config.url,data:config.data,key:config.headers.get('Idempotency-Key')});let data:unknown;if(config.method==='get'&&config.url===`/projects/${p}/functions/${f}/deployments`)data=page();else if(config.method==='get'&&config.url===`/projects/${p}/functions/${f}/versions/${v}`)data=version(v.toUpperCase(),p.toUpperCase(),f.toUpperCase());else if(config.method==='post'&&config.url===`/projects/${p}/functions/${f}/deployments`){data={...deployment(),state:'failed'};}else throw Error('Unexpected in-memory request');return{data:{success:true,data},status:config.method==='post'?202:200,statusText:'OK',headers:{},config};};
 const h=await mount(base+'/deployments',hint());try{await fill(h.el,'Configuration revision ID',c.toUpperCase());assert.equal(calls.filter(x=>x.method==='post').length,0);await submit(h.el);const mutations=calls.filter(x=>x.method==='post');assert.equal(mutations.length,1);assert.deepEqual(JSON.parse(mutations[0].data),{version_id:v,configuration_id:c});assert.match(mutations[0].key,/^[0-9a-f-]{36}$/i);assert.equal(changed,1);assert.ok(h.el.textContent?.includes('request accepted'));assert.ok(!h.el.textContent?.includes('Activation returned'));}finally{api.defaults.adapter=original;await h.close();}
});
test('review source refresh masks old valid handoff until current M20 refresh finishes',async()=>{
 const restore=mocks(),pending=deferred<FunctionsVersion>();let n=0;svc.version=async()=>++n===1?version():pending.promise;const h=await mount(base+'/versions');try{await click(button(h.el,'Inspect version'));assert.ok(handoff(h.el));await click(button(h.el,'Refresh version details'));assert.equal(handoff(h.el),undefined);await act(async()=>pending.resolve(version(v,p,other)));await flush();assert.equal(handoff(h.el),undefined);assert.ok(h.el.querySelector('[role="alert"]'));}finally{restore();await h.close();}
});
test('review pending preparation ignores synthetic events against disabled version and configuration inputs',async()=>{
 const restore=mocks(),pending=deferred<FunctionsDeployment>(),calls:any[]=[];svc.prepareDeployment=async(project,fn,versionId,configuration,key)=>{calls.push({versionId,configuration,key});return pending.promise;};const h=await mount(base+'/deployments',hint());try{await fill(h.el,'Configuration revision ID',c);await submit(h.el);assert.equal(field(h.el,'Immutable version ID').disabled,true);await fill(h.el,'Immutable version ID',other);await fill(h.el,'Configuration revision ID',other);await submit(h.el);assert.equal(calls.length,1);await act(async()=>pending.resolve(deployment()));await flush();assert.equal(field(h.el,'Immutable version ID').value,v);assert.equal(field(h.el,'Configuration revision ID').value,c);assert.equal(changed,1);}finally{restore();await h.close();}
});
test('review late failed M24 after route revisit cannot show old error or request ID',async()=>{
 const restore=mocks(),pending=deferred<FunctionsDeployment>();svc.prepareDeployment=async()=>pending.promise;const h=await mount(base+'/deployments',hint());try{await fill(h.el,'Configuration revision ID',c);await submit(h.el);await h.go(base+'/deployments',hint({versionId:other}));await fill(h.el,'Configuration revision ID',id(9));await act(async()=>pending.reject(new ApiError('STALE_PREPARE_FAILURE','UNCERTAIN',503,'stale-prepare-id')));await flush();assert.equal(field(h.el,'Immutable version ID').value,other);assert.equal(field(h.el,'Configuration revision ID').value,id(9));assert.ok(!h.el.textContent?.includes('STALE_PREPARE_FAILURE'));assert.ok(!h.el.textContent?.includes('stale-prepare-id'));assert.equal(changed,0);}finally{restore();await h.close();}
});
