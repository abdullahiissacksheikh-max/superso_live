import assert from 'node:assert/strict';
import { test } from 'node:test';
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { MemoryRouter, Routes, Route } from 'react-router-dom';
import AuthTemplates from '../../../src/pages/projects/auth/AuthTemplates';
import { authTemplateService, authIntegrationService, authUsageService, authIdentityFieldService, authUserService } from '../../../src/services/auth-module.service';
import type { AuthTemplate, UpsertTemplatePayload } from '../../../src/types/auth-module.types';
import type { AuthProvider, AuthIntegration, UpsertEmailProviderPayload } from '../../../src/types/auth-module.types';
import { authProviderService } from '../../../src/services/auth-module.service';
import AuthProviders from '../../../src/pages/projects/auth/AuthProviders';
import AuthUsage from '../../../src/pages/projects/auth/AuthUsage';
import PhoneProviderModal from '../../../src/components/auth/PhoneProviderModal';
import IdentityFieldsPanel from '../../../src/components/auth/IdentityFieldsPanel';
import UserMetadataPanel from '../../../src/components/auth/UserMetadataPanel';
import type { AuthUser, IdentityField } from '../../../src/types/auth-module.types';
import { providerReadiness, wouldDisableLastMethod } from '../../../src/pages/projects/auth/providerReadiness';

const cases = [
  ['forgot_password_sms', 'Forgot Password SMS', 'Superso: Use code {{otp}} to reset your password. This code expires in {{expiry}}. Do not share it.'],
  ['phone_change_sms', 'Phone Change SMS', 'Superso: Use code {{otp}} to confirm your phone number change. Expires in {{expiry}}. If you did not request this, secure your account.'],
  ['welcome_sms', 'Welcome SMS', "Welcome to Superso, {{name}}! Your account is ready. We're glad to have you with us."],
  ['login_alert_sms', 'Login Alert SMS', "Superso security alert: A new sign-in was detected on your account. If this wasn't you, secure your account immediately."],
] as const;

for (const [type, label, body] of cases) {
  test(`${type}: edit, safe preview, save disabled content, reload saved customization`, async () => {
    const originals = [authTemplateService.list, authTemplateService.upsert, authIntegrationService.list] as const;
    let stored = { id: 'default', project_id: 'p1', type, label, channel: 'sms', subject: null, body,
      is_custom: false, enabled: false, integration_id: null, created_at: '', updated_at: '' } as AuthTemplate;
    let saves = 0;
    authTemplateService.list = async () => [{ ...stored }];
    authIntegrationService.list = async () => [];
    authTemplateService.upsert = async (project, templateType, payload: UpsertTemplatePayload) => {
      assert.equal(project, 'p1'); assert.equal(templateType, type);
      assert.equal(payload.enabled, false, 'editing does not silently enable SMS');
      assert.equal(payload.integration_id, null);
      stored = { ...stored, body: payload.body, enabled: payload.enabled, is_custom: true };
      saves++; return stored;
    };
    const el = document.createElement('div'); document.body.append(el);
    const root = createRoot(el);
    const click = async (label: string) => {
      const btn = [...document.querySelectorAll('button')].find(b => b.textContent === label);
      assert.ok(btn, `button ${label} exists`);
      await act(async () => { btn.click(); });
    };
    try {
      await act(async () => { root.render(<MemoryRouter initialEntries={['/p1']}><Routes><Route path="/:id" element={<AuthTemplates />} /></Routes></MemoryRouter>); });
      assert.ok(el.textContent?.includes('Disabled'));
      await click('Edit');
      const textarea = document.querySelector('textarea')!;
      assert.equal(textarea.value, body);
      // Preview uses React text content, not HTML execution.
      const customized = body + ' <img src=x onerror=alert(1)>';
      await act(async () => {
        Object.getOwnPropertyDescriptor(window.HTMLTextAreaElement.prototype, 'value')!.set!.call(textarea, customized);
        textarea.dispatchEvent(new window.Event('input', { bubbles: true }));
      });
      const preview = [...document.querySelectorAll('button')].find(b => /preview/i.test(b.textContent ?? ''))!;
      assert.ok(preview); await act(async () => { preview.click(); });
      assert.equal(document.querySelector('img'), null, 'preview must escape authored HTML');
      const rendered = customized.replace('{{otp}}', '482913').replace('{{expiry}}', '10 minutes').replace('{{name}}', 'Jane Doe');
      assert.ok(document.body.textContent?.includes(rendered), 'preview substitutes supported variables');
      await click('Save Changes');
      assert.equal(saves, 1);
      assert.ok(el.textContent?.includes('Custom')); assert.ok(el.textContent?.includes('Disabled'));
      await click('Edit');
      assert.equal(document.querySelector('textarea')?.value, customized, 'saved customization is reloaded');
    } finally {
      await act(async () => { root.unmount(); }); el.remove();
      [authTemplateService.list, authTemplateService.upsert, authIntegrationService.list] = originals;
    }
  });
}

const emailProvider: AuthProvider = {
  id: '11111111-1111-4111-8111-111111111111', project_id: 'p1', provider: 'email',
  is_enabled: true, config: { allow_login: true }, integration_id: null,
  state: 'active', created_at: '', updated_at: '',
};

