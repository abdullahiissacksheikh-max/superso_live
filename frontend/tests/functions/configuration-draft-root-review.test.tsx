// Independent current owner UI/adapter checks; no network or secret values.
import assert from 'node:assert/strict';
import {test} from 'node:test';
import {act} from 'react';
import {createRoot} from 'react-dom/client';
import {MemoryRouter} from 'react-router-dom';
import api from '../../src/services/api';
import {functionsWorkspaceService as svc,type FunctionDefinition,type FunctionsConfiguration} from '../../src/services/functions.service';
import {ConfigurationPanel,configurationRevisionDraft,configurationDraftBody} from '../../src/pages/projects/functions/panels/ConfigurationPanels';
const id=(n:number)=>`00000000-0000-4000-8000-${String(n).padStart(12,'0')}`;
const p=id(1),fid=id(2),scope={projectId:p,functionId:fid,environment:'development'};
const base={environment_variables:{MARKER:'public'},secrets:[{name:'REFERENCE',secret_id:id(3),version_id:id(4)}],grants:[],limits:{memory_mib:256,cpu_millis:500,deadline_seconds:30,tmp_mib:64},invocation_policy:{mode:'server' as const,allowed_key_ids:[id(5)],max_per_minute:7},retry_policy:{mode:'idempotent' as const,max_attempts:2 as const,side_effects:'broker_idempotent' as const}};
const row=(project=p,marker='public',revision=4)=>({...structuredClone(base),environment_variables:{MARKER:marker},id:id(6),project_id:project,function_id:fid,environment:'development',created_at:'2026-12-12T00:00:00Z',revision} as FunctionsConfiguration);
async function flush(){for(let i=0;i<5;i++)await act(async()=>{await Promise.resolve();});}
async function mount(){const el=document.createElement('div');document.body.replaceChildren(el);const root=createRoot(el);const render=async(project=p)=>{await act(()=>root.render(<MemoryRouter><ConfigurationPanel projectId={project} value={{id:fid,project_id:project,environment:'development',name:'fixture'} as FunctionDefinition} changed={()=>{}}/></MemoryRouter>));await flush();};await render();return{el,render,close:()=>act(()=>root.unmount())};}
async function load(el:Element){const b=[...el.querySelectorAll('button')].find(b=>b.textContent==='Load revision as draft (replaces unsaved edits)');assert.ok(b);await act(()=>b.click());await flush();}
async function submit(el:Element){await act(()=>el.querySelector('form')!.dispatchEvent(new Event('submit',{bubbles:true,cancelable:true})));await flush();}
test('review loaded complete configuration travels through actual shared Axios with only six create fields',async()=>{
 const oldList=svc.configurations,oldAdapter=api.defaults.adapter,calls:any[]=[];svc.configurations=async()=>({items:[row()],page:{next_cursor:null,has_more:false}});api.defaults.adapter=async config=>{calls.push(config);return{data:{success:true,data:row()},status:201,statusText:'Created',headers:{},config};};const h=await mount();try{await load(h.el);assert.equal(calls.length,0);await submit(h.el);assert.equal(calls.length,1);assert.equal(calls[0].url,`/projects/${p}/functions/${fid}/configurations`);assert.equal(calls[0].method,'post');assert.match(calls[0].headers.get('Idempotency-Key'),/^[0-9a-f-]{36}$/);assert.deepEqual(JSON.parse(calls[0].data),base);}finally{svc.configurations=oldList;api.defaults.adapter=oldAdapter;await h.close();}
});
test('review exact UTF8 value boundary accepted and overflow rejected without altering detached draft',()=>{
 const value=row();value.environment_variables.MARKER='é'.repeat(2048);const draft=configurationRevisionDraft(value,scope);assert.equal(new TextEncoder().encode(configurationDraftBody(draft).environment_variables.MARKER).length,4096);value.environment_variables.MARKER+='a';assert.throws(()=>configurationRevisionDraft(value,scope));assert.equal(configurationDraftBody(draft).environment_variables.MARKER,'é'.repeat(2048));
});
test('review late prior save cannot announce or replace a new A visit loaded draft',async()=>{
 const oldList=svc.configurations,oldCreate=svc.createConfiguration;let resolve!:(r:FunctionsConfiguration)=>void;const pending=new Promise<FunctionsConfiguration>(r=>{resolve=r;});let current='old';svc.configurations=async(project)=>({items:[row(project,current,current==='old'?4:9)],page:{next_cursor:null,has_more:false}});svc.createConfiguration=async()=>pending;const h=await mount();try{await load(h.el);await submit(h.el);await h.render(id(20));current='current';await h.render();await load(h.el);await act(async()=>resolve(row(p,'old',5)));await flush();const textarea=h.el.querySelector('textarea')!;assert.deepEqual(JSON.parse(textarea.value),{MARKER:'current'});assert.ok(h.el.textContent?.includes('Draft derived from revision 9'));assert.ok(!h.el.textContent?.includes('Configuration revision created.'));}finally{svc.configurations=oldList;svc.createConfiguration=oldCreate;await h.close();}
});
