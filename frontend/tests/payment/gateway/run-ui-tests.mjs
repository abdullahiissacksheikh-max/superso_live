import { createRequire } from 'node:module';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { dirname, resolve } from 'node:path';
import { mkdirSync, mkdtempSync, writeFileSync } from 'node:fs';
import { spawnSync } from 'node:child_process';

const here = dirname(fileURLToPath(import.meta.url));
const frontend = resolve(here, '../../..');
const root = resolve(frontend, '..');
const tools = process.env.UI_TOOLS ?? resolve(root, '.run/ui-tools/node_modules');
const req = createRequire(resolve(tools, 'package.json'));
const parent = resolve(root, '.run/waafi-gateway-form');
mkdirSync(parent, { recursive: true, mode: 0o700 });
const work = mkdtempSync(resolve(parent, 'run-'));
const bundle = resolve(work, 'gateway.test.mjs');
await req('esbuild').build({
  entryPoints: [resolve(here, 'ui.test.tsx')], outfile: bundle,
  bundle: true, platform: 'node', format: 'esm', jsx: 'automatic',
  nodePaths: [resolve(frontend, 'node_modules')], external: ['node:*'],
  banner: { js: "import { createRequire as __gatewayCreateRequire } from 'node:module'; const require = __gatewayCreateRequire(import.meta.url);" },
  define: { 'import.meta.env.VITE_API_URL': '"http://localhost:1/api/v1"', 'import.meta.env.PROD': 'false' },
  logLevel: 'error',
});
const setup = resolve(work, 'setup.mjs');
writeFileSync(setup, `
import {createRequire,syncBuiltinESMExports} from 'node:module';
const req=createRequire(${JSON.stringify(resolve(tools, 'package.json'))});
const {JSDOM}=req('jsdom');
const dom=new JSDOM('<!doctype html><html><body></body></html>',{url:'http://localhost/'});
for(const k of ['window','document','navigator','HTMLElement','Element','Node','Event','MouseEvent','CustomEvent','HTMLSelectElement','HTMLInputElement','localStorage','getComputedStyle']) {
  Object.defineProperty(globalThis,k,{value:dom.window[k],configurable:true,writable:true});
}
globalThis.IS_REACT_ACT_ENVIRONMENT=true;
const denied=()=>{throw Error('UNEXPECTED_TEST_NETWORK');};
for(const name of ['node:http','node:https']){const mod=req(name);mod.request=denied;mod.get=denied;}
req('node:net').Socket.prototype.connect=denied;
globalThis.fetch=denied;
syncBuiltinESMExports();
`);
const result = spawnSync(process.execPath, ['--import', pathToFileURL(setup).href, '--test', '--test-force-exit', bundle], { stdio: 'inherit' });
process.exit(result.status ?? 1);
