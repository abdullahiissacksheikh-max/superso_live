// Error guidance, readiness-pending and disabled-flag fixtures. Mocked React/router
// only; no live backend, worker or browser.
import assert from 'node:assert/strict';
import {test} from 'node:test';
import {act} from 'react';
import {createRoot} from 'react-dom/client';
import {MemoryRouter,Route,Routes} from 'react-router-dom';
import {AxiosError} from 'axios';
import {ApiError} from '../../src/services/api';
import {functionsWorkspaceService as svc,type FunctionDefinition,type FunctionsDeployment} from '../../src/services/functions.service';
import {DeploymentsPanel} from '../../src/pages/projects/functions/panels/LifecyclePanels';
import {problem,captureProblem,useAction,ActionStatus,ResourceState,useResource,FUNCTIONS_UNAVAILABLE_GUIDANCE,FUNCTIONS_NOT_ENABLED_GUIDANCE,FUNCTIONS_UNREACHABLE_GUIDANCE} from '../../src/components/functions/shared';
import {offeredPermissions,PERMISSIONS} from '../../src/types/api-key.types';

const id=(n:number)=>`${n.toString(16).padStart(8,'0')}-abcd-4000-8000-abcdef${String(n).padStart(6,'0')}`;
const p=id(1),f=id(2);
async function flush(){for(let i=0;i<6;i++)await act(async()=>{await Promise.resolve();});}
async function mount(node:React.ReactNode,path='/'){const el=document.createElement('div');document.body.replaceChildren(el);const root=createRoot(el);await act(async()=>root.render(<MemoryRouter initialEntries={[path]}>{node}</MemoryRouter>));await flush();return{el,close:()=>act(()=>root.unmount())};}

test('backend 503 SERVICE_UNAVAILABLE maps to guidance and keeps the server reference',()=>{
 const text=problem(new ApiError('Functions service unavailable','SERVICE_UNAVAILABLE',503,'req-1'));
 assert.ok(text.startsWith(FUNCTIONS_UNAVAILABLE_GUIDANCE));
 assert.match(text,/deployment readiness review/);
 assert.match(text,/Server response: SERVICE_UNAVAILABLE: Functions service unavailable/);
 assert.equal(captureProblem(new ApiError('Functions service unavailable','SERVICE_UNAVAILABLE',503,'req-1'),'fallback').requestId,'req-1');
});

test('other 503 codes keep their existing code and message presentation',()=>{
 assert.equal(problem(new ApiError('Unavailable','LOG_READ',503)),'LOG_READ: Unavailable');
});

test('unmounted Functions routes map to not-enabled guidance; resource NOT_FOUND does not',()=>{
 assert.equal(problem(new ApiError(`Cannot GET /api/v1/projects/${p}/functions`,'ERROR',404)),FUNCTIONS_NOT_ENABLED_GUIDANCE);
 assert.equal(problem(new ApiError('Functions resource not found','NOT_FOUND',404)),'This Functions resource is unavailable.');
 assert.equal(problem(new ApiError('Cannot GET thing','OTHER',404)),'This Functions resource is unavailable.');
});

test('runtime, result, quota and rate codes map to actionable guidance',()=>{
 assert.match(problem(new ApiError('Runtime is not qualified','RUNTIME_UNSUPPORTED',422)),/^This runtime is not qualified on this server\. Choose a qualified runtime/);
 assert.equal(problem(new ApiError('Execution result not ready','RESULT_NOT_READY',409)),'The execution result is not ready yet. Refresh after the execution reaches a final state. (Server response: RESULT_NOT_READY: Execution result not ready)');
 assert.match(problem(new ApiError('Execution result expired','RESULT_EXPIRED',410)),/expired under the retention policy.*\(Server response: RESULT_EXPIRED: Execution result expired\)$/);
 for(const msg of ['Functions quota exceeded','Functions readiness admission capacity exceeded'])assert.match(problem(new ApiError(msg,'QUOTA_EXCEEDED',429)),/^A Functions quota or capacity limit is reached\. Wait at least a minute/);
 for(const code of ['RATE_LIMIT_EXCEEDED','RATE_LIMITED'])assert.match(problem(new ApiError('Functions rate exceeded',code,429)),/^Too many Functions requests\./);
 assert.match(problem(new ApiError('Functions state conflict','STATE_CONFLICT',409)),/^STATE_CONFLICT: Functions state conflict Refresh and review/);
});

test('no-response and generic gateway Axios failures map to guidance; other raw messages are preserved',()=>{
 assert.equal(captureProblem(new AxiosError('Network Error','ERR_NETWORK'),'fallback').error,FUNCTIONS_UNREACHABLE_GUIDANCE);
 assert.equal(captureProblem(new AxiosError('timeout of 15000ms exceeded','ECONNABORTED'),'fallback').error,FUNCTIONS_UNREACHABLE_GUIDANCE);
 assert.equal(problem(new AxiosError('Request failed with status code 502','ERR_BAD_RESPONSE')),FUNCTIONS_UNAVAILABLE_GUIDANCE+' (HTTP 502)');
 assert.equal(captureProblem(new AxiosError('Request failed with status code 504','ERR_BAD_RESPONSE'),'fallback').error,FUNCTIONS_UNAVAILABLE_GUIDANCE+' (HTTP 504)');
 assert.equal(captureProblem(new AxiosError('Raw message','ERR_BAD_RESPONSE'),'fallback').error,'Raw message');
 assert.equal(captureProblem(new Error('ordinary'),'fallback').error,'ordinary');
 assert.equal(captureProblem('x','fallback').error,'fallback');
});

