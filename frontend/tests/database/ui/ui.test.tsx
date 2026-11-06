import assert from 'node:assert/strict';
import { test } from 'node:test';
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import DatabaseData from '../../../src/pages/projects/database/DatabaseData';
import { calls, collection, document as sampleDocument, state } from './mockService';

async function flush() {
  for (let i = 0; i < 5; i++) await act(async () => { await Promise.resolve(); });
}
async function mount() {
  calls.length = 0;
  state.deleted = false;
  state.failDelete = false;
  window.document.body.innerHTML = '';
  const container = window.document.createElement('div');
  window.document.body.append(container);
  const root = createRoot(container);
  await act(async () => {
    root.render(<MemoryRouter initialEntries={['/projects/disposable-project/database/data']}><Routes><Route path="/projects/:id/database/data" element={<DatabaseData />} /></Routes></MemoryRouter>);
  });
  await flush();
  return async () => { await act(async () => root.unmount()); };
}
function button(label: string): HTMLButtonElement {
  const result = [...window.document.querySelectorAll('button')].find(b => b.textContent === label);
  assert.ok(result, `button missing: ${label}`);
  return result;
}
async function click(label: string) {
  await act(async () => button(label).click());
  await flush();
}
async function type(value: string) {
  const input = window.document.querySelector<HTMLInputElement>('#delete-collection-confirmation')!;
  const setter = Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype, 'value')!.set!;
  await act(async () => {
    setter.call(input, value);
    input.dispatchEvent(new window.Event('input', { bubbles: true }));
  });
}

test('collection deletion requires exact typed name and refreshes every stale panel after success', async () => {
  state.documents = null;
  const unmount = await mount();
  try {
    await click('Delete collection');
    assert.match(window.document.querySelector('[role="dialog"]')!.textContent!, /all its documents, subcollections and document history/);
    assert.equal(button('Permanently delete collection').disabled, true);
    for (const wrong of ['DISPOSABLE_ITEMS', collection.name + ' ', 'disposable']) {
      await type(wrong);
      assert.equal(button('Permanently delete collection').disabled, true);
    }
    assert.equal(calls.filter(c => c[0] === 'deleteCollection').length, 0);
    await type(collection.name);
    assert.equal(button('Permanently delete collection').disabled, false);
    await click('Permanently delete collection');
    assert.deepEqual(calls.find(c => c[0] === 'deleteCollection'), ['deleteCollection', 'disposable-project', collection.path, collection.name]);
    assert.equal(window.document.querySelector('[role="dialog"]'), null);
    assert.match(window.document.body.textContent!, /No collections yet/);
    assert.doesNotMatch(window.document.body.textContent!, /disposable-document|Documents \(701\)/);
    assert.equal(calls.filter(c => c[0] === 'listCollections').length, 2);
  } finally { await unmount(); }
});

test('failed collection deletion keeps confirmation and selected data without showing success', async () => {
  state.documents = null;
  const unmount = await mount();
  try {
    state.failDelete = true;
    await click('Delete collection');
    await type(collection.name);
    await click('Permanently delete collection');
    assert.match(window.document.querySelector('[role="alert"]')!.textContent!, /Deletion could not commit/);
    assert.ok(window.document.querySelector('[role="dialog"]'));
    assert.match(window.document.body.textContent!, /disposable-document/);
    assert.equal(state.deleted, false);
    assert.equal(button('Permanently delete collection').disabled, false);
    await click('Cancel');
    assert.equal(window.document.querySelector('[role="dialog"]'), null);
  } finally { await unmount(); }
});

test('late document response cannot restore a deleted collection selection', async () => {
  let resolveDocuments!: (value: unknown) => void;
  state.documents = new Promise(resolve => { resolveDocuments = resolve; });
  const unmount = await mount();
  try {
    await click('Delete collection');
    await type(collection.name);
    await click('Permanently delete collection');
    await act(async () => { resolveDocuments({ documents: [sampleDocument], total: 701 }); });
    await flush();
    assert.match(window.document.body.textContent!, /No collections yet/);
    assert.doesNotMatch(window.document.body.textContent!, /disposable-document|Documents \(701\)/);
  } finally { state.documents = null; await unmount(); }
});
