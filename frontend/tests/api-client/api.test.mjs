// Run with UI_TOOLS pointing to the esbuild node_modules used by the UI tests.
import assert from 'node:assert/strict';
import { once } from 'node:events';
import { mkdtemp, rm } from 'node:fs/promises';
import { createServer } from 'node:http';
import { createRequire } from 'node:module';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { after, test } from 'node:test';
import { fileURLToPath, pathToFileURL } from 'node:url';

const tools = process.env.UI_TOOLS;
assert.ok(tools, 'Set UI_TOOLS to the node_modules directory containing esbuild');
const { build } = createRequire(resolve(tools, 'noop.js'))('esbuild');
const frontend = fileURLToPath(new URL('../../', import.meta.url));
const work = await mkdtemp(join(tmpdir(), 'superso-api-client-'));

const server = createServer((req, res) => {
  const send = (status, data) => {
    res.writeHead(status, { 'Content-Type': 'application/json' });
    res.end(JSON.stringify(data));
  };
  switch (req.url) {
    case '/api/v1/check':
      return send(200, { path: req.url, authorization: req.headers.authorization });
    case '/api/v1/forbidden':
      return send(403, { error: { code: 'ACCOUNT_DISABLED', message: 'Account disabled' } });
    case '/api/v1/validation':
      return send(422, { errors: [{ field: 'name', message: 'Name is required' }] });
    case '/api/v1/admin/login':
    case '/api/v1/admin/me':
      return send(401, { error: { code: 'UNAUTHORIZED', message: 'Sign in again' } });
    case '/api/v1/disconnect':
      return req.socket.destroy();
    case '/api/v1/slow':
      return; // The client must stop waiting on timeout or cancellation.
    default:
      return send(404, { error: 'Unknown fixture path' });
  }
});

after(async () => {
  server.closeAllConnections();
  await new Promise((resolve, reject) => server.close(error => error ? reject(error) : resolve()));
  await rm(work, { recursive: true, force: true });
});

server.listen(0, '127.0.0.1');
await once(server, 'listening');
const origin = `http://127.0.0.1:${server.address().port}`;
const outfile = join(work, 'api.mjs');
await build({
  stdin: {
    contents: `
      export { default as api, ApiError, BASE_URL } from './src/services/api.ts';
      export { tokenStore } from './src/utils/token.ts';
    `,
    resolveDir: frontend,
  },
  bundle: true,
  platform: 'node',
  format: 'esm',
  outfile,
  define: { 'import.meta.env.VITE_API_URL': JSON.stringify(origin + '/api/v1') },
  banner: { js: "import { createRequire as nodeRequire } from 'node:module'; const require = nodeRequire(import.meta.url);" },
});
const { api, ApiError, BASE_URL, tokenStore } = await import(pathToFileURL(outfile));
const events = new EventTarget();
globalThis.window = events;
api.defaults.proxy = false;

test('API base URL, bearer header, browser credentials flag and default timeout', async () => {
  assert.equal(BASE_URL, origin + '/api/v1');
  assert.equal(api.defaults.withCredentials, true);
  assert.equal(api.defaults.timeout, 15_000);
  tokenStore.set('fixture-token');
  const { data } = await api.get('/check');
  assert.deepEqual(data, { path: '/api/v1/check', authorization: 'Bearer fixture-token' });
  tokenStore.clear();
  assert.equal((await api.get('/check')).data.authorization, undefined);
});

test('structured validation and access errors retain message, code and status', async () => {
  await assert.rejects(api.get('/validation'), error =>
    error instanceof ApiError && error.message === 'Name is required' && error.status === 422,
  );
  tokenStore.set('fixture-token');
  const expired = once(events, 'superso:auth-expired');
  await assert.rejects(api.get('/forbidden'), error =>
    error instanceof ApiError && error.code === 'ACCOUNT_DISABLED' &&
    error.message === 'Account disabled' && error.status === 403,
  );
  await expired;
  assert.equal(tokenStore.get(), null);
});

test('a revoked session expires UI state, whereas a rejected login does not', async () => {
  let expirations = 0;
  const onExpired = () => { expirations += 1; };
  events.addEventListener('superso:auth-expired', onExpired);
  try {
    await assert.rejects(api.post('/admin/login', {}), { name: 'ApiError', status: 401 });
    assert.equal(expirations, 0);
    tokenStore.set('fixture-token');
    await assert.rejects(api.get('/admin/me'), { name: 'ApiError', status: 401 });
    assert.equal(tokenStore.get(), null);
    assert.equal(expirations, 1);
  } finally {
    events.removeEventListener('superso:auth-expired', onExpired);
  }
});

test('network failures, timeouts and cancellations remain distinct', async () => {
  await assert.rejects(api.get('/disconnect'), error => error.isAxiosError && !error.response);
  await assert.rejects(api.get('/slow', { timeout: 30 }), error =>
    error.isAxiosError && error.code === 'ECONNABORTED',
  );
  const controller = new AbortController();
  const request = api.get('/slow', { signal: controller.signal });
  controller.abort();
  await assert.rejects(request, { code: 'ERR_CANCELED' });
});
