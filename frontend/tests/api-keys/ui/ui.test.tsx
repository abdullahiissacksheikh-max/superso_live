// API key one-time reveal + rotate copy flow, rendered with real React in
// jsdom. Run by run_ui_tests.mjs.
//
// No real secret is used: the fixtures below are obvious fakes, and no test
// prints a key value.
import assert from 'node:assert/strict';
import { test } from 'node:test';
import { act } from 'react';
import { MemoryRouter, Routes, Route, Outlet } from 'react-router-dom';
import ProjectApiKeys from '../../../src/pages/projects/ProjectApiKeys';
import { apiKeyService } from '../../../src/services/api-key.service';
import { createRoot } from 'react-dom/client';
import ApiKeyRevealModal from '../../../src/components/api-keys/ApiKeyRevealModal';
import ApiKeyCard from '../../../src/components/api-keys/ApiKeyCard';
import RotateApiKeyModal from '../../../src/components/api-keys/RotateApiKeyModal';
import CreateApiKeyModal from '../../../src/components/api-keys/CreateApiKeyModal';
import EditApiKeyModal from '../../../src/components/api-keys/EditApiKeyModal';
import { maskedKey, keyEnvironment } from '../../../src/types/api-key.types';
import type { APIKey } from '../../../src/types/api-key.types';

const FAKE_SECRET = 'sp_test_FAKE-not-a-real-key-0000000000000000';
const FAKE_ROTATED = 'sp_test_FAKE-rotated-key-1111111111111111';

const apiKey: APIKey = {
  id: 'k1', project_id: 'p1', name: 'mob_app', description: '',
  created_by: 'a1', created_by_name: 'Owner', key_prefix: 'sp_test_',
  permissions: ['read'], allowed_domains: [], allowed_ips: [],
  last_used_at: null, expires_at: null, is_active: true, is_expired: false,
  status: 'active', created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-01T00:00:00Z',
};

for (const outcome of ['success', 'clipboard-denied', 'legacy', 'unavailable', 'prefix-only', 'masked'] as const) {
  test(`card Copy API Key: ${outcome}, fresh owner request and no plaintext persistence`, async () => {
    const fullSecret = 'sp_test_' + 'FAKE_not_a_real_key'.padEnd(48, '0');
    const writes = stubClipboard(async () => { if (outcome === 'clipboard-denied') throw new Error('denied'); });
    (document as unknown as { execCommand: () => boolean }).execCommand = () => false;
    let rotations = 0;
    let requests = 0;
    const original = apiKeyService.copySecret;
    const beforeStorage = JSON.stringify([window.localStorage, window.sessionStorage]);
    const legacyMessage = 'This API key was created before secure secret storage. Rotate it once to enable repeatable copying.';
    apiKeyService.copySecret = async (projectId, keyId) => {
      assert.equal(projectId, apiKey.project_id);
      assert.equal(keyId, apiKey.id);
      requests++;
      if (outcome === 'legacy') throw new Error(legacyMessage);
      if (outcome === 'unavailable') throw new Error('API key secret storage is unavailable');
      return outcome === 'prefix-only' ? apiKey.key_prefix : outcome === 'masked' ? apiKey.key_prefix + '****************************' : fullSecret;
    };
    try {
      const { el, unmount } = await mount(<ApiKeyCard apiKey={apiKey} onEdit={() => {}} onRotate={() => { rotations++; }} onSetStatus={() => {}} onDelete={() => {}} />);
      assert.equal(requests, 0, 'mount never fetches the secret');
      const clickCopy = async () => {
        await act(async () => { (el.querySelector('[aria-label="API key options"]') as HTMLButtonElement).click(); });
        assert.ok(!text(el).includes('Copy prefix'));
        await act(async () => { button(el, /^Copy API Key$/).click(); });
        await flush();
      };
      await clickCopy();
      assert.equal(requests, 1);
      if (outcome === 'success') {
        assert.ok(writes.length === 1 && writes[0] === fullSecret, 'copies complete secret');
        assert.match(text(el.querySelector('[role="status"]')!), /API key copied to the clipboard/);
        await act(async () => { button(el, /^Dismiss$/).click(); });
        await clickCopy();
        assert.equal(requests, 2, 'repeat copy makes a fresh authenticated request');
        assert.ok(writes.length === 2 && writes[1] === fullSecret, 'repeat copies same original');
      } else {
        const toast = el.querySelector('[role="alert"]');
        assert.ok(toast);
        assert.equal(el.querySelector('[role="status"]'), null, 'failed copy must not report success');
        if (outcome === 'clipboard-denied') {
          assert.match(text(toast), /blocked by your browser/);
          assert.equal(writes.length, 1);
        } else {
          assert.equal(writes.length, 0, 'retrieval failure or incomplete key must not touch clipboard');
          if (outcome === 'legacy') assert.ok(text(toast).includes(legacyMessage));
          if (outcome === 'unavailable') assert.match(text(toast), /unavailable/);
        }
      }
      assert.equal(rotations, 0, 'copy never rotates');
      assert.equal(JSON.stringify([window.localStorage, window.sessionStorage]), beforeStorage);
      assert.ok(!el.innerHTML.includes(fullSecret), 'secret never rendered into ordinary card');
      await unmount();
    } finally { apiKeyService.copySecret = original; }
  });
}

