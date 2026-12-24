// Runs every Functions dashboard suite plus the shared api-client suites the
// Functions UI depends on, and fails if any entry fails. From frontend/:
//   UI_TOOLS=/path/to/node_modules npm run test:functions
// UI_TOOLS must contain jsdom 25, esbuild 0.25 and axe-core 4 (not project
// dependencies). Mocked React/router/jsdom only; no backend, browser or stage.
import {readdirSync} from 'node:fs';
import {resolve,dirname} from 'node:path';
import {fileURLToPath} from 'node:url';
import {spawnSync} from 'node:child_process';

const frontend=resolve(dirname(fileURLToPath(import.meta.url)),'../..');
if(!process.env.UI_TOOLS){console.error('UI_TOOLS must point at a node_modules dir containing jsdom, esbuild and axe-core');process.exit(2);}
const list=dir=>readdirSync(resolve(frontend,dir)).sort().map(name=>`${dir}/${name}`);
const entries=[
 ...list('tests/functions').filter(f=>/\.test\.tsx?$/.test(f)),
 ...list('tests/api-client').filter(f=>/\.test\.(tsx?|mjs)$/.test(f)),
];
const totals={pass:0,fail:0,skipped:0};let failedEntries=[];
for(const entry of entries){
 const args=entry.endsWith('project-layout-identity.test.tsx')?['tests/functions/run-layout.mjs']
  :entry.endsWith('.mjs')?['--test','--test-reporter=tap',entry]
  :['tests/api-keys/ui/run_ui_tests.mjs',entry];
 const r=spawnSync(process.execPath,args,{cwd:frontend,encoding:'utf8',env:process.env,maxBuffer:64*1024*1024});
 const out=(r.stdout??'')+(r.stderr??'');
 const count=key=>Number(out.match(new RegExp(`^# ${key} (\\d+)`,'m'))?.[1]??0);
 const c={pass:count('pass'),fail:count('fail'),skipped:count('skipped')};
 for(const k of Object.keys(totals))totals[k]+=c[k];
 const ok=r.status===0&&c.fail===0&&c.pass>0;
 if(!ok){failedEntries.push(entry);process.stdout.write(out);}
 console.log(`${ok?'ok  ':'FAIL'} ${entry} pass=${c.pass} fail=${c.fail} skipped=${c.skipped}`);
}
console.log(`\n${entries.length} entries: pass=${totals.pass} fail=${totals.fail} skipped=${totals.skipped}`);
if(failedEntries.length){console.log(`failed entries: ${failedEntries.join(', ')}`);process.exit(1);}
