// Run from frontend. Only replace the session dropdown. Keep the actual route,
// theme and layout, and supply the DOM features used in their effects.
import {createRequire} from 'node:module';
import {resolve} from 'node:path';
import {spawnSync} from 'node:child_process';
import {mkdtempSync, rmSync} from 'node:fs';
import {tmpdir} from 'node:os';

if (!process.env.UI_TOOLS) throw new Error('Set UI_TOOLS to the offline jsdom and esbuild node_modules');
const anchor=resolve(process.env.UI_TOOLS,'tools.cjs');
const work=mkdtempSync(resolve(tmpdir(),'functions-layout-'));
try {
  const outfile=resolve(work,'layout.cjs');
  await createRequire(anchor)('esbuild').build({
    entryPoints:['tests/functions/project-layout-identity.test.tsx'], outfile,
    bundle:true, platform:'node', jsx:'automatic',
    define:{'import.meta.env.VITE_FUNCTIONS_ENABLED':'"false"', 'import.meta.env.VITE_API_URL':'undefined'},
    plugins:[{name:'inert-avatar', setup(build){
      build.onResolve({filter:/^\.\.\/\.\.\/components\/ui\/AvatarDropdown$/},()=>({path:'avatar',namespace:'fixture'}));
      build.onLoad({filter:/.*/,namespace:'fixture'},()=>({contents:'export default function Avatar(){return null}'}));
    }}],
    banner:{js:`
      const DOM = require('node:module').createRequire(${JSON.stringify(anchor)})('jsdom').JSDOM;
      const win=new DOM('<html><body></body></html>', {url:'http://localhost/'}).window;
      win.matchMedia=query=>({media:query,matches:false,addEventListener(){},removeEventListener(){}});
      for(const k of ['window','document','navigator','HTMLElement','Element','Node','Event','MouseEvent','localStorage','matchMedia'])
        Object.defineProperty(globalThis,k,{value:win[k],configurable:true,writable:true});
      globalThis.IS_REACT_ACT_ENVIRONMENT=true;
    `},
  });
  process.exitCode=spawnSync(process.execPath,['--test','--test-force-exit','--test-reporter=tap',outfile],{stdio:'inherit'}).status??1;
} finally {rmSync(work,{recursive:true,force:true});}
