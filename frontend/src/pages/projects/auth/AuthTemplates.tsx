import { useState, useEffect, useCallback } from 'react';
import { useParams } from 'react-router-dom';
import { authTemplateService, authIntegrationService } from '../../../services/auth-module.service';
import { integrationOptionLabel } from '../../../components/auth/integrationStatus';
import type { AuthIntegration, AuthTemplate, TemplateType, UpsertTemplatePayload } from '../../../types/auth-module.types';
import AuthPanel from '../../../components/auth/AuthPanel';

// ── OTP-first template variables (Enterprise v0.3.1) ────────────────────────────
// Email Verification and Password Reset are OTP-only — the old {{verification_link}}
// / {{reset_link}} / {{link}} placeholders are retired. Every other template type
// gets its own accurate variable list rather than one generic hint for all of them.
const OTP_ONLY_TYPES: TemplateType[] = ['email_verification', 'password_reset'];

const OBSOLETE_LINK_VARS = ['{{verification_link}}', '{{reset_link}}', '{{change_email_link}}', '{{link}}'];

const TEMPLATE_VARIABLES: Record<TemplateType, string[]> = {
  email_verification: ['name', 'otp', 'expiry'],
  password_reset: ['name', 'otp', 'expiry'],
  email_change: ['name', 'current_email', 'new_email', 'otp', 'expiry'],
  welcome: ['name'],
  login_alert: ['name', 'ip', 'time', 'device', 'browser', 'os', 'location', 'trusted', 'is_new_device'],
  otp_email: ['name', 'otp', 'expiry'],
  otp_sms: ['otp', 'expiry'],
  forgot_password_sms: ['otp', 'expiry'],
  phone_change_sms: ['otp', 'expiry'],
  welcome_sms: ['name'],
  login_alert_sms: ['ip', 'time', 'device'],
};

// Sample values used only for the live preview below — never sent anywhere.
const PREVIEW_SAMPLE: Record<string, string> = {
  name: 'Jane Doe',
  otp: '482913',
  expiry: '10 minutes',
  current_email: 'jane@old-mail.com',
  new_email: 'jane@new-mail.com',
  ip: '41.90.12.4',
  time: '2026-08-03 14:02 UTC',
  device: 'iPhone 15 Pro',
  browser: 'Safari',
  os: 'iOS 18',
  location: 'Nairobi, Kenya',
  trusted: 'No',
  is_new_device: 'Yes',
};

function renderPreview(tpl: string): string {
  if (!tpl) return '';
  return tpl.replace(/\{\{(\w+)\}\}/g, (_, key: string) => PREVIEW_SAMPLE[key] ?? '');
}

