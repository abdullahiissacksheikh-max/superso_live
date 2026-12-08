// ARCH-08 (workstream C) Staging verification. Usage (repo root):
//   node <this> http://localhost:8081
// Reads STAGING_DEVELOPER_* and STAGING_SUPER_ADMIN_* from local/.env.accounts
// (never printed). Creates a disposable project and disposable end users in
// local Staging only. No provider is called: notification/storage/AI
// requests are refused by policy before any provider work.
import fs from 'node:fs';
const [origin] = process.argv.slice(2);
if (!/^http:\/\/(localhost|127\.0\.0\.1):8081$/.test(origin || '')) throw new Error('Staging origin only');
const env = Object.fromEntries(fs.readFileSync('local/.env.accounts', 'utf8').split('\n').filter(l => /^[A-Z_]+=/.test(l)).map(l => [l.slice(0, l.indexOf('=')), l.slice(l.indexOf('=') + 1)]));
const results = []; const ok = (n, p, d = '') => { results.push({ name: n, pass: p, detail: d }); console.log(`${p ? 'PASS' : 'FAIL'}  ${n}${d ? '  — ' + d : ''}`); };
async function req(m, p, b, h = {}) {
  const r = await fetch(origin + p, { method: m, headers: { 'Content-Type': 'application/json', ...h }, body: b ? JSON.stringify(b) : undefined });
  return { status: r.status, j: await r.json().catch(() => ({})), h: r.headers };
}
const code = (r) => r.j?.error?.code;
const owner = (m, p, b, jwt) => req(m, '/api/v1' + p, b, jwt ? { Authorization: 'Bearer ' + jwt } : {});
const login = async (e, pw) => { const r = await owner('POST', '/admin/login', { email: e, password: pw }); return r.j?.data?.access_token || r.j?.data?.token; };
const dev = await login(env.STAGING_DEVELOPER_EMAIL, env.STAGING_DEVELOPER_PASSWORD);
const sup = await login(env.STAGING_SUPER_ADMIN_EMAIL, env.STAGING_SUPER_ADMIN_PASSWORD);
const proj = await owner('POST', '/projects/', { name: 'ARCH-08 C verification ' + Date.now(), description: 'disposable', environment: 'development', region: 'africa', timezone: 'UTC', color: 'blue' }, dev);
const pid = proj.j?.data?.id; ok('project created', !!pid, String(proj.status));
const key = (await owner('POST', `/projects/${pid}/api-keys/`, { name: 'c', permissions: ['read', 'write', 'delete'], allowed_domains: [], allowed_ips: [], expires_in: '30d' }, dev)).j?.data?.plain_key;
ok('ordinary key created', !!key);
const K = (tok) => ({ 'X-API-Key': key, ...(tok ? { Authorization: 'Bearer ' + tok } : {}) });

// Trusted key validation (owner API).
const tk = await owner('POST', `/projects/${pid}/api-keys/`, { name: 't', permissions: ['read', 'write'], allowed_domains: [], allowed_ips: [], expires_in: '30d', trusted_server: true }, dev);
ok('trusted key without allowed IPs refused (422)', tk.status === 422 && /TRUSTED_/.test(JSON.stringify(tk.j)), `${tk.status} ${code(tk) || ''}`);
const tk2 = await owner('POST', `/projects/${pid}/api-keys/`, { name: 't2', permissions: ['read'], allowed_domains: [], allowed_ips: ['10.1.2.3'], expires_in: '30d', trusted_server: true }, dev);
ok('trusted key with a private IP refused (422)', tk2.status === 422, `${tk2.status}`);

// End users.
const mkUser = async (tag) => {
  const email = `c-${tag}-${Date.now()}@example.test`;
  await req('POST', '/v1/auth/register', { email, password: 'Correct-Horse-9x!', full_name: 'C ' + tag }, K());
  const l = await req('POST', '/v1/auth/login', { email, password: 'Correct-Horse-9x!' }, K());
  return { token: l.j?.data?.access_token, id: l.j?.data?.user?.id };
};
const alice = await mkUser('alice'), bob = await mkUser('bob');
ok('two end users signed in', !!alice.token && !!bob.token);

