import assert from 'node:assert/strict';
import { test } from 'node:test';
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import Panel, { type IndexIntentAction } from '../../src/pages/projects/database/IndexManagementIntent';
import type { Index } from '../../src/types/database.types';
import { dashboardManagementService as service } from '../../src/services/dashboardManagement.service';
import { canApplyIntent, isIntentView, type IndexIntentView } from '../../src/types/dashboardManagement.types';
import { fixture } from './mockApi';
const project = '11111111-1111-4111-8111-111111111111';
const intent = '22222222-2222-4222-8222-222222222222';
const plan = '44444444-4444-4444-8444-444444444444';
const approval = '55555555-5555-4555-8555-555555555555';
const operation = '66666666-6666-4666-8666-666666666666';
const expiry = () => new Date(Date.now() + 60000).toISOString();
const planned = (): IndexIntentView => ({ id: intent, kind: 'index.create', state: 'planned', expires_at: expiry(), plan: { id: plan, project_id: project, digest: 'a'.repeat(64), base_revision: '7', expires_at: expiry(), status: 'prepared', commands: [{ method: 'POST', route: '/database/indexes', required_scopes: ['indexes.write'] }], impact: { before: {}, after: { name: 'idx' } } } });
const approved = (): IndexIntentView => ({ ...planned(), approval: { id: approval, plan_id: plan, digest: 'a'.repeat(64), expires_at: expiry() } });
const queued = (): IndexIntentView => ({ ...approved(), state: 'queued', operation: { id: operation, plan_id: plan, project_id: project, state: 'running', phase: 'staged', steps: [], residual_resources: ['physical-index'], project_revision: '7' } });
function reset() {
  fixture.gets = [];
  fixture.posts = [];
  fixture.error = undefined;
  fixture.deferred = undefined;
  fixture.getDeferred = undefined;
  fixture.value = planned();
  fixture.postValue = undefined;
}
function button(el: Element, text: string) {
  const b = [...el.querySelectorAll('button')].find(b => b.textContent === text);
  assert.ok(b, text);
  return b;
}
async function input(el: HTMLInputElement, value: string) {
  await act(async () => {
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')!.set!.call(el, value);
    el.dispatchEvent(new Event('input', { bubbles: true }));
  });
}
async function select(el: HTMLSelectElement, value: string) {
  await act(async () => {
    Object.getOwnPropertyDescriptor(HTMLSelectElement.prototype, 'value')!.set!.call(el, value);
    el.dispatchEvent(new Event('change', { bubbles: true }));
  });
}
async function mount(kind: IndexIntentAction['kind'] = 'index.create', index?: Index) {
  reset();
  const el = document.createElement('div');
  document.body.append(el);
  const root = createRoot(el);
  const render = async (p = project) => {
    await act(async () => root.render(<Panel projectId={p} action={{ kind, index }} onClose={() => { }} onChanged={() => { }} />));
  };
  await render();
  return {
    el, render, close: async () => {
      await act(async () => root.unmount());
      el.remove();
    }
  };
}
async function fillCreate(el: Element) {
  const inputs = el.querySelectorAll('input');
  await input(inputs[0], 'idx_notes');
  await select(el.querySelector('select')!, '33333333-3333-4333-8333-333333333333');
  await input(inputs[1], 'title');
}
test('prepare uses first-party owner endpoint, exact index DTO and one creation key; never approves or applies on mount', async () => {
  const m = await mount();
  try {
    assert.equal(fixture.posts.length, 0);
    assert.ok(fixture.gets.some(p => p.endsWith('/intents/context')));
    await fillCreate(m.el);
    await act(async () => button(m.el, 'Prepare plan').click());
    assert.equal(fixture.posts.length, 1);
    const p = fixture.posts[0];
    assert.equal(p.path, `/projects/${project}/management/intents`);
    assert.deepEqual(p.body, { kind: 'index.create', base_revision: '7', index: { name: 'idx_notes', collection_id: '33333333-3333-4333-8333-333333333333', index_type: 'single_field', fields: [{ field: 'title', order: 'asc', type: 'string' }] } });
    assert.match((p.options as {
      headers: Record<string, string>;
    }).headers['Idempotency-Key'], /^[0-9a-f-]{36}$/);
    assert.match(m.el.textContent!, /aaaaaaaa/);
    assert.equal(button(m.el, 'Apply approved plan').disabled, true);
    assert.equal(m.el.querySelector('a')?.getAttribute('href'), `/dashboard/projects/${project}/management/plans/${plan}`);
  }
  finally {
    await m.close();
  }
});
test('server receipt enables only explicit apply; polling/refresh cannot post or autoapprove', async () => {
  const m = await mount('resume');
  try {
    await input(m.el.querySelector('input')!, intent);
    await act(async () => button(m.el, 'Load intent').click());
    fixture.value = approved();
    await act(async () => button(m.el, 'Refresh server state').click());
    assert.equal(fixture.posts.length, 0);
    assert.equal(button(m.el, 'Apply approved plan').disabled, false);
    fixture.postValue = queued();
    await act(async () => button(m.el, 'Apply approved plan').click());
    assert.equal(fixture.posts.length, 1);
    assert.deepEqual(fixture.posts[0].body, { approval_id: approval, expected_plan_digest: 'a'.repeat(64) });
    assert.equal(fixture.posts[0].options, undefined, 'stable apply key stays server-only');
    assert.match(m.el.textContent!, /running.*staged/s);
    assert.match(m.el.textContent!, /physical-index/);
    assert.equal(button(m.el, 'Apply approved plan').disabled, true);
  }
  finally {
    await m.close();
  }
});
test('recovery state and residuals remain visible; no replay or automatic recovery', async () => {
  const m = await mount('resume');
  try {
    fixture.value = { ...queued(), operation: { ...queued().operation!, state: 'recovery_required', phase: 'activated' } };
    await input(m.el.querySelector('input')!, intent);
    await act(async () => button(m.el, 'Load intent').click());
    assert.match(m.el.textContent!, /Recovery is required/);
    assert.match(m.el.textContent!, /activated/);
    assert.equal(fixture.posts.length, 0);
    assert.equal(button(m.el, 'Apply approved plan').disabled, true);
  }
  finally {
    await m.close();
  }
});
test('cleanup preparation sends only prior operation and observed revision', async () => {
  const m = await mount('index.recover');
  try {
    fixture.postValue = { ...planned(), kind: 'index.recover' };
    await input(m.el.querySelector('input')!, operation);
    await act(async () => button(m.el, 'Prepare plan').click());
    assert.deepEqual(fixture.posts[0].body, { kind: 'index.recover', base_revision: '7', prior_operation_id: operation });
  }
  finally {
    await m.close();
  }
});
for (const outcome of ['success', 'failure'])
  test(`old ${outcome} after project change cannot show previous plan or post new action`, async () => {
    const m = await mount();
    try {
      await fillCreate(m.el);
      let resolve!: () => void;
      fixture.deferred = new Promise<void>(r => {
        resolve = r;
      });
      await act(async () => button(m.el, 'Prepare plan').click());
      const other = '77777777-7777-4777-8777-777777777777';
      await m.render(other);
      if (outcome === 'failure')
        fixture.error = new Error('old failure');
      await act(async () => resolve());
      assert.equal(fixture.posts.length, 1);
      assert.doesNotMatch(m.el.textContent!, /aaaaaaa|outcome could not/);
      assert.match(m.el.textContent!, /Base project revision/);
    }
    finally {
      await m.close();
    }
  });
