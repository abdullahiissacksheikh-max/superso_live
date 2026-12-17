import '../../security/security-conflict.ui.test';
import assert from 'node:assert/strict';
import { test } from 'node:test';
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { AxiosError, AxiosHeaders, isAxiosError } from 'axios';
import api, { ApiError } from '../../../src/services/api';
import DatabaseRules from '../../../src/pages/projects/database/DatabaseRules';
import type { Rules } from '../../../src/types/database.types';

const project = 'fixture-project';
const base = `/projects/${project}/database`;
const conflictText = 'Rules changed since this view was loaded. Reload and review the latest draft before trying again.';
function initial(): Rules {
  return { id: 'fixture-rule', collection: 'fixture_rules', rules: { read: false, write: false },
    version: 7, head_revision: '7', draft_revision: '7', live_revision: '6',
    live_rules: { read: false, write: false }, is_deployed: true, updated_at: '2026-01-01T00:00:00Z' };
}
async function flush() {
  for (let i = 0; i < 8; i++) await act(async () => { await Promise.resolve(); });
}
function button(text: string | RegExp): HTMLButtonElement {
  const list = [...document.querySelectorAll('button')].filter(b => typeof text === 'string' ? b.textContent === text : text.test(b.textContent ?? ''));
  assert.equal(list.length, 1, `expected unique button ${String(text)}`);
  return list[0];
}
function readSelect(): HTMLSelectElement {
  const select = document.querySelector<HTMLSelectElement>('select[aria-label="Read (default): condition type"]');
  assert.ok(select);
  return select;
}
async function click(target: HTMLButtonElement) {
  assert.equal(target.disabled, false);
  await act(async () => { target.click(); });
  await flush();
}
async function mount(status: number, normalized: boolean) {
  let server = initial();
  const seen: { method?: string; url?: string; revision?: string; body?: unknown }[] = [];
  const observed: unknown[] = [];
  const unexpected: string[] = [];
  let reads = 0;
  const previous = api.defaults.adapter;
  api.defaults.adapter = async config => {
    const response = (data: unknown) => ({ data: { success: true, data }, status: 200, statusText: 'OK', headers: new AxiosHeaders(), config });
    if (config.method === 'get' && config.url === `${base}/collections`) return response([{ id: 'fixture-collection', path: 'fixture_rules', name: 'fixture_rules' }]);
    if (config.method === 'get' && config.url === `/projects/${project}/security/policies`) return response([]);
    if (config.method === 'get' && config.url === `${base}/rules`) { reads++; return response([structuredClone(server)]); }
    if ((config.method === 'put' && config.url === `${base}/rules`) || (config.method === 'post' && config.url === `${base}/rules/deploy`)) {
      seen.push({ method: config.method, url: config.url, revision: String(config.headers.get('If-Match')), body: JSON.parse(config.data) });
      const data = normalized ? { success: false, error: { code: 'FIXTURE_ERROR', message: 'fixture rejection' } } : {};
      throw new AxiosError('fixture rejection', AxiosError.ERR_BAD_REQUEST, config, undefined,
        { config, data, status, statusText: 'Rejected', headers: new AxiosHeaders() });
    }
    unexpected.push(`${config.method} ${config.url}`);
    throw Error('UNEXPECTED_ADAPTER_ROUTE');
  };
  const interceptor = api.interceptors.response.use(r => r, error => { observed.push(error); return Promise.reject(error); });
  document.body.innerHTML = '';
  const container = document.createElement('div'); document.body.append(container);
  const root = createRoot(container);
  await act(async () => { root.render(<MemoryRouter initialEntries={[`/projects/${project}/rules`]}><Routes><Route path="/projects/:id/rules" element={<DatabaseRules />} /></Routes></MemoryRouter>); });
  await flush();
  await click(button('Edit'));
  return {
    seen, observed, unexpected, get reads() { return reads; }, get server() { return server; },
    concurrentUpdate() { server = { ...server, version: 8, head_revision: '8', draft_revision: '8', rules: { read: true, write: false } }; },
    async close() { await act(async () => root.unmount()); api.defaults.adapter = previous; api.interceptors.response.eject(interceptor); },
  };
}

for (const operation of ['save', 'deploy'] as const) for (const normalized of [true, false]) {
  test(`${operation}: ${normalized ? 'real interceptor ApiError' : 'legacy raw Axios'} 409 preserves draft and offers explicit reload`, async () => {
    const fixture = await mount(409, normalized);
    try {
      if (operation === 'save') {
        await act(async () => { readSelect().value = 'auth'; readSelect().dispatchEvent(new Event('change', { bubbles: true })); });
        assert.equal(readSelect().value, 'auth');
      }
      fixture.concurrentUpdate();
      await click(button(operation === 'save' ? 'Save Draft' : /^▶ Deploy v7$/));
      assert.equal(fixture.seen.length, 1);
      assert.equal(fixture.seen[0].revision, '"7"');
      assert.equal(fixture.reads, 1, 'conflict must not silently refresh/overwrite local draft');
      assert.equal(fixture.server.head_revision, '8'); assert.equal(fixture.server.live_revision, '6');
      assert.equal(fixture.observed.length, 1);
      assert.equal(fixture.observed[0] instanceof ApiError, normalized);
      assert.equal(isAxiosError(fixture.observed[0]), !normalized);
      assert.equal(readSelect().value, operation === 'save' ? 'auth' : 'deny');
      assert.ok(document.querySelector('[role="alert"]')?.textContent?.includes(conflictText));
      await click(button('Reload and discard local edits'));
      assert.equal(fixture.reads, 2);
      await click(button('Edit'));
      assert.equal(readSelect().value, 'allow', 'only explicit reload adopts the latest server draft');
      assert.equal(fixture.unexpected.length, 0);
    } finally { await fixture.close(); }
  });
}
for (const [operation, status] of [['save', 403], ['deploy', 400]] as const) {
  test(`${operation}: normalized ${status} preserves ordinary error behavior`, async () => {
    const fixture = await mount(status, true);
    try {
      if (operation === 'save') await act(async () => { readSelect().value = 'auth'; readSelect().dispatchEvent(new Event('change', { bubbles: true })); });
      await click(button(operation === 'save' ? 'Save Draft' : /^▶ Deploy v7$/));
      assert.ok(fixture.observed[0] instanceof ApiError);
      assert.equal(fixture.reads, 1);
      assert.ok(document.querySelector('[role="alert"]')?.textContent?.includes('fixture rejection'));
      assert.equal([...document.querySelectorAll('button')].some(b => b.textContent === 'Reload and discard local edits'), false);
      assert.equal(readSelect().value, operation === 'save' ? 'auth' : 'deny');
      assert.equal(fixture.server.live_revision, '6');
      assert.equal(fixture.unexpected.length, 0);
    } finally { await fixture.close(); }
  });
}
