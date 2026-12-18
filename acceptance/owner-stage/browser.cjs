// Disposable local HTTPS edge. No persistent identity, real API and static build.
const fs = require('node:fs'), path = require('node:path'), http = require('node:http');
const https = require('node:https'), crypto = require('node:crypto'), assert = require('node:assert/strict');
const dir = path.resolve(__dirname, '../../.run/owner');
const { chromium } = require(path.join(dir,'node_modules/playwright'));
const name = 'stage.superso.invalid';
let step = 'input';
async function main() {
  const {profile, api, limited} = JSON.parse(fs.readFileSync(0,'utf8'));
  const cert = fs.readFileSync('edge.pem');
  const pin = crypto.createHash('sha256').update(new crypto.X509Certificate(cert).publicKey.export({type:'spki',format:'der'})).digest('base64');
  const edge = https.createServer({cert,key:fs.readFileSync('edge.key')},(req,res)=>{
    if(req.headers.host!==host) return res.writeHead(403).end();
    if(req.url.startsWith('/api/v1/')) {
      const headers = {host, 'x-forwarded-proto':'https'};
      for(const h of ['cookie','content-type','origin','sec-fetch-site','content-length'])
        if(req.headers[h]) headers[h]=req.headers[h];
      const upstream=http.request({hostname:'127.0.0.1',port:api,path:req.url,method:req.method,headers},r=>{
        res.writeHead(r.statusCode,r.headers); r.pipe(res);
      });
      upstream.on('error',()=>res.writeHead(502).end());
      req.pipe(upstream);
      return;
    }
    const file=/^\/assets\/[\w.-]+\.(js|css)$/.test(req.url)?req.url.slice(1):'index.html';
    res.setHeader('Content-Type',file.endsWith('.js')?'text/javascript':file.endsWith('.css')?'text/css':'text/html');
    res.end(fs.readFileSync(path.join(dir,'dashboard',file)));
  });
  await new Promise(resolve=>edge.listen(0,'127.0.0.1',resolve));
  const host=name+':'+edge.address().port, origin='https://'+host;
  let browser;
  try {
    step='chrome';
    browser=await chromium.launch({channel:'chrome',headless:true,args:[
      '--no-proxy-server','--disable-background-networking','--host-resolver-rules=MAP '+name+' 127.0.0.1, MAP * ~NOTFOUND',
      '--ignore-certificate-errors-spki-list='+pin]});
    const page=await browser.newPage({serviceWorkers:'block'});
    page.setDefaultTimeout(8000);
    await page.route('**/*',r=>new URL(r.request().url()).origin===origin?r.continue():r.abort());
    step='setup';
    await page.goto(origin+'/admin/setup');
    for(const [k,v] of Object.entries(profile)) {
      step='form '+k;
      await page.locator('input[name="'+k+'"]').fill(v);
    }
    step='submit';
    const created=page.waitForResponse(r=>r.url()===origin+'/api/v1/admin/setup'&&r.request().method()==='POST');
    await page.getByRole('button',{name:'Create Super Admin'}).click();
    const status=(await created).status();
    step='submit '+status;
    assert.equal(status,201);
    await page.waitForURL(origin+'/login');
    assert(await page.evaluate(p=>![location.href,JSON.stringify(localStorage),JSON.stringify(sessionStorage)].some(s=>s.includes(p)),profile.setup_code));
    step='closed';
    await page.goto(origin+'/admin/setup');
    await page.getByText('Setup is already complete.',{exact:false}).waitFor();
    assert.equal(await page.locator('input[name=setup_code]').count(),0);
    const call=(suffix,body)=>page.evaluate(async ([suffix,body])=>(await fetch('/api/v1/admin/'+suffix,{
      method:body?'POST':'GET',headers:{'Content-Type':'application/json'},body:body?JSON.stringify(body):undefined})).status,[suffix,body]);
    step='login';
    const login=await call('login',{email:profile.email,password:profile.password});
    step='login '+login;
    assert.equal(login,200);
    const cookie=(await page.context().cookies()).find(c=>c.name==='superso_session_staging');
    assert(cookie && cookie.path==='/api/v1' && cookie.secure && cookie.httpOnly && cookie.sameSite==='Strict');
    step='session identity';
    assert(await page.evaluate(async email=>{
      const response=await fetch('/api/v1/admin/me');
      const {data}=await response.json();
      return response.status===200 && data.role==='super_admin' && data.email===email;
    },profile.email));
    if (limited) {
      step='authenticated project list and blocked writes';
      assert.deepEqual(await page.evaluate(async ()=>{
        const statuses=[];
        for(const [path,method] of [['projects','GET'],['projects','POST'],['projects/example','DELETE'],
          ['projects/example/storage/providers','PUT'],['admin/website-settings/assets','POST']]){
          statuses.push((await fetch('/api/v1/'+path,{method})).status);
        }
        return statuses;
      }),[200,503,503,503,503]);
    }
    step='logout'; assert.equal(await call('logout',{}),200);
    step='denied'; assert.equal(await call('me'),401);
    console.log('React setup and closure, restricted session and logout passed');
  } finally {
    if(browser) await browser.close();
    edge.closeAllConnections();edge.close();
  }
}
main().catch(()=>{console.log('failed step '+step);process.exitCode=1});
