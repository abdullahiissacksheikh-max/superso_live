// AUTHORED, NOT EXECUTED. Actual0395 SDK + finite fetch mock, no live backend.
import assert from 'node:assert/strict';
import {test} from 'node:test';
import {act,startTransition} from 'react';
import {createRoot} from 'react-dom/client';
import {App,type ApprovedTarget} from '../src/App';
const id=(n:number)=>`${n.toString(16).padStart(8,'0')}-abcd-4000-8000-abcdef${String(n).padStart(6,'0')}`;
const project=id(1),fn=id(2),eid=id(3),deployment=id(4);
const a:ApprovedTarget={id:'dev-fixture',label:'Synthetic development fixture',stage:'Development',baseUrl:'https://sdk-a.invalid/api/v1',projectId:project,environment:'development'};
const b:ApprovedTarget={...a,id:'stage-fixture',label:'Synthetic staging fixture',stage:'Staging',baseUrl:'https://sdk-b.invalid/api/v1',projectId:id(5)};
const execution=(changes:Record<string,unknown>={})=>({id:eid,project_id:project,environment:'development',created_at:'2026-12-12T00:00:00Z',function_id:fn,deployment_id:deployment,state:'queued',attempt_count:0,deadline_at:'2026-12-12T00:05:00Z',cancel_requested:false,...changes});
const result=(output:unknown=null)=>({execution_id:eid,state:'succeeded',expires_at:'2026-12-19T00:00:00Z',output});
const ok=(data:unknown,status=200)=>new Response(JSON.stringify({success:true,message:'fixture',data}),{status,headers:{'Content-Type':'application/json'}});
const failure=(status:number,code:string,message='private-error-content')=>new Response(JSON.stringify({success:false,message,error:{code,message,details:{private:'DO_NOT_RENDER'}}}),{status,headers:{'Content-Type':'application/json'}});
const login=(token='synthetic-access-token')=>ok({access_token:token,refresh_token:'synthetic-refresh-token',token_type:'Bearer',expires_in:3600,user:{id:id(20),provider:'email',project_id:project,email:'subject@fixture.invalid'}});
const deferred=<T,>()=>{let resolve!:(value:T)=>void,reject!:(error:Error)=>void;const promise=new Promise<T>((yes,no)=>{resolve=yes;reject=no;});return{promise,resolve,reject};};
type Call={url:string;method:string;headers:Headers;body:any;signal:AbortSignal|null|undefined};
async function flush(){for(let n=0;n<8;n++)await act(async()=>{await Promise.resolve();});}
function field(el:Element,label:string){const input=[...el.querySelectorAll('label')].find(l=>l.textContent?.startsWith(label))?.querySelector('input,textarea,select');assert.ok(input,`Missing field ${label}`);return input as HTMLInputElement|HTMLTextAreaElement|HTMLSelectElement;}
async function fill(el:Element,label:string,value:string){const input=field(el,label);await act(()=>{const proto=input instanceof HTMLSelectElement?HTMLSelectElement.prototype:input instanceof HTMLTextAreaElement?HTMLTextAreaElement.prototype:HTMLInputElement.prototype;Object.getOwnPropertyDescriptor(proto,'value')!.set!.call(input,value);input.dispatchEvent(new Event(input instanceof HTMLSelectElement?'change':'input',{bubbles:true}));});await flush();}
function button(el:Element,label:string){const found=[...el.querySelectorAll('button')].find(b=>b.textContent===label);assert.ok(found,`Missing button ${label}`);return found;}
async function press(el:Element,label:string){await act(()=>button(el,label).click());await flush();}
async function submit(el:Element,label:string){const form=button(el,label).closest('form');assert.ok(form);await act(()=>form.dispatchEvent(new Event('submit',{bubbles:true,cancelable:true})));await flush();}
async function check(el:Element,label:string){const input=field(el,label) as HTMLInputElement;await act(()=>input.click());await flush();}
async function fixture(targets:readonly ApprovedTarget[]=[a,b]){
 assert.equal(Reflect.get(globalThis,'__UNEXPECTED_FLOW_TRANSPORTS__')??0,0);
 const old=globalThis.fetch,calls:Call[]=[],unexpected:string[]=[];let respond:(call:Call)=>Promise<Response>|Response=call=>call.url.endsWith('/auth/login')?login():ok({kind:'accepted',execution:execution()},202);
 globalThis.fetch=async(input,init)=>{const url=typeof input==='string'?input:input instanceof URL?input.href:input.url;const request=input instanceof Request?input:undefined;const call:Call={url,method:init?.method??request?.method??'GET',headers:new Headers(init?.headers??request?.headers),body:typeof init?.body==='string'?JSON.parse(init.body):undefined,signal:init?.signal??request?.signal};calls.push(call);const path=new URL(url).pathname;const allowed=(url.startsWith(a.baseUrl+'/')||url.startsWith(b.baseUrl+'/'))&&['/api/v1/auth/login',`/api/v1/functions/${fn}/invoke`,`/api/v1/functions/executions/${eid}`,`/api/v1/functions/executions/${eid}/result`,`/api/v1/functions/executions/${eid}/cancel`].includes(path);if(!allowed){unexpected.push(path);throw Error('Unexpected finite mock request');}return await respond(call);};
 const el=document.createElement('div');document.body.replaceChildren(el);const root=createRoot(el);await act(()=>root.render(<App approvedTargets={targets}/>));await flush();return{el,calls,setRespond:(fn:typeof respond)=>{respond=fn;},render:async(policy:readonly ApprovedTarget[])=>{await act(()=>root.render(<App approvedTargets={policy}/>));await flush();},close:async()=>{await act(()=>root.unmount());globalThis.fetch=old;assert.deepEqual(unexpected,[]);}};
}
async function configure(h:Awaited<ReturnType<typeof fixture>>,target=a,key='synthetic-app-key'){await fill(h.el,'Approved nonproduction target',target.id);await fill(h.el,'Application API key',key);await submit(h.el,'Use configuration');}
async function authenticate(h:Awaited<ReturnType<typeof fixture>>,target=a){await configure(h,target);await fill(h.el,'Email','subject@fixture.invalid');await fill(h.el,'Password','synthetic-password');await submit(h.el,'Log in');assert.ok(h.el.textContent?.includes('Application subject authenticated.'));}
async function draft(h:Awaited<ReturnType<typeof fixture>>,text='null'){await fill(h.el,'Function UUID',fn);await fill(h.el,'JSON input',text);}

