// run-layout.mjs replaces only AvatarDropdown to
// an inert component (no AuthProvider/session startup), supplies jsdom
// matchMedia, and defines import.meta.env.VITE_FUNCTIONS_ENABLED=false. This tests
// actual ProjectLayout with an in-memory projectService method, never HTTP.
import assert from 'node:assert/strict';
import { test } from 'node:test';
import { act, useLayoutEffect } from 'react';
import { createRoot } from 'react-dom/client';
import { MemoryRouter, Routes, Route, useNavigate, useLocation, useOutletContext } from 'react-router-dom';
import ProjectLayout from '../../src/pages/projects/ProjectLayout';
import { ThemeProvider } from '../../src/theme/ThemeContext';
import { projectService } from '../../src/services/project.service';
import type { Project } from '../../src/types/project.types';

const deferred=<T,>()=>{let resolve!:(value:T)=>void,reject!:(error:unknown)=>void;const promise=new Promise<T>((a,b)=>{resolve=a;reject=b;});return{promise,resolve,reject};};
async function flush(){for(let i=0;i<6;i++)await act(async()=>{await Promise.resolve();});}
const project=(id:string):Project=>({id,name:`PROJECT-${id}`,slug:`slug-${id}`,environment:'development',status:'active',color:'purple',logo_url:null} as Project);
function Child(){const {project}=useOutletContext<{project:Project}>();return <p data-project-child={project.id}>CHILD-{project.id}</p>;}
async function fixture(){
 const original=projectService.getById;
 const calls:Array<{id:string;pending:ReturnType<typeof deferred<Project>>}>=[];
 projectService.getById=(id:string)=>{const pending=deferred<Project>();calls.push({id,pending});return pending.promise;};
 const el=document.createElement('div');document.body.replaceChildren(el);const root=createRoot(el);
 let navigate!:ReturnType<typeof useNavigate>;
 const commits:Array<{path:string;text:string;child:string|null}>=[];
 function Witness(){navigate=useNavigate();const location=useLocation();useLayoutEffect(()=>{commits.push({path:location.pathname,text:el.textContent??'',child:el.querySelector('[data-project-child]')?.getAttribute('data-project-child')??null});});return null;}
 try {
  await act(()=>root.render(<ThemeProvider><MemoryRouter initialEntries={['/projects/A/overview']}><Witness/><Routes><Route path="/projects/:id" element={<ProjectLayout/>}><Route path="overview" element={<Child/>}/></Route></Routes></MemoryRouter></ThemeProvider>));await flush();
 }catch(error){projectService.getById=original;await act(()=>root.unmount());throw error;}
 return{el,calls,commits,go:async(id:string)=>{await act(()=>navigate(`/projects/${id}/overview`));await flush();},close:async()=>{try{await act(()=>root.unmount());}finally{projectService.getById=original;}}};
}

test('D40501 loaded project is hidden on the first new-route commit before effects',async()=>{
 const h=await fixture();try{
  await act(async()=>{h.calls[0].pending.resolve(project('A'));});await flush();assert.ok(h.el.textContent?.includes('PROJECT-A'));assert.equal(h.el.querySelector('[data-project-child]')?.getAttribute('data-project-child'),'A');
  await h.go('B');const first=h.commits.find(c=>c.path==='/projects/B/overview');assert.ok(first);assert.ok(!first.text.includes('PROJECT-A'));assert.equal(first.child,null);
  assert.deepEqual(h.calls.map(c=>c.id),['A','B']);assert.equal(h.el.querySelector('[data-project-child]'),null);
  await act(async()=>{h.calls[1].pending.resolve(project('B'));});await flush();assert.ok(h.el.textContent?.includes('PROJECT-B'));assert.ok(!h.el.textContent?.includes('PROJECT-A'));
 }finally{await h.close();}
});
test('D40501 prior error is absent immediately when a new route begins and cannot survive its success',async()=>{
 const h=await fixture();try{
  await act(async()=>{h.calls[0].pending.reject(new Error('OLD-A-ERROR'));});await flush();assert.ok(h.el.textContent?.includes('OLD-A-ERROR'));
  await h.go('B');const first=h.commits.find(c=>c.path==='/projects/B/overview');assert.ok(first);assert.ok(!first.text.includes('OLD-A-ERROR'));assert.equal(first.child,null);
  await act(async()=>{h.calls[1].pending.resolve(project('B'));});await flush();assert.ok(h.el.textContent?.includes('PROJECT-B'));assert.ok(!h.el.textContent?.includes('OLD-A-ERROR'));
 }finally{await h.close();}
});
test('D40501 late prior-route success cannot replace current data or finish its loading state',async()=>{
 const h=await fixture();try{
  await h.go('B');await act(async()=>{h.calls[0].pending.resolve(project('A'));});await flush();assert.ok(!h.el.textContent?.includes('PROJECT-A'));assert.equal(h.el.querySelector('[data-project-child]'),null);
  await act(async()=>{h.calls[1].pending.resolve(project('B'));});await flush();assert.equal(h.el.querySelector('[data-project-child]')?.getAttribute('data-project-child'),'B');
 }finally{await h.close();}
});
test('D40501 A-B-A revisits ignore both earlier visits including late errors',async()=>{
 const h=await fixture();try{
  await h.go('B');await h.go('A');assert.deepEqual(h.calls.map(c=>c.id),['A','B','A']);
  await act(async()=>{h.calls[0].pending.resolve(project('A'));});await act(async()=>{h.calls[1].pending.reject(new Error('STALE-B-ERROR'));});await flush();
  assert.equal(h.el.querySelector('[data-project-child]'),null);assert.ok(!h.el.textContent?.includes('PROJECT-A'));assert.ok(!h.el.textContent?.includes('STALE-B-ERROR'));
  await act(async()=>{h.calls[2].pending.resolve({...project('A'),name:'CURRENT-A-VISIT'});});await flush();assert.ok(h.el.textContent?.includes('CURRENT-A-VISIT'));assert.equal(h.el.querySelector('[data-project-child]')?.getAttribute('data-project-child'),'A');
 }finally{await h.close();}
});

test('a current response for another project does not reach the outlet', async () => {
 const h = await fixture();
 try {
  await act(async () => { h.calls[0].pending.resolve(project('B')); });
  await flush();
  assert.equal(h.el.querySelector('[data-project-child]'), null);
  assert.ok(h.el.textContent?.includes('The project response did not match the requested project.'));
  assert.ok(!h.el.textContent?.includes('PROJECT-B'));

  const canonicalId = 'd3773df4-c610-410a-a5cf-0ec32c6dfd31';
  await h.go(canonicalId.toUpperCase());
  await act(async () => { h.calls[1].pending.resolve(project(canonicalId)); });
  await flush();
  assert.equal(h.el.querySelector('[data-project-child]')?.getAttribute('data-project-child'), canonicalId);
 } finally { await h.close(); }
});
