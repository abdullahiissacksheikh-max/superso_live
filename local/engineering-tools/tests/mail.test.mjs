import test from 'node:test';import assert from 'node:assert/strict';
import { MailHarness, doctor, liveClient } from '../mailslurp.mjs';
const id='11111111-1111-4111-8111-111111111111', emailId='22222222-2222-4222-8222-222222222222';
function fixture(){let time=100000,deleted=0,polls=0,body='Your code: 001234',previews=[],detail;
 const client={createInboxWithOptions:async options=>({id,emailAddress:'fixture@example.invalid',expiresAt:new Date(time+options.expiresIn)}),getInbox:async()=>({id,emailAddress:'fixture@example.invalid'}),deleteInbox:async()=>{deleted++},inboxController:{getEmails:async()=>{polls++;return previews}},emailController:{getEmail:async()=>detail}};
 const h=new MailHarness(client,{now:()=>time,sleep:async ms=>{time+=ms}});
 return {h,client,now:()=>time,setTime:n=>{time=n},deleted:()=>deleted,polls:()=>polls,setBody:s=>{body=s},mail:()=>{detail={id:emailId,inboxId:id,to:['fixture@example.invalid'],from:'sender@example.invalid',subject:'Verification',createdAt:new Date(time),body};previews=[{...detail}];return detail},setPreviews:p=>{previews=p}};}
const policy={since:new Date(100000),sender:'sender@example.invalid',subject:'Verification',timeoutMs:100,intervalMs:10,maxPolls:3};
test('doctor and live factory deny unapproved calls without credential access',async()=>{assert.equal(doctor({}).liveEnabled,false);await assert.rejects(liveClient({MAILSLURP_API_KEY:'synthetic'}),/LIVE_AUTHORIZATION_REQUIRED/)});
test('create budgets, list and inbox selection are run-scoped',async()=>{let f=fixture();await f.h.create();assert.equal(f.h.list().length,1);assert.deepEqual(f.h.select(id),{id});await f.h.inbox();await assert.rejects(f.h.create(),/CREATE_BUDGET/);assert.throws(()=>f.h.select(emailId),/INBOX_NOT_OWNED/)});
test('unknown inbox cannot be read or cleaned',async()=>{let f=fixture();await assert.rejects(f.h.inbox(emailId),/INBOX_NOT_OWNED/);await assert.rejects(f.h.cleanup(emailId),/INBOX_NOT_OWNED/);assert.equal(f.deleted(),0)});
test('matching fresh code consumed in memory preserving leading zero',async()=>{let f=fixture();await f.h.create();f.mail();let consumed;const result=await f.h.otp(policy,async code=>{consumed=code});assert.equal(consumed,'001234');assert(!JSON.stringify(result).includes('001234'))});
test('ambiguous code rejected without consumer',async()=>{let f=fixture();await f.h.create();f.setBody('code001234 and987654');f.mail();let called=false;await assert.rejects(f.h.otp(policy,()=>{called=true}),/AMBIGUOUS_CODE/);assert.equal(called,false)});
test('ambiguous messages rejected',async()=>{let f=fixture();await f.h.create();const m=f.mail();f.setPreviews([m,m]);await assert.rejects(f.h.otp(policy,()=>{}),/AMBIGUOUS_MESSAGES/)});
test('wrong recipient and foreign inbox message rejected',async()=>{for(const change of [{to:['other@example.invalid']},{inboxId:emailId}]){let f=fixture();await f.h.create();Object.assign(f.mail(),change);await assert.rejects(f.h.otp(policy,()=>{}),/MESSAGE_CORRELATION/)}});
test('stale message never extracted, bounded poll count',async()=>{let f=fixture();await f.h.create();const m=f.mail();m.createdAt=new Date(99000);f.setPreviews([m]);await assert.rejects(f.h.otp(policy,()=>{}),/WAIT_EXPIRED/);assert.equal(f.polls(),3)});
test('rate limit stops without blind retry or code',async()=>{let f=fixture();await f.h.create();f.client.inboxController.getEmails=async()=>{throw {status:429}};await assert.rejects(f.h.otp(policy,()=>{}),/QUOTA_429_STOP/)});
test('expired inbox cannot poll but owned cleanup allowed',async()=>{let f=fixture();await f.h.create();f.setTime(100000+86400000);await assert.rejects(f.h.otp(policy,()=>{}),/INBOX_EXPIRED/);await f.h.cleanup();assert.equal(f.deleted(),1);assert.equal(f.h.list().length,0)});
test('failed create uses quota and no automatic fallback',async()=>{let f=fixture();f.client.createInboxWithOptions=async()=>{throw Error('sensitive error')};await assert.rejects(f.h.create(),/PROVIDER_REQUEST_FAILED/);await assert.rejects(f.h.create(),/CREATE_BUDGET/)});
test('timeout bounds unresponsive provider request',async()=>{let f=fixture();f.client.createInboxWithOptions=()=>new Promise(()=>{});const h=new MailHarness(f.client,{requestMs:5});await assert.rejects(h.create(),/REQUEST_TIMEOUT/)});
test('OTP requires consumer and approved bounded wait parameters',async()=>{let f=fixture();await f.h.create();await assert.rejects(f.h.otp(policy),/OTP_CONSUMER_REQUIRED/);await assert.rejects(f.h.wait({...policy,maxPolls:100}),/INVALID_WAIT_POLICY/)});