async function flush() { for (let i = 0; i < 5; i++) await act(async () => { await Promise.resolve(); }); }

async function mount(ui: React.ReactElement) {
  const el = document.createElement('div');
  document.body.innerHTML = '';
  document.body.appendChild(el);
  const root = createRoot(el);
  await act(async () => { root.render(ui); });
  return { el, unmount: () => act(() => root.unmount()) };
}

const text = (el: Element) => el.textContent ?? '';
function button(el: Element, re: RegExp): HTMLButtonElement {
  const b = [...el.querySelectorAll('button')].find((x) => re.test(x.textContent ?? ''));
  assert.ok(b, `button ${re} not found`);
  return b as HTMLButtonElement;
}
/** Installs a clipboard stub; returns what was written. */
function stubClipboard(impl: (t: string) => Promise<void>) {
  const writes: string[] = [];
  Object.defineProperty(globalThis.navigator, 'clipboard', {
    configurable: true,
    value: { writeText: (t: string) => { writes.push(t); return impl(t); } },
  });
  return writes;
}
function removeClipboard() {
  Object.defineProperty(globalThis.navigator, 'clipboard', { configurable: true, value: undefined });
}

test('create offers only Read, Write and Delete; no server-only admin option', async () => {
  const requests: string[][] = [];
  const { el, unmount } = await mount(
    <CreateApiKeyModal isOpen isSubmitting={false} onClose={() => {}} onCreate={async payload => { requests.push(payload.permissions); }} />,
  );
  const labels = [...el.querySelectorAll('button')].map(b => (b.textContent ?? '').trim().toLowerCase());
  for (const p of ['read', 'write', 'delete']) assert.ok(labels.includes(p), `${p} offered`);
  assert.ok(!/users:admin/i.test(text(el)), 'users:admin is not offered or described');
  const name = el.querySelector('input[placeholder="e.g. Mobile App Key"]') as HTMLInputElement;
  await act(async () => {
    Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype, 'value')!.set!.call(name, 'Web key');
    name.dispatchEvent(new window.Event('input', { bubbles: true }));
    button(el, /^delete$/i).click();
  });
  await act(async () => { el.querySelector('form')!.dispatchEvent(new window.Event('submit', { bubbles: true, cancelable: true })); });
  await flush();
  assert.equal(requests.length, 1);
  assert.ok(requests[0].includes('delete') && !requests[0].includes('users:admin'));
  await unmount();
});

test('edit offers only Read, Write and Delete and keeps an existing users:admin grant', async () => {
  const sent: string[][] = [];
  const privileged: APIKey = { ...apiKey, permissions: ['delete', 'users:admin'] };
  const { el, unmount } = await mount(
    <EditApiKeyModal apiKey={privileged} isOpen isSubmitting={false} onClose={() => {}} onUpdate={async (_id, payload) => { sent.push(payload.permissions ?? []); }} />,
  );
  assert.ok(![...el.querySelectorAll('button')].some(b => /users:admin/i.test(b.textContent ?? '')), 'no users:admin toggle');
  assert.match(text(el), /server-only user administration access \(\/v1\/users only\)\. It is never converted and stays as is/);
  await act(async () => { el.querySelector('form')!.dispatchEvent(new window.Event('submit', { bubbles: true, cancelable: true })); });
  await flush();
  assert.deepEqual(sent, [['delete', 'users:admin']], 'privileged grant is not silently revoked');
  await unmount();

  const plain = await mount(
    <EditApiKeyModal apiKey={apiKey} isOpen isSubmitting={false} onClose={() => {}} onUpdate={async () => {}} />,
  );
  assert.ok(!/users:admin|server-only user administration/i.test(text(plain.el)), 'ordinary key shows no admin text');
  await plain.unmount();
});

