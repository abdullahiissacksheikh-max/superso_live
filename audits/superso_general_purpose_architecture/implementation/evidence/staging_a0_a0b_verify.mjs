// ARCH-03/04 Staging verification. Usage (repo root):
//   node <this> <published supersosdk package dir> http://localhost:8081
// Reads STAGING_DEVELOPER_EMAIL/PASSWORD from local/.env.accounts (never printed).
// Creates a disposable project "ARCH-03 A0 verification <ts>" in local Staging only.
import fs from 'node:fs';
const [pkgDir, origin] = process.argv.slice(2);
if (!origin || !/^http:\/\/(localhost|127\.0\.0\.1):8081$/.test(origin)) throw new Error('Staging origin only');
const env = Object.fromEntries(fs.readFileSync('local/.env.accounts', 'utf8').split('\n').filter(l => /^[A-Z_]+=/.test(l)).map(l => [l.slice(0, l.indexOf('=')), l.slice(l.indexOf('=') + 1)]));
const { Superso } = await import(pkgDir + '/dist/index.js');
const results = []; const ok = (name, pass, detail = '') => { results.push({ name, pass, detail }); console.log(`${pass ? 'PASS' : 'FAIL'}  ${name}${detail ? '  — ' + detail : ''}`); };
async function owner(method, path, body, jwt) {
  const r = await fetch(origin + '/api/v1' + path, { method, headers: { 'Content-Type': 'application/json', ...(jwt ? { Authorization: 'Bearer ' + jwt } : {}) }, body: body ? JSON.stringify(body) : undefined });
  const j = await r.json().catch(() => ({})); return { status: r.status, j };
}
const login = await owner('POST', '/admin/login', { email: env.STAGING_DEVELOPER_EMAIL, password: env.STAGING_DEVELOPER_PASSWORD });
const jwt = login.j?.data?.access_token || login.j?.data?.token; if (!jwt) throw new Error('owner login failed: ' + login.status);
const proj = await owner('POST', '/projects/', { name: 'ARCH-03 A0 verification ' + Date.now(), description: 'disposable', environment: 'development', region: 'africa', timezone: 'UTC', color: 'blue' }, jwt);
const pid = proj.j?.data?.id; if (!pid) throw new Error('project create failed: ' + proj.status + JSON.stringify(proj.j).slice(0, 200));
const key = await owner('POST', `/projects/${pid}/api-keys/`, { name: 'a0', permissions: ['read', 'write', 'delete'], allowed_domains: [], allowed_ips: [], expires_in: '30d' }, jwt);
const apiKey = key.j?.data?.plain_key; if (!apiKey) throw new Error('key create failed: ' + key.status);
const setRules = async (rules) => {
  const u = await owner('PUT', `/projects/${pid}/database/rules`, { collection: 'secrets', rules }, jwt);
  const d = await owner('POST', `/projects/${pid}/database/rules/deploy`, { collection: 'secrets' }, jwt);
  if (u.status >= 300 || d.status >= 300) throw new Error('rules ' + u.status + '/' + d.status);
};
const docCount = async () => { const r = await owner('GET', `/projects/${pid}/database/collections/secrets/documents?limit=100`, null, jwt); return r.j?.data?.total ?? r.j?.data?.documents?.length; };
const base = origin + '/v1';
const anon = new Superso({ baseUrl: base, apiKey });
const user = new Superso({ baseUrl: base, apiKey });
const email = `a0-${Date.now()}@example.test`;
await setRules({ read: 'public', write: 'public' });
await anon.database.collections.create?.('secrets').catch(() => {});
await anon.database.documents.create('secrets', { v: 'original' }, 'd1');
const reg = await user.auth.register({ email, password: 'Correct-Horse-9x!', full_name: 'A0 Test' });
const lg = await user.auth.login({ email, password: 'Correct-Horse-9x!' });
const token = lg?.data?.access_token; user.setAccessToken(token);
const expectDenied = async (label, fn) => { const before = await docCount(); try { await fn(); ok(label, false, 'request succeeded'); } catch (e) { ok(label, e.status === 403 && /ACCESS_DENIED|denied/i.test(JSON.stringify(e.details ?? '') + e.message), `${e.status} ${e.name}`); } const after = await docCount(); ok(label + ' — no side effect', before === after, `${before} → ${after}`); };
await setRules({ read: false, write: false });
await expectDenied('deny-all key-only list', () => anon.database.documents.list('secrets'));
await expectDenied('deny-all key-only get', () => anon.database.documents.get('secrets', 'd1'));
await expectDenied('deny-all key-only create', () => anon.database.documents.create('secrets', { v: 'x' }, 'x1'));
await expectDenied('deny-all key-only update', () => anon.database.documents.update('secrets', 'd1', { v: 'pwned' }));
await expectDenied('deny-all key-only delete', () => anon.database.documents.delete('secrets', 'd1'));
await expectDenied('deny-all key-only query', () => anon.database.query({ collection: 'secrets' }));
await expectDenied('deny-all signed-in get', () => user.database.documents.get('secrets', 'd1'));
await setRules({ read: 'auth', write: 'auth' });
await expectDenied('auth rule key-only get', () => anon.database.documents.get('secrets', 'd1'));
try { const r = await user.database.documents.get('secrets', 'd1'); ok('auth rule signed-in get allowed', r?.data?.data?.v === 'original'); } catch (e) { ok('auth rule signed-in get allowed', false, `${e.status} ${e.message}`); }
try { await anon.database.collections.delete('secrets'); ok('key-only collection delete denied', false, 'succeeded'); } catch (e) { ok('key-only collection delete denied', e.status === 403, String(e.status)); }
// Realtime
const wsUrl = (t) => base.replace(/^http/, 'ws') + '/realtime?api_key=' + encodeURIComponent(apiKey) + (t ? '&token=' + encodeURIComponent(t) : '');
function subscribe(t, channel) {
  return new Promise((resolve) => {
    const ws = new WebSocket(wsUrl(t)); const seen = []; let resolved = false;
    ws.onmessage = (m) => { const msg = JSON.parse(m.data); seen.push(msg); if (msg.type === 'connected') ws.send(JSON.stringify({ type: 'subscribe', channel, id: 's1' })); if (!resolved && (msg.type === 'subscribed' || msg.type === 'error')) { resolved = true; resolve({ ws, first: msg, seen }); } };
    ws.onerror = () => { if (!resolved) { resolved = true; resolve({ ws, first: { type: 'socket-error' }, seen }); } };
    setTimeout(() => { if (!resolved) { resolved = true; resolve({ ws, first: { type: 'timeout' }, seen }); } }, 4000);
  });
}
const a = await subscribe(null, 'database:secrets');
ok('realtime anonymous subscribe denied (auth rule)', a.first.type === 'error' && a.first.code === 'ACCESS_DENIED', JSON.stringify(a.first).slice(0, 120));
const s = await subscribe(token, 'database:secrets');
ok('realtime signed-in subscribe allowed (per-project token now authenticates)', s.first.type === 'subscribed', JSON.stringify(s.first).slice(0, 120));
await user.database.documents.create('secrets', { v: 'live' }, 'live1');
await new Promise(r => setTimeout(r, 4000));
ok('realtime signed-in receives event', s.seen.some(m => m.type === 'event'));
await setRules({ read: false, write: 'auth' });
const n = s.seen.length; await user.database.documents.create('secrets', { v: 'after-revoke' }, 'live2');
await new Promise(r => setTimeout(r, 4000));
ok('realtime: no event after read rule revoked', !s.seen.slice(n).some(m => m.type === 'event'));
a.ws.close(); s.ws.close();
fs.writeFileSync(process.env.OUT || '/dev/stdout', JSON.stringify({ date: new Date().toISOString(), project: 'disposable ARCH-03 project (id redacted)', results }, null, 1));
console.log(`\n${results.filter(r => r.pass).length}/${results.length} passed`);
process.exit(results.every(r => r.pass) ? 0 : 1);
