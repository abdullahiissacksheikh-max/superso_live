// ARCH-09 Staging check of the owner APIs the dashboard uses. Usage (repo root):
//   node <this> http://localhost:8081
// Reads STAGING_DEVELOPER_* from local/.env.accounts (never printed).
import fs from 'node:fs';
const [origin] = process.argv.slice(2);
if (!/^http:\/\/(localhost|127\.0\.0\.1):8081$/.test(origin || '')) throw new Error('Staging origin only');
const env = Object.fromEntries(fs.readFileSync('local/.env.accounts', 'utf8').split('\n').filter(l => /^[A-Z_]+=/.test(l)).map(l => [l.slice(0, l.indexOf('=')), l.slice(l.indexOf('=') + 1)]));
const results = []; const ok = (n, p, d = '') => { results.push({ name: n, pass: p, detail: d }); console.log(`${p ? 'PASS' : 'FAIL'}  ${n}${d ? '  — ' + d : ''}`); };
const req = async (m, p, b, jwt) => { const r = await fetch(origin + '/api/v1' + p, { method: m, headers: { 'Content-Type': 'application/json', ...(jwt ? { Authorization: 'Bearer ' + jwt } : {}) }, body: b ? JSON.stringify(b) : undefined }); return { status: r.status, j: await r.json().catch(() => ({})) }; };
const l = await req('POST', '/admin/login', { email: env.STAGING_DEVELOPER_EMAIL, password: env.STAGING_DEVELOPER_PASSWORD });
const jwt = l.j?.data?.access_token || l.j?.data?.token;
const pid = (await req('POST', '/projects/', { name: 'ARCH-09 D API ' + Date.now(), description: 'disposable', environment: 'development', region: 'africa', timezone: 'UTC', color: 'blue' }, jwt)).j?.data?.id;
ok('project created', !!pid);
const role = { role: { collection: 'members', field: 'role', in: ['admin'] } };
await req('PUT', `/projects/${pid}/database/rules`, { collection: 'members', rules: { read: 'auth', write: false } }, jwt);
await req('POST', `/projects/${pid}/database/rules/deploy`, { collection: 'members' }, jwt);
const s = await req('PUT', `/projects/${pid}/security/policies/users.read`, { expression: role }, jwt);
ok('save users.read role policy (picker output shape)', s.status === 200, String(s.status));
const nested = { any: [role, { all: ['auth', { role: { collection: 'members', field: 'role', in: ['owner_role'] } }] }] };
ok('save nested any/all policy', (await req('PUT', `/projects/${pid}/security/policies/notifications.send`, { expression: nested }, jwt)).status === 200);
const g = await req('GET', `/projects/${pid}/security/policies`, null, jwt);
const ur = (g.j?.data || []).find(p => p.name === 'users.read');
ok('stored expression round-trips exactly', JSON.stringify(ur?.expression) === JSON.stringify(role), JSON.stringify(ur?.expression));
ok('reset policy to default', (await req('DELETE', `/projects/${pid}/security/policies/users.read`, null, jwt)).status === 200);
const rr = await req('PUT', `/projects/${pid}/database/rules`, { collection: 'notes', rules: { read: { any: ['owner', role] }, write: { owner_field: 'user_id' } } }, jwt);
ok('rule picker shapes accepted by rules API', rr.status === 200, String(rr.status));
ok('mode switch', (await req('PUT', `/projects/${pid}/security/modes/storage`, { mode: 'report_only' }, jwt)).status === 200);
ok('callback hosts without a WaafiPay gateway → 404', (await req('GET', `/projects/${pid}/payment/gateway/callback-hosts`, null, jwt)).status === 404);
ok('role review list', (await req('GET', `/projects/${pid}/security/role-sources/review`, null, jwt)).status === 200);
const failed = results.filter(r => !r.pass).length;
fs.writeFileSync(new URL('./staging_d_api_result.json', import.meta.url), JSON.stringify({ at: new Date().toISOString(), results }, null, 2));
console.log(`\n${results.length - failed}/${results.length} passed`); process.exit(failed ? 1 : 0);
