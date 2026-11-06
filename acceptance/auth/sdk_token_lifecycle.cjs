// Web SDK (supersosdk, local source) access-token lifecycle against a REAL
// Superso backend started on a DISPOSABLE database.
//
//   login → requests → access token expires → refresh → requests → logout
//   finite and unlimited modes; no client-side premature logout; expiry
//   errors classified via error.details.reason.
//
// Usage (see acceptance/auth/run_sdk_lifecycle.sh, which starts the backend):
//   SUPERSO_BASE=http://127.0.0.1:18080 SUPERSO_TEST_JWT_SECRET=... node sdk_token_lifecycle.cjs
//
// SUPERSO_TEST_JWT_SECRET must be the throwaway secret the disposable backend
// was started with; it is used only to mint an already-expired token (time
// cannot be fast-forwarded on a running server). Nothing is printed except
// PASS/FAIL lines — no tokens, keys or secrets.
'use strict';
const crypto = require('node:crypto');
const path = require('node:path');
const assert = require('node:assert/strict');

const SDK = path.resolve(__dirname, '../../supersosdk/.test-build/index.js');
const { Superso } = require(SDK);

const BASE = process.env.SUPERSO_BASE;
const SECRET = process.env.SUPERSO_TEST_JWT_SECRET;
if (!BASE || !SECRET) { console.error('SUPERSO_BASE and SUPERSO_TEST_JWT_SECRET are required'); process.exit(2); }

let failures = 0;
async function step(name, fn) {
  try { await fn(); console.log(`PASS ${name}`); }
  catch (e) { failures++; console.log(`FAIL ${name}: ${e && e.message ? e.message : e}`); }
}

async function api(method, p, body, token) {
  const res = await fetch(BASE + p, {
    method,
    headers: { 'Content-Type': 'application/json', ...(token ? { Authorization: `Bearer ${token}` } : {}) },
    body: body ? JSON.stringify(body) : undefined,
  });
  const json = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(`${method} ${p} → ${res.status} ${JSON.stringify(json.error ?? json.errors ?? json.message)}`);
  return json.data;
}

function b64url(buf) { return Buffer.from(buf).toString('base64url'); }
function decode(tok) { return JSON.parse(Buffer.from(tok.split('.')[1], 'base64url').toString()); }
function mintExpired(projectId, claims) {
  const now = Math.floor(Date.now() / 1000);
  const payload = { ...claims, iat: now - 7200, exp: now - 3600 };
  delete payload.access_mode; delete payload.sid;
  const head = b64url(JSON.stringify({ alg: 'HS256', typ: 'JWT' }));
  const body = b64url(JSON.stringify(payload));
  const sig = crypto.createHmac('sha256', `${SECRET}|${projectId}`).update(`${head}.${body}`).digest('base64url');
  return `${head}.${body}.${sig}`;
}

async function expectAuthError(promise, reason) {
  try { await promise; } catch (e) {
    assert.equal(e.status, 401, `status ${e.status}`);
    assert.equal(e.name, 'AuthenticationError');
    // The SDK exposes the server's response body as error.details; the
    // reason is at body.error.details.reason, code at body.error.code.
    const body = e.details || {};
    assert.equal(body.error && body.error.code, 'INVALID_ACCESS_TOKEN');
    assert.equal(body.error && body.error.details && body.error.details.reason, reason, `reason ${JSON.stringify(body)}`);
    return;
  }
  throw new Error('expected an AuthenticationError');
}

