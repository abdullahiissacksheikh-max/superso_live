import assert from 'node:assert/strict';
import { test } from 'node:test';
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { MemoryRouter } from 'react-router-dom';
import { AxiosError, AxiosHeaders } from 'axios';
import api from '../../src/services/api';
import SecurityOverview from '../../src/components/security/SecurityOverview';

type Count = {policy: string; count: number};
type Counts = Count[] | null | 'refused';
const seeded = [{ policy: 'storage.write', count: 7 }];
const emptyText = 'No would-deny requests recorded.';

function fixture(read: (project: string) => Counts | Promise<Counts>, conflict = false, refuseReload = false) {
  const previous = api.defaults.adapter;
  const host = document.createElement('div');
  document.body.append(host);
  const root = createRoot(host);
  const reads: string[] = [];
  let version = 1;
  api.defaults.adapter = async config => {
    const success = (data: unknown) => ({
      config, status: 200, statusText: 'OK', headers: new AxiosHeaders(), data: { success: true, data },
    });
    const reject = (status: number, code: string, message: string) =>
      new AxiosError(message, AxiosError.ERR_BAD_REQUEST, config, undefined, {
        config, status, statusText: message, headers: new AxiosHeaders(), data: {success: false, error: {code, message}},
      });
    if (config.method === 'put' && config.url === '/projects/seed/security/modes/ai') {
      version++;
      if (conflict) throw reject(409, 'VERSION_CONFLICT', 'Changed');
      return success(null);
    }
    assert.equal(config.method, 'get');
    const match = config.url?.match(/^\/projects\/(\w+)\/security\/would-deny\?days=7$/);
    if (match) {
      reads.push(match[1]);
      const policies = await read(match[1]);
      if (policies === 'refused') throw reject(403, 'FORBIDDEN', 'Counts unavailable');
      return success({ days: 7, policies });
    }
    if (config.url?.endsWith('/security/modes?versioned=1')) {
      if (version > 1 && refuseReload) {
        refuseReload = false;
        throw reject(403, 'FORBIDDEN', 'Modes unavailable');
      }
      const entry = {mode: version === 1 ? 'report_only' : 'enforced', version: String(version)};
      return success({ ai: entry, notifications: entry, storage: entry });
    }
    if (config.url?.endsWith('/collections') || config.url?.endsWith('/security/policies')
        || config.url?.endsWith('/role-sources/review')) return success([]);
    throw new Error('Unexpected dashboard request');
  };
  return {
    host, reads,
    render: (projectId: string) => act(async () => {
      root.render(<MemoryRouter><SecurityOverview projectId={projectId} /></MemoryRouter>);
    }),
    panel() {
      const title = Array.from(host.querySelectorAll('h3')).find(h => h.textContent === 'Would-deny in the last 7 days');
      assert.ok(title?.parentElement);
      return title.parentElement;
    },
    async enforce() {
      await act(async () => {host.querySelector<HTMLInputElement>('#security-mode-ai')!.click();});
      const button = Array.from(host.querySelectorAll('button')).find(b => b.textContent === 'Enforce now');
      assert.ok(button);
      await act(async () => {button.click();});
    },
    async close() {
      await act(async () => {root.unmount();});
      host.remove();
      api.defaults.adapter = previous;
    },
  };
}

test('dashboard renders the seven-day count and distinguishes refusal and empty counters', async () => {
  const ui = fixture(project => project === 'seed' ? seeded : project === 'refused' ? 'refused' : []);
  try {
    await ui.render('seed');
    assert.equal(ui.panel().querySelector('li')?.textContent, 'storage.write: 7');
    await ui.render('refused');
    assert.equal(ui.panel().querySelector('[role=alert]')?.textContent, 'Counts unavailable');
    assert.equal(ui.panel().querySelector('li'), null);
    assert.ok(!ui.panel().textContent?.includes(emptyText));
    await ui.render('empty');
    assert.ok(ui.panel().textContent?.includes(emptyText));
    assert.equal(ui.panel().querySelector('[role=alert]'), null);
    assert.deepEqual(ui.reads, ['seed','refused','empty']);
  } finally { await ui.close(); }
});

test('late would-deny response cannot overwrite another project', async () => {
  let finish!: (counts: Counts) => void;
  const pending = new Promise<Counts>(resolve => {finish = resolve;});
  const ui = fixture(project => project === 'seed' ? pending : null);
  try {
    await ui.render('seed');
    assert.match(ui.panel().textContent!, /Loading/);
    await ui.render('empty');
    await act(async () => {finish(seeded);});
    assert.ok(ui.panel().textContent?.includes(emptyText));
    assert.equal(ui.panel().querySelector('li'), null);
  } finally { await ui.close(); }
});

for (const conflict of [true, false]) {
  test('refreshes counts after enforcement ' + (conflict ? 'conflict' : 'success'), async () => {
    let first = true;
    const ui = fixture(() => {
      if (!first) return 'refused';
      first = false;
      return seeded;
    }, conflict);
    try {
      await ui.render('seed');
      await ui.enforce();
      assert.deepEqual(ui.reads, ['seed','seed']);
      assert.equal(ui.panel().querySelector('li'), null);
      assert.equal(ui.panel().querySelector('[role=alert]')?.textContent,'Counts unavailable');
    } finally { await ui.close(); }
  });
}

test('a slow initial counter read cannot replace the post-change snapshot', async () => {
  let finish!: (counts: Counts) => void;
  const pending = new Promise<Counts>(resolve => {finish = resolve;});
  let first = true;
  const ui = fixture(() => {
    if (!first) return [];
    first = false;
    return pending;
  });
  try {
    await ui.render('seed');
    await ui.enforce();
    await act(async () => {finish(seeded);});
    assert.ok(ui.panel().textContent?.includes(emptyText));
    assert.match(ui.panel().textContent!, /test each.*flow/i);
    assert.equal(ui.panel().querySelector('li'), null);
  } finally { await ui.close(); }
});

test('failed mode refresh removes stale switches until a successful retry', async () => {
  const ui = fixture(() => [], false, true);
  try {
    await ui.render('seed');
    await ui.enforce();
    assert.match(ui.host.textContent ?? '', /Modes unavailable/);
    assert.equal(ui.host.querySelectorAll('[role=switch]').length, 0);
    const retry = Array.from(ui.host.querySelectorAll('button')).find(b => b.textContent === 'Retry enforcement settings');
    assert.ok(retry);
    await act(async () => {retry.click();});
    assert.equal(ui.host.querySelector<HTMLInputElement>('#security-mode-ai')?.checked, true);
    assert.ok(!ui.host.textContent?.includes('Modes unavailable'));
  } finally { await ui.close(); }
});