test('empty target policy and explicit configuration issue zero requests; secrets clear on configure/disconnect',async()=>{const empty=await fixture([]);try{assert.equal(empty.calls.length,0);assert.ok(empty.el.textContent?.includes('No approved nonproduction target'));assert.equal(button(empty.el,'Use configuration').disabled,true);}finally{await empty.close();}const h=await fixture();try{await configure(h);assert.equal(h.calls.length,0);assert.equal(field(h.el,'Application API key').value,'');assert.ok(!h.el.textContent?.includes('synthetic-app-key'));await press(h.el,'Disconnect locally');assert.equal(h.calls.length,0);assert.ok(h.el.textContent?.includes('Not configured.'));}finally{await h.close();}});
test('actual SDK login uses application key; invocation uses returned bearer and exact sync/async bodies',async()=>{const h=await fixture();try{await authenticate(h);assert.equal(h.calls.length,1);assert.equal(h.calls[0].method,'POST');assert.equal(h.calls[0].headers.get('x-api-key'),'synthetic-app-key');assert.deepEqual(h.calls[0].body,{email:'subject@fixture.invalid',password:'synthetic-password',options:{sendLoginAlertEmail:false,sendLoginAlertSMS:false}});assert.equal(field(h.el,'Password').value,'');assert.equal(field(h.el,'Email').value,'');await draft(h,'{"hello":"fixture"}');await press(h.el,'Invoke sync');assert.equal(h.calls[1].headers.get('Authorization'),'Bearer synthetic-access-token');assert.deepEqual(h.calls[1].body,{input:{hello:'fixture'},mode:'sync'});assert.match(h.calls[1].headers.get('Idempotency-Key')!,/^[a-f0-9-]{36}$/i);assert.ok(h.el.textContent?.includes('Invocation accepted.'));await press(h.el,'Invoke async');assert.deepEqual(h.calls[2].body,{input:{hello:'fixture'},mode:'async'});assert.notEqual(h.calls[1].headers.get('Idempotency-Key'),h.calls[2].headers.get('Idempotency-Key'));assert.equal(h.calls.length,3);}finally{await h.close();}});
test('actual completed results preserve null false zero and explicit failure without fabricating success',async()=>{const h=await fixture();try{await authenticate(h);await draft(h);for(const output of [null,false,0,'']){h.setRespond(()=>ok({kind:'completed',execution:execution({state:'succeeded',attempt_count:1}),result:result(output)}));await press(h.el,'Invoke sync');assert.equal(h.el.querySelector('pre')?.textContent,JSON.stringify(output));}h.setRespond(()=>ok({kind:'completed',execution:execution({id:id(6),state:'failed',attempt_count:1}),result:{execution_id:id(6),state:'failed',expires_at:'2026-12-19T00:00:00Z',error:{code:'USER_ERROR',message:'<unsafe> failed'}}}));await press(h.el,'Invoke sync');assert.ok(h.el.textContent?.includes('Result state: failed'));assert.ok(h.el.textContent?.includes('<unsafe> failed'));assert.equal(h.el.querySelector('unsafe'),null);assert.equal(h.el.querySelector('pre'),null);}finally{await h.close();}});
test('status/result/cancel are explicit SDK calls; cancel requested is not terminal canceled',async()=>{const h=await fixture();try{await authenticate(h);await draft(h);await press(h.el,'Invoke async');const n=h.calls.length;await flush();assert.equal(h.calls.length,n);h.setRespond(call=>call.url.endsWith('/result')?ok(result(false)):call.url.endsWith('/cancel')?ok(execution({state:'running',attempt_count:1,cancel_requested:true}),202):ok(execution({state:'running',attempt_count:1})));await press(h.el,'Refresh status');assert.equal(h.calls.at(-1)?.method,'GET');await check(h.el,'I confirm server-side cancellation');await press(h.el,'Confirm server cancellation');assert.equal(h.calls.at(-1)?.method,'POST');assert.ok(h.calls.at(-1)?.headers.get('Idempotency-Key'));assert.ok(h.el.textContent?.includes('Server cancellation requested; the execution is not yet terminal.'));assert.ok(h.el.textContent?.includes('Last execution status: running'));await press(h.el,'Get result');assert.equal(h.el.querySelector('pre')?.textContent,'false');}finally{await h.close();}});
test('typed409/410 and private error bodies do not become output or credential diagnostics',async()=>{const h=await fixture();try{await authenticate(h);await draft(h);await press(h.el,'Invoke async');for(const [status,code] of [[409,'RESULT_NOT_READY'],[410,'RESULT_EXPIRED']] as const){h.setRespond(()=>failure(status,code));await press(h.el,'Get result');assert.ok(h.el.querySelector('[role="alert"]')?.textContent?.includes(code));assert.equal(h.el.querySelector('pre'),null);assert.ok(!h.el.textContent?.includes('private-error-content'));assert.ok(!h.el.textContent?.includes('DO_NOT_RENDER'));}}finally{await h.close();}});
test('uncertain invocation retry keeps exact key/body; starting another is an acknowledged new intent',async()=>{const h=await fixture();try{await authenticate(h);await draft(h,'0');let n=0;h.setRespond(()=>{if(++n===1)throw TypeError('synthetic-password DO_NOT_RENDER');return ok({kind:'accepted',execution:execution()},202);});await press(h.el,'Invoke sync');const old=h.calls.at(-1)!;assert.ok(h.el.textContent?.includes('outcome is unconfirmed'));assert.ok(!h.el.textContent?.includes('synthetic-password'));await press(h.el,'Retry same invocation');assert.equal(h.calls.at(-1)!.headers.get('Idempotency-Key'),old.headers.get('Idempotency-Key'));assert.deepEqual(h.calls.at(-1)!.body,old.body);h.setRespond(()=>{throw Error('unknown');});await press(h.el,'Invoke async');const unknown=h.calls.at(-1)!.headers.get('Idempotency-Key');await press(h.el,'Start a different invocation');assert.equal(button(h.el,'Invoke async').disabled,true);await check(h.el,'I understand an earlier request');h.setRespond(()=>ok({kind:'accepted',execution:execution()},202));await press(h.el,'Invoke async');assert.notEqual(h.calls.at(-1)!.headers.get('Idempotency-Key'),unknown);}finally{await h.close();}});
test('local stop with ignored abort fences late receipt and retains explicit same-key retry',async()=>{const h=await fixture(),pending=deferred<Response>();try{await authenticate(h);await draft(h);h.setRespond(()=>pending.promise);await press(h.el,'Invoke sync');const old=h.calls.at(-1)!;await press(h.el,'Stop waiting locally');assert.equal(old.signal?.aborted,true);assert.ok(h.el.textContent?.includes('no server cancellation was sent'));await act(()=>pending.resolve(ok({kind:'accepted',execution:execution()},202)));await flush();assert.ok(!h.el.textContent?.includes('Execution ID:'));h.setRespond(()=>ok({kind:'accepted',execution:execution()},202));await press(h.el,'Retry same invocation');assert.equal(h.calls.at(-1)!.headers.get('Idempotency-Key'),old.headers.get('Idempotency-Key'));assert.equal(h.calls.filter(c=>c.url.endsWith('/cancel')).length,0);}finally{await h.close();}});
test('late login after disconnect and targetA-B-A cannot authenticate or repopulate old scope',async()=>{const h=await fixture(),pending=deferred<Response>();try{await configure(h);h.setRespond(()=>pending.promise);await fill(h.el,'Email','subject@fixture.invalid');await fill(h.el,'Password','synthetic-password');await submit(h.el,'Log in');await press(h.el,'Disconnect locally');await configure(h,b,'synthetic-key-b');await configure(h,a,'synthetic-key-new-a');await act(()=>pending.resolve(login('old-subject-token')));await flush();assert.ok(h.el.textContent?.includes('Application subject not authenticated.'));assert.equal(field(h.el,'Function UUID').value,'');h.setRespond(()=>login('new-subject-token'));await fill(h.el,'Email','new@fixture.invalid');await fill(h.el,'Password','new-password');await submit(h.el,'Log in');await draft(h);h.setRespond(()=>ok({kind:'accepted',execution:execution()},202));await press(h.el,'Invoke sync');assert.equal(h.calls.at(-1)?.headers.get('x-api-key'),'synthetic-key-new-a');assert.equal(h.calls.at(-1)?.headers.get('Authorization'),'Bearer new-subject-token');assert.ok(!h.el.textContent?.includes('old-subject-token'));}finally{await h.close();}});
test('same-event function edit cannot read or cancel the old execution; duplicate submit has one mutation',async()=>{
 const h=await fixture(),pending=deferred<Response>();
 try{
  await authenticate(h);await draft(h);h.setRespond(()=>pending.promise);
  await act(()=>{button(h.el,'Invoke async').dispatchEvent(new MouseEvent('click',{bubbles:true}));button(h.el,'Invoke async').dispatchEvent(new MouseEvent('click',{bubbles:true}));});
  await flush();assert.equal(h.calls.filter(c=>c.url.endsWith('/invoke')).length,1);
  await act(()=>pending.resolve(ok({kind:'accepted',execution:execution()},202)));await flush();
  await check(h.el,'I confirm server-side cancellation');
  const n=h.calls.length,input=field(h.el,'Function UUID');
  const stale=[button(h.el,'Refresh status'),button(h.el,'Get result'),button(h.el,'Confirm server cancellation')];
  // Public React scheduling defers the UI commit, exposing the old delegated
  // controls after the input handler has synchronously retired its refs.
  await act(()=>startTransition(()=>{
   Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value')!.set!.call(input,id(99));
   input.dispatchEvent(new Event('input',{bubbles:true}));
   for(const action of stale){
    assert.ok(action.isConnected&&h.el.contains(action),'Stale action must still reach the mounted React root before commit');
    action.dispatchEvent(new MouseEvent('click',{bubbles:true,cancelable:true}));
   }
   assert.equal(h.calls.length,n,'Immediate refs must fence status, result and cancellation before UI commit');
  }));
  await flush();assert.equal(h.calls.length,n);assert.ok(!h.el.textContent?.includes('Execution ID:'));
  assert.ok(stale.every(action=>!action.isConnected));
 }finally{await h.close();}
});
test('malformed/foreign receipt and invalid input never fabricate execution output',async()=>{const h=await fixture();try{await authenticate(h);for(const input of ['{','9007199254740993','1e999','"\\ud800"','['.repeat(34)+'0'+']'.repeat(34)]){await draft(h,input);const n=h.calls.length;await press(h.el,'Invoke sync');assert.equal(h.calls.length,n);assert.ok(h.el.querySelector('[role="alert"]'));}await draft(h);h.setRespond(()=>ok({kind:'accepted',execution:execution({project_id:id(88)})},202));await press(h.el,'Invoke sync');assert.ok(!h.el.textContent?.includes('Execution ID:'));assert.equal(h.el.querySelector('pre'),null);}finally{await h.close();}});
test('policy rerender immediately retires active scope and ignores late private read error',async()=>{const h=await fixture(),pending=deferred<Response>();try{await authenticate(h);await draft(h);await press(h.el,'Invoke async');h.setRespond(()=>pending.promise);await press(h.el,'Refresh status');await h.render([b]);await act(()=>pending.resolve(failure(503,'PRIVATE_STALE','old-private-text')));await flush();assert.ok(h.el.textContent?.includes('Not configured.'));assert.ok(!h.el.textContent?.includes('old-private-text'));assert.ok(!h.el.textContent?.includes('PRIVATE_STALE'));assert.equal(field(h.el,'Function UUID').value,'');}finally{await h.close();}});
test('uncertain cancellation retry preserves reason/key and no automatic result request follows',async()=>{const h=await fixture();try{await authenticate(h);await draft(h);await press(h.el,'Invoke async');let n=0;h.setRespond(()=>{if(++n===1)throw TypeError('offline');return ok(execution({state:'running',cancel_requested:true,attempt_count:1}),202);});await check(h.el,'I confirm server-side cancellation');await press(h.el,'Confirm server cancellation');const old=h.calls.at(-1)!;await press(h.el,'Retry same cancellation');assert.equal(h.calls.at(-1)?.headers.get('Idempotency-Key'),old.headers.get('Idempotency-Key'));assert.deepEqual(h.calls.at(-1)?.body,old.body);assert.equal(h.calls.filter(c=>c.url.endsWith('/result')).length,0);}finally{await h.close();}});
test('same-event target and key edits cannot configure or authenticate an old target',async()=>{const h=await fixture();try{await fill(h.el,'Approved nonproduction target',a.id);await fill(h.el,'Application API key','old-key');await act(()=>{const select=field(h.el,'Approved nonproduction target');Object.getOwnPropertyDescriptor(HTMLSelectElement.prototype,'value')!.set!.call(select,b.id);select.dispatchEvent(new Event('change',{bubbles:true}));button(h.el,'Use configuration').closest('form')!.dispatchEvent(new Event('submit',{bubbles:true,cancelable:true}));});await flush();assert.ok(h.el.textContent?.includes('Not configured.'));assert.equal(h.calls.length,0);await act(()=>{const input=field(h.el,'Application API key');Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value')!.set!.call(input,'new-key-b');input.dispatchEvent(new Event('input',{bubbles:true}));button(h.el,'Use configuration').closest('form')!.dispatchEvent(new Event('submit',{bubbles:true,cancelable:true}));});await flush();h.setRespond(()=>ok({access_token:'token-b',refresh_token:'refresh-b',token_type:'Bearer',expires_in:3600,user:{id:id(21),provider:'email',project_id:b.projectId}}));await fill(h.el,'Email','subject@fixture.invalid');await fill(h.el,'Password','password');await submit(h.el,'Log in');assert.equal(h.calls.at(-1)?.url,b.baseUrl+'/auth/login');assert.equal(h.calls.at(-1)?.headers.get('x-api-key'),'new-key-b');}finally{await h.close();}});
test('secret values are not written to storage or logs and result text cannot inject HTML',async()=>{const h=await fixture();const proto=Object.getPrototypeOf(window.localStorage),original=proto.setItem,oldLog=console.log,oldError=console.error,writes:unknown[]=[],leaks:string[]=[];proto.setItem=function(...args:unknown[]){writes.push(args);};const observe=(...args:unknown[])=>{const text=args.map(String).join(' ');if(['synthetic-password','synthetic-app-key','synthetic-access-token','synthetic-refresh-token'].some(x=>text.includes(x)))leaks.push('secret log');};console.log=observe;console.error=observe;try{await authenticate(h);await draft(h);h.setRespond(()=>ok({kind:'completed',execution:execution({state:'succeeded',attempt_count:1}),result:result('<img src=x onerror=alert(1)>')}));await press(h.el,'Invoke sync');assert.equal(h.el.querySelector('img'),null);assert.ok(h.el.querySelector('pre')?.textContent?.includes('<img'));await press(h.el,'Disconnect locally');assert.equal(field(h.el,'Application API key').value,'');assert.equal(field(h.el,'Password').value,'');assert.equal(h.el.querySelector('pre'),null);assert.deepEqual(writes,[]);assert.deepEqual(leaks,[]);}finally{proto.setItem=original;console.log=oldLog;console.error=oldError;await h.close();}});
test('explicit form submit and status changes retain focus; no silent authentication from foreign login project',async()=>{const h=await fixture();try{await configure(h);h.setRespond(()=>ok({access_token:'bad-target-token',refresh_token:'refresh',token_type:'Bearer',expires_in:3600,user:{id:id(22),provider:'email',project_id:id(99)}}));await fill(h.el,'Email','subject@fixture.invalid');await fill(h.el,'Password','password');await submit(h.el,'Log in');assert.ok(h.el.textContent?.includes('Application subject not authenticated.'));h.setRespond(()=>login());await fill(h.el,'Email','subject@fixture.invalid');await fill(h.el,'Password','password');await submit(h.el,'Log in');await draft(h);h.setRespond(()=>ok({kind:'accepted',execution:execution()},202));const invoke=button(h.el,'Invoke async');invoke.focus();await press(h.el,'Invoke async');assert.equal(document.activeElement,invoke);assert.ok(h.el.querySelector('[aria-live="polite"]'));assert.ok(field(h.el,'JSON input').closest('label'));}finally{await h.close();}});

test('terminal execution result disagreement is rejected while the recorded failed execution remains truthful',async()=>{const h=await fixture();try{await authenticate(h);await draft(h);h.setRespond(()=>ok({kind:'completed',execution:execution({state:'failed',attempt_count:1}),result:{execution_id:eid,state:'failed',expires_at:'2026-12-19T00:00:00Z',error:{code:'USER_ERROR',message:'actual recorded failure'}}}));await press(h.el,'Invoke sync');assert.ok(h.el.textContent?.includes('Result state: failed'));h.setRespond(()=>ok(result('CONTRADICTORY_SUCCESS_MUST_NOT_RENDER')));await press(h.el,'Get result');assert.ok(h.el.textContent?.includes('Last execution status: failed'));assert.ok(h.el.querySelector('[role="alert"]'));assert.equal(h.el.querySelector('pre'),null);assert.ok(!h.el.textContent?.includes('CONTRADICTORY_SUCCESS_MUST_NOT_RENDER'));assert.ok(!h.el.textContent?.includes('Result state: succeeded'));}finally{await h.close();}});


// RF02 additions: authored only; the accepted 16-case run remains historical.
test('terminal status cannot regress or change terminal state; same-terminal metadata can refresh',async()=>{
 const h=await fixture();try{
  await authenticate(h);await draft(h);await press(h.el,'Invoke async');
  h.setRespond(()=>ok(execution({state:'failed',attempt_count:1})));await press(h.el,'Refresh status');
  assert.ok(h.el.textContent?.includes('Known terminal state: failed'));
  for(const state of ['running','canceled']){
   h.setRespond(()=>ok(execution({state,attempt_count:9})));await press(h.el,'Refresh status');
   assert.ok(h.el.querySelector('[role="alert"]'));assert.ok(h.el.textContent?.includes('Last execution status: failed'));
   assert.ok(h.el.textContent?.includes('Attempts: 1'));assert.ok(!h.el.textContent?.includes(`Last execution status: ${state}`));
  }
  h.setRespond(()=>ok(execution({state:'failed',attempt_count:2})));await press(h.el,'Refresh status');
  assert.equal(h.el.querySelector('[role="alert"]'),null);assert.ok(h.el.textContent?.includes('Attempts: 2'));
  assert.ok(h.el.textContent?.includes('Known terminal state: failed'));
 }finally{await h.close();}
});
test('result-learned terminal fact preserves the separate running snapshot and rejects later contradictory reads',async()=>{
 const h=await fixture();try{
  await authenticate(h);await draft(h);await press(h.el,'Invoke async');
  h.setRespond(()=>ok(execution({state:'running',attempt_count:1})));await press(h.el,'Refresh status');
  h.setRespond(()=>ok(result(false)));await press(h.el,'Get result');
  assert.ok(h.el.textContent?.includes('Known terminal state: succeeded'));assert.ok(h.el.textContent?.includes('Last execution status: running'));
  assert.ok(h.el.textContent?.includes('Attempts: 1'));assert.equal(h.el.querySelector('pre')?.textContent,'false');
  for(const state of ['running','timed_out']){
   h.setRespond(()=>ok(execution({state,attempt_count:9})));await press(h.el,'Refresh status');
   assert.ok(h.el.querySelector('[role="alert"]'));assert.ok(h.el.textContent?.includes('Last execution status: running'));
   assert.ok(h.el.textContent?.includes('Attempts: 1'));assert.equal(h.el.querySelector('pre')?.textContent,'false');
  }
  h.setRespond(()=>ok({execution_id:eid,state:'failed',expires_at:'2026-12-19T00:00:00Z',error:{code:'USER_ERROR',message:'CONTRADICTORY_FAILURE'}}));
  await press(h.el,'Get result');assert.ok(h.el.querySelector('[role="alert"]'));assert.ok(!h.el.textContent?.includes('CONTRADICTORY_FAILURE'));
  assert.equal(h.el.querySelector('pre')?.textContent,'false');assert.ok(h.el.textContent?.includes('Known terminal state: succeeded'));
  h.setRespond(()=>ok(execution({state:'succeeded',attempt_count:2})));await press(h.el,'Refresh status');
  assert.equal(h.el.querySelector('[role="alert"]'),null);assert.ok(h.el.textContent?.includes('Last execution status: succeeded'));assert.ok(h.el.textContent?.includes('Attempts: 2'));
  h.setRespond(()=>ok(result(0)));await press(h.el,'Get result');assert.equal(h.el.querySelector('pre')?.textContent,'0');
 }finally{await h.close();}
});
test('terminal result blocks delegated cancellation even when the last execution snapshot is running',async()=>{
 const h=await fixture();try{
  await authenticate(h);await draft(h);await press(h.el,'Invoke async');
  h.setRespond(()=>ok(execution({state:'running',attempt_count:1})));await press(h.el,'Refresh status');
  await check(h.el,'I confirm server-side cancellation');const cancel=button(h.el,'Confirm server cancellation');
  h.setRespond(()=>ok(result(null)));await press(h.el,'Get result');
  assert.ok(cancel.isConnected&&h.el.contains(cancel));assert.equal(cancel.disabled,false);
  assert.equal(cancel.closest('fieldset')?.disabled,true);assert.ok(h.el.textContent?.includes('Last execution status: running'));
  const n=h.calls.length;
  // Raw delegated dispatch reaches the explicit handler despite the ancestor
  // fieldset disabling ordinary clicks; the synchronous fact ref must guard it.
  await act(()=>cancel.dispatchEvent(new MouseEvent('click',{bubbles:true,cancelable:true})));await flush();
  assert.equal(h.calls.length,n);assert.equal(h.calls.filter(call=>call.url.endsWith('/cancel')).length,0);
  assert.ok(h.el.textContent?.includes('A terminal state is already known for this execution. No new server cancellation was sent.'));
 }finally{await h.close();}
});
test('terminal cancellation response is immutable across later status and result reads',async()=>{
 const h=await fixture();try{
  await authenticate(h);await draft(h);await press(h.el,'Invoke async');await check(h.el,'I confirm server-side cancellation');
  h.setRespond(()=>ok(execution({state:'canceled',attempt_count:1,cancel_requested:true}),202));await press(h.el,'Confirm server cancellation');
  assert.ok(h.el.textContent?.includes('Known terminal state: canceled'));assert.ok(h.el.textContent?.includes('Last execution status: canceled'));
  h.setRespond(()=>ok(execution({state:'running',attempt_count:7})));await press(h.el,'Refresh status');
  assert.ok(h.el.querySelector('[role="alert"]'));assert.ok(h.el.textContent?.includes('Last execution status: canceled'));assert.ok(h.el.textContent?.includes('Attempts: 1'));
  h.setRespond(()=>ok(result('INVALID_SUCCESS')));await press(h.el,'Get result');assert.ok(h.el.querySelector('[role="alert"]'));
  assert.ok(!h.el.textContent?.includes('INVALID_SUCCESS'));assert.ok(h.el.textContent?.includes('Known terminal state: canceled'));
 }finally{await h.close();}
});
test('a different validated handle retires the terminal fact and function or connection visits clear it',async()=>{
 const h=await fixture();try{
  await authenticate(h);await draft(h);await press(h.el,'Invoke async');h.setRespond(()=>ok(result(false)));await press(h.el,'Get result');
  assert.ok(h.el.textContent?.includes('Known terminal state: succeeded'));
  h.setRespond(()=>ok({kind:'accepted',execution:execution({id:id(8)})},202));await press(h.el,'Invoke async');
  assert.ok(h.el.textContent?.includes(`Execution ID: ${id(8)}`));assert.ok(!h.el.textContent?.includes('Known terminal state:'));
  assert.equal(button(h.el,'Confirm server cancellation').closest('fieldset')?.disabled,false);assert.equal(h.el.querySelector('pre'),null);
  await fill(h.el,'Function UUID',id(9));assert.ok(!h.el.textContent?.includes('Execution ID:'));assert.ok(!h.el.textContent?.includes('Known terminal state:'));
  await fill(h.el,'Function UUID',fn);h.setRespond(()=>ok({kind:'completed',execution:execution({state:'failed',attempt_count:1}),result:{execution_id:eid,state:'failed',expires_at:'2026-12-19T00:00:00Z',error:{code:'USER_ERROR',message:'new visit failure'}}}));
  await press(h.el,'Invoke sync');assert.ok(h.el.textContent?.includes('Known terminal state: failed'));
  await press(h.el,'Disconnect locally');assert.ok(!h.el.textContent?.includes('Known terminal state:'));assert.ok(!h.el.textContent?.includes('Execution ID:'));
 }finally{await h.close();}
});


// RF03 additions: authored only; all prior 21 case bodies remain unchanged.
test('JSON-only draft edit retains a learned terminal fact until a different validated handle arrives',async()=>{
 const h=await fixture();try{
  await authenticate(h);await draft(h);await press(h.el,'Invoke async');h.setRespond(()=>ok(result(false)));await press(h.el,'Get result');
  assert.ok(h.el.textContent?.includes('Known terminal state: succeeded'));
  await fill(h.el,'JSON input','{"newDraft":true}');assert.ok(!h.el.textContent?.includes('Execution ID:'));
  h.setRespond(()=>ok({kind:'accepted',execution:execution({state:'running',attempt_count:1})},202));await press(h.el,'Invoke async');
  assert.ok(h.el.querySelector('[role="alert"]'));assert.ok(!h.el.textContent?.includes('Execution ID:'));assert.ok(h.el.textContent?.includes('Invocation outcome is unconfirmed'));
  h.setRespond(()=>ok({kind:'accepted',execution:execution({state:'succeeded',attempt_count:1})},202));await press(h.el,'Retry same invocation');
  assert.ok(h.el.textContent?.includes('Known terminal state: succeeded'));assert.ok(h.el.textContent?.includes('Last execution status: succeeded'));
  h.setRespond(()=>ok({kind:'accepted',execution:execution({id:id(10)})},202));await press(h.el,'Invoke async');
  assert.ok(h.el.textContent?.includes(`Execution ID: ${id(10)}`));assert.ok(!h.el.textContent?.includes('Known terminal state:'));
  assert.equal(button(h.el,'Confirm server cancellation').closest('fieldset')?.disabled,false);
 }finally{await h.close();}
});
test('case-only edits of the same canonical function UUID retain terminal finality',async()=>{
 const h=await fixture();try{
  await authenticate(h);await draft(h);await press(h.el,'Invoke async');h.setRespond(()=>ok(result(null)));await press(h.el,'Get result');
  assert.ok(h.el.textContent?.includes('Known terminal state: succeeded'));
  await fill(h.el,'Function UUID',fn.toUpperCase());assert.equal(field(h.el,'Function UUID').value,fn.toUpperCase());
  assert.ok(!h.el.textContent?.includes('Execution ID:'));
  h.setRespond(()=>ok({kind:'accepted',execution:execution({state:'failed',attempt_count:1})},202));await press(h.el,'Invoke async');
  assert.equal(h.calls.at(-1)?.url,a.baseUrl+`/functions/${fn}/invoke`);assert.ok(h.el.querySelector('[role="alert"]'));assert.ok(!h.el.textContent?.includes('Execution ID:'));
  h.setRespond(()=>ok({kind:'accepted',execution:execution({state:'succeeded',attempt_count:1})},202));await press(h.el,'Retry same invocation');
  assert.ok(h.el.textContent?.includes('Known terminal state: succeeded'));assert.ok(h.el.textContent?.includes('Last execution status: succeeded'));
 }finally{await h.close();}
});
