// Actual isolated API/PostgreSQL/Chrome checks; no request or secret logging/traces.
const { chromium } = require(`${process.env.UI_TOOLS}/playwright`);
const crypto = require('node:crypto');
const fs = require('node:fs');
const { execFileSync } = require('node:child_process');
const base='http://localhost:18083', ui='http://localhost:5176';
const checks=[];
function check(ok,label){if(!ok)throw Error(label);}
function pass(label){checks.push(label);console.log(`PASS ${label}`);}
function sql(query){return execFileSync('psql',['-h','/tmp','-p','5432','-d',process.env.ADMIN_ACCESS_DB,'-Atqc',query],{encoding:'utf8'}).trim();}
async function call(path,{method='GET',token,body,headers={}}={}){const r=await fetch(base+path,{method,headers:{'Content-Type':'application/json',...(token?{Authorization:`Bearer ${token}`} :{}),...headers},...(body===undefined?{}:{body:JSON.stringify(body)})});let json;try{json=await r.json();}catch{json={};}return{status:r.status,data:json.data,json,headers:r.headers};}
const pwd=()=>crypto.randomBytes(20).toString('hex');
const ownerPassword=process.env.ADMIN_ACCESS_OWNER_PASSWORD || pwd(), developerPassword=pwd(), temporary=pwd(), finalPassword=pwd();
const secrets=[ownerPassword,developerPassword,temporary,finalPassword];
const ownerEmail='acceptance_owner@example.test';
const profile={full_name:'Disposable Developer',username:'disposabledev',email:'developer@example.test',phone:'+254700000001',password:developerPassword,confirm_password:developerPassword};
async function login(email,password){return call('/api/v1/admin/login',{method:'POST',body:{email,password}});}
async function uiLogin(page,email,password){await page.goto(ui+'/login');await page.getByLabel('Email',{exact:true}).fill(email);await page.getByLabel('Password',{exact:true}).fill(password);await page.getByRole('button',{name:'Sign in',exact:true}).click();}
async function main(){
check(process.env.ADMIN_ACCESS_DISPOSABLE_ACCEPTANCE==='1'&&/^superso_admin_acceptance_\d+_\d+$/.test(process.env.ADMIN_ACCESS_DB||''),'Disposable database opt-in required');
// Bootstrap via actual offline binary. Environment contains runtime-generated credentials only.
const setupPath='/api/v1/admin/setup';
const code=process.env.SUPERSO_TEST_OWNER_CODE;
secrets.push(code);
const ownerProfile={...profile,full_name:'Disposable Owner',username:'acceptanceowner',email:ownerEmail,password:ownerPassword,confirm_password:ownerPassword,setup_code:code};
check((await call(setupPath)).data.available===true,'Setup not available before owner');
for (const body of [{...ownerProfile,setup_code:''},{...ownerProfile,setup_code:'0'.repeat(64)},{...ownerProfile,role:'super_admin'}]) {
  check((await call(setupPath,{method:'POST',body})).status>=400,'Unauthorized or role-injected setup accepted');
}
check(sql("SELECT count(*) FROM admins")==='0','Denied setup mutated accounts');
pass('configured setup opens; invalid or missing proof and injected role rejected');
if(process.env.ADMIN_ACCESS_RACE==='1'){
  sql("INSERT INTO admins(username,email,password_hash,full_name,role) VALUES('existing','existing@example.test','disposable-hash','Existing','admin')");
  check((await call(setupPath,{method:'POST',body:{...ownerProfile,email:'existing@example.test'}})).status===409,'Existing account was reused');
  check(sql("SELECT role FROM admins WHERE username='existing'")==='admin','Existing account was promoted');
  pass('valid proof cannot promote an existing developer before setup');
  const results=await Promise.all([ownerProfile,{...ownerProfile,email:'other-owner@example.test',username:'otherowner'}].map(body=>call(setupPath,{method:'POST',body})));
  check(results.map(r=>r.status).sort().join(',')==='201,409','Concurrent setup did not serialize');
  check(sql("SELECT count(*) FROM admins WHERE role='super_admin'")==='1','Concurrent setup created multiple owners');
  check(sql("SELECT count(*) FROM admin_access_audit WHERE action='super_admin_bootstrapped'")==='1','Setup audit was not atomic');
  pass('concurrent real HTTP setup: one 201, one 409, one owner, one audit record');
  sql("UPDATE admins SET role='admin' WHERE role='super_admin'");
  check((await call(setupPath)).data.available===false,'Setup reopened after disposable owner demotion');
  check((await call(setupPath,{method:'POST',body:ownerProfile})).status===409,'Audit closure did not survive owner demotion');
  pass('audit marker keeps setup closed even after disposable owner demotion');
  return;
}
const setupBrowser=await chromium.launch({channel:'chrome',headless:true});
try {
  const page=await setupBrowser.newPage();
  await page.goto(ui+'/admin/setup');
  for (const [label,value] of [['Full Name',ownerProfile.full_name],['Username',ownerProfile.username],['Email',ownerEmail],['Phone',ownerProfile.phone],['Password',ownerPassword],['Confirm Password',ownerPassword],['Owner setup code',code]]) {
    await page.getByLabel(label,{exact:true}).fill(value);
  }
  await page.getByRole('button',{name:'Create Super Admin'}).click();
  await page.waitForURL('**/login');
  check(await page.evaluate(value=>![location.href,localStorage.getItem('setup_code'),JSON.stringify(localStorage),JSON.stringify(sessionStorage)].some(s=>s?.includes(value)),code),'Setup code persisted in browser');
  await page.goto(ui+'/admin/setup');
  await page.getByText('Setup is already complete.',{exact:false}).waitFor();
  check(await page.getByLabel('Owner setup code').count()===0,'Closed setup exposed form');
} finally { await setupBrowser.close(); }
check((await call(setupPath)).data.available===false,'Setup stayed open after creation');
check((await call(setupPath,{method:'POST',body:ownerProfile})).status===409,'Setup replay accepted');
check(sql("SELECT count(*) FROM admins WHERE role='super_admin'")==='1','Unexpected owner count');
pass('real React first-run setup creates owner, redirects to login and closes permanently to replay');
const owner=await login(ownerEmail,ownerPassword);check(owner.status===200,'Bootstrapped owner login failed');const ot=owner.data.token, oid=owner.data.admin.id;
check(owner.data.admin.role==='super_admin','Owner is not superadmin');pass('new website owner authenticates through existing login API');
check((await call('/api/v1/admin/register',{method:'POST',body:profile})).status===403,'Public registration accepted');
for(const p of ['/api/v1/register','/admin/register'])check((await call(p,{method:'POST',body:profile})).status>=400,'Alternate platform registration accepted');
check(sql('SELECT count(*) FROM admins')==='1','Rejected registration created account');pass('public and alternate platform registration endpoints cannot create identities');
const routes=[['GET','/api/v1/admin/developers'],['GET','/api/v1/admin/developers/stats'],['POST','/api/v1/admin/developers']];
for(const[method,path]of routes)check((await call(path,{method,body:method==='POST'?profile:undefined})).status===401,'Anonymous Admin API access');
const created=await call('/api/v1/admin/developers',{method:'POST',token:ot,body:profile});check(created.status===201,'Super Admin developer creation failed');const did=created.data.id, dp=`/api/v1/admin/developers/${did}`;
check(created.data.role==='developer'&&created.data.status==='active','Created unsafe role/status');check(!JSON.stringify(created.json).includes(developerPassword)&&!JSON.stringify(created.json).includes('password_hash'),'Create response secret leaked');check(sql(`SELECT count(*) FROM admins WHERE id='${did}' AND role='developer' AND status='active' AND left(password_hash,4) IN ('$2a$','$2b$','$2y$')`)==='1','Created identity not persisted as bcrypt-backed website admin row');pass('Super Admin creation persists an active developer in the existing admins table and returns a safe profile');
// Explicit legacy admin fixture clones only an already-hashed disposable password.
sql(`INSERT INTO admins(username,email,password_hash,full_name,phone,role) SELECT 'legacydeveloper','legacy@example.test',password_hash,'Legacy Developer','+254700000005','admin' FROM admins WHERE id='${oid}'`);
const legacy=await login('legacy@example.test',ownerPassword);check(legacy.status===200&&legacy.data.admin.role==='admin','Legacy developer login regression');check((await call('/api/v1/projects',{token:legacy.data.token})).status===200,'Legacy developer dashboard regression');
check((await call(setupPath,{method:'POST',token:legacy.data.token,body:{...ownerProfile,email:'legacy@example.test'}})).status===409,'Setup accepted developer promotion');
check(sql("SELECT role FROM admins WHERE email='legacy@example.test'")==='admin','Setup promoted existing developer');pass('legacy developer remains compatible and cannot promote through setup');
for(const body of [{...profile,username:'uniqueuser'},{...profile,email:'unique@example.test'}])check((await call('/api/v1/admin/developers',{method:'POST',token:ot,body})).status===409,'Duplicate username/email accepted');
for(const body of [{...profile,email:'bad',username:'uniqueuser'},{...profile,confirm_password:'different',username:'uniqueuser',email:'unique@example.test'},{...profile,phone:'bad',username:'uniqueuser',email:'unique@example.test'},{...profile,role:'super_admin'}])check((await call('/api/v1/admin/developers',{method:'POST',token:ot,body})).status>=400,'Invalid creation accepted');pass('duplicate email/username, invalid fields, password mismatch and role mass assignment rejected');
let developer=await login(profile.email,developerPassword);check(developer.status===200,'Enabled developer login failed');const old=developer.data.token;
const privileged=[...routes,['GET',dp],['PUT',dp],['PUT',dp+'/status'],['DELETE',dp],['GET',dp+'/audit'],['POST',dp+'/reset-password']];
for(const[method,path]of privileged)check((await call(path,{method,token:old,body:['POST','PUT'].includes(method)?{...profile,enabled:true}:undefined})).status===403,'Developer privileged API access');
const self=await call('/api/v1/admin/profile',{method:'PUT',token:old,body:{full_name:'Self Edit',username:profile.username,phone:profile.phone,country:'Kenya',role:'super_admin',status:'active'}});
check(self.status>=400 || self.data.role==='developer','Self profile escalated');check(sql(`SELECT role FROM admins WHERE id='${did}'`)==='developer','Self escalation persisted');pass('anonymous and developer denied every Admin operation; profile role/status mass assignment ineffective');
const project=await call('/api/v1/projects',{method:'POST',token:old,body:{name:'Disposable Owned Project',environment:'development',region:'africa',color:'green',timezone:'Africa/Nairobi'}});check(project.status===201,'Developer dashboard project creation regression');const pid=project.data.id;
const edited={full_name:'Edited Developer',username:'editeddeveloper',email:'edited@example.test',phone:'+254700000003'};
check((await call(dp,{method:'PUT',token:ot,body:edited})).status===200,'Profile edit failed');check((await call(dp,{token:ot})).data.email===edited.email,'Profile edit not persisted');pass('profile allowed fields edited and persisted; Developer project/dashboard API works');
const sse=await fetch(base+`/api/v1/projects/${pid}/media/events`,{headers:{Authorization:`Bearer ${old}`},signal:AbortSignal.timeout(20000)});check(sse.status===200,'Media SSE connection failed');const reader=sse.body.getReader();check(!(await reader.read()).done,'SSE closed before disable');
check((await call(dp+'/status',{method:'PUT',token:ot,body:{enabled:false}})).status===200,'Disable failed');
const sseStart=Date.now();let ended=false;try{while(!(await reader.read()).done){}ended=true;}catch{}check(ended&&Date.now()-sseStart<19000,'Existing Media SSE did not close after disable');pass('existing authenticated Media SSE closes within19s after developer disable');
check((await login(edited.email,developerPassword)).status===403,'Disabled login accepted');
for(const path of ['/api/v1/admin/me','/api/v1/projects',`/api/v1/projects/${pid}/api-keys`,`/api/v1/projects/${pid}/database/collections`])check((await call(path,{token:old})).status>=400,'Disabled JWT accepted protected operation');
check((await call(dp+'/status',{method:'PUT',token:old,body:{enabled:true}})).status>=400,'Disabled developer reenables self');
check((await call(dp+'/status',{method:'PUT',token:ot,body:{enabled:true}})).status===200,'Enable failed');
check((await call('/api/v1/admin/me',{token:old})).status===401,'Reenable restored revoked JWT');developer=await login(edited.email,developerPassword);check(developer.status===200,'Reenabled fresh login failed');pass('disable blocks login and existing protected API JWT; self enable denied; reenable requires fresh login');
const reset=await call(dp+'/reset-password',{method:'POST',token:ot,body:{password:temporary,confirm_password:temporary}});check(reset.status===200,'Reset failed');
check((await login(edited.email,developerPassword)).status===401,'Old password still valid');check((await call('/api/v1/admin/me',{token:developer.data.token})).status===401,'Reset did not revoke old JWT');
const resetLogin=await login(edited.email,temporary);check(resetLogin.status===200&&resetLogin.data.admin.must_change_password,'Temporary login not forced change');
check((await call('/api/v1/projects',{token:resetLogin.data.token})).status===403,'Forced password change bypassed');pass('temporary reset revokes sessions/old password and gates project APIs until password change');
const browser=await chromium.launch({channel:'chrome',headless:true});const browserLogs=[];
const pageErrors = [];
try{
 const ctx=await browser.newContext({viewport:{width:1440,height:1000}});const page=await ctx.newPage();page.on('console',m=>browserLogs.push(m.text()));page.on('pageerror',e=>{ browserLogs.push(e.message); pageErrors.push(e.message); });
 await page.goto(ui+'/login');check(await page.getByRole('link',{name:/sign up/i}).count()===0,'Signup link remains');await page.goto(ui+'/register');await page.waitForURL('**/login');await page.goto(ui+'/admin');await page.waitForURL('**/login');pass('real Chrome Login has no signup, /register and anonymous /admin redirect to Login');
 await uiLogin(page,ownerEmail,ownerPassword);await page.waitForURL('**/admin');await page.reload();await page.getByRole('heading',{name:'Developer access',exact:true}).waitFor();
 const adminNav = page.getByRole('navigation', { name: 'Administration' });
 await adminNav.getByRole('link', { name: 'Developers', exact: true }).click();
 await page.waitForURL('**/admin/developers');
 await page.goBack();
 await page.waitForURL('**/admin');
 await page.goForward();
 await page.waitForURL('**/admin/developers');
 await page.goto(ui + '/unknown-router-regression-path');
 await page.waitForURL('**/admin');
 await page.getByRole('heading', { name: 'Developer access', exact: true }).waitFor();
 pass('real Chrome nested navigation, back/forward and authenticated unknown-route redirect');
 const cookies=await ctx.cookies();check(cookies.some(c=>c.httpOnly&&c.sameSite==='Strict'),'HttpOnly Strict auth cookie missing');
 const storage=await page.evaluate(()=>JSON.stringify({local:{...localStorage},session:{...sessionStorage}}));check(!storage.includes(owner.data.token)&&!storage.includes('superso_token'),'JWT stored in browser storage');pass('real Chrome owner login and reload authenticated via HttpOnly SameSiteStrict cookie, no stored JWT');
 const csrf=await ctx.request.post(base+'/api/v1/admin/developers',{headers:{Origin:'https://evil.example.test'},data:{...profile,username:'csrfdeveloper',email:'csrf@example.test'}});check(csrf.status()===403,'Foreign-origin cookie request accepted status '+csrf.status());check(sql("SELECT count(*) FROM admins WHERE email='csrf@example.test'")==='0','CSRF created identity');const missingOrigin=await ctx.request.post(base+'/api/v1/admin/developers',{data:{...profile,username:'csrfdeveloper',email:'csrf@example.test'}});check(missingOrigin.status()===403,'Missing-origin cookie write accepted');
 const deniedLogin=await ctx.request.post(base+'/api/v1/admin/login',{headers:{Origin:'https://evil.example.test'},data:{email:ownerEmail,password:ownerPassword}});check(deniedLogin.status()===403,'Foreign-origin Login accepted');
 const deniedLogout=await ctx.request.post(base+'/api/v1/admin/logout',{headers:{Origin:'https://evil.example.test'}});check(deniedLogout.status()===403,'Foreign-origin Logout accepted');check((await ctx.request.get(base+'/api/v1/admin/me')).status()===200,'Denied Logout revoked session');
 pass('foreign/missing-origin cookie mutations and foreign Login/Logout denied403 without account creation or revocation');
 // Exercise actual Admin form and lifecycle UI against the running server.
 const uiPassword=pwd();secrets.push(uiPassword);await page.goto(ui+'/admin/developers/new');
 for(const[label,value]of [['Full Name','Browser QA Developer'],['Username','browserqadev'],['Email','browserqa@example.test'],['Phone','+254700000004'],['Password',uiPassword],['Confirm Password',uiPassword]])await page.getByLabel(label,{exact:true}).fill(value);
 await page.getByRole('button',{name:'Create developer',exact:true}).click();await page.waitForURL(/\/admin\/developers\/[0-9a-f-]+$/);const uiId=page.url().split('/').pop();
 await page.getByLabel('Full Name',{exact:true}).fill('Browser QA Edited');await page.getByRole('button',{name:'Save profile',exact:true}).click();await page.getByRole('status').filter({hasText:'Developer profile saved.'}).waitFor();
 await page.getByRole('button',{name:'Disable developer',exact:true}).click();await page.getByRole('dialog').waitFor();await page.getByRole('button',{name:'Cancel',exact:true}).click();check((await call('/api/v1/admin/developers/'+uiId,{token:ot})).data.status==='active','Disable cancel mutated account');
 await page.getByRole('button',{name:'Disable developer',exact:true}).click();await page.getByRole('button',{name:'Confirm',exact:true}).click();await page.getByRole('button',{name:'Enable developer',exact:true}).waitFor();await page.reload();await page.getByRole('button',{name:'Enable developer',exact:true}).click();await page.getByRole('button',{name:'Disable developer',exact:true}).waitFor();
 await page.getByRole('button',{name:'Initiate password reset',exact:true}).click();await page.getByLabel('Temporary password',{exact:true}).fill(temporary);await page.getByLabel('Confirm temporary password',{exact:true}).fill(temporary);await page.getByRole('button',{name:'Reset password and revoke sessions',exact:true}).click();await page.getByRole('status').filter({hasText:'Password reset complete.'}).waitFor();check((await call('/api/v1/admin/developers/'+uiId,{token:ot})).data.must_change_password,'UI reset did not force password change');
 await page.getByRole('button',{name:'Deactivate developer',exact:true}).click();await page.getByRole('button',{name:'Confirm',exact:true}).click();await page.getByText('Developer deactivated. Existing access revoked.',{exact:true}).waitFor();check((await call('/api/v1/admin/developers/'+uiId,{token:ot})).data.deactivated_at,'UI deactivation not persisted');
 pass('real Chrome create/edit/disable confirmation cancel+confirm/reload/enable/password reset/deactivate confirmation all persist server state');
 await page.goto(ui+'/admin/developers');await page.getByText(edited.email,{exact:true}).waitFor();
 await page.getByRole('link',{name:edited.full_name,exact:true}).click();await page.waitForURL(`**/admin/developers/${did}`);
 await page.reload();await page.locator(`input[value="${edited.email}"]`).waitFor();
 for(const width of [1440,390]){await page.setViewportSize({width,height:900});await page.goto(ui+'/admin');await page.getByRole('heading',{name:'Developer access',exact:true}).waitFor();check(await page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth+1),'Admin overview viewport overflow');await page.goto(ui+'/admin/developers');await page.getByText(edited.email,{exact:true}).waitFor();check(await page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth+1),'Admin list viewport overflow');await page.goto(ui+`/admin/developers/${did}`);await page.locator(`input[value="${edited.email}"]`).waitFor();check(await page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth+1),'Admin detail viewport overflow');await page.screenshot({path:`/tmp/superso-admin-access-${width}.png`,fullPage:true});}
 pass('real Chrome persisted list/details and desktop1440/mobile390 Admin overview/list/detail layouts without viewport overflow');
 const dc=await browser.newContext();const devpage=await dc.newPage();await uiLogin(devpage,edited.email,temporary);await devpage.waitForURL('**/dashboard/change-password');
 await devpage.getByLabel('Current Password',{exact:true}).fill(temporary);await devpage.getByLabel(/^New Password/).fill(finalPassword);await devpage.getByLabel('Confirm New Password',{exact:true}).fill(finalPassword);await devpage.getByRole('button',{name:/change password|update password/i}).click();await devpage.waitForURL('**/dashboard');
 await devpage.goto(ui+'/dashboard');await devpage.getByText('Disposable Owned Project',{exact:true}).waitFor().catch(async e=>{await devpage.screenshot({path:'/tmp/superso-admin-access-failure.png',fullPage:true});throw Error('Developer dashboard project missing at '+new URL(devpage.url()).pathname);});await devpage.goto(ui+'/admin');await devpage.waitForURL('**/dashboard');await devpage.reload();await devpage.getByText('Disposable Owned Project',{exact:true}).waitFor().catch(async e=>{await devpage.screenshot({path:'/tmp/superso-admin-access-failure.png',fullPage:true});throw Error('Developer dashboard project missing at '+new URL(devpage.url()).pathname);});pass('real Chrome forced password change completes through existing flow; Developer dashboard/reload works; /admin role guard denies');
 await devpage.getByRole('button',{name:'New Project',exact:true}).click();
 await devpage.getByPlaceholder('My Awesome Project').fill('Disposable Browser Project');
 await devpage.getByRole('button',{name:'Create Project',exact:true}).click();
 await devpage.getByText('Disposable Browser Project',{exact:true}).waitFor();
 check(sql(`SELECT count(*) FROM projects WHERE name='Disposable Browser Project' AND developer_id='${did}'`)==='1','New Project form did not persist owned project');
 pass('unchanged Developer New Project form persists a project owned by the Admin-created developer');
 const devStorage=await devpage.evaluate(()=>JSON.stringify({local:{...localStorage},session:{...sessionStorage}}));check(secrets.every(s=>!devStorage.includes(s))&&!devStorage.includes('superso_token'),'Developer password/JWT persisted');await dc.close();
 const after=await login(edited.email,finalPassword);check(after.status===200,'Final password invalid');check((await call('/api/v1/admin/me',{token:resetLogin.data.token})).status===401,'Password change did not revoke temporary JWT');
 for(const target of ['/api/v1/admin/account',`/api/v1/admin/developers/${oid}`])check((await call(target,{method:'DELETE',token:ot})).status>=400,'Superadmin deletion permitted');check((await call(`/api/v1/admin/developers/${oid}/status`,{method:'PUT',token:ot,body:{enabled:false}})).status===403,'Superadmin disable permitted');
 const count=sql('SELECT count(*) FROM projects');check((await call(dp,{method:'DELETE',token:ot})).status===200,'Deactivation failed');check(sql('SELECT count(*) FROM projects')===count&&sql(`SELECT count(*) FROM projects WHERE id='${pid}'`)==='1','Deactivation destroyed owned/unrelated project');check((await call(dp+'/status',{method:'PUT',token:ot,body:{enabled:true}})).status===409,'Deactivated account reenabled');check((await login(edited.email,finalPassword)).status===403,'Deactivated login accepted');pass('current/last Super Admin delete+disable denied; developer deactivation preserves owned project and cannot be reenabled');
 const audit=await call(dp+'/audit',{token:ot});check(audit.status===200,'Audit retrieval failed');for(const action of ['developer_created','profile_updated','developer_disabled','developer_enabled','password_reset_initiated','password_reset_completed','developer_deactivated'])check(audit.data.some(e=>e.action===action&&e.actor_id===oid&&e.target_id===did&&e.created_at),'Missing safe audit event '+action);check((await call(dp+'/audit',{method:'DELETE',token:old})).status>=400,'Developer audit tampering');pass('required lifecycle audit actor/target/time events persisted; audit cannot be altered by developer');
 const dump=execFileSync('pg_dump',['-h','/tmp','-p','5432','-d',process.env.ADMIN_ACCESS_DB,'--data-only','--table=admins','--table=admin_access_audit'],{encoding:'utf8'});const log=fs.readFileSync(process.env.ADMIN_ACCESS_BACKEND_LOG,'utf8');check(secrets.every(s=>!dump.includes(s)&&!log.includes(s)&&!browserLogs.some(l=>l.includes(s))),'Password leaked to DB/log/console');pass('plaintext passwords absent from database/audit/backend logs/browser console');
 // Global control is distinct from individual status and project data.
 const policyPath='/api/v1/admin/developer-login';
 const active=await login('legacy@example.test',ownerPassword);
 check(active.status===200,'Active developer denied with global access ON');
 for (const method of ['GET','PUT']) {
   check((await call(policyPath,{method,token:active.data.token,body:method==='PUT'?{enabled:false}:undefined})).status===403,'Developer accessed global policy');
 }
 const disabledProfile={...profile,email:'disabled-global@example.test',username:'disabledglobal'};
 const disabled=await call('/api/v1/admin/developers',{method:'POST',token:ot,body:disabledProfile});
 check(disabled.status===201,'Disabled fixture creation failed');
 check((await call('/api/v1/admin/developers/'+disabled.data.id+'/status',{method:'PUT',token:ot,body:{enabled:false}})).status===200,'Disable fixture failed');
 sql(`INSERT INTO api_keys(project_id,name,created_by,key_prefix,key_hash) VALUES('${pid}','Disposable preservation key','${did}','test','disposable-preservation-hash')`);
 sql(`INSERT INTO db_settings(project_id) VALUES('${pid}') ON CONFLICT (project_id) DO NOTHING`);
 const snapshot=()=>sql(`SELECT md5(concat((SELECT row_to_json(p)::text FROM projects p WHERE id='${pid}'),(SELECT row_to_json(k)::text FROM api_keys k WHERE project_id='${pid}'),(SELECT row_to_json(s)::text FROM db_settings s WHERE project_id='${pid}')))`);
 const before=snapshot();
 await page.goto(ui+'/admin');
 const control=page.getByRole('switch',{name:'Developer Login Access'});
 await control.waitFor();
 check(await control.getAttribute('aria-checked')==='true','Global default is not ON');
 page.once('dialog',d=>d.dismiss());
 await control.click();
 check((await call(policyPath,{token:ot})).data.enabled===true,'Cancel changed global access');
 page.once('dialog',d=>d.accept());
 await control.click();
 await page.getByRole('status').filter({hasText:'Developer Login Access is OFF.'}).waitFor();
 await page.reload();
 await page.getByRole('switch',{name:'Developer Login Access',checked:false}).waitFor();
 check((await call('/api/v1/admin/me',{token:active.data.token})).json.error?.code==='DEVELOPER_LOGIN_DISABLED','Existing developer session survived OFF');
 check((await login('legacy@example.test',ownerPassword)).json.error?.code==='DEVELOPER_LOGIN_DISABLED','Global OFF accepted developer credentials');
 const offDeveloper=await browser.newPage();
 await uiLogin(offDeveloper,'legacy@example.test',ownerPassword);
 await offDeveloper.getByRole('alert').filter({hasText:'Developer access is temporarily disabled by the platform administrator.'}).waitFor();
 await offDeveloper.close();
 const offOwner=await browser.newPage();
 await uiLogin(offOwner,ownerEmail,ownerPassword);
 await offOwner.waitForURL('**/admin');
 await offOwner.getByRole('switch',{name:'Developer Login Access',checked:false}).waitFor();
 await offOwner.close();
 pass('React global OFF confirmation and refresh, developer login and session denied, Super Admin signs in and opens Admin while OFF');
 await control.click();
 await page.getByRole('status').filter({hasText:'Developer Login Access is ON.'}).waitFor();
 check((await login('legacy@example.test',ownerPassword)).status===200,'Global ON failed to restore active developer login');
 check((await call('/api/v1/admin/me',{token:active.data.token})).status===401,'Global ON revived revoked developer session');
 check((await login(disabledProfile.email,developerPassword)).status===403,'Global ON restored individually disabled account');
 check(snapshot()===before,'Global switch changed project, API key, or Database settings fixture');
 check(sql("SELECT count(*) FROM admin_access_audit WHERE action IN ('developer_login_disabled','developer_login_enabled')")==='2','Missing global policy audit events');
 pass('Global ON restores fresh login only, preserves disabled accounts, project/key/settings snapshots and records both changes');
 const logoutVersion=sql(`SELECT session_version FROM admins WHERE id='${oid}'`);
 await page.goto(ui+'/admin');await page.getByRole('button',{name:'Sign out',exact:true}).click();await page.waitForURL('**/login');
 check((await call('/api/v1/admin/me',{token:ot})).status===401,'Logout did not revoke prior bearer');check(!(await ctx.cookies()).some(c=>c.httpOnly&&c.value),'Logout retained auth cookie');check(Number(sql(`SELECT session_version FROM admins WHERE id='${oid}'`))>Number(logoutVersion),'Logout did not bump session version');
 await page.goto(ui+'/admin');await page.waitForURL('**/login');pass('real Chrome sign out clears HttpOnly cookie, revokes bearer session, and Admin access remains denied');
 if (process.env.ADMIN_ACCESS_OWNER_PASSWORD) {
   const restartOwner=await login(ownerEmail,ownerPassword);
   check((await call('/api/v1/admin/developer-login',{method:'PUT',token:restartOwner.data.token,body:{enabled:false}})).status===200,'Could not prepare restart check');
 }
 check(pageErrors.length === 0, 'Uncaught browser page errors: ' + pageErrors.length);
 await ctx.close();
}finally{await browser.close();}
console.log(`INDEPENDENT LIVE ACCEPTANCE: ${checks.length} groups PASS`);
}
main().catch(e=>{console.error(`FAIL independent admin-access acceptance: ${e.message}`);process.exitCode=1;});