test('typed model and service reject substituted/expired approval before a mutation', async () => {
  reset();
  for (const v of [{ ...approved(), approval: { ...approved().approval!, plan_id: operation } }, { ...approved(), approval: { ...approved().approval!, digest: 'b'.repeat(64) } }, { ...approved(), approval: { ...approved().approval!, expires_at: '2000-01-01T00:00:00Z' } }]) {
    assert.equal(canApplyIntent(v), false);
    await assert.rejects(service.apply(project, v));
  }
  assert.equal(isIntentView({ ...planned(), plan: { ...planned().plan!, project_id: operation } }, project), false);
  assert.equal(fixture.posts.length, 0);
});
test('retry after uncertain prepare keeps the same frozen request and key', async () => {
  const m = await mount();
  try {
    await fillCreate(m.el);
    fixture.error = new Error('unknown outcome');
    await act(async () => button(m.el, 'Prepare plan').click());
    assert.match(m.el.textContent!, /does not prove/);
    fixture.error = undefined;
    await act(async () => button(m.el, 'Retry same preparation').click());
    assert.equal(fixture.posts.length, 2);
    assert.deepEqual(fixture.posts[0], fixture.posts[1]);
  }
  finally {
    await m.close();
  }
});
test('TTL creation is explicitly paused with expiry and minimum grace', async () => {
  const m = await mount();
  try {
    await fillCreate(m.el);
    await select(m.el.querySelectorAll('select')[1], 'ttl');
    await select(m.el.querySelectorAll('select')[3], 'timestamp');
    await input(m.el.querySelectorAll('input')[2], '7200');
    await act(async () => button(m.el, 'Prepare plan').click());
    const body = fixture.posts[0].body as {
      index: {
        expire_after_seconds: number;
        ttl: unknown;
        fields: unknown;
      };
    };
    assert.equal(body.index.expire_after_seconds, 7200);
    assert.deepEqual(body.index.ttl, { state: 'paused', grace_seconds: 86400 });
    assert.deepEqual(body.index.fields, [{ field: 'title', order: 'asc', type: 'timestamp' }]);
  }
  finally {
    await m.close();
  }
});
const index: Index = { id: operation, name: 'idx', collection: 'notes', index_type: 'ttl', fields: [{ field: 'expires', type: 'timestamp', order: 'asc' }], revision: '8', generation: '3', status: 'ready', query_count: 0, created_at: '', updated_at: '' };
for (const kind of ['index.rebuild', 'index.delete', 'index.ttl'] as const)
  test(`${kind} carries observed resource CAS and no legacy mutation`, async () => {
    const m = await mount(kind, index);
    try {
      fixture.postValue = { ...planned(), kind };
      await act(async () => button(m.el, 'Prepare plan').click());
      const extra = kind === 'index.rebuild' ? { expected_generation: '3' } : kind === 'index.ttl' ? { ttl: { state: 'paused', grace_seconds: 86400 } } : {};
      assert.deepEqual(fixture.posts[0].body, { kind, base_revision: '7', resource_id: operation, expected_revision: '8', ...extra });
      assert.equal(fixture.posts.length, 1);
      assert.match(fixture.posts[0].path, /management\/intents$/);
    }
    finally {
      await m.close();
    }
  });
