// API key form + project lifecycle UI rules.
// Run (from frontend/): node node_modules/typescript/bin/tsc -p tests/api-keys && node node_modules/.tmp/api-keys-tests/tests/api-keys/apiKeyForm.test.js
import assert from 'node:assert/strict';
import { test } from 'node:test';
import { TRUSTED_KEY_WARNING, localToIso, normalizeDomain, normalizeIp, toDatetimeLocal, trustedKeyErrors, trustedKeyServerError } from '../../src/components/api-keys/apiKeyForm.js';
import { filterProjects, isExternalCleanupFailure } from '../../src/components/projects/projectLifecycle.js';
import { copyFailureMessage, copyToClipboard } from '../../src/components/api-keys/clipboard.js';

test('expiry round-trips through datetime-local without timezone drift', () => {
  // Nairobi (UTC+3): getTimezoneOffset() = -180.
  assert.equal(toDatetimeLocal('2026-11-04T09:30:00Z', -180), '2026-11-04T12:30');
  assert.equal(toDatetimeLocal('2026-11-04T09:30:00Z', 0), '2026-11-04T09:30');
  assert.equal(toDatetimeLocal(null), '');
  // localToIso(toDatetimeLocal(x)) === x in the runtime's own zone.
  const iso = '2026-12-01T15:45:00.000Z';
  assert.equal(localToIso(toDatetimeLocal(iso)), iso);
  assert.equal(localToIso(''), null);
});

test('domain entries are normalised and malformed values rejected', () => {
  assert.deepEqual(normalizeDomain(' https://App.Example.com/ '), { value: 'app.example.com' });
  assert.deepEqual(normalizeDomain('*.example.org'), { value: '*.example.org' });
  assert.deepEqual(normalizeDomain('localhost'), { value: 'localhost' });
  for (const bad of ['*', '*.com', 'example.com:8080', 'example.com/x', 'a.*.b.com', 'nodot', '*.localhost', '']) {
    assert.ok('error' in normalizeDomain(bad), bad);
  }
});

test('IP / CIDR entries are validated', () => {
  for (const ok of ['203.0.113.7', '192.168.1.0/24', '0.0.0.0/0', '2001:db8::/32', '::1']) {
    assert.ok('value' in normalizeIp(ok), ok);
  }
  for (const bad of ['300.1.1.1', '10.0.0.0/33', '10.0.0', 'abc', '1.2.3.4/5/6', '2001:db8::/129', '']) {
    assert.ok('error' in normalizeIp(bad), bad);
  }
});

test('dashboard filter and forced-delete eligibility', () => {
  const ps = [{ id: 'a', is_archived: false }, { id: 'b', is_archived: true }];
  assert.deepEqual(filterProjects(ps, 'active').map((p) => p.id), ['a']);
  assert.deepEqual(filterProjects(ps, 'archived').map((p) => p.id), ['b']);
  assert.equal(filterProjects(ps, 'all').length, 2);
  assert.equal(isExternalCleanupFailure({ code: 'PROJECT_DELETE_INCOMPLETE', message: 'project deletion incomplete: stored objects: 1 failed' }), true);
  assert.equal(isExternalCleanupFailure({ code: 'PROJECT_DELETE_INCOMPLETE', message: 'project deletion incomplete: media sessions: x' }), false);
  assert.equal(isExternalCleanupFailure(new Error('network')), false);
});

// ── clipboard helper (API key one-time reveal) ────────────────────────────────

test('clipboard: a resolved write is the only success via the Clipboard API', async () => {
  const seen: string[] = [];
  const r = await copyToClipboard('secret-value', {
    clipboard: { writeText: async (t) => { seen.push(t); } },
    execCopy: () => { throw new Error('must not be reached'); },
  });
  assert.deepEqual(r, { ok: true, method: 'clipboard-api' });
  assert.deepEqual(seen, ['secret-value'], 'the exact text is written, once');
});

test('clipboard: a rejected write falls back to execCommand', async () => {
  const r = await copyToClipboard('x', {
    clipboard: { writeText: async () => { throw new Error('NotAllowedError'); } },
    execCopy: (t) => t === 'x',
  });
  assert.deepEqual(r, { ok: true, method: 'execCommand' });
});

test('clipboard: failure is reported, never silently swallowed', async () => {
  const denied = await copyToClipboard('x', {
    clipboard: { writeText: async () => { throw new Error('denied'); } },
    execCopy: () => false,
  });
  assert.deepEqual(denied, { ok: false, reason: 'denied' });

  const unsupported = await copyToClipboard('x', { clipboard: undefined, execCopy: () => false });
  assert.deepEqual(unsupported, { ok: false, reason: 'unsupported' });

  const throwing = await copyToClipboard('x', {
    clipboard: undefined,
    execCopy: () => { throw new Error('boom'); },
  });
  assert.equal(throwing.ok, false);

  assert.match(copyFailureMessage('unsupported'), /blocked clipboard access/);
  assert.match(copyFailureMessage('denied'), /blocked by your browser/);
});

test('trusted server key: IPs required, domains not allowed, server codes mapped to fields', () => {
  assert.equal(TRUSTED_KEY_WARNING, 'Never put this key in a web, mobile or desktop app.');
  assert.deepEqual(trustedKeyErrors(false, ['a.example.com'], []), {});
  assert.deepEqual(Object.keys(trustedKeyErrors(true, [], [])), ['ip']);
  assert.deepEqual(Object.keys(trustedKeyErrors(true, ['a.example.com'], ['203.0.113.7'])), ['domain']);
  assert.deepEqual(trustedKeyErrors(true, [], ['203.0.113.7']), {});
  assert.equal(trustedKeyServerError({ code: 'TRUSTED_KEY_IPS_REQUIRED' })?.field, 'ip');
  assert.equal(trustedKeyServerError({ code: 'TRUSTED_KEY_IP_NOT_PUBLIC' })?.field, 'ip');
  assert.equal(trustedKeyServerError({ code: 'TRUSTED_KEY_DOMAINS_NOT_ALLOWED' })?.field, 'domain');
  assert.equal(trustedKeyServerError({ code: 'TRUSTED_PROXIES_NOT_CONFIGURED' })?.field, 'trusted');
  assert.equal(trustedKeyServerError({ code: 'OTHER' }), null);
  assert.equal(trustedKeyServerError(new Error('x')), null);
});
