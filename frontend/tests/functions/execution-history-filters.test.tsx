// Real React DOM with mocked owner service calls, no browser or network.
import assert from 'node:assert/strict';
import { test } from 'node:test';
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { MemoryRouter } from 'react-router-dom';
import { ApiError } from '../../src/services/api';
import { functionsWorkspaceService as svc, type FunctionDefinition, type FunctionsExecution } from '../../src/services/functions.service';
import { ExecutionsPanel, parseExecutionHistoryFilters } from '../../src/pages/projects/functions/panels/ExecutionPanels';
const fid='00000000-0000-4000-8000-000000000001',dep='ABCDEF00-0000-4000-8000-000000000001';
const from='2026-01-01T00:00:00.000000001Z',to='2026-01-01T00:00:00.000000002Z';
const fn={id:fid,project_id:'A',environment:'development',name:'hello'} as FunctionDefinition;
const execution={id:'00000000-0000-4000-8000-000000000002',project_id:'A',function_id:fid,deployment_id:dep.toLowerCase(),environment:'development',state:'failed',attempt_count:1,deadline_at:'2026-01-01T01:00:00Z',created_at:'2026-01-01T00:00:00Z',cancel_requested:false} as FunctionsExecution;
const page=(items:FunctionsExecution[]=[],next:string|null=null)=>({items,page:{next_cursor:next,has_more:next!==null}});
const panel=(p='A',f=fn)=><ExecutionsPanel projectId={p} value={f} changed={()=>{}}/>;
async function flush(){for(let i=0;i<5;i++)await act(async()=>{await Promise.resolve();});}
async function mount(element:React.ReactNode){const el=document.createElement('div');document.body.replaceChildren(el);const root=createRoot(el);const render=async(e:React.ReactNode)=>{await act(async()=>root.render(<MemoryRouter>{e}</MemoryRouter>));await flush();};await render(element);return{el,render,close:()=>act(()=>root.unmount())};}
function button(el:Element,label:string){const b=[...el.querySelectorAll('button')].find(b=>b.textContent===label);assert.ok(b,`Missing ${label}`);return b;}
async function click(el:Element,label:string){await act(()=>button(el,label).click());await flush();}
function input(el:Element,label:string){const l=[...el.querySelectorAll('label')].find(l=>l.textContent?.startsWith(label));assert.ok(l);const i=l.querySelector('input');assert.ok(i);return i;}
async function fill(el:Element,label:string,value:string){const i=input(el,label);await act(()=>{Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value')!.set!.call(i,value);i.dispatchEvent(new Event('input',{bubbles:true}));});await flush();}
async function status(el:Element,value:string){await act(()=>{const select=el.querySelector('select')!;select.value=value;select.dispatchEvent(new Event('change',{bubbles:true}));});await flush();}
async function apply(el:Element){await act(()=>el.querySelector('form')!.dispatchEvent(new Event('submit',{bubbles:true,cancelable:true})));await flush();}
async function draft(el:Element){await fill(el,'Deployment ID',dep);await fill(el,'From (UTC',from);await fill(el,'To (UTC',to);}

test('strict UTC calendar and nanosecond validation never normalizes invalid dates',()=>{
 for(const value of ['2025-02-29T00:00:00Z','2026-02-30T00:00:00Z','2026-04-31T00:00:00Z','2026-13-01T00:00:00Z','2026-01-00T00:00:00Z','2026-01-01T24:00:00Z','2026-01-01T00:60:00Z','2026-01-01T00:00:60Z','0000-01-01T00:00:00Z','2026-01-01T00:00:00.1234567890Z','2026-01-01T01:00:00+01:00','2026-01-01',' 2026-01-01T00:00:00Z','9999-12-31T23:59:59.999999001Z'])assert.throws(()=>parseExecutionHistoryFilters({deployment:'',from:value,to:'9999-12-31T23:59:59.999999Z'}));
 assert.deepEqual(parseExecutionHistoryFilters({deployment:dep,from,to}),{deployment_id:dep.toLowerCase(),from,to});
 for(const [a,b]of [['0001-01-01T00:00:00Z','9999-12-31T23:59:59.999999Z'],['2999-02-28T00:00:00Z','3000-01-01T00:00:00Z'],['2400-02-29T00:00:00Z','2400-03-01T00:00:00Z']])assert.deepEqual(parseExecutionHistoryFilters({deployment:'',from:a,to:b}),{from:a,to:b});
 for(const value of ['00000000-0000-0000-0000-000000000000',dep.replaceAll('-',''),` ${dep}`,'<script>'])assert.throws(()=>parseExecutionHistoryFilters({deployment:value,from:'',to:''}));
 for(const [a,b]of [[from,''],['',to],[to,from],[from,from],['2026-01-01T00:00:00.1Z','2026-01-01T00:00:00.100000000Z']])assert.throws(()=>parseExecutionHistoryFilters({deployment:'',from:a,to:b}));
 assert.deepEqual(parseExecutionHistoryFilters({deployment:'',from:'',to:''}),{});
});
test('draft edits do not request; atomic apply and identical apply reset page cursor',async()=>{
 const original=svc.executions;const calls:any[]=[];svc.executions=async(_p,_f,q)=>{calls.push({...q});return page([execution],'old-page-two');};const h=await mount(panel());try{assert.deepEqual(calls,[{cursor:undefined}]);await draft(h.el);assert.equal(calls.length,1);await click(h.el,'Next page');assert.equal(calls.at(-1).cursor,'old-page-two');await apply(h.el);assert.deepEqual(calls.at(-1),{cursor:undefined,deployment_id:dep.toLowerCase(),from,to});await click(h.el,'Next page');await apply(h.el);assert.deepEqual(calls.at(-1),{cursor:undefined,deployment_id:dep.toLowerCase(),from,to});assert.ok(h.el.textContent?.includes('Applied deployment: '+dep.toLowerCase()));}finally{svc.executions=original;await h.close();}
});
test('status remains immediate; Clear deployment/time preserves status and resets first page',async()=>{
 const original=svc.executions;const calls:any[]=[];svc.executions=async(_p,_f,q)=>{calls.push({...q});return page([execution],'page-two');};const h=await mount(panel());try{await status(h.el,'failed');assert.deepEqual(calls.at(-1),{cursor:undefined,status:'failed'});await draft(h.el);await apply(h.el);await click(h.el,'Next page');await click(h.el,'Clear deployment/time');assert.deepEqual(calls.at(-1),{cursor:undefined,status:'failed'});assert.equal(h.el.querySelector('select')?.value,'failed');for(const l of ['Deployment ID','From (UTC','To (UTC'])assert.equal(input(h.el,l).value,'');}finally{svc.executions=original;await h.close();}
});
test('invalid draft leaves applied filters and current page intact without service call',async()=>{
 const original=svc.executions;const calls:any[]=[];svc.executions=async(_p,_f,q)=>{calls.push({...q});return page([execution],'page-two');};const h=await mount(panel());try{await draft(h.el);await apply(h.el);await click(h.el,'Next page');const n=calls.length;await fill(h.el,'To (UTC','2026-02-30T00:00:00Z');await apply(h.el);assert.equal(calls.length,n);assert.ok(h.el.querySelector('[role="alert"]')?.textContent?.includes('valid UTC calendar'));assert.equal(calls.at(-1).cursor,'page-two');assert.ok(h.el.textContent?.includes(to+' (exclusive)'));}finally{svc.executions=original;await h.close();}
});
test('refresh and Reconnect retain applied filters while recovering an invalid cursor',async()=>{
 const original=svc.executions;const calls:any[]=[];svc.executions=async(_p,_f,q)=>{calls.push({...q});if(q?.cursor)throw new ApiError('Expired','INVALID_CURSOR',400,'real-validated-id');return page([execution],'page-two');};const h=await mount(panel());try{await status(h.el,'failed');await draft(h.el);await apply(h.el);for(const recovery of ['Reconnect','Refresh execution history']){await click(h.el,'Next page');assert.ok(h.el.textContent?.includes('real-validated-id'));await click(h.el,recovery);assert.deepEqual(calls.at(-1),{cursor:undefined,status:'failed',deployment_id:dep.toLowerCase(),from,to});assert.equal(h.el.querySelector('[role="alert"]'),null);}}finally{svc.executions=original;await h.close();}
});
test('project/function/environment changes clear drafts/applied/status before request including A-B-A',async()=>{
 const original=svc.executions;const calls:any[]=[];svc.executions=async(p,f,q)=>{calls.push({p,f,...q});return page();};const h=await mount(panel());try{for(const [p,f]of [['B',{...fn,project_id:'B'}],['A',fn],['A',{...fn,id:'00000000-0000-4000-8000-000000000003'}],['A',{...fn,environment:'production'}]] as [string,FunctionDefinition][]){await status(h.el,'failed');await draft(h.el);await apply(h.el);await h.render(panel(p,f));assert.deepEqual(calls.at(-1),{p,f:f.id,cursor:undefined});assert.equal(h.el.querySelector('select')?.value,'');for(const l of ['Deployment ID','From (UTC','To (UTC'])assert.equal(input(h.el,l).value,'');assert.ok(h.el.textContent?.includes('All times'));}}finally{svc.executions=original;await h.close();}
});
test('new filter request aborts and hides late previous cursor data',async()=>{
 const original=svc.executions;let resolve!:(value:ReturnType<typeof page>)=>void;const pending=new Promise<ReturnType<typeof page>>(r=>{resolve=r;});let oldSignal:AbortSignal|undefined;svc.executions=async(_p,_f,q,signal)=>{if(q?.cursor){oldSignal=signal;return pending;}return page(q?.deployment_id?[]:[execution],'page-two');};const h=await mount(panel());try{await click(h.el,'Next page');await draft(h.el);await apply(h.el);assert.equal(oldSignal?.aborted,true);await act(async()=>resolve(page([{...execution,id:'late-old-row'}])));await flush();assert.ok(!h.el.textContent?.includes('late-old-row'));assert.ok(h.el.textContent?.includes('No records have been returned.'));assert.ok(h.el.textContent?.includes('Only executions matching the applied filters are listed.'));}finally{svc.executions=original;await h.close();}
});