test('create: the full secret is shown once and Copy API Key writes exactly it', async () => {
  const writes = stubClipboard(async () => {});
  (document as unknown as { execCommand: () => boolean }).execCommand = () => false;
  let done = 0;
  const { el, unmount } = await mount(
    <ApiKeyRevealModal isOpen plainKey={FAKE_SECRET} origin="created" onDone={() => { done++; }} />,
  );
  // The whole secret is present and selectable (not masked, not truncated).
  const field = el.querySelector('input[aria-label="New API key"]') as HTMLInputElement;
  assert.equal(field.value, FAKE_SECRET);
  assert.equal(field.readOnly, true);

  await act(async () => { button(el, /Copy API Key/).click(); });
  await flush();
  assert.deepEqual(writes, [FAKE_SECRET], 'clipboard received the exact secret, once');
  assert.ok(text(el).includes('API key copied to the clipboard'), 'success is reported');
  assert.ok(el.querySelector('[role="status"]'), 'result is announced');

  await act(async () => { button(el, /Done/).click(); });
  assert.equal(done, 1);
  await unmount();
});

test('copy failure is surfaced, never reported as success', async () => {
  const writes = stubClipboard(async () => { throw new Error('NotAllowedError'); });
  (document as unknown as { execCommand: () => boolean }).execCommand = () => false;
  const { el, unmount } = await mount(<ApiKeyRevealModal isOpen plainKey={FAKE_SECRET} onDone={() => {}} />);
  await act(async () => { button(el, /Copy API Key/).click(); });
  await flush();
  assert.equal(writes.length, 1, 'a write was attempted');
  const t = text(el);
  assert.ok(/blocked by your browser/.test(t), `expected a failure message, got: ${t}`);
  assert.ok(!t.includes('copied to the clipboard'), 'must not claim success');
  assert.ok(!/Copied!/.test(t));
  // The secret is still on screen so it can be copied by hand.
  assert.equal((el.querySelector('input[aria-label="New API key"]') as HTMLInputElement).value, FAKE_SECRET);
  await unmount();
});

test('no clipboard API (non-secure origin): no crash, manual-copy guidance shown', async () => {
  removeClipboard();
  (document as unknown as { execCommand: () => boolean }).execCommand = () => false;
  const { el, unmount } = await mount(<ApiKeyRevealModal isOpen plainKey={FAKE_SECRET} onDone={() => {}} />);
  await act(async () => { button(el, /Copy API Key/).click(); });
  await flush();
  assert.ok(/blocked clipboard access/.test(text(el)));
  await unmount();
});

test('legacy fallback counts as success when execCommand copies', async () => {
  removeClipboard();
  let execCalls = 0;
  (document as unknown as { execCommand: () => boolean }).execCommand = () => { execCalls++; return true; };
  const { el, unmount } = await mount(<ApiKeyRevealModal isOpen plainKey={FAKE_SECRET} onDone={() => {}} />);
  await act(async () => { button(el, /Copy API Key/).click(); });
  await flush();
  assert.equal(execCalls, 1);
  assert.ok(text(el).includes('API key copied to the clipboard'));
  await unmount();
});

