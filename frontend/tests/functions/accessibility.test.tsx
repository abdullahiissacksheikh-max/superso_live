// Accessibility sanity check for every Functions screen with mocked services.
// axe-core is loaded from UI_TOOLS (not a project dependency). jsdom cannot
// compute layout or colour, so contrast, zoom and visual focus stay manual.
import assert from 'node:assert/strict';
import {test} from 'node:test';
import {createRequire} from 'node:module';
import {resolve} from 'node:path';
import {act} from 'react';
import {createRoot} from 'react-dom/client';
import {MemoryRouter,Outlet,Route,Routes} from 'react-router-dom';
import {functionsService,functionsWorkspaceService as svc,type FunctionDefinition} from '../../src/services/functions.service';
import FunctionsOverview from '../../src/pages/projects/functions/FunctionsOverview';
import FunctionDetails from '../../src/pages/projects/functions/FunctionDetails';
import FunctionsProjectSettings from '../../src/pages/projects/functions/FunctionsProjectSettings';
import {FunctionsProjectPanel} from '../../src/pages/projects/functions/FunctionsWorkspace';

const tools=process.env.UI_TOOLS;assert.ok(tools,'UI_TOOLS must contain axe-core');
const axe=createRequire(resolve(tools,'noop.js'))('axe-core');
const id=(n:number)=>`${n.toString(16).padStart(8,'0')}-abcd-4000-8000-abcdef${String(n).padStart(6,'0')}`;
const p=id(1),f=id(2),at='2026-12-12T00:00:00Z';
const fn:FunctionDefinition={id:f,project_id:p,environment:'development',name:'hello',description:'fixture',runtime_id:'node-22-linux-amd64',enabled:true,state:'enabled',generation:2,active_deployment_id:null,created_at:at,updated_at:at};
const page=<T,>(items:T[]=[])=>({items,page:{next_cursor:null,has_more:false}});
const base={project_id:p,environment:'development' as const,created_at:at,function_id:f};

function stub(){
 const original={...svc},originalList={...functionsService};
 for(const key of Object.keys(svc) as (keyof typeof svc)[])(svc as any)[key]=async()=>page();
 Object.assign(svc,{
  builds:async()=>page([{...base,id:id(10),source_id:id(9),state:'failed',cancel_requested:false}]),
  deployments:async()=>page([{...base,id:id(20),version_id:id(3),configuration_id:id(4),state:'preparing',cancel_requested:false},{...base,id:id(21),version_id:id(3),configuration_id:id(4),state:'ready',cancel_requested:false}]),
  executions:async()=>page([{...base,id:id(30),deployment_id:id(21),state:'succeeded',attempt_count:1,deadline_at:at,cancel_requested:false}]),
  execution:async()=>({...base,id:id(30),deployment_id:id(21),state:'succeeded',attempt_count:1,deadline_at:at,cancel_requested:false}),
  result:async()=>({execution_id:id(30),expires_at:at,state:'succeeded',output:{ok:true}}),
  executionLogs:async()=>({items:[{sequence:1,timestamp:at,source:'guest',severity:'info',message:'hello'}],next_cursor:null,complete:true,truncated:false}),
  quotas:async()=>({max_concurrency:2,max_queue:10,max_storage_bytes:1024,revision:1,running:0,queued:0,storage_bytes:0}),
  retention:async()=>({unreferenced_days:7,successful_versions:3}),
  usage:async()=>({from:at,to:at,execution_count:0,cpu_ms:0,memory_mib_ms:0,storage_bytes:0,broker_calls:0}),
  metrics:async()=>({from:at,to:at,buckets:[]}),
  trigger:async()=>({...base,id:id(40),revision:1,name:'nightly',type:'schedule',enabled:true}),
  schedule:async()=>({...base,id:id(41),trigger_id:id(40),cron:'0 0 * * *',timezone:'UTC',overlap:'skip',misfire:'coalesce_latest',next_due_at:at,revision:1}),
 });
 Object.assign(functionsService,{get:async()=>fn,list:async()=>page([fn]),runtimes:async()=>page([{id:'node-22-linux-amd64',language:'javascript',toolchain_version:'22',image_digest:'sha256:'+'a'.repeat(64),adapter_digest:'sha256:'+'b'.repeat(64),os:'linux',arch:'amd64',protocol:'superso.functions/1',status:'qualified',capabilities:['http'],family:'node'}])});
 return()=>{Object.assign(svc,original);Object.assign(functionsService,originalList);};
}
function Layout(){return <main><Outlet context={{project:{id:p,name:'Fixture',environment:'development'}}}/></main>;}
async function flush(){for(let i=0;i<8;i++)await act(async()=>{await Promise.resolve();});}
const root=`/dashboard/projects/${p}/functions`;
const screens=['', '/new', '/settings', '/audit', '/secrets', '/metrics',
 ...['','source','builds','versions','deployments','run','executions',`executions/${id(30)}`,`executions/${id(30)}/logs`,'triggers',`triggers/${id(40)}/schedule`,'configuration','configuration/permissions','configuration/secrets','metrics','limits','audit','settings'].map(s=>`/${f}${s?'/'+s:''}`)];
// Document-level rules do not apply to an isolated fragment; contrast needs layout.
const disabled=['color-contrast','region','page-has-heading-one','landmark-one-main','html-has-lang','document-title','landmark-unique'];

for(const screen of screens)test(`axe: no violations on functions${screen||' overview'}`,async()=>{
 const restore=stub();const el=document.createElement('div');document.body.replaceChildren(el);const r=createRoot(el);
 try{
  await act(async()=>r.render(<MemoryRouter initialEntries={[root+screen]}><Routes><Route path="/dashboard/projects/:id" element={<Layout/>}>
   <Route path="functions" element={<FunctionsOverview/>}/><Route path="functions/new" element={<FunctionsOverview createInitially/>}/><Route path="functions/settings" element={<FunctionsProjectSettings/>}/>
   <Route path="functions/audit" element={<FunctionsProjectPanel panel="audit"/>}/><Route path="functions/secrets" element={<FunctionsProjectPanel panel="secrets"/>}/><Route path="functions/metrics" element={<FunctionsProjectPanel panel="metrics"/>}/>
   <Route path="functions/:functionId/*" element={<FunctionDetails/>}/></Route></Routes></MemoryRouter>));
  await flush();
  assert.ok(!el.querySelector('[role="alert"]'),`unexpected error state: ${el.querySelector('[role="alert"]')?.textContent}`);
  assert.ok(el.querySelector('h1,h2'),'screen renders a heading');
  const result=await axe.run(el,{rules:Object.fromEntries(disabled.map(rule=>[rule,{enabled:false}]))});
  const report=result.violations.map((v:any)=>`${v.id} (${v.impact}): ${v.nodes.slice(0,3).map((n:any)=>n.html.slice(0,140)).join(' | ')}`);
  assert.deepEqual(report,[]);
  // Every native form control has an accessible name (label or aria-label).
  for(const c of el.querySelectorAll('input,select,textarea'))assert.ok(c.closest('label')||c.getAttribute('aria-label')||(c.id&&el.querySelector(`label[for="${c.id}"]`)),`unlabelled ${c.outerHTML.slice(0,120)}`);
 }finally{await act(async()=>r.unmount());restore();}
});
