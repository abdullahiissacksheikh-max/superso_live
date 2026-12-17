import { useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { FunctionButton as Button, ResourceState, Section, useResource } from '../../../components/functions/shared';
import { functionsService } from '../../../services/functions.service';
import { ProjectQuotasPanel, FunctionRetentionPanel } from './panels/OperationsPanels';
export default function FunctionsProjectSettings() {
  const {id:projectId}=useParams<{id:string}>();
  return projectId?<ProjectSettingsForProject key={projectId} projectId={projectId}/>:null;
}
function ProjectSettingsForProject({projectId}:{projectId:string}) {
  const [cursor,setCursor]=useState<string|undefined>(),[selection,setSelection]=useState(''),[refresh,setRefresh]=useState(0);
  const state=useResource(`${projectId}:retention-picker:${cursor??''}`,signal=>functionsService.list(projectId,{limit:100,cursor},signal),refresh);
  const selected=state.data?.items.find(item=>item.id===selection);
  return <div className="ss-page" key={projectId} style={{display:'grid',gap:20,minWidth:0}}><Link to={`/dashboard/projects/${projectId}/functions`}>Back to Functions</Link><h1>Functions limits and retention</h1><ProjectQuotasPanel key={projectId} projectId={projectId}/><Section title="Select function retention"><p>Quotas above apply project-wide. Retention below applies only to the selected function.</p><ResourceState state={state} retry={()=>setRefresh(n=>n+1)}>{state.data&&<><label>Function<select className="ss-input" value={selection} onChange={e=>setSelection(e.target.value)}><option value="">Choose a function</option>{state.data.items.map(item=><option key={item.id} value={item.id}>{item.name} · {item.environment}</option>)}</select></label>{state.data.items.length===0&&<p>No functions returned on this page.</p>}{cursor&&<Button variant="secondary" onClick={()=>{setCursor(undefined);setSelection('');}}>First function page</Button>}{state.data.page.has_more&&state.data.page.next_cursor&&<Button variant="secondary" onClick={()=>{setCursor(state.data!.page.next_cursor!);setSelection('');}}>Next function page</Button>}</>}</ResourceState></Section>{selected&&<FunctionRetentionPanel key={selected.id} projectId={projectId} value={selected} changed={()=>setRefresh(n=>n+1)}/>}</div>;
}
