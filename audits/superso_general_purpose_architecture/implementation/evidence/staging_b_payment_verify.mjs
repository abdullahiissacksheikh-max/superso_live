// ARCH-07 (workstream B) Staging verification. Usage (repo root):
//   node <this> http://localhost:8081
// Reads STAGING_DEVELOPER_EMAIL/PASSWORD from local/.env.accounts (never printed).
// Creates a disposable project in local Staging only. No payment gateway is
// configured, so no request can reach WaafiPay or Stripe: provider behaviour
// is covered by the fake-provider integration tests (arch07_payment_test.go).
import fs from 'node:fs';
const [origin] = process.argv.slice(2);
if (!origin || !/^http:\/\/(localhost|127\.0\.0\.1):8081$/.test(origin)) throw new Error('Staging origin only');
const env = Object.fromEntries(fs.readFileSync('local/.env.accounts', 'utf8').split('\n').filter(l => /^[A-Z_]+=/.test(l)).map(l => [l.slice(0, l.indexOf('=')), l.slice(l.indexOf('=') + 1)]));
const results = []; const ok = (name, pass, detail = '') => { results.push({ name, pass, detail }); console.log(`${pass ? 'PASS' : 'FAIL'}  ${name}${detail ? '  — ' + detail : ''}`); };
async function req(method, path, body, headers = {}) {
  const r = await fetch(origin + path, { method, headers: { 'Content-Type': 'application/json', ...headers }, body: body ? JSON.stringify(body) : undefined });
  const j = await r.json().catch(() => ({})); return { status: r.status, j, h: r.headers };
}
const owner = (m, p, b, jwt) => req(m, '/api/v1' + p, b, jwt ? { Authorization: 'Bearer ' + jwt } : {});
const login = await owner('POST', '/admin/login', { email: env.STAGING_DEVELOPER_EMAIL, password: env.STAGING_DEVELOPER_PASSWORD });
const jwt = login.j?.data?.access_token || login.j?.data?.token; if (!jwt) throw new Error('owner login failed: ' + login.status);
const proj = await owner('POST', '/projects/', { name: 'ARCH-07 B verification ' + Date.now(), description: 'disposable', environment: 'development', region: 'africa', timezone: 'UTC', color: 'blue' }, jwt);
const pid = proj.j?.data?.id; if (!pid) throw new Error('project create failed: ' + proj.status);
const mkKey = async (name, permissions) => {
  const k = await owner('POST', `/projects/${pid}/api-keys/`, { name, permissions, allowed_domains: [], allowed_ips: [], expires_in: '30d' }, jwt);
  return { status: k.status, key: k.j?.data?.plain_key };
};
const plain = await mkKey('public', ['read', 'write', 'delete']);
const admin = await mkKey('users-admin', ['read', 'write', 'delete', 'users:admin']);
const server = await mkKey('server', ['read', 'write', 'delete', 'payments:server']);
ok('payments:server key can be created', !!server.key, String(server.status));
const H = (key, extra = {}) => ({ 'X-API-Key': key, ...extra });

// 1. Merchant-side mutations need payments:server.
for (const [label, key] of [['public key', plain.key], ['users:admin key', admin.key]]) {
  for (const path of ['/v1/payment/refund', '/v1/payment/reversal', '/v1/payment/commit', '/v1/payment/cancel', '/v1/stripe/refund', '/v1/stripe/payment-intents/pi_x/capture', '/v1/stripe/payment-intents/pi_x/cancel']) {
    const r = await req('POST', path, { transaction_id: 't', amount: 1 }, H(key));
    ok(`${label} ${path} → 403 TRUSTED_KEY_REQUIRED`, r.status === 403 && r.j?.error?.code === 'TRUSTED_KEY_REQUIRED', String(r.status));
  }
}
// The /v1/v1 compatibility alias is covered by the same gate.
{
  const r = await req('POST', '/v1/v1/payment/refund', { transaction_id: 't', amount: 1 }, H(plain.key));
  ok('legacy /v1/v1 refund alias also gated', r.status === 403 && r.j?.error?.code === 'TRUSTED_KEY_REQUIRED', String(r.status));
}
// 2. A server key passes the gate (no gateway configured → gateway error, no provider call).
{
  const r = await req('POST', '/v1/payment/refund', { transaction_id: 't', amount: 1 }, H(server.key));
  ok('server key passes the scope gate (gateway not configured)', r.status !== 403 && r.status < 500, String(r.status));
}
// 3. Invalid user token is ignored on payment routes (no 401).
{
  const r = await req('POST', '/v1/payment/purchase', { phone: '252610000000', amount: 1, reference_id: 'r-' + Date.now() }, H(plain.key, { Authorization: 'Bearer not-a-token' }));
  ok('invalid token ignored on purchase (no 401)', r.status !== 401, String(r.status));
}
// 4. Order references: an unprotected or missing order is refused before any gateway work.
{
  const r = await req('POST', '/v1/payment/purchase', { phone: '252610000000', reference_id: 'r-o-' + Date.now(), order: { collection: 'orders', doc_id: 'none' } }, H(plain.key));
  ok('order reference to a missing/unprotected document → 422 ORDER_NOT_PAYABLE', r.status === 422 && r.j?.error?.code === 'ORDER_NOT_PAYABLE', String(r.status));
}
// 5. Status of an unrecorded reference → 404 (never sent to the provider).
{
  const r = await req('GET', '/v1/payment/status?reference_id=never-recorded', null, H(plain.key));
  ok('status of an unrecorded reference → 404', r.status === 404, String(r.status));
}
// 6. Stripe webhook without configuration → 404; bad project id → 404.
{
  const r = await req('POST', `/v1/stripe/webhook/${pid}`, { id: 'evt_x' }, { 'Stripe-Signature': 't=1,v1=bad' });
  ok('Stripe webhook for an unconfigured project → 404', r.status === 404, String(r.status));
  const r2 = await req('POST', '/v1/stripe/webhook/not-a-uuid', {}, {});
  ok('Stripe webhook with an invalid project id → 404', r2.status === 404, String(r2.status));
}
// 7. CORS allows the Idempotency-Key header.
{
  const r = await fetch(origin + '/v1/stripe/refund', { method: 'OPTIONS', headers: { Origin: 'http://localhost:5174', 'Access-Control-Request-Method': 'POST', 'Access-Control-Request-Headers': 'idempotency-key,x-api-key,content-type' } });
  const allowed = (r.headers.get('access-control-allow-headers') || '').toLowerCase();
  ok('CORS preflight allows Idempotency-Key', allowed.includes('idempotency-key'), allowed || String(r.status));
}
const failed = results.filter(r => !r.pass).length;
fs.writeFileSync(new URL('./staging_b_payment_result.json', import.meta.url), JSON.stringify({ at: new Date().toISOString(), project: 'disposable ARCH-07 B verification', results }, null, 2));
console.log(`\n${results.length - failed}/${results.length} passed`);
process.exit(failed ? 1 : 0);
