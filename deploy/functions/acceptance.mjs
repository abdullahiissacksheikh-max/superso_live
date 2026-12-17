// Caller must independently verify the authenticated SDK target against the approved
// nonproduction stage before invoking. Stage is declared only. No credentials,
// raw replies or input are included in the receipt or error text.
const randomUUID = () => globalThis.crypto.randomUUID();
async function digestHex(data) {
  const bytes = new Uint8Array(await globalThis.crypto.subtle.digest('SHA-256',data));
  return Array.from(bytes,x=>x.toString(16).padStart(2,'0')).join('');
}
function pollDelay(signal) {
  signal.throwIfAborted();
  return new Promise((resolve,reject)=>{
    const abort=()=>{ clearTimeout(timer); reject(new Error('poll timeout')); };
    const timer=setTimeout(()=>{signal.removeEventListener('abort',abort);resolve();},1000);
    signal.addEventListener('abort',abort,{once:true});
  });
}
const uuid = /^[a-f0-9]{8}-(?:[a-f0-9]{4}-){3}[a-f0-9]{12}$/;
function requireMatch(ok) {
  if (!ok) throw new Error('unverified Functions acceptance');
}
const validID = x=>typeof x==="string" && uuid.test(x) && x!=="00000000-0000-0000-0000-000000000000";
export async function qualify({client, stage, project, fn, deployment, challenge}) {
  try {
    requireMatch(['development','staging'].includes(stage) &&
      [project,fn,deployment].every(validID) &&
      typeof challenge==='string' && /^[0-9a-f]{64}$/.test(challenge));
    const signal = AbortSignal.timeout(360000);
    const sdk = client.functions;
    const key = randomUUID();
    const invoke = async () => (await sdk.invokeAsync(fn,{challenge},{signal,idempotencyKey:key})).data.execution;
    let execution = await invoke();
    const id = execution.id;
    const scope = row => requireMatch(row.id===id && validID(id) && row.project_id===project &&
      row.function_id===fn && row.deployment_id===deployment && row.environment==='development');
    scope(execution);
    scope(await invoke());
    while (['queued','leased','running','retry_wait'].includes(execution.state)) {
      await pollDelay(signal);
      execution = (await sdk.getExecution(id,{signal})).data;
      scope(execution);
    }
    requireMatch(execution.state==='succeeded' && execution.attempt_count>=1);
    const data = (await sdk.getResult(id,{signal})).data;
    const ids = [project,fn,deployment,id];
    const digest = await digestHex(new TextEncoder().encode(['superso.fixture.v1',challenge,...ids].join('|')));
    requireMatch(data.state==='succeeded' && data.execution_id===id &&
      Object.keys(data.output).sort().join(',')==='digest,ids' &&
      JSON.stringify(data.output.ids)===JSON.stringify(ids) && data.output.digest===digest);
    return {declaredStage:stage,execution:id,output:{ids,digest},attempts:execution.attempt_count,
      logsIncomplete:execution.logs_incomplete??null,vmEvidence:'required'};
  } catch {
    throw new Error('Functions acceptance failed. Inspect scoped operator records.');
  }
}

