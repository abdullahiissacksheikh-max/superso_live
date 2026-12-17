// Trusted guest entry for both JavaScript and compiled TypeScript.
// Never launch this adapter against tenant code on an API or host machine.
import fs from 'node:fs';
import path from 'node:path';
import { pathToFileURL } from 'node:url';
const PROTOCOL='superso.functions/1', MAX_FRAME=320*1024, MAX_VALUE=256*1024;
function exact(n,fd=3) { const b=Buffer.alloc(n);let at=0;while(at<n){const got=fs.readSync(fd,b,at,n-at,null);if(!got)throw Error('frame');at+=got;}return b; }
function json(value,depth=0,parents=new Set()) {
 if(depth>32)throw Error('depth');
 if(value===null||typeof value==='boolean')return;
 if(typeof value==='string'){for(let i=0;i<value.length;i++){const c=value.charCodeAt(i);if(c>=0xd800&&c<=0xdbff){const n=value.charCodeAt(++i);if(!(n>=0xdc00&&n<=0xdfff))throw Error('unicode');}else if(c>=0xdc00&&c<=0xdfff)throw Error('unicode');}return;}
 if(typeof value==='number'&&Number.isFinite(value))return;
 if(typeof value!=='object'||parents.has(value))throw Error('json');
 const array=Array.isArray(value);if(Object.getPrototypeOf(value)!==(array?Array.prototype:Object.prototype)&&Object.getPrototypeOf(value)!==null)throw Error('prototype');
 parents.add(value);
 for(const key of Reflect.ownKeys(value)){if(array&&key==='length')continue;if(typeof key!=='string')throw Error('key');if(array&&(!/^(0|[1-9][0-9]*)$/.test(key)||Number(key)>=value.length))throw Error('array');const d=Object.getOwnPropertyDescriptor(value,key);if(!d||!('value'in d))throw Error('accessor');json(d.value,depth+1,parents);}
 if(array)for(let i=0;i<value.length;i++)if(!Object.hasOwn(value,i))throw Error('hole');
 parents.delete(value);
}
function emit(value){json(value);const b=Buffer.from(JSON.stringify(value));if(b.length>MAX_FRAME)throw Error('frame');const h=Buffer.alloc(4);h.writeUInt32BE(b.length);const all=Buffer.concat([h,b]);let at=0;while(at<all.length)at+=fs.writeSync(4,all,at,all.length-at);}
// One serialized, bounded RPC at a time. The host attaches all authority.
function call(operation_id,action,resource,input){
 if(typeof operation_id!=='string'||!/^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$/i.test(operation_id))throw Error('operation id');
 operation_id=operation_id.toLowerCase();
 const request={operation_id,action,resource,input};json(request);
 const data=Buffer.from(JSON.stringify(request));
 if(data.length>65536)throw Error('broker request');
 const frame=Buffer.alloc(4+data.length);frame.writeUInt32BE(data.length);data.copy(frame,4);
 for(let at=0;at<frame.length;){const n=fs.writeSync(5,frame,at,frame.length-at);if(!n)throw Error('broker closed');at+=n;}
 const length=exact(4,5).readUInt32BE();if(!length||length>MAX_FRAME)throw Error('broker response');
 const r=JSON.parse(new TextDecoder('utf-8',{fatal:true}).decode(exact(length,5)));
 if(r.operation_id!==operation_id||r.ok!==true)throw Error('broker unavailable');
 return r.output;
}
let response;
try {
 const n=exact(4).readUInt32BE();if(!n||n>MAX_FRAME)throw Error('frame');
 const body=exact(n);if(fs.readSync(3,Buffer.alloc(1),0,1,null)!==0)throw Error('trailing');
 const readiness=process.argv.length===3&&process.argv[2]==='--readiness';if(process.argv.length!==2&&!readiness)throw Error('mode');
 const request=JSON.parse(new TextDecoder('utf-8',{fatal:true}).decode(body));json(request);
 const allowed=readiness?['protocol','job_id','lease_id','deadline_at','input','context']:['protocol','execution_id','execution_attempt_id','lease_id','attempt','deadline_at','input','context'];
 if(!request||Object.keys(request).some(k=>!allowed.includes(k))||request.protocol!==PROTOCOL||!Object.hasOwn(request,'input')||!request.context||typeof request.context!=='object'||Array.isArray(request.context)||(!readiness&&(typeof request.execution_id!=='string'||!Number.isInteger(request.attempt)||request.attempt<1)))throw Error('request');
 if(readiness){const uuid=/^[0-9a-f]{8}-[0-9a-f]{4}-[1-8][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i;const keys=['project_id','environment','function_id','deployment_id'];if(Object.keys(request).length!==6||request.input!==null||!uuid.test(request.job_id)||!uuid.test(request.lease_id)||Object.keys(request.context).length!==4||Object.keys(request.context).some(k=>!keys.includes(k))||!['development','production'].includes(request.context.environment)||['project_id','function_id','deployment_id'].some(k=>!uuid.test(request.context[k])))throw Error('probe');}
 if(Buffer.byteLength(JSON.stringify(request.input))>MAX_VALUE)throw Error('input');
 const deadline=Date.parse(request.deadline_at);if(!Number.isFinite(deadline)||deadline<=Date.now())throw Error('deadline');
 const manifest=JSON.parse(fs.readFileSync('/app/manifest.json','utf8'));
 const entry=manifest.entry_point;
 if(typeof entry!=='string'||entry.length>200||entry.startsWith('/')||entry.includes('\\')||entry.includes(':')||path.posix.normalize(entry)!==entry||entry.split('/').some(p=>p==='..'||p===''||p==='.')||!/[.]m?js$/.test(entry))throw Error('entry');
 const resolved=fs.realpathSync('/app/'+entry);if(!resolved.startsWith('/app/'))throw Error('entry');
 const module=await import(pathToFileURL(resolved).href);if(typeof module.handler!=='function')throw Error('handler');
 if(readiness){response={protocol:PROTOCOL,output:{ready:true}};}else{
 const controller=new AbortController();const timer=setTimeout(()=>controller.abort(),Math.min(deadline-Date.now(),2147483647));
 try {const output=await module.handler(request.input,Object.freeze({...request.context,call,ai:Object.freeze({chat:(id,input)=>call(id,"ai.chat","ai/chat",input)}),execution_id:request.execution_id,execution_attempt_id:request.execution_attempt_id,deadline_at:request.deadline_at,signal:controller.signal}));json(output);if(Buffer.byteLength(JSON.stringify(output))>MAX_VALUE)throw Error('output');response={protocol:PROTOCOL,output};}
 catch {response={protocol:PROTOCOL,error:{code:'USER_ERROR',message:'Function failed.'}};}
 finally {clearTimeout(timer);}
 }
} catch {response={protocol:PROTOCOL,error:{code:'PROTOCOL_ERROR',message:'Invalid runtime request or artifact.'}};}
try {emit(response);}catch{process.exitCode=1;}
