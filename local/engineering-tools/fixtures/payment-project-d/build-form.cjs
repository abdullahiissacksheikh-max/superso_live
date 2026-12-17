const path = require('node:path');
const { writeFileSync } = require('node:fs');
const root = path.resolve(__dirname, '../../../..');
const work = process.argv[2];
const tools = path.join(root,'.run/ui-tools/node_modules');
require(path.join(tools,'esbuild')).buildSync({
  entryPoints:[path.join(__dirname,'form.tsx')], outfile:path.join(work,'form.cjs'),
  bundle:true, platform:'node', format:'cjs', jsx:'automatic', external:['node:*'],
  nodePaths:[path.join(root,'frontend/node_modules')],
  define:{'import.meta.env.VITE_API_URL':'"http://localhost:1/api/v1"','import.meta.env.PROD':'false'},
  logLevel:'error',
});
writeFileSync(path.join(work,'dom.cjs'), `
const {JSDOM}=require(${JSON.stringify(path.join(tools,'jsdom'))});
const dom=new JSDOM('<!doctype html><html><body></body></html>',{url:'http://localhost/'});
for (const k of ['window','document','navigator','HTMLElement','Element','Node','Event','MouseEvent','CustomEvent','HTMLSelectElement','HTMLInputElement','localStorage','getComputedStyle']) Object.defineProperty(globalThis,k,{value:dom.window[k],configurable:true,writable:true});
globalThis.IS_REACT_ACT_ENVIRONMENT=true;
const deny=()=>{throw Error('network disabled');};
for(const name of ['node:http','node:https']){const m=require(name);m.request=deny;m.get=deny;}
require('node:net').Socket.prototype.connect=deny;globalThis.fetch=deny;
`);
