import {useLayoutEffect, useRef, useState, type FormEvent} from 'react';
import {Superso, SupersoError, type FunctionExecution, type FunctionJsonValue, type FunctionResult} from 'supersosdk';

export interface ApprovedTarget {
  readonly id:string;
  readonly label:string;
  readonly stage:'Development'|'Staging';
  readonly baseUrl:string;
  readonly projectId:string;
  readonly environment:'development'|'production';
}
type Session={client:Superso;target:ApprovedTarget;auth:number;authenticated:boolean};
type Kind='login'|'invoke'|'status'|'result'|'cancel';
type Run={sequence:number;session:Session;auth:number;kind:Kind;controller?:AbortController};
type InvokeIntent={mode:'sync'|'async';functionId:string;input:FunctionJsonValue;key:string;session:Session;auth:number};
type CancelIntent={executionId:string;reason:string;key:string;session:Session;auth:number};
type TerminalFact={executionId:string;state:FunctionResult<FunctionJsonValue>['state']};
type SafeError={message:string;status?:number;code?:string};
const states=new Set(['queued','leased','running','retry_wait','succeeded','failed','timed_out','canceled','dead_letter']);
const terminal=new Set(['succeeded','failed','timed_out','canceled','dead_letter']);
const reasonDefault='Cancellation requested from the React candidate';
const bytes=(value:string)=>new TextEncoder().encode(value).length;
function validString(value:string,max:number){
  if([...value].length>max)return false;
  for(let i=0;i<value.length;i++){const c=value.charCodeAt(i);if(c>=0xd800&&c<=0xdbff){const n=value.charCodeAt(++i);if(!(n>=0xdc00&&n<=0xdfff))return false;}else if(c>=0xdc00&&c<=0xdfff)return false;}
  return true;
}
function scalar(value:string,max:number){return validString(value,max)&&!/[\p{Cc}\p{Cf}\p{Zl}\p{Zp}]/u.test(value);}
function uuid(value:unknown):string|null{return typeof value==='string'&&/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(value)&&value!=='00000000-0000-0000-0000-000000000000'?value.toLowerCase():null;}
function targetsValid(targets:readonly ApprovedTarget[]){
  if(!Array.isArray(targets)||targets.length>20)return false;
  const seen=new Set<string>();
  return targets.every(t=>{
    if(!t||typeof t.id!=='string'||typeof t.label!=='string'||typeof t.baseUrl!=='string'||!scalar(t.id,80)||!t.id||seen.has(t.id)||!scalar(t.label,160)||!t.label||!uuid(t.projectId)||!['development','production'].includes(t.environment)||!['Development','Staging'].includes(t.stage))return false;
    seen.add(t.id);
    try{const url=new URL(t.baseUrl);return bytes(t.baseUrl)<=2048&&!url.username&&!url.password&&!url.search&&!url.hash&&url.pathname!=='/'&&(url.protocol==='https:'||url.protocol==='http:'&&['127.0.0.1','localhost','[::1]'].includes(url.hostname));}catch{return false;}
  });
}
function parseInput(text:string):FunctionJsonValue{
  if(!text||bytes(text)>256*1024)throw Error('INPUT');
  const value:unknown=JSON.parse(text);
  function validate(node:unknown,depth:number):void{
    if(depth>32)throw Error('INPUT');
    if(node===null||typeof node==='boolean')return;
    if(typeof node==='number'){if(!Number.isFinite(node)||Number.isInteger(node)&&!Number.isSafeInteger(node))throw Error('INPUT');return;}
    // JSON payload strings can contain ordinary whitespace controls; reject only
    // invalid scalar encodings, not valid escaped JSON newline/tab values.
    if(typeof node==='string'){
      for(let i=0;i<node.length;i++){const c=node.charCodeAt(i);if(c>=0xd800&&c<=0xdbff){const n=node.charCodeAt(++i);if(!(n>=0xdc00&&n<=0xdfff))throw Error('INPUT');}else if(c>=0xdc00&&c<=0xdfff)throw Error('INPUT');}return;
    }
    if(Array.isArray(node)){node.forEach(v=>validate(v,depth+1));return;}
    if(typeof node==='object'){for(const [key,item] of Object.entries(node)){validate(key,depth+1);validate(item,depth+1);}return;}
    throw Error('INPUT');
  }
  validate(value,0);
  if(bytes(JSON.stringify(value))>256*1024)throw Error('INPUT');
  return value as FunctionJsonValue;
}
function safeError(error:unknown):SafeError{
  if(!(error instanceof SupersoError))return{message:'The operation could not be completed. No result is inferred.'};
  const candidateStatus=error.status;
  const status=typeof candidateStatus==='number'&&Number.isInteger(candidateStatus)&&candidateStatus>=100&&candidateStatus<=599?candidateStatus:undefined;
  const raw=error.backendCode??error.code;
  const code=typeof raw==='string'&&/^[A-Z][A-Z0-9_]{0,79}$/.test(raw)?raw:undefined;
  const message=status===409&&code==='RESULT_NOT_READY'?'The result is not ready.':status===410&&code==='RESULT_EXPIRED'?'The result payload has expired.':'The SDK operation was not accepted or its outcome is unavailable.';
  return{message,status,code};
}
function checkedExecution(value:FunctionExecution,session:Session,functionId:string,expected?:string){
  if(!value||!uuid(value.id)||expected&&uuid(value.id)!==uuid(expected)||uuid(value.project_id)!==uuid(session.target.projectId)||uuid(value.function_id)!==uuid(functionId)||value.environment!==session.target.environment||!states.has(value.state)||typeof value.cancel_requested!=='boolean'||!Number.isSafeInteger(value.attempt_count)||value.attempt_count<0)throw Error('EXECUTION');
  return value;
}
function checkedResult(value:FunctionResult<FunctionJsonValue>,executionId:string){
  if(!value||uuid(value.execution_id)!==uuid(executionId)||!terminal.has(value.state)||value.state==='succeeded'&&!Object.hasOwn(value,'output'))throw Error('RESULT');
  return value;
}
function outputText(value:FunctionJsonValue){try{const text=JSON.stringify(value);return text!==undefined&&bytes(text)<=256*1024?text:'Output exceeds the display limit.';}catch{return'Output could not be displayed.';}}