test('rotate: confirming reveals the NEW secret once, with Copy API Key', async () => {
  const writes = stubClipboard(async () => {});
  (document as unknown as { execCommand: () => boolean }).execCommand = () => false;
  let closed = 0;
  const { el, unmount } = await mount(
    <RotateApiKeyModal
      apiKey={apiKey}
      isOpen
      isSubmitting={false}
      onClose={() => { closed++; }}
      onRotate={async () => FAKE_ROTATED}
    />,
  );
  assert.ok(text(el).includes('will immediately invalidate the current key'));
  await act(async () => { button(el, /^Rotate Key$/).click(); });
  await flush();

  const field = el.querySelector('input[aria-label="New API key"]') as HTMLInputElement;
  assert.equal(field.value, FAKE_ROTATED, 'the newly issued secret is revealed');
  assert.ok(text(el).includes('This is the new key'));
  await act(async () => { button(el, /Copy API Key/).click(); });
  await flush();
  assert.deepEqual(writes, [FAKE_ROTATED]);

  // Dismissing closes the dialog; the secret is gone from the DOM.
  await act(async () => { button(el, /Done/).click(); });
  await flush();
  assert.equal(closed, 1);
  assert.ok(!document.documentElement.innerHTML.includes(FAKE_ROTATED));
  await unmount();
});

test('rotate failure shows the error and never reveals a secret', async () => {
  stubClipboard(async () => {});
  const { el, unmount } = await mount(
    <RotateApiKeyModal
      apiKey={apiKey}
      isOpen
      isSubmitting={false}
      onClose={() => {}}
      onRotate={async () => { throw new Error('A request is already in progress'); }}
    />,
  );
  await act(async () => { button(el, /^Rotate Key$/).click(); });
  await flush();
  assert.ok(text(el).includes('A request is already in progress'));
  assert.equal(el.querySelector('input[aria-label="New API key"]'), null);
  await unmount();
});

test('a revealed secret survives the parent clearing its rotate target', async () => {
  stubClipboard(async () => {});
  const el = document.createElement('div');
  document.body.innerHTML = '';
  document.body.appendChild(el);
  const root = createRoot(el);
  const render = (open: boolean, key: APIKey | null) => act(async () => {
    root.render(
      <RotateApiKeyModal apiKey={key} isOpen={open} isSubmitting={false} onClose={() => {}} onRotate={async () => FAKE_ROTATED} />,
    );
  });
  await render(true, apiKey);
  await act(async () => { button(el, /^Rotate Key$/).click(); });
  await flush();
  // Parent closes / clears the target while the secret is still on screen.
  await render(false, null);
  await flush();
  assert.equal((el.querySelector('input[aria-label="New API key"]') as HTMLInputElement)?.value, FAKE_ROTATED);
  await act(() => root.unmount());
});

for (const outcome of ['success', 'failure'] as const) {
  test(`create page: submit reveals once and clipboard ${outcome} reflects actual result`, async () => {
    const writes = stubClipboard(async () => {
      if (outcome === 'failure') throw new Error('NotAllowedError');
    });
    (document as unknown as { execCommand: () => boolean }).execCommand = () => false;
    const originalList = apiKeyService.list;
    const originalCreate = apiKeyService.create;
    apiKeyService.list = async () => [];
    let creates = 0;
    apiKeyService.create = async () => {
      creates++;
      return { api_key: apiKey, plain_key: FAKE_SECRET };
    };
    try {
      const { el, unmount } = await mount(
        <MemoryRouter><Routes><Route element={<Outlet context={{ project: { id: 'p1' } }} />}>
          <Route index element={<ProjectApiKeys />} />
        </Route></Routes></MemoryRouter>,
      );
      await flush();
      await act(async () => { button(el, /New Key/).click(); });
      const name = el.querySelector('input[placeholder="e.g. Mobile App Key"]') as HTMLInputElement;
      await act(async () => {
        Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype, 'value')!.set!.call(name, 'Disposable key');
        name.dispatchEvent(new window.Event('input', { bubbles: true }));
      });
      await act(async () => { el.querySelector('form')!.dispatchEvent(new window.Event('submit', { bubbles: true, cancelable: true })); });
      await flush();
      assert.equal(creates, 1);
      assert.ok((el.querySelector('input[aria-label="New API key"]') as HTMLInputElement)?.value === FAKE_SECRET);
      assert.equal(writes.length, 0, 'no copy occurs until the user clicks');
      await act(async () => { button(el, /Copy API Key/).click(); });
      await flush();
      assert.ok(writes.length === 1 && writes[0] === FAKE_SECRET, 'exact full secret passed to clipboard');
      assert.equal(text(el).includes('API key copied to the clipboard'), outcome === 'success');
      if (outcome === 'failure') assert.ok(text(el).includes('blocked by your browser'));
      await act(async () => { button(el, /Done/).click(); });
      assert.equal(el.querySelector('input[aria-label="New API key"]'), null);
      assert.ok(!el.innerHTML.includes(FAKE_SECRET), 'ordinary key card contains no full secret');
      assert.ok(!JSON.stringify(window.localStorage).includes(FAKE_SECRET));
      assert.ok(!JSON.stringify(window.sessionStorage).includes(FAKE_SECRET));
      await unmount();
    } finally {
      apiKeyService.list = originalList;
      apiKeyService.create = originalCreate;
    }
  });
}