test('provider readiness reflects actual route and transport capability', () => {
  assert.equal(providerReadiness('email', emailProvider, []).label, 'Needs email integration');
  const hormuud: AuthIntegration = {
    id: '22222222-2222-4222-8222-222222222222', project_id: 'p1', type: 'sms',
    provider: 'hormuud', config: {}, enabled: true, status: 'active', created_at: '', updated_at: '2026-12-07T10:00:00Z',
  };
  const at: AuthIntegration = { ...hormuud, id: '33333333-3333-4333-8333-333333333333', provider: 'africastalking', updated_at: '2026-12-07T11:00:00Z' };
  const phone = { ...emailProvider, provider: 'phone' as const, integration_id: hormuud.id };
  const otp = (patch: Partial<AuthTemplate>): AuthTemplate => ({ id: 't1', project_id: 'p1', type: 'otp_sms', label: 'OTP SMS', channel: 'sms',
    subject: null, body: 'Code {{otp}}', is_custom: true, enabled: true, integration_id: null, created_at: '', updated_at: '', ...patch });
  // The OTP SMS template decides the route, not the phone provider's own field.
  const pinnedHormuud = providerReadiness('phone', phone, [hormuud, at], otp({ integration_id: hormuud.id }));
  assert.equal(pinnedHormuud.label, 'Enabled');
  assert.match(pinnedHormuud.detail, /Hormuud SMS\. Prepaid credit/);
  const pinnedAT = providerReadiness('phone', phone, [hormuud, at], otp({ integration_id: at.id }));
  assert.match(pinnedAT.detail, /Africa's Talking\./);
  // Provider default = most recently updated enabled SMS integration (server rule).
  assert.match(providerReadiness('phone', phone, [hormuud, at], otp({})).detail, /Africa's Talking \(provider default\)/);
  assert.equal(providerReadiness('phone', phone, [hormuud, { ...at, enabled: false }], otp({ integration_id: at.id })).label, 'SMS integration unavailable');
  assert.equal(providerReadiness('phone', phone, [hormuud], otp({ integration_id: at.id })).label, 'SMS integration unavailable');
  assert.equal(providerReadiness('phone', phone, [hormuud], otp({ enabled: false })).label, 'OTP template disabled');
  assert.equal(providerReadiness('phone', phone, [hormuud], null).label, 'OTP template disabled');
  assert.equal(providerReadiness('phone', phone, [], otp({})).label, 'Needs SMS integration');
  const google = { ...emailProvider, provider: 'google' as const, config: {} };
  assert.equal(providerReadiness('google', google, []).label, 'Needs integration');
  const googleIntegration = { ...hormuud, id: 'g1', provider: 'google' as const, enabled: true };
  assert.equal(providerReadiness('google', google, [googleIntegration]).label, 'Needs return URL');
  assert.equal(providerReadiness('google', { ...google, config: { redirect_urls: ['com.example.app://cb'] } }, [googleIntegration]).label, 'Configured');
  for (const r of [pinnedHormuud, pinnedAT]) assert.doesNotMatch(r.label + r.detail, /unverified|untested|delivered/i);
  assert.equal(wouldDisableLastMethod('email', false, [emailProvider]), true);
  assert.equal(wouldDisableLastMethod('email', true, [emailProvider], false), true);
  assert.equal(wouldDisableLastMethod('email', false, [emailProvider, { ...emailProvider, provider: 'phone' }]), false);
});

test('OTP SMS template offers every enabled SMS integration and saves Hormuud', async () => {
  const originals = [authTemplateService.list, authTemplateService.upsert, authIntegrationService.list] as const;
  const hormuud: AuthIntegration = { id: 'h1', project_id: 'p1', type: 'sms', provider: 'hormuud', config: { sender_id: 'SUPERSO' },
    enabled: true, status: 'active', created_at: '', updated_at: '' };
  const at: AuthIntegration = { ...hormuud, id: 'a1', provider: 'africastalking', config: { username: 'superso' } };
  const offAT: AuthIntegration = { ...at, id: 'a2', enabled: false };
  const resend: AuthIntegration = { ...hormuud, id: 'r1', type: 'email', provider: 'resend', config: { from_email: 'no-reply@example.com' } };
  let stored = { id: 't1', project_id: 'p1', type: 'otp_sms', label: 'OTP SMS', channel: 'sms', subject: null, body: 'Code {{otp}} {{expiry}}',
    is_custom: true, enabled: true, integration_id: 'a1', created_at: '', updated_at: '' } as AuthTemplate;
  const payloads: UpsertTemplatePayload[] = [];
  authTemplateService.list = async () => [{ ...stored }];
  authIntegrationService.list = async () => [hormuud, at, offAT, resend];
  authTemplateService.upsert = async (_p, _t, payload) => { payloads.push(payload); stored = { ...stored, integration_id: payload.integration_id ?? null }; return stored; };
  const el = document.createElement('div'); document.body.append(el);
  const root = createRoot(el);
  const render = async () => { await act(async () => { root.render(<MemoryRouter initialEntries={['/p1']}><Routes><Route path="/:id" element={<AuthTemplates />} /></Routes></MemoryRouter>); }); };
  const click = async (label: string) => {
    const btn = [...document.querySelectorAll('button')].find(b => b.textContent === label);
    assert.ok(btn, `button ${label} exists`); await act(async () => { btn.click(); });
  };
  try {
    await render();
    await click('Edit');
    assert.ok(document.body.textContent?.includes('SMS Integration'));
    assert.doesNotMatch(document.body.textContent ?? '', /SMS Integration \(Africa/);
    const select = document.querySelector('#template-integration') as HTMLSelectElement;
    const options = [...select.options].map(o => o.textContent);
    assert.deepEqual(options, ['— Use provider default —', 'Hormuud SMS (SUPERSO)', "Africa's Talking (superso)"], 'enabled SMS integrations only, no email integration');
    assert.equal(select.value, 'a1', 'current selection is shown');
    await act(async () => {
      Object.getOwnPropertyDescriptor(window.HTMLSelectElement.prototype, 'value')!.set!.call(select, 'h1');
      select.dispatchEvent(new window.Event('change', { bubbles: true }));
    });
    await click('Save Changes');
    assert.equal(payloads.length, 1);
    assert.equal(payloads[0].integration_id, 'h1');
    assert.equal(payloads[0].enabled, true, 'enabled state is preserved');
    await act(async () => { root.unmount(); });
    // Reload: the saved Hormuud selection persists.
    const root2 = createRoot(el);
    await act(async () => { root2.render(<MemoryRouter initialEntries={['/p1']}><Routes><Route path="/:id" element={<AuthTemplates />} /></Routes></MemoryRouter>); });
    const edit = [...document.querySelectorAll('button')].find(b => b.textContent === 'Edit')!;
    await act(async () => { edit.click(); });
    assert.equal((document.querySelector('#template-integration') as HTMLSelectElement).value, 'h1');
    await act(async () => { root2.unmount(); });

    // A disabled current selection stays visible with a warning.
    stored = { ...stored, integration_id: 'a2' };
    const root3 = createRoot(el);
    await act(async () => { root3.render(<MemoryRouter initialEntries={['/p1']}><Routes><Route path="/:id" element={<AuthTemplates />} /></Routes></MemoryRouter>); });
    const edit3 = [...document.querySelectorAll('button')].find(b => b.textContent === 'Edit')!;
    await act(async () => { edit3.click(); });
    const sel3 = document.querySelector('#template-integration') as HTMLSelectElement;
    assert.equal(sel3.value, 'a2');
    assert.ok([...sel3.options].some(o => o.textContent === "Africa's Talking (superso) — disabled"));
    assert.match(document.body.textContent ?? '', /selected integration is disabled or deleted/);
    await act(async () => { root3.unmount(); });

    // A stale selection with no enabled integration left can still be cleared.
    authIntegrationService.list = async () => [resend];
    stored = { ...stored, integration_id: 'gone' };
    const root4 = createRoot(el);
    await act(async () => { root4.render(<MemoryRouter initialEntries={['/p1']}><Routes><Route path="/:id" element={<AuthTemplates />} /></Routes></MemoryRouter>); });
    const edit4 = [...document.querySelectorAll('button')].find(b => b.textContent === 'Edit')!;
    await act(async () => { edit4.click(); });
    const sel4 = document.querySelector('#template-integration') as HTMLSelectElement;
    assert.ok(sel4, 'select stays available to clear a stale selection');
    assert.deepEqual([...sel4.options].map(o => o.textContent), ['— Use provider default —', 'Deleted integration']);
    await act(async () => { root4.unmount(); });
  } finally {
    el.remove();
    [authTemplateService.list, authTemplateService.upsert, authIntegrationService.list] = originals;
  }
});

test('credit ledger readiness text is specific and never shown for a ready ledger', async () => {
  const { ledgerBlockedText, providerDifferenceText } = await import('../../../src/components/auth/smsControlsModel');
  assert.equal(ledgerBlockedText(undefined), null);
  assert.equal(ledgerBlockedText('no_credit_account'), null);
  assert.match(ledgerBlockedText('no_enabled_tariff')!, /Destination tariff missing/);
  assert.match(ledgerBlockedText('package_expired')!, /expired/);
  assert.match(ledgerBlockedText('insufficient_credits')!, /Insufficient credits/);
  assert.match(ledgerBlockedText('credit_account_disabled')!, /disabled/);
  assert.match(ledgerBlockedText('something_new')!, /blocked/);
  assert.match(providerDifferenceText(999, 1000), /1 lower than the local estimate.*does not change spendable credits/);
});

test('last login method requires explicit confirmation and sends it only after approval', async () => {
  const originalList = authProviderService.list;
  const originalIntegrations = authIntegrationService.list;
  const originalUpsert = authProviderService.upsertEmail;
  const originalTemplates = authTemplateService.list;
  const originalConfirm = window.confirm;
  let approve = false;
  const saved: UpsertEmailProviderPayload[] = [];
  authProviderService.list = async () => [emailProvider];
  authIntegrationService.list = async () => [];
  authTemplateService.list = async () => [];
  authProviderService.upsertEmail = async (_project, payload) => { saved.push(payload); return emailProvider; };
  window.confirm = () => approve;
  const el = document.createElement('div'); document.body.append(el);
  const root = createRoot(el);
  try {
    await act(async () => { root.render(<MemoryRouter initialEntries={['/p1']}><Routes><Route path="/:id" element={<AuthProviders />} /></Routes></MemoryRouter>); });
    assert.ok(el.textContent?.includes('Needs email integration'));
    const manage = [...el.querySelectorAll('button')].find(b => b.textContent === 'Manage')!;
    await act(async () => { manage.click(); });
    const toggle = el.querySelector<HTMLButtonElement>('button[role="switch"][aria-label="Enable Email Login"]')!;
    assert.ok(toggle);
    await act(async () => { toggle.click(); });
    const save = [...el.querySelectorAll('button')].find(b => b.textContent === 'Save Changes')!;
    await act(async () => { save.click(); });
    assert.equal(saved.length, 0, 'declined confirmation cannot persist a provider change');
    assert.ok(el.textContent?.includes('No changes saved.'));
    approve = true;
    await act(async () => { save.click(); });
    assert.equal(saved.length, 1);
    assert.equal(saved[0].confirm_lockout, true);
    assert.equal(saved[0].is_enabled, false);
  } finally {
    await act(async () => { root.unmount(); }); el.remove();
    authProviderService.list = originalList;
    authIntegrationService.list = originalIntegrations;
    authProviderService.upsertEmail = originalUpsert;
    authTemplateService.list = originalTemplates;
    window.confirm = originalConfirm;
  }
});

test('Hormuud usage shows project ledger facts without implying a live account balance', async () => {
  const originalGet = authUsageService.get;
  const originalCredits = authUsageService.getCredits;
  const originalMetrics = authUsageService.getMetrics;
  authUsageService.getMetrics = async (_p, period) => ({ period, from: '', to: '', sends: [], otp: [] });
  authUsageService.get = async () => ({ total_users: 1, active_users: 1, verified_users: 1,
    disabled_users: 0, provider_breakdown: { email: 1 }, recent_signups: 1, total_sessions: 1 });
  authUsageService.getCredits = async () => ({ configured: true, provider: 'hormuud', send_ready: false,
    accounts: [{ account_id: 'acct-1', currency: 'USD', enabled: true, shared_account: true,
      project_confirmed_credits: 3, project_reserved_credits: 2, project_uncertain_credits: 1,
      project_released_credits: 4, project_daily_cap: 8, project_daily_used_credits: 3 }] });
  const el = document.createElement('div'); document.body.append(el);
  const root = createRoot(el);
  try {
    await act(async () => { root.render(<MemoryRouter initialEntries={['/p1']}><Routes><Route path="/:id" element={<AuthUsage />} /></Routes></MemoryRouter>); });
    for (let i = 0; i < 3; i++) await act(async () => { await Promise.resolve(); });
    assert.match(el.textContent ?? '', /Live Hormuud delivery is unavailable/);
    assert.match(el.textContent ?? '', /Shared provider account · project allocation/);
    assert.match(el.textContent ?? '', /Confirmed consumed: 3/);
    assert.doesNotMatch(el.textContent ?? '', /Available balance/);
  } finally {
    await act(async () => { root.unmount(); }); el.remove();
    authUsageService.get = originalGet;
    authUsageService.getCredits = originalCredits;
    authUsageService.getMetrics = originalMetrics;
  }
});

test('phone registration control persists separately and only SMS integrations are selectable', async () => {
  const saved: unknown[] = [];
  const sms: AuthIntegration = { id: 'sms-1', project_id: 'p1', type: 'sms', provider: 'africastalking',
    config: {}, enabled: true, status: 'active', created_at: '', updated_at: '' };
  const email: AuthIntegration = { ...sms, id: 'email-1', type: 'email', provider: 'resend' };
  const el = document.createElement('div'); document.body.append(el);
  const root = createRoot(el);
  try {
    await act(async () => { root.render(<MemoryRouter initialEntries={['/p1']}><Routes><Route path="/:id" element={
      <PhoneProviderModal provider={null} integrations={[email, sms]} onClose={() => {}} onSave={async payload => { saved.push(payload); }} />
    } /></Routes></MemoryRouter>); });
    assert.equal(el.querySelectorAll('select option').length, 2, 'email integration is excluded');
    const registration = el.querySelector<HTMLButtonElement>('button[aria-label="Allow new users to register by phone"]')!;
    assert.equal(registration.getAttribute('aria-checked'), 'true', 'legacy registration default is preserved');
    await act(async () => { registration.click(); });
    await act(async () => { [...el.querySelectorAll('button')].find(b => b.textContent === 'Save Changes')!.click(); });
    assert.deepEqual(saved, [{ is_enabled: false, allow_registration: false, otp_length: 6,
      otp_expiry: 300, integration_id: null }]);
  } finally { await act(async () => { root.unmount(); }); el.remove(); }
});

test('custom field defaults save with the selected data type and invalid keys stay local', async () => {
  const originalList = authIdentityFieldService.list;
  const originalReplace = authIdentityFieldService.replace;
  const writes: IdentityField[][] = [];
  authIdentityFieldService.list = async () => [];
  authIdentityFieldService.replace = async (_project, fields) => { writes.push(fields); return fields; };
  const el = document.createElement('div'); document.body.append(el);
  const root = createRoot(el);
  const input = async (node: HTMLInputElement, value: string) => act(async () => {
    Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype, 'value')!.set!.call(node, value);
    node.dispatchEvent(new window.Event('input', { bubbles: true }));
  });
  try {
    await act(async () => { root.render(<IdentityFieldsPanel projectId="p1" onSaved={() => {}} />); });
    await act(async () => { [...el.querySelectorAll('button')].find(b => b.textContent === 'Add field')!.click(); });
    const key = el.querySelector<HTMLInputElement>('[aria-label="Field 1 key"]')!;
    await input(key, 'role');
    await act(async () => { [...el.querySelectorAll('button')].find(b => b.textContent === 'Save fields')!.click(); });
    assert.equal(writes.length, 0, 'reserved authorization fields cannot reach the API');
    assert.match(el.textContent ?? '', /Reserved identity/);
    await input(key, 'age');
    const type = el.querySelector<HTMLSelectElement>('[aria-label="Field 1 type"]')!;
    await act(async () => { type.value = 'number'; type.dispatchEvent(new window.Event('change', { bubbles: true })); });
    await input(el.querySelector<HTMLInputElement>('[aria-label="Field 1 default"]')!, '21');
    await act(async () => { [...el.querySelectorAll('button')].find(b => b.textContent === 'Save fields')!.click(); });
    assert.equal(writes.at(-1)?.[0].default_value, 21);
    assert.equal(typeof writes.at(-1)?.[0].default_value, 'number');
    await input(key, 'Bad-Key');
    await act(async () => { [...el.querySelectorAll('button')].find(b => b.textContent === 'Save fields')!.click(); });
    assert.equal(writes.length, 1, 'invalid syntax cannot reach the API');
    assert.match(el.textContent ?? '', /Field keys must start/);
  } finally { await act(async () => { root.unmount(); }); el.remove(); authIdentityFieldService.list = originalList; authIdentityFieldService.replace = originalReplace; }
});

test('owner metadata form sends typed values and updates from persisted response', async () => {
  const originalList = authIdentityFieldService.list;
  const originalUpdate = authUserService.updateMetadata;
  const fields: IdentityField[] = [
    { key: 'age', type: 'number', required: false, visible_to_user: true, writable_by_user: true, max_length: 256 },
    { key: 'member', type: 'boolean', required: false, visible_to_user: false, writable_by_user: false, max_length: 256 },
  ];
  const user: AuthUser = { id: 'u1', public_id: 'usr_test', project_id: 'p1', email: 'example@example.com', phone: null,
    provider: 'email', provider_uid: null, full_name: 'Example', username: null, avatar_url: null, country: null,
    timezone: null, verified: true, phone_verified: false, disabled: false, last_login_at: null, last_ip: null,
    verification_sent_at: null, deleted_at: null, created_at: '2026-01-01T00:00:00Z', updated_at: '2026-01-01T00:00:00Z', metadata: {} };
  authIdentityFieldService.list = async () => fields;
  const writes: Record<string, string | number | boolean>[] = [];
  authUserService.updateMetadata = async (_project, _user, metadata) => { writes.push(metadata); return { ...user, metadata }; };
  const el = document.createElement('div'); document.body.append(el);
  const root = createRoot(el);
  let saved: AuthUser | null = null;
  try {
    await act(async () => { root.render(<UserMetadataPanel projectId="p1" user={user} onSaved={u => { saved = u; }} />); });
    const age = el.querySelector<HTMLInputElement>('input[type="number"]')!;
    await act(async () => {
      Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype, 'value')!.set!.call(age, '29');
      age.dispatchEvent(new window.Event('input', { bubbles: true }));
      const member = el.querySelector('select')!; member.value = 'false'; member.dispatchEvent(new window.Event('change', { bubbles: true }));
    });
    await act(async () => { [...el.querySelectorAll('button')].find(b => b.textContent === 'Save custom fields')!.click(); });
    assert.deepEqual(writes, [{ age: 29, member: false }]);
    assert.deepEqual(saved?.metadata, writes[0]);
  } finally { await act(async () => { root.unmount(); }); el.remove(); authIdentityFieldService.list = originalList; authUserService.updateMetadata = originalUpdate; }
});

test('OAuth return allowlists validate exact URLs and preserve app callbacks', async () => {
  const { parseOAuthRedirects } = await import('../../../src/components/auth/oauthRedirects');
  assert.deepEqual(parseOAuthRedirects('https://app.example.test/callback\ncom.example.app://callback\nhttp://localhost:3000/cb'), ['https://app.example.test/callback', 'com.example.app://callback', 'http://localhost:3000/cb']);
  for (const invalid of ['https://app.example.test/*', 'http://example.test/cb', 'javascript:alert(1)', 'https://app.example.test/cb#fragment', 'https://a.test/cb\nhttps://a.test/cb']) {
    assert.throws(() => parseOAuthRedirects(invalid));
  }
});

// ── Usage metrics, SMS controls and OAuth provider options ──────────────────

const settle = async () => { for (let i = 0; i < 4; i++) await act(async () => { await Promise.resolve(); }); };
const typeInto = async (node: HTMLInputElement, value: string) => act(async () => {
  Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype, 'value')!.set!.call(node, value);
  node.dispatchEvent(new window.Event('input', { bubbles: true }));
});
const byLabel = (root: Element, text: string) => {
  const label = [...root.querySelectorAll('label')].find(l => l.textContent === text);
  assert.ok(label, `label ${text} exists`);
  return root.querySelector<HTMLInputElement>(`[id="${label!.htmlFor}"]`)!;
};
const buttonNamed = (root: Element, text: string) => {
  const b = [...root.querySelectorAll('button')].find(x => x.textContent === text);
  assert.ok(b, `button ${text} exists`);
  return b!;
};
const mount = async (node: React.ReactNode) => {
  const el = document.createElement('div'); document.body.append(el);
  const root = createRoot(el);
  await act(async () => { root.render(node); });
  await settle();
  return { el, unmount: async () => { await act(async () => { root.unmount(); }); el.remove(); } };
};