// The owner harness must provide the two project-scoped dashboard services,
// independently approved for an isolated nonproduction target. Never pass
// application credentials here. Only a fresh draft is eligible for activation.
export async function deployFixture({functionsService:owner,functionsWorkspaceService:work,
  stage,project,runtime,name,archive,sourceSHA256,configuration}) {
  try {
    requireMatch(['development','staging'].includes(stage) && validID(project) &&
      /^[0-9a-f]{64}$/.test(sourceSHA256) && archive.size>0 && archive.size<=65536 &&
      await digestHex(await archive.arrayBuffer())===sourceSHA256 &&
      Object.keys(configuration.environment_variables).length===0 && configuration.secrets.length===0 && configuration.grants.length===0 &&
      configuration.invocation_policy.mode==='server' &&
      configuration.invocation_policy.allowed_key_ids.length===1 &&
      validID(configuration.invocation_policy.allowed_key_ids[0]));
    const rt=await work.runtime(project,runtime);
    requireMatch(rt.id===runtime && rt.status==='qualified' && rt.language==='javascript' &&
      rt.os==='linux' && rt.arch==='amd64' && rt.protocol==='superso.functions/1');
    const draft=await owner.create(project,{name,runtime_id:runtime},randomUUID());
    const fn=draft.id;
    const scoped=(v,id)=>{
      requireMatch(validID(v.id) && v.project_id===project && v.environment==='development' &&
        (id===undefined||v.id===id));
      return v;
    };
    const child=(v,id)=>{
      requireMatch(v.function_id===fn);
      return scoped(v,id);
    };
    scoped(draft);
    requireMatch(draft.state==='draft' && draft.runtime_id===runtime && draft.enabled===false &&
      draft.active_deployment_id===null && draft.generation===0);
    const manifest={runtime_id:runtime,protocol:rt.protocol,entry_point:'handler.mjs',
      dependency_manifest:'package.json',lockfile:'package-lock.json'};
    const source=child(await work.uploadSource(project,fn,archive,manifest,sourceSHA256,randomUUID()));
    requireMatch(source.sha256===sourceSHA256);
    const valid=await work.validateSource(project,fn,source.id,randomUUID());
    requireMatch(valid.valid===true);
    const stored=child(await work.source(project,fn,source.id),source.id);
    requireMatch(stored.state==='validated' && stored.sha256===sourceSHA256);
    const poll=async (v,waiting,read)=>{
      const signal=AbortSignal.timeout(360000);
      while(waiting.includes(v.state)){
        await pollDelay(signal);
        v=child(await read(v.id,signal),v.id);
      }
      return v;
    };
    const build=await poll(child(await work.createBuild(project,fn,source.id,randomUUID())),
      ['queued','leased','running','retry_wait'],(id,s)=>work.build(project,fn,id,s));
    requireMatch(build.state==='succeeded' && build.source_id===source.id && validID(build.version_id));
    const version=child(await work.version(project,fn,build.version_id),build.version_id);
    requireMatch(version.build_id===build.id && version.runtime_id===runtime &&
      validID(version.artifact_id) && /^[0-9a-f]{64}$/.test(version.sha256));
    const cfg=child(await work.createConfiguration(project,fn,configuration,randomUUID()));
    requireMatch(Object.keys(cfg.environment_variables).length===0 && cfg.secrets.length===0 && cfg.grants.length===0 &&
      cfg.invocation_policy.mode==='server' && cfg.invocation_policy.allowed_key_ids.length===1 &&
      cfg.invocation_policy.allowed_key_ids[0]===configuration.invocation_policy.allowed_key_ids[0]);
    const dep=await poll(child(await work.prepareDeployment(project,fn,version.id,cfg.id,randomUUID())),
      ['preparing'],(id,s)=>work.deployment(project,fn,id,s));
    requireMatch(dep.state==='ready' && dep.version_id===version.id && dep.configuration_id===cfg.id);
    const current=scoped(await owner.get(project,fn),fn);
    requireMatch(current.state==='draft' && current.enabled===false && current.active_deployment_id===null &&
      current.generation===draft.generation && current.runtime_id===runtime);
    const active=child(await work.activateDeployment(project,fn,dep.id,current.generation,randomUUID()),dep.id);
    requireMatch(active.state==='active' && active.version_id===version.id && active.configuration_id===cfg.id);
    const live=scoped(await owner.get(project,fn),fn);
    requireMatch(live.enabled===true && live.state==='enabled' && live.active_deployment_id===dep.id &&
      live.generation===draft.generation+1);
    return {declaredStage:stage,project,fn,source:source.id,build:build.id,version:version.id,
      artifact:version.artifact_id,artifactSHA256:version.sha256,configuration:cfg.id,deployment:dep.id};
  } catch {
    throw new Error('Fixture deployment unverified. Reconcile the draft and deployment before retry.');
  }
}

