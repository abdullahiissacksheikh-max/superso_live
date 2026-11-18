import assert from 'node:assert/strict';
import { test, afterEach } from 'node:test';
import { act, useState, StrictMode, type ReactNode } from 'react';
import { createRoot } from 'react-dom/client';
import { MemoryRouter, Routes, Route, useLocation } from 'react-router-dom';
import { AdminOverview, DeveloperList, DeveloperCreate, DeveloperDetail } from '../../../src/pages/admin/AdminArea';
import { developerAccessService as service } from '../../../src/services/developer-access.service';
import { authService } from '../../../src/services/auth.service';
import { AuthProvider, useAuth } from '../../../src/store/authStore';
import SuperAdminRoute from '../../../src/routes/SuperAdminRoute';
import ProtectedRoute from '../../../src/routes/ProtectedRoute';
import Login from '../../../src/pages/auth/Login';
import Register from '../../../src/pages/auth/Register';
import { tokenStore } from '../../../src/utils/token';
import type { Admin } from '../../../src/types/admin.types';

const developer: Admin = {id:'test-developer',full_name:'Disposable Developer',username:'disposable',email:'test@example.invalid',phone:'+12345678901',country:'',role:'developer',status:'active',avatar_url:null,email_verified:false,last_login_at:null,created_at:'2026-11-04T08:00:00Z'};
const originals = { ...service }; const originalMe = authService.session; const originalLogin = authService.login;
afterEach(() => { Object.assign(service, originals); authService.session = originalMe; authService.login = originalLogin; tokenStore.clear(); });
async function mount(ui: ReactNode, path='/') {
  const element = document.createElement('div'); document.body.appendChild(element); const root = createRoot(element);
  await act(async()=>{root.render(<MemoryRouter initialEntries={[path]}>{ui}</MemoryRouter>);});
  return {element, async close(){await act(async()=>root.unmount());element.remove();}};
}
async function flush(ms=0) { await act(async()=>{await new Promise(r=>setTimeout(r,ms));}); }
function button(el: HTMLElement, name: string) {const b=Array.from(el.querySelectorAll('button')).find(b=>b.textContent===name);assert.ok(b,`button ${name}`);return b;}
async function fill(el:HTMLElement,name:string,value:string) {const input=el.querySelector<HTMLInputElement>(`input[name="${name}"]`);assert.ok(input);await act(async()=>{Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value')!.set!.call(input,value);input.dispatchEvent(new Event('input',{bubbles:true}));});}
async function submit(el:HTMLElement){await act(async()=>{el.querySelector('form')!.dispatchEvent(new Event('submit',{bubbles:true,cancelable:true}));});}
function Location(){return <p data-location>{useLocation().pathname}</p>;}

test('Login has no public signup link and displays accurate API error',async()=>{authService.login=async()=>{throw new Error('Account disabled.');};authService.session=async()=>{return null;};const view=await mount(<AuthProvider><Login /></AuthProvider>);try{assert.equal(view.element.querySelector('a[href="/register"]'),null);await fill(view.element,'email','test@example.invalid');await fill(view.element,'password','placeholder');await submit(view.element);assert.match(view.element.querySelector('[role="alert"]')!.textContent!,/Account disabled/);}finally{await view.close();}});

test('Direct public Register redirects to login without registration form',async()=>{const view=await mount(<Routes><Route path="/register" element={<Register/>}/><Route path="/login" element={<Location/>}/></Routes>,'/register');try{assert.equal(view.element.querySelector('[data-location]')?.textContent,'/login');assert.equal(view.element.querySelector('form'),null);}finally{await view.close();}});

for(const role of ['unauthenticated','developer','admin','super_admin'] as const){test(`Admin page guard: ${role}`,async()=>{authService.session=async()=>{if(role==='unauthenticated')return null;return {...developer,role};};const view=await mount(<AuthProvider><Routes><Route element={<SuperAdminRoute/>}><Route path="/admin" element={<p>Protected Admin</p>}/></Route><Route path="/dashboard" element={<Location/>}/><Route path="/login" element={<Location/>}/></Routes></AuthProvider>,'/admin');try{await flush();assert.equal(view.element.textContent,role==='super_admin'?'Protected Admin':role==='unauthenticated'?'/login':'/dashboard');}finally{await view.close();}});}

test('Temporary-password session is routed to required password change',async()=>{authService.session=async()=>({...developer,must_change_password:true});const view=await mount(<AuthProvider><Routes><Route element={<ProtectedRoute/>}><Route path="/dashboard" element={<p>Forbidden dashboard</p>}/><Route path="/dashboard/change-password" element={<Location/>}/></Route></Routes></AuthProvider>,'/dashboard');try{await flush();assert.equal(view.element.textContent,'/dashboard/change-password');}finally{await view.close();}});

test('Metrics render real response counts; loading and failed responses remain honest',async()=>{service.stats=async()=>({total:93,enabled:71,disabled:22,recently_created:4});const view=await mount(<AdminOverview/>);try{await flush();assert.deepEqual(Array.from(view.element.querySelectorAll('strong')).map(v=>v.textContent),['93','71','22','4']);}finally{await view.close();}service.stats=async()=>{throw new Error('Stats unavailable');};const failed=await mount(<AdminOverview/>);try{assert.match(failed.element.querySelector('[role="alert"]')!.textContent!,/Stats unavailable/);assert.equal(failed.element.querySelector('strong'),null);}finally{await failed.close();}});

test('List search and pagination use server state and safe profile fields',async()=>{let request:any;service.list=async(params)=>{request=params;return{developers:[developer],total:21,page:params.page,page_size:20};};const view=await mount(<DeveloperList/>);try{await flush(250);assert.match(view.element.textContent!,/Disposable Developer/);assert.equal(request.page,1);await act(async()=>button(view.element,'Next').click());await flush(250);assert.equal(request.page,2);assert.equal(view.element.querySelector('input[type="password"]'),null);}finally{await view.close();}});

test('Create rejects mismatched password and submits only expected fields',async()=>{let payload:any;service.create=async p=>{payload=p;return developer;};const view=await mount(<Routes><Route path="/" element={<DeveloperCreate/>}/><Route path="/admin/developers/:id" element={<Location/>}/></Routes>);try{for(const[name,value]of Object.entries({full_name:developer.full_name,username:developer.username,email:developer.email,phone:developer.phone,password:'FAKE-password-123',confirm_password:'different'}))await fill(view.element,name,value);await submit(view.element);assert.equal(payload,undefined);assert.match(view.element.textContent!,/confirmation must match/);await fill(view.element,'confirm_password','FAKE-password-123');await submit(view.element);assert.deepEqual(Object.keys(payload).sort(),['confirm_password','email','full_name','password','phone','username']);assert.equal(view.element.textContent,`/admin/developers/${developer.id}`);}finally{await view.close();}});

test('Disable requires explicit confirmation and refreshes actual state',async()=>{let enabled=true;let calls=0;service.get=async()=>({...developer,status:enabled?'active':'inactive'});service.audit=async()=>[];service.status=async(_id,value)=>{calls++;enabled=value;return {...developer,status:'inactive'};};const view=await mount(<Routes><Route path="/admin/developers/:developerId" element={<DeveloperDetail/>}/></Routes>,`/admin/developers/${developer.id}`);try{await flush();await act(async()=>button(view.element,'Disable developer').click());assert.equal(calls,0);assert.ok(view.element.querySelector('[role="dialog"]'));await act(async()=>button(view.element,'Confirm').click());await flush();assert.equal(calls,1);assert.ok(button(view.element,'Enable developer'));assert.equal(view.element.querySelector('[role="dialog"]'),null);}finally{await view.close();}});

test('Reset submits temporary replacement only and clears inputs after success',async()=>{let reset:any;service.get=async()=>developer;service.audit=async()=>[];service.resetPassword=async(id,payload)=>{reset={id,payload};return{message:'done'};};const view=await mount(<Routes><Route path="/admin/developers/:developerId" element={<DeveloperDetail/>}/></Routes>,`/admin/developers/${developer.id}`);try{await flush();await act(async()=>button(view.element,'Initiate password reset').click());await fill(view.element,'temporary_password','FAKE-temporary-123');await fill(view.element,'confirm_temporary_password','FAKE-temporary-123');await act(async()=>{button(view.element,'Reset password and revoke sessions').closest('form')!.dispatchEvent(new Event('submit',{bubbles:true,cancelable:true}));});await flush();assert.equal(reset.id,developer.id);assert.deepEqual(Object.keys(reset.payload).sort(),['confirm_password','password']);assert.equal(view.element.querySelector('[name="temporary_password"]'),null);assert.ok(!view.element.textContent?.includes('FAKE-temporary-123'));assert.match(view.element.textContent!,/Password reset complete/);}finally{await view.close();}});

test('JWT remains memory-only',async()=>{tokenStore.set('FAKE-in-memory-token');assert.equal(window.localStorage.getItem('superso_token'),null);assert.equal(window.sessionStorage.getItem('superso_token'),null);assert.equal(tokenStore.get(),'FAKE-in-memory-token');tokenStore.clear();assert.equal(tokenStore.get(),null);});

function LogoutProbe(){const {logout,isAuthenticated}=useAuth();const [error,setError]=useState('');return <><p>{isAuthenticated?'authenticated':'anonymous'}</p><button onClick={()=>void logout().catch(e=>setError(e.message))}>logout</button><p role="alert">{error}</p></>;}
test('Failed cookie logout reports failure and preserves authenticated state',async()=>{const originalLogout=authService.logout;authService.session=async()=>developer;authService.logout=async()=>{throw new Error('Logout unavailable');};const view=await mount(<AuthProvider><LogoutProbe/></AuthProvider>);try{await flush();await act(async()=>button(view.element,'logout').click());assert.match(view.element.textContent!,/authenticated/);assert.match(view.element.querySelector('[role="alert"]')!.textContent!,/Logout unavailable/);}finally{authService.logout=originalLogout;await view.close();}});

function AuthProbe(){const auth=useAuth();return <><span>{auth.isLoading?'loading':auth.isAuthenticated?'authenticated':'anonymous'}</span><button onClick={()=>auth.login('FAKE-fixture',developer)}>fixture login</button></>;}
test('guest restoration is one nullable discovery, never protected me, including StrictMode',async()=>{
 const me=authService.me;let probes=0,protectedCalls=0;authService.me=async()=>{protectedCalls++;throw Error('unexpected');};authService.session=async()=>{probes++;return null;};
 const v=await mount(<StrictMode><AuthProvider><AuthProbe/></AuthProvider></StrictMode>);
 try{await flush();assert.equal(probes,1);assert.equal(protectedCalls,0);assert.match(v.element.textContent!,/anonymous/);}finally{authService.me=me;await v.close();}
});
test('late anonymous discovery cannot overwrite a completed login',async()=>{
 let resolve!: (value:Admin|null)=>void;authService.session=()=>new Promise(r=>{resolve=r;});const v=await mount(<AuthProvider><AuthProbe/></AuthProvider>);
 try{await act(async()=>button(v.element,'fixture login').click());await act(async()=>resolve(null));assert.match(v.element.textContent!,/authenticated/);}finally{await v.close();}
});

test('password visibility preserves value, never submits on toggle, and submits through the existing login',async()=>{
 authService.session=async()=>null;let submissions=0;
 authService.login=async payload=>{submissions++;assert.ok(payload.password==='FAKE-password-for-toggle');return {token:'FAKE-fixture',admin:developer};};
 const v=await mount(<AuthProvider><Routes><Route path="/login" element={<Login/>}/><Route path="/dashboard" element={<Location/>}/></Routes></AuthProvider>,'/login');
 try{await fill(v.element,'email','fixture@example.test');await fill(v.element,'password','FAKE-password-for-toggle');
  const password=v.element.querySelector<HTMLInputElement>('[name="password"]')!;assert.equal(password.type,'password');
  await act(async()=>{(v.element.querySelector('[aria-label="Show password"]') as HTMLButtonElement).click();});
  assert.equal(password.type,'text');assert.ok(password.value==='FAKE-password-for-toggle');assert.equal(submissions,0);
  await act(async()=>{(v.element.querySelector('[aria-label="Hide password"]') as HTMLButtonElement).click();});
  assert.equal(password.type,'password');assert.ok(password.value==='FAKE-password-for-toggle');await submit(v.element);assert.equal(submissions,1);assert.match(v.element.textContent!,/dashboard/);
 }finally{await v.close();}
});