test('usage metrics: period selector refetches, renders tables, empty and error states', async () => {
  const { default: UsageMetricsPanel } = await import('../../../src/components/auth/UsageMetricsPanel');
  const original = authUsageService.getMetrics;
  const periods: string[] = [];
  let mode: 'data' | 'empty' | 'error' = 'data';
  authUsageService.getMetrics = async (_p, period) => {
    periods.push(period);
    if (mode === 'error') throw new Error('metrics unavailable');
    if (mode === 'empty') return { period, from: '2026-12-01T00:00:00Z', to: '2026-12-07T00:00:00Z', sends: [], otp: null };
    return { period, from: '2026-12-01T00:00:00Z', to: '2026-12-07T00:00:00Z',
      sends: [{ channel: 'sms', provider: 'africastalking', accepted: 12, blocked: 3, failed: 1, uncertain: 2 }],
      otp: [{ channel: 'sms', issued: 9, verified: 7, superseded: 1, expired_unverified: 1, pending: 0, failed_attempts: 4 }] };
  };
  const m = await mount(<UsageMetricsPanel projectId="p1" />);
  try {
    assert.deepEqual(periods, ['7d']);
    const tables = m.el.querySelectorAll('table');
    assert.equal(tables.length, 2);
    assert.match(tables[0].textContent ?? '', /africastalking.*12.*3.*1.*2/);
    assert.match(tables[1].textContent ?? '', /Expired unverified/);
    assert.equal(m.el.querySelector('button[aria-pressed="true"]')?.textContent, '7d');
    mode = 'empty';
    await act(async () => { buttonNamed(m.el, '24h').click(); });
    await settle();
    assert.equal(periods.at(-1), '24h');
    assert.match(m.el.textContent ?? '', /No messages or OTP codes were recorded in this period/);
    mode = 'error';
    await act(async () => { buttonNamed(m.el, '30d').click(); });
    await settle();
    assert.match(m.el.querySelector('[role="alert"]')?.textContent ?? '', /metrics unavailable/);
    mode = 'data';
    await act(async () => { buttonNamed(m.el, 'Retry').click(); });
    await settle();
    assert.equal(periods.at(-1), '30d');
    assert.equal(m.el.querySelectorAll('table').length, 2);
  } finally { await m.unmount(); authUsageService.getMetrics = original; }
});

