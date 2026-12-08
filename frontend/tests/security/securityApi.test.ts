// Owner security API client (ARCH-09) against a recording fake HTTP client.
import assert from 'node:assert/strict';
import { test } from 'node:test';
import {
  createSecurityApi,
  normalizeCallbackHost,
  policyErrorMessage,
  policyExpression,
  type HttpLike,
} from '../../src/services/securityApi.js';

type Call = { method: string; url: string; body?: unknown };

function fake(responses: Record<string, unknown>) {
  const calls: Call[] = [];
  const reply = (method: string, url: string, body?: unknown) => {
    calls.push({ method, url, body });
    const r = responses[`${method} ${url}`];
    if (r instanceof Error) return Promise.reject(r);
    return Promise.resolve({ data: (r ?? { success: true, data: null }) as never });
  };
  const http: HttpLike = {
    get: (url) => reply('GET', url),
    put: (url, body) => reply('PUT', url, body),
    delete: (url) => reply('DELETE', url),
  };
  return { http, calls };
}

const P = 'p-1';

test('policies: list, set (body {expression}), reset', async () => {
  const list = [{ name: 'users.read', expression: false, is_default: true, version: 0 }];
  const expr = { role: { collection: 'members', field: 'role', in: ['admin'] } };
  const { http, calls } = fake({
    [`GET /projects/${P}/security/policies`]: { success: true, data: list },
    [`PUT /projects/${P}/security/policies/users.read`]: { success: true, data: { name: 'users.read', expression: expr } },
  });
  const api = createSecurityApi(http);
  assert.deepEqual(await api.listPolicies(P), list);
  assert.deepEqual(await api.setPolicy(P, 'users.read', expr), { name: 'users.read', expression: expr });
  await api.resetPolicy(P, 'users.read');
  assert.deepEqual(calls, [
    { method: 'GET', url: `/projects/${P}/security/policies`, body: undefined },
    { method: 'PUT', url: `/projects/${P}/security/policies/users.read`, body: { expression: expr } },
    { method: 'DELETE', url: `/projects/${P}/security/policies/users.read`, body: undefined },
  ]);
  assert.equal(policyExpression(list, 'users.read'), false);
  assert.equal(policyExpression(list, 'ai.chat'), undefined);
});

test('modes and role-source review', async () => {
  const modes = { notifications: 'report_only', storage: 'enforced', ai: 'report_only' };
  const review = [{ collection: 'members', doc_id: 'u1', created_by: 'u1' }];
  const { http, calls } = fake({
    [`GET /projects/${P}/security/modes`]: { success: true, data: modes },
    [`GET /projects/${P}/security/role-sources/review`]: { success: true, data: review },
  });
  const api = createSecurityApi(http);
  assert.deepEqual(await api.getModes(P), modes);
  await api.setMode(P, 'storage', 'enforced');
  assert.deepEqual(await api.roleSourceReview(P), review);
  assert.deepEqual(calls[1], { method: 'PUT', url: `/projects/${P}/security/modes/storage`, body: { mode: 'enforced' } });
});

test('callback hosts: get/put under payment/gateway, null hosts → []', async () => {
  const { http, calls } = fake({
    [`GET /projects/${P}/payment/gateway/callback-hosts`]: { success: true, data: { hosts: null } },
    [`PUT /projects/${P}/payment/gateway/callback-hosts`]: { success: true, data: { hosts: ['shop.example.com'] } },
  });
  const api = createSecurityApi(http);
  assert.deepEqual(await api.getCallbackHosts(P), []);
  assert.deepEqual(await api.setCallbackHosts(P, ['Shop.Example.com']), ['shop.example.com']);
  assert.deepEqual(calls[1].body, { hosts: ['Shop.Example.com'] });
});

test('would-deny counts and capabilities', async () => {
  const { http, calls } = fake({
    [`GET /projects/${P}/security/would-deny?days=7`]: { success: true, data: { days: 7, policies: [{ policy: 'notifications.user_data', count: 3 }] } },
    [`GET /projects/${P}/security/capabilities`]: { success: true, data: { trusted_proxies_configured: false } },
  });
  const api = createSecurityApi(http);
  assert.deepEqual(await api.wouldDeny(P), [{ policy: 'notifications.user_data', count: 3 }]);
  assert.deepEqual(await api.capabilities(P), { trusted_proxies_configured: false });
  assert.equal(calls.length, 2);
});

test('path segments are encoded; failure envelopes and transport errors surface', async () => {
  const err = Object.assign(new Error('role source members is writable'), { code: 'ROLE_SOURCE_NOT_PROTECTED', status: 422 });
  const { http, calls } = fake({
    [`GET /projects/a%2Fb/security/policies`]: { success: false, error: { message: 'nope' } },
    [`PUT /projects/${P}/security/policies/users.read`]: err,
  });
  const api = createSecurityApi(http);
  await assert.rejects(api.listPolicies('a/b'), /nope/);
  assert.equal(calls[0].url, '/projects/a%2Fb/security/policies');
  await assert.rejects(api.setPolicy(P, 'users.read', true), (e: unknown) => e === err);
  assert.match(policyErrorMessage(err, 'x'), /^Role source not protected: /);
  assert.match(policyErrorMessage({ code: 'INVALID_RULES', message: 'bad' }, 'x'), /^Invalid expression: bad/);
  assert.equal(policyErrorMessage(null, 'fallback'), 'fallback');
});

test('callback host normalisation mirrors the server', () => {
  assert.deepEqual(normalizeCallbackHost(' Shop.Example.COM '), { value: 'shop.example.com' });
  assert.deepEqual(normalizeCallbackHost('*.example.com'), { value: '*.example.com' });
  for (const bad of ['https://shop.example.com', 'shop.example.com:443', 'shop.example.com/x', '*', '*.com', 'nodot', '*.10.0.0.1', '']) {
    assert.ok('error' in normalizeCallbackHost(bad), bad);
  }
});