test('resource and action states render guidance with reconnect and request ID instead of the raw error',async()=>{
 function View(){const state=useResource('s',async()=>{throw new ApiError('Functions service unavailable','SERVICE_UNAVAILABLE',503,'resource-id');});const action=useAction('a');return <><ResourceState state={state} retry={()=>{}}><p>data</p></ResourceState><button onClick={()=>void action.run('i',async()=>{throw new ApiError('Functions service unavailable','SERVICE_UNAVAILABLE',503,'action-id');},'ok')}>Run</button><ActionStatus action={action}/></>;}
 const h=await mount(<View/>);
 try{
  const alerts=()=>[...h.el.querySelectorAll('[role="alert"]')];
  assert.equal(alerts().length,1);assert.match(alerts()[0].textContent!,/temporarily unavailable/);assert.match(alerts()[0].textContent!,/resource-id/);
  assert.ok([...h.el.querySelectorAll('button')].some(b=>b.textContent==='Reconnect'));
  await act(async()=>[...h.el.querySelectorAll('button')].find(b=>b.textContent==='Run')!.click());await flush();
  assert.equal(alerts().length,2);assert.match(alerts()[1].textContent!,/temporarily unavailable.*may have been accepted/s);assert.match(alerts()[1].textContent!,/action-id/);
 }finally{await h.close();}
});

const deployment=(state:FunctionsDeployment['state'])=>({id:id(20),project_id:p,function_id:f,environment:'development',version_id:id(3),configuration_id:id(4),state,cancel_requested:false,created_at:'2026-12-12T00:00:00Z'} as FunctionsDeployment);
async function deployments(rows:FunctionsDeployment[],activate?:typeof svc.activateDeployment){
 const original={deployments:svc.deployments,activateDeployment:svc.activateDeployment};svc.deployments=async()=>({items:rows,page:{next_cursor:null,has_more:false}});if(activate)svc.activateDeployment=activate;
 const fn={id:f,project_id:p,environment:'development',name:'fixture',generation:2} as FunctionDefinition;
 const h=await mount(<Routes><Route path="/x" element={<DeploymentsPanel projectId={p} value={fn} changed={()=>{}}/>}/></Routes>,'/x');
 return{...h,restore:()=>Object.assign(svc,original)};
}

test('a preparing deployment shows readiness-pending guidance and offers no activation',async()=>{
 const h=await deployments([deployment('preparing')]);
 try{
  const note=h.el.querySelector('[role="note"]');assert.ok(note);assert.match(note!.textContent!,/^Readiness pending\./);assert.match(note!.textContent!,/deployment review/);
  assert.ok(![...h.el.querySelectorAll('button')].some(b=>b.textContent==='Activate deployment'));
 }finally{await h.close();h.restore();}
 const ready=await deployments([deployment('ready')]);
 try{assert.equal(ready.el.querySelector('[role="note"]'),null);assert.ok([...ready.el.querySelectorAll('button')].some(b=>b.textContent==='Activate deployment'));}finally{await ready.close();ready.restore();}
});

test('activation refused as not ready (503) shows unavailable guidance, not the raw error',async()=>{
 let calls=0;const h=await deployments([deployment('ready')],async()=>{calls++;throw new ApiError('Functions service unavailable','SERVICE_UNAVAILABLE',503,'activate-id');});
 try{
  await act(async()=>[...h.el.querySelectorAll('button')].find(b=>b.textContent==='Activate deployment')!.click());await flush();
  const confirm=[...document.body.querySelectorAll('button')].find(b=>b.textContent==='Activate');assert.ok(confirm,'confirmation');
  await act(async()=>confirm!.click());await flush();
  assert.equal(calls,1);
  const alert=[...document.body.querySelectorAll('[role="alert"]')].find(a=>/temporarily unavailable/.test(a.textContent!));assert.ok(alert);assert.match(alert!.textContent!,/activate-id/);
 }finally{await h.close();h.restore();}
});

test('Functions API key scopes are hidden while Functions is disabled unless a key already holds them',()=>{
 assert.deepEqual(offeredPermissions([],false),['read','write','delete']);
 assert.deepEqual(offeredPermissions(['read','functions:invoke'],false),['read','write','delete','functions:invoke']);
 assert.deepEqual(offeredPermissions([],true),[...PERMISSIONS]);
 // Test bundles define no Vite env, which is the disabled default.
 assert.deepEqual(offeredPermissions(),['read','write','delete']);
});
