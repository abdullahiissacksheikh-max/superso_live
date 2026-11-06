// Admin Media console: pending → server-confirmed success | failure → settled.
// Run (from frontend/): node node_modules/typescript/bin/tsc -p tests/media && node node_modules/.tmp/media-tests/tests/media/actionRunner.test.js
// (executed directly: `node --test` skips paths under node_modules)
import assert from 'node:assert/strict';
import { test } from 'node:test';
import { ActionRunner, LatestOnly, PENDING_LABEL, pendingLabel } from '../../src/pages/projects/media/actionRunner.js';
import type { ActionState } from '../../src/pages/projects/media/actionRunner.js';

function deferred<T>() {
  let resolve!: (v: T) => void;
  let reject!: (e: unknown) => void;
  const promise = new Promise<T>((res, rej) => { resolve = res; reject = rej; });
  return { promise, resolve, reject };
}

function harness(confirm = true) {
  const states: ActionState[] = [];
  const asked: string[] = [];
  const runner = new ActionRunner((s) => states.push(s), (t) => { asked.push(t); return confirm; });
  return { runner, states, asked, last: () => states[states.length - 1] };
}

test('pending while in flight; "Saving…" only on that control; success only after the server responds', async () => {
  const h = harness();
  const d = deferred<{ status: string }>();
  let applied: unknown = null;
  const p = h.runner.run('end', 'End', () => d.promise, { onSuccess: (r) => { applied = r; } });
  assert.equal(h.runner.pending, 'end');
  assert.equal(pendingLabel(h.runner.pending, 'end', 'End'), PENDING_LABEL);
  assert.equal(pendingLabel(h.runner.pending, 'start', 'Start'), 'Start');
  assert.equal(applied, null, 'nothing applied before the response');
  assert.equal(h.last().notice, null, 'no success claimed before the response');
  d.resolve({ status: 'ended' });
  assert.equal(await p, true);
  assert.deepEqual(applied, { status: 'ended' }, 'the server response is applied');
  assert.equal(h.runner.pending, null);
  assert.deepEqual(h.last().notice, { kind: 'ok', text: 'End succeeded' });
});

test('failure: confirmed state untouched, server error (with code) shown, pending cleared, no retry', async () => {
  const h = harness();
  let calls = 0;
  let applied = false;
  const ok = await h.runner.run('unmute', 'unmute', async () => {
    calls++;
    throw Object.assign(new Error('participant is force-muted; clear the force mute first'), { code: 'MEDIA_INVALID_STATE' });
  }, { onSuccess: () => { applied = true; } });
  assert.equal(ok, false);
  assert.equal(applied, false);
  assert.equal(calls, 1, 'no automatic retry');
  assert.equal(h.runner.pending, null);
  assert.deepEqual(h.last().notice, { kind: 'err', text: 'participant is force-muted; clear the force mute first (MEDIA_INVALID_STATE)' });
});

test('rapid repeated clicks: a second submission while pending is refused (no duplicate request)', async () => {
  const h = harness();
  const d = deferred<null>();
  let calls = 0;
  const first = h.runner.run('kick', 'kick', () => { calls++; return d.promise; });
  assert.equal(await h.runner.run('kick', 'kick', () => { calls++; return Promise.resolve(null); }), false);
  assert.equal(await h.runner.run('ban', 'ban', () => { calls++; return Promise.resolve(null); }), false, 'conflicting op refused too');
  assert.equal(calls, 1);
  d.resolve(null);
  assert.equal(await first, true);
  assert.equal(await h.runner.run('ban', 'ban', () => { calls++; return Promise.resolve(null); }), true, 'next action works once settled');
  assert.equal(calls, 2);
});

test('declined confirmation: nothing sent, never pending', async () => {
  const h = harness(false);
  let calls = 0;
  assert.equal(await h.runner.run('end', 'End', () => { calls++; return Promise.resolve(null); }, { confirm: 'End this session?' }), false);
  assert.equal(calls, 0);
  assert.deepEqual(h.asked, ['End this session?']);
  assert.equal(h.runner.pending, null);
  assert.equal(h.states.length, 0);
});

test('panel unmounts while pending (participant left / session ended / navigation): settles silently', async () => {
  const h = harness();
  const d = deferred<null>();
  const p = h.runner.run('promote', 'promote', () => d.promise);
  const before = h.states.length;
  h.runner.dispose();
  d.reject(new Error('network down'));
  assert.equal(await p, false);
  assert.equal(h.states.length, before, 'no state written after disposal');
  assert.equal(h.runner.pending, null);
  assert.equal(await h.runner.run('x', 'x', () => Promise.resolve(null)), false, 'disposed runner accepts nothing');
});

test('successText: custom and suppressed notices', async () => {
  const h = harness();
  await h.runner.run('all', 'Admit all', () => Promise.resolve({ admitted: 3 }), { successText: (r) => `Admitted ${r.admitted} participant(s)` });
  assert.deepEqual(h.last().notice, { kind: 'ok', text: 'Admitted 3 participant(s)' });
  await h.runner.run('s1:start', 'Start', () => Promise.resolve(null), { successText: () => null });
  assert.equal(h.last().notice, null);
});

test('LatestOnly: an older read that resolves last never overwrites newer server state', async () => {
  const latest = new LatestOnly();
  let shown = '';
  const older = deferred<string>();
  const newer = deferred<string>();
  const read = (d: { promise: Promise<string> }) => {
    const current = latest.begin();
    return d.promise.then((v) => { if (current()) shown = v; });
  };
  const a = read(older);
  const b = read(newer);
  newer.resolve('after the mutation');
  await b;
  older.resolve('before the mutation');
  await a;
  assert.equal(shown, 'after the mutation');
});
