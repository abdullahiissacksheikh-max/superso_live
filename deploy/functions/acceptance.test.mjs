import test from 'node:test';
import assert from 'node:assert/strict';
import {createHash, randomUUID} from 'node:crypto';
import {qualify} from './acceptance.mjs';
for (const variant of ['valid','poll','nil','replay','scope','challenge','failed','production']) {
 test(variant,async()=>{
   const [project,fn,deployment]=Array.from({length:3},()=>randomUUID());
   const id=variant==='nil'?'00000000-0000-0000-0000-000000000000':randomUUID();
   const challenge='1'.repeat(64);
   const ids=[project,fn,deployment,id];
   let key, calls=0;
   const client={functions:{
     async invokeAsync(f,input,opts){
       calls++;
       key??=opts.idempotencyKey;
       assert.equal(key,opts.idempotencyKey);
       assert.equal(f,fn);
       assert.equal(input.challenge,challenge);
       return {data:{execution:{id:variant==='replay'&&calls>1?randomUUID():id,environment:'development',
         project_id:variant==='scope'?randomUUID():project,function_id:fn,deployment_id:deployment,
         state:variant==='poll'?'queued':variant==='failed'?'failed':'succeeded',attempt_count:1}}};
     },
     async getExecution(e){assert.equal(e,id);return {data:{id,environment:'development',project_id:project,function_id:fn,deployment_id:deployment,state:'succeeded',attempt_count:1}}},
     async getResult(){
       const digest=createHash('sha256').update(['superso.fixture.v1',challenge,...ids].join('|')).digest('hex');
       return {data:{execution_id:id,state:'succeeded',output:{ids,digest:variant==='challenge'?'bad':digest}}};
     }
   }};
   const receipt=qualify({client,stage:variant==='production'?'production':'staging',project,fn,deployment,challenge});
   if(variant==='valid'||variant==='poll'){
     assert.equal((await receipt).vmEvidence,'required');
     assert.equal(calls,2);
   }else await assert.rejects(receipt);
   if(variant==='production')assert.equal(calls,0);
 });
}

import {deployFixture} from './acceptance.mjs';
for (const variant of ['fresh','old','vars','generation','foreign','disabled','mismatched','unsafe','bad-source','production']) {
 test('owner '+variant,async()=>{
   const [project,fn,source,build,version,artifact,config,dep,key]=Array.from({length:9},()=>randomUUID());
   const runtime='node-test';
   const archive=new Blob(['synthetic']);
   const sha256=createHash('sha256').update('synthetic').digest('hex');
   const scope={project_id:project,environment:'development'};
   const base={...scope,function_id:fn};
   const draft={...scope,id:fn,runtime_id:runtime,generation:variant==='old'?1:0,enabled:false,state:'draft',active_deployment_id:null};
   const stored={...base,id:source,sha256,state:'validated'};
   const configuration={environment_variables:variant==='vars'?{MODE:'fixture'}:{},secrets:[],grants:[],
     limits:{memory_mib:256,cpu_millis:500,deadline_seconds:30,tmp_mib:32},
     retry_policy:{mode:'none',max_attempts:1,side_effects:'none'},
     invocation_policy:{mode:'server',allowed_key_ids:[key],max_per_minute:10}};
   const deployment={...base,id:dep,version_id:version,configuration_id:config};
   let active=false,created=false;
   const owner={
     create(){created=true;return draft},
     get(){return active?{...draft,enabled:true,generation:1,state:'enabled',active_deployment_id:dep}:
       {...draft,generation:variant==='generation'?1:0}}
   };
   const work={
     runtime:()=>({id:runtime,status:variant==='disabled'?'disabled':'qualified',language:'javascript',
       arch:'amd64',os:'linux',protocol:'superso.functions/1'}),
     uploadSource:()=>stored,validateSource:()=>({valid:true}),source:()=>stored,
     createBuild:()=>({...base,id:build,source_id:source,version_id:version,state:'succeeded'}),
     version:()=>({...base,id:version,project_id:variant==='foreign'?randomUUID():project,
       build_id:build,artifact_id:artifact,runtime_id:runtime,sha256}),
     createConfiguration:()=>({...base,id:config,...configuration,grants:variant==='unsafe'?[{}]:[]}),
     prepareDeployment:()=>({...deployment,version_id:variant==='mismatched'?randomUUID():version,state:'ready'}),
     activateDeployment(p,f,d,g){
       assert.deepEqual([p,f,d,g],[project,fn,dep,0]);
       active=true;return {...deployment,state:'active'};
     }
   };
   const receipt=deployFixture({stage:variant==='production'?'production':'development',project,runtime,
     name:'acceptance',archive,sourceSHA256:variant==='bad-source'?'0'.repeat(64):sha256,configuration,
     functionsService:owner,functionsWorkspaceService:work});
   if(variant==='fresh')assert.equal((await receipt).deployment,dep);
   else await assert.rejects(receipt);
   assert.equal(active,variant==='fresh');
   if(['production','disabled','bad-source','vars'].includes(variant))assert.equal(created,false);
 });
}

