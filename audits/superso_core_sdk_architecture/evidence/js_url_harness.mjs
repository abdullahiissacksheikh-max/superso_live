// Records every outgoing fetch/WebSocket URL from the PUBLISHED supersosdk 0.5.2 dist.
const pkg = process.argv[2];
const { Superso } = await import(pkg + '/dist/index.js');
const calls = [];
globalThis.fetch = async (url, init = {}) => {
  calls.push({ url: String(url), method: init.method, headers: init.headers });
  return new Response(JSON.stringify({ success: true, message: '', data: { id: 'x', status: 'APPROVED', transaction_id: 't1', items: [], users: [] } }), { status: 200, headers: { 'content-type': 'application/json' } });
};
class FakeWS { constructor(u) { calls.push({ url: String(u), method: 'WS' }); this.readyState = 0; setTimeout(() => { this.onerror && this.onerror(new Event('error')); this.onclose && this.onclose({ code: 1006 }); }, 1); } close() {} send() {} addEventListener(){} removeEventListener(){} }
globalThis.WebSocket = FakeWS;
const KEY = 'sk_test_HARNESS';
async function run(label, baseUrl, fn) {
  calls.length = 0; let err = null;
  try { const s = new Superso({ baseUrl, apiKey: KEY, accessToken: 'jwt_HARNESS' }); await fn(s); } catch (e) { err = `${e.name}: ${e.message}`; }
  await new Promise(r => setTimeout(r, 10));
  return { label, baseUrl: String(baseUrl), err, urls: calls.map(c => `${c.method} ${c.url}`), apiKeyOnWire: calls.map(c => c.headers?.['x-api-key'] ?? null) };
}
const out = [];
const bases = ['https://api.superso.live/v1', 'https://api.superso.live/v1/', 'https://api.superso.live', 'https://api.superso.live/v1//', 'http://localhost:8081/v1'];
const ops = {
  'auth.login': s => s.auth.login({ email: 'a@b.c', password: 'p' }),
  'auth.users.list': s => s.auth.users.list(),
  'auth.users.get(../auth/me)': s => s.auth.users.get('../auth/me'),
  'auth.users.get(a?b#c)': s => s.auth.users.get('a?b#c'),
  'database.list': s => s.database.collections?.list?.() ?? s.database.listCollections?.(),
  'storage.buckets.list': s => s.storage.buckets?.list?.() ?? s.storage.bucket?.list?.(),
  'notification.inbox.count': s => s.notification.inbox?.count?.(),
  'ai.chat': s => s.ai.chat?.({ messages: [{ role: 'user', content: 'hi' }] }),
  'payment.gateway.get': s => s.payment.gateway.get(),
  'payment.status': s => s.payment.status({ referenceId: 'ref 1/&x' }),
  'payment.purchase': s => s.payment.purchase({ accountNo: '252610000000', amount: 1, currency: 'USD', referenceId: 'r1' }),
  'payment.reversal': s => s.payment.reversal({ transactionId: 't1' }),
  'payment.preauthorize': s => s.payment.preauthorize({ accountNo: '252610000000', amount: 1, currency: 'USD', referenceId: 'r1' }),
  'payment.commit': s => s.payment.commit({ transactionId: 't1' }),
  'payment.cancel': s => s.payment.cancel({ transactionId: 't1' }),
  'payment.transaction': s => s.payment.transaction('t/1'),
  'payment.hpp.purchase': s => s.payment.hpp.purchase({ accountNo: '252610000000', amount: 1, currency: 'USD', referenceId: 'r1' }),
  'payment.hpp.refund': s => s.payment.hpp.refund({ transactionId: 't1' }),
  'payment.stripe.gateway.get': s => s.payment.stripe.gateway.get(),
  'payment.stripe.paymentIntents.create': s => s.payment.stripe.paymentIntents.create({ amountMinor: 100, currency: 'usd', orderId: 'o1' }),
  'payment.stripe.paymentIntents.get': s => s.payment.stripe.paymentIntents.get('pi_1'),
  'payment.stripe.paymentIntents.capture': s => s.payment.stripe.paymentIntents.capture('pi_1', {}),
  'payment.stripe.paymentIntents.cancel': s => s.payment.stripe.paymentIntents.cancel('pi_1'),
  'payment.stripe.customers.create': s => s.payment.stripe.customers.create({ email: 'a@b.c', name: 'n' }),
  'payment.stripe.customers.get': s => s.payment.stripe.customers.get('cus_1'),
  'payment.stripe.setupIntents.create': s => s.payment.stripe.setupIntents.create({ stripeCustomerId: 'cus_1' }),
  'payment.stripe.checkout.create': s => s.payment.stripe.checkout.create({ mode: 'payment', lineItems: [{ priceId: 'price_1', quantity: 1 }], successUrl: 'https://x/s', cancelUrl: 'https://x/c', orderId: 'o1' }),
  'payment.stripe.refunds.create': s => s.payment.stripe.refunds.create({ stripePaymentIntentId: 'pi_1', orderId: 'o1' }),
  'payment.purchase(no referenceId)': s => s.payment.purchase({ accountNo: '252610000000', amount: 1, currency: 'USD' }),
  'auth.google.url': s => { const u = s.auth.google?.getAuthUrl?.() ?? s.auth.google?.url?.(); if (u) calls.push({url: String(u), method: 'URL'}); },
  'storage.realtime': s => s.storage.realtime?.connect?.(),
  'media.events': s => s.media.events?.connect?.(),
  'realtime.connect': s => s.realtime.connect?.(),
};
for (const base of bases) for (const [k, fn] of Object.entries(ops)) out.push(await run(k, base, fn));
for (const b of ['', undefined, null]) out.push(await run('init', b, async () => {}));
for (const b of ['api.superso.live/v1', 'ftp://x/v1', 'https://evil.example/v1?x=']) out.push(await run('payment.gateway.get', b, s => s.payment.gateway.get()));
console.log(JSON.stringify(out, null, 1));
