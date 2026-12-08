// ARCH-13 Staging verification: dashboard tenant isolation. Usage (repo root):
//   node <this> http://localhost:8081
// Reads STAGING_DEVELOPER_* and STAGING_SUPER_ADMIN_* from local/.env.accounts
// (never printed). Creates a disposable project owned by the developer.
import fs from 'node:fs';
const [origin] = process.argv.slice(2);
if (!/^http:\/\/(localhost|127\.0\.0\.1):8081$/.test(origin || '')) throw new Error('Staging origin only');
const env = Object.fromEntries(fs.readFileSync('local/.env.accounts', 'utf8').split('\n').filter(l => /^[A-Z_]+=/.test(l)).map(l => [l.slice(0, l.indexOf('=')), l.slice(l.indexOf('=') + 1)]));
const results = []; const ok = (n, p, d = '') => { results.push({ name: n, pass: p, detail: d }); console.log(`${p ? 'PASS' : 'FAIL'}  ${n}${d ? '  — ' + d : ''}`); };
const req = async (m, p, b, jwt) => { const r = await fetch(origin + '/api/v1' + p, { method: m, headers: { 'Content-Type': 'application/json', ...(jwt ? { Authorization: 'Bearer ' + jwt } : {}) }, body: b ? JSON.stringify(b) : undefined }); return { status: r.status, j: await r.json().catch(() => ({})) }; };
const login = async (e, p) => { const r = await req('POST', '/admin/login', { email: e, password: p }); return r.j?.data?.access_token || r.j?.data?.token; };
const dev = await login(env.STAGING_DEVELOPER_EMAIL, env.STAGING_DEVELOPER_PASSWORD);
const sup = await login(env.STAGING_SUPER_ADMIN_EMAIL, env.STAGING_SUPER_ADMIN_PASSWORD);
ok('developer login', !!dev); ok('second account (super admin) login', !!sup);
const proj = await req('POST', '/projects/', { name: 'ARCH-13 isolation ' + Date.now(), description: 'disposable', environment: 'development', region: 'africa', timezone: 'UTC', color: 'blue' }, dev);
const pid = proj.j?.data?.id; ok('developer creates disposable project', !!pid, String(proj.status));
for (const p of ['/payment/gateway', '/payment/transactions', '/database/rules', '/database/collections', '/stripe/gateway', '/ai/providers', '/storage/buckets', '/notifications/templates', '/api-keys/']) {
  const other = await req('GET', `/projects/${pid}${p}`, null, sup);
  ok(`non-owner GET ${p} → 404`, other.status === 404, String(other.status));
  const own = await req('GET', `/projects/${pid}${p}`, null, dev);
  ok(`owner GET ${p} not refused`, own.status !== 404 || own.j?.error?.code !== 'PROJECT_NOT_FOUND', String(own.status));
}
const w = await req('POST', `/projects/${pid}/payment/gateway`, { merchant_uid: 'X', api_user_id: 'x', api_key: 'x', environment: 'sandbox' }, sup);
ok('non-owner write refused (404)', w.status === 404, String(w.status));
const none = await req('GET', `/projects/${pid}/payment/gateway`);
ok('no session → 401', none.status === 401, String(none.status));
const failed = results.filter(r => !r.pass).length;
fs.writeFileSync(new URL('./staging_arch13_result.json', import.meta.url), JSON.stringify({ at: new Date().toISOString(), results }, null, 2));
console.log(`\n${results.length - failed}/${results.length} passed`); process.exit(failed ? 1 : 0);
