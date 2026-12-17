// Disposable component shell. No mocks for API calls, dashboard services or management views.
import {createRequire} from 'node:module';
import {fileURLToPath} from 'node:url';
import {resolve} from 'node:path';
import {readFileSync} from 'node:fs';
import assert from 'node:assert/strict';
const here=fileURLToPath(new URL('.',import.meta.url));
const [project,token,scenario,resume]=JSON.parse(readFileSync(0,'utf8'));
const esbuild=createRequire(resolve(process.env.UI_TOOLS,'package.json'))('esbuild');
const {chromium}=createRequire(resolve(here,'../../../.run/core/browser/package.json'))('playwright-core');
const origin='http://localhost:5176';
const bundle=await esbuild.build({
 stdin:{resolveDir:here,loader:'tsx',contents:`
 import {createRoot} from 'react-dom/client';
 import {BrowserRouter,Routes,Route} from 'react-router-dom';
 import {tokenStore} from '../../src/utils/token';
 import Intent from '../../src/pages/projects/database/IndexManagementIntent';
 import Approval from '../../src/pages/management/ManagementApproval';
 window.mount=(id,jwt)=>{
  tokenStore.set(jwt);
  createRoot(document.getElementById('root')).render(<BrowserRouter><Routes>
   <Route path="/" element={<Intent projectId={id} action={{kind:'index.create'}} onChanged={()=>{}} onClose={()=>{}}/>}/>
   <Route path="/dashboard/projects/:id/management/plans/:planId" element={<Approval kind="plan"/>}/>
  </Routes></BrowserRouter>);
 };`},
 bundle:true,write:false,jsx:'automatic',define:{'import.meta.env':JSON.stringify({VITE_API_URL:origin+'/api/v1'})},
 plugins:[{name:'shell',setup(b){
   b.onResolve({filter:/layouts\/AppLayout$/},()=>({path:resolve(here,'mockLayout.tsx')}));
   b.onResolve({filter:/store\/authStore$/},()=>({path:resolve(here,'mockAuth.ts')}));
 }}]
});
const browser=await chromium.launch({channel:'chrome',headless:true});
let stage='launch';
try {
 const errors=[];
 async function open(path,width,colorScheme){
   const page=await browser.newPage({viewport:{width,height:860},colorScheme});
   page.setDefaultTimeout(8500);
   page.on('pageerror',e=>errors.push(e.name));
   await page.route('**/*',route=>{
     const u=new URL(route.request().url());
     if(u.origin!==origin)return route.abort();
     if(u.pathname.startsWith('/api/v1/'))return route.continue();
     return route.fulfill({contentType:'text/html',body:'<main id="root"></main>'});
   });
   await page.goto(origin+path);
   await page.addScriptTag({content:bundle.outputFiles[0].text});
   await page.evaluate(([id,jwt])=>window.mount(id,jwt),[project,token]);
   return page;
 }
 stage='load collections';
 async function prepare(name,field){
   const page=await open('/',390,'dark');
   await page.getByLabel('Index name').fill(name);
   await page.getByLabel('Collection').selectOption({index:1});
   await page.getByLabel('Field 1',{exact:true}).fill(field);
   stage='prepare';
   await page.getByRole('button',{name:'Prepare plan'}).press('Enter');
   const apply=page.getByRole('button',{name:'Apply approved plan'});
   await apply.waitFor();
   assert.ok(await apply.isDisabled());
   stage='owner approval';
   const path=await page.getByRole('link',{name:/Review and approve/}).getAttribute('href');
   const review=await open(path,1200,'light');
   await review.getByRole('checkbox').check();
   await review.getByRole('button',{name:'Approve plan'}).click();
   await review.getByText(/Plan approval recorded/).waitFor();
   stage='apply';
   await page.getByRole('button',{name:'Refresh server state'}).click();
   return {page,apply};
 }
 if(scenario==='cancel'){
   const {page,apply}=await prepare('cancel_title','title');
   await apply.click();
   stage='queued cancellation';
   const [response]=await Promise.all([
     page.waitForResponse(r=>r.request().method()==='POST'&&r.url().includes('cancel')),
     page.getByRole('button',{name:'Request cancellation'}).click()
   ]);
   assert.ok(response.ok());
   (await import('node:fs')).writeFileSync(resume,'ack',{flag:'wx',mode:0o600});
   await page.getByText(/State: cancelled/).waitFor({timeout:25000});
 }else{
   assert.ok(['apply','stale'].includes(scenario));
   const first=await prepare('browser_title','title');
   const second=scenario==='stale'?await prepare('browser_later','later'):null;
   await first.apply.click();
   stage='verify operation';
   await first.page.getByText(/State: succeeded/).waitFor({timeout:25000});
   if(second){
     stage='stale apply';
     const [response]=await Promise.all([
       second.page.waitForResponse(r=>r.request().method()==='POST'&&r.url().includes('apply')),
       second.apply.click()
     ]);
     assert.equal(response.status(),409);
     await second.page.getByRole('alert').filter({hasText:/could not be confirmed/}).waitFor();
   }
 }
 assert.deepEqual(errors,[]);
} catch(e){
 console.error('Browser step failed',stage,e.name,String(e.message).split('\n')[0].slice(0,150));
 process.exitCode=1;
} finally {await browser.close();}
