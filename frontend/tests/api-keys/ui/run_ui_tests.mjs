// Bundles ui.test.tsx with esbuild and runs it under jsdom. jsdom/esbuild are
// NOT project dependencies: pass their node_modules directory as UI_TOOLS.
//   UI_TOOLS=/path/to/node_modules node tests/api-keys/ui/run_ui_tests.mjs
import { createRequire } from 'node:module';
import { fileURLToPath, pathToFileURL } from 'node:url';
import { dirname, resolve } from 'node:path';
import { mkdtempSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { spawnSync } from 'node:child_process';

const here = dirname(fileURLToPath(import.meta.url));
const frontend = resolve(here, '../../..');
const tools = process.env.UI_TOOLS;
if (!tools) { console.error('UI_TOOLS must point at a node_modules dir containing jsdom and esbuild'); process.exit(2); }
const req = createRequire(resolve(tools, 'noop.js'));
const esbuild = req('esbuild');

// Outside node_modules: `node --test` ignores files under node_modules.
const work = mkdtempSync(resolve(tmpdir(), 'apikeys-ui-'));
const out = resolve(work, 'ui.test.mjs');
await esbuild.build({
  entryPoints: [process.argv[2] ? resolve(process.argv[2]) : resolve(here, 'ui.test.tsx')],
  outfile: out, bundle: true, platform: 'node', format: 'esm', jsx: 'automatic',
  nodePaths: [resolve(frontend, 'node_modules')],
  define: { 'import.meta.env.VITE_API_URL': 'undefined' },
  external: ['node:*'],
  // Axios' Node dependencies retain dynamic built-in requires in the bundle.
  banner: { js: "import { createRequire as nodeRequire } from 'node:module'; const require = nodeRequire(import.meta.url);" },
  logLevel: 'error',
});

// jsdom globals are installed by a preload so the bundle sees a browser-like
// global scope; --test-force-exit ends the run although jsdom keeps handles.
const setup = resolve(work, 'setup.mjs');
writeFileSync(setup, `
import { createRequire } from 'node:module';
const { JSDOM } = createRequire(${JSON.stringify(resolve(tools, 'noop.js'))})('jsdom');
const dom = new JSDOM('<!doctype html><html><body></body></html>', { url: 'http://localhost/' });
for (const k of ['window','document','navigator','HTMLElement','Element','Node','Event','MouseEvent','HTMLSelectElement','HTMLButtonElement','HTMLInputElement','HTMLTextAreaElement','getComputedStyle','requestAnimationFrame','cancelAnimationFrame']) {
  if (dom.window[k] !== undefined) Object.defineProperty(globalThis, k, { value: dom.window[k], configurable: true, writable: true });
}
globalThis.IS_REACT_ACT_ENVIRONMENT = true;
`);
const r = spawnSync(process.execPath, ['--import', pathToFileURL(setup).href, '--test', '--test-force-exit', '--test-reporter=tap', out], { stdio: 'inherit' });
process.exit(r.status ?? 1);