test('offline JSON plan executes create/list/inbox/wait/otp/cleanup without leaking code',async()=>{
 const {main}=await import('../mailslurp.mjs');const {Readable}=await import('node:stream');let output='',error='';
 const steps=[{command:'create'},{command:'list'},{command:'inbox'},{command:'wait',policy:{sender:'sender@example.invalid',subject:'Verification'}},{command:'otp',policy:{sender:'sender@example.invalid',subject:'Verification'}},{command:'cleanup'}];
 const status=await main(['run'],{env:{},input:Readable.from([JSON.stringify(steps)]),output:{write:s=>{output+=s}},error:{write:s=>{error+=s}}});
 assert.equal(status,0,error);const result=JSON.parse(output);assert.equal(result.mode,'synthetic');assert.equal(result.results[4].result.status,'validated-extracted');assert(!output.includes('001234'));assert(!output.includes('example.invalid'));
});
test('timed-out late successful create is cleaned without retry',async()=>{
 const {runPlan}=await import('../mailslurp.mjs');let alive=false,creates=0,deletes=0;
 const client={createInboxWithOptions:async()=>{creates++;await new Promise(r=>setTimeout(r,20));alive=true;return{id,emailAddress:'late@example.invalid',expiresAt:new Date(Date.now()+60000)}},deleteInbox:async()=>{deletes++;alive=false}};
 const h=new MailHarness(client,{requestMs:5});await assert.rejects(runPlan([{command:'create'}],h),/REQUEST_TIMEOUT/);
 await new Promise(r=>setTimeout(r,30));assert.equal(creates,1);assert.equal(deletes,1);assert.equal(alive,false);assert.equal(h.created.size,0);assert.equal(h.uncertainCreates,0);
});
test('rejected create metadata remains owned for plan cleanup',async()=>{
 const {runPlan}=await import('../mailslurp.mjs');
 for(const metadata of [{emailAddress:null,expiresAt:new Date(Date.now()+60000)},{emailAddress:'fixture@example.invalid'},{emailAddress:'fixture@example.invalid',expiresAt:new Date(Date.now()+999999999)}]){
  let deletes=0;const h=new MailHarness({createInboxWithOptions:async()=>({id,...metadata}),deleteInbox:async target=>{assert.equal(target,id);deletes++}});
  await assert.rejects(runPlan([{command:'create'}],h));assert.equal(deletes,1);assert.equal(h.created.size,0);
 }
});
test('unknown timed-out creation stays explicitly uncertain and is never retried',async()=>{
 const {runPlan}=await import('../mailslurp.mjs');let creates=0;const h=new MailHarness({createInboxWithOptions:()=>{creates++;return new Promise(()=>{})}},{requestMs:5});
 await assert.rejects(runPlan([{command:'create'}],h),/REQUEST_TIMEOUT/);assert.equal(h.uncertainCreates,1);assert.equal(creates,1);
});
