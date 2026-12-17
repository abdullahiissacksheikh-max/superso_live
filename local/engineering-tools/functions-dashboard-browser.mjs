// Operator-only owned local browser fixture. No arguments or environment secrets.
import {createRequire} from 'node:module';
import {fileURLToPath} from 'node:url';
import {resolve,dirname} from 'node:path';
import {realpath,lstat,mkdir} from 'node:fs/promises';
const ROOT=resolve(dirname(fileURLToPath(import.meta.url)),'../..');
const INPUT_LIMIT=8192,REPORT_LIMIT=16384;
const allowedPorts=new Set([3000,5173,5174,5175,5176]);
const uuid=/^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
const keys=['schema','stage','apiBase','uiPort','work','email','password','projectA','functionA','projectB','functionB'].sort();
async function readInput(){
 let size=0;const chunks=[];
 for await(const chunk of process.stdin){size+=chunk.length;if(size>INPUT_LIMIT)throw Error('INPUT_LIMIT');chunks.push(chunk);}
 const bytes=Buffer.concat(chunks);let data;try{const encoded=bytes.toString('utf8');data=JSON.parse(encoded);if(JSON.stringify(data)!==encoded)throw Error('INPUT_CANONICAL');}finally{bytes.fill(0);for(const chunk of chunks)chunk.fill(0);}
 if(ROOT!=='/Users/abdullahi/Desktop/superso_functions'||!data||Array.isArray(data)||Object.keys(data).sort().join('|')!==keys.join('|')||data.schema!=='superso.functions.browser-input/1'||!['development','staging'].includes(data.stage)||!allowedPorts.has(data.uiPort))throw Error('INPUT_SCHEMA');
 const api=new URL(data.apiBase);
 if(api.protocol!=='http:'||api.hostname!=='localhost'||!/^\d+$/.test(api.port)||Number(api.port)<1024||Number(api.port)>65535||api.pathname!=='/'||api.search||api.hash||api.username||api.password)throw Error('INPUT_ORIGIN');
 if(typeof data.work!=='string'||!data.work.startsWith(ROOT+'/.run/functions/stages/run-')||await realpath(data.work)!==data.work||!(await lstat(data.work)).isDirectory())throw Error('INPUT_WORK');
 if(typeof data.email!=='string'||data.email!==data.stage+'@example.invalid'||typeof data.password!=='string'||data.password.length<12||data.password.length>128||!['projectA','projectB','functionA','functionB'].every(k=>typeof data[k]==='string'&&uuid.test(data[k])))throw Error('INPUT_IDENTITY');
 return data;
}
let browser,context,server,finished=false,current='input',input;
const cases=[];let consoleErrors=0,deniedRequests=0;
const blocked=['qualified-runtime-create/build/readiness/activate/invoke','real-provider/secret/broker execution','real-trigger delivery','physical guest/teardown/GC qualification'];
async function cleanup(){
 let clean=true;
 async function closeBounded(fn){let timer;try{await Promise.race([fn(),new Promise((_,reject)=>{timer=setTimeout(()=>reject(Error('CLEANUP_TIMEOUT')),3000);})]);}catch{clean=false;}finally{clearTimeout(timer);}}
 if(context){await closeBounded(()=>context.close());context=undefined;}
 if(browser){await closeBounded(()=>browser.close());browser=undefined;}
 if(server){await closeBounded(()=>server.close());server=undefined;}
 if(input)input.password='';
 return clean;
}
async function finish(success){
 if(finished)return;finished=true;clearTimeout(watchdog);const cleaned=await cleanup();if(!cleaned){success=false;current='cleanup';}
 const out={schema:'superso.functions.browser-result/1',stage:input?.stage??'unknown',success,cases,failed_case:success?null:current,blocked,console_errors:consoleErrors,denied_requests:deniedRequests,cleanup:cleaned?'owned browser context/browser/frontend closed':'cleanup incomplete'};
 const raw=JSON.stringify(out);process.stdout.write(raw.length<=REPORT_LIMIT?raw+'\n':'{"success":false}\n');process.exitCode=success?0:1;
}
const watchdog=setTimeout(()=>{current='bounded-runtime';void finish(false);},90000);
process.once('SIGTERM',()=>{current='terminated';void finish(false);});
process.once('SIGINT',()=>{current='interrupted';void finish(false);});
async function check(name,fn){current=name;await fn();cases.push(name);}
function requireTrue(v){if(!v)throw Error('ASSERTION');}
try{
 input=await readInput();
 const tool=createRequire(resolve(ROOT,'.run/functions/browser-tools/package.json'));
 const {chromium}=tool('playwright');
 if(tool('playwright/package.json').version!=='1.65.1'||tool('playwright-core/package.json').version!=='1.65.1')throw Error('TOOL_VERSION');
 const frontendRequire=createRequire(resolve(ROOT,'frontend/package.json'));
 const {createServer}=await import(frontendRequire.resolve('vite'));
 const react=(await import(frontendRequire.resolve('@vitejs/plugin-react'))).default;
 const ui='http://localhost:'+input.uiPort;
 await mkdir(resolve(input.work,'browser-tmp'),{recursive:true,mode:0o700});
 server=await createServer({configFile:false,envDir:false,root:resolve(ROOT,'frontend'),cacheDir:resolve(input.work,'browser-vite-cache'),plugins:[react()],logLevel:'silent',define:{'import.meta.env.VITE_API_URL':JSON.stringify(input.apiBase.replace(/\/$/,'')+'/api/v1'),'import.meta.env.VITE_FUNCTIONS_ENABLED':JSON.stringify('true'),'import.meta.env.VITE_FUNCTIONS_TRIGGER_MUTATIONS':JSON.stringify('false')},server:{host:'127.0.0.1',port:input.uiPort,strictPort:true,hmr:false}});
 await server.listen();
 current='isolated-browser-launch';
 browser=await chromium.launch({executablePath:'/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',headless:true,chromiumSandbox:true,timeout:20000,args:['--disable-background-networking','--no-first-run','--use-mock-keychain']});
 context=await browser.newContext({serviceWorkers:'block',acceptDownloads:false,permissions:[],viewport:{width:1440,height:1000}});
 context.setDefaultTimeout(8000);context.setDefaultNavigationTimeout(10000);
 const allowed=new Set([ui,new URL(input.apiBase).origin]);
 let delayed=false,releaseDelay;
 let blockOnce=false;
 await context.route('**/*',async route=>{
  const request=route.request(),url=new URL(request.url());
  if(!allowed.has(url.origin)){deniedRequests++;await route.abort();return;}
  if(blockOnce&&url.origin===new URL(input.apiBase).origin&&url.pathname.endsWith('/functions/'+input.functionA)){blockOnce=false;await route.abort();return;}
  if(delayed&&url.pathname.endsWith('/functions/'+input.functionA)){delayed=false;await new Promise(r=>{releaseDelay=r;});}
  await route.continue();
 });
 const page=await context.newPage();page.on('console',m=>{if(m.type()==='error')consoleErrors++;});page.on('pageerror',()=>{consoleErrors++;});
 await check('real-context-login-and-session',async()=>{
  // Context request client shares the HttpOnly cookie with the actual page.
  // Exact URL/no redirects: request-client IO is not browser route interception.
  const r=await context.request.post(input.apiBase.replace(/\/$/,'')+'/api/v1/admin/login',{headers:{Origin:ui},data:{email:input.email,password:input.password},maxRedirects:0,timeout:5000});
  requireTrue(r.status()===200);await r.dispose();input.password='';
  await page.goto(ui+'/dashboard/projects/'+input.projectA+'/functions');
  await page.getByRole('heading',{name:'Functions',exact:true}).waitFor();
  await page.getByText('No qualified runtime is currently available.',{exact:true}).waitFor();
  requireTrue(await page.getByRole('button',{name:'Create function',exact:true}).isDisabled());
 });
 const detailA=ui+'/dashboard/projects/'+input.projectA+'/functions/'+input.functionA;
 const detailB=ui+'/dashboard/projects/'+input.projectB+'/functions/'+input.functionB;
 await check('actual-metadata-deep-link-and-reload',async()=>{await page.goto(detailA);await page.getByRole('heading',{name:'Function overview',exact:true}).waitFor();await page.getByText('Browser A metadata',{exact:true}).waitFor();await page.reload();await page.getByText('Browser A metadata',{exact:true}).waitFor();});
 await check('real-response-loading-indicator',async()=>{delayed=true;await page.goto(detailA+'/settings');await page.getByRole('status').filter({hasText:'Loading'}).first().waitFor();for(let i=0;!releaseDelay&&i<30;i++)await new Promise(r=>setTimeout(r,20));requireTrue(typeof releaseDelay==='function');releaseDelay();releaseDelay=undefined;await page.getByRole('heading',{name:'Function settings',exact:true}).waitFor();});
 await check('native-description-generation-update',async()=>{await page.getByLabel('Description',{exact:true}).fill('Browser A edited through actual UI');await page.getByRole('button',{name:'Save description',exact:true}).click();await page.getByText('Description updated.',{exact:true}).waitFor();await page.reload();await page.getByLabel('Description',{exact:true}).waitFor();requireTrue(await page.getByLabel('Description',{exact:true}).inputValue()==='Browser A edited through actual UI');});
 await check('two-real-project-navigation-clears-old-data',async()=>{await page.goto(detailB);await page.getByText('Browser B metadata',{exact:true}).waitFor();requireTrue(await page.getByText('Browser A edited through actual UI',{exact:true}).count()===0);await page.goBack();await page.getByRole('heading',{name:'Function settings',exact:true}).waitFor();});
 await check('real-empty-history-and-static-project-routes',async()=>{await page.goto(detailA+'/versions');await page.getByText('No records have been returned.',{exact:true}).waitFor();await page.goto(ui+'/dashboard/projects/'+input.projectA+'/functions/audit');await page.getByRole('heading',{name:'Project Functions audit',exact:true}).waitFor();await page.goto(ui+'/dashboard/projects/'+input.projectA+'/functions/settings');await page.getByRole('heading',{name:'Functions limits and retention',exact:true}).waitFor();});
 await check('disabled-trigger-mutation-gate',async()=>{await page.goto(detailA+'/triggers');await page.getByText(/Trigger mutations remain disabled until/).waitFor();requireTrue(await page.getByRole('group',{name:'Create disabled trigger',exact:true}).isDisabled());});
 await check('actual-transport-failure-and-reconnect',async()=>{blockOnce=true;await page.goto(detailA);await page.getByRole('alert').waitFor();await page.getByRole('button',{name:'Reconnect',exact:true}).click();await page.getByRole('heading',{name:'Function overview',exact:true}).waitFor();});
 await check('unknown-route-and-responsive-metadata',async()=>{await page.goto(detailA+'/unknown-browser-route');await page.getByRole('heading',{name:'Page unavailable',exact:true}).waitFor();await page.getByRole('link',{name:'Return to function overview',exact:true}).click();await page.getByRole('heading',{name:'Function overview',exact:true}).waitFor();for(const width of [320,768,1440]){await page.setViewportSize({width,height:1000});requireTrue(await page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth+1));}});
 await check('anonymous-new-context-denial',async()=>{const anon=await browser.newContext({serviceWorkers:'block',acceptDownloads:false});try{const p=await anon.newPage();await anon.route('**/*',async route=>{if(!allowed.has(new URL(route.request().url()).origin)){deniedRequests++;await route.abort();return;}await route.continue();});await p.goto(detailA);await p.waitForURL(/\/login/);}finally{await anon.close();}});
 await finish(true);
}catch{
 // Never print exception/request/config objects or generated login data.
 await finish(false);
}
