import assert from 'node:assert/strict';
import {test} from 'node:test';
import {act, useLayoutEffect} from 'react';
import {createRoot} from 'react-dom/client';
import {MemoryRouter,Routes,Route,useNavigate} from 'react-router-dom';
import Page from '../../src/pages/management/ManagementApproval';
import {fixture,ApiError} from './mockApi';
import {confirmationNames,isAuthorization,isPlan,planConfirmation, type PlanView} from '../../src/pages/management/approvalModel';
const project='11111111-1111-4111-8111-111111111111', id='22222222-2222-4222-8222-222222222222';
const expiry=()=>new Date(Date.now()+60_000).toISOString();
const plan=():PlanView=>({id,project_id:project,actor_id:'owner',grant_id:'grant',digest:'server-digest',base_revision:'7',expires_at:expiry(),status:'prepared',commands:[{id:'change',method:'DELETE',route:'/collections/notes',spec:{},required_scopes:['collections.delete'],risk:'destructive'}],impact:{confirmation_names:['notes'],before:{live:'allow'},after:{live:'deny'}}});
let routeTo: (path:string)=>void;
function NavigationControl(){const navigate=useNavigate();useLayoutEffect(()=>{routeTo=navigate;},[navigate]);return null;}
async function mount(kind:'authorization'|'plan',value:unknown,link?:string){fixture.value=value;fixture.error=null;fixture.deferred=null;fixture.posts=[];fixture.gets=[];fixture.logouts=0;const el=document.createElement('div');document.body.append(el);const root=createRoot(el);await act(async()=>root.render(<MemoryRouter initialEntries={[link??`/?project_id=${project}&${kind==='authorization'?'authorization_id':'plan_id'}=${id}`]}><NavigationControl/><Routes><Route path="/" element={<Page kind={kind}/>} /><Route path="/login" element={<p>Existing sign-in</p>}/></Routes></MemoryRouter>));return {el,close:async()=>{await act(async()=>root.unmount());el.remove();}};}
function button(el:Element,name:string){const b=[...el.querySelectorAll('button')].find(e=>e.textContent===name);assert.ok(b);return b;}
async function input(el:HTMLInputElement,value:string){await act(async()=>{Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value')!.set!.call(el,value);el.dispatchEvent(new Event('input',{bubbles:true}));});}
async function acknowledge(el:Element){await act(async()=>{(el.querySelector('input[type=checkbox]') as HTMLInputElement).click();});}
test('device mount only inspects; code and explicit acknowledgement required, approve/deny exact project-bound wire',async()=>{for(const decision of ['approve','deny']){const m=await mount('authorization',{authorization_id:id,project_id:project,client_label:'Trusted tool',requested_scopes:['rules.read','rules.write'],state:'pending',expires_at:expiry()});try{assert.equal(fixture.posts.length,0);assert.match(m.el.textContent!,/rules.write/);const b=button(m.el,decision==='approve'?'Approve authorization':'Deny authorization');assert.equal(b.disabled,true);await input(m.el.querySelector('input:not([type=checkbox])')!,'USER-CODE');assert.equal(b.disabled,true);await acknowledge(m.el);await act(async()=>b.click());assert.deepEqual(fixture.posts,[{url:`/projects/${project}/management/authorizations/${id}/confirm`,body:{user_code:'USER-CODE',scopes:['rules.read','rules.write'],ttl_seconds:900,decision}}]);assert.equal(m.el.querySelector('input')?.value,'');}finally{await m.close();}}});
test('plan approval needs exact names and uses server digest/revision; no apply',async()=>{const m=await mount('plan',plan());try{const b=button(m.el,'Approve plan');assert.equal(fixture.posts.length,0);assert.match(m.el.textContent!,/server-digest/);assert.match(m.el.textContent!,/before/);await acknowledge(m.el);await input(m.el.querySelector('input:not([type=checkbox])')!,'wrong');assert.equal(b.disabled,true);await input(m.el.querySelector('input:not([type=checkbox])')!,'notes');await act(async()=>b.click());assert.deepEqual(fixture.posts,[{url:`/projects/${project}/management/plans/${id}/confirm`,body:{digest:'server-digest',expected_revision:'7',decision:'approve',confirmation_names:['notes']}}]);assert.match(m.el.textContent!,/no changes were applied/);}finally{await m.close();}});
test('expired and cross-project response fail closed; malformed link never requests',async()=>{for(const value of [{...plan(),expires_at:'2000-01-01T00:00:00Z'},{...plan(),project_id:id}]){const m=await mount('plan',value);try{const approve=[...m.el.querySelectorAll('button')].find(b=>b.textContent==='Approve plan');assert.ok(!approve || approve.disabled);assert.equal(fixture.posts.length,0);}finally{await m.close();}}const m=await mount('plan',plan(),'/?project_id=bad&plan_id=bad');try{assert.equal(fixture.gets.length,0);assert.match(m.el.textContent!,/invalid/);}finally{await m.close();}});
test('recent reauth failure uses existing sign-in and does not collect password',async()=>{const m=await mount('plan',{...plan(),impact:{}});try{await acknowledge(m.el);fixture.error=new ApiError('reauth','REAUTHENTICATION_REQUIRED');await act(async()=>button(m.el,'Approve plan').click());assert.equal(m.el.querySelector('input[type=password]'),null);await act(async()=>button(m.el,'Sign in again').click());assert.equal(fixture.logouts,1);assert.match(m.el.textContent!,/Existing sign-in/);}finally{await m.close();}});
test('model rejects malformed named confirmations and expired acknowledgement',()=>{assert.equal(confirmationNames({...plan(),impact:{confirmation_names:[1]}}),null);assert.equal(planConfirmation({...plan(),expires_at:'bad'},['notes'],true),false);});

test('malformed server DTOs fail closed',()=>{assert.equal(isAuthorization({requested_scopes:'rules.write'}),false);assert.equal(isPlan({...plan(),commands:[{}]}),false);assert.equal(isPlan(plan()),true);});

for(const outcome of ['success','failure'] as const) test(`old ${outcome} after route change cannot affect new request or write automatically`,async()=>{
 const first={...plan(),impact:{}};
 const m=await mount('plan',first);
 try {
  let release!:()=>void;
  fixture.deferred=new Promise<void>(resolve=>{release=resolve;});
  await acknowledge(m.el);
  await act(async()=>button(m.el,'Approve plan').click());
  assert.equal(fixture.posts.length,1);
  const secondProject='33333333-3333-4333-8333-333333333333',secondID='44444444-4444-4444-8444-444444444444';
  fixture.value={...plan(),id:secondID,project_id:secondProject,digest:'second-digest',impact:{}};
  await act(async()=>routeTo(`/?project_id=${secondProject}&plan_id=${secondID}`));
  assert.match(m.el.textContent!,/second-digest/);
  if(outcome==='failure') fixture.error=new ApiError('old failure','REAUTHENTICATION_REQUIRED');
  await act(async()=>release());
  assert.equal(fixture.posts.length,1,'navigation/old completion never submits new request');
  assert.doesNotMatch(m.el.textContent!,/Plan approval recorded|decision could not|Sign in again to confirm/);
  assert.equal(m.el.querySelector('input[type=checkbox]')?.checked,false,'new approval stays unacknowledged');
  assert.equal(button(m.el,'Approve plan').disabled,true);
  fixture.deferred=null;fixture.error=null;
  await acknowledge(m.el);
  assert.equal(button(m.el,'Approve plan').disabled,false,'old finally does not leave new page busy');
 }finally{await m.close();}
});
test('only Core prepared plan status permits confirmation',async()=>{
 for(const status of ['expired','cancelled','approved','unknown']){
  assert.equal(planConfirmation({...plan(),status},['notes'],true),false);
  const m=await mount('plan',{...plan(),status,impact:{}});
  try{await acknowledge(m.el);assert.equal(button(m.el,'Approve plan').disabled,true);assert.equal(fixture.posts.length,0);}finally{await m.close();}
 }
});
