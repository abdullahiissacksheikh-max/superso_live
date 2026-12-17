// Independent synthetic metadata/URL lifecycle review. No browser or OS download.
import assert from 'node:assert/strict';
import {test} from 'node:test';
import {act} from 'react';
import {createRoot} from 'react-dom/client';
import {MemoryRouter,Routes,Route,useNavigate,useParams,type NavigateFunction} from 'react-router-dom';
import {SourcesPanel} from '../../src/pages/projects/functions/panels/LifecyclePanels';
import {functionsWorkspaceService as svc,type FunctionDefinition,type FunctionsSource} from '../../src/services/functions.service';
import {ApiError} from '../../src/services/api';
const p='11111111-1111-4111-8111-111111111111',f='22222222-2222-4222-8222-222222222222',a='33333333-3333-4333-8333-333333333333',b='44444444-4444-4444-8444-444444444444';
const base=`/p/${p}/f/${f}`;
const row=(id=a,project=p)=>({id,project_id:project,function_id:f,environment:'development',state:'validated',size_bytes:1,created_at:'2026-12-12T00:00:00Z',sha256:'a'.repeat(64),manifest:{}} as FunctionsSource);
const defer=<T,>()=>{let resolve!:(v:T)=>void,reject!:(v:unknown)=>void;const promise=new Promise<T>((a,b)=>{resolve=a;reject=b;});return{promise,resolve,reject};};
async function flush(){for(let i=0;i<5;i++)await act(async()=>{await Promise.resolve();});}
async function click(el:Element){await act(async()=>el.dispatchEvent(new MouseEvent('click',{bubbles:true,cancelable:true})));await flush();}
let nav:NavigateFunction;
function Page({name}:{name:string}){nav=useNavigate();const {project='',fn=''}=useParams();return <SourcesPanel projectId={project} value={{id:fn,project_id:project,environment:'development',name,runtime_id:'node-fixture'} as FunctionDefinition} changed={()=>{}}/>;}
async function harness(rows=[row(),row(b)]){
 const orig={sources:svc.sources,download:svc.downloadSource,create:URL.createObjectURL,revoke:URL.revokeObjectURL,click:window.HTMLAnchorElement.prototype.click};
 const events={urls:[] as string[],revoked:[] as string[],clicks:[] as string[],requests:[] as any[],clickError:false,revokeError:false};
 svc.sources=async()=>({items:rows,page:{next_cursor:null,has_more:false}});svc.downloadSource=async(_p,_f,_id,signal)=>{events.requests.push(signal);return new Blob(['opaque']);};
 URL.createObjectURL=()=>{const u=`blob:review-${events.urls.length}`;events.urls.push(u);return u;};URL.revokeObjectURL=u=>{events.revoked.push(u);if(events.revokeError)throw Error('cleanup-secondary');};window.HTMLAnchorElement.prototype.click=function(){events.clicks.push(this.download);if(events.clickError)throw Error('click-primary');};
 const el=document.createElement('div');document.body.replaceChildren(el);const root=createRoot(el);const render=async(name='review')=>{await act(async()=>root.render(<MemoryRouter initialEntries={[base]}><Routes><Route path="/p/:project/f/:fn" element={<Page name={name}/>}/></Routes></MemoryRouter>));await flush();};await render();
 return {el,events,render,buttons:()=>[...el.querySelectorAll('button')].filter(x=>x.textContent==='Download source'),go:async(to:string)=>{await act(async()=>nav(to));await flush();},close:async()=>{await act(async()=>root.unmount());Object.assign(svc,{sources:orig.sources,downloadSource:orig.download});URL.createObjectURL=orig.create;URL.revokeObjectURL=orig.revoke;window.HTMLAnchorElement.prototype.click=orig.click;}};
}
test('review: invalid latest selection retires a pending valid read; old success cannot erase its ancestry error',async()=>{
 const h=await harness([row(),row(b,'99999999-9999-4999-8999-999999999999')]),pending=defer<Blob>();svc.downloadSource=async(_p,_f,_id,signal)=>{h.events.requests.push(signal);return pending.promise;};try{await click(h.buttons()[0]);await click(h.buttons()[1]);assert.equal(h.events.requests.length,1);assert.equal(h.events.requests[0].aborted,true);assert.match(h.el.querySelector('[role="alert"]')!.textContent!,/selected source is unavailable/);await act(async()=>pending.resolve(new Blob(['old'])));await flush();assert.equal(h.events.urls.length,0);assert.match(h.el.querySelector('[role="alert"]')!.textContent!,/selected source is unavailable/);}finally{await h.close();}
});
test('review: same-path search/hash visit retires a request and subsequent success remains current',async()=>{
 const h=await harness(),old=defer<Blob>();let count=0;svc.downloadSource=async(_p,_f,_id,signal)=>{h.events.requests.push(signal);return ++count===1?old.promise:new Blob(['current']);};try{await click(h.buttons()[0]);await h.go(base+'?view=second#source');assert.equal(h.events.requests[0].aborted,true);await click(h.buttons()[1]);await act(async()=>old.reject(new ApiError('old','OLD',503,'stale-review-id')));await flush();assert.deepEqual(h.events.clicks,[`review-${b}.zip`]);assert.deepEqual(h.events.revoked,h.events.urls);assert.equal(h.el.querySelector('[role="alert"]'),null);}finally{await h.close();}
});
test('review: unrelated same-visit rename does not retire the active download',async()=>{
 const h=await harness(),pending=defer<Blob>();svc.downloadSource=async(_p,_f,_id,signal)=>{h.events.requests.push(signal);return pending.promise;};try{await click(h.buttons()[0]);await h.render('renamed');assert.equal(h.events.requests[0].aborted,false);await act(async()=>pending.resolve(new Blob(['opaque'])));await flush();assert.equal(h.events.clicks.length,1);assert.deepEqual(h.events.revoked,h.events.urls);assert.equal(h.el.querySelector('[role="alert"]'),null);}finally{await h.close();}
});
test('review: click failure wins over cleanup failure and URL is still revoked once',async()=>{
 const h=await harness();h.events.clickError=true;h.events.revokeError=true;try{await click(h.buttons()[0]);assert.deepEqual(h.events.revoked,h.events.urls);assert.equal(h.events.revoked.length,1);assert.match(h.el.querySelector('[role="alert"]')!.textContent!,/click-primary/);assert.ok(!h.el.textContent?.includes('cleanup-secondary'));assert.equal(h.el.querySelector('[role="alert"] code'),null);assert.ok(!h.el.textContent?.includes('may have been accepted'));}finally{await h.close();}
});
test('review: oversized Blob metadata is rejected without reading content or allocating a URL',async()=>{
 class LargeOpaque extends Blob{get size(){return 10*1024*1024+1;}async text():Promise<string>{throw Error('forbidden text');}async arrayBuffer():Promise<ArrayBuffer>{throw Error('forbidden bytes');}stream():ReadableStream<Uint8Array>{throw Error('forbidden stream');}}
 const h=await harness();svc.downloadSource=async()=>new LargeOpaque();try{await click(h.buttons()[0]);assert.equal(h.events.urls.length,0);assert.match(h.el.querySelector('[role="alert"]')!.textContent!,/download is unavailable/);assert.ok(!h.el.textContent?.includes('forbidden'));}finally{await h.close();}
});
test('review: unknown download failure neither reads accessors nor invents correlation or mutation intent',async()=>{
 const h=await harness();const unknown=Object.create(null);for(const key of ['message','requestId','request_id','headers','response','details','toJSON','toString'])Object.defineProperty(unknown,key,{get(){throw Error('forbidden accessor '+key);}});svc.downloadSource=async()=>{throw unknown;};const original=crypto.randomUUID;let calls=0;crypto.randomUUID=()=>{calls++;throw Error('read minted mutation key');};try{await click(h.buttons()[0]);assert.match(h.el.querySelector('[role="alert"]')!.textContent!,/Could not download source/);assert.equal(h.el.querySelector('[role="alert"] code'),null);assert.equal(calls,0);assert.equal(h.events.urls.length,0);}finally{crypto.randomUUID=original;await h.close();}
});
