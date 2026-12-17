import assert from 'node:assert/strict';
import { test } from 'node:test';
import { AxiosError, AxiosHeaders } from 'axios';
import { StrictMode, act } from 'react';
import { createRoot } from 'react-dom/client';
import { Link, MemoryRouter, Route, Routes } from 'react-router-dom';
import api, { ApiError } from '../../../src/services/api';
import PaymentGateways from '../../../src/pages/projects/payment/PaymentGateways';

const project = '/projects/fixture-project';
const path = project + '/payment/gateway';
const refusal = 'The supplied gateway settings were rejected.';

async function mount(loadStatus?: number, delayed?: Promise<void>, apiVersion?: unknown) {
  let stored = {
    id: 'gateway', project_id: 'fixture-project', merchant_uid: 'fixture-merchant', api_user_id: 'fixture-user', api_url: '',
    environment: 'sandbox', status: 'active', health_status: 'healthy',
    health_message: 'Connected successfully',
  };
  const writes: {method: string; path: string; body: Record<string, string>}[] = [];
  const unexpected: string[] = [];
  let rejectStatus: number | undefined;
  let loads = 0;
  const previous = api.defaults.adapter;
  api.defaults.adapter = async config => {
    const ok = (data: unknown) => ({config, status: 200, statusText: 'OK',
      headers: new AxiosHeaders(), data: {success: true, data}});
    if (config.method === 'get') {
      if (config.url === path && delayed && loads++ === 0) {
        await delayed;
        return ok({...stored, merchant_uid: 'stale'});
      }
      if (config.url === '/projects/next/payment/gateway') return ok({...stored});
      if (config.url === '/projects/next/stripe/gateway') return ok({});
      if (loadStatus && [path, project + '/stripe/gateway'].includes(config.url!)) {
        const message = config.url === path ? 'payment gateway not found for this project' : 'stripe gateway not configured for this project';
        const status = loadStatus === -404 ? 404 : loadStatus;
        throw new AxiosError('Rejected', AxiosError.ERR_BAD_REQUEST, config, undefined, {
          config, status, statusText: 'Rejected', headers: new AxiosHeaders(),
          data: {success: false, error: {message: loadStatus === 404 ? message : 'private diagnostic'}},
        });
      }
      if (config.url === path) return ok({...stored});
      if (config.url === project + '/stripe/gateway' && apiVersion !== undefined) {
        return ok({id: 'stripe', status: 'active', environment: 'sandbox', api_version: apiVersion,
          publishable_key: 'fixture', has_restricted_key: true, has_webhook_secret: true});
      }
      if (config.url === project + '/stripe/gateway') throw new ApiError('stripe gateway not configured for this project', undefined, 404);
      if (['/projects/next/security/policies', '/projects/next/database/collections', project + '/security/policies', project + '/database/collections'].includes(config.url!)) return ok([]);
      if (config.url === path + '/health') {
        stored = {...stored, health_status: 'unknown', health_message: 'Direct API credentials are unverified.'};
        return ok({...stored});
      }
    }
    if ((config.method === 'post' && config.url === path) ||
        (config.method === 'patch' && config.url === path + '/status')) {
      const body = JSON.parse(config.data);
      writes.push({method: config.method, path: config.url, body});
      if (rejectStatus) {
        const status = rejectStatus;
        rejectStatus = undefined;
        throw new AxiosError('Synthetic response rejected', AxiosError.ERR_BAD_REQUEST, config, undefined, {
          config, status, statusText: 'Rejected', headers: new AxiosHeaders(),
          data: {success:false, error:{code:'FIXTURE_REJECTED', message:status >= 500 ? 'fixture-internal-diagnostic' : refusal}},
        });
      }
      if (config.method === 'patch') {
        stored = {...stored, status: body.status};
        return ok(null);
      }
      stored = {...stored, merchant_uid:body.merchant_uid, health_status:'unknown', health_message:''};
      return ok({...stored});
    }
    unexpected.push(config.method + ' ' + config.url);
    throw Error('Unexpected fixture route');
  };
  const el = document.createElement('div');
  document.body.appendChild(el);
  const root = createRoot(el);
  const render = () => act(async () => root.render(<StrictMode><MemoryRouter initialEntries={['/projects/fixture-project/gateway']}>
    <Link to="/projects/next/gateway">Next project</Link><Routes><Route path="/projects/:id/gateway" element={<PaymentGateways/>}/></Routes>
  </MemoryRouter></StrictMode>));
  await render();
  const button = (name: string) => {
    const result = [...el.querySelectorAll('button')].find(b => b.textContent === name);
    assert.ok(result, name);
    return result;
  };
  return {el, button, writes, reject: (status = 422) => {rejectStatus = status;}, get stored() {return {...stored};},
    async click(name: string) {await act(async () => button(name).click());},
    async close() {
      await act(async () => root.unmount());
      el.remove();
      api.defaults.adapter = previous;
      assert.deepEqual(unexpected, []);
    },
  };
}

async function typeInto(input: HTMLInputElement, value: string) {
  await act(async () => {
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype,'value')!.set!.call(input,value);
    input.dispatchEvent(new Event('input',{bubbles:true}));
  });
}