test('SMS limits: caps and prefixes validate locally and save the exact payload', async () => {
  const { default: SmsControlsPanel } = await import('../../../src/components/auth/SmsControlsPanel');
  const { authSmsService } = await import('../../../src/services/auth-module.service');
  const originals = { ...authSmsService };
  const writes: unknown[] = [];
  const limits = { configured: true, hour_cap: 50, day_cap: null, month_cap: 1000, hard_stop: true, allowed_prefixes: ['+252'],
    used_hour: 4, used_day: 20, used_month: 300, updated_at: '2026-12-01T00:00:00Z' };
  authSmsService.getLimits = async () => limits;
  authSmsService.updateLimits = async (_p, payload) => { writes.push(payload); return { ...limits, ...payload }; };
  authSmsService.listCreditAccounts = async () => ({ accounts: [], send_ready: false });
  const m = await mount(<SmsControlsPanel projectId="p1" />);
  try {
    assert.equal(byLabel(m.el, 'Hourly cap').value, '50');
    assert.equal(byLabel(m.el, 'Daily cap').value, '', 'null cap renders as empty (no cap)');
    assert.match(m.el.textContent ?? '', /Used today: 20/);
    await typeInto(byLabel(m.el, 'Daily cap'), '2.5');
    await act(async () => { buttonNamed(m.el, 'Save limits').click(); });
    assert.equal(writes.length, 0, 'fractional cap never reaches the API');
    assert.match(m.el.textContent ?? '', /Daily cap must be a whole number/);
    await typeInto(byLabel(m.el, 'Daily cap'), '200');
    const draft = m.el.querySelector<HTMLInputElement>('input[aria-label="New destination prefix"]')!;
    await typeInto(draft, '252');
    await act(async () => { buttonNamed(m.el, 'Add prefix').click(); });
    assert.match(m.el.textContent ?? '', /Prefixes start with \+/);
    await typeInto(draft, '+254');
    await act(async () => { buttonNamed(m.el, 'Add prefix').click(); });
    // Exact aria-label match without a CSS attribute selector: jsdom 25's
    // selector engine (nwsapi 2.2.28) returns null for a quoted value with "+".
    const remove = [...m.el.querySelectorAll('button')].find(b => b.getAttribute('aria-label') === 'Remove prefix +252');
    assert.ok(remove, 'Remove prefix +252 button exists');
    await act(async () => { remove!.click(); });
    await act(async () => { buttonNamed(m.el, 'Save limits').click(); });
    await settle();
    assert.deepEqual(writes, [{ hour_cap: 50, day_cap: 200, month_cap: 1000, hard_stop: true, allowed_prefixes: ['+254'] }]);
    assert.match(m.el.textContent ?? '', /Saved/);
    authSmsService.updateLimits = async () => { throw new Error('hour_cap must not exceed day_cap'); };
    await typeInto(byLabel(m.el, 'Hourly cap'), '500');
    await act(async () => { buttonNamed(m.el, 'Save limits').click(); });
    await settle();
    assert.match(m.el.textContent ?? '', /hour_cap must not exceed day_cap/);
    assert.doesNotMatch(m.el.textContent ?? '', /sending is blocked/, 'no generic warning when no ledger is used');
    assert.match(m.el.textContent ?? '', /No Hormuud credit account is recorded/);
  } finally { await m.unmount(); Object.assign(authSmsService, originals); }
});

