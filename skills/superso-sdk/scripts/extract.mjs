// Run beside an isolated install of typescript@5.9.3 and an extracted npm package.
import ts from 'typescript';
import fs from 'node:fs';
import path from 'node:path';
import { pathToFileURL } from 'node:url';

const [pkgArg, outArg] = process.argv.slice(2);
if (!pkgArg || !outArg) throw Error('Usage: node extract.mjs <extracted package dir> <output dir>');
const pkg = path.resolve(pkgArg), out = path.resolve(outArg);
fs.mkdirSync(out, { recursive: true });
const write = (file, value) => fs.writeFileSync(path.join(out, file + '.json'), JSON.stringify(value, null, 2) + '\n');
const rel = f => path.relative(pkg, f);
const root = path.join(pkg, 'dist/index.d.ts');
const runtime = await import(pathToFileURL(path.join(pkg, 'dist/index.js')).href);
const files = fs.readdirSync(path.join(pkg, 'dist'), { recursive: true }).filter(f=>f.endsWith('.js')).sort();
const program = ts.createProgram(files.map(f=>path.join(pkg,'dist',f.replace(/\.js$/,'.d.ts'))), {
  strict: true, target: ts.ScriptTarget.ES2022, module: ts.ModuleKind.NodeNext
});
const check = program.getTypeChecker();
const source = program.getSourceFile(root);
const loc = node => {
  const sf = node.getSourceFile();
  return { file: rel(sf.fileName), line: sf.getLineAndCharacterOfPosition(node.getStart(sf)).line + 1 };
};
const clean = n => n.getText().replace(/\r/g, '');
const publicMember = n => !n.modifiers?.some(m => [ts.SyntaxKind.PrivateKeyword, ts.SyntaxKind.ProtectedKeyword].includes(m.kind));
const declarations = s => s.declarations?.filter(d => !ts.isExportSpecifier(d)) ?? [];
const members = [], types = [], config = [];
const methodNode = n => ts.isMethodDeclaration(n) || ts.isMethodSignature(n) || ts.isConstructorDeclaration(n) || ts.isGetAccessor(n) || ts.isSetAccessor(n);
const signature = n => {
  const sig = n.parameters ? check.getSignatureFromDeclaration(n) : undefined;
  return {
    parameters: (n.parameters ?? []).map(p => ({ name: clean(p.name), type: p.type ? clean(p.type) : undefined, optional: Boolean(p.questionToken || p.initializer), rest: Boolean(p.dotDotDotToken), declaration: clean(p) })),
    returnType: n.type ? clean(n.type) : sig ? check.typeToString(check.getReturnTypeOfSignature(sig), n, ts.TypeFormatFlags.NoTruncation).replaceAll(pkg + '/', '') : undefined
  };
};
const indexed = new Set();
const rows = check.getExportsOfModule(check.getSymbolAtLocation(source)).sort((a,b) => a.name.localeCompare(b.name)).map(s => {
  const target = s.flags & ts.SymbolFlags.Alias ? check.getAliasedSymbol(s) : s;
  const hasRuntime = Object.hasOwn(runtime, s.name);
  const ds = declarations(target);
  if (!ds.length) throw Error('No declaration: ' + s.name);
  const records = ds.map(n => {
    const kind = ts.SyntaxKind[n.kind];
    const meta = {kind, ...loc(n)};
    if (ts.isClassDeclaration(n) || ts.isInterfaceDeclaration(n)) {
      const entries = n.members.filter(publicMember).map(m => {
        const name = m.name?.getText() ?? (ts.isConstructorDeclaration(m) ? 'constructor' : '[signature]');
        const item = {name, ...loc(m), kind: ts.SyntaxKind[m.kind], signature: clean(m),
          optional: Boolean(m.questionToken), static: Boolean(m.modifiers?.some(x=>x.kind === ts.SyntaxKind.StaticKeyword)),
          ...signature(m)};
        if (ts.isClassDeclaration(n) && methodNode(m)) {
          const fn = runtime[s.name];
          const holder = item.static ? fn : fn?.prototype;
          const available = name === 'constructor' ? typeof fn === 'function' : Boolean(holder && name in holder);
          members.push({owner: s.name, ...item, visibility: 'public', runtime: available,
            verification: available ? 'published declaration and runtime member' : 'published declaration only'});
        }
        if (s.name === 'SupersoConfigOptions') config.push(item);
        return item;
      });
      const header = clean(n).split(/\{\s*\n/)[0];
      return {...meta, signature: header, members: entries};
    }
    const result = {...meta, signature: ts.isVariableDeclaration(n) ? 'const ' + clean(n) : clean(n), ...signature(n)};
    return result;
  });
  const item = {
    name: s.name, module: records[0].file.split('/')[2] ?? 'root', visibility: 'package root',
    runtime: hasRuntime ? typeof runtime[s.name] : false,
    verification: hasRuntime ? 'declaration and runtime namespace' : 'published declaration; no runtime namespace member',
    declarations: records
  };
  if (ds.some(n => ts.isInterfaceDeclaration(n) || ts.isTypeAliasDeclaration(n) || ts.isEnumDeclaration(n))) types.push(item);
  indexed.add(s.name);
  return item;
});
const orphan = Object.keys(runtime).filter(n => !indexed.has(n));
if (orphan.length) throw Error('Runtime-only names: ' + orphan.join(', '));
// Runtime object surfaces returned by shipped factories/public properties. Standalone
// interface declarations and callback fields supplied by the caller are not methods.
const backedNames = ['IChatModule','IConversationSession','IAIProvidersModule','IModelsModule',
  'DatabaseChannels','DatabaseChannelHandle','WebSocketLike','MediaSocketLike'];
const backed = [];
for (const name of backedNames) {
 const sym = check.getExportsOfModule(check.getSymbolAtLocation(source)).find(s=>s.name===name);
 const target = sym.flags & ts.SymbolFlags.Alias ? check.getAliasedSymbol(sym) : sym;
 for (const decl of declarations(target)) {
  const walk = (list, prefix='') => { for (const m of list) {
   const memberName = prefix+(m.name?.getText()??'[signature]');
   if(ts.isMethodSignature(m)||ts.isCallSignatureDeclaration(m)) backed.push({owner:name,name:memberName,...loc(m),kind:ts.SyntaxKind[m.kind],signature:clean(m),...signature(m),verification:'public property/factory-backed interface; shipped implementation inspected'});
   else if(m.type && ts.isTypeLiteralNode(m.type)) walk(m.type.members,memberName+'.');
  }};
  if(ts.isInterfaceDeclaration(decl)) walk(decl.members);
 }
}
write('runtime-interface-callables', backed);
write('public-exports', rows);
write('public-methods', members);
write('types', types);
write('configuration', config);

const subpaths = [], deepOnly = new Map();
for (const f of files) {
  const dts = path.join(pkg,'dist',f.replace(/\.js$/,'.d.ts'));
  const js = path.join(pkg,'dist',f);
  const ns = await import(pathToFileURL(js).href);
  const sf = program.getSourceFile(dts);
  const symbol = check.getSymbolAtLocation(sf);
  const exported = symbol ? check.getExportsOfModule(symbol) : [];
  const names = exported.sort((a,b)=>a.name.localeCompare(b.name)).map(s=>{
    const target = s.flags & ts.SymbolFlags.Alias ? check.getAliasedSymbol(s) : s;
    const available = Object.hasOwn(ns,s.name);
    const ds = declarations(target);
    const alsoAtRoot = Boolean(rows.find(x=>x.name===s.name && ds.some(d=>x.declarations.some(rec=>rec.file===loc(d).file&&rec.line===loc(d).line))));
    const record = {name:s.name, root:alsoAtRoot, runtime:available?typeof ns[s.name]:false, evidence:ds.map(loc)};
    if (!alsoAtRoot) {
      const id = s.name + ' at ' + ds.map(d=>loc(d).file+':'+loc(d).line).join(',');
      const old = deepOnly.get(id);
      if (!old) {
        const signatures = ds.map(d=>({...loc(d), signature:clean(d),
          ...(ts.isClassDeclaration(d)?{members:d.members.filter(publicMember).map(m=>({
            name:m.name?.getText()??'constructor',...loc(m),signature:clean(m),...signature(m)
          }))}:{}),...signature(d)}));
        deepOnly.set(id,{...record,declarations:signatures,subpaths:[rel(js)]});
      } else old.subpaths.push(rel(js));
    }
    return record;
  });
  const runtimeOnly = Object.keys(ns).filter(n=>!names.some(x=>x.name===n));
  if (runtimeOnly.length) throw Error('Runtime-only names in '+f+': '+runtimeOnly.join(', '));
  subpaths.push({specifier:'supersosdk/'+rel(js), runtime:rel(js), declarations:rel(dts), exports:names});
}
write('subpaths',subpaths);
write('deep-only',Array.from(deepOnly.values()));
const endpoints = [], transports = [], calls = [];
const verbs = { get: 'GET', post: 'POST', put: 'PUT', patch: 'PATCH', delete: 'DELETE', postFormData: 'POST' };
for (const f of files) {
  const absolute = path.join(pkg,'dist',f);
  const sf = ts.createSourceFile(absolute, fs.readFileSync(absolute,'utf8'), ts.ScriptTarget.Latest, true);
  const container = (n, test) => { for(let p=n.parent;p;p=p.parent) if (test(p)) return p; };
  const lookup = (n, name) => {
    let result;
    const scopes = [];
    for(let p=n.parent;p;p=p.parent) if(ts.isBlock(p)||ts.isSourceFile(p)) scopes.push(p);
    for (const scope of scopes) {
      for(const st of scope.statements) {
        if (st.getStart() > n.getStart()) break;
        if(ts.isVariableStatement(st)) for(const d of st.declarationList.declarations)
          if (d.name.getText()===name) result=d.initializer;
      }
      if(result) return result;
    }
  };
  const resolve = (arg, seen = new Set()) => {
    if (!arg || seen.has(arg)) return undefined;
    seen.add(arg);
    if (ts.isIdentifier(arg)) {
      const init = lookup(arg, arg.text);
      if (init) return resolve(init, seen);
    }
    return clean(arg);
  };
  function visit(n) {
    if (ts.isCallExpression(n) || ts.isNewExpression(n)) {
      const callee = n.expression.getText();
      const fn = container(n, x=>ts.isMethodDeclaration(x)||ts.isFunctionDeclaration(x)||ts.isConstructorDeclaration(x));
      const klass = container(n, ts.isClassDeclaration);
      const owner = klass?.name?.text ?? null, operation = fn?.name?.getText() ?? (fn && ts.isConstructorDeclaration(fn) ? 'constructor' : null);
      const args = n.arguments ?? [];
      const action = callee.split('.').at(-1);
      const evidence = {...loc(n), owner, operation, callee, arguments: args.map(a=>clean(a))};
      if (args.length && ((action === 'joinAndStore') || (owner && ['act','self','action','decide'].includes(action)))) calls.push(evidence);
      const resolvedCallee = resolve(n.expression);
      if (/(^|\.)(fetch|WebSocket|XMLHttpRequest|globalWebSocket|createWebSocket|createMediaSocket)$/.test(resolvedCallee) || /\.resolveUrl$/.test(callee)) {
        transports.push(resolvedCallee === callee ? evidence : {...evidence, resolvedCallee});
      }
      if ((Object.hasOwn(verbs, action) || action === 'request') && /\b(http|client)\./i.test(callee)) {
        const offset = action==='request' ? 1 : 0;
        const pathArg = args[offset], body = action==='get' ? undefined : args[offset+1];
        const opts = args[offset+(action==='get'?1:2)];
        endpoints.push({...evidence, method: verbs[action] ?? resolve(args[0]), path: resolve(pathArg),
          body: resolve(body), options: resolve(opts),
          verification: 'published runtime call site'});
      }
    }
    ts.forEachChild(n,visit);
  }
  visit(sf);
}
write('http-candidates', endpoints);
const unquote = x => /^[`'"]/.test(x) ? x.slice(1, -1) : x;
const params = x => x.replace(/\$\{(?:seg\(|encodeSegment\(|encodeURIComponent\()?(\w+)\)?\}/g, ':$1');
function template(x) {
  const m = /^(sessionParticipantPath|sessionPath|voiceRoomPath)\(([^,()]+)(?:, (participantId))?(?:, (.+))?\)$/.exec(x);
  if (!m) return params(unquote(x));
  const [,helper,id,,tail] = m;
  const base = helper === 'voiceRoomPath' ? '/media/voice-rooms/' : '/media/sessions/';
  return base + ':' + id + (helper === 'sessionParticipantPath' ? '/participants/:participantId' : '') + (tail ? params(unquote(tail)) : '');
}
const routes = endpoints.flatMap(row=>{
  const base = {...row, pathExpression: row.path, path: template(row.path), module: row.file.split('/')[2]};
  const alias = e => e.owner ? e.owner + '.' + e.operation : e.operation;
  if (row.operation === 'joinAndStore') return [
    {...base, resolution:'caller-supplied path (advanced helper)', path:null, sdkOperation:'joinAndStore'},
    ...calls.filter(c=>c.callee==='joinAndStore').map(c=>({...base,path:template(c.arguments[2]), sdkOperation:alias(c), dispatch:{file:c.file,line:c.line,arguments:c.arguments}}))
  ];
  if (base.module === 'media' && ['act','self','action','decide'].includes(row.operation)) {
    return calls.filter(c=>c.owner===row.owner && c.callee==='this.'+row.operation).map(c=>({...base,
      path:base.path.replace(/:(action|decision)$/,unquote(c.arguments[2])),
      sdkOperation:alias(c), dispatch:{file:c.file,line:c.line,arguments:c.arguments}
    }));
  }
  return [{...base,sdkOperation:alias(row)}];
});
write('http-endpoints', routes);
write('transport-call-sites', transports);
const errors = ts.getPreEmitDiagnostics(program);
write('declaration-diagnostics', errors.map(d=>({code:d.code, file:d.file?rel(d.file.fileName):null,line:d.file&&d.start!=null?d.file.getLineAndCharacterOfPosition(d.start).line+1:null,message:ts.flattenDiagnosticMessageText(d.messageText,' ')})));
console.log(JSON.stringify({exports:rows.length,runtime:Object.keys(runtime).length,classMemberDeclarations:members.length,types:types.length,config:config.length,httpCandidates:endpoints.length,transportSites:transports.length,declarationDiagnostics:errors.length}));
