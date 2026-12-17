import { useEffect, useRef, useState } from 'react';
import { functionsWorkspaceService as svc, type FunctionsOperation } from '../../services/functions.service';
import { FunctionButton as Button, JsonValue, ResourceState, panelStyle, useResource } from './shared';

type Props={projectId:string;operation:FunctionsOperation;resourceId:string;kind:FunctionsOperation['kind'];title:string;refreshLabel:string;environment?:FunctionsOperation['environment'];focusOnReceipt?:boolean};

/** The seed is the real accepted write receipt, not a manufactured GET result.
 * No automatic polling occurs. Every explicit read has its own generation and
 * AbortSignal; a new receipt or scope retires any previous in-flight response. */
export default function OperationStatus({projectId,operation,resourceId,kind,title,refreshLabel,environment,focusOnReceipt=false}:Props){
 const identity=`${projectId}:${kind}:${resourceId}:${environment??operation.environment}:${operation.id}`;
 const visit=useRef({receipt:operation,identity,generation:0});
 if(visit.current.receipt!==operation||visit.current.identity!==identity)visit.current={receipt:operation,identity,generation:visit.current.generation+1};
 const renderVisit=visit.current;
 const [refresh,setRefresh]=useState({visit:visit.current,value:0});
 const revision=refresh.visit===visit.current?refresh.value:0;
 const scope=`${projectId}:${kind}:${resourceId}:${operation.environment}:${operation.id}:${visit.current.generation}`;
 const allowed=operation.project_id===projectId&&operation.resource_id===resourceId&&operation.kind===kind&&(!environment||operation.environment===environment);
 const heading=useRef<HTMLHeadingElement|null>(null),focused=useRef<typeof renderVisit|null>(null);
 useEffect(()=>{if(!focusOnReceipt||!allowed||visit.current!==renderVisit||focused.current===renderVisit||!heading.current?.isConnected)return;focused.current=renderVisit;heading.current.focus();},[focusOnReceipt,allowed,renderVisit]);
 const state=useResource<FunctionsOperation>(scope,async signal=>{
  if(!allowed)throw new Error('This deletion operation is unavailable in the current scope.');
  if(revision===0)return operation;
  const value=await svc.operation(projectId,operation.id,signal);
  if(!value||value.id!==operation.id||value.project_id!==projectId||value.environment!==operation.environment||value.kind!==kind||value.resource_id!==resourceId)throw new Error('This deletion operation is unavailable in the current scope.');
  return value;
 },revision);
 const reload=()=>{if(visit.current!==renderVisit)return;setRefresh(old=>({visit:renderVisit,value:old.visit===renderVisit?old.value+1:1}));};
 return <section className="ss-card" style={panelStyle}><h2 ref={heading} tabIndex={-1} style={{margin:0,fontSize:'var(--text-lg)'}}>{title}</h2><p>{revision===0?'Accepted operation metadata. Refresh to check its current state.':'Operation metadata from the requested refresh. No automatic polling is active.'}</p><Button variant="secondary" onClick={reload}>{refreshLabel}</Button><ResourceState state={state} retry={reload}>{state.data&&<><p role="status">Operation {state.data.id} · {state.data.state}</p><JsonValue value={state.data} label={title}/></>}</ResourceState></section>;
}
