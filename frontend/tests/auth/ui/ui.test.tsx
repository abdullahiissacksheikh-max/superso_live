import assert from 'node:assert/strict';
import { test } from 'node:test';
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { MemoryRouter, Routes, Route } from 'react-router-dom';
import AuthTemplates from '../../../src/pages/projects/auth/AuthTemplates';
import { authTemplateService, authIntegrationService } from '../../../src/services/auth-module.service';
import type { AuthTemplate, UpsertTemplatePayload } from '../../../src/types/auth-module.types';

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
