import { useState } from 'react';
import AuthPanel from './AuthPanel';
import type { AuthIntegration, AuthProvider, UpsertPhoneProviderPayload } from '../../types/auth-module.types';

interface Props {
  provider: AuthProvider | null;
  integrations: AuthIntegration[]; // africastalking sms integrations only
  onClose: () => void;
  onSave: (payload: UpsertPhoneProviderPayload) => Promise<void>;
}

export default function PhoneProviderModal({ provider, integrations, onClose, onSave }: Props) {
  const cfg = provider?.config ?? {};

  const [isEnabled, setIsEnabled] = useState(provider?.is_enabled ?? false);
  const [integrationId, setIntegrationId] = useState(provider?.integration_id ?? '');
  const [otpLength, setOtpLength] = useState((cfg['otp_length'] as number) ?? 6);
  const [otpExpiry, setOtpExpiry] = useState((cfg['otp_expiry'] as number) ?? 300);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function handleSave() {
    setSaving(true);
    setError(null);
    try {
      await onSave({
        is_enabled: isEnabled,
        otp_length: otpLength,
        otp_expiry: otpExpiry,
        integration_id: integrationId || null,
      });
      onClose();
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : 'Failed to save');
    } finally {
      setSaving(false);
    }
  }

  const enabledIntegrations = integrations.filter((i) => i.enabled);

  return (
    <AuthPanel title="Phone Number (OTP)" onClose={onClose} maxWidth={520}>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>

        <Notice color="#2563eb" bg="rgba(59,130,246,0.08)" border="rgba(59,130,246,0.2)">
          SMS credentials are managed in Integrations → Africa's Talking. Select the integration to link here.
        </Notice>

        {error && (
          <Notice color="var(--error)" bg="rgba(220,38,38,0.08)" border="rgba(220,38,38,0.2)">
            {error}
          </Notice>
        )}

        {/* Integration dropdown */}
        <div>
          <label style={labelStyle}>SMS Integration (Africa's Talking)</label>
          {enabledIntegrations.length === 0 ? (
            <div style={{
              padding: '10px 12px', borderRadius: 'var(--radius-md)',
              border: '1px dashed var(--border-default)', backgroundColor: 'var(--bg-tertiary)',
              fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)',
            }}>
              No enabled SMS integrations. Configure Africa's Talking in the Integrations tab first.
            </div>
          ) : (
            <select
              value={integrationId}
              onChange={(e) => setIntegrationId(e.target.value)}
              style={inputStyle}
            >
              <option value="">— None —</option>
              {enabledIntegrations.map((i) => (
                <option key={i.id} value={i.id}>
                  Africa's Talking ({(i.config as Record<string, string>)['username'] ?? i.id})
                </option>
              ))}
            </select>
          )}
        </div>

        {/* OTP settings */}
        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12 }}>
          <div>
            <label style={labelStyle}>OTP Length</label>
            <select value={otpLength} onChange={(e) => setOtpLength(parseInt(e.target.value, 10))} style={inputStyle}>
              {[4, 5, 6, 7, 8].map((n) => <option key={n} value={n}>{n} digits</option>)}
            </select>
          </div>
          <div>
            <label style={labelStyle}>OTP Expiry</label>
            <select value={otpExpiry} onChange={(e) => setOtpExpiry(parseInt(e.target.value, 10))} style={inputStyle}>
              <option value={60}>1 minute</option>
              <option value={120}>2 minutes</option>
              <option value={300}>5 minutes</option>
              <option value={600}>10 minutes</option>
              <option value={1800}>30 minutes</option>
              <option value={3600}>1 hour</option>
            </select>
          </div>
        </div>

        {/* Enable toggle */}
        <ToggleRow label="Enable Provider" checked={isEnabled} onChange={setIsEnabled} />

        {/* Actions */}
        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8, paddingTop: 4 }}>
          <button onClick={onClose} style={cancelBtn}>Cancel</button>
          <button onClick={handleSave} disabled={saving} style={saveBtn}>
            {saving ? 'Saving…' : 'Save Changes'}
          </button>
        </div>
      </div>
    </AuthPanel>
  );
}

function Notice({ color, bg, border, children }: { color: string; bg: string; border: string; children: React.ReactNode }) {
  return (
    <div style={{ padding: '10px 14px', borderRadius: 'var(--radius-md)', backgroundColor: bg, border: `1px solid ${border}`, fontSize: 'var(--text-xs)', color }}>
      {children}
    </div>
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

const labelStyle: React.CSSProperties = {
  display: 'block', fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)',
  color: 'var(--text-secondary)', marginBottom: 6,
  textTransform: 'uppercase', letterSpacing: '0.04em',
};

const inputStyle: React.CSSProperties = {
  width: '100%', height: 38, padding: '0 12px',
  borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)',
  backgroundColor: 'var(--bg-tertiary)', color: 'var(--text-primary)',
  fontSize: 'var(--text-sm)', outline: 'none', boxSizing: 'border-box',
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
