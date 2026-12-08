// Expression picker model (ARCH-09).
// Run (from frontend/): node node_modules/typescript/bin/tsc -p tests/security && node node_modules/.tmp/security-tests/tests/security/policyExpression.test.js && node node_modules/.tmp/security-tests/tests/security/securityApi.test.js
import assert from 'node:assert/strict';
import { test } from 'node:test';
import {
  MAX_CONDITIONS,
  countConditions,
  describeExpr,
  emptyNode,
  exprDepth,
  kindOptions,
  parseExpr,
  parseRoleValues,
  roleCollections,
  serializeExpr,
  usesOwnership,
  validateExpr,
  type PolicyExpr,
} from '../../src/components/security/policyExpression.js';

const role = (collection: string, field: string, values: string[]): PolicyExpr => ({ role: { collection, field, in: values } });

test('canonical expressions round-trip through the editor model', () => {
  const cases: PolicyExpr[] = [
    true,
    false,
    'auth',
    'owner',
    { owner_field: 'user_id' },
    role('members', 'role', ['admin', 'super_admin']),
    { any: ['owner', role('members', 'role', ['teacher'])] },
    { all: ['auth', { any: [{ owner_field: 'driver_id' }, role('staff', 'kind', ['dispatcher'])] }] },
  ];
  for (const c of cases) {
    assert.deepEqual(serializeExpr(parseExpr(c)), c, JSON.stringify(c));
    // and through JSON, as the server stores it
    assert.deepEqual(serializeExpr(parseExpr(JSON.parse(JSON.stringify(c)))), c);
  }
});

test('legacy string aliases normalise to canonical values', () => {
  assert.equal(serializeExpr(parseExpr('public')), true);
  assert.equal(serializeExpr(parseExpr('true')), true);
  assert.equal(serializeExpr(parseExpr('false')), false);
  assert.equal(serializeExpr(parseExpr('deny')), false);
  assert.equal(serializeExpr(parseExpr('authenticated')), 'auth');
  assert.equal(serializeExpr(parseExpr(null)), false);
});

test('unknown forms are preserved and reported, never silently changed', () => {
  for (const raw of ['admin', { owner: true }, { role: { collection: 'm', field: 'r', in: ['a'], extra: 1 } }, { any: [], all: [] }, 42]) {
    const n = parseExpr(raw);
    assert.equal(n.kind, 'unknown');
    assert.deepEqual(serializeExpr(n), raw);
    assert.ok(validateExpr(n, 'rule').length > 0);
  }
});

test('valid expressions have no errors', () => {
  for (const c of [true, false, 'auth', 'owner', { owner_field: 'uid' }, role('members', 'role', ['admin'])] as PolicyExpr[]) {
    assert.deepEqual(validateExpr(parseExpr(c), 'rule'), [], JSON.stringify(c));
  }
});

test('depth limit: three levels including leaves', () => {
  const ok: PolicyExpr = { any: [{ all: ['auth', 'owner'] }] };
  assert.equal(exprDepth(parseExpr(ok)), 3);
  assert.deepEqual(validateExpr(parseExpr(ok), 'rule'), []);
  const tooDeep: PolicyExpr = { any: [{ all: [{ any: ['auth'] }] }] };
  assert.ok(validateExpr(parseExpr(tooDeep), 'rule').some((e) => e.includes('nested')));
});

test('condition limit: at most 8 leaves', () => {
  const leaves = (n: number): PolicyExpr => ({ any: Array.from({ length: n }, () => 'auth' as PolicyExpr) });
  assert.equal(countConditions(parseExpr(leaves(MAX_CONDITIONS))), MAX_CONDITIONS);
  assert.deepEqual(validateExpr(parseExpr(leaves(MAX_CONDITIONS)), 'rule'), []);
  assert.ok(validateExpr(parseExpr(leaves(MAX_CONDITIONS + 1)), 'rule').some((e) => e.includes('At most 8')));
});

test('role and owner_field validation', () => {
  assert.ok(validateExpr(parseExpr(role('', 'role', ['a'])), 'rule').length > 0);
  assert.ok(validateExpr(parseExpr(role('members', '', ['a'])), 'rule').length > 0);
  assert.ok(validateExpr(parseExpr(role('members', 'role', [])), 'rule').length > 0);
  assert.ok(validateExpr(parseExpr(role('a/b', 'role', ['x'])), 'rule').length > 0);
  assert.ok(validateExpr(parseExpr(role('members', 'role', Array.from({ length: 33 }, (_, i) => `r${i}`))), 'rule').length > 0);
  assert.ok(validateExpr(parseExpr({ owner_field: ' uid' }), 'rule').length > 0);
  assert.ok(validateExpr(parseExpr({ any: [] }), 'rule').length > 0);
});

test('service mode hides and rejects ownership', () => {
  const kinds = kindOptions('service', 1).map((o) => o.kind);
  assert.ok(!kinds.includes('owner'));
  assert.ok(!kinds.includes('owner_field'));
  assert.ok(kinds.includes('role') && kinds.includes('deny') && kinds.includes('any'));
  assert.ok(kindOptions('rule', 1).some((o) => o.kind === 'owner'));
  assert.equal(kindOptions('service', 1)[0].label, 'No one (trusted server key only)');
  for (const c of ['owner', { owner_field: 'uid' }, { any: ['auth', 'owner'] }] as PolicyExpr[]) {
    assert.ok(usesOwnership(parseExpr(c)));
    assert.ok(validateExpr(parseExpr(c), 'service').some((e) => e.includes('Owner')), JSON.stringify(c));
    assert.ok(!validateExpr(parseExpr(c), 'rule').some((e) => e.includes('no meaning')));
  }
  assert.deepEqual(validateExpr(parseExpr(role('members', 'role', ['admin'])), 'service'), []);
});

test('combinators are not offered at the deepest level', () => {
  assert.ok(kindOptions('rule', 2).some((o) => o.kind === 'any'));
  assert.ok(!kindOptions('rule', 3).some((o) => o.kind === 'any' || o.kind === 'all'));
});

test('helpers: role values, role collections, labels, empty nodes', () => {
  assert.deepEqual(parseRoleValues(' admin, teacher,, admin ,'), ['admin', 'teacher']);
  assert.deepEqual(roleCollections(parseExpr({ any: [role('members', 'role', ['a']), { all: [role('staff', 'k', ['b']), role('members', 'x', ['c'])] }] })), ['members', 'staff']);
  assert.equal(describeExpr(parseExpr(false), 'service'), 'No one (trusted server key only)');
  assert.equal(describeExpr(parseExpr(false), 'rule'), 'Deny All');
  assert.equal(describeExpr(parseExpr(role('members', 'role', ['admin']))), 'Role members.role in [admin]');
  assert.deepEqual(serializeExpr(emptyNode('role')), { role: { collection: '', field: '', in: [] } });
  assert.deepEqual(serializeExpr(emptyNode('any')), { any: ['auth'] });
});
