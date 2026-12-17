import {useState} from 'react';
import {useLocation} from 'react-router-dom';
import Modal from '../ui/Modal';
import {ActionStatus,FunctionButton,useAction} from './shared';
import {functionsWorkspaceService as svc} from '../../services/functions.service';
// This flag never establishes producer/scheduler qualification by itself.
const qualified=import.meta.env?.VITE_FUNCTIONS_TRIGGER_MUTATIONS==='true';
type Props={projectId:string;functionId:string;environment:string;targetId:string;kind:'trigger'|'schedule';valid:boolean;onAccepted:()=>void};
export default function TriggerRemoval(props:Props){
 const location=useLocation();
 return <RemovalVisit key={`${props.projectId}:${props.functionId}:${props.environment}:${props.kind}:${props.targetId}:${location.key}`} {...props}/>;
}
function RemovalVisit({projectId:p,functionId:f,environment,targetId:id,kind,valid,onAccepted}:Props){
 const [open,setOpen]=useState(false),[confirmation,setConfirmation]=useState('');
 const action=useAction(`${p}:${f}:${environment}:${kind}:${id}`,onAccepted);
 const permitted=qualified&&valid;
 async function remove(){
  if(!permitted||confirmation!==id||action.busy)return;
  const result=await action.run(`remove:${kind}:${id}`,async key=>{
   const receipt=kind==='trigger'?await svc.deleteTrigger(p,f,id,key):await svc.deleteSchedule(p,f,id,key);
   if(receipt?.accepted!==true)throw new Error('The server did not acknowledge removal. Inspect the current state before retrying.');
   return receipt;
  },`${kind==='trigger'?'Trigger':'Schedule'} removal accepted. Inspect refreshed history; this receipt does not confirm all in-flight work has stopped.`);
  if(result){setOpen(false);setConfirmation('');}
 }
 return <><FunctionButton variant="danger" disabled={!permitted||action.busy} onClick={()=>{if(permitted){setConfirmation('');setOpen(true);}}}>Review {kind} removal</FunctionButton>
  {!qualified&&<p>Removal requires qualified trigger and scheduling mutations for this candidate.</p>}
  <Modal isOpen={open&&permitted} onClose={()=>{if(!action.busy){setOpen(false);setConfirmation('');}}} onConfirm={()=>void remove()} title={`Remove ${kind}`} variant="danger" confirmLabel={`Confirm ${kind} removal`} confirmDisabled={!permitted||confirmation!==id} isLoading={action.busy} message={`Environment ${environment}. This disables ${kind==='trigger'?'and tombstones this trigger':'this schedule'} while preserving delivery and occurrence audit records. In-flight work may remain. Type trigger ID ${id} to acknowledge.`}>
   <label>Trigger ID acknowledgement<input className="ss-input" autoComplete="off" value={confirmation} disabled={action.busy} onChange={e=>setConfirmation(e.target.value)}/></label>
  </Modal><ActionStatus action={action}/>
 </>;
}
