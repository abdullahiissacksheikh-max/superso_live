// First-party external candidate-package fixture, not tenant function code.
// Inputs arrive via protected stdin; credentials and HTTP payloads are never logged.
import { randomUUID } from 'node:crypto';
import { pathToFileURL } from 'node:url';
let raw='';for await (const part of process.stdin) raw+=part;
const config=JSON.parse(raw);raw='';
const { Superso }=await import(pathToFileURL(config.entrypoint));
const sdk=new Superso({baseUrl:config.baseUrl,apiKey:config.apiKey});
const call=()=>({idempotencyKey:randomUUID()});
function check(ok,label){if(!ok)throw new Error(label);}
const sync=await sdk.functions.invoke(config.functionId,{fixture:'sync'},call());
check(sync.data.kind==='completed'&&sync.data.result?.output?.fixture===true,'native synchronous result');
const asyncOptions=call();
const queued=await sdk.functions.invokeAsync(config.functionId,{fixture:'async'},asyncOptions);
const replay=await sdk.functions.invokeAsync(config.functionId,{fixture:'async'},asyncOptions);
check(replay.data.execution.id===queued.data.execution.id,'native idempotent invocation replay');
check(queued.data.kind==='accepted','native asynchronous acceptance');
let state;
for(let i=0;i<100;i++) {state=(await sdk.functions.getExecution(queued.data.execution.id)).data;if(state.state==='succeeded')break;await new Promise(r=>setTimeout(r,25));}
check(state?.state==='succeeded','native asynchronous terminal state');
const result=await sdk.functions.getResult(queued.data.execution.id);
check(result.data.state==='succeeded'&&result.data.output?.fixture===true,'native persisted encrypted result');
const held=await sdk.functions.invokeAsync(config.functionId,{hold:true},call());
const canceled=await sdk.functions.cancelExecution(held.data.execution.id,'candidate fixture cancellation',call());
check(canceled.data.state==='canceled'||canceled.data.cancel_requested===true,'native cancellation');
let denied=false;
try {await new Superso({baseUrl:config.baseUrl,apiKey:'invalid-synthetic-candidate-key'}).functions.getExecution(queued.data.execution.id);}catch(e){denied=e.status===401||e.statusCode===401;}
check(denied,'native invalid key denial');
let foreignDenied=false;
try {await new Superso({baseUrl:config.baseUrl,apiKey:config.foreignApiKey}).functions.getExecution(queued.data.execution.id);}catch(e){foreignDenied=e.status===404;}
check(foreignDenied,'native cross-project denial');
// Output only fixed labels/counts, never credentials, IDs, bodies or raw errors.
process.stdout.write(JSON.stringify({checks:8,scope:'local candidate artifact/native SQL+cipher with simulated physical outcomes',published:false})+'\n');
