import { useEffect, useRef, useState, type FormEvent } from 'react';
import { Link, useOutletContext, useParams } from 'react-router-dom';
import type { Project } from '../../../types/project.types';
import Button from '../../../components/ui/Button';
import { captureProblem } from '../../../components/functions/shared';
import { functionsService, type FunctionDefinition, type FunctionRuntime } from '../../../services/functions.service';

const panel = { padding: 'clamp(16px, 3vw, 28px)' };
export default function FunctionsOverview({createInitially=false}:{createInitially?:boolean}) {
  const { id: projectId } = useParams<{ id: string }>();
  const [items, setItems] = useState<FunctionDefinition[]>([]);
  const [runtimes, setRuntimes] = useState<FunctionRuntime[]>([]);
  const [loading, setLoading] = useState(true);
  const [failure,setFailure]=useState<ReturnType<typeof captureProblem>>({error:''});
  const error=failure.error;
  const [search, setSearch] = useState('');
  const [status, setStatus] = useState('');
  const [next, setNext] = useState<string | null>(null);
  const [refresh, setRefresh] = useState(0);
  const [showCreate, setShowCreate] = useState(createInitially);
  useEffect(()=>{setShowCreate(createInitially);},[projectId,createInitially]);
  const parent=useOutletContext<{project:Pick<Project,'id'|'name'|'environment'>|null}|undefined>();
  const scope=createScope(projectId,parent?.project);
  const signature=JSON.stringify([canonicalProjectUUID(projectId)??projectId,canonicalProjectUUID(parent?.project?.id)??parent?.project?.id,parent?.project?.environment,!!scope,createInitially]);
  const creationVisit=useRef({signature,number:0});if(creationVisit.current.signature!==signature)creationVisit.current={signature,number:creationVisit.current.number+1};
  const visit=creationVisit.current;
  const generation = useRef(0);
  const query = useRef({projectId,search,status,refresh});
  if(query.current.projectId!==projectId||query.current.search!==search||query.current.status!==status||query.current.refresh!==refresh)query.current={projectId,search,status,refresh};
  const renderQuery=query.current;
  const [listQuery,setListQuery]=useState(renderQuery);
  const loadingMore=useRef<{visit:typeof renderQuery;controller:AbortController}|null>(null);
  const currentList=listQuery===renderQuery;


  useEffect(() => {
    if (!projectId) return;
    const controller = new AbortController(); const current = ++generation.current;
    const requestQuery=renderQuery;setListQuery(requestQuery);
    setLoading(true); setFailure({error:''}); setItems([]); setNext(null);
    Promise.all([
      functionsService.list(projectId, { search, ...(status?{status}:{}), limit: 20 }, controller.signal),
      functionsService.runtimes(projectId, { limit: 100 }, controller.signal),
    ]).then(([functions, registry]) => {
      if (controller.signal.aborted || current !== generation.current || requestQuery!==query.current) return;
      setItems(functions.items); setNext(functions.page.next_cursor);
      const qualified=registry.items.filter(r=>r.status==='qualified');
      setRuntimes(qualified);
    }).catch((e: unknown) => {
      if (!controller.signal.aborted && current === generation.current && requestQuery===query.current) setFailure(captureProblem(e,'Functions service unavailable'));
    }).finally(() => { if (!controller.signal.aborted && current === generation.current && requestQuery===query.current) setLoading(false); });
    return () => {controller.abort();if(loadingMore.current?.visit===requestQuery){loadingMore.current.controller.abort();loadingMore.current=null;}};
  }, [projectId, search, status, refresh]);

  async function more() {
    if (!projectId || !next || loading || !currentList || renderQuery!==query.current || loadingMore.current) return;
    const current = generation.current,requestQuery=renderQuery,controller=new AbortController();
    const request={visit:requestQuery,controller};loadingMore.current=request;
    setLoading(true); setFailure({error:''});
    try { const page = await functionsService.list(projectId, { search, ...(status?{status}:{}), cursor: next, limit: 20 },controller.signal);
      if (controller.signal.aborted||current !== generation.current||requestQuery!==query.current) return;
      setItems((old) => [...old, ...page.items]); setNext(page.page.next_cursor);
    } catch (e) { if (!controller.signal.aborted&&current === generation.current&&requestQuery===query.current) setFailure(captureProblem(e,'Could not load functions')); }
    finally {if(loadingMore.current===request)loadingMore.current=null;if(!controller.signal.aborted&&current===generation.current&&requestQuery===query.current)setLoading(false);}
  }
  const registryCurrent=currentList&&!loading&&!error;
  return <div className="ss-page">
    <header style={{ display: 'flex', gap: 16, flexWrap: 'wrap', alignItems: 'center', justifyContent: 'space-between' }}>
      <div><h1>Functions</h1><p style={{ color: 'var(--text-secondary)' }}>Manage project functions and qualified runtimes.</p></div>
      <Button disabled={!scope || !registryCurrent || runtimes.length === 0} onClick={() => setShowCreate((v) => !v)}>Create function</Button>
    </header>
    {currentList && error && <div className="ss-card" role="alert" style={panel}><p>{error}</p>{failure.requestId&&<p style={{color:'var(--text-muted)',whiteSpace:'pre-wrap',overflowWrap:'anywhere'}}>Request ID: <code>{failure.requestId}</code></p>}<Button variant="secondary" onClick={() => setRefresh((n) => n + 1)}>Retry</Button></div>}
    <CreateDraftPanel key={visit.number} scope={scope} show={showCreate} runtimes={runtimes} registryCurrent={registryCurrent} isCurrentScope={()=>creationVisit.current===visit} isCurrentRegistry={()=>query.current===renderQuery&&currentList&&!loading&&!error} close={()=>setShowCreate(false)} created={()=>setRefresh(n=>n+1)}/>
    <section className="ss-card" style={panel} aria-label="Project functions" aria-busy={loading||!currentList}>
      <label>Search functions<input className="ss-input" type="search" maxLength={100} value={search} onChange={(e) => setSearch(e.target.value)} /></label>
      <label>Function state<select className="ss-input" value={status} onChange={e=>setStatus(e.target.value)}><option value="">All states</option>{['draft','enabled','disabled','deleting','deleted'].map(state=><option key={state} value={state}>{state}</option>)}</select></label>
      {(loading||!currentList) && <p role="status">Loading functions…</p>}
      {currentList && !loading && !error && items.length === 0 && <p>{search || status ? 'No matching functions.' : 'No functions yet.'}</p>}
      {currentList && !loading && !error && runtimes.length === 0 && <p>No qualified runtime is currently available.</p>}
      <ul style={{ paddingInlineStart: 20 }}>{(currentList?items:[]).map((f) => <li key={f.id} style={{ paddingBlock: 12, overflowWrap: 'anywhere' }}><Link to={`/dashboard/projects/${projectId}/functions/${f.id}`}>{f.name}</Link><p>{f.description}</p><span className="ss-badge ss-badge--neutral">{f.state}</span> <span>{f.runtime_id}</span></li>)}</ul>
      {currentList && next && <Button variant="secondary" disabled={loading} onClick={more}>Load more</Button>}
    </section>
  </div>;
}