/** An empty target policy is the safe, nonactivated canonical default. */
export function App({approvedTargets=[]}:{approvedTargets?:readonly ApprovedTarget[]}){
  const valid=targetsValid(approvedTargets);
  const targets=valid?approvedTargets:[];
  const key=JSON.stringify(targets.map(t=>[t.id,t.label,t.stage,t.baseUrl,t.projectId,t.environment]));
  return <FlowWorkspace key={key} targets={targets}/>;
}
function FlowWorkspace({targets}:{targets:readonly ApprovedTarget[]}){
  const [targetId,setTargetId]=useState(''),[apiKey,setApiKey]=useState(''),[email,setEmail]=useState(''),[password,setPassword]=useState('');
  const [configured,setConfigured]=useState(false),[authenticated,setAuthenticated]=useState(false),[busy,setBusy]=useState(false);
  const [functionId,setFunctionId]=useState(''),[input,setInput]=useState('null'),[reason,setReason]=useState(reasonDefault),[confirmCancel,setConfirmCancel]=useState(false);
  const [knownTerminal,setKnownTerminal]=useState<TerminalFact|null>(null);
  const terminalFact=useRef<TerminalFact|null>(null);
  const [execution,setExecution]=useState<FunctionExecution|null>(null),[result,setResult]=useState<FunctionResult<FunctionJsonValue>|null>(null);
  const [notice,setNotice]=useState('Choose an explicitly approved nonproduction target. No requests run automatically.'),[error,setError]=useState<SafeError|null>(null);
  const [retryInvoke,setRetryInvoke]=useState(false),[retryCancel,setRetryCancel]=useState(false),[previousUnknown,setPreviousUnknown]=useState(false),[allowNew,setAllowNew]=useState(false);
  const session=useRef<Session|null>(null),active=useRef<Run|null>(null),sequence=useRef(0),busyNow=useRef(false),mounted=useRef(true);
  const invokeIntent=useRef<InvokeIntent|null>(null),cancelIntent=useRef<CancelIntent|null>(null);
  const draft=useRef({functionId:'',input:'null',reason:reasonDefault});
  const connection=useRef({targetId:'',apiKey:'',email:'',password:''});
  const executionNow=useRef<FunctionExecution|null>(null),unknownInvocation=useRef(false),unknownCancellation=useRef(false),newAcknowledged=useRef(false),cancellationConfirmed=useRef(false);
  function clearTerminalFact(){terminalFact.current=null;setKnownTerminal(null);}
  function checkTerminalFact(executionId:string,state:string){
    const fact=terminalFact.current;
    if(fact&&uuid(fact.executionId)===uuid(executionId)&&fact.state!==state)throw Error('TERMINAL_STATE');
  }
  function learnTerminalFact(executionId:string,state:TerminalFact['state']){
    checkTerminalFact(executionId,state);
    if(!terminalFact.current){const fact={executionId,state};terminalFact.current=fact;setKnownTerminal(fact);}
  }
  function showExecution(value:FunctionExecution|null){
    if(value){
      checkTerminalFact(value.id,value.state);
      if(terminalFact.current&&uuid(terminalFact.current.executionId)!==uuid(value.id))clearTerminalFact();
      if(terminal.has(value.state))learnTerminalFact(value.id,value.state as TerminalFact['state']);
    }
    executionNow.current=value;setExecution(value);
  }
  function cancellationBlocked(executionId:string){
    if(uuid(terminalFact.current?.executionId)===uuid(executionId)){
      setNotice('A terminal state is already known for this execution. No new server cancellation was sent.');return true;
    }
    return false;
  }
  const selected=targets.find(t=>t.id===targetId);
  function clearTokens(value:Session|null){value?.client.clearAccessToken();value?.client.clearRefreshToken();}
  function current(run:Run){return mounted.current&&session.current===run.session&&run.auth===run.session.auth&&sequence.current===run.sequence;}
  useLayoutEffect(()=>{mounted.current=true;return()=>{mounted.current=false;sequence.current++;active.current?.controller?.abort();clearTokens(session.current);session.current=null;};},[]);
  function clearWork(keepUnknown=false,keepFact=false){
    sequence.current++;active.current?.controller?.abort();active.current=null;busyNow.current=false;setBusy(false);
    invokeIntent.current=null;cancelIntent.current=null;setRetryInvoke(false);setRetryCancel(false);if(!keepFact)clearTerminalFact();showExecution(null);setResult(null);setConfirmCancel(false);cancellationConfirmed.current=false;unknownCancellation.current=false;setError(null);setAllowNew(false);newAcknowledged.current=false;
    if(!keepUnknown){unknownInvocation.current=false;setPreviousUnknown(false);}
  }
  function retire(message:string){connection.current={...connection.current,apiKey:'',email:'',password:''};clearTokens(session.current);session.current=null;clearWork();setConfigured(false);setAuthenticated(false);setApiKey('');setPassword('');setEmail('');setFunctionId('');setInput('null');setReason(reasonDefault);draft.current={functionId:'',input:'null',reason:reasonDefault};setNotice(message);}
  function configure(event:FormEvent){
    event.preventDefault();if(busyNow.current)return;
    const target=targets.find(t=>t.id===connection.current.targetId),key=connection.current.apiKey;
    if(!target||!key||!scalar(key,4096)){setError({message:'Choose an approved target and enter an application API key.'});return;}
    try{const client=new Superso({baseUrl:target.baseUrl,apiKey:key,timeoutMs:30000});retire('Application client configured. Log in explicitly; no request has been sent.');session.current={client,target,auth:0,authenticated:false};setConfigured(true);}catch{setError({message:'The application client could not be configured.'});}
  }
  function begin(kind:Kind,value:Session,withSignal=true):Run|null{
    if(busyNow.current)return null;
    const run={sequence:++sequence.current,session:value,auth:value.auth,kind,controller:withSignal?new AbortController():undefined};active.current=run;busyNow.current=true;setBusy(true);setError(null);return run;
  }
  function finish(run:Run){if(current(run)){active.current=null;busyNow.current=false;setBusy(false);}}
  async function login(event:FormEvent){
    event.preventDefault();const value=session.current;if(!value||busyNow.current)return;
    const entered=connection.current;
    if(!entered.email||!entered.email.includes('@')||!scalar(entered.email,320)||!entered.password||!validString(entered.password,4096)){setError({message:'Enter an application-user email and password.'});return;}
    const body={email:entered.email,password:entered.password,options:{sendLoginAlertEmail:false,sendLoginAlertSMS:false}};clearTokens(value);clearWork();setFunctionId('');setInput('null');setReason(reasonDefault);draft.current={functionId:'',input:'null',reason:reasonDefault};value.auth++;value.authenticated=false;setAuthenticated(false);connection.current={...connection.current,password:'',email:''};setPassword('');setEmail('');
    const run=begin('login',value,false);if(!run)return;setNotice('Waiting for the explicit application login response.');
    try{const response=await value.client.auth.login(body);if(!current(run)){clearTokens(value);return;}if(response.success!==true||typeof response.data?.access_token!=='string'||!response.data.access_token||typeof response.data.user?.id!=='string'||!response.data.user.id||typeof response.data.user.provider!=='string'||response.data.user.project_id!==undefined&&uuid(response.data.user.project_id)!==uuid(value.target.projectId))throw Error('LOGIN');value.client.setAccessToken(response.data.access_token);value.client.clearRefreshToken();value.authenticated=true;setAuthenticated(true);setNotice('Authenticated application subject. Choose a function and submit an explicit action.');}catch(cause){if(current(run)){clearTokens(value);setError(safeError(cause));setNotice('Login did not produce a current authenticated session.');}}finally{finish(run);}
  }
  function editWork(field:'functionId'|'input',value:string){
    if(busyNow.current)return;
    const hadUnknown=unknownInvocation.current;
    const sameResource=field==='input'||draft.current.functionId.trim().toLowerCase()===value.trim().toLowerCase();
    clearWork(hadUnknown,sameResource);if(hadUnknown)setPreviousUnknown(true);
    const next={...draft.current,[field]:value};draft.current=next;setFunctionId(next.functionId);setInput(next.input);setNotice('Draft changed. No invocation has been sent for this draft.');
  }
  function workSession(){const value=session.current;return value?.authenticated?value:null;}
  async function performInvoke(intent:InvokeIntent){
    const value=workSession();if(!value||value!==intent.session||value.auth!==intent.auth||busyNow.current)return;
    const run=begin('invoke',value);if(!run)return;setRetryInvoke(false);setResult(null);showExecution(null);cancelIntent.current=null;unknownCancellation.current=false;setRetryCancel(false);setConfirmCancel(false);cancellationConfirmed.current=false;setNotice('Waiting for the invocation response; admission is not inferred.');
    try{
      if(intent.mode==='sync'){
        const response=await value.client.functions.invoke<FunctionJsonValue>(intent.functionId,intent.input,{idempotencyKey:intent.key,signal:run.controller!.signal});if(!current(run))return;if(response.success!==true)throw Error('RESPONSE');
        const row=checkedExecution(response.data.execution,value,intent.functionId);showExecution(row);
        if(response.data.kind==='completed'){const found=checkedResult(response.data.result,row.id);if(found.state!==row.state)throw Error('RESULT');setResult(found);setNotice('Completed response returned. Inspect the actual result state.');}
        else setNotice('Invocation accepted. Completion and output are not yet known.');
      }else{
        const response=await value.client.functions.invokeAsync(intent.functionId,intent.input,{idempotencyKey:intent.key,signal:run.controller!.signal});if(!current(run))return;if(response.success!==true)throw Error('RESPONSE');showExecution(checkedExecution(response.data.execution,value,intent.functionId));setNotice('Asynchronous invocation accepted. Refresh status explicitly.');
      }
      if(current(run)){invokeIntent.current=null;unknownInvocation.current=false;setRetryInvoke(false);setPreviousUnknown(false);setAllowNew(false);newAcknowledged.current=false;}
    // A decoder may reject after admission; status alone does not locate dispatch.
    }catch(cause){if(current(run)){setError(safeError(cause));unknownInvocation.current=true;setRetryInvoke(true);setNotice('Invocation outcome is unconfirmed. Admission is not inferred; retry retains the same request intent.');}}finally{finish(run);}
  }
  function invoke(mode:'sync'|'async'){
    const value=workSession();if(!value||busyNow.current||invokeIntent.current!==null&&unknownInvocation.current||unknownInvocation.current&&!newAcknowledged.current)return;
    const id=uuid(draft.current.functionId);if(!id){setError({message:'Enter a nonzero hyphenated function UUID.'});return;}
    try{const intent:InvokeIntent={mode,functionId:id,input:parseInput(draft.current.input),key:crypto.randomUUID(),session:value,auth:value.auth};invokeIntent.current=intent;void performInvoke(intent);}catch{setError({message:'Enter scalar-valid finite JSON up to 256 KiB and depth 32, with safe integer values.'});}
  }
  async function read(kind:'status'|'result'){
    const value=workSession(),row=executionNow.current;if(!value||!row||busyNow.current)return;
    const id=uuid(draft.current.functionId);if(!id)return;
    const run=begin(kind,value);if(!run)return;setNotice('Waiting for an explicit read response.');
    try{if(kind==='status'){const response=await value.client.functions.getExecution(row.id,{signal:run.controller!.signal});if(!current(run))return;if(response.success!==true)throw Error('RESPONSE');showExecution(checkedExecution(response.data,value,id,row.id));setNotice('Execution status refreshed. No automatic polling is enabled.');}else{const response=await value.client.functions.getResult<FunctionJsonValue>(row.id,{signal:run.controller!.signal});if(!current(run))return;if(response.success!==true)throw Error('RESPONSE');const found=checkedResult(response.data,row.id);if(terminal.has(row.state)&&found.state!==row.state)throw Error('RESULT_STATE');learnTerminalFact(row.id,found.state);setResult(found);setNotice('Result returned. The execution status above is its last separate response.');}}catch(cause){if(current(run)){setError(safeError(cause));setNotice('Read did not return current data. No state or result is inferred.');}}finally{finish(run);}
  }
  async function performCancel(intent:CancelIntent){
    const value=workSession();if(!value||value!==intent.session||value.auth!==intent.auth||busyNow.current)return;
    if(cancellationBlocked(intent.executionId))return;
    const id=uuid(draft.current.functionId);if(!id)return;const run=begin('cancel',value);if(!run)return;setRetryCancel(false);setNotice('Waiting for the explicit cancellation response; cancellation is not inferred.');
    try{const response=await value.client.functions.cancelExecution(intent.executionId,intent.reason,{idempotencyKey:intent.key,signal:run.controller!.signal});if(!current(run))return;if(response.success!==true)throw Error('RESPONSE');const row=checkedExecution(response.data,value,id,intent.executionId);showExecution(row);cancelIntent.current=null;unknownCancellation.current=false;setConfirmCancel(false);cancellationConfirmed.current=false;setNotice(terminal.has(row.state)?'The server returned a terminal execution state.':row.cancel_requested?'Server cancellation requested; the execution is not yet terminal.':'The server returned the execution without a cancellation-requested flag.');}catch(cause){if(current(run)){setError(safeError(cause));unknownCancellation.current=true;setRetryCancel(true);setNotice('Cancellation outcome is unconfirmed. Retry retains the same cancellation intent.');}}finally{finish(run);}
  }
  function cancel(){const value=workSession(),row=executionNow.current;if(!value||!row||busyNow.current)return;if(cancellationBlocked(row.id)||terminal.has(row.state)||!cancellationConfirmed.current||unknownCancellation.current)return;const text=draft.current.reason;if(!validString(text,200)){setError({message:'Use a cancellation reason of at most 200 Unicode characters.'});return;}try{const intent:CancelIntent={executionId:row.id,reason:text,key:crypto.randomUUID(),session:value,auth:value.auth};cancelIntent.current=intent;void performCancel(intent);}catch{setError({message:'The cancellation intent could not be created.'});}}
  function stopWaiting(){
    const run=active.current;if(!run?.controller)return;run.controller.abort();sequence.current++;active.current=null;busyNow.current=false;setBusy(false);setError(null);
    if(run.kind==='invoke'){unknownInvocation.current=true;setRetryInvoke(true);setNotice('Stopped waiting locally. The invocation outcome is unknown; no server cancellation was sent.');}
    else if(run.kind==='cancel'){unknownCancellation.current=true;setRetryCancel(true);setNotice('Stopped waiting locally. The server cancellation outcome is unknown.');}
    else setNotice('Stopped waiting for the read. No server cancellation was sent.');
  }
  const canInvoke=authenticated&&!busy&&!retryInvoke&&(!previousUnknown||allowNew);
  return <main style={{maxWidth:840,margin:'auto',padding:24,lineHeight:1.5}}><h1>Superso Functions application client</h1><p>Explicit nonproduction SDK actions only. Browser, live service and isolated runtime acceptance remain pending.</p>
    <section aria-label="Application connection"><h2>Application connection</h2>{targets.length===0&&<p>No approved nonproduction target is configured. Connection is disabled.</p>}<form onSubmit={configure}><fieldset disabled={busy} style={{display:'grid',gap:12}}><legend>Approved target and application key</legend><label>Approved nonproduction target<select required value={targetId} onChange={e=>{if(busyNow.current)return;const next=e.target.value;retire('Target changed. Configure explicitly.');connection.current.targetId=next;setTargetId(next);}}><option value="">Select target</option>{targets.map(t=><option key={t.id} value={t.id}>{t.label} · {t.stage}</option>)}</select></label>{selected&&<p>API base: {selected.baseUrl}<br/>Project: {selected.projectId}<br/>Logical environment: {selected.environment}</p>}<label>Application API key<input type="password" autoComplete="off" required maxLength={4096} value={apiKey} onChange={e=>{if(busyNow.current)return;const text=e.target.value;retire('Key draft changed. Configure explicitly.');connection.current.apiKey=text;setApiKey(text);}}/></label><button type="submit" disabled={!selected||!apiKey}>Use configuration</button></fieldset></form><p>{configured?'Application client configured in current memory.':'Not configured.'}</p><button type="button" onClick={()=>retire('Disconnected locally. Any admitted server execution may continue.')} disabled={!configured&&!busy&&!apiKey&&!password&&!email}>Disconnect locally</button></section>
    <section aria-label="Application user login"><h2>Application user login</h2><form onSubmit={login}><fieldset disabled={!configured||busy}><legend>Explicit application-user login</legend><label>Email<input type="email" autoComplete="off" required maxLength={320} value={email} onChange={e=>{if(!busyNow.current){connection.current.email=e.target.value;setEmail(e.target.value);}}}/></label><label>Password<input type="password" autoComplete="off" required maxLength={4096} value={password} onChange={e=>{if(!busyNow.current){connection.current.password=e.target.value;setPassword(e.target.value);}}}/></label><button type="submit">Log in</button></fieldset></form><p>{authenticated?'Application subject authenticated.':'Application subject not authenticated.'}</p></section>
    <section aria-label="Function invocation"><h2>Function invocation</h2><fieldset disabled={!authenticated||busy}><legend>Explicit invocation draft</legend><label>Function UUID<input maxLength={36} value={functionId} onChange={e=>editWork('functionId',e.target.value)}/></label><label>JSON input<textarea rows={6} maxLength={256*1024} spellCheck={false} value={input} onChange={e=>editWork('input',e.target.value)}/></label><p>Input uses JavaScript numeric semantics. Unsafe integers are rejected, not rounded silently.</p>{previousUnknown&&<label><input type="checkbox" checked={allowNew} onChange={e=>{if(!busyNow.current){newAcknowledged.current=e.target.checked;setAllowNew(e.target.checked);}}}/>I understand an earlier request may exist and a new invocation can run again.</label>}<button type="button" disabled={!canInvoke} onClick={()=>invoke('sync')}>Invoke sync</button><button type="button" disabled={!canInvoke} onClick={()=>invoke('async')}>Invoke async</button></fieldset>{retryInvoke&&<div><button type="button" disabled={busy} onClick={()=>{const intent=invokeIntent.current;if(intent)void performInvoke(intent);}}>Retry same invocation</button><button type="button" disabled={busy} onClick={()=>{if(busyNow.current)return;invokeIntent.current=null;unknownInvocation.current=true;newAcknowledged.current=false;setRetryInvoke(false);setPreviousUnknown(true);setAllowNew(false);setError(null);setNotice('Earlier request outcome is unknown. Confirm before starting another invocation.');}}>Start a different invocation</button></div>}</section>
    <section aria-label="Execution and result"><h2>Execution and result</h2>{execution?<><p>Execution ID: {execution.id}<br/>Last execution status: {execution.state}<br/>Attempts: {execution.attempt_count}<br/>Cancellation requested: {execution.cancel_requested?'yes':'no'}</p>{knownTerminal&&uuid(knownTerminal.executionId)===uuid(execution.id)&&<p>Known terminal state: {knownTerminal.state}</p>}<button type="button" disabled={busy} onClick={()=>void read('status')}>Refresh status</button><button type="button" disabled={busy} onClick={()=>void read('result')}>Get result</button><fieldset disabled={busy||terminal.has(execution.state)||uuid(knownTerminal?.executionId)===uuid(execution.id)}><legend>Server-side cancellation</legend><label>Cancellation reason<textarea rows={2} maxLength={400} value={reason} onChange={e=>{if(busyNow.current)return;const wasUnknown=unknownCancellation.current;draft.current={...draft.current,reason:e.target.value};setReason(e.target.value);cancelIntent.current=null;unknownCancellation.current=false;setError(null);setNotice(wasUnknown?'Prior cancellation may have been accepted. Confirm a new cancellation intent for the edited reason.':'Cancellation draft changed. No new cancellation has been sent.');cancellationConfirmed.current=false;setRetryCancel(false);setConfirmCancel(false);}}/></label><label><input type="checkbox" checked={confirmCancel} onChange={e=>{if(!busyNow.current){cancellationConfirmed.current=e.target.checked;setConfirmCancel(e.target.checked);}}}/>I confirm server-side cancellation of this execution.</label><button type="button" disabled={!confirmCancel||retryCancel} onClick={cancel}>Confirm server cancellation</button></fieldset>{retryCancel&&<button type="button" disabled={busy||uuid(knownTerminal?.executionId)===uuid(execution.id)} onClick={()=>{const intent=cancelIntent.current;if(intent)void performCancel(intent);}}>Retry same cancellation</button>}</>:<p>No current execution handle. An unknown invocation outcome is not a fabricated execution ID.</p>}{result&&<div aria-label="Actual execution result"><h3>Result state: {result.state}</h3>{result.state==='succeeded'?<pre style={{whiteSpace:'pre-wrap',overflowWrap:'anywhere'}}>{outputText(result.output)}</pre>:<p style={{overflowWrap:'anywhere'}}>Execution error: {result.error.code} · {result.error.message}</p>}</div>}</section>
    <div aria-busy={busy}><p role="status" aria-live="polite">{notice}</p>{busy&&active.current?.controller&&<button type="button" onClick={stopWaiting}>Stop waiting locally</button>}{error&&<p role="alert">{error.message}{error.status!==undefined&&<> SDK status {error.status}.</>}{error.code&&<> Code {error.code}.</>}</p>}</div>
  </main>;
}
