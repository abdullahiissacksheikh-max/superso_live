// ARCH-05: built supersosdk 0.5.3 against local Staging (disposable project).
// Usage (repo root): node <this> <sdk package dir> http://localhost:8081
import fs from 'node:fs';
const [pkgDir, origin] = process.argv.slice(2);
if (!/^http:\/\/(localhost|127\.0\.0\.1):8081$/.test(origin)) throw new Error('Staging only');
const env = Object.fromEntries(fs.readFileSync('local/.env.accounts', 'utf8').split('\n').filter(l => /^[A-Z_]+=/.test(l)).map(l => [l.slice(0, l.indexOf('=')), l.slice(l.indexOf('=') + 1)]));
const { Superso } = await import(pkgDir + '/dist/index.js');
const owner = async (m, p, b, jwt) => { const r = await fetch(origin + '/api/v1' + p, { method: m, headers: { 'Content-Type': 'application/json', ...(jwt ? { Authorization: 'Bearer ' + jwt } : {}) }, body: b ? JSON.stringify(b) : undefined }); return { status: r.status, j: await r.json().catch(() => ({})) }; };
const lr = (await owner('POST', '/admin/login', { email: env.STAGING_DEVELOPER_EMAIL, password: env.STAGING_DEVELOPER_PASSWORD })).j?.data; const jwt = lr?.access_token || lr?.token; if (!jwt) throw new Error('owner login failed');
const pid = (await owner('POST', '/projects/', { name: 'ARCH-05 0.5.3 verification ' + Date.now(), description: 'disposable', environment: 'development', region: 'africa', timezone: 'UTC', color: 'blue' }, jwt)).j?.data?.id;
const apiKey = (await owner('POST', `/projects/${pid}/api-keys/`, { name: 'k', permissions: ['read', 'write', 'delete'], allowed_domains: [], allowed_ips: [], expires_in: '30d' }, jwt)).j?.data?.plain_key;
const urls = []; const realFetch = globalThis.fetch;
globalThis.fetch = (u, i) => { urls.push(`${i?.method || 'GET'} ${new URL(String(u)).pathname}`); return realFetch(u, i); };
const s = new Superso({ baseUrl: origin + '/v1', apiKey });
const out = [];
const probe = async (name, fn) => { try { await fn(); out.push({ name, outcome: 'ok' }); } catch (e) { out.push({ name, outcome: `${e.status} ${e.backendCode ?? e.code}`, message: e.message }); } };
await probe('payment.gateway.get', () => s.payment.gateway.get());
await probe('payment.status', () => s.payment.status({ referenceId: 'nonexistent-ref' }));
await probe('stripe.paymentIntents.get', () => s.payment.stripe.paymentIntents.get('pi_unknown'));
await probe('auth.users.list (client key)', () => s.auth.users.list());
await probe('queue.statistics (deprecated)', () => s.notification.queue.statistics());
const routed = urls.every(u => !u.includes('/v1/v1/'));
console.log(JSON.stringify({ urls, results: out, noDoubleV1: routed }, null, 1));
