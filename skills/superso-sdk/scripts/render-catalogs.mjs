// Render readable catalogs from exact declaration and HTTP inventories.
import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
const root = path.dirname(path.dirname(fileURLToPath(import.meta.url)));
const read = name => JSON.parse(fs.readFileSync(path.join(root, 'inventories', name + '.json')));
const write = (file, contents) => {
  const target = path.join(root, 'references', file);
  fs.mkdirSync(path.dirname(target), {recursive:true});
  fs.writeFileSync(target, contents.trim() + '\n');
};
const exports = read('public-exports');
const group = (list,key) => Object.groupBy(list,key);
const apiIndex = [];
for (const [mod, groupRows] of Object.entries(group(exports,x=>x.module)).sort()) {
  const moduleIndex = [];
  for (const [source, rows] of Object.entries(group(groupRows,x=>x.declarations[0].file)).sort()) {
    const filename = (mod==='root'?'root':path.basename(source, '.d.ts').replace(/^index$/, 'barrel'));
    moduleIndex.push(`- [${filename}](${filename}.md) — ${rows.map(x=>'`'+x.name+'`').join(', ')}`);
    const doc = rows.map(({name,runtime,declarations})=>{
      const d = declarations.map(({file,line,signature,members})=>{
        const src = members ? signature+' {\n'+members.map(m=>'  '+m.signature).join('\n')+'\n}' : signature;
        return `Evidence: \`${file}:${line}\`.\n\n\`\`\`ts\n${src}\n\`\`\``;
      }).join('\n\n');
      return `## ${name}\n\n${runtime?'Root runtime export.':'Root type-only export.'}\n\n${d}`;
    }).join('\n\n');
    write(`api/${mod}/${filename}.md`, `# ${mod}: ${filename}\n\n[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.\n\n${doc}`);
  }
  apiIndex.push(`- [${mod}](${mod}/index.md) — ${groupRows.length} root names`);
  write(`api/${mod}/index.md`,`# ${mod} API index\n\n[All package-root APIs](../index.md). Select the declaration file containing the symbol.\n\n${moduleIndex.join('\n')}`);
}
write('api/index.md', `# Package-root API index\n\nExact signatures for ${exports.length} root exports, including ${exports.filter(x=>x.runtime).length} runtime names. Import from \`supersosdk\`. Classes list their own public declarations; see base classes for inherited methods. The source module names below are evidence locators, not import specifiers.\n\n${apiIndex.join('\n')}\n\nMachine-readable: [exports](../../inventories/public-exports.json), [class members](../../inventories/public-methods.json), [types](../../inventories/types.json), [configuration](../../inventories/configuration.json).`);

const endpoints = read('http-endpoints');
const headings = [];
for (const [mod,rows] of Object.entries(group(endpoints,x=>x.module)).sort()) {
  headings.push(`- [${mod}](http/${mod}.md) — ${rows.length} dispatch rows`);
  const table = ['| Verb | Relative path | Direct operation or dispatch | Evidence |','|---|---|---|---|'];
  for (const x of rows) {
    table.push(`| ${x.method} | \`${x.path ?? x.pathExpression}\`${x.resolution ? ' (caller supplied)' : ''} | \`${x.sdkOperation}\` | \`${x.file}:${x.line}\`${x.dispatch?' / \`'+x.dispatch.file+':'+x.dispatch.line+'\`':''} |`);
  }
  const domains={ai:'ai-gateways',auth:'authentication',database:'database',media:'media',notification:'notifications',payment:'payment-gateways',realtime:'realtime',storage:'storage',functions:'functions'};
  write('http/'+mod+'.md',`# HTTP routes: ${mod}\n\nRead the [domain guide](../${domains[mod]}.md) for facade aliases, parameters, authentication, response transforms, errors and usage. \`:param\` denotes a runtime segment; see [machine inventory](../../inventories/http-endpoints.json) for its source encoding expression and the body/query/header expressions. Repeated verb/path rows represent different operation call sites.\n\n${table.join('\n')}`);
}
write('endpoints.md',`# HTTP endpoint catalog\n\nPaths are relative to the configured base and follow the [shared transport](core-architecture.md). A path containing \`/v1\` already has that prefix. The rendered catalog records source call sites and their known dynamic dispatches; the [machine-readable catalog](../inventories/http-endpoints.json) retains body, query/options, arguments, original path expressions and source lines. Domain guides map wrappers and aliases to these operations.\n\n${headings.join('\n')}\n\nOAuth start/complete implement the PKCE redirect handoff; legacy signIn URL helpers are deprecated and unusable for browser navigation; see [auth](authentication.md). WebSocket upgrades and frame operations are listed in [socket contracts](websocket-events.md). The advanced exported \`joinAndStore\` accepts a caller-supplied path; the catalog records both shipped callers separately.\n`);
