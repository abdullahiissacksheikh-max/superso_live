// Independent service/component fixtures only, no actual execution or API.
import assert from 'node:assert/strict';
import {test} from 'node:test';
import {act} from 'react';
import {createRoot} from 'react-dom/client';
import {MemoryRouter,useNavigate,type NavigateFunction} from 'react-router-dom';
import {ExecutionDetailPanel} from '../../src/pages/projects/functions/panels/ExecutionPanels';
import {functionsWorkspaceService as svc,type FunctionDefinition,type FunctionsExecution,type FunctionsExecutionResult} from '../../src/services/functions.service';
import {ApiError} from '../../src/services/api';
const p='11111111-1111-4111-8111-111111111111',f='22222222-2222-4222-8222-222222222222',e='33333333-3333-4333-8333-333333333333';
const fn={id:f,project_id:p,environment:'development',name:'review'} as FunctionDefinition;
const row=(state='succeeded')=>({id:e,project_id:p,function_id:f,environment:'development',state,attempt_count:1,deadline_at:'2026-12-13T00:00:00Z',cancel_requested:false} as FunctionsExecution);
const result=(output:unknown=null,state='succeeded')=>({execution_id:e,state,expires_at:'2026-12-13T00:00:00Z',...(state==='succeeded'?{output}:{error:{code:'USER_ERROR',message:'Safe error'}})} as FunctionsExecutionResult);
const defer=<T,>()=>{let resolve!:(v:T)=>void,reject!:(e:unknown)=>void;const promise=new Promise<T>((a,b)=>{resolve=a;reject=b;});return{promise,resolve,reject};};
async function flush(){for(let i=0;i<6;i++)await act(async()=>{await Promise.resolve();});}
async function click(el:Element,label='Retrieve terminal result'){const x=[...el.querySelectorAll('button')].find(x=>x.textContent===label);assert.ok(x,label);await act(async()=>x.click());await flush();}
async function mount(){const el=document.createElement('div');document.body.replaceChildren(el);const root=createRoot(el);let nav!:NavigateFunction;function View(){nav=useNavigate();return <ExecutionDetailPanel projectId={p} value={fn} executionId={e} changed={()=>{}}/>;}await act(async()=>root.render(<MemoryRouter initialEntries={['/execution']}><View/></MemoryRouter>));await flush();return{el,go:async(path:string)=>{await act(async()=>nav(path));await flush();},close:()=>act(()=>root.unmount())};}
function mocks(){const old={execution:svc.execution,result:svc.result,executionLogs:svc.executionLogs};svc.execution=async()=>row();svc.result=async()=>result();svc.executionLogs=async()=>({items:[],complete:false,truncated:false,next_cursor:null});return{restore:()=>Object.assign(svc,old)};}
test('review: M35 terminal state must agree with current immutable M34 state before payload display',async()=>{
 for(const [metadata,response] of [['failed','succeeded'],['succeeded','failed']]){const m=mocks();svc.execution=async()=>row(metadata);svc.result=async()=>result('STATE_MISMATCH_CANARY',response);const h=await mount();try{await click(h.el);assert.equal(Boolean(h.el.querySelector('[aria-label="Execution result"]')),false);assert.match(h.el.querySelector('[role="alert"]')!.textContent!,/does not match this execution/);assert.ok(!h.el.textContent?.includes('STATE_MISMATCH_CANARY'));}finally{await h.close();m.restore();}}
});
test('review: explicit null payload with only actual M35 fields is visible without parent-field invention',async()=>{
 const m=mocks();let gets=0;svc.result=async()=>{gets++;return result(null);};const h=await mount();try{await click(h.el);const shown=h.el.querySelector('[aria-label="Execution result"]')!;assert.equal(JSON.parse(shown.textContent!).output,null);assert.equal(gets,1);assert.equal(h.el.querySelector('[role="alert"]'),null);}finally{await h.close();m.restore();}
});
test('review: metadata refresh aborts result and late read error cannot replace current metadata denial',async()=>{
 const m=mocks(),pending=defer<FunctionsExecutionResult>();let signal!:AbortSignal;svc.result=async(_p,_f,_e,s)=>{signal=s!;return pending.promise;};const h=await mount();try{await click(h.el);svc.execution=async()=>{throw new ApiError('Current metadata denied','CURRENT_METADATA',403,'metadata-current-id');};await click(h.el,'Refresh execution');assert.equal(signal.aborted,true);await act(async()=>pending.reject(new ApiError('Old result','OLD_RESULT',503,'old-result-id')));await flush();assert.equal(h.el.querySelector('[role="alert"] code')?.textContent,'metadata-current-id');assert.ok(!h.el.textContent?.includes('old-result-id'));assert.equal(Boolean(h.el.querySelector('[aria-label="Execution result"]')),false);}finally{await h.close();m.restore();}
});
test('review: same-path query/hash visit retires success and leaves new null result authoritative',async()=>{
 const m=mocks(),old=defer<FunctionsExecutionResult>();let gets=0;const signals:AbortSignal[]=[];svc.result=async(_p,_f,_e,s)=>{signals.push(s!);return ++gets===1?old.promise:result(null);};const h=await mount();try{await click(h.el);await h.go('/execution?visit=second#result');assert.equal(signals[0].aborted,true);await click(h.el);await act(async()=>old.resolve(result('OLD_QUERY_CANARY')));await flush();assert.equal(JSON.parse(h.el.querySelector('[aria-label="Execution result"]')!.textContent!).output,null);assert.ok(!h.el.textContent?.includes('OLD_QUERY_CANARY'));}finally{await h.close();m.restore();}
});
test('review: newer malformed result rejects payload and ignored-abort older success cannot overwrite it',async()=>{
 const m=mocks(),old=defer<FunctionsExecutionResult>();let gets=0;svc.result=async()=>++gets===1?old.promise:({...result('BAD_CURRENT'),execution_id:'44444444-4444-4444-8444-444444444444'});const h=await mount();try{await click(h.el);await click(h.el);await act(async()=>old.resolve(result('OLD_VALID_CANARY')));await flush();assert.equal(Boolean(h.el.querySelector('[aria-label="Execution result"]')),false);assert.match(h.el.querySelector('[role="alert"]')!.textContent!,/does not match/);assert.ok(!h.el.textContent?.includes('OLD_VALID_CANARY'));assert.ok(!h.el.textContent?.includes('BAD_CURRENT'));}finally{await h.close();m.restore();}
});
test('review: unknown thrown object uses fixed fallback without inspecting getters or minting mutation key',async()=>{
 const m=mocks(),unknown=Object.create(null);for(const k of ['message','requestId','headers','response','details','toString','toJSON'])Object.defineProperty(unknown,k,{get(){throw Error('forbidden accessor');}});svc.result=async()=>{throw unknown;};const h=await mount(),original=crypto.randomUUID;let keys=0;crypto.randomUUID=()=>{keys++;throw Error('read generated key');};try{await click(h.el);assert.match(h.el.querySelector('[role="alert"]')!.textContent!,/terminal result is unavailable/);assert.equal(h.el.querySelector('[role="alert"] code'),null);assert.equal(keys,0);assert.ok(!h.el.textContent?.includes('forbidden accessor'));}finally{crypto.randomUUID=original;await h.close();m.restore();}
});
