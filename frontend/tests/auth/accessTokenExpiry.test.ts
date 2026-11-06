// Auth Settings → General → Access Token Expiry: validation, payload, save lifecycle.
// Run (from frontend/): node node_modules/typescript/bin/tsc -p tests/auth && node node_modules/.tmp/auth-tests/tests/auth/accessTokenExpiry.test.js
// (executed directly: `node --test` skips paths under node_modules)
import assert from 'node:assert/strict';
import { test } from 'node:test';
import {
  buildAccessTokenExpiryPayload,
  modeFromServer,
  runSettingsSave,
  validateAccessTokenMinutes,
  validateDuration,
} from '../../src/pages/projects/auth/accessTokenExpiry.js';
import type { SaveStatus } from '../../src/pages/projects/auth/accessTokenExpiry.js';

test('finite minutes: accepts 5..43200 whole minutes', () => {
  for (const ok of ['0', '5', '60', '1440', '43200', ' 90 ']) assert.equal(validateAccessTokenMinutes(ok), null, ok);
});

test('finite minutes: rejects empty, non-integer, out of range — never defaults', () => {
  for (const bad of ['', '  ', '4', '-5', '43201', '1.5', 'abc', '1e3']) {
    assert.notEqual(validateAccessTokenMinutes(bad), null, bad);
  }
  const r = buildAccessTokenExpiryPayload('finite', '');
  assert.ok('error' in r, 'empty finite value must block the save');
});

test('finite payload carries the typed minutes', () => {
  assert.deepEqual(buildAccessTokenExpiryPayload('finite', '120'), {
    payload: { access_token_expiry_mode: 'finite', jwt_expiration_minutes: 120 },
  });
});

test('unlimited payload always sends canonical zero', () => {
  assert.deepEqual(buildAccessTokenExpiryPayload('unlimited', '45'), {
    payload: { access_token_expiry_mode: 'unlimited', jwt_expiration_minutes: 0 },
  });
  assert.deepEqual(buildAccessTokenExpiryPayload('unlimited', ''), {
    payload: { access_token_expiry_mode: 'unlimited', jwt_expiration_minutes: 0 },
  });
});

test('server mode normalisation (older backend without the field → finite)', () => {
  assert.equal(modeFromServer('unlimited'), 'unlimited');
  assert.equal(modeFromServer('finite'), 'finite');
  assert.equal(modeFromServer(undefined), 'finite');
});

test('save lifecycle: saving → saved only after the server accepts; persisted value applied', async () => {
  const states: SaveStatus[] = [];
  let applied: unknown = null;
  let resolve!: (v: { mode: string }) => void;
  const p = runSettingsSave(() => new Promise<{ mode: string }>((r) => { resolve = r; }), (v) => { applied = v; }, (s) => states.push(s));
  await Promise.resolve();
  assert.deepEqual(states, [{ status: 'saving' }], 'no success before the server answers');
  assert.equal(applied, null);
  resolve({ mode: 'unlimited' });
  assert.equal(await p, true);
  assert.deepEqual(states, [{ status: 'saving' }, { status: 'saved' }]);
  assert.deepEqual(applied, { mode: 'unlimited' });
});

test('save lifecycle: failure reports the server error and never applies the draft', async () => {
  const states: SaveStatus[] = [];
  let applied = false;
  const ok = await runSettingsSave(
    () => Promise.reject(new Error('access token expiry must be at least 5 minutes')),
    () => { applied = true; },
    (s) => states.push(s),
  );
  assert.equal(ok, false);
  assert.equal(applied, false);
  assert.deepEqual(states, [{ status: 'saving' }, { status: 'error', message: 'access token expiry must be at least 5 minutes' }]);
});

test('duration zero is canonical; non-duration fields are not involved', () => {
  assert.deepEqual(buildAccessTokenExpiryPayload('finite', '0'), { payload: { access_token_expiry_mode: 'unlimited', jwt_expiration_minutes: 0 } });
  for (const [label, min, max] of [['Refresh lifetime', 1, 365], ['Session timeout', 5, 100000]] as const) {
    for (const ok of ['0', String(min), String(max)]) assert.equal(validateDuration(ok, label, min, max), null);
    for (const bad of ['', '-1', 'NaN', '1.2', '1e2', String(max + 1)]) assert.notEqual(validateDuration(bad, label, min, max), null);
  }
});