type CreateScope={id:string;name:string;environment:'development'|'production'};
function canonicalProjectUUID(value:unknown):string|null{return typeof value==='string'&&/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(value)&&value!=='00000000-0000-0000-0000-000000000000'?value.toLowerCase():null;}
function createScope(route:unknown,project:Pick<Project,'id'|'name'|'environment'>|null|undefined):CreateScope|null{const id=canonicalProjectUUID(route);return id&&project&&canonicalProjectUUID(project.id)===id&&typeof project.name==='string'&&(project.environment==='development'||project.environment==='production')?{id,name:project.name,environment:project.environment}:null;}
function CreateDraftPanel({scope,show,runtimes,registryCurrent,isCurrentScope,isCurrentRegistry,close,created}:{scope:CreateScope|null;show:boolean;runtimes:FunctionRuntime[];registryCurrent:boolean;isCurrentScope:()=>boolean;isCurrentRegistry:()=>boolean;close:()=>void;created:()=>void}){
  const [name,setName]=useState(''),[description,setDescription]=useState(''),[runtime,setRuntime]=useState(''),[saving,setSaving]=useState(false),[notice,setNotice]=useState(''),[failure,setFailure]=useState<ReturnType<typeof captureProblem>>({error:''});
  const error=failure.error;
  const pending=useRef<{body:string;key:string}|null>(null),creating=useRef(false),alive=useRef(true);
  useEffect(()=>{alive.current=true;return()=>{alive.current=false;};},[]);
  useEffect(()=>{if(registryCurrent)setRuntime(old=>runtimes.some(row=>row.id===old&&row.status==='qualified')?old:runtimes.find(row=>row.status==='qualified')?.id??'');},[runtimes,registryCurrent]);
  const selected=registryCurrent&&runtime?runtimes.find(row=>row.id===runtime&&row.status==='qualified'):undefined;
  async function create(event:FormEvent){
    event.preventDefault();if(!alive.current||!isCurrentScope()||!isCurrentRegistry()||!scope||!selected||!runtime||creating.current)return;
    const body={name,description,runtime_id:selected.id},encoded=JSON.stringify(body);
    if(!pending.current||pending.current.body!==encoded)pending.current={body:encoded,key:crypto.randomUUID()};
    creating.current=true;setSaving(true);setFailure({error:''});setNotice('');
    try{const result=await functionsService.create(scope.id,body,pending.current.key);if(!alive.current||!isCurrentScope())return;pending.current=null;setName('');setDescription('');setNotice(`Created ${result.name}.`);close();created();}
    catch(e){if(alive.current&&isCurrentScope())setFailure(captureProblem(e,'Could not create function'));}
    finally{if(alive.current&&isCurrentScope()){creating.current=false;setSaving(false);}}
  }
  return <>
    {!scope&&<p role="note">Current project context is unavailable or does not match this page. Reload the project before creating a draft.</p>}
    {error&&<div className="ss-card" role="alert" style={panel}><p>{error}</p>{failure.requestId&&<p style={{color:'var(--text-muted)',whiteSpace:'pre-wrap',overflowWrap:'anywhere'}}>Request ID: <code>{failure.requestId}</code></p>}<Button variant="secondary" onClick={()=>{setFailure({error:''});created();}}>Retry</Button></div>}
    {notice&&<p role="status">{notice}</p>}
    {show&&scope&&<form className="ss-card" style={{...panel,display:'grid',gap:16,maxWidth:640}} onSubmit={create} aria-label="Create function" aria-busy={saving}>
      <p style={{overflowWrap:'anywhere'}}>Creating a draft in {scope.name} ({scope.id}) — {scope.environment}.</p>
      <label>Function name<input className="ss-input" disabled={saving} required pattern="[a-z][a-z0-9-]{0,62}" maxLength={63} value={name} onChange={e=>setName(e.target.value)}/></label>
      <label>Description<textarea className="ss-input" disabled={saving} maxLength={500} value={description} onChange={e=>setDescription(e.target.value)}/></label>
      <label>Runtime<select className="ss-input" disabled={saving||!registryCurrent} value={runtime} required onChange={e=>setRuntime(e.target.value)}>{runtimes.filter(row=>row.status==='qualified').map(row=><option key={row.id} value={row.id}>{row.language} {row.toolchain_version} · {row.arch}</option>)}</select></label>
      {selected?<section aria-label="Selected runtime registry facts" style={{minWidth:0,overflowWrap:'anywhere'}}><h2>Selected runtime</h2><dl>{[['Runtime ID',selected.id],['Language',selected.language],['Toolchain',selected.toolchain_version],['Operating system',selected.os],['Architecture',selected.arch],['Protocol',selected.protocol]].map(([label,value])=><div key={label}><dt>{label}</dt><dd style={{margin:0,overflowWrap:'anywhere'}}>{value}</dd></div>)}</dl><p>Registry status: qualified. This describes the registry entry; current build, worker availability and readiness are checked separately by the server.</p><h3>Registry capabilities</h3>{Array.isArray(selected.capabilities)&&selected.capabilities.every(value=>typeof value==='string')?selected.capabilities.length?<ul>{selected.capabilities.map((value,index)=><li key={index} style={{overflowWrap:'anywhere'}}>{value}</li>)}</ul>:<p>No capabilities listed by the registry.</p>:<p>Registry capability metadata is unavailable.</p>}</section>:<p>Choose a current qualified runtime after the registry loads.</p>}
      <div><p>Creating a function saves a draft. Open it and use Source to add an immutable source revision.</p><p>Choose entry_point, dependency_manifest and lockfile paths that exist in your archive. The source manifest uses the selected runtime_id and protocol.</p><p>Validate the runtime/manifest and source revision, then request a build. Inspect the immutable version, explicitly prepare a deployment, inspect readiness and separately activate it.</p></div>
      <div style={{display:'flex',gap:8}}><Button type="submit" aria-label="Create draft" disabled={!selected||!registryCurrent} isLoading={saving}>Create draft</Button><Button type="button" variant="secondary" disabled={saving} onClick={close}>Cancel</Button></div>
    </form>}
  </>;
}
