// Independent compile-time flag variants and mocked services only.
import assert from 'node:assert/strict';
import {test} from 'node:test';
import {act} from 'react';
import {createRoot} from 'react-dom/client';
import {MemoryRouter,useNavigate,type NavigateFunction} from 'react-router-dom';
import TriggerRemoval from '../../src/components/functions/TriggerRemoval';
import {TriggersPanel,SchedulePanel} from '../../src/pages/projects/functions/panels/OperationsPanels';
import {functionsWorkspaceService as svc,type FunctionDefinition} from '../../src/services/functions.service';
const enabled=import.meta.env?.VITE_FUNCTIONS_TRIGGER_MUTATIONS==='true';
const p='11111111-1111-4111-8111-111111111111',f='22222222-2222-4222-8222-222222222222',a='33333333-3333-4333-8333-333333333333',b='44444444-4444-4444-8444-444444444444';
const fn={id:f,project_id:p,environment:'development',name:'review'} as FunctionDefinition;
const defer=()=>{let resolve!:(v:{accepted:boolean})=>void,reject!:(e:unknown)=>void;const promise=new Promise<{accepted:boolean}>((a,b)=>{resolve=a;reject=b;});return{promise,resolve,reject};};
async function flush(){for(let i=0;i<6;i++)await act(async()=>{await Promise.resolve();});}
function button(el:Element,label:string){const x=[...el.querySelectorAll('button')].find(x=>x.textContent===label);assert.ok(x,label);return x;}
async function click(el:Element,label:string){await act(async()=>button(el,label).click());await flush();}
async function fill(el:Element,value:string){const x=el.querySelector('[role="dialog"] input')!;await act(async()=>{Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value')!.set!.call(x,value);x.dispatchEvent(new Event('input',{bubbles:true}));});await flush();}
async function mount(mode:'control'|'triggers'|'schedule'='control'){
 const el=document.createElement('div');document.body.replaceChildren(el);const root=createRoot(el);let nav!:NavigateFunction,accepted=0;
 type C={id:string;valid:boolean;environment:string};let c:C={id:a,valid:true,environment:'development'};
 function View({config}:{config:C}){nav=useNavigate();return mode==='triggers'?<TriggersPanel projectId={p} value={fn} changed={()=>{}}/>:mode==='schedule'?<SchedulePanel projectId={p} value={fn} triggerId={a} changed={()=>{}}/>:<TriggerRemoval projectId={p} functionId={f} environment={config.environment} targetId={config.id} kind="trigger" valid={config.valid} onAccepted={()=>accepted++}/>;}
 const render=async(next:Partial<C>={})=>{c={...c,...next};await act(async()=>root.render(<MemoryRouter initialEntries={['/review']}><View config={c}/></MemoryRouter>));await flush();};await render();return{el,render,accepted:()=>accepted,go:async(path:string)=>{await act(async()=>nav(path));await flush();},close:()=>act(()=>root.unmount())};
}
function mocks(){const old={deleteTrigger:svc.deleteTrigger,deleteSchedule:svc.deleteSchedule,triggers:svc.triggers,schedule:svc.schedule};const calls:any[]=[];svc.deleteTrigger=async(...args)=>{calls.push(['trigger',...args]);return{accepted:true};};svc.deleteSchedule=async(...args)=>{calls.push(['schedule',...args]);return{accepted:true};};return{calls,restore:()=>Object.assign(svc,old)};}
if(!enabled){
 test('review default: real trigger rows expose disabled removal with no dialog or service call',async()=>{
 const m=mocks();svc.triggers=async()=>({items:[{id:a,project_id:p,function_id:f,environment:'development',name:'owned',type:'schedule',enabled:false,revision:1}] as any,page:{next_cursor:null,has_more:false}});const h=await mount('triggers');try{const x=button(h.el,'Review trigger removal');assert.equal(x.disabled,true);await act(async()=>x.dispatchEvent(new MouseEvent('click',{bubbles:true,cancelable:true})));await flush();assert.equal(h.el.querySelector('[role="dialog"]'),null);assert.equal(m.calls.length,0);assert.match(h.el.textContent!,/requires qualified/);}finally{await h.close();m.restore();}
 });
 test('review default: current schedule row remains disabled and rerender cannot opt in',async()=>{
 const m=mocks();svc.schedule=async()=>({project_id:p,trigger_id:a,environment:'development',next_due_at:'2026-12-12T00:00:00Z',cron:'0 * * * *',timezone:'UTC',overlap:'skip',revision:1} as any);const h=await mount('schedule');try{await h.render();assert.equal(button(h.el,'Review schedule removal').disabled,true);await act(async()=>button(h.el,'Review schedule removal').dispatchEvent(new MouseEvent('click',{bubbles:true})));await flush();assert.equal(m.calls.length,0);assert.equal(h.el.querySelector('[role="dialog"]'),null);}finally{await h.close();m.restore();}
 });
}else{
 test('review synthetic: actual trigger history ancestry and accepted receipt drive one scoped refresh',async()=>{
 const m=mocks();let reads=0;svc.triggers=async()=>{reads++;return{items:[{id:a,project_id:'foreign-project',function_id:f,environment:'development',name:'foreign',type:'event',enabled:false,revision:1},{id:b,project_id:p,function_id:f,environment:'development',name:'owned',type:'event',enabled:false,revision:1}] as any,page:{next_cursor:null,has_more:false}};};const h=await mount('triggers');try{const controls=[...h.el.querySelectorAll('button')].filter(x=>x.textContent==='Review trigger removal');assert.equal(controls[0].disabled,true);assert.equal(controls[1].disabled,false);await act(async()=>controls[1].click());await flush();await fill(h.el,b);await click(h.el,'Confirm trigger removal');assert.equal(reads,2);assert.equal(m.calls.length,1);assert.deepEqual(m.calls[0].slice(0,4),['trigger',p,f,b]);assert.match(h.el.textContent!,/does not confirm all in-flight work has stopped/);}finally{await h.close();m.restore();}
 });
 test('review synthetic: schedule false receipt does not refresh; retry reuses key and accepted receipt refreshes once',async()=>{
 const m=mocks();let reads=0,n=0;svc.schedule=async()=>{reads++;return{project_id:p,trigger_id:a,environment:'development',next_due_at:'2026-12-12T00:00:00Z',cron:'0 * * * *',timezone:'UTC',overlap:'skip',revision:1} as any;};svc.deleteSchedule=async(...args)=>{m.calls.push(['schedule',...args]);return{accepted:++n>1};};const h=await mount('schedule');try{await click(h.el,'Review schedule removal');await fill(h.el,a);await click(h.el,'Confirm schedule removal');assert.equal(reads,1);assert.equal(h.el.querySelector('[role="dialog"]')!==null,true);await click(h.el,'Confirm schedule removal');assert.equal(reads,2);assert.equal(m.calls.length,2);assert.deepEqual(m.calls[0],m.calls[1]);assert.deepEqual(m.calls[0].slice(0,4),['schedule',p,f,a]);assert.equal(h.el.querySelector('[role="dialog"]'),null);}finally{await h.close();m.restore();}
 });
 test('review synthetic: current ancestry revocation after acknowledgement prevents confirmation',async()=>{
 const m=mocks(),h=await mount();try{await click(h.el,'Review trigger removal');await fill(h.el,a);await h.render({valid:false});assert.equal(h.el.querySelector('[role="dialog"]'),null);assert.equal(button(h.el,'Review trigger removal').disabled,true);assert.equal(m.calls.length,0);await h.render({valid:true});assert.equal(button(h.el,'Confirm trigger removal').disabled,false);}finally{await h.close();m.restore();}
 });
 test('review synthetic: changed target/environment retires uncertainty key and late completion across A-B-A',async()=>{
 const m=mocks(),late=defer();svc.deleteTrigger=async(...args)=>{m.calls.push(['trigger',...args]);return m.calls.length===1?late.promise:{accepted:true};};const h=await mount();try{await click(h.el,'Review trigger removal');await fill(h.el,a);await click(h.el,'Confirm trigger removal');await h.render({id:b,environment:'production'});await h.render({id:a,environment:'development'});await click(h.el,'Review trigger removal');await fill(h.el,a);await click(h.el,'Confirm trigger removal');assert.equal(h.accepted(),1);assert.notEqual(m.calls[0][4],m.calls[1][4]);await act(async()=>late.resolve({accepted:true}));await flush();assert.equal(h.accepted(),1);assert.equal(h.el.querySelector('[role="dialog"]'),null);}finally{await h.close();m.restore();}
 });
 test('review synthetic: same-path query visit clears acknowledged dialog and fences late rejection',async()=>{
 const m=mocks(),late=defer();svc.deleteTrigger=async(...args)=>{m.calls.push(['trigger',...args]);return late.promise;};const h=await mount();try{await click(h.el,'Review trigger removal');await fill(h.el,a);await click(h.el,'Confirm trigger removal');await h.go('/review?visit=second');await act(async()=>late.reject(Error('retired secret canary')));await flush();assert.equal(h.accepted(),0);assert.equal(h.el.querySelector('[role="dialog"]'),null);assert.ok(!h.el.textContent?.includes('retired secret canary'));await click(h.el,'Review trigger removal');assert.equal((h.el.querySelector('input') as HTMLInputElement).value,'');assert.equal(button(h.el,'Confirm trigger removal').disabled,true);}finally{await h.close();m.restore();}
 });
}
