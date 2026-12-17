// Independent trusted in-memory component/adapter cases; no browser or HTTP.
import assert from 'node:assert/strict';
import {mkdtemp,mkdir,rm} from 'node:fs/promises';
import {createRequire} from 'node:module';
import {resolve,join} from 'node:path';
import {after,test} from 'node:test';
import {fileURLToPath,pathToFileURL} from 'node:url';
const frontend=fileURLToPath(new URL('../../',import.meta.url));
const repo=fileURLToPath(new URL('../../../',import.meta.url));
const tools=process.env.UI_TOOLS;assert.ok(tools);
const{build,stop}=createRequire(resolve(tools,'noop.js'))('esbuild');
const parent=join(repo,'.run/functions/request-id-qa-fixtures');await mkdir(parent,{recursive:true,mode:0o700});const work=await mkdtemp(join(parent,'bundle-'));
after(async()=>{stop();await rm(work,{recursive:true,force:true});});
globalThis.localStorage={removeItem(){}};globalThis.window=new EventTarget();globalThis.fetch=()=>{throw new Error('Forbidden network in reviewer fixture');};
await build({stdin:{contents:`export {default as api,ApiError} from './src/services/api.ts';export {AxiosError} from 'axios';`,resolveDir:frontend},bundle:true,platform:'node',format:'esm',outfile:join(work,'review.mjs'),define:{'import.meta.env.VITE_API_URL':JSON.stringify('https://review.fixture.invalid/api/v1')},banner:{js:"import{createRequire as nodeRequire}from'node:module';const require=nodeRequire(import.meta.url);"}});
const{api,ApiError,AxiosError}=await import(pathToFileURL(join(work,'review.mjs')));
const envelope=details=>({error:{code:'REVIEW',message:'Original safe message',details}});
async function rejected(data,headers={}){let caught;try{await api.get('/review',{adapter:async config=>{throw new AxiosError('adapter','ERR_BAD_REQUEST',config,undefined,{status:400,data,headers,config});}});}catch(e){caught=e;}assert.ok(caught instanceof ApiError);return caught;}
test('review inherited details or request_id cannot supply diagnostic metadata',async()=>{const inheritedDetails=Object.assign(Object.create({details:{request_id:'inherited-details'}}),{code:'REVIEW',message:'safe'});assert.equal((await rejected({error:inheritedDetails})).requestId,undefined);assert.equal((await rejected(envelope(Object.create({request_id:'inherited-id'})))).requestId,undefined);const array=[];array.request_id='array-id';assert.equal((await rejected(envelope(array))).requestId,undefined);});
test('review valid actual header remains available when inherited body metadata is ignored',async()=>{const details=Object.create({request_id:'not-a-body-id'});assert.equal((await rejected(envelope(details),{'X-Request-Id':'actual-header'})).requestId,'actual-header');});
test('review canonically equivalent but unequal source bytes omit instead of normalizing',async()=>{assert.equal((await rejected(envelope({request_id:'é'}),{'X-Request-Id':'e\u0301'})).requestId,undefined);assert.equal((await rejected(envelope({request_id:'é'}),{'X-Request-Id':'é'})).requestId,'é');});
test('review mixed-width exact128byte IDs retained and129byte IDs rejected unchanged',async()=>{const allowed='x'.repeat(126)+'é',denied='x'.repeat(127)+'é';assert.equal(new TextEncoder().encode(allowed).length,128);assert.equal((await rejected(envelope({request_id:allowed}))).requestId,allowed);assert.equal((await rejected(envelope({request_id:denied}))).requestId,undefined);});
test('review plain header component denies case-colliding or array-valued ambiguity',async()=>{
 // Direct component seam is intentional: Axios otherwise normalizes maps before
 // interceptor execution. This makes no claim about retained raw network bytes.
 const reject=api.interceptors.response.handlers[0].rejected;
 for(const headers of [{'X-Request-Id':'first','x-request-id':'second'},{'X-Request-Id':['first','second']}]){
  const original=new AxiosError('fixture','ERR_BAD_REQUEST',{},undefined,{status:400,data:{error:'safe'},headers,config:{}});
  await assert.rejects(reject(original),e=>e instanceof ApiError&&e.requestId===undefined);
 }
});