// Owner rules + ownership filtering.
const rules = async (collection, r) => {
  const u = await owner('PUT', `/projects/${pid}/database/rules`, { collection, rules: r }, dev);
  if (u.status >= 300) return u;
  return owner('POST', `/projects/${pid}/database/rules/deploy`, { collection }, dev);
};
ok('owner rule saved and deployed', (await rules('notes', { read: 'owner', write: 'owner' })).status < 300);
const docs = '/v1/database/collections/notes/documents';
ok('alice creates her note', (await req('POST', docs, { doc_id: 'a1', data: { t: 'a' } }, K(alice.token))).status === 201);
ok('bob creates his note', (await req('POST', docs, { doc_id: 'b1', data: { t: 'b' } }, K(bob.token))).status === 201);
const la = await req('GET', docs, null, K(alice.token));
const ids = (la.j?.data?.documents || []).map(d => d.doc_id);
ok('alice lists only her own notes', la.status === 200 && ids.includes('a1') && !ids.includes('b1'), JSON.stringify(ids));
ok('alice cannot read bob\'s note (403)', (await req('GET', docs + '/b1', null, K(alice.token))).status === 403);
ok('key-only list under owner rule (403)', (await req('GET', docs, null, K())).status === 403);
const cnt = await req('POST', '/v1/database/count', { collection: 'notes' }, K(alice.token));
ok('count is filtered to alice', cnt.j?.data?.count === 1, JSON.stringify(cnt.j?.data));
const ex = await req('POST', '/v1/database/query', { collection: 'notes', explain: true }, K(alice.token));
ok('explain withheld from end users', ex.status === 200 && !ex.j?.data?.explain);

// Role-source protection.
ok('role rule over a writable collection refused (422)', await (async () => {
  await rules('members', { read: 'auth', write: 'auth' });
  const r = await owner('PUT', `/projects/${pid}/database/rules`, { collection: 'courses', rules: { read: 'auth', write: { role: { collection: 'members', field: 'role', in: ['admin'] } } } }, dev);
  return r.status === 422 && code(r) === 'ROLE_SOURCE_NOT_PROTECTED';
})());
const bad = await owner('PUT', `/projects/${pid}/database/rules`, { collection: 'x', rules: { read: 'admin', write: false } }, dev);
ok('unknown rule expression refused (400 INVALID_RULES)', bad.status === 400 && code(bad) === 'INVALID_RULES', `${bad.status}`);

// Security owner API.
const pol = await owner('GET', `/projects/${pid}/security/policies`, null, dev);
ok('owner lists policies', pol.status === 200 && Array.isArray(pol.j?.data), String(pol.status));
ok('non-owner refused on security API (404)', (await owner('GET', `/projects/${pid}/security/policies`, null, sup)).status === 404);
const modes = await owner('GET', `/projects/${pid}/security/modes`, null, dev);
ok('new project is enforced for notifications/storage/ai', modes.j?.data?.notifications === 'enforced' && modes.j?.data?.storage === 'enforced' && modes.j?.data?.ai === 'enforced', JSON.stringify(modes.j?.data));
ok('review list available', (await owner('GET', `/projects/${pid}/security/role-sources/review`, null, dev)).status === 200);

// Service policies (enforced new project, ordinary key).
const deny = async (label, m, p, b, tok) => { const r = await req(m, p, b, K(tok)); ok(label, r.status === 403 && code(r) === 'POLICY_DENIED', `${r.status} ${code(r) || ''}`); };
await deny('notifications send by a public key (403 POLICY_DENIED)', 'POST', '/v1/notifications/send', { user_id: alice.id, channel: 'inapp', title: 'x', body: 'x' });
await deny('notifications broadcast by a signed-in user (403)', 'POST', '/v1/notifications/broadcast', { title: 'x', body: 'x' }, alice.token);
await deny('storage bucket create by a public key (403)', 'POST', '/v1/storage/buckets', { name: 'b' });
await deny('AI chat without a signed-in user (403)', 'POST', '/v1/ai/chat', { messages: [{ role: 'user', content: 'hi' }] });
await deny('collection delete without database.manage (403)', 'DELETE', '/v1/database/collections/notes', null, alice.token);
const inbox = await req('GET', `/v1/notifications/inbox?user_id=${bob.id}`, null, K(alice.token));
ok('inbox of another user refused (403 FORBIDDEN_USER)', inbox.status === 403, `${inbox.status} ${code(inbox) || ''}`);

// User administration.
const lu = await req('GET', '/v1/users', null, K());
ok('/v1/users with an ordinary key refused (403)', lu.status === 403, `${lu.status} ${code(lu) || ''}`);
const cu = await req('POST', '/v1/users', { email: `x-${Date.now()}@example.test` }, K(alice.token));
ok('POST /v1/users by a user without policy refused (403 POLICY_DENIED)', cu.status === 403 && code(cu) === 'POLICY_DENIED', `${cu.status} ${code(cu) || ''}`);

const failed = results.filter(r => !r.pass).length;
fs.writeFileSync(new URL('./staging_c_authz_result.json', import.meta.url), JSON.stringify({ at: new Date().toISOString(), results }, null, 2));
console.log(`\n${results.length - failed}/${results.length} passed`); process.exit(failed ? 1 : 0);
