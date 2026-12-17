import React from 'react';
import { App, type ApprovedTarget } from './App';
import { createRoot } from 'react-dom/client';
import { Superso, SupersoError } from 'supersosdk';

// The injected client must be configured with a nonproduction application key.
// Candidate compile verification supplies no credentials and issues no requests.
export async function verifyFunctions(superso: Superso, functionId: string, email: string, password: string) {
  const login = await superso.auth.login({email, password});
  superso.setAccessToken(login.data.access_token);
  try {
    const sync = await superso.functions.invoke<{hello:string}>(functionId, {name:'Ada'}, {idempotencyKey:crypto.randomUUID()});
    const async = await superso.functions.invokeAsync(functionId, {name:'Ada'}, {idempotencyKey:crypto.randomUUID()});
    const execution = await superso.functions.getExecution(async.data.execution.id);
    const canceled = await superso.functions.cancelExecution(execution.data.id,'candidate verification',{idempotencyKey:crypto.randomUUID()});
    const terminal = ['succeeded','failed','timed_out','canceled','dead_letter'].includes(canceled.data.state);
    const result = terminal ? await superso.functions.getResult(canceled.data.id) : undefined;
    return {sync:sync.data,execution:execution.data,canceled:canceled.data,result:result?.data};
  } catch(error) {
    if(error instanceof SupersoError) return {error:{status:error.status,code:error.backendCode ?? error.code}};
    throw error;
  }
}
// Empty until an exact nonproduction target tuple is separately approved.
const approvedTargets: readonly ApprovedTarget[] = [];
createRoot(document.getElementById('root')!).render(<App approvedTargets={approvedTargets}/>);