test('Hormuud credit: estimated vs provider-confirmed balances, money in minor units, send disabled', async () => {
  const { default: SmsControlsPanel } = await import('../../../src/components/auth/SmsControlsPanel');
  const { authSmsService } = await import('../../../src/services/auth-module.service');
  const { parseMoneyToMinor, formatMinorUnits, meaningfulDate } = await import('../../../src/components/auth/smsControlsModel');
  assert.equal(parseMoneyToMinor('12.5', 'USD'), 1250);
  assert.equal(parseMoneyToMinor('0.07', 'USD'), 7);
  assert.throws(() => parseMoneyToMinor('1.234', 'USD'));
  assert.equal(meaningfulDate('0001-01-01T00:00:00Z'), null, 'Go zero time means no expiry');
  const originals = { ...authSmsService };
  const account = { id: 'acct-1', provider: 'hormuud', account_ref: 'HRM-001', currency: 'USD', enabled: true, hard_stop: true,
    hour_cap: null, day_cap: 100, month_cap: null, created_at: '', updated_at: '' };
  const detail = { account, send_ready: false, blocked_reason: 'no_enabled_tariff', tariffs: [], reconciliations: null,
    balance: { purchased_credits: 1000, confirmed_credits: 40, reserved_credits: 5, uncertain_credits: 2, released_credits: 1,
      estimated_available_credits: 953, next_expiry: '0001-01-01T00:00:00Z' },
    packages: [{ id: 'pk1', purchased_credits: 1000, purchase_minor_units: 2599, currency: 'USD',
      purchased_at: '2026-11-01T00:00:00Z', expires_at: '2027-11-01T00:00:00Z', source_note: 'INV-1' }] };
  const packages: unknown[] = [];
  const settings: unknown[] = [];
  authSmsService.getLimits = async () => ({ configured: false, hour_cap: null, day_cap: null, month_cap: null, hard_stop: true,
    allowed_prefixes: ['+252'], used_hour: 0, used_day: 0, used_month: 0 });
  authSmsService.listCreditAccounts = async () => ({ accounts: [account], send_ready: false, blocked_reason: 'no_enabled_tariff' });
  authSmsService.getCreditAccount = async () => detail;
  authSmsService.updateCreditAccount = async (_p, _id, payload) => { settings.push(payload); return detail; };
  authSmsService.addPackage = async (_p, _id, payload) => { packages.push(payload); return detail; };
  const m = await mount(<SmsControlsPanel projectId="p1" />);
  try {
    assert.match(m.el.textContent ?? '', /Destination tariff missing\. Add an enabled tariff/);
    assert.doesNotMatch(m.el.textContent ?? '', /Credit ledger ready/);
    await act(async () => { m.el.querySelector<HTMLButtonElement>('button[aria-label="Manage credit account HRM-001"]')!.click(); });
    await settle();
    const text = m.el.textContent ?? '';
    assert.match(text, /953 credits.*Estimated available \(local ledger\)/);
    assert.match(text, /Not recorded.*Provider-confirmed balance.*Never reconciled/);
    assert.equal((text.match(/Destination tariff missing/g) ?? []).length, 2, 'list and account show the same specific reason');
    assert.match(text, /does not query Hormuud's balance API/);
    assert.match(text, /\$25\.99/, 'price derives from minor units');
    assert.match(text, /Next package expiry:None/);
    assert.match(text, /No tariffs recorded/);
    await act(async () => { buttonNamed(m.el, 'Save account settings').click(); });
    await settle();
    assert.deepEqual(settings, [{ enabled: true, hour_cap: null, day_cap: 100, month_cap: null }]);
    await act(async () => { buttonNamed(m.el, 'Record package').click(); });
    await typeInto(byLabel(m.el, 'Credits purchased'), '500');
    await typeInto(byLabel(m.el, 'Price paid (USD)'), '12.50');
    await typeInto(byLabel(m.el, 'Source note'), 'INV-2');
    await typeInto(byLabel(m.el, 'Purchase date'), '2026-12-01T10:00');
    await typeInto(byLabel(m.el, 'Expiry date'), '2026-11-01T10:00');
    await act(async () => { buttonNamed(m.el, 'Save package').click(); });
    assert.equal(packages.length, 0);
    assert.match(m.el.textContent ?? '', /Expiry must be after the purchase date/);
    await typeInto(byLabel(m.el, 'Expiry date'), '2027-12-01T10:00');
    await act(async () => { buttonNamed(m.el, 'Save package').click(); });
    await settle();
    assert.equal(packages.length, 1);
    const p = packages[0] as Record<string, unknown>;
    assert.equal(p.purchase_minor_units, 1250);
    assert.equal(p.purchased_credits, 500);
    assert.equal(p.currency, 'USD');
    assert.equal(p.source_note, 'INV-2');
    assert.equal(p.purchased_at, new Date('2026-12-01T10:00').toISOString());
  } finally { await m.unmount(); Object.assign(authSmsService, originals); }
});

test('Google provider: callback URL, exact return URL list, registration toggle and 422 message', async () => {
  const { default: GoogleProviderModal } = await import('../../../src/components/auth/GoogleProviderModal');
  const { default: FacebookProviderModal } = await import('../../../src/components/auth/FacebookProviderModal');
  const saved: unknown[] = [];
  let reject: string | null = null;
  const provider: AuthProvider = { ...emailProvider, provider: 'google', is_enabled: true,
    callback_url: 'https://api.example.test/v1/auth/google/callback',
    config: { redirect_urls: ['https://app.example.test/cb'], allow_registration: true } };
  const m = await mount(<GoogleProviderModal provider={provider} integrations={[]} onClose={() => {}}
    onSave={async payload => { if (reject) throw new Error(reject); saved.push(payload); }} />);
  try {
    const callback = byLabel(m.el, 'Callback URL to register with Google');
    assert.equal(callback.readOnly, true);
    assert.equal(callback.value, 'https://api.example.test/v1/auth/google/callback', 'uses the server-issued callback, not a derived one');
    assert.match(m.el.textContent ?? '', /https:\/\/app\.example\.test\/cb/);
    const draft = m.el.querySelector<HTMLInputElement>('input[aria-label="New return URL"]')!;
    await typeInto(draft, 'https://app.example.test/*');
    await act(async () => { buttonNamed(m.el, 'Add URL').click(); });
    assert.match(m.el.querySelector('[role="alert"]')?.textContent ?? '', /without fragments or wildcards/);
    await typeInto(draft, 'com.example.app://callback');
    await act(async () => { buttonNamed(m.el, 'Add URL').click(); });
    await act(async () => { m.el.querySelector<HTMLButtonElement>('button[aria-label="Remove return URL https://app.example.test/cb"]')!.click(); });
    const reg = m.el.querySelector<HTMLButtonElement>('button[role="switch"][aria-checked="true"]')!;
    assert.match(document.getElementById(reg.getAttribute('aria-labelledby')!)?.textContent ?? '', /Allow new accounts/);
    await act(async () => { reg.click(); });
    reject = 'redirect_urls: https://app.example.test/x is not an allowed return URL';
    await act(async () => { buttonNamed(m.el, 'Save Changes').click(); });
    await settle();
    assert.match(m.el.querySelector('[role="alert"]')?.textContent ?? '', /not an allowed return URL/, 'backend 422 message is shown');
    reject = null;
    await act(async () => { buttonNamed(m.el, 'Save Changes').click(); });
    await settle();
    assert.deepEqual(saved, [{ redirect_urls: ['com.example.app://callback'], allow_registration: false, is_enabled: true, integration_id: null }]);
  } finally { await m.unmount(); }
  const fb = await mount(<FacebookProviderModal provider={null} integrations={[]} onClose={() => {}} onSave={async () => {}} />);
  try {
    assert.match(fb.el.textContent ?? '', /OAuth is not configured on this server/);
    assert.equal(fb.el.querySelector('input[readonly]'), null);
    assert.match(fb.el.textContent ?? '', /No return URLs/);
  } finally { await fb.unmount(); }
});

test('integration card status separates saved, verified, failed and enabled without claiming delivery', async () => {
  const { integrationStatus } = await import('../../../src/components/auth/integrationStatus');
  const base: AuthIntegration = { id: 'h1', project_id: 'p1', type: 'sms', provider: 'hormuud', config: {}, enabled: false,
    status: 'active', created_at: '', updated_at: '' };
  const s = (patch: Partial<AuthIntegration>, verification?: string) =>
    integrationStatus('hormuud', { ...base, ...patch, config: verification ? { verification, verified_at: '2026-12-07T10:00:00Z' } : {} }).text;
  assert.equal(integrationStatus('hormuud', null).text, 'Not configured');
  assert.equal(integrationStatus('hormuud', { ...base, id: '00000000-0000-0000-0000-000000000000' }).text, 'Not configured');
  assert.equal(s({}), 'Disabled');
  assert.equal(s({}, 'authentication_failed'), 'Credentials failed');
  assert.equal(s({ enabled: true }, 'gateway_unreachable'), 'Credentials failed');
  assert.equal(s({ enabled: true }, 'verified'), 'Enabled');
  assert.equal(s({ enabled: true }, 'unverifiable_basic_auth'), 'Enabled');
  assert.equal(s({ enabled: true }), 'Enabled');
  for (const v of [undefined, 'verified', 'authentication_failed', 'unverifiable_basic_auth']) {
    for (const enabled of [true, false]) {
      const text = s({ enabled }, v);
      assert.doesNotMatch(text, /unverified|delivery verified|delivered/i);
    }
  }
});

test('Hormuud dialog: keeps stored password, checks sender ID, verifies and handles a failed check', async () => {
  const { default: HormuudIntegrationModal } = await import('../../../src/components/auth/HormuudIntegrationModal');
  const integration: AuthIntegration = { id: 'h1', project_id: 'p1', type: 'sms', provider: 'hormuud', enabled: false, status: 'active',
    config: { username: 'gw-user', sender_id: 'SUPERSO', validity: 3600, auth_type: 'bearer_token' }, created_at: '', updated_at: '' };
  const saves: unknown[] = [];
  let failVerification = false;
  let closed = 0;
  const m = await mount(<HormuudIntegrationModal integration={integration} onClose={() => { closed++; }}
    onSave={async payload => {
      saves.push(payload);
      if (failVerification) throw new Error('provider credentials could not be verified: authentication failed');
    }}
    onVerify={async () => ({ ...integration, config: { ...integration.config, verification: 'verified', verified_at: '2026-12-07T10:00:00Z' } })} />);
  try {
    const text = () => m.el.textContent ?? '';
    assert.doesNotMatch(text(), /unavailable/i, 'old unavailable notices are gone');
    assert.ok(m.el.querySelector('input[placeholder="Leave empty to keep the current password"]'));
    assert.match(text(), /Not checked yet/);
    await act(async () => { buttonNamed(m.el, 'Verify credentials').click(); });
    await settle();
    assert.match(text(), /Credentials verified with Hormuud\. No SMS was sent\..*Checked/);
    assert.match(text(), /Basic Auth.*cannot be verified without sending/);
    const sender = m.el.querySelector<HTMLInputElement>('input[placeholder="e.g. SUPERSO"]')!;
    await typeInto(sender, 'SUPER-SO-LONG');
    await act(async () => { buttonNamed(m.el, 'Save').click(); });
    assert.equal(saves.length, 0, 'invalid sender ID never reaches the API');
    assert.match(text(), /Sender ID must be 1–11 letters, digits or spaces/);
    await typeInto(sender, 'Superso 1');
    const enable = m.el.querySelector<HTMLButtonElement>('button[aria-label="Enable Integration"]')!;
    await act(async () => { enable.click(); });
    failVerification = true;
    await act(async () => { buttonNamed(m.el, 'Save').click(); });
    await settle();
    assert.deepEqual(saves[0], { username: 'gw-user', password: '', sender_id: 'Superso 1', default_validity: 3600, auth_type: 'bearer_token', enabled: true },
      'empty password is sent so the server keeps the stored one; enabling is allowed');
    assert.equal(closed, 0, 'dialog stays open after a failed credential check');
    assert.match(m.el.querySelector('[role="alert"]')?.textContent ?? '', /could not be verified.*saved with the integration disabled/);
    assert.equal(enable.getAttribute('aria-checked'), 'false', 'toggle reflects the stored disabled state');
    failVerification = false;
    await act(async () => { enable.click(); });
    await act(async () => { buttonNamed(m.el, 'Save').click(); });
    await settle();
    assert.equal(closed, 1);
  } finally { await m.unmount(); }
  const fresh = await mount(<HormuudIntegrationModal integration={null} onClose={() => {}} onSave={async () => { throw new Error('should not save'); }} />);
  try {
    await typeInto(fresh.el.querySelector<HTMLInputElement>('input[autocomplete="username"]')!, 'u');
    await act(async () => { buttonNamed(fresh.el, 'Save').click(); });
    assert.match(fresh.el.textContent ?? '', /Password is required/);
    assert.equal([...fresh.el.querySelectorAll('button')].some(b => b.textContent === 'Verify credentials'), false, 'nothing stored to verify');
  } finally { await fresh.unmount(); }
});

test('Hormuud credit: a ready ledger shows a clean status and no blocking warning', async () => {
  const { default: SmsControlsPanel } = await import('../../../src/components/auth/SmsControlsPanel');
  const { authSmsService } = await import('../../../src/services/auth-module.service');
  const originals = { ...authSmsService };
  const account = { id: 'acct-1', provider: 'hormuud', account_ref: 'hormuud-note-project', currency: 'USD', enabled: true, hard_stop: true,
    hour_cap: null, day_cap: null, month_cap: null, created_at: '', updated_at: '' };
  authSmsService.getLimits = async () => ({ configured: true, hour_cap: 20, day_cap: 100, month_cap: 1000, hard_stop: false,
    allowed_prefixes: ['+252'], used_hour: 1, used_day: 2, used_month: 2 });
  authSmsService.listCreditAccounts = async () => ({ accounts: [account], send_ready: true });
  const el = document.createElement('div'); document.body.append(el);
  const root = createRoot(el);
  try {
    await act(async () => { root.render(<SmsControlsPanel projectId="p1" />); });
    await act(async () => { await new Promise(r => setTimeout(r, 0)); });
    const text = el.textContent ?? '';
    assert.match(text, /Credit ledger ready/);
    assert.doesNotMatch(text, /blocked|unverified/i);
  } finally { await act(async () => { root.unmount(); }); el.remove(); Object.assign(authSmsService, originals); }
});

// ── PLAT-03 ──────────────────────────────────────────────────────────────────

test('account status follows the sign-in identity (phone accounts by phone)', async () => {
  const { accountStatus } = await import('../../../src/components/auth/accountStatus');
  const base = { id: 'u', provider: 'phone', verified: false, phone_verified: true, disabled: false } as unknown as AuthUser;
  assert.equal(accountStatus(base).label, 'Active', 'phone verified, no email: active (fallback without server field)');
  assert.equal(accountStatus({ ...base, account_status: 'active' }).label, 'Active');
  assert.equal(accountStatus({ ...base, phone_verified: false }).label, 'Unverified');
  assert.equal(accountStatus({ ...base, provider: 'email', verified: false, phone_verified: true }).label, 'Unverified');
  assert.equal(accountStatus({ ...base, disabled: true }).label, 'Disabled');
  assert.equal(accountStatus({ ...base, account_status: 'disabled' }).label, 'Disabled');
});

test('Edit User: validates, sends only changed fields, protects the sign-in identity', async () => {
  const { default: EditUserModal, profileChanges } = await import('../../../src/components/auth/EditUserModal');
  const user = { id: 'u1', provider: 'phone', phone: '+252612345678', full_name: '', username: null, email: null, country: null, timezone: null,
    verified: false, phone_verified: true, disabled: false } as unknown as AuthUser;
  assert.deepEqual(profileChanges(user, { full_name: 'Amina', username: '', email: '', phone: '+252612345678', country: '', timezone: '' }), { full_name: 'Amina' });
  const original = authUserService.updateProfile;
  const sent: unknown[] = [];
  let saved: AuthUser | null = null;
  authUserService.updateProfile = async (_p, _id, payload) => { sent.push(payload); return { ...user, ...payload } as AuthUser; };
  const el = document.createElement('div'); document.body.append(el);
  const root = createRoot(el);
  const setInput = async (id: string, value: string) => {
    const input = document.getElementById(id) as HTMLInputElement;
    await act(async () => {
      Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype, 'value')!.set!.call(input, value);
      input.dispatchEvent(new window.Event('input', { bubbles: true }));
    });
  };
  const save = async () => {
    const btn = [...document.querySelectorAll('button')].find(b => b.textContent === 'Save changes')!;
    await act(async () => { btn.click(); });
  };
  try {
    await act(async () => { root.render(<EditUserModal projectId="p1" user={user} onClose={() => {}} onSaved={(u) => { saved = u; }} />); });
    assert.match(document.body.textContent ?? '', /Phone number \(sign-in identity\)/);
    await setInput('edit-phone', '');
    await setInput('edit-timezone', 'not a zone');
    await save();
    assert.equal(sent.length, 0, 'invalid form is not sent');
    assert.match(document.body.textContent ?? '', /signs in with its phone number; it cannot be removed/);
    assert.match(document.body.textContent ?? '', /IANA name/);
    await setInput('edit-phone', '+252612345678');
    await setInput('edit-timezone', 'Africa/Mogadishu');
    await setInput('edit-full_name', 'Amina Test');
    await setInput('edit-email', 'amina@example.test');
    await save();
    assert.deepEqual(sent, [{ full_name: 'Amina Test', email: 'amina@example.test', timezone: 'Africa/Mogadishu' }]);
    assert.ok(saved, 'onSaved called with the server response');
    assert.match(document.body.textContent ?? '', /A new email is saved as unverified/);
    // A stored legacy (national-format) phone never blocks editing other fields.
    await act(async () => { root.unmount(); });
    const legacy = { ...user, phone: '0612345678' } as AuthUser;
    const root2 = createRoot(el);
    sent.length = 0;
    await act(async () => { root2.render(<EditUserModal projectId="p1" user={legacy} onClose={() => {}} onSaved={() => {}} />); });
    await setInput('edit-full_name', 'Legacy Name');
    await save();
    assert.deepEqual(sent, [{ full_name: 'Legacy Name' }]);
    await act(async () => { root2.unmount(); });
  } finally {
    try { await act(async () => { root.unmount(); }); } catch { /* already unmounted */ }
    el.remove();
    authUserService.updateProfile = original;
  }
});