test('rejected Direct settings retain the active configuration and editable draft until explicit retry', async () => {
  const f = await mount();
  try {
    const merchant = f.el.querySelector<HTMLInputElement>('input[placeholder="e.g. M0910291"]')!;
    const key = f.el.querySelector<HTMLInputElement>('input[type=password]')!;
    assert.equal(key.value,'');
    const old = f.stored;
    await typeInto(merchant, 'fixture-merchant-updated');
    await typeInto(key, 'synthetic-form-input');
    f.reject();
    await f.click('Update Configuration');
    assert.equal(f.writes.length,1);
    assert.deepEqual(f.stored,old);
    assert.equal(merchant.value,'fixture-merchant-updated');
    assert.equal(key.value,'synthetic-form-input');
    assert.ok(f.button('Disable'));
    assert.doesNotMatch(f.el.textContent!,/Configuration saved/);
    assert.ok(f.el.textContent!.includes(refusal),'Core rejection reason should be visible');
    await f.click('Update Configuration');
    assert.equal(f.writes.length,2);
    assert.deepEqual(f.writes[0], f.writes[1]);
    assert.equal(f.writes[1].path,path);
    assert.equal(f.writes[1].body.environment,'sandbox');
    assert.equal(f.stored.merchant_uid,'fixture-merchant-updated');
    assert.equal(key.value,'');
    assert.doesNotMatch(f.el.textContent!, new RegExp(refusal));
    assert.match(f.el.textContent!, /Configuration saved/);
  } finally {await f.close();}
});

test('rejected disable preserves active mode and accepted changes use the status route', async () => {
  const f = await mount();
  try {
    f.reject();
    await f.click('Disable');
    assert.equal(f.stored.status,'active');
    assert.ok(f.button('Disable'));
    assert.ok(f.el.textContent!.includes(refusal),'Core rejection reason should be visible');
    await f.click('Disable');
    assert.equal(f.stored.status,'inactive');
    assert.ok(f.button('Enable'));
    await f.click('Enable');
    assert.deepEqual(f.writes.map(w => [w.method,w.path,w.body.status]), [
      ['patch',path+'/status','inactive'],['patch',path+'/status','inactive'],['patch',path+'/status','active'],
    ]);
    assert.equal(f.stored.status,'active');
    assert.doesNotMatch(f.el.textContent!,new RegExp(refusal));
  } finally {await f.close();}
});

test('legacy health and Direct-only reachability remain unverified in the form', async () => {
  const f = await mount();
  try {
    assert.match(f.el.textContent!,/Not checked/);
    await f.click('Check Health');
    assert.match(f.el.textContent!,/Reachable · credentials not verified/);
    assert.equal(f.el.querySelector('[role=status]')?.textContent,'Direct API credentials are unverified.');
    assert.doesNotMatch(f.el.textContent!,/✓ Credentials verified/);
    assert.equal(f.writes.length,0);
  } finally {await f.close();}
});


test('server diagnostics and Axios request credentials stay out of the form message', async () => {
  const f = await mount();
  try {
    const key = f.el.querySelector<HTMLInputElement>('input[type=password]')!;
    await typeInto(key, 'synthetic-request-secret');
    const old = f.stored;
    f.reject(500);
    await f.click('Update Configuration');
    assert.match(f.el.textContent!, /Failed to save gateway/);
    assert.doesNotMatch(f.el.textContent!, /fixture-internal-diagnostic|synthetic-request-secret/);
    assert.deepEqual(f.stored, old);
    assert.equal(f.writes.length, 1);
    assert.equal(key.value, 'synthetic-request-secret');
  } finally {await f.close();}
});

for (const status of [403, 404, -404, 500]) {
  test('gateway lookup ' + status + ' gates both forms', async () => {
    const fixture = await mount(status);
    try {
      for (const tab of ['WaafiPay', 'Stripe']) {
        await fixture.click(tab);
        assert.equal(Boolean(fixture.el.querySelector('input')), status === 404);
        assert.equal(fixture.el.textContent?.includes('could not be loaded'), status !== 404);
        assert.ok(!fixture.el.textContent?.includes('private diagnostic'));
      }
      assert.deepEqual(fixture.writes, []);
    } finally { await fixture.close(); }
  });
}

test('stale StrictMode response and unrelated project data do not populate a form', async () => {
  let release!: () => void;
  const delayed = new Promise<void>(resolve => { release = resolve; });
  const fixture = await mount(undefined, delayed);
  try {
    const values = () => [...fixture.el.querySelectorAll('input')].map(input => input.value);
    assert.ok(values().includes('fixture-merchant'));
    await act(async () => { release(); await delayed; });
    assert.ok(values().includes('fixture-merchant'));
    assert.ok(!values().includes('stale'));
    await act(async () => fixture.el.querySelector('a')!.click());
    for (const tab of ['WaafiPay', 'Stripe']) {
      await fixture.click(tab);
      assert.equal(values().length, 0);
      assert.ok(fixture.el.textContent?.includes('could not be loaded'));
    }
  } finally { await fixture.close(); }
});

test('Stripe validates the displayed API version before enabling the form', async () => {
  for (const version of ['fixture-version', {}]) {
    const fixture = await mount(undefined, undefined, version);
    try {
      await fixture.click('Stripe');
      assert.equal(Boolean(fixture.el.querySelector('input')), typeof version === 'string');
      assert.equal(fixture.el.textContent?.includes('fixture-version'), typeof version === 'string');
    } finally { await fixture.close(); }
  }
});
