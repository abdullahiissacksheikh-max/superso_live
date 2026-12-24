import { isAxiosError } from 'axios';
import { useCallback, useEffect, useRef, useState, type ReactNode, type ComponentProps } from 'react';
import { Link, useLocation } from 'react-router-dom';
import PlatformButton from '../ui/Button';
export function FunctionButton(props:ComponentProps<typeof PlatformButton>) {
  const label=props['aria-label']??(typeof props.children==='string'?props.children:undefined);
  return <PlatformButton {...props} aria-label={label}/>;
}
const Button=FunctionButton;
import { ApiError, requestIdForError } from '../../services/api';
import type { FunctionPage, FunctionsLogPage } from '../../services/functions.service';

export const panelStyle = { padding: 'clamp(16px, 3vw, 24px)', display: 'grid', gap: 16, minWidth: 0 };
export const rowStyle = { display: 'flex', flexWrap: 'wrap' as const, gap: 12, alignItems: 'center' };
// Guidance for the owner-route error codes the backend emits (control/http.go
// and its per-plane mappers). The server text is kept as a reference suffix.
export const FUNCTIONS_UNAVAILABLE_GUIDANCE = 'Functions is temporarily unavailable for this request. The server has not yet confirmed something it depends on, such as runtime qualification, worker readiness, deployment readiness review or secret custody. Try again later. If this continues, contact the platform operator.';
export const FUNCTIONS_NOT_ENABLED_GUIDANCE = 'Functions is not enabled on this server. Contact the platform operator.';
export const FUNCTIONS_UNREACHABLE_GUIDANCE = 'Cannot reach the Functions service. Check your connection, then reconnect.';
function serverReference(error: ApiError): string {
  return ` (Server response: ${error.code ? error.code + ': ' : ''}${error.message})`;
}
// Axios errors without a JSON body: only no-response failures and Axios' own
// generic gateway message are mapped. A response object is never read here.
function transportProblem(error: unknown): string | undefined {
  if (!isAxiosError(error)) return undefined;
  if (error.code === 'ERR_NETWORK' || error.code === 'ECONNABORTED' || error.code === 'ETIMEDOUT') return FUNCTIONS_UNREACHABLE_GUIDANCE;
  const gateway = /^Request failed with status code (50[234])$/.exec(error.message);
  if (gateway) return `${FUNCTIONS_UNAVAILABLE_GUIDANCE} (HTTP ${gateway[1]})`;
  return undefined;
}
export function problem(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.status === 401) return 'Your session expired. Sign in to continue.';
    if (error.status === 403) return 'You do not have permission to access this Functions resource.';
    // An unmounted route reaches the generic router 404 ("Cannot GET …"), never a Functions NOT_FOUND.
    if (error.status === 404 && error.code === 'ERROR' && /^Cannot (GET|HEAD|POST|PUT|PATCH|DELETE) /.test(error.message)) return FUNCTIONS_NOT_ENABLED_GUIDANCE;
    if (error.status === 404) return 'This Functions resource is unavailable.';
    if (error.code === 'SERVICE_UNAVAILABLE') return FUNCTIONS_UNAVAILABLE_GUIDANCE + serverReference(error);
    if (error.code === 'RUNTIME_UNSUPPORTED') return 'This runtime is not qualified on this server. Choose a qualified runtime and try again.' + serverReference(error);
    if (error.code === 'RESULT_NOT_READY') return 'The execution result is not ready yet. Refresh after the execution reaches a final state.' + serverReference(error);
    if (error.code === 'RESULT_EXPIRED') return 'This execution result has expired under the retention policy and can no longer be read.' + serverReference(error);
    if (error.code === 'QUOTA_EXCEEDED') return 'A Functions quota or capacity limit is reached. Wait at least a minute, or reduce queued work or adjust project limits, before trying again.' + serverReference(error);
    if (error.code === 'RATE_LIMIT_EXCEEDED' || error.code === 'RATE_LIMITED') return 'Too many Functions requests. Wait at least a minute before trying again.' + serverReference(error);
    if (error.status === 409) return `${error.code ?? 'STATE_CONFLICT'}: ${error.message} Refresh and review the current revision before trying again.`;
    return `${error.code ? error.code + ': ' : ''}${error.message}`;
  }
  const transport = transportProblem(error);
  if (transport) return transport;
  if (error instanceof Error) return error.message;
  return 'The Functions service is unavailable. Reconnect and try again.';
}
/** Presentation only. Callers retain ownership of current-visit/read guards. */
export function captureProblem(error:unknown,staticFallback:string):{error:string;requestId?:string} {
  return {error:error instanceof ApiError?problem(error):transportProblem(error)??(error instanceof Error?error.message:staticFallback),requestId:requestIdForError(error)};
}
export function JsonValue({ value, label = 'API response' }: {value:unknown;label?:string}) {
  return <pre aria-label={label} tabIndex={0} style={{ margin:0, padding:12, maxHeight:400, overflow:'auto', whiteSpace:'pre-wrap', overflowWrap:'anywhere', background:'var(--bg-raised)', borderRadius:'var(--radius-md)', fontSize:'var(--text-xs)' }}>{JSON.stringify(value,null,2)}</pre>;
}
export function ErrorState({error,requestId,retry}:{error:string;requestId?:string;retry?:()=>void}) {return error ? <div role="alert"><p>{error}</p>{requestId&&<p style={{color:'var(--text-muted)',whiteSpace:'pre-wrap',overflowWrap:'anywhere'}}>Request ID: <code>{requestId}</code></p>}{error.includes('Sign in') && <Link to="/login">Sign in</Link>}{retry && <Button variant="secondary" onClick={retry}>Reconnect</Button>}</div> : null;}
/** One idempotency key per nonsecret intent, kept after transport uncertainty. */
export function useAction(scope:string,onSuccess?:()=>void) {
  const visit=useRef({scope});if(visit.current.scope!==scope)visit.current={scope};
  const renderVisit=visit.current;
  const [status,setStatus]=useState<{visit:typeof renderVisit;busy:boolean;error:string;notice:string;requestId?:string}>({visit:renderVisit,busy:false,error:'',notice:''});
  const pending=useRef<{visit:typeof renderVisit;intent:string;key:string}|null>(null);
  const running=useRef<typeof renderVisit|null>(null),alive=useRef(true);
  useEffect(()=>{alive.current=true;return()=>{alive.current=false;};},[]);
  const state=status.visit===renderVisit?status:{visit:renderVisit,busy:false,error:'',notice:''};
  const setError=useCallback((error:string)=>{if(alive.current&&visit.current===renderVisit)setStatus(old=>{const current=old.visit===renderVisit?old:{visit:renderVisit,busy:false,error:'',notice:''};return {...current,error,requestId:undefined};});},[renderVisit]);
  async function run<T>(intent:string,work:(key:string)=>Promise<T>,message:string):Promise<T|undefined> {
    const requestVisit=renderVisit;
    if(!alive.current||visit.current!==requestVisit||running.current===requestVisit)return;
    running.current=requestVisit;setStatus({visit:requestVisit,busy:true,error:'',notice:''});
    if(pending.current?.visit!==requestVisit||pending.current.intent!==intent)pending.current={visit:requestVisit,intent,key:crypto.randomUUID()};
    try{const result=await work(pending.current.key);if(!alive.current||visit.current!==requestVisit)return;pending.current=null;setStatus({visit:requestVisit,busy:false,error:'',notice:message});onSuccess?.();return result;}
    catch(error){if(alive.current&&visit.current===requestVisit)setStatus({visit:requestVisit,busy:false,error:`${problem(error)} The request may have been accepted; retry the same intent or inspect its history before starting another.`,notice:'',requestId:requestIdForError(error)});}
    finally{if(running.current===requestVisit)running.current=null;}
  }
  return {...state,run,setError};
}
export function ActionStatus({action}:{action:ReturnType<typeof useAction>}) {return <><ErrorState error={action.error} requestId={action.requestId}/>{action.notice&&<p role="status">{action.notice}</p>}</>;}
export function Section({title,children}:{title:string;children:ReactNode}) {return <section className="ss-card" style={panelStyle}><h2 style={{margin:0,fontSize:'var(--text-lg)'}}>{title}</h2>{children}</section>;}
export function useResource<T>(scope:string,load:(signal:AbortSignal)=>Promise<T>,refresh=0) {
  const key=scope+':'+refresh;
  const lastSuccessful=useRef<{scope:string;time:string}|null>(null);
  const [snapshot,setSnapshot]=useState<{key:string;data:T|null;error:string;requestId?:string;loading:boolean;loadedAt:string|null}>({key,data:null,error:'',loading:true,loadedAt:null});
  useEffect(()=>{
    const controller=new AbortController();setSnapshot({key,data:null,error:'',loading:true,loadedAt:null});
    load(controller.signal).then(data=>{if(!controller.signal.aborted){const time=new Date().toISOString();lastSuccessful.current={scope,time};setSnapshot({key,data,error:'',loading:false,loadedAt:time});}}).catch(error=>{if(!controller.signal.aborted)setSnapshot({key,data:null,error:problem(error),requestId:requestIdForError(error),loading:false,loadedAt:null});});
    return()=>controller.abort();
  },[scope,refresh]);
  const state=snapshot.key===key?snapshot:{data:null,error:'',loading:true,loadedAt:null};
  return {...state,loadedAt:state.loadedAt??(lastSuccessful.current?.scope===scope?lastSuccessful.current.time:null)};
}
export function ResourceState({state,children,retry}:{state:{loading:boolean;error:string;requestId?:string;loadedAt:string|null};children:ReactNode;retry?:()=>void}) {return <div aria-busy={state.loading}>{state.loading&&<p role="status">Loading…</p>}<ErrorState error={state.error} requestId={state.requestId} retry={retry}/>{!state.loading&&!state.error&&children}{state.loadedAt&&<p style={{fontSize:'var(--text-xs)',color:'var(--text-muted)'}}>Last refreshed {new Date(state.loadedAt).toLocaleString()}. Reconnect to fetch current state.</p>}</div>;}
export function History<T extends {id:string}>({scope,title,load,render,children,refresh=0}:{scope:string;title:string;load:(cursor:string|undefined,signal:AbortSignal)=>Promise<FunctionPage<T>>;render:(item:T)=>ReactNode;children?:ReactNode;refresh?:number}) {
  const [position,setPosition]=useState<{scope:string;cursor?:string}>({scope});const cursor=position.scope===scope?position.cursor:undefined;const setCursor=(cursor:string|undefined)=>setPosition({scope,cursor});const [revision,setRevision]=useState(0);
  const state=useResource(`${scope}:${cursor??''}`,signal=>load(cursor,signal),refresh+revision);
  const firstPage=()=>{setCursor(undefined);setRevision(n=>n+1);};
  return <Section title={title}>{children}<Button variant="secondary" onClick={firstPage}>Refresh {title.toLowerCase()}</Button><ResourceState state={state} retry={firstPage}>{state.data&&<>{state.data.items.length===0&&<p>No records have been returned.</p>}<ul style={{listStyle:'none',padding:0,display:'grid',gap:12}}>{state.data.items.map(item=><li key={item.id} style={{border:'1px solid var(--border-subtle)',borderRadius:'var(--radius-md)',padding:14,minWidth:0,overflowWrap:'anywhere'}}>{render(item)}</li>)}</ul><div style={rowStyle}>{cursor&&<Button variant="secondary" onClick={()=>setCursor(undefined)}>First page</Button>}{state.data.page.has_more&&state.data.page.next_cursor&&<Button variant="secondary" onClick={()=>setCursor(state.data!.page.next_cursor!)}>Next page</Button>}</div></>}</ResourceState></Section>;
}
export function Logs({scope,load}:{scope:string;load:(cursor:string|undefined,signal:AbortSignal)=>Promise<FunctionsLogPage>}) {
  const location=useLocation(),visit=useRef({location,sequence:0});
  if(visit.current.location!==location)visit.current={location,sequence:visit.current.sequence+1};
  return <LogPages key={`${scope}:${visit.current.sequence}`} load={load}/>;
}
function LogPages({load}:{load:(cursor:string|undefined,signal:AbortSignal)=>Promise<FunctionsLogPage>}) {
  const [cursor,setCursor]=useState<string|undefined>(),[revision,setRevision]=useState(0);
  const [state,setState]=useState<{data:FunctionsLogPage|null;loading:boolean;error:string;requestId?:string;loadedAt:string|null}>({data:null,loading:true,error:'',loadedAt:null});
  const [following,setFollowing]=useState(false),[notice,setNotice]=useState('');
  const active=useRef(false),count=useRef(0),generation=useRef(0),alive=useRef(true);
  const controller=useRef<AbortController|null>(null),timer=useRef<ReturnType<typeof setTimeout>|null>(null),loader=useRef(load);loader.current=load;
  function clearTimer(){if(timer.current!==null){clearTimeout(timer.current);timer.current=null;}}
  function stop(message:string){
    active.current=false;clearTimer();generation.current++;controller.current?.abort();
    if(alive.current){setFollowing(false);setState(old=>({...old,loading:false}));setNotice(message);}
  }
  useEffect(()=>{
    alive.current=true;
    const visibility=()=>{if(document.visibilityState==='hidden')stop('Automatic refresh stopped while this page is hidden.');};
    document.addEventListener('visibilitychange',visibility);
    return()=>{alive.current=false;active.current=false;generation.current++;controller.current?.abort();clearTimer();document.removeEventListener('visibilitychange',visibility);};
  },[]);
  useEffect(()=>{
    const current=++generation.current,c=new AbortController();controller.current=c;
    const valid=()=>alive.current&&!c.signal.aborted&&generation.current===current;
    setState({data:null,loading:true,error:'',loadedAt:null});
    Promise.resolve().then(()=>{if(!valid())return;return loader.current(cursor,c.signal);}).then(data=>{
      if(!valid()||!data)return;
      setState({data,loading:false,error:'',loadedAt:new Date().toISOString()});
      if(!active.current)return;
      if(data.complete||count.current>=12||document.visibilityState==='hidden'){
        active.current=false;setFollowing(false);setNotice(data.complete?'Automatic refresh stopped: log collection is complete.':count.current>=12?'Automatic refresh stopped after 12 requests. Start again explicitly if needed.':'Automatic refresh stopped while this page is hidden.');return;
      }
      timer.current=setTimeout(()=>{timer.current=null;if(valid()&&active.current){count.current++;setRevision(n=>n+1);}},5000);
    }).catch(error=>{
      if(!valid())return;
      active.current=false;clearTimer();setFollowing(false);setNotice('Automatic refresh stopped after a read error. Reconnect explicitly.');
      setState({data:null,loading:false,...captureProblem(error,'The Functions log service is unavailable.'),loadedAt:null});
    });
    return()=>{c.abort();clearTimer();};
  },[cursor,revision]);
  function page(next:string|undefined){stop('');setCursor(next);setRevision(n=>n+1);}
  function start(){
    if(document.visibilityState==='hidden')return;
    stop('');active.current=true;count.current=1;setFollowing(true);setNotice('Automatic first-page refresh runs every five seconds, up to 12 requests.');setCursor(undefined);setRevision(n=>n+1);
  }
  return <Section title="Logs"><p>Bounded historical log pages in server order. Sequence numbers may restart on worker retries; entries are never deduplicated by sequence. Refresh retrieves the first page again. Automatic refresh replaces the first page; it does not follow the end of a stream.</p>
    <div style={rowStyle}><Button variant="secondary" onClick={()=>page(undefined)}>Refresh logs</Button>{following?<Button variant="secondary" onClick={()=>stop('Automatic refresh stopped.')}>Stop automatic log refresh</Button>:<Button variant="secondary" onClick={start}>Start bounded log refresh</Button>}</div>
    {notice&&<p role="status">{notice}</p>}<ResourceState state={state} retry={()=>page(undefined)}>{state.data&&<><p>{state.data.complete?'Log collection complete.':'Log collection remains open.'}{state.data.truncated?' Logs were truncated.':''}</p>{state.data.items.length===0?<p>No log lines recorded.</p>:<pre aria-label="Execution and worker logs" tabIndex={0} style={{maxHeight:400,overflow:'auto',whiteSpace:'pre-wrap',overflowWrap:'anywhere'}}>{state.data.items.map(line=>`${line.sequence} ${line.timestamp} [${line.severity}] ${line.source}: ${line.message}\n`).join('')}</pre>}<div style={rowStyle}>{cursor&&<Button variant="secondary" onClick={()=>page(undefined)}>First log page</Button>}{state.data.next_cursor&&<Button variant="secondary" onClick={()=>page(state.data!.next_cursor!)}>Next log page</Button>}</div></>}</ResourceState></Section>;
}
