// Trusted in-memory Axios adapters only: no listener, HTTP, Blob reads or credentials.
import assert from 'node:assert/strict';
import {mkdtemp,rm} from 'node:fs/promises';
import {createRequire} from 'node:module';
import {join,resolve} from 'node:path';
import {tmpdir} from 'node:os';
import {after,test} from 'node:test';
import {fileURLToPath,pathToFileURL} from 'node:url';
const tools=process.env.UI_TOOLS;assert.ok(tools);
const {build,stop}=createRequire(resolve(tools,'noop.js'))('esbuild');
const frontend=fileURLToPath(new URL('../../',import.meta.url));
const work=await mkdtemp(join(tmpdir(),'observed-raw-error-'));
after(async()=>{stop();await rm(work,{recursive:true,force:true});});
globalThis.localStorage={removeItem(){}};globalThis.window=new EventTarget();globalThis.fetch=()=>{throw Error('network forbidden');};
await build({stdin:{contents:`export {default as api,ApiError,requestIdForError} from './src/services/api.ts';export {tokenStore} from './src/utils/token.ts';export {AxiosError,AxiosHeaders,CanceledError} from 'axios';`,resolveDir:frontend},bundle:true,platform:'node',format:'esm',outfile:join(work,'fixture.mjs'),define:{'import.meta.env.VITE_API_URL':JSON.stringify('https://inmemory.fixture.invalid/api/v1')},banner:{js:"import{createRequire as nodeRequire}from'node:module';const require=nodeRequire(import.meta.url);"}});
const {api,ApiError,requestIdForError,tokenStore,AxiosError,AxiosHeaders,CanceledError}=await import(pathToFileURL(join(work,'fixture.mjs')));
class OpaqueBlob extends Blob{async text(){throw Error('forbidden Blob text');}async arrayBuffer(){throw Error('forbidden Blob bytes');}stream(){throw Error('forbidden Blob stream');}}
async function raw(headers={},data=new OpaqueBlob(['opaque fixture']),status=503){let original,config,response,keys;let caught;try{await api.get('/raw',{responseType:'blob',headers:{'X-Request-ID':'outgoing-only'},adapter:async c=>{config=c;response={data,status,statusText:'fixture',headers,config:c};original=new AxiosError('raw original','ERR_BAD_RESPONSE',c,undefined,response);keys=Reflect.ownKeys(original);throw original;}});}catch(e){caught=e;}return{caught,original,config,response,keys};}
test('review frozen raw error receives diagnostic without added or changed own properties',async()=>{
 const reject=api.interceptors.response.handlers[0].rejected;const response={data:new OpaqueBlob(),status:503,headers:{'X-Request-Id':'frozen-observation'},config:{}};const e=new AxiosError('unchanged','RAW',{},undefined,response);Object.freeze(e);const before=Object.getOwnPropertyDescriptors(e);await assert.rejects(reject(e),v=>v===e);assert.equal(requestIdForError(e),'frozen-observation');assert.deepEqual(Object.getOwnPropertyDescriptors(e),before);
});
test('review observed ID is removed if reused object no longer qualifies as Axios error',async()=>{
 const reject=api.interceptors.response.handlers[0].rejected;const e=new AxiosError('reused','RAW',{},undefined,{data:new OpaqueBlob(),status:500,headers:{'X-Request-Id':'old-observation'},config:{}});await assert.rejects(reject(e),v=>v===e);assert.equal(requestIdForError(e),'old-observation');Object.defineProperty(e,'isAxiosError',{value:false});await assert.rejects(reject(e),v=>v===e);assert.equal(requestIdForError(e),undefined);
});
test('review same textual ID never associates an unobserved error or alternate response identity',async()=>{
 const a=await raw({'X-Request-Id':'shared-label'}),b=await raw({'X-Request-Id':'shared-label'});assert.notEqual(a.caught,b.caught);assert.equal(requestIdForError(a.caught),'shared-label');b.response.headers={'X-Request-Id':'new-but-not-reobserved'};assert.equal(requestIdForError(b.caught),'shared-label');const spoof=Object.assign(new Error('other'),{requestId:'shared-label',response:a.response});assert.equal(requestIdForError(spoof),undefined);a.response.headers={};await assert.rejects(api.interceptors.response.handlers[0].rejected(a.caught),e=>e===a.caught);assert.equal(requestIdForError(a.caught),undefined);assert.equal(requestIdForError(b.caught),'shared-label');
});
test('review body JSON hooks are not invoked to recover diagnostic metadata from raw Blob',async()=>{
 const blob=new OpaqueBlob();Object.defineProperty(blob,'toJSON',{get(){throw Error('must not serialize opaque body');}});const result=await raw({'X-Request-Id':'header-only-observation'},blob);assert.equal(result.caught,result.original);assert.equal(result.response.data,blob);assert.equal(requestIdForError(result.caught),'header-only-observation');assert.equal(result.caught.message,'raw original');
});