export default function AuthTemplates() {
  const { id: projectId } = useParams<{ id: string }>();

  const [templates, setTemplates] = useState<AuthTemplate[]>([]);
  const [integrations, setIntegrations] = useState<AuthIntegration[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [editing, setEditing] = useState<AuthTemplate | null>(null);

  const fetchAll = useCallback(() => {
    if (!projectId) return;
    setLoading(true);
    Promise.all([
      authTemplateService.list(projectId),
      authIntegrationService.list(projectId),
    ])
      .then(([t, i]) => { setTemplates(t); setIntegrations(i); })
      .catch((e) => setError(e instanceof Error ? e.message : 'Failed to load templates'))
      .finally(() => setLoading(false));
  }, [projectId]);

  useEffect(() => { fetchAll(); }, [fetchAll]);

  async function handleSave(type: TemplateType, payload: UpsertTemplatePayload) {
    await authTemplateService.upsert(projectId!, type, payload);
    fetchAll();
    setEditing(null);
  }

  if (loading) return <PageShell><LoadingSkeleton /></PageShell>;
  if (error) return <PageShell><ErrorMsg message={error} /></PageShell>;

  const emailTemplates = templates.filter((t) => t.channel === 'email');
  const smsTemplates = templates.filter((t) => t.channel === 'sms');

  // Every integration of this project for the channel, enabled or not: the
  // editor offers the enabled ones and keeps a disabled current selection
  // visible instead of silently showing the default.
  const resendIntegrations = integrations.filter((i) => i.type === 'email');
  const smsIntegrations = integrations.filter((i) => i.type === 'sms');

  return (
    <PageShell>
      <div style={{ marginBottom: 24 }}>
        <h1 style={{ margin: 0, fontSize: 'var(--text-lg)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
          Templates
        </h1>
        <p style={{ margin: '6px 0 0', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
          Customize email and SMS messages sent to your users.
        </p>
      </div>

      {/* Email templates */}
      <SectionHeader>Email Templates</SectionHeader>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 10, marginBottom: 32 }}>
        {emailTemplates.map((t) => (
          <TemplateRow key={t.type} template={t} onEdit={() => setEditing(t)} />
        ))}
      </div>

      {/* SMS templates */}
      <SectionHeader>SMS Templates</SectionHeader>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
        {smsTemplates.map((t) => (
          <TemplateRow key={t.type} template={t} onEdit={() => setEditing(t)} />
        ))}
      </div>

      {/* Edit modal */}
      {editing && (
        <TemplateEditModal
          template={editing}
          emailIntegrations={resendIntegrations}
          smsIntegrations={smsIntegrations}
          onClose={() => setEditing(null)}
          onSave={(payload) => handleSave(editing.type, payload)}
        />
      )}
    </PageShell>
  );
}

// ── Sub-components ────────────────────────────────────────────────────────────

function TemplateRow({ template, onEdit }: { template: AuthTemplate; onEdit: () => void }) {
  return (
    <div style={{
      display: 'flex', alignItems: 'center', justifyContent: 'space-between',
      padding: '14px 16px',
      border: '1px solid var(--border-default)', borderRadius: 'var(--radius-md)',
      backgroundColor: 'var(--bg-secondary)',
    }}>
      <div>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <span style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)' }}>
            {template.label}
          </span>
          {template.is_custom && (
            <span style={{
              fontSize: '0.6rem', fontWeight: 'var(--font-semibold)',
              letterSpacing: '0.04em', textTransform: 'uppercase' as const,
              color: 'var(--accent)',
              backgroundColor: 'rgba(99,102,241,0.1)',
              padding: '1px 6px', borderRadius: 'var(--radius-full)',
            }}>Custom</span>
          )}
          {!template.enabled && (
            <span style={{
              fontSize: '0.6rem', fontWeight: 'var(--font-semibold)',
              letterSpacing: '0.04em', textTransform: 'uppercase' as const,
              color: '#d97706',
              backgroundColor: 'rgba(234,179,8,0.1)',
              padding: '1px 6px', borderRadius: 'var(--radius-full)',
            }}>Disabled</span>
          )}
        </div>
        {template.subject && (
          <div style={{ marginTop: 2, fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
            Subject: {template.subject}
          </div>
        )}
      </div>
      <button
        onClick={onEdit}
        style={{
          height: 30, padding: '0 14px', borderRadius: 'var(--radius-md)',
          border: '1px solid var(--border-default)', backgroundColor: 'transparent',
          color: 'var(--text-secondary)', fontSize: 'var(--text-xs)', cursor: 'pointer',
        }}
      >
        Edit
      </button>
    </div>
  );
}

function TemplateEditModal({ template, emailIntegrations, smsIntegrations, onClose, onSave }: {
  template: AuthTemplate;
  emailIntegrations: AuthIntegration[];
  smsIntegrations: AuthIntegration[];
  onClose: () => void;
  onSave: (payload: UpsertTemplatePayload) => Promise<void>;
}) {
  const [subject, setSubject] = useState(template.subject ?? '');
  const [body, setBody] = useState(template.body);
  const [enabled, setEnabled] = useState(template.enabled);
  const [integrationId, setIntegrationId] = useState(template.integration_id ?? '');
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [showPreview, setShowPreview] = useState(false);

  const relevantIntegrations = template.channel === 'email' ? emailIntegrations : smsIntegrations;
  const current = relevantIntegrations.find((i) => i.id === integrationId);
  const selectable = relevantIntegrations.filter((i) => i.enabled || i.id === integrationId);
  const selectedUnavailable = integrationId !== '' && (!current || !current.enabled);
  const isOtpOnly = OTP_ONLY_TYPES.includes(template.type);
  const availableVars = TEMPLATE_VARIABLES[template.type] ?? ['name', 'otp', 'expiry'];

  // Obsolete link variables are rejected client-side for OTP-only template
  // types, mirroring the server-side check in ValidateUpsertTemplate — this
  // just avoids a round trip for the common case of a leftover old template.
  const obsoleteVarFound = isOtpOnly
    ? OBSOLETE_LINK_VARS.find((v) => body.includes(v) || subject.includes(v))
    : undefined;

  async function handleSave() {
    if (obsoleteVarFound) {
      setError(`${obsoleteVarFound} is no longer supported — this template is OTP-only; use {{otp}} and {{expiry}} instead`);
      return;
    }
    setSaving(true);
    setError(null);
    try {
      const payload: UpsertTemplatePayload = {
        body,
        enabled,
        subject: template.channel === 'email' ? subject : undefined,
        integration_id: integrationId || null,
      };
      await onSave(payload);
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : 'Failed to save');
      setSaving(false);
    }
  }

  return (
    <AuthPanel title={`Edit: ${template.label}`} onClose={onClose} maxWidth={640}>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
        {/* Variable hints */}
        <div style={{ padding: '10px 14px', borderRadius: 'var(--radius-md)', backgroundColor: 'var(--bg-tertiary)', border: '1px solid var(--border-default)', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>
          Available variables:{' '}
          {availableVars.map((v, i) => (
            <span key={v}>
              <code style={{ fontFamily: 'monospace', color: 'var(--accent)' }}>{`{{${v}}}`}</code>
              {i < availableVars.length - 1 ? ', ' : ''}
            </span>
          ))}
          {isOtpOnly && (
            <div style={{ marginTop: 6, color: 'var(--text-tertiary)' }}>
              This template is OTP-only — link variables ({'{{link}}'}, {'{{verification_link}}'}, {'{{reset_link}}'}) are no longer supported.
            </div>
          )}
        </div>

        {obsoleteVarFound && !error && (
          <div style={{ padding: '10px 14px', borderRadius: 'var(--radius-md)', backgroundColor: 'rgba(234,179,8,0.08)', border: '1px solid rgba(234,179,8,0.25)', fontSize: 'var(--text-sm)', color: '#d97706' }}>
            {obsoleteVarFound} is no longer supported here — use {'{{otp}}'} and {'{{expiry}}'} instead.
          </div>
        )}

        {error && (
          <div style={{ padding: '10px 14px', borderRadius: 'var(--radius-md)', backgroundColor: 'rgba(220,38,38,0.08)', border: '1px solid rgba(220,38,38,0.2)', fontSize: 'var(--text-sm)', color: 'var(--error)' }}>
            {error}
          </div>
        )}

        {/* Enable toggle */}
        <ToggleRow label="Enabled" checked={enabled} onChange={setEnabled} />

        {/* Integration dropdown */}
        <div>
          <label htmlFor="template-integration" style={labelStyle}>
            {template.channel === 'email' ? 'Email Integration' : 'SMS Integration'}
          </label>
          {selectable.length === 0 && !integrationId ? (
            <div style={{
              padding: '10px 12px', borderRadius: 'var(--radius-md)',
              border: '1px dashed var(--border-default)', backgroundColor: 'var(--bg-tertiary)',
              fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)',
            }}>
              No enabled {template.channel === 'email' ? 'email' : 'SMS'} integrations. Configure one in the Integrations tab.
            </div>
          ) : (
            <select
              id="template-integration"
              value={integrationId}
              onChange={(e) => setIntegrationId(e.target.value)}
              style={inputStyle}
            >
              <option value="">— Use provider default —</option>
              {selectable.map((i) => (
                <option key={i.id} value={i.id}>{integrationOptionLabel(i)}</option>
              ))}
              {integrationId && !relevantIntegrations.some((i) => i.id === integrationId) && (
                <option value={integrationId}>Deleted integration</option>
              )}
            </select>
          )}
          {selectedUnavailable && (
            <p role="status" style={{ margin: '6px 0 0', fontSize: 'var(--text-xs)', color: '#d97706' }}>
              The selected integration is disabled or deleted, so this template cannot be sent. Select an enabled integration or the provider default.
            </p>
          )}
        </div>

        {/* Subject (email only) */}
        {template.channel === 'email' && (
          <div>
            <label style={labelStyle}>Subject</label>
            <input
              type="text"
              value={subject}
              onChange={(e) => setSubject(e.target.value)}
              style={inputStyle}
            />
          </div>
        )}

        {/* Body */}
        <div>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 6 }}>
            <label style={{ ...labelStyle, marginBottom: 0 }}>Body</label>
            <button
              type="button"
              onClick={() => setShowPreview((v) => !v)}
              style={{ background: 'none', border: 'none', cursor: 'pointer', fontSize: 'var(--text-xs)', color: 'var(--accent)', padding: 0 }}
            >
              {showPreview ? 'Hide preview' : 'Show preview'}
            </button>
          </div>
          <textarea
            value={body}
            onChange={(e) => setBody(e.target.value)}
            rows={10}
            style={{
              width: '100%', padding: '10px 12px',
              borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)',
              backgroundColor: 'var(--bg-tertiary)', color: 'var(--text-primary)',
              fontSize: 'var(--text-sm)', outline: 'none', resize: 'vertical' as const,
              boxSizing: 'border-box' as const, fontFamily: 'monospace', lineHeight: 1.6,
            }}
          />
        </div>

        {/* Live preview — substitutes sample values for {{variables}}; never sent anywhere */}
        {showPreview && (
          <div style={{ padding: '10px 14px', borderRadius: 'var(--radius-md)', backgroundColor: 'var(--bg-secondary)', border: '1px solid var(--border-default)' }}>
            {template.channel === 'email' && subject && (
              <div style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)', marginBottom: 8, paddingBottom: 8, borderBottom: '1px solid var(--border-default)' }}>
                {renderPreview(subject)}
              </div>
            )}
            <div style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', whiteSpace: 'pre-wrap' as const }}>
              {renderPreview(body)}
            </div>
          </div>
        )}

        {/* Actions */}
        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8 }}>
          <button onClick={onClose} style={cancelBtn}>Cancel</button>
          <button onClick={handleSave} disabled={saving} style={saveBtn}>
            {saving ? 'Saving…' : 'Save Changes'}
          </button>
        </div>
      </div>
    </AuthPanel>
  );
}

