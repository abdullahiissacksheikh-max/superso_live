import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
const base = path.dirname(path.dirname(fileURLToPath(import.meta.url)));
const read = name => fs.readFileSync(path.join(base,name),"utf8");
const inv = name => JSON.parse(read("inventories/" + name + ".json"));
const names = inv("public-exports"), members = inv("public-methods"), types = inv("types");
const routes = inv("http-endpoints"), calls = inv("http-candidates"), config = inv("configuration");
const counts = {};
counts.root = names.length;
counts.runtimeRoot = names.filter(x=>x.runtime).length;
counts.classes = names.filter(x=>x.declarations.some(d=>d.kind==="ClassDeclaration")).length;
counts.deepOnly = inv("deep-only").length;
counts.members = members.length;
counts.classMethods = members.filter(x=>x.kind==="MethodDeclaration").length;
counts.typeDeclarations = types.length;
counts.requestNamed = types.filter(x=>/Request$/.test(x.name)).length;
counts.responseNamed = types.filter(x=>/(Response|Result)$/.test(x.name)).length;
counts.errorNamed = names.filter(x=>/(Error|ErrorCode|ErrorContext|ErrorOptions|ErrorEnvelope)$/.test(x.name) && x.declarations.some(d=>["ClassDeclaration","InterfaceDeclaration","TypeAliasDeclaration","EnumDeclaration"].includes(d.kind))).length;
counts.options = config.length;
counts.routes = new Set(routes.filter(x=>x.path).map(x=>x.method+" "+x.path.replaceAll(/:\w+/g,":param"))).size;
counts.httpDispatches = routes.filter(x=>x.path).length;
counts.mediaDispatches = routes.filter(x=>x.module==="media"&&x.path).length;
counts.httpCallSites = calls.length;
counts.callerSuppliedPaths = routes.filter(x=>!x.path).length;
counts.events = inv("websocket-events").eventClasses;
counts.examples = fs.readdirSync(path.join(base,"examples")).filter(x=>x.endsWith(".ts")).length;
assert.equal(new Set(names.map(x=>x.name)).size, names.length);
for (const {module:mod,name,declarations} of names) {
  const filename = mod==="root" ? "root" : path.basename(declarations[0].file,".d.ts").replace(/^index$/,"barrel");
  const doc = read(`references/api/${mod}/${filename}.md`);
  assert(doc.includes("\n## "+name+"\n"), name);
  for (const decl of declarations) {
    assert(doc.includes(decl.file+":"+decl.line), name);
    for (const member of decl.members ?? []) assert(doc.includes(member.signature), name+"."+member.name);
  }
}
for(const r of routes) {
  const doc = read(`references/http/${r.module}.md`);
  assert(doc.includes("| "+r.method+" | `"+(r.path??r.pathExpression)+"`"), r.sdkOperation);
  assert(doc.includes("`"+r.sdkOperation+"`"), r.sdkOperation);
}
for (const c of calls) assert(routes.some(r=>r.file===c.file&&r.line===c.line), c.file+":"+c.line);
assert(members.every(x=>x.runtime), "Declared class member absent from runtime");
assert.deepEqual(inv("declaration-diagnostics"), []);
console.log("PASS: catalogs reconcile with generated source inventories");
console.log(JSON.stringify(counts, null, 2));