test('rotate: clipboard failure keeps newly issued secret available with truthful feedback', async () => {
  stubClipboard(async () => { throw new Error('NotAllowedError'); });
  (document as unknown as { execCommand: () => boolean }).execCommand = () => false;
  const { el, unmount } = await mount(<RotateApiKeyModal apiKey={apiKey} isOpen isSubmitting={false} onClose={() => {}} onRotate={async () => FAKE_ROTATED} />);
  await act(async () => { button(el, /^Rotate Key$/).click(); });
  await act(async () => { button(el, /Copy API Key/).click(); });
  await flush();
  assert.ok(text(el).includes('blocked by your browser'));
  assert.ok(!text(el).includes('API key copied to the clipboard'));
  assert.ok((el.querySelector('input[aria-label="New API key"]') as HTMLInputElement).value === FAKE_ROTATED);
  await unmount();
});

test('new secret reveal resets prior clipboard success and failure', async () => {
  const el = document.createElement('div');
  document.body.innerHTML = '';
  document.body.appendChild(el);
  const root = createRoot(el);
  const render = (isOpen: boolean, plainKey: string) => act(async () => {
    root.render(<ApiKeyRevealModal isOpen={isOpen} plainKey={plainKey} onDone={() => {}} />);
  });
  stubClipboard(async () => {});
  await render(true, FAKE_SECRET);
  await act(async () => { button(el, /Copy API Key/).click(); });
  assert.ok(text(el).includes('API key copied to the clipboard'));
  await render(false, '');
  await render(true, FAKE_ROTATED);
  assert.ok(!text(el).includes('API key copied to the clipboard'));
  stubClipboard(async () => { throw new Error('NotAllowedError'); });
  (document as unknown as { execCommand: () => boolean }).execCommand = () => false;
  await act(async () => { button(el, /Copy API Key/).click(); });
  assert.ok(text(el).includes('blocked by your browser'));
  await render(true, FAKE_SECRET);
  assert.ok(!text(el).includes('blocked by your browser'));
  await act(() => root.unmount());
});

for (const [prefix, environment, label] of [
  ['sp_test_', 'development', 'Development'],
  ['sp_live_', 'production', 'Production'],
] as const) {
  test(`masked card preserves ${environment} prefix and metadata without fetching a secret`, async () => {
    const original = apiKeyService.copySecret;
    let requests = 0;
    apiKeyService.copySecret = async () => { requests++; throw new Error('unexpected secret request'); };
    try {
      assert.equal(keyEnvironment(prefix), environment);
      assert.equal(maskedKey(prefix), prefix + '•'.repeat(12));
      const { el, unmount } = await mount(<ApiKeyCard apiKey={{ ...apiKey, key_prefix: prefix }} onEdit={() => {}} onRotate={() => {}} onSetStatus={() => {}} onDelete={() => {}} />);
      assert.equal(el.querySelector('.ss-mono')?.textContent, prefix + '•'.repeat(12));
      for (const expected of [label, 'Active', 'mob_app', 'read', 'Created by', 'Last used', 'Expires']) {
        assert.ok(text(el).includes(expected));
      }
      assert.equal(requests, 0);
      await unmount();
    } finally { apiKeyService.copySecret = original; }
  });
}
test('mask helper never echoes unexpected credential input', () => {
  for (const input of ['', 'unknown', 'sp_test_FAKE_NEVER_A_CREDENTIAL', 'sp_live_FAKE_NEVER_A_CREDENTIAL']) {
    assert.equal(maskedKey(input), '•'.repeat(12));
  }
});