function ToggleRow({ label, checked, onChange }: { label: string; checked: boolean; onChange: (v: boolean) => void }) {
  return (
    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
      <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-primary)' }}>{label}</span>
      <button
        role="switch" aria-checked={checked}
        onClick={() => onChange(!checked)}
        style={{
          width: 40, height: 22, borderRadius: 'var(--radius-full)',
          backgroundColor: checked ? 'var(--accent)' : 'var(--bg-tertiary)',
          border: '1px solid var(--border-default)', cursor: 'pointer', padding: 2,
          transition: 'background-color var(--transition-fast)', display: 'flex', alignItems: 'center',
        }}
      >
        <div style={{
          width: 16, height: 16, borderRadius: '50%',
          backgroundColor: checked ? '#fff' : 'var(--text-tertiary)',
          transform: checked ? 'translateX(18px)' : 'translateX(0)',
          transition: 'transform var(--transition-fast)',
        }} />
      </button>
    </div>
  );
}

function SectionHeader({ children }: { children: React.ReactNode }) {
  return (
    <div style={{
      fontSize: '0.65rem', fontWeight: 'var(--font-semibold)',
      letterSpacing: '0.06em', textTransform: 'uppercase' as const,
      color: 'var(--text-tertiary)', marginBottom: 10,
    }}>
      {children}
    </div>
  );
}