import {generateKeyPairSync,sign} from 'node:crypto';
import {verifyMeasuredExecution} from './acceptance.mjs';
test('measured SDK execution requires independently pinned deployment and lease',async()=>{
  const {privateKey,publicKey}=generateKeyPairSync('ed25519');
  const now=Math.floor(Date.now()/1000);
  const sha='1'.repeat(64);
  const s={VMID:randomUUID(),ImageSHA256:sha,ApplicationSHA256:sha,SourceID:randomUUID(),
    Stage:'staging',Certificate:sha,Pool:'execution',Runtime:'node-v1',Binding:sha,
    Deployment:randomUUID(),ProjectID:randomUUID(),FunctionID:randomUUID(),JobID:randomUUID(),LeaseID:randomUUID(),
    BuildID:randomUUID(),ApplicationDeployment:randomUUID(),ExecutionID:randomUUID(),AttemptID:randomUUID(),
    Generation:1,Issued:now,Expires:now+120,Measurements:{Allocation:{MemoryMiB:256,CPUMillis:500,MaxDurationMS:30000},
      DurationMS:40,CPUMS:10,PeakMemoryBytes:4096,ColdStartMS:4}};
  const evidence={
    deployment:{declaredStage:s.Stage,project:s.ProjectID,fn:s.FunctionID,source:s.SourceID,build:s.BuildID,
      artifactSHA256:sha,deployment:s.ApplicationDeployment},
    receipt:{declaredStage:s.Stage,execution:s.ExecutionID,output:{ids:[s.ProjectID,s.FunctionID,s.ApplicationDeployment,s.ExecutionID],digest:sha}},
    expected:{stage:s.Stage,runtime:s.Runtime,authorityDeployment:s.Deployment,certificateSHA256:sha,physicalSHA256:sha,
      job:s.JobID,lease:s.LeaseID,attempt:s.AttemptID,generation:1,imageSHA256:sha,
      launcherPublicKey:publicKey.export({format:'jwk'}).x.replaceAll('-','+').replaceAll('_','/')+'='},
    observation:{Stop:s,Signature:sign(null,Buffer.from('superso.functions.launcher-stop/1\0'+JSON.stringify(s)),privateKey).toString('base64')}
  };
  const verified=await verifyMeasuredExecution(evidence);
  assert.equal(verified.observedStop,true);
  assert.equal(verified.logsComplete,false);
  for(const mutate of [v=>v.expected.stage='production',v=>v.expected.attempt=randomUUID(),
    v=>v.expected.physicalSHA256='0'.repeat(64),v=>v.deployment.build=randomUUID(),v=>v.receipt.execution=randomUUID(),
    v=>v.observation.Stop.VMID=randomUUID(),v=>v.observation.Stop.Measurements.CPUMS++]) {
    const altered=structuredClone(evidence);mutate(altered);
    await assert.rejects(verifyMeasuredExecution(altered));
  }
});
