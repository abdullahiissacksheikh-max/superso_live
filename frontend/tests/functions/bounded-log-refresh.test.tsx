// In-memory component/service responses and controlled five-second timers only.
import assert from 'node:assert/strict';
import {test} from 'node:test';
import {act} from 'react';
import {createRoot} from 'react-dom/client';
import {MemoryRouter,useLocation,useNavigate,type NavigateFunction} from 'react-router-dom';
import {Logs} from '../../src/components/functions/shared';
import {ApiError} from '../../src/services/api';
import type {FunctionsLogPage} from '../../src/services/functions.service';
const page=(message='line',complete=false,next:string|null=null):FunctionsLogPage=>({items:[{sequence:1,timestamp:'2026-12-12T00:00:00Z',severity:'info',source:'fixture',message}],complete,truncated:false,next_cursor:next});
const deferred=()=>{let resolve!:(p:FunctionsLogPage)=>void,reject!:(e:unknown)=>void;const promise=new Promise<FunctionsLogPage>((a,b)=>{resolve=a;reject=b;});return{promise,resolve,reject};};
async function flush(){for(let n=0;n<6;n++)await act(async()=>{await Promise.resolve();});}
async function mount(load:(c:string|undefined,s:AbortSignal)=>Promise<FunctionsLogPage>){
 const el=document.createElement('div');document.body.replaceChildren(el);const root=createRoot(el);let navigate!:NavigateFunction;
 function App(){navigate=useNavigate();const l=useLocation();return <Logs scope={l.pathname} load={load}/>;}
 await act(async()=>root.render(<MemoryRouter initialEntries={['/a']}><App/></MemoryRouter>));await flush();
 return{el,go:async(path:string)=>{await act(async()=>navigate(path));await flush();},close:()=>act(()=>root.unmount())};
}
async function click(el:Element,label:string){const b=[...el.querySelectorAll('button')].find(x=>x.textContent===label);assert.ok(b,label);await act(async()=>b.click());await flush();}
function timers(){const originalSet=globalThis.setTimeout,originalClear=globalThis.clearTimeout;let n=100000;const pending=new Map<number,()=>void>();
 globalThis.setTimeout=((fn:()=>void,ms?:number,...args:unknown[])=>ms===5000?(pending.set(++n,fn),n):originalSet(fn,ms,...args)) as typeof setTimeout;
 globalThis.clearTimeout=((id:any)=>pending.delete(Number(id))?undefined:originalClear(id)) as typeof clearTimeout;
 return{pending,tick:async()=>{const callbacks=[...pending.values()];pending.clear();await act(async()=>callbacks.forEach(f=>f()));await flush();},restore:()=>{globalThis.setTimeout=originalSet;globalThis.clearTimeout=originalClear;}};
}
test('no startup polling; explicit refresh replaces first page and preserves duplicate sequences',async()=>{
 const t=timers();let reads=0;const h=await mount(async()=>{reads++;return {...page('same sequence'),items:[...page('first').items,...page('second').items]};});try{assert.equal(reads,1);assert.equal(t.pending.size,0);assert.match(h.el.textContent!,/first/);assert.match(h.el.textContent!,/second/);await click(h.el,'Start bounded log refresh');assert.equal(reads,2);assert.equal(t.pending.size,1);await t.tick();assert.equal(reads,3);assert.equal(h.el.querySelector('pre')!.textContent!.split('first').length,2);await click(h.el,'Stop automatic log refresh');assert.equal(t.pending.size,0);await t.tick();assert.equal(reads,3);}finally{await h.close();t.restore();}
});
test('automatic session caps at twelve first-page reads and never follows opaque cursor',async()=>{
 const t=timers(),cursors:(string|undefined)[]=[];const h=await mount(async c=>{cursors.push(c);return page('bounded',false,'opaque');});try{await click(h.el,'Next log page');assert.equal(cursors.at(-1),'opaque');await click(h.el,'Start bounded log refresh');for(let i=0;i<11;i++)await t.tick();assert.equal(cursors.length,14);assert.ok(cursors.slice(2).every(c=>c===undefined));assert.equal(t.pending.size,0);assert.match(h.el.textContent!,/stopped after 12 requests/);}finally{await h.close();t.restore();}
});
test('complete pages and read errors stop rather than automatically retrying',async()=>{
 const t=timers();let reads=0;const h=await mount(async()=>{reads++;if(reads===2)return page('done',true);if(reads===3)throw new ApiError('Unavailable','LOG_READ',503,'actual-id');return page();});try{await click(h.el,'Start bounded log refresh');assert.equal(t.pending.size,0);assert.match(h.el.textContent!,/collection is complete/);await click(h.el,'Start bounded log refresh');assert.equal(t.pending.size,0);assert.match(h.el.textContent!,/actual-id/);assert.match(h.el.textContent!,/stopped after a read error/);await t.tick();assert.equal(reads,3);}finally{await h.close();t.restore();}
});
test('stop aborts in-flight automatic read and rejects late success',async()=>{
 const t=timers(),late=deferred();let reads=0,signal!:AbortSignal;const h=await mount(async(_c,s)=>{signal=s;return ++reads===1?page():late.promise;});try{await click(h.el,'Start bounded log refresh');await click(h.el,'Stop automatic log refresh');assert.equal(signal.aborted,true);await act(async()=>late.resolve(page('stale-canary')));await flush();assert.ok(!h.el.textContent!.includes('stale-canary'));assert.equal(t.pending.size,0);}finally{await h.close();t.restore();}
});
test('hidden document cancels timer and pending read without resuming automatically',async()=>{
 const t=timers(),late=deferred();let reads=0,signal!:AbortSignal;const h=await mount(async(_c,s)=>{signal=s;return ++reads===1?page():late.promise;});const old=Object.getOwnPropertyDescriptor(document,'visibilityState');try{await click(h.el,'Start bounded log refresh');Object.defineProperty(document,'visibilityState',{configurable:true,value:'hidden'});await act(async()=>document.dispatchEvent(new Event('visibilitychange')));assert.equal(signal.aborted,true);Object.defineProperty(document,'visibilityState',{configurable:true,value:'visible'});await act(async()=>document.dispatchEvent(new Event('visibilitychange')));await act(async()=>late.reject(new ApiError('stale','OLD',503,'stale-id')));await flush();assert.ok(!h.el.textContent!.includes('stale-id'));assert.equal(t.pending.size,0);await t.tick();assert.equal(reads,2);}finally{if(old)Object.defineProperty(document,'visibilityState',old);else delete (document as any).visibilityState;await h.close();t.restore();}
});
test('same-path and A-B-A visits abort old read and reset automatic session',async()=>{
 const t=timers(),late=deferred();let reads=0,old!:AbortSignal;const h=await mount(async(_c,s)=>{if(++reads===2){old=s;return late.promise;}return page(`fresh-${reads}`);});try{await click(h.el,'Start bounded log refresh');await h.go('/a');assert.equal(old.aborted,true);assert.equal(t.pending.size,0);assert.match(h.el.textContent!,/fresh-3/);await h.go('/b');await h.go('/a');await act(async()=>late.resolve(page('old-visit')));await flush();assert.ok(!h.el.textContent!.includes('old-visit'));assert.equal(t.pending.size,0);}finally{await h.close();t.restore();}
});
test('unmount clears pending timer; manual page selection stops refresh and retains truncation',async()=>{
 const t=timers(),queries:(string|undefined)[]=[];const h=await mount(async c=>{queries.push(c);return {...page('historical',false,c?null:'next'),truncated:true};});let closed=false;try{await click(h.el,'Start bounded log refresh');assert.equal(t.pending.size,1);await click(h.el,'Next log page');assert.equal(queries.at(-1),'next');assert.equal(t.pending.size,0);assert.match(h.el.textContent!,/Logs were truncated/);await click(h.el,'Start bounded log refresh');assert.equal(t.pending.size,1);await h.close();closed=true;assert.equal(t.pending.size,0);await t.tick();assert.equal(queries.length,4);}finally{if(!closed)await h.close();t.restore();}
});
