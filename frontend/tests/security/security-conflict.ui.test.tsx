import './would-deny.ui.test';
import assert from 'node:assert/strict';
import { test } from 'node:test';
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { MemoryRouter } from 'react-router-dom';
import { AxiosError, AxiosHeaders } from 'axios';
import api from '../../src/services/api';
import SecurityOverview from '../../src/components/security/SecurityOverview';

async function change(action: () => void) {
  await act(async () => { action(); });
}

for (const operation of ['save', 'reset', 'mode'] as const) {
  test(`dashboard ${operation} binds the reviewed revision and recovers from concurrent writes`, async () => {
    const previous = api.defaults.adapter;
    let version = 7;
    let policy: unknown = true;
    let currentMode = 'report_only';
    let policyReads = 0;
    const writes: string[] = [];
    api.defaults.adapter = async config => {
      const success = (data: unknown) => ({ data: { success: true, data }, status: 200, statusText: 'OK', headers: new AxiosHeaders(), config });
      if (config.method === 'get') {
        if (config.url?.endsWith('/security/policies')) {
          policyReads++;
          return success([{ name: 'ai.chat', expression: policy, is_default: false, version }]);
        }
        if (config.url?.endsWith('/security/modes?versioned=1')) {
          const view = { mode: currentMode, version: String(version) };
          return success({ ai: view, storage: view, notifications: view });
        }
        if (config.url?.includes('/would-deny')) return success({ policies: [] });
        if (config.url?.endsWith('/collections') || config.url?.endsWith('/role-sources/review')) return success([]);
      }
      const path = operation === 'mode' ? '/security/modes/ai' : '/security/policies/ai.chat';
      const method = operation === 'reset' ? 'delete' : 'put';
      assert.equal(config.url, '/projects/fixture' + path);
      assert.equal(config.method, method);
      const match = String(config.headers.get('If-Match'));
      writes.push(match);
      if (match !== JSON.stringify(String(version))) {
        throw new AxiosError('stale', AxiosError.ERR_BAD_REQUEST, config, undefined, {
          status: 409, statusText: 'Conflict', headers: new AxiosHeaders(), config,
          data: { success: false, error: { code: 'VERSION_CONFLICT', message: 'configuration changed' } },
        });
      }
      version++;
      if (operation === 'mode') currentMode = JSON.parse(config.data).mode;
      else policy = operation === 'reset' ? false : JSON.parse(config.data).expression;
      return success(null);
    };
    document.body.innerHTML = '<div id="dashboard-fixture"></div>';
    const host = document.querySelector('#dashboard-fixture')!;
    const root = createRoot(host);
    const button = (name: string) => {
      const result = Array.from(host.querySelectorAll('button')).find(b => b.textContent === name);
      assert.ok(result); return result;
    };
    const select = () => host.querySelector<HTMLSelectElement>('select[aria-label="Use AI chat: condition type"]')!;
    const choose = (value: string) => change(() => {
      select().value = value;
      select().dispatchEvent(new Event('change', { bubbles: true }));
    });
    const switchMode = () => change(() => host.querySelector<HTMLInputElement>('#security-mode-ai')!.click());
    try {
      await change(() => root.render(<MemoryRouter><SecurityOverview projectId="fixture" /></MemoryRouter>));
      if (operation === 'save') await choose('auth');
      if (operation === 'mode') await switchMode();
      version++; policy = false;
      const action = operation === 'mode' ? 'Enforce now' : operation === 'reset' ? 'Reset to default' : 'Save';
      await change(() => button(action).click());
      assert.deepEqual(writes, ['"7"']);
      assert.equal(policy, false);
      assert.equal(currentMode, 'report_only');
      assert.match(host.textContent ?? '', /This setting has changed/);
      if (operation === 'mode') {
        assert.equal(host.querySelector('[role="alertdialog"]'), null);
        await switchMode();
      } else {
        assert.equal(policyReads, 1);
        if (operation === 'save') assert.equal(select().value, 'auth');
        await change(() => button('Reload and discard local edits').click());
        assert.equal(select().value, 'deny');
        if (operation === 'save') await choose('auth');
      }
      await change(() => button(action).click());
      assert.deepEqual(writes, ['"7"', '"8"']);
      assert.equal(version, 9);
    } finally {
      await change(() => root.unmount());
      api.defaults.adapter = previous;
    }
  });
}
