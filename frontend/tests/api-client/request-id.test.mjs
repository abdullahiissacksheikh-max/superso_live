// In-memory Axios adapter tests only. Uses the already installed UI toolchain;
// no listener, HTTP transport, browser, credential store or package installation.
import assert from 'node:assert/strict';
import { mkdtemp, mkdir, rm } from 'node:fs/promises';
import { createRequire } from 'node:module';
import { join, resolve } from 'node:path';
import { after, test } from 'node:test';
import { fileURLToPath, pathToFileURL } from 'node:url';

const tools = process.env.UI_TOOLS;
assert.ok(tools, 'UI_TOOLS must identify the existing esbuild node_modules');
const { build, stop } = createRequire(resolve(tools, 'noop.js'))('esbuild');
const frontend = fileURLToPath(new URL('../../', import.meta.url));
const repo = fileURLToPath(new URL('../../../', import.meta.url));
const parent = join(repo, '.run/functions/request-id-transport-fixtures');
await mkdir(parent, { recursive: true });
const work = await mkdtemp(join(parent, 'bundle-'));
after(async () => { stop(); await rm(work, { recursive: true, force: true }); });

globalThis.localStorage = { removeItem() {} }; // no persistent browser/token access
globalThis.fetch = () => { throw new Error('Network transport is forbidden in this fixture'); };
globalThis.window = new EventTarget();
await build({
  stdin: {
    contents: `export {default as api, ApiError} from './src/services/api.ts';
      export {tokenStore} from './src/utils/token.ts';
      export {AxiosError, AxiosHeaders, CanceledError} from 'axios';`,
    resolveDir: frontend,
  },
  bundle: true, platform: 'node', format: 'esm', outfile: join(work, 'fixture.mjs'),
  define: { 'import.meta.env.VITE_API_URL': JSON.stringify('https://transport.fixture.invalid/api/v1') },
  banner: { js: "import {createRequire as nodeRequire} from 'node:module'; const require = nodeRequire(import.meta.url);" },
});
const { api, ApiError, tokenStore, AxiosError, AxiosHeaders, CanceledError } = await import(pathToFileURL(join(work, 'fixture.mjs')));
const structured = (id) => ({ error: { code: 'FIXTURE_ERROR', message: 'Original message', details: { request_id: id, private_canary: 'do not retain' } } });

async function rejected(data, headers = {}, status = 400, path = '/fixture', options = {}) {
  let original;
  const adapter = async config => {
    original = new AxiosError('Original Axios message', 'ERR_BAD_REQUEST', config, undefined,
      { data, status, statusText: 'Fixture', headers, config });
    throw original;
  };
  let caught;
  try { await api.get(path, { ...options, adapter }); }
  catch (error) { caught = error; }
  assert.ok(caught, 'Expected rejection');
  return { error: caught, original };
}

test('legacy constructors and new optional metadata retain error compatibility', () => {
  for (const value of [new ApiError('message'), new ApiError('message', 'CODE', 422)]) {
    assert.ok(value instanceof Error && value instanceof ApiError);
    assert.equal(value.name, 'ApiError'); assert.equal(value.message, 'message');
    assert.equal(value.requestId, undefined);
  }
  const value = new ApiError('message', 'CODE', 422, 'opaque-label');
  assert.equal(value.code, 'CODE'); assert.equal(value.status, 422); assert.equal(value.requestId, 'opaque-label');
  assert.equal(new ApiError('message', undefined, undefined, '\ud800').requestId, undefined);
});

test('body-only actual request ID is preserved without retaining details', async () => {
  const { error } = await rejected(structured('opaque-correlation:01'));
  assert.ok(error instanceof ApiError); assert.equal(error.requestId, 'opaque-correlation:01');
  assert.equal(error.message, 'Original message'); assert.equal(error.code, 'FIXTURE_ERROR'); assert.equal(error.status, 400);
  assert.equal(error.details, undefined); assert.equal(error.response, undefined);
  assert.ok(!JSON.stringify(error).includes('private_canary'));
});

test('visible header supports AxiosHeaders and case-insensitive plain maps', async () => {
  for (const headers of [{ 'X-Request-Id': 'header-only' }, { 'x-ReQuEsT-iD': 'header-only' }, new AxiosHeaders({ 'X-Request-Id': 'header-only' })]) {
    assert.equal((await rejected({ error: { code: 'CODE', message: 'message' } }, headers)).error.requestId, 'header-only');
  }
});

test('equal sources preserve and conflicting valid sources omit ID', async () => {
  assert.equal((await rejected(structured('same'), { 'x-request-id': 'same' })).error.requestId, 'same');
  assert.equal((await rejected(structured('body'), { 'x-request-id': 'header' })).error.requestId, undefined);
});

test('sole valid source wins when the other source is malformed', async () => {
  assert.equal((await rejected(structured(12), { 'x-request-id': 'header' })).error.requestId, 'header');
  assert.equal((await rejected(structured('body'), { 'x-request-id': ['one', 'two'] })).error.requestId, 'body');
  assert.equal((await rejected(structured('body'), { 'x-request-id': '\u202eunsafe' })).error.requestId, 'body');
});

