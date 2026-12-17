import { useEffect, useRef, useState, type FormEvent } from 'react';
import { Link, useLocation } from 'react-router-dom';
import { FunctionButton as Button } from '../../../../components/functions/shared';
import Modal from '../../../../components/ui/Modal';
import { ActionStatus, ErrorState, History, JsonValue, Logs, ResourceState, Section, captureProblem, rowStyle, useAction, useResource } from '../../../../components/functions/shared';
import { functionsWorkspaceService as svc, type FunctionsExecutionFilters, type FunctionsExecutionResult, type FunctionsExecution, type FunctionsInvocationOutcome, type FunctionsJSONValue } from '../../../../services/functions.service';
import type { PanelProps } from './LifecyclePanels';
export function parseFunctionInput(text:string):FunctionsJSONValue {
  if(new TextEncoder().encode(text).length>256*1024)throw new Error('JSON input exceeds 256 KiB.');
  const value:FunctionsJSONValue=JSON.parse(text);
  function check(v:FunctionsJSONValue,depth:number){if(depth>32)throw new Error('JSON input exceeds depth 32.');if(typeof v==='number'&&(!Number.isFinite(v)||(Number.isInteger(v)&&!Number.isSafeInteger(v))))throw new Error('Use finite JSON numbers; represent larger integers as strings.');if(v!==null&&typeof v==='object')for(const child of Object.values(v))check(child,depth+1);}
  check(value,0);return value;
}
export function RunPanel({projectId:p,value:f}:PanelProps) {
  const [input,setInput]=useState('{}'),[mode,setMode]=useState<'sync'|'async'>('sync'),[outcome,setOutcome]=useState<FunctionsInvocationOutcome|null>(null);
  const action=useAction(`${p}:${f.id}:run`);
  async function submit(e:FormEvent){e.preventDefault();try{const body=parseFunctionInput(input);const result=await action.run(JSON.stringify({input:body,mode}),key=>svc.invoke(p,f.id,body,mode,key),'Invocation returned. Inspect whether execution is accepted or completed.');if(result)setOutcome(result);}catch(error){action.setError(error instanceof Error?error.message:'Invalid JSON input.');}}
  return <Section title="Manual execution"><p>Runs the active deployment under current function policy, grants and quota. A bounded synchronous wait may return an accepted handle. Closing this page does not cancel an execution.</p><form onSubmit={submit} aria-busy={action.busy} style={{display:'grid',gap:14}}><label>JSON input<textarea className="ss-input" rows={10} maxLength={262144} spellCheck={false} value={input} disabled={action.busy} onChange={e=>setInput(e.target.value)}/></label><label>Invocation mode<select className="ss-input" value={mode} disabled={action.busy} onChange={e=>setMode(e.target.value as typeof mode)}><option value="sync">Synchronous bounded wait</option><option value="async">Asynchronous admission</option></select></label><Button type="submit" isLoading={action.busy} disabled={!f.enabled||!f.active_deployment_id}>Invoke function</Button>{(!f.enabled||!f.active_deployment_id)&&<p>Enable the function and activate a ready deployment before invoking.</p>}</form><ActionStatus action={action}/>{outcome&&<><h3>{outcome.kind==='accepted'?'Execution accepted; completion pending':'Execution completed'}</h3><Link to={`/dashboard/projects/${p}/functions/${f.id}/executions/${outcome.execution.id}`}>Inspect execution {outcome.execution.id}</Link><JsonValue value={outcome} label="Invocation outcome"/></>}</Section>;
}
type HistoryDraft = {deployment:string;from:string;to:string};
type AppliedHistoryFilters = Pick<FunctionsExecutionFilters,'deployment_id'|'from'|'to'>;
const emptyHistoryDraft:HistoryDraft={deployment:'',from:'',to:''};
function exactUTCOrder(value:string):string {
  const match=/^([0-9]{4})-([0-9]{2})-([0-9]{2})T([0-9]{2}):([0-9]{2}):([0-9]{2})(?:\.([0-9]{1,9}))?Z$/.exec(value);
  if(!match)throw new Error('Use UTC format YYYY-MM-DDTHH:mm:ss[.1–9 digits]Z for both times.');
  const [,year,month,day,hour,minute,second,fraction='']=match;
  const y=Number(year),m=Number(month),d=Number(day),leap=y%4===0&&(y%100!==0||y%400===0);
  const days=[31,leap?29:28,31,30,31,30,31,31,30,31,30,31];
  if(y<1||m<1||m>12||d<1||d>days[m-1]||Number(hour)>23||Number(minute)>59||Number(second)>59)throw new Error('Use a valid UTC calendar date and time.');
  const nanos=fraction.padEnd(9,'0');
  if(year==='9999'&&month==='12'&&day==='31'&&hour==='23'&&minute==='59'&&second==='59'&&nanos>'999999000')throw new Error('The time exceeds the supported timestamp boundary.');
  return `${year}-${month}-${day}T${hour}:${minute}:${second}.${nanos}Z`;
}
export function parseExecutionHistoryFilters(draft:HistoryDraft):AppliedHistoryFilters {
  const filters:AppliedHistoryFilters={};
  if(draft.deployment){
    if(!/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(draft.deployment)||draft.deployment==='00000000-0000-0000-0000-000000000000')throw new Error('Use a nonzero hyphenated deployment UUID.');
    filters.deployment_id=draft.deployment.toLowerCase();
  }
  if(draft.from||draft.to){
    if(!draft.from||!draft.to)throw new Error('Enter both From and To, or leave both times empty.');
    if(exactUTCOrder(draft.from)>=exactUTCOrder(draft.to))throw new Error('From must be earlier than To.');
    filters.from=draft.from;filters.to=draft.to;
  }
  return filters;
}
export function ExecutionsPanel(props:PanelProps) {
  // Remount before rendering a new tenant/function/environment, rather than
  // clearing stale filters in an effect after the first new-scope request.
  return <ExecutionHistory key={JSON.stringify([props.projectId,props.value.id,props.value.environment])} {...props}/>;
}
function ExecutionHistory({projectId:p,value:f}:PanelProps) {
  const [state,setState]=useState(''),[draft,setDraft]=useState<HistoryDraft>(emptyHistoryDraft),[error,setError]=useState('');
  const [applied,setApplied]=useState<{filters:AppliedHistoryFilters;visit:number}>({filters:{},visit:0});
  function change(field:keyof HistoryDraft,value:string){setDraft(old=>({...old,[field]:value}));setError('');}
  function apply(event:FormEvent){event.preventDefault();try{const filters=parseExecutionHistoryFilters(draft);setApplied(old=>({filters,visit:old.visit+1}));setError('');}catch(e){setError(e instanceof Error?e.message:'Invalid execution history filters.');}}
  function clear(){setDraft(emptyHistoryDraft);setApplied(old=>({filters:{},visit:old.visit+1}));setError('');}
  const scope=JSON.stringify([p,f.id,f.environment,'executions',state,applied.filters,applied.visit]);
  return <History scope={scope} title="Execution history" load={(cursor,signal)=>svc.executions(p,f.id,{cursor,...(state?{status:state}:{}),...applied.filters},signal)} render={execution=><><Link to={`/dashboard/projects/${p}/functions/${f.id}/executions/${execution.id}`}>{execution.id}</Link><p>{execution.state} · {execution.attempt_count} attempts · {execution.created_at}</p><p>Deployment {execution.deployment_id}</p>{execution.logs_incomplete&&<p>Log collection was incomplete.</p>}</>}><div style={rowStyle}><label>Execution state<select className="ss-input" value={state} onChange={e=>setState(e.target.value)}><option value="">All states</option>{['queued','leased','running','retry_wait','succeeded','failed','timed_out','canceled','dead_letter'].map(s=><option key={s}>{s}</option>)}</select></label></div>
    <form onSubmit={apply} style={{display:'grid',gap:12,minWidth:0}}>
      <label>Deployment ID<input className="ss-input" maxLength={36} value={draft.deployment} onChange={e=>change('deployment',e.target.value)}/></label>
      <label>From (UTC, inclusive)<input className="ss-input" maxLength={30} placeholder="YYYY-MM-DDTHH:mm:ss[.fraction]Z" value={draft.from} onChange={e=>change('from',e.target.value)}/></label>
      <label>To (UTC, exclusive)<input className="ss-input" maxLength={30} placeholder="YYYY-MM-DDTHH:mm:ss[.fraction]Z" value={draft.to} onChange={e=>change('to',e.target.value)}/></label>
      <p>Use UTC format YYYY-MM-DDTHH:mm:ss[.1–9 digits]Z. Both times are optional together. Deployment IDs must belong to this function.</p>
      <div style={rowStyle}><Button type="submit" variant="secondary">Apply deployment/time</Button><Button type="button" variant="secondary" onClick={clear}>Clear deployment/time</Button></div>
      {error&&<p role="alert">{error}</p>}
    </form>
    <p>Only executions matching the applied filters are listed. Times filter admission (created_at), from inclusive to exclusive.</p>
    <p style={{overflowWrap:'anywhere'}}>Applied deployment: {applied.filters.deployment_id??'All deployments'}. Admission range: {applied.filters.from?`${applied.filters.from} (inclusive) to ${applied.filters.to} (exclusive)`:'All times'}.</p>
  </History>;
}
export function ExecutionDetailPanel({projectId:p,value:f,executionId,logsOnly=false}:PanelProps&{executionId:string;logsOnly?:boolean}) {
  const [refresh,setRefresh]=useState(0),[reason,setReason]=useState(''),[retry,setRetry]=useState(false);
  const location=useLocation(),scope=JSON.stringify([p,f.id,f.environment,executionId,logsOnly,refresh]);
  const visitRef=useRef({location,scope});
  if(visitRef.current.location!==location||visitRef.current.scope!==scope)visitRef.current={location,scope};
  const visit=visitRef.current,alive=useRef(false),sequence=useRef(0);
  const active=useRef<{visit:typeof visit;sequence:number;controller:AbortController}|null>(null);
  const [read,setRead]=useState<{visit:typeof visit;busy:boolean;data?:FunctionsExecutionResult;failure?:ReturnType<typeof captureProblem>}|null>(null);
  useEffect(()=>{alive.current=true;return()=>{alive.current=false;active.current?.controller.abort();};},[]);
  useEffect(()=>()=>{if(active.current?.visit===visit)active.current.controller.abort();},[visit]);
  const result=read?.visit===visit?read:null;
  const state=useResource(`${p}:${f.id}:${executionId}`,signal=>svc.execution(p,f.id,executionId,signal),refresh);
  const action=useAction(`${p}:${f.id}:${executionId}`,()=>setRefresh(n=>n+1));
  const terminal=(e:FunctionsExecution)=>['succeeded','failed','timed_out','canceled','dead_letter'].includes(e.state);
  function uuid(value:unknown):string|null{return typeof value==='string'&&/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(value)&&value!=='00000000-0000-0000-0000-000000000000'?value.toLowerCase():null;}
  async function retrieveResult(){
    active.current?.controller.abort();
    const request={visit,sequence:++sequence.current,controller:new AbortController()};active.current=request;
    const current=()=>alive.current&&visitRef.current===visit&&active.current===request&&sequence.current===request.sequence&&!request.controller.signal.aborted;
    setRead({visit,busy:true});
    try{
      const row=state.data,project=uuid(p),fn=uuid(f.id),execution=uuid(executionId);
      if(state.loading||state.error||!row||!project||!fn||!execution||uuid(row.id)!==execution||uuid(row.project_id)!==project||uuid(row.function_id)!==fn||row.environment!==f.environment||!['development','production'].includes(f.environment)||!terminal(row))throw new Error('The current terminal execution is unavailable. Refresh execution details.');
      const value=await svc.result(p,f.id,executionId,request.controller.signal);
      if(!current())return;
      if(!value||uuid(value.execution_id)!==execution||value.state!==row.state||!['succeeded','failed','timed_out','canceled','dead_letter'].includes(value.state)||typeof value.expires_at!=='string'||(value.state==='succeeded'?!Object.prototype.hasOwnProperty.call(value,'output'):!value.error||typeof value.error.code!=='string'||typeof value.error.message!=='string'))throw new Error('The terminal result response does not match this execution.');
      setRead({visit,busy:false,data:value});
    }catch(error){if(current())setRead({visit,busy:false,failure:captureProblem(error,'The terminal result is unavailable.')});}
  }

  return <>{!logsOnly&&<Section title="Execution details"><Button variant="secondary" onClick={()=>setRefresh(n=>n+1)}>Refresh execution</Button><ResourceState state={state} retry={()=>setRefresh(n=>n+1)}>{state.data&&<><p>State {state.data.state} · {state.data.attempt_count} attempts · deadline {state.data.deadline_at}</p><JsonValue value={state.data} label="Execution metadata"/><div style={rowStyle}><Button variant="secondary" disabled={action.busy||!terminal(state.data)} onClick={()=>void retrieveResult()}>Retrieve terminal result</Button>{!terminal(state.data)&&<><label>Cancellation reason<input className="ss-input" maxLength={200} value={reason} disabled={action.busy} onChange={e=>setReason(e.target.value)}/></label><Button variant="secondary" disabled={action.busy||state.data.cancel_requested} onClick={()=>void action.run(JSON.stringify({executionId,reason}),key=>svc.cancelExecution(p,f.id,executionId,reason,key),'Server cancellation requested. Refresh until the execution reaches its final state.')}>Cancel execution</Button></>}{['failed','timed_out','canceled','dead_letter'].includes(state.data.state)&&<Button variant="secondary" onClick={()=>setRetry(true)}>Review retry</Button>}</div></>}</ResourceState><ActionStatus action={action}/>{result?.busy&&<p role="status">Loading terminal result…</p>}{result?.failure&&<ErrorState error={result.failure.error} requestId={result.failure.requestId}/>} {result?.data!==undefined&&<JsonValue value={result.data} label="Execution result"/>}</Section>}
    <Logs scope={`${p}:${f.id}:${executionId}:logs`} load={(cursor,signal)=>svc.executionLogs(p,f.id,executionId,{cursor,limit:100},signal)}/>
    <Modal isOpen={retry} onClose={()=>setRetry(false)} title="Retry execution" message="A retry may repeat external effects. Confirm you have checked the previous outcome and understand the duplicate-effect risk. This does not guarantee exactly-once delivery." confirmLabel="Acknowledge risk and retry" isLoading={action.busy} onConfirm={async()=>{const response=await action.run('retry:'+executionId,key=>svc.retryExecution(p,f.id,executionId,key),'Retry accepted. Inspect its durable execution history.');if(response)setRetry(false);}}/>
  </>;
}
