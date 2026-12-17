// Mocked DOM checks only: no HTTP adapter, browser, provider or installed package.
import assert from 'node:assert/strict';
import { test } from 'node:test';
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { MemoryRouter } from 'react-router-dom';
import { ApiError } from '../../src/services/api';
import { ActionStatus, ResourceState, useAction, useResource } from '../../src/components/functions/shared';
async function flush(){for(let i=0;i<4;i++)await act(async()=>{await Promise.resolve();});}
async function mount(element:React.ReactNode){const el=document.createElement('div');document.body.replaceChildren(el);const root=createRoot(el);const render=async(value:React.ReactNode)=>{await act(async()=>root.render(<MemoryRouter>{value}</MemoryRouter>));await flush();};await render(element);return{el,render,close:()=>act(()=>root.unmount())};}
const deferred=<T,>()=>{let resolve!:(value:T)=>void, reject!:(error:unknown)=>void;const promise=new Promise<T>((a,b)=>{resolve=a;reject=b;});return{promise,resolve,reject};};
function Resource({scope='A',refresh=0,load,retry}:{scope?:string;refresh?:number;load:(signal:AbortSignal)=>Promise<string>;retry?:()=>void}){const state=useResource(scope,load,refresh);return <ResourceState state={state} retry={retry}><p>{state.data}</p></ResourceState>;}
let action:ReturnType<typeof useAction>;
function Action({scope='A'}:{scope?:string}){action=useAction(scope);return <ActionStatus action={action}/>;}

test('resource API error displays escaped exact ID inside existing alert and keeps retry',async()=>{
 const id='  <img src=x>😀  ';let retries=0;const h=await mount(<Resource load={async()=>{throw new ApiError('Unavailable','CURRENT_ERROR',503,id);}} retry={()=>retries++}/>);
 try{const alert=h.el.querySelector('[role="alert"]')!;assert.ok(alert.textContent?.includes('CURRENT_ERROR: Unavailable'));assert.equal(alert.querySelector('code')?.textContent,id);assert.equal(alert.querySelector('img'),null);assert.equal(alert.querySelector('code')?.parentElement?.style.overflowWrap,'anywhere');assert.equal(alert.querySelector('code')?.parentElement?.style.whiteSpace,'pre-wrap');await act(()=>h.el.querySelector('button')!.click());assert.equal(retries,1);}finally{await h.close();}
});
test('only ApiError metadata displays; absent invalid and lookalike errors omit ID',async()=>{
 for(const error of [new ApiError('missing'),new ApiError('invalid',undefined,undefined,'\u202eunsafe'),Object.assign(new Error('ordinary'),{requestId:'not-authorized'}),'unknown']){const h=await mount(<Resource load={async()=>{throw error;}}/>);try{assert.ok(h.el.querySelector('[role="alert"]'));assert.equal(h.el.querySelector('code'),null);assert.ok(!h.el.textContent?.includes('Request ID:'));}finally{await h.close();}}
});
test('resource refresh clears ID while loading and successful data replaces error',async()=>{
 const pending=deferred<string>();const h=await mount(<Resource load={async()=>{throw new ApiError('failed',undefined,500,'old-id');}}/>);
 try{assert.equal(h.el.querySelector('code')?.textContent,'old-id');await h.render(<Resource refresh={1} load={()=>pending.promise}/>);assert.equal(h.el.querySelector('code'),null);assert.ok(h.el.textContent?.includes('Loading'));await act(async()=>pending.resolve('Current data'));await flush();assert.equal(h.el.querySelector('[role="alert"]'),null);assert.ok(h.el.textContent?.includes('Current data'));}finally{await h.close();}
});
test('resource scope change hides ID immediately and ignores late prior-scope error',async()=>{
 const old=deferred<string>(),current=deferred<string>();const h=await mount(<Resource load={()=>old.promise}/>);
 try{await h.render(<Resource scope="B" load={()=>current.promise}/>);await act(async()=>old.reject(new ApiError('late A',undefined,500,'A-id')));await flush();assert.equal(h.el.querySelector('code'),null);await act(async()=>current.reject(new ApiError('current B',undefined,500,'B-id')));await flush();assert.equal(h.el.querySelector('code')?.textContent,'B-id');}finally{await h.close();}
});
test('session error keeps existing sign-in navigation with optional ID',async()=>{
 const h=await mount(<Resource load={async()=>{throw new ApiError('unauthorized','UNAUTHORIZED',401,'session-id');}}/>);try{assert.equal(h.el.querySelector('a')?.getAttribute('href'),'/login');assert.equal(h.el.querySelector('a')?.textContent,'Sign in');assert.equal(h.el.querySelector('code')?.textContent,'session-id');}finally{await h.close();}
});
test('action API metadata survives capture; manual string setter clears it and stays stable',async()=>{
 const h=await mount(<Action/>);try{const setter=action.setError;await act(async()=>{await action.run('intent',async()=>{throw new ApiError('failed','CODE',500,'action-id');},'done');});assert.equal(h.el.querySelector('code')?.textContent,'action-id');assert.equal(action.setError,setter);await act(()=>action.setError(action.error+' manual'));assert.ok(h.el.textContent?.includes('manual'));assert.equal(h.el.querySelector('code'),null);assert.equal(action.setError,setter);}finally{await h.close();}
});
test('new action clears ID while busy then success; scope change rejects late metadata and old setter',async()=>{
 const h=await mount(<Action/>);try{await act(async()=>{await action.run('failed',async()=>{throw new ApiError('failed',undefined,500,'old');},'done');});const next=deferred<string>();let running!:Promise<unknown>;await act(()=>{running=action.run('next',()=>next.promise,'Completed');});assert.equal(h.el.querySelector('code'),null);await act(async()=>{next.resolve('ok');await running;});assert.ok(h.el.textContent?.includes('Completed'));const late=deferred<string>();const setter=action.setError;await act(()=>{running=action.run('late',()=>late.promise,'ignored');});await h.render(<Action scope="B"/>);await act(async()=>{late.reject(new ApiError('old A',undefined,500,'A-id'));await running;});await act(()=>setter('old manual'));assert.equal(h.el.querySelector('[role="alert"]'),null);assert.equal(h.el.querySelector('code'),null);}finally{await h.close();}
});
