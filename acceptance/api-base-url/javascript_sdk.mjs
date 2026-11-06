// Runs the unchanged Superso SDK against the disposable TLS proxy fixture.
import assert from 'node:assert/strict';
import { readFile } from 'node:fs/promises';
import { Superso } from '../../supersosdk/dist/index.js';

const { version } = JSON.parse(await readFile(new URL('../../supersosdk/package.json', import.meta.url)));
assert.equal(version, '0.5.1');
const origin = new URL(process.argv[2]);
assert.equal(origin.hostname, 'localhost');
assert.equal(origin.protocol, 'https:');
assert.equal(origin.pathname, '/');

const checkout = {
  mode: 'payment',
  lineItems: [{ priceId: 'fixture-price', quantity: 1 }],
  successUrl: 'https://example.invalid/success',
  cancelUrl: 'https://example.invalid/cancel',
};

for (const suffix of ['', '/', '/v1', '/v1/']) {
  const sdk = new Superso({ baseUrl: origin.origin + suffix, apiKey: 'fixture-all', timeoutMs: 3000 });
  sdk.setAccessToken('fixture-token');
  assert.equal((await sdk.auth.email.login({ email: 'probe@example.invalid', password: 'fixture-password' })).success, true);
  assert.deepEqual((await sdk.database.collections.list('items/id')).data, []);
  try {
    await sdk.realtime.connect();
  } finally {
    sdk.realtime.disconnect();
  }
  try {
    await sdk.media.websocket.connect('fixture-session', 'subscriber');
  } finally {
    sdk.media.websocket.disconnect();
  }
  assert.ok(await sdk.storage.file.upload(
    new File(['fixture'], 'fixture.txt', { type: 'text/plain' }), { bucketId: 'fixture-bucket' },
  ));
  assert.ok(await sdk.notification.send({ channel: 'inapp', recipient_id: 'fixture-recipient', body: 'fixture' }));
  assert.ok(await sdk.ai.chat({ messages: [{ role: 'user', content: 'fixture' }] }));

  if (suffix.includes('/v1')) {
    await assert.rejects(sdk.payment.gateway.get({ gateway: 'waafipay' }), { status: 404 });
    await assert.rejects(sdk.payment.stripe.checkout.create(checkout), { status: 404 });
  } else {
    assert.ok(await sdk.payment.gateway.get({ gateway: 'waafipay' }));
    assert.ok(await sdk.payment.stripe.checkout.create(checkout));
  }
}
