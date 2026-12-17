import test from 'node:test';import assert from 'node:assert/strict';
import { provisioningTemplate } from '../identity-policy.mjs';import { MemoryClipboard, MacOSSyntheticClipboard, copySynthetic } from '../clipboard.mjs';
const now=1700000000000;
const options=()=>({policy:{...provisioningTemplate,projectId:'synthetic-project-id',approvedBy:'synthetic-owner',expiresAt:new Date(now+900000).toISOString()},reference:{project:'Superso Live',environment:'dev',path:'/test-accounts',key:'SUPER_ADMIN_EMAIL',action:'read'},retrieve:async()=>({success:true,value:'OPS_SYNTHETIC_TEST'}),clipboard:new MemoryClipboard(),userInitiated:true,now});
test('requires explicit user initiation and never retrieves when denied',async()=>{let calls=0;const opt=options();opt.retrieve=async()=>{calls++;return{success:true,value:'OPS_SYNTHETIC_TEST'}};await assert.rejects(copySynthetic({...opt,userInitiated:false}));assert.equal(calls,0);await assert.rejects(copySynthetic({...opt,reference:{...opt.reference,environment:'prod'}}));assert.equal(calls,0);});
test('success exposes status and clear callback only',async()=>{const opt=options();const result=await copySynthetic(opt);assert.equal(result.status,'copied-synthetic');assert(!JSON.stringify(result).includes('OPS_SYNTHETIC_TEST'));assert.equal(opt.clipboard.isEmpty,false);assert.equal(await result.clear(),true);assert.equal(opt.clipboard.isEmpty,true);});
test('conditional clear preserves later user content and same-value recopy',async()=>{const opt=options();const result=await copySynthetic(opt);await opt.clipboard.writeSynthetic('OPS_SYNTHETIC_TEST');assert.equal(await result.clear(),false);assert.equal(opt.clipboard.isEmpty,false);});
test('empty nonstring multiple values failure and real-looking content are rejected before write',async()=>{for(const value of ['',undefined,null,['OPS_SYNTHETIC_A','OPS_SYNTHETIC_B'],'private-value','OPS_SYNTHETIC_\nTEST']){const opt=options();await assert.rejects(copySynthetic({...opt,retrieve:async()=>({success:true,value})}));assert.equal(opt.clipboard.isEmpty,true);}const opt=options();await assert.rejects(copySynthetic({...opt,retrieve:async()=>({success:false,value:'OPS_SYNTHETIC_PARTIAL'})}));assert.equal(opt.clipboard.isEmpty,true);});
test('retrieval timeout aborts and a late success cannot overwrite clipboard',async()=>{const opt=options();let signal;await assert.rejects(copySynthetic({...opt,timeoutMs:5,retrieve:({signal:s})=>{signal=s;return new Promise(resolve=>setTimeout(()=>resolve({success:true,value:'OPS_SYNTHETIC_LATE'}),20));}}),e=>e.code==='RETRIEVAL_TIMEOUT');await new Promise(r=>setTimeout(r,25));assert.equal(signal.aborted,true);assert.equal(opt.clipboard.isEmpty,true);});
test('raw retrieval errors never escape including value in message',async()=>{const opt=options();await assert.rejects(copySynthetic({...opt,retrieve:async()=>{throw Error('sensitive diagnostic')}}),e=>e.message==='SYNTHETIC_COPY_FAILED');assert.equal(opt.clipboard.isEmpty,true);});
test('bounds invalid timeout and unsupported adapter writes',async()=>{for(const timeoutMs of [0,5001,NaN])await assert.rejects(copySynthetic({...options(),timeoutMs}));await assert.rejects(new MemoryClipboard().writeSynthetic('not-synthetic'));});

test('macOS adapter uses fixed executable, synthetic-only input and counter clearing without pasteboard reads', async()=>{
 const calls=[]; const executor=async(...args)=>{calls.push(args);return{stdout:calls.length===1?'17\n':'preserved\n'}};
 const adapter=new MacOSSyntheticClipboard({userInitiated:true,platform:'darwin',executor});
 assert.equal(await adapter.writeSynthetic('OPS_SYNTHETIC_ADAPTER'),17);
 assert.equal(await adapter.clearIfOwned(17),false);
 for(const [exe,argv,options] of calls){assert.equal(exe,'/usr/bin/osascript');assert.deepEqual(argv.slice(0,3),['-l','JavaScript','-e']);assert.equal(options.timeout,3000);assert(!argv[3].includes('stringForType'));}
 assert(calls[1][1][3].includes('p.changeCount)===17'));
 await assert.rejects(adapter.writeSynthetic("OPS_SYNTHETIC_';INJECT"));assert.equal(calls.length,2);
});
test('macOS adapter fails closed on empty malformed counter or denied platform/initiation',async()=>{
 for(const stdout of ['', 'NaN','-1','9007199254740992']){
  const adapter=new MacOSSyntheticClipboard({userInitiated:true,platform:'darwin',executor:async()=>({stdout})});
  await assert.rejects(adapter.writeSynthetic('OPS_SYNTHETIC_TEST'),/CLIPBOARD_WRITE_FAILED/);
 }
 for(const settings of [{userInitiated:false,platform:'darwin'},{userInitiated:true,platform:'linux'}]){
  const adapter=new MacOSSyntheticClipboard({...settings,executor:async()=>assert.fail('must not execute')});
  await assert.rejects(adapter.writeSynthetic('OPS_SYNTHETIC_TEST'));await assert.rejects(adapter.clearIfOwned(1));
 }
});
