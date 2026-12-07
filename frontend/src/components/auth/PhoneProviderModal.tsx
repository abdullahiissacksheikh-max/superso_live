import { useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import AuthPanel from './AuthPanel';
import type { AuthIntegration, AuthProvider, UpsertPhoneProviderPayload } from '../../types/auth-module.types';

interface Props {
  provider: AuthProvider | null;
  integrations: AuthIntegration[];
  onClose: () => void;
  onSave: (payload: UpsertPhoneProviderPayload) => Promise<void>;
}

export default function PhoneProviderModal({ provider, integrations, onClose, onSave }: Props) {
  const { id: projectId } = useParams<{ id: string }>();
  const cfg = provider?.config ?? {};

  const [isEnabled, setIsEnabled] = useState(provider?.is_enabled ?? false);
  const [allowRegistration, setAllowRegistration] = useState((cfg['allow_registration'] as boolean | undefined) ?? true);
  const [integrationId, setIntegrationId] = useState(provider?.integration_id ?? '');
  const otpLength = (cfg['otp_length'] as number) ?? 6;
  const otpExpiry = (cfg['otp_expiry'] as number) ?? 300;
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function handleSave() {
    setSaving(true);
    setError(null);
    try {
      await onSave({
        is_enabled: isEnabled,
        allow_registration: allowRegistration,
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

  const enabledIntegrations = integrations.filter((i) => i.enabled && i.type === 'sms');

  return (
    <AuthPanel title="Phone Number (OTP)" onClose={onClose} maxWidth={520}>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>

        <Notice color="#2563eb" bg="rgba(59,130,246,0.08)" border="rgba(59,130,246,0.2)">
          Select an enabled SMS integration. Hormuud is unavailable for live delivery until its gateway contract and prepaid credit controls are verified.
        </Notice>

        {error && (
          <Notice color="var(--error)" bg="rgba(220,38,38,0.08)" border="rgba(220,38,38,0.2)">
            {error}
          </Notice>
        )}

        {/* Integration dropdown */}
        <div>
          <label style={labelStyle}>SMS Integration</label>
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
                  {i.provider === 'hormuud' ? 'Hormuud (unavailable)' : "Africa's Talking"} ({(i.config as Record<string, string>)['username'] ?? i.id})
                </option>
              ))}
            </select>
          )}
        </div>

        <p style={{ margin: 0, fontSize: 'var(--text-xs)', lineHeight: 1.5, color: 'var(--text-secondary)' }}>
          Code length, expiry and abuse limits are managed in the shared{' '}
          <Link to={`/dashboard/projects/${projectId}/auth/settings?tab=otp_policy`}>OTP Policy</Link>.
          Existing phone-specific values are retained for compatibility; the shared policy controls dispatch.
        </p>

        {/* Enable toggle */}
        <ToggleRow label="Enable Provider" checked={isEnabled} onChange={setIsEnabled} />
        <ToggleRow label="Allow new users to register by phone" checked={allowRegistration} onChange={setAllowRegistration} />
        <p style={{ margin: '-8px 0 0', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>
          Existing users can still sign in when the provider is enabled. Unknown numbers create accounts only if registration is allowed.
        </p>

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
        aria-label={label}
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
