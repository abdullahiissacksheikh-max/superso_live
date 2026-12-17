// Extracts every backend route the JavaScript SDK (supersosdk) calls, from
// TypeScript source, without network access. Adapted from the skill
// inventory extractor (skills/superso-sdk/scripts/extract.mjs), which works on
// the published dist: same HTTP verb detection (http/client .get/.post/...
// and .request), same dispatch idea (media act/self/action/decide and
// joinAndStore), but generalised: path helpers are inlined from their source
// and raw path parameters are resolved through every caller.
//
// Usage: node js_routes.mjs <sdk src dir> <typescript module dir>
// Prints JSON: {files, sites, routes, unresolved, dynamic}
import fs from 'node:fs';
import path from 'node:path';
import { createRequire } from 'node:module';

const [srcArg, tsArg] = process.argv.slice(2);
if (!srcArg || !tsArg) throw Error('Usage: node js_routes.mjs <sdk src dir> <typescript dir>');
const src = path.resolve(srcArg);
const ts = createRequire(import.meta.url)(path.resolve(tsArg));
const sdkRoot = path.dirname(src);

const files = fs.readdirSync(src, { recursive: true })
  .filter(f => f.endsWith('.ts') && !f.endsWith('.d.ts') && !/(^|\/)(__tests__|tests?)\//.test(f) && !/\.(test|spec)\.ts$/.test(f))
  .sort();
const sources = files.map(f => ts.createSourceFile(path.join(src, f), fs.readFileSync(path.join(src, f), 'utf8'), ts.ScriptTarget.Latest, true));
const rel = sf => path.relative(sdkRoot, sf.fileName);
const loc = n => { const sf = n.getSourceFile(); return rel(sf) + ':' + (sf.getLineAndCharacterOfPosition(n.getStart(sf)).line + 1); };

const isFn = n => ts.isFunctionDeclaration(n) || ts.isMethodDeclaration(n) || ts.isConstructorDeclaration(n) || ts.isArrowFunction(n) || ts.isFunctionExpression(n);
const named = n => ts.isFunctionDeclaration(n) || ts.isMethodDeclaration(n) || ts.isConstructorDeclaration(n);
const up = (n, test) => { for (let p = n.parent; p; p = p.parent) if (test(p)) return p; };

// Global indexes: top-level functions by name, class methods by class.
const functions = new Map();
const calls = [];
for (const sf of sources) {
  const walk = n => {
    if (ts.isFunctionDeclaration(n) && n.name) {
      if (!functions.has(n.name.text)) functions.set(n.name.text, []);
      functions.get(n.name.text).push(n);
    }
    if (ts.isCallExpression(n)) calls.push(n);
    ts.forEachChild(n, walk);
  };
  walk(sf);
}

const lookupVar = (n, name) => {
  let result;
  for (let p = n.parent; p; p = p.parent) {
    if (!(ts.isBlock(p) || ts.isSourceFile(p))) continue;
    for (const st of p.statements) {
      if (st.getStart() > n.getStart()) break;
      if (ts.isVariableStatement(st)) for (const d of st.declarationList.declarations)
        if (ts.isIdentifier(d.name) && d.name.text === name && d.initializer) result = d.initializer;
    }
    if (result) return result;
  }
};
// The function-like declaring parameter `name` around node n (nearest first).
const paramOwner = (n, name) => {
  for (let p = n.parent; p; p = p.parent) {
    if (isFn(p)) {
      const i = p.parameters.findIndex(x => ts.isIdentifier(x.name) && x.name.text === name);
      if (i >= 0) return { fn: p, index: i, param: p.parameters[i] };
    }
  }
};
// Call sites of a named function-like.
const callersOf = fn => {
  if (ts.isMethodDeclaration(fn)) {
    const klass = up(fn, ts.isClassDeclaration);
    const name = fn.name.getText();
    return calls.filter(c => ts.isPropertyAccessExpression(c.expression) && c.expression.expression.kind === ts.SyntaxKind.ThisKeyword
      && c.expression.name.text === name && up(c, ts.isClassDeclaration) === klass);
  }
  if (ts.isFunctionDeclaration(fn) && fn.name) {
    return calls.filter(c => ts.isIdentifier(c.expression) && c.expression.text === fn.name.text);
  }
  return [];
};

const ENCODERS = new Set(['seg', 'encodeSegment', 'encodeURIComponent', 'String', 'encode']);
const unresolved = [];
const MAX = 400;
const cross = (a, b) => { const out = []; for (const x of a) for (const y of b) { out.push(x + y); if (out.length > MAX) throw Error('route expansion too large'); } return out; };

// Evaluates a path expression to every string it can take. Dynamic values that
// are encoded path segments become ':p'. Raw parameters are resolved through
// callers (dispatch). Each result carries its dispatch chain.
function evaluate(node, bindings, depth = 0) {
  if (depth > 12) return [{ v: ':?', via: [] }];
  const E = (n, b = bindings) => evaluate(n, b, depth + 1);
  const join = parts => parts.reduce((acc, list) => {
    const out = [];
    for (const a of acc) for (const x of list) { out.push({ v: a.v + x.v, via: [...a.via, ...x.via] }); if (out.length > MAX) throw Error('expansion too large'); }
    return out;
  }, [{ v: '', via: [] }]);
  if (ts.isParenthesizedExpression(node) || ts.isAsExpression(node) || ts.isNonNullExpression(node)) return E(node.expression);
  if (ts.isStringLiteral(node) || ts.isNoSubstitutionTemplateLiteral(node)) return [{ v: node.text, via: [] }];
  if (ts.isTemplateExpression(node)) {
    const parts = [[{ v: node.head.text, via: [] }]];
    for (const span of node.templateSpans) { parts.push(E(span.expression)); parts.push([{ v: span.literal.text, via: [] }]); }
    return join(parts);
  }
  if (ts.isBinaryExpression(node) && node.operatorToken.kind === ts.SyntaxKind.PlusToken) return join([E(node.left), E(node.right)]);
  if (ts.isConditionalExpression(node)) return [...E(node.whenTrue), ...E(node.whenFalse)];
  if (ts.isCallExpression(node)) {
    const callee = node.expression.getText();
    const short = callee.split('.').at(-1);
    if (ENCODERS.has(short) || (short === "id" && rel(node.getSourceFile()) === "src/functions/functions.ts")) return [{ v: ':p', via: [] }];
    if (/\.(toString|trim|toLowerCase)$/.test(callee) && ts.isPropertyAccessExpression(node.expression)) return E(node.expression.expression);
    // Inline a path helper: a function whose body returns one expression.
    const decls = ts.isIdentifier(node.expression) ? functions.get(node.expression.text) : undefined;
    const decl = decls && (decls.find(d => d.getSourceFile() === node.getSourceFile()) ?? decls[0]);
    const ret = decl?.body?.statements.length === 1 && ts.isReturnStatement(decl.body.statements[0]) ? decl.body.statements[0].expression : undefined;
    if (ret) {
      // Lazy binding: an argument is evaluated only if the helper uses it raw
      // (an encoded segment is just ':p' and needs no resolution).
      const b = new Map();
      decl.parameters.forEach((p, i) => {
        const arg = node.arguments[i] ?? p.initializer;
        b.set(p.name.getText(), arg ? { node: arg, bindings } : { v: '' });
      });
      return evaluate(ret, b, depth + 1);
    }
    unresolved.push({ site: loc(node), expression: node.getText(), reason: 'call not resolvable' });
    return [{ v: ':?', via: [] }];
  }
  if (ts.isIdentifier(node)) {
    const name = node.text;
    if (bindings.has(name)) {
      const bound = bindings.get(name);
      return 'v' in bound ? [{ v: bound.v, via: [] }] : evaluate(bound.node, bound.bindings, depth + 1);
    }
    const init = lookupVar(node, name);
    if (init) return E(init);
    const owner = paramOwner(node, name);
    if (owner && named(owner.fn)) {
      const sites = callersOf(owner.fn);
      if (!sites.length) return [{ v: ':p', via: [] }];
      return sites.flatMap(c => {
        const arg = c.arguments[owner.index] ?? owner.param.initializer;
        if (!arg) return [{ v: '', via: [loc(c)] }];
        return E(arg, new Map()).map(r => ({ v: r.v, via: [loc(c), ...r.via] }));
      });
    }
    if (owner) return [{ v: ':p', via: [] }];
    unresolved.push({ site: loc(node), expression: name, reason: 'identifier not resolvable' });
    return [{ v: ':?', via: [] }];
  }
  if (ts.isPropertyAccessExpression(node) || ts.isElementAccessExpression(node)) {
    // A dynamic value (e.g. options.id): treated as a path parameter.
    return [{ v: ':p', via: [] }];
  }
  unresolved.push({ site: loc(node), expression: node.getText(), reason: 'unsupported expression' });
  return [{ v: ':?', via: [] }];
}

const verbs = { get: 'GET', post: 'POST', put: 'PUT', patch: 'PATCH', delete: 'DELETE', postFormData: 'POST' };
const sites = [], routes = [], dynamic = [];
const operation = n => {
  const fn = up(n, named);
  const klass = up(n, ts.isClassDeclaration);
  const op = fn ? (fn.name ? fn.name.getText() : 'constructor') : null;
  return klass?.name ? klass.name.text + '.' + op : op;
};
const emit = (method, pathNode, n, kind) => {
  const site = loc(n);
  sites.push({ site, method, kind, expression: pathNode.getText(), operation: operation(n) });
  for (const r of evaluate(pathNode, new Map())) {
    routes.push({ method, path: r.v, kind, site, dispatch: r.via, operation: operation(n) });
  }
};
for (const c of calls) {
  const callee = c.expression.getText();
  const action = callee.split('.').at(-1);
  const args = c.arguments;
  if ((Object.hasOwn(verbs, action) || action === 'request') && /\b(http|client)\./i.test(callee)) {
    if (action === 'request') {
      const m = args[0] && (ts.isStringLiteral(args[0]) ? args[0].text : null);
      if (!m) { unresolved.push({ site: loc(c), expression: c.getText(), reason: 'request() verb not literal' }); continue; }
      emit(m.toUpperCase(), args[1], c, 'http');
    } else emit(verbs[action], args[0], c, 'http');
  } else if (action === 'resolveUrl' && args.length === 1 && /\bclient\b/.test(callee) && !/^src\/(client|config)\//.test(rel(c.getSourceFile()))) {
    // URL handed to a WebSocket or to browser navigation: a GET on the route.
    // The enclosing function decides which (it converts http -> ws for a socket).
    const fnText = (up(c, isFn) ?? c).getText();
    const socket = /replace\(\/\^http\/|WebSocket|wsUrl/.test(fnText);
    emit('GET', args[0], c, socket ? 'websocket' : 'navigation');
  } else if (/^(globalThis\.)?fetch$|XMLHttpRequest/.test(callee) && !/^src\/client\//.test(rel(c.getSourceFile()))) {
    // A request that bypasses HttpClient (e.g. an absolute CDN URL): reported as dynamic.
    dynamic.push({ method: 'GET', expression: args[0]?.getText() ?? '', site: loc(c), operation: operation(c), transport: callee });
  }
}
process.stdout.write(JSON.stringify({ files: files.length, sites, routes, unresolved, dynamic }, null, 1));