test('missing and malformed metadata never manufacture an ID', async () => {
  for (const value of [undefined, null, 123, false, {}, [], ['one'], { request_id: 'nested' }, '']) {
    assert.equal((await rejected(structured(value))).error.requestId, undefined);
  }
  for (const details of [undefined, null, [], 'text', 42]) {
    assert.equal((await rejected({ error: { code: 'CODE', message: 'message', details } })).error.requestId, undefined);
  }
  const { error } = await rejected({ request_id: 'top-level', data: { request_id: 'audit' }, error: { code: 'CODE', message: 'message', request_id: 'wrong-position' } }, {}, 400, '/fixture', { headers: { 'X-Request-Id': 'outgoing-only', Authorization: 'synthetic-do-not-use' } });
  assert.equal(error.requestId, undefined);
});

test('UTF-8 byte bounds and accepted text are exact without normalization', async () => {
  for (const id of ['x'.repeat(128), 'é'.repeat(64), '😀'.repeat(32), '  opaque label  ', 'e\u0301', 'a,b']) {
    assert.equal((await rejected(structured(id))).error.requestId, id);
  }
  for (const id of ['x'.repeat(129), 'é'.repeat(65), '😀'.repeat(33)]) {
    assert.equal((await rejected(structured(id))).error.requestId, undefined);
  }
});

test('invalid surrogate, control, format, separator and whitespace values omit ID', async () => {
  for (const id of ['\ud800', '\udfff', 'x\ud800y', '\ud800\ud800', '\udc00\ud800', 'x\u0000y', 'x\ny', 'x\u007fy', '\u200d', 'x\u202ey', '\ufeffid', 'x\u2028y', 'x\u2029y', '   ', '\u00a0\u2000']) {
    assert.equal((await rejected(structured(id))).error.requestId, undefined);
    assert.equal(new ApiError('message', undefined, undefined, id).requestId, undefined);
    // Axios removes these control bytes before response interceptors run.
    // Only that actually visible sanitized header may be preserved; the body
    // and direct constructor tests above reject the original malformed value.
    const expected = ['x\u0000y', 'x\ny', 'x\u007fy'].includes(id) ? 'xy' : undefined;
    assert.equal((await rejected({ error: 'message' }, { 'x-request-id': id })).error.requestId, expected);
  }
});

test('string and validation envelopes retain original message/status with actual header metadata', async () => {
  for (const [data, message] of [[{ error: 'String message' }, 'String message'], [{ errors: [{ field: 'name', message: 'Array validation' }] }, 'Array validation'], [{ errors: { name: 'Map validation' } }, 'Map validation']]) {
    const { error } = await rejected(data, { 'x-request-id': 'validation-id' }, 422);
    assert.ok(error instanceof ApiError); assert.equal(error.message, message);
    assert.equal(error.status, 422); assert.equal(error.code, undefined); assert.equal(error.requestId, 'validation-id');
  }
});

test('unknown envelopes, ordinary errors and no-response transport failures keep identity', async () => {
  for (const data of [undefined, null, '<html>not an envelope</html>', { unexpected: true }]) {
    const { error, original } = await rejected(data, { 'x-request-id': 'not-wrapped' });
    assert.equal(error, original); assert.equal(error.requestId, undefined);
  }
  for (const original of [new Error('ordinary'), new AxiosError('network', 'ERR_NETWORK'), new AxiosError('timeout', 'ECONNABORTED'), new CanceledError('canceled')]) {
    await assert.rejects(api.get('/no-response', { headers: { 'X-Request-Id': 'not-a-response' }, adapter: async () => { throw original; } }), error => error === original && error.requestId === undefined);
  }
});

test('401 login/session and 403 account/password events remain unchanged', async () => {
  let expired = 0, password = 0;
  const onExpired = () => { expired += 1; }, onPassword = () => { password += 1; };
  window.addEventListener('superso:auth-expired', onExpired); window.addEventListener('superso:password-change-required', onPassword);
  try {
    tokenStore.set('synthetic-session');
    await rejected(structured('login-id'), {}, 401, '/admin/login');
    assert.equal(expired, 0); assert.equal(tokenStore.get(), null);
    tokenStore.set('synthetic-session');
    await rejected(structured('session-id'), {}, 401, '/admin/me');
    assert.equal(expired, 1); assert.equal(tokenStore.get(), null);
    for (const code of ['ACCOUNT_DISABLED', 'DEVELOPER_LOGIN_DISABLED']) {
      tokenStore.set('synthetic-session');
      const { error } = await rejected({ error: { code, message: 'Original message', details: { request_id: code } } }, {}, 403);
      assert.equal(error.code, code); assert.equal(error.requestId, code); assert.equal(tokenStore.get(), null);
    }
    assert.equal(expired, 3);
    tokenStore.set('synthetic-session');
    await rejected({ error: { code: 'PASSWORD_CHANGE_REQUIRED', message: 'Change password' } }, {}, 403);
    assert.equal(password, 1); assert.equal(expired, 3); assert.equal(tokenStore.get(), 'synthetic-session');
  } finally {
    tokenStore.clear(); window.removeEventListener('superso:auth-expired', onExpired); window.removeEventListener('superso:password-change-required', onPassword);
  }
});

test('successful responses pass through with existing client defaults', async () => {
  assert.equal(api.defaults.withCredentials, true); assert.equal(api.defaults.timeout, 15_000);
  let response;
  const result = await api.get('/success', { adapter: async config => { response = { data: { success: true, data: { id: 'fixture' } }, status: 200, statusText: 'OK', headers: new AxiosHeaders(), config }; return response; } });
  assert.equal(result, response);
});
