const fs=require('node:fs'),assert=require('node:assert/strict');
const {chromium}=require('../../.run/owner/node_modules/playwright');
let step='launch';
(async()=>{
 const {origin,profile}=JSON.parse(fs.readFileSync(0,'utf8'));
 const browser=await chromium.launch({channel:'chrome',headless:true,args:['--disable-background-networking','--proxy-bypass-list=<-loopback>']});
 try {
  const ctx=await browser.newContext({serviceWorkers:'block',ignoreHTTPSErrors:true,
   clientCertificates:[{origin,certPath:'client.pem',keyPath:'client.key'}]});
  const page=await ctx.newPage();
  const errors=[];
  page.on('pageerror',()=>errors.push('page'));
  page.on('response',r=>{if(r.status()>=400)errors.push(r.status())});
  await page.route('**/*',r=>new URL(r.request().url()).origin===origin?r.continue():(errors.push('off-origin'),r.abort()));
  page.setDefaultTimeout(8500);
  step='home';
  await page.goto(origin+'/');
  await page.getByRole('heading',{name:'Superso',exact:true}).waitFor();
  step='setup';
  await page.goto(origin+'/admin/setup');
  for(const [key,value] of Object.entries(profile))
    await page.locator('input[name="'+key+'"]').fill(value);
  const reply=page.waitForResponse(r=>r.url()===origin+'/api/v1/admin/setup'&&r.request().method()==='POST');
  await page.getByRole('button',{name:'Create Super Admin'}).click();
  assert.equal((await reply).status(),201);
  step='login';
  await page.waitForURL(origin+'/login');
  await page.locator('input[name=email]').fill(profile.email);
  await page.locator('input[name=password]').fill(profile.password);
  await page.getByRole('button',{name:'Sign in'}).click();
  step='owner session';
  await page.waitForURL(origin+'/admin');
  await page.reload();
  await page.getByRole('heading',{name:'Owner home'}).waitFor();
  assert.equal(await page.getByTestId('owner-role').textContent(),'super_admin');
  const cookie=(await ctx.cookies()).find(c=>c.name==='superso_session_staging');
  assert(cookie?.httpOnly&&cookie.secure&&cookie.sameSite==='Strict'&&cookie.path==='/api/v1');
  assert(await page.evaluate(p=>![location.href,JSON.stringify(localStorage),JSON.stringify(sessionStorage)].some(s=>s.includes(p.setup_code)||s.includes(p.password)),profile));
  step='logout';
  await page.getByRole('button',{name:'Sign out'}).click();
  await page.waitForURL(origin+'/login');
  step='same route logout recovery';
  await page.locator('input[name=email]').fill(profile.email);
  await page.locator('input[name=password]').fill(profile.password);
  await page.getByRole('button',{name:'Sign in'}).click();
  await page.getByRole('heading',{name:'Owner home'}).waitFor();
  await page.route(origin+'/api/v1/session',r=>r.abort(),{times:1});
  await page.goto(origin+'/login');
  await page.getByText('Could not verify your session.').waitFor();
  await page.getByRole('button',{name:'Sign out'}).click();
  await page.getByRole('button',{name:'Sign in'}).waitFor();
  step='closed';
  await page.goto(origin+'/admin/setup');
  await page.getByText('Setup is already complete.',{exact:false}).waitFor();
  assert.equal(await page.locator('input[name=setup_code]').count(),0);
  assert.equal(errors.length,0);
 }finally{await browser.close()}
})().catch(()=>{console.log('Failed step '+step);process.exitCode=1});
