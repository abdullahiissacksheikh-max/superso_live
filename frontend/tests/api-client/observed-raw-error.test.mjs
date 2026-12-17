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
test('raw Blob gets actual response diagnostic without replacing or mutating the error/body/config',async()=>{
 const v=await raw({'X-Request-Id':'actual-raw-id'});assert.equal(v.caught,v.original);assert.equal(v.caught.response,v.response);assert.equal(v.caught.config,v.config);assert.equal(v.caught.response.data instanceof OpaqueBlob,true);assert.equal(v.caught.response.status,503);assert.equal(v.caught.message,'raw original');assert.deepEqual(Reflect.ownKeys(v.caught),v.keys);assert.equal(Object.hasOwn(v.caught,'requestId'),false);assert.equal(requestIdForError(v.caught),'actual-raw-id');assert.equal(v.caught.requestId,undefined);
});
test('header snapshot is detached from subsequent header mutation and absent on a clone',async()=>{
 const v=await raw(new AxiosHeaders({'X-Request-Id':'observed-before'}));v.response.headers.set('X-Request-Id','changed-later');assert.equal(requestIdForError(v.caught),'observed-before');assert.equal(requestIdForError({...v.caught}),undefined);assert.equal(requestIdForError(new Error(v.caught.message)),undefined);
});
test('raw HTML/null/unknown envelopes use only visible response headers',async()=>{
 for(const data of [undefined,null,'<html>private body</html>',{unexpected:true,request_id:'body-spoof'}]){const v=await raw({'x-ReQuEsT-iD':'header'},data);assert.equal(v.caught,v.original);assert.equal(requestIdForError(v.caught),'header');}
 const v=await raw({}, {request_id:'body-only',details:{request_id:'nested'}});assert.equal(requestIdForError(v.caught),undefined);
});
test('missing/malformed/ambiguous raw response metadata is omitted',async()=>{
 for(const id of ['',false,['one','two'],'x'.repeat(129),'é'.repeat(65),'\ud800','x\u202ey','x\u2028y','   ']){const v=await raw({'X-Request-Id':id});assert.equal(v.caught,v.original);assert.equal(requestIdForError(v.caught),undefined);}
 const reject=api.interceptors.response.handlers[0].rejected;
 for(const headers of [{'X-Request-Id':'one','x-request-id':'two'},{'X-Request-Id':['one','two']},{'X-Request-Id':42}]){const e=new AxiosError('raw','RAW',{},undefined,{data:new OpaqueBlob(),status:500,headers,config:{}});await assert.rejects(reject(e),v=>v===e);assert.equal(requestIdForError(e),undefined);}
});
test('same error identity is cleared before no-ID, malformed, no-response and wrapped observations',async()=>{
 const reject=api.interceptors.response.handlers[0].rejected;
 const e=new AxiosError('reused','RAW',{},undefined,{data:new OpaqueBlob(),status:500,headers:{'X-Request-Id':'first'},config:{}});
 await assert.rejects(reject(e),v=>v===e);assert.equal(requestIdForError(e),'first');e.response.headers={};await assert.rejects(reject(e),v=>v===e);assert.equal(requestIdForError(e),undefined);
 e.response.headers={'X-Request-Id':'second'};await assert.rejects(reject(e),v=>v===e);assert.equal(requestIdForError(e),'second');e.response.headers={'X-Request-Id':'x'.repeat(129)};await assert.rejects(reject(e),v=>v===e);assert.equal(requestIdForError(e),undefined);
 e.response.headers={'X-Request-Id':'third'};await assert.rejects(reject(e),v=>v===e);delete e.response;await assert.rejects(reject(e),v=>v===e);assert.equal(requestIdForError(e),undefined);
 e.response={data:new OpaqueBlob(),status:500,headers:{'X-Request-Id':'old-raw'},config:{}};await assert.rejects(reject(e),v=>v===e);e.response.data={error:{message:'wrapped',code:'WRAPPED'}};e.response.headers={'X-Request-Id':'new-wrapped'};await assert.rejects(reject(e),v=>v instanceof ApiError&&requestIdForError(v)==='new-wrapped');assert.equal(requestIdForError(e),undefined);
});
test('lookalike properties/request headers/accessors never supply a diagnostic',()=>{
 for(const value of [null,undefined,1,'request-id',()=>{}, {requestId:'spoof',request_id:'spoof'},Object.assign(new Error('plain'),{requestId:'spoof',response:{headers:{'X-Request-Id':'spoof'}}})])assert.equal(requestIdForError(value),undefined);
 const unknown=Object.create(null);for(const key of ['requestId','request_id','headers','response','details','toString','toJSON'])Object.defineProperty(unknown,key,{get(){throw Error('getter read');}});assert.equal(requestIdForError(unknown),undefined);
 const e=new ApiError('safe','CODE',500,'valid');assert.equal(requestIdForError(e),'valid');e.requestId='\u202ebad';assert.equal(requestIdForError(e),undefined);
});
test('no-response network/timeout/cancel/ordinary failures preserve identity without outgoing-ID fallback',async()=>{
 for(const e of [new AxiosError('network','ERR_NETWORK'),new AxiosError('timeout','ECONNABORTED'),new CanceledError('cancel'),new Error('ordinary')]){await assert.rejects(api.get('/offline',{headers:{'X-Request-Id':'outgoing'},adapter:async()=>{throw e;}}),v=>v===e);assert.equal(requestIdForError(e),undefined);}
});
test('raw 401 preserves auth event/token clearing and raw identity; login stays event-exempt',async()=>{
 let expired=0;const listener=()=>expired++;window.addEventListener('superso:auth-expired',listener);try{tokenStore.set('synthetic');const v=await raw({'X-Request-Id':'raw401'},new OpaqueBlob(),401);assert.equal(v.caught,v.original);assert.equal(requestIdForError(v.caught),'raw401');assert.equal(tokenStore.get(),null);assert.equal(expired,1);tokenStore.set('synthetic');let e;await assert.rejects(api.get('/admin/login',{adapter:async config=>{e=new AxiosError('login','RAW',config,undefined,{data:new OpaqueBlob(),status:401,headers:{'X-Request-Id':'login'},config});throw e;}}),v=>v===e);assert.equal(expired,1);assert.equal(tokenStore.get(),null);}finally{tokenStore.clear();window.removeEventListener('superso:auth-expired',listener);}
});
test('optional raw header access failure cannot replace the rejection or retain its prior snapshot',async()=>{
 const reject=api.interceptors.response.handlers[0].rejected;const e=new AxiosError('original','RAW',{},undefined,{data:new OpaqueBlob(),status:500,headers:{'X-Request-Id':'old'},config:{}});await assert.rejects(reject(e),v=>v===e);const headers={};Object.defineProperty(headers,'X-Request-Id',{enumerable:true,get(){throw Error('header lookup failed');}});e.response.headers=headers;await assert.rejects(reject(e),v=>v===e);assert.equal(requestIdForError(e),undefined);
});
test('exact valid UTF8 byte bounds remain byte-preserving for raw response diagnostics',async()=>{
 for(const id of ['x'.repeat(128),'é'.repeat(64),'😀'.repeat(32),'  label  ','e\u0301'])assert.equal(requestIdForError((await raw({'X-Request-Id':id})).caught),id==='  label  '?'label':id);
 const reject=api.interceptors.response.handlers[0].rejected;const e=new AxiosError('raw','RAW',{},undefined,{data:new OpaqueBlob(),status:500,headers:{'X-Request-Id':'  label  '},config:{}});await assert.rejects(reject(e),v=>v===e);assert.equal(requestIdForError(e),'  label  ');
 // Axios normalizes an adapter numeric header to an actual visible string.
 assert.equal(requestIdForError((await raw({'X-Request-Id':42})).caught),'42');
});
