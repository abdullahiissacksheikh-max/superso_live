// Actual in-memory Axios observation plus React helpers; no API, Ops or browser.
import assert from 'node:assert/strict';
import {test} from 'node:test';
import {act} from 'react';
import {createRoot} from 'react-dom/client';
import {MemoryRouter} from 'react-router-dom';
import {AxiosError} from 'axios';
import api,{requestIdForError} from '../../src/services/api';
import {captureProblem,ErrorState,ResourceState,ActionStatus,useResource,useAction} from '../../src/components/functions/shared';
const defer=<T,>()=>{let resolve!:(v:T)=>void,reject!:(v:unknown)=>void;const promise=new Promise<T>((a,b)=>{resolve=a;reject=b;});return{promise,resolve,reject};};
async function observed(id:string){let original!:AxiosError;try{await api.get('/inmemory',{adapter:async config=>{original=new AxiosError('Raw message','ERR_BAD_RESPONSE',config,undefined,{data:new Blob(['opaque']),status:503,statusText:'fixture',headers:{'X-Request-Id':id},config});throw original;}});}catch(e){assert.equal(e,original);}return original;}
async function flush(){for(let i=0;i<6;i++)await act(async()=>{await Promise.resolve();});}
async function mount(render:(scope:string)=>React.ReactNode){const el=document.createElement('div');document.body.replaceChildren(el);const root=createRoot(el);const show=async(scope='A')=>{await act(async()=>root.render(<MemoryRouter>{render(scope)}</MemoryRouter>));await flush();};await show();return{el,show,close:()=>act(()=>root.unmount())};}
async function click(el:Element,label:string){const x=[...el.querySelectorAll('button')].find(x=>x.textContent===label);assert.ok(x,label);await act(async()=>x.click());await flush();}
test('observed capture copies only raw message and transport diagnostic without reading raw response in UI',async()=>{
 const error=await observed('raw-display-id');assert.equal(requestIdForError(error),'raw-display-id');Object.defineProperty(error,'response',{get(){throw Error('UI read response');}});const state=captureProblem(error,'fallback');assert.deepEqual(state,{error:'Raw message',requestId:'raw-display-id'});const h=await mount(()=> <ErrorState {...state}/>);try{assert.equal(h.el.querySelector('code')?.textContent,'raw-display-id');assert.match(h.el.textContent!,/Raw message/);assert.ok(!h.el.textContent?.includes('opaque'));}finally{await h.close();}
});
test('resource observer uses current observed identity and rejects late old ID without header fallback',async()=>{
 const first=await observed('old-resource-id'),second=await observed('current-resource-id'),late=defer<string>();function View({scope}:{scope:string}){const state=useResource(scope,async()=>{if(scope==='A')return late.promise;throw second;});return <ResourceState state={state}><p>{state.data}</p></ResourceState>;}
 const h=await mount(scope=><View scope={scope}/>);try{await h.show('B');assert.equal(h.el.querySelector('code')?.textContent,'current-resource-id');await act(async()=>late.reject(first));await flush();assert.equal(h.el.querySelector('code')?.textContent,'current-resource-id');assert.ok(!h.el.textContent?.includes('old-resource-id'));}finally{await h.close();}
});
test('action raw error keeps same intent key on retry and clears correlated failure after success',async()=>{
 const error=await observed('action-observed-id'),keys:string[]=[];let calls=0,accepted=0;function View(){const action=useAction('scope',()=>accepted++);return <><button onClick={()=>void action.run('same-intent',async key=>{keys.push(key);if(++calls===1)throw error;return{accepted:true};},'Accepted receipt')}>Run</button><ActionStatus action={action}/></>;}
 const h=await mount(()=> <View/>);try{await click(h.el,'Run');assert.equal(h.el.querySelector('code')?.textContent,'action-observed-id');assert.match(h.el.textContent!,/may have been accepted/);await click(h.el,'Run');assert.equal(accepted,1);assert.equal(keys.length,2);assert.equal(keys[0],keys[1]);assert.equal(h.el.querySelector('[role="alert"]'),null);assert.match(h.el.textContent!,/Accepted receipt/);}finally{await h.close();}
});
test('action retired scope cannot publish late observed ID or invoke current success callback',async()=>{
 const old=await observed('retired-action-id'),now=await observed('current-action-id'),late=defer<string>();let successes=0;function View({scope}:{scope:string}){const action=useAction(scope,()=>successes++);return <><button onClick={()=>void action.run('intent',async()=>{if(scope==='A')return late.promise;throw now;},'accepted')}>Run</button><ActionStatus action={action}/></>;}
 const h=await mount(scope=><View scope={scope}/>);try{await click(h.el,'Run');await h.show('B');await click(h.el,'Run');assert.equal(h.el.querySelector('code')?.textContent,'current-action-id');await act(async()=>late.reject(old));await flush();assert.equal(h.el.querySelector('code')?.textContent,'current-action-id');assert.equal(successes,0);}finally{await h.close();}
});