test('Integrations: SMS limits and Hormuud credit live in Settings dialogs, not on the page', async () => {
  const { default: AuthIntegrations } = await import('../../../src/pages/projects/auth/AuthIntegrations');
  const { authSmsService } = await import('../../../src/services/auth-module.service');
  const originals = { list: authIntegrationService.list, sms: { ...authSmsService } };
  const hormuud = { id: 'h1', project_id: 'p1', type: 'sms', provider: 'hormuud', config: {}, enabled: true, status: 'active', created_at: '', updated_at: '' } as AuthIntegration;
  const at = { ...hormuud, id: 'a1', provider: 'africastalking' } as AuthIntegration;
  authIntegrationService.list = async () => [hormuud, at];
  authSmsService.getLimits = async () => ({ configured: true, hour_cap: 20, day_cap: 100, month_cap: 1000, hard_stop: false,
    allowed_prefixes: ['+252'], used_hour: 0, used_day: 13, used_month: 13, updated_at: '2026-12-07T13:59:01Z' });
  authSmsService.listCreditAccounts = async () => ({ accounts: [], send_ready: false, blocked_reason: 'no_credit_account' });
  const el = document.createElement('div'); document.body.append(el);
  const root = createRoot(el);
  const flush = async () => { await act(async () => { await new Promise(r => setTimeout(r, 0)); }); };
  try {
    await act(async () => { root.render(<MemoryRouter initialEntries={['/p1']}><Routes><Route path="/:id" element={<AuthIntegrations />} /></Routes></MemoryRouter>); });
    await flush();
    assert.doesNotMatch(el.textContent ?? '', /SMS sending limits|Hormuud prepaid credit/, 'no standalone limits/credit on the page');
    const gear = (label: string) => document.querySelector<HTMLButtonElement>(`button[aria-label="${label}"]`)!;
    assert.ok(gear('Hormuud SMS settings') && gear("Africa's Talking SMS settings"));
    await act(async () => { gear('Hormuud SMS settings').click(); });
    await flush();
    let text = document.body.textContent ?? '';
    assert.match(text, /Hormuud SMS settings/);
    assert.match(text, /SMS sending limits are project-wide: they count every SMS this project sends through any provider/);
    assert.match(text, /SMS sending limits/);
    assert.match(text, /Hormuud prepaid credit/);
    assert.equal((document.querySelector('input[aria-label], input') as HTMLInputElement | null) !== null, true);
    const close = [...document.querySelectorAll('button')].find(b => /close/i.test(b.getAttribute('aria-label') ?? ''))!;
    await act(async () => { close.click(); });
    await act(async () => { gear("Africa's Talking SMS settings").click(); });
    await flush();
    text = document.body.textContent ?? '';
    assert.match(text, /Africa's Talking SMS settings/);
    assert.match(text, /SMS sending limits/);
    assert.doesNotMatch(text, /Hormuud prepaid credit/, 'credit ledger is Hormuud-only');
  } finally {
    await act(async () => { root.unmount(); }); el.remove();
    authIntegrationService.list = originals.list;
    Object.assign(authSmsService, originals.sms);
  }
});