function PageShell({ children }: { children: React.ReactNode }) {
  return <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)', maxWidth: 900 }}>{children}</div>;
}

function LoadingSkeleton() {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
      {[1, 2, 3, 4, 5].map((i) => (
        <div key={i} style={{ height: 52, borderRadius: 'var(--radius-md)', backgroundColor: 'var(--bg-secondary)', border: '1px solid var(--border-default)', animation: 'pulse 1.5s ease-in-out infinite' }} />
      ))}
      <style>{`@keyframes pulse{0%,100%{opacity:1}50%{opacity:.5}}`}</style>
    </div>
  );
}

function ErrorMsg({ message }: { message: string }) {
  return (
    <div style={{ padding: '12px 16px', borderRadius: 'var(--radius-md)', backgroundColor: 'rgba(220,38,38,0.08)', border: '1px solid rgba(220,38,38,0.2)', fontSize: 'var(--text-sm)', color: 'var(--error)' }}>
      {message}
    </div>
  );
}

const labelStyle: React.CSSProperties = {
  display: 'block', fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)',
  color: 'var(--text-secondary)', marginBottom: 6,
  textTransform: 'uppercase', letterSpacing: '0.04em',
};

const inputStyle: React.CSSProperties = {
  width: '100%', height: 38, padding: '0 12px',
  borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)',
  backgroundColor: 'var(--bg-tertiary)', color: 'var(--text-primary)',
  fontSize: 'var(--text-sm)', outline: 'none', boxSizing: 'border-box' as const,
};

const cancelBtn: React.CSSProperties = {
  height: 36, padding: '0 16px', borderRadius: 'var(--radius-md)',
  border: '1px solid var(--border-default)', backgroundColor: 'transparent',
  color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', cursor: 'pointer',
};

const saveBtn: React.CSSProperties = {
  height: 36, padding: '0 16px', borderRadius: 'var(--radius-md)', border: 'none',
  backgroundColor: 'var(--accent)', color: 'var(--text-on-accent)',
  fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', cursor: 'pointer',
};