(async () => {
  const sfx = crypto.randomUUID().slice(0, 8);
  const pw = 'Correct-Horse-9';
  await api('POST', '/api/v1/admin/register', { full_name: 'Acc Admin', username: `acc${sfx}`, email: `acc${sfx}@example.test`, phone: '+15550100' + String(Math.floor(Math.random() * 900) + 100), password: pw, confirm_password: pw });
  const { token: adminJwt } = await api('POST', '/api/v1/admin/login', { email: `acc${sfx}@example.test`, password: pw });
  const project = await api('POST', '/api/v1/projects/', { name: `Auth acc ${sfx}`, description: 'disposable', environment: 'development', region: 'us', timezone: 'UTC', color: 'blue' }, adminJwt);
  const pid = project.id;
  const key = await api('POST', `/api/v1/projects/${pid}/api-keys/`, { name: 'acc', permissions: ['read', 'write', 'delete'] }, adminJwt);
  const settingsPath = `/api/v1/projects/${pid}/auth/settings/`;
  const current = await api('GET', settingsPath, null, adminJwt);
  const put = (patch) => api('PUT', settingsPath, { ...current, require_email_verification: false, ...patch }, adminJwt);

  const sdk = new Superso({ baseUrl: `${BASE}/v1`, apiKey: key.plain_key });
  const email = `user${sfx}@example.test`;

  await step('finite 5 min: settings persisted', async () => {
    const s = await put({ access_token_expiry_mode: 'finite', jwt_expiration_minutes: 5 });
    assert.equal(s.access_token_expiry_mode, 'finite'); assert.equal(s.jwt_expiration_minutes, 5);
  });

  let first;
  await step('register + login: expires_in and exp follow the setting', async () => {
    await sdk.auth.register({ email, password: pw, name: 'Acc User' });
    const r = await sdk.auth.login({ email, password: pw });
    first = r.data;
    assert.equal(first.expires_in, 300);
    const c = decode(first.access_token);
    assert.equal(c.exp - c.iat, 300);
    assert.equal(sdk.auth.tokens.getAccessToken(), first.access_token, 'SDK captured the access token');
  });

  await step('authenticated request (me) succeeds', async () => {
    const me = await sdk.auth.me();
    assert.equal(me.data.email, email);
  });

  await step('expired access token → 401 reason=expired; SDK keeps its session (no premature logout)', async () => {
    const expired = mintExpired(pid, decode(first.access_token));
    sdk.auth.tokens.setAccessToken(expired);
    await expectAuthError(sdk.auth.me(), 'expired');
    assert.equal(sdk.auth.tokens.getAccessToken(), expired, 'SDK must not clear the token by itself');
    assert.equal(sdk.auth.tokens.getRefreshToken(), first.refresh_token, 'refresh token kept');
  });

  await step('refresh → new token captured → requests work again', async () => {
    const r = await sdk.auth.refresh();
    assert.equal(r.data.expires_in, 300);
    assert.equal(sdk.auth.tokens.getAccessToken(), r.data.access_token);
    await sdk.auth.me();
  });

  await step('logout clears the SDK session; refresh token revoked server-side', async () => {
    const rt = sdk.auth.tokens.getRefreshToken();
    await sdk.auth.logout();
    assert.equal(sdk.auth.tokens.getAccessToken(), undefined);
    await assert.rejects(sdk.auth.refresh(rt), (e) => e.status === 401);
  });

  await step('unlimited: settings persisted', async () => {
    // jwt_expiration_minutes omitted → the persisted finite value (5) is kept.
    const s = await put({ access_token_expiry_mode: 'unlimited', jwt_expiration_minutes: undefined });
    assert.equal(s.access_token_expiry_mode, 'unlimited'); assert.equal(s.jwt_expiration_minutes, 5);
  });

  await step('unlimited: login → no exp claim; expires_in = session lifetime; requests work', async () => {
    const r = await sdk.auth.login({ email, password: pw });
    const c = decode(r.data.access_token);
    assert.equal(c.exp, undefined); assert.equal(c.access_mode, 'unlimited'); assert.ok(c.sid);
    assert.ok(r.data.expires_in > 29 * 86400 && r.data.expires_in <= 30 * 86400, `expires_in ${r.data.expires_in}`);
    await sdk.auth.me();
  });

  await step('unlimited: logout → the same token is rejected (reason=session_ended)', async () => {
    const tok = sdk.auth.tokens.getAccessToken();
    await sdk.auth.logout();
    sdk.auth.tokens.setAccessToken(tok);
    await expectAuthError(sdk.auth.me(), 'session_ended');
  });

  await step('unlimited → finite: existing unlimited token rejected (reason=policy_changed); refresh yields a finite token', async () => {
    const r = await sdk.auth.login({ email, password: pw });
    await put({ access_token_expiry_mode: 'finite', jwt_expiration_minutes: 10 });
    await expectAuthError(sdk.auth.me(), 'policy_changed');
    const rr = await sdk.auth.refresh(r.data.refresh_token);
    assert.equal(rr.data.expires_in, 600);
    assert.ok(decode(rr.data.access_token).exp);
    await sdk.auth.me();
  });

  console.log(failures === 0 ? 'ALL PASS' : `${failures} FAILED`);
  process.exit(failures === 0 ? 0 : 1);
})().catch((e) => { console.log(`FAIL setup: ${e.message}`); process.exit(1); });
