import { readSync, writeSync } from 'node:fs';
import assert from 'node:assert/strict';
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { AxiosHeaders, AxiosError } from 'axios';
import api from '../../../../frontend/src/services/api';
import PaymentGateways from '../../../../frontend/src/pages/projects/payment/PaymentGateways';

function receive() {
  const octet = Buffer.alloc(1);
  const data: number[] = [];
  while (data.length < 8192 && readSync(0, octet, 0, 1, null) === 1) {
    if (octet[0] === 10) return JSON.parse(Buffer.from(data).toString());
    data.push(octet[0]);
  }
  throw Error('fixture frame invalid');
}
async function main() {
  const { project } = receive();
  const prefix = '/projects/' + project;
  api.defaults.adapter = async config => {
    const path = config.url;
    const method = config.method!.toUpperCase();
    let reply;
    if (path === prefix+'/payment/gateway' || path === prefix+'/payment/gateway/status') {
      writeSync(1, JSON.stringify({method,path,body:config.data ? JSON.parse(config.data) : null})+'\n');
      reply = receive();
    } else if (method === 'GET' && [prefix+'/stripe/gateway', prefix+'/security/policies', prefix+'/database/collections'].includes(path!)) {
      reply = {status:200, data:{success:true, data:path?.endsWith('/gateway') ? null : []}};
    } else throw Error('fixture route refused');
    const res = {config, status:reply.status, statusText:'', headers:new AxiosHeaders(), data:reply.data};
    if (res.status >= 400) throw new AxiosError('Request rejected', AxiosError.ERR_BAD_REQUEST, config, undefined, res);
    return res;
  };
  const el = document.createElement('div'); document.body.appendChild(el);
  const root = createRoot(el);
  const click = async (name: string) => {
    const btn = [...el.querySelectorAll('button')].find(b=>b.textContent===name);
    assert.ok(btn); await act(async () => btn.click());
  };
  const type = async (input: HTMLInputElement,value: string) => {
    await act(async () => {
      Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')!.set!.call(input, value);
      input.dispatchEvent(new Event('input',{bubbles:true}));
    });
  };
  try {
    await act(async()=>root.render(<MemoryRouter initialEntries={[prefix+'/gateway']}><Routes>
      <Route path="/projects/:id/gateway" element={<PaymentGateways/>}/></Routes></MemoryRouter>));
    const merchant = el.querySelector<HTMLInputElement>('input[placeholder="e.g. M0910291"]')!;
    const url = el.querySelector<HTMLInputElement>('input[placeholder="https://sandbox.waafipay.com/asm"]')!;
    const secret = el.querySelector<HTMLInputElement>('input[type=password]')!;
    assert.equal(merchant.value,'fixture-original'); assert.equal(secret.value,'');
    await type(merchant,'fixture-updated'); await type(url,'invalid-fixture-url');
    await type(secret,'fixture-only-replacement');
    await click('Update Configuration');
    assert.match(el.textContent!, /api_url must be https:/);
    assert.ok([...el.querySelectorAll('button')].some(b=>b.textContent==='Disable'));
    assert.equal(merchant.value,'fixture-updated'); assert.equal(secret.value,'fixture-only-replacement');
    assert.doesNotMatch(el.textContent!, /Configuration saved|fixture-only-replacement/);
    await type(url,'https://sandbox.waafipay.com/asm'); await click('Update Configuration');
    assert.match(el.textContent!,/Configuration saved/); assert.equal(secret.value,'');
    await click('Disable'); await click('Enable');
  } finally { await act(async()=>root.unmount()); }
  writeSync(1,'{"done":true}\n');
}
// The result frame is synchronous; jsdom/React timers do not own the fixture lifetime.
main().then(() => { window.close(); process.exit(0); }, () => { window.close(); process.exit(1); });