// Run offline in the operator harness immediately after qualify(). Trust pins
// and the durable execution-attempt projection must be obtained independently.
// The launcher's signature covers teardown and counters, never guest success.
export async function verifyMeasuredExecution({deployment,receipt,observation,expected}) {
  try {
    const {Stop:s,Signature}=observation;
    const ids=receipt.output.ids;
    const hex64=x=>typeof x==='string' && /^[0-9a-f]{64}$/.test(x);
    const now=Math.floor(Date.now()/1000);
    requireMatch(['development','staging'].includes(expected.stage) &&
      expected.stage===deployment.declaredStage && expected.stage===receipt.declaredStage && expected.stage===s.Stage &&
      [s.Deployment,s.ProjectID,s.FunctionID,s.JobID,s.LeaseID,s.BuildID,s.SourceID,s.VMID,
        s.ApplicationDeployment,s.ExecutionID,s.AttemptID].every(validID) &&
      s.Pool==='execution' && expected.runtime===s.Runtime && /^[a-z][a-z0-9.-]{2,79}$/.test(s.Runtime) &&
      s.Deployment===expected.authorityDeployment && s.Certificate===expected.certificateSHA256 &&
      s.Binding===expected.physicalSHA256 && s.JobID===expected.job && s.LeaseID===expected.lease &&
      s.AttemptID===expected.attempt && s.Generation===expected.generation && Number.isSafeInteger(s.Generation) && s.Generation>0 &&
      s.SourceID===deployment.source && s.BuildID===deployment.build &&
      s.ProjectID===deployment.project && s.FunctionID===deployment.fn &&
      s.ApplicationDeployment===deployment.deployment && s.ExecutionID===receipt.execution &&
      s.ApplicationSHA256===deployment.artifactSHA256 && s.ImageSHA256===expected.imageSHA256 &&
      [s.Binding,s.Certificate,s.ApplicationSHA256,s.ImageSHA256,receipt.output.digest].every(hex64) &&
      JSON.stringify(ids)===JSON.stringify([s.ProjectID,s.FunctionID,s.ApplicationDeployment,s.ExecutionID]) &&
      Number.isSafeInteger(s.Issued) && Number.isSafeInteger(s.Expires) &&
      s.Issued<=now && s.Issued>=now-300 && s.Expires>now && s.Expires<=s.Issued+300);
    const m=s.Measurements,a=m.Allocation;
    requireMatch([a.MemoryMiB,a.CPUMillis,a.MaxDurationMS,m.DurationMS,m.CPUMS,m.PeakMemoryBytes,m.ColdStartMS]
      .every(x=>Number.isSafeInteger(x)&&x>=0) && a.MemoryMiB===256 && a.CPUMillis===500 &&
      a.MaxDurationMS===30000 && m.DurationMS>0 && m.DurationMS<=a.MaxDurationMS &&
      m.ColdStartMS<=m.DurationMS && m.CPUMS<=m.DurationMS/2 && m.PeakMemoryBytes>0 &&
      m.PeakMemoryBytes<=a.MemoryMiB*1048576);
    const decode=value=>Uint8Array.from(atob(value),c=>c.charCodeAt(0));
    const pin=decode(expected.launcherPublicKey);
    requireMatch(pin.length===32 && pin.some(x=>x!==0));
    const key=await globalThis.crypto.subtle.importKey('raw',pin,'Ed25519',false,['verify']);
    const message=new TextEncoder().encode('superso.functions.launcher-stop/1\0'+JSON.stringify(s));
    requireMatch(await globalThis.crypto.subtle.verify('Ed25519',key,decode(Signature),message));
    return {execution:s.ExecutionID,attempt:s.AttemptID,vm:s.VMID,observedStop:true,
      logsComplete:receipt.logsIncomplete===false,remaining:'Verify signed image qualification, outcome and accounting independently'};
  } catch {
    throw new Error('Measured Functions execution unverified.');
  }
}
