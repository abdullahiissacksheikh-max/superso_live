import { useState } from 'react';
import { Link, useParams, useOutletContext } from 'react-router-dom';
import type { Project } from '../../../types/project.types';
import Button from '../../../components/ui/Button';
import { JsonValue, ResourceState, Section, useResource } from '../../../components/functions/shared';
import { functionsService } from '../../../services/functions.service';
import { SourcesPanel, BuildsPanel, VersionsPanel, DeploymentsPanel } from './panels/LifecyclePanels';
import { RunPanel, ExecutionsPanel, ExecutionDetailPanel } from './panels/ExecutionPanels';
import { ConfigurationPanel, SecretsPanel } from './panels/ConfigurationPanels';
import { TriggersPanel, SchedulePanel, MetricsPanel, LimitsPanel, AuditPanel, SettingsPanel } from './panels/OperationsPanels';
const tabs=[['','Overview'],['source','Source'],['builds','Builds'],['versions','Versions'],['deployments','Deployments'],['run','Run'],['executions','Executions'],['triggers','Triggers'],['configuration','Configuration'],['configuration/permissions','Permissions'],['configuration/secrets','Secrets'],['metrics','Metrics'],['limits','Limits and retention'],['audit','Audit'],['settings','Settings']];
export default function FunctionsWorkspace() {
  const {id:projectId,functionId,'*':path=''}=useParams<{id:string;functionId:string;'*':string}>();
  const [refresh,setRefresh]=useState(0);
  const parent=useOutletContext<{project:Pick<Project,'id'|'environment'>|null}|undefined>();
  const state=useResource(`${projectId}:${functionId}`,signal=>functionsService.get(projectId!,functionId!,signal),refresh);
  if(!projectId||!functionId)return <Section title="Functions"><p>Choose a project function.</p></Section>;
  const root=`/dashboard/projects/${projectId}/functions/${functionId}`;
  const segments=path.split('/');
  function content(){if(!state.data)return null;const value=state.data;
    if(parent?.project && (parent.project.id!==projectId || parent.project.environment!==value.environment))return <Section title="Verify project environment"><div role="alert"><p>This function belongs to {value.environment}. The current project context does not match. Reload the project before making changes.</p><Button variant="secondary" onClick={()=>window.location.reload()}>Reload project</Button></div></Section>;
    const props={projectId:projectId!,value,changed:()=>setRefresh(n=>n+1)};
    if(path==='')return <Section title="Function overview"><p>{value.description}</p><p>State {value.state} · environment {value.environment} · generation {value.generation}</p><p>Runtime {value.runtime_id}</p><p>Active deployment {value.active_deployment_id??'None'}</p><div style={{display:'flex',gap:12,flexWrap:'wrap'}}><Link to={root+'/source'}>Upload or edit source</Link><Link to={root+'/versions'}>Inspect immutable versions</Link><Link to={root+'/deployments'}>Deployment history</Link></div><JsonValue value={value} label="Function metadata"/></Section>;
    if(path==='source')return <SourcesPanel {...props}/>;
    if(path==='builds')return <BuildsPanel {...props}/>;
    if(path==='versions')return <VersionsPanel {...props}/>;
    if(path==='deployments')return <DeploymentsPanel {...props}/>;
    if(path==='run')return <RunPanel {...props}/>;
    if(path==='executions')return <ExecutionsPanel {...props}/>;
    if(segments[0]==='executions'&&segments[1]&&(segments.length===2||(segments.length===3&&segments[2]==='logs')))return <ExecutionDetailPanel {...props} executionId={segments[1]} logsOnly={segments[2]==='logs'}/>;
    if(path==='configuration'||path==='configuration/permissions')return <ConfigurationPanel {...props} section={segments[1]}/>;
    if(path==='configuration/secrets')return <SecretsPanel projectId={projectId!}/>;
    if(path==='triggers')return <TriggersPanel {...props}/>;
    if(segments[0]==='triggers'&&segments[1]&&segments[2]==='schedule'&&segments.length===3)return <SchedulePanel {...props} triggerId={segments[1]}/>;
    if(path==='metrics')return <MetricsPanel projectId={projectId!} functionId={functionId}/>;
    if(path==='limits')return <LimitsPanel {...props}/>;
    if(path==='audit')return <AuditPanel projectId={projectId!}/>;
    if(path==='settings')return <SettingsPanel {...props}/>;
    return <Section title="Page unavailable"><p>This Functions workflow does not exist.</p><Link to={root}>Return to function overview</Link></Section>;
  }
  return <div className="ss-page" style={{minWidth:0,display:'grid',gap:20}}><header><Link to={`/dashboard/projects/${projectId}/functions`}>Back to Functions</Link><h1>{state.data?.name??'Function workspace'}</h1>{state.data&&<p>{state.data.environment} · {state.data.state}</p>}<Button variant="secondary" disabled={state.loading} onClick={()=>setRefresh(n=>n+1)}>Refresh function</Button></header>
    <nav aria-label="Function workflow" style={{display:'flex',flexWrap:'wrap',gap:8,paddingBottom:12,borderBottom:'1px solid var(--border-subtle)'}}>{tabs.map(([slug,label])=><Link key={slug} to={root+(slug?'/'+slug:'')} aria-current={path===slug?'page':undefined} style={{padding:'8px 10px',borderRadius:'var(--radius-md)',background:path===slug?'var(--bg-raised)':'transparent',color:'var(--text-primary)',textDecoration:'none',fontSize:'var(--text-sm)'}}>{label}</Link>)}</nav>
    <ResourceState state={state} retry={()=>setRefresh(n=>n+1)}><div key={`${projectId}:${functionId}:${path}`} style={{display:'grid',gap:20,minWidth:0}}>{content()}</div></ResourceState>
  </div>;
}
export function FunctionsProjectPanel({panel}:{panel:'audit'|'secrets'|'metrics'}) {
  const {id}=useParams<{id:string}>();if(!id)return null;
  return <div className="ss-page" style={{display:'grid',gap:20,minWidth:0}}><Link to={`/dashboard/projects/${id}/functions`}>Back to Functions</Link><h1>Project Functions {panel}</h1>{panel==='audit'?<AuditPanel key={id} projectId={id}/>:panel==='secrets'?<SecretsPanel key={id} projectId={id}/>:<MetricsPanel key={id} projectId={id}/>}</div>;
}
