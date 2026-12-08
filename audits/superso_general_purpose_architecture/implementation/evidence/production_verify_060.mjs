// Production verification of the deployed authorization contract with the
// published supersosdk@0.6.0. Run by the OWNER with a key of a DISPOSABLE
// Production project created for this check (read/write/delete, no domains,
// no IPs, not trusted). The key is read from the environment and never
// printed. Every call below is refused by authorization BEFORE any side
// effect: no user is registered (no email/SMS), nothing is charged, no
// document, file or notification is created.
//
//   mkdir /tmp/superso-prod-check && cd /tmp/superso-prod-check
//   npm init -y >/dev/null && npm i supersosdk@0.6.0
//   cp <repo>/audits/superso_general_purpose_architecture/implementation/evidence/production_verify_060.mjs .
//   SUPERSO_API_KEY='<disposable project key>' node production_verify_060.mjs > result.json
//
// Then delete the disposable project in the dashboard.
import { Superso, ConfigurationError, TrustedKeyRequiredError, PolicyDeniedError, PermissionError } from 'supersosdk';

const key = process.env.SUPERSO_API_KEY;
if (!key) throw new Error('set SUPERSO_API_KEY (disposable Production project key)');
// SUPERSO_VERIFY_STAGING=1 dry-runs the same checks against local Staging.
const ORIGIN = process.env.SUPERSO_VERIFY_STAGING === '1' ? 'http://localhost:8081' : 'https://api.superso.live';
const BASE = ORIGIN + '/v1';
const results = [];
const ok = (name, pass, detail = '') => { results.push({ name, pass, detail }); console.error(`${pass ? 'PASS' : 'FAIL'}  ${name}${detail ? '  — ' + detail : ''}`); };
const expectErr = async (name, fn, check) => {
  try { await fn(); ok(name, false, 'request succeeded'); } catch (e) { ok(name, check(e), `${e.name} ${e.status ?? ''} ${e.backendCode ?? ''}`.trim()); }
};

try { new Superso({ baseUrl: ORIGIN, apiKey: key }); ok('unversioned base rejected', false); }
catch (e) { ok('unversioned base rejected (ConfigurationError)', e instanceof ConfigurationError); }

const s = new Superso({ baseUrl: BASE, apiKey: key });
const r = await fetch(BASE + '/database/collections', { headers: { 'X-API-Key': key } });
ok('key accepted by Production (GET /v1/database/collections)', r.status === 200, String(r.status));

await expectErr('refund with a public key → TrustedKeyRequiredError', () => s.payment.hpp.refund({ transactionId: 'prod-check', amount: 1 }), (e) => e instanceof TrustedKeyRequiredError);
await expectErr('Stripe refund with a public key → TrustedKeyRequiredError', () => s.payment.stripe.refunds.create({ stripePaymentIntentId: 'pi_prod_check', orderId: 'o' }), (e) => e instanceof TrustedKeyRequiredError);
await expectErr('users.create with a public key → 403', () => s.auth.users.create({ email: 'prod-check@example.invalid' }), (e) => e instanceof PermissionError && e.status === 403);
await expectErr('users list with a public key → 403', () => s.auth.users.list(), (e) => e.status === 403);
await expectErr('notification send by a public key → POLICY_DENIED (new project enforced)', () => s.notification.send({ channel: 'inapp', recipient_id: 'prod-check', body: 'x' }), (e) => e instanceof PolicyDeniedError);
await expectErr('storage bucket create by a public key → POLICY_DENIED', async () => {
  const res = await fetch(BASE + '/storage/buckets', { method: 'POST', headers: { 'X-API-Key': key, 'Content-Type': 'application/json' }, body: JSON.stringify({ name: 'prod-check' }) });
  const j = await res.json().catch(() => ({}));
  if (res.ok) return j;
  const e = new Error('denied'); e.status = res.status; e.backendCode = j?.error?.code; e.name = 'HTTP'; throw e;
}, (e) => e.status === 403 && e.backendCode === 'POLICY_DENIED');
await expectErr('AI chat without a signed-in user → POLICY_DENIED', async () => {
  const res = await fetch(BASE + '/ai/chat', { method: 'POST', headers: { 'X-API-Key': key, 'Content-Type': 'application/json' }, body: JSON.stringify({ messages: [{ role: 'user', content: 'x' }] }) });
  const j = await res.json().catch(() => ({}));
  if (res.ok) return j;
  const e = new Error('denied'); e.status = res.status; e.backendCode = j?.error?.code; e.name = 'HTTP'; throw e;
}, (e) => e.status === 403 && e.backendCode === 'POLICY_DENIED');
await expectErr('project-wide inbox with a public key refused (enforced: 401 MISSING_ACCESS_TOKEN; with a token: TRUSTED_KEY_REQUIRED)', async () => {
  const res = await fetch(BASE + '/notifications/inbox/all', { headers: { 'X-API-Key': key } });
  const j = await res.json().catch(() => ({}));
  if (res.ok) return j;
  const e = new Error('denied'); e.status = res.status; e.backendCode = j?.error?.code; e.name = 'HTTP'; throw e;
}, (e) => (e.status === 401 && e.backendCode === 'MISSING_ACCESS_TOKEN') || (e.status === 403 && e.backendCode === 'TRUSTED_KEY_REQUIRED'));
await expectErr('collection delete without database.manage → POLICY_DENIED', async () => {
  const res = await fetch(BASE + '/database/collections/prod-check-none', { method: 'DELETE', headers: { 'X-API-Key': key } });
  const j = await res.json().catch(() => ({}));
  if (res.ok) return j;
  const e = new Error('denied'); e.status = res.status; e.backendCode = j?.error?.code; e.name = 'HTTP'; throw e;
}, (e) => e.status === 403 && e.backendCode === 'POLICY_DENIED');
await expectErr('document create key-only in a never-configured collection → denied', () => s.database.documents.create('prod_check_collection', { x: 1 }, 'x1'), (e) => e.status === 403);
const g = await fetch(BASE + '/payment/gateway', { headers: { 'X-API-Key': key } });
ok('payment gateway discovery reachable (no gateway → 404)', g.status === 404 || g.status === 200, String(g.status));
const alias = await fetch(ORIGIN + '/v1/v1/payment/gateway', { headers: { 'X-API-Key': key } });
ok('legacy /v1/v1 payment alias answered with Deprecation header', (alias.status === 404 || alias.status === 200) && !!alias.headers.get('deprecation'), `${alias.status} deprecation=${alias.headers.get('deprecation')}`);

const failed = results.filter(x => !x.pass).length;
console.log(JSON.stringify({ at: new Date().toISOString(), sdk: 'supersosdk@0.6.0', target: BASE, passed: results.length - failed, total: results.length, results }, null, 2));
process.exit(failed ? 1 : 0);