test('automatic approval polling performs only reads', async () => {
  const m = await mount('resume');
  try {
    await input(m.el.querySelector('input')!, intent);
    await act(async () => button(m.el, 'Load intent').click());
    const before = fixture.gets.length;
    fixture.value = approved();
    await act(async () => new Promise(resolve => setTimeout(resolve, 2100)));
    assert.ok(fixture.gets.length > before);
    assert.equal(fixture.posts.length, 0);
    assert.equal(button(m.el, 'Apply approved plan').disabled, false);
  }
  finally {
    await m.close();
  }
});
test('expired receipt remains inspectable but cannot apply', async () => {
  const m = await mount('resume');
  try {
    fixture.value = { ...approved(), approval: { ...approved().approval!, expires_at: '2000-01-01T00:00:00Z' } };
    await input(m.el.querySelector('input')!, intent);
    await act(async () => button(m.el, 'Load intent').click());
    assert.equal(button(m.el, 'Apply approved plan').disabled, true);
    assert.equal(fixture.posts.length, 0);
  }
  finally {
    await m.close();
  }
});
for (const action of ['apply', 'cancel'])
  test(`deferred poll cannot overwrite newer explicit ${action} result`, async () => {
    const m = await mount('resume');
    try {
      fixture.value = action === 'apply' ? approved() : queued();
      await input(m.el.querySelector('input')!, intent);
      await act(async () => button(m.el, 'Load intent').click());
      let resolve!: () => void;
      fixture.getDeferred = new Promise<void>(r => {
        resolve = r;
      });
      const before = fixture.gets.length;
      await act(async () => new Promise(r => setTimeout(r, 2100)));
      assert.ok(fixture.gets.length > before, 'poll started');
      fixture.getDeferred = undefined;
      fixture.postValue = action === 'apply' ? queued() : { ...queued(), operation: { ...queued().operation!, state: 'cancelled' } };
      let releaseWrite!: () => void;
      fixture.deferred = new Promise<void>(r => {
        releaseWrite = r;
      });
      await act(async () => button(m.el, action === 'apply' ? 'Apply approved plan' : 'Request cancellation').click());
      assert.equal(fixture.posts.length, 1);
      // Resolve the server write and old read within one React batch. Do not
      // rely on the operation-state effect cleanup to fence the old response.
      await act(async () => {
        releaseWrite();
        for (let n = 0; n < 8; n++)
          await Promise.resolve();
        resolve();
      });
      assert.match(m.el.textContent!, action === 'apply' ? /State: running/ : /State: cancelled/);
      assert.equal(button(m.el, 'Apply approved plan').disabled, true, 'old read cannot restore planned action');
    }
    finally {
      await m.close();
    }
  });
test('deferred poll cannot replace newer manual receipt refresh in the same planned state', async () => {
  const m = await mount('resume');
  try {
    await input(m.el.querySelector('input')!, intent);
    await act(async () => button(m.el, 'Load intent').click());
    let release!: () => void;
    fixture.getDeferred = new Promise<void>(r => {
      release = r;
    });
    await act(async () => new Promise(r => setTimeout(r, 2100)));
    fixture.getDeferred = undefined;
    fixture.value = approved();
    await act(async () => button(m.el, 'Refresh server state').click());
    assert.equal(button(m.el, 'Apply approved plan').disabled, false);
    await act(async () => release());
    assert.equal(button(m.el, 'Apply approved plan').disabled, false, 'old planned read cannot discard newer approval receipt');
    assert.equal(fixture.posts.length, 0);
  }
  finally {
    await m.close();
  }
});
