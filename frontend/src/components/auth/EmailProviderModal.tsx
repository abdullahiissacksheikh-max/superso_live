import { useState } from 'react';
import AuthPanel from './AuthPanel';
import type { AuthIntegration, AuthProvider, UpsertEmailProviderPayload } from '../../types/auth-module.types';

interface Props {
  provider: AuthProvider | null;
  integrations: AuthIntegration[]; // resend email integrations only
  onClose: () => void;
  onSave: (payload: UpsertEmailProviderPayload) => Promise<void>;
}

export default function EmailProviderModal({ provider, integrations, onClose, onSave }: Props) {
  const cfg = provider?.config ?? {};

  const [isEnabled, setIsEnabled] = useState(provider?.is_enabled ?? false);
  const [integrationId, setIntegrationId] = useState(provider?.integration_id ?? '');
  const [requireVerification, setRequireVerification] = useState(
    (cfg['require_email_verification'] as boolean) ?? true,
  );
  const [allowRegistration, setAllowRegistration] = useState(
    (cfg['allow_registration'] as boolean) ?? true,
  );
  const [allowLogin, setAllowLogin] = useState(
    (cfg['allow_login'] as boolean) ?? true,
  );
  const [minLength, setMinLength] = useState((cfg['min_password_length'] as number) ?? 8);
  const [policy, setPolicy] = useState<'standard' | 'strong'>(
    (cfg['password_policy'] as 'standard' | 'strong') ?? 'standard',
  );
  const [allowReset, setAllowReset] = useState((cfg['allow_password_reset'] as boolean) ?? true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function handleSave() {
    setSaving(true);
    setError(null);
    try {
      await onSave({
        is_enabled: isEnabled,
        integration_id: integrationId || null,
        require_email_verification: requireVerification,
        allow_registration: allowRegistration,
        allow_login: allowLogin,
        min_password_length: minLength,
        password_policy: policy,
        allow_password_reset: allowReset,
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
    <AuthPanel title="Email & Password" onClose={onClose} maxWidth={520}>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 20 }}>

        {error && (
          <Notice color="var(--error)" bg="rgba(220,38,38,0.08)" border="rgba(220,38,38,0.2)">
            {error}
          </Notice>
        )}

        {/* Enable toggle */}
        <ToggleRow label="Enable Email Login" checked={isEnabled} onChange={setIsEnabled} />

        {/* Registration / Login toggles */}
        <ToggleRow label="Allow Registration" checked={allowRegistration} onChange={setAllowRegistration} />
        <ToggleRow label="Allow Login" checked={allowLogin} onChange={setAllowLogin} />
        <ToggleRow label="Require Email Verification" checked={requireVerification} onChange={setRequireVerification} />
        <ToggleRow label="Allow Password Reset" checked={allowReset} onChange={setAllowReset} />

        {/* Min password length */}
        <div>
          <label style={labelStyle}>Minimum Password Length</label>
          <input
            type="number"
            min={6} max={128}
            value={minLength}
            onChange={(e) => setMinLength(parseInt(e.target.value, 10) || 8)}
            style={inputStyle}
          />
        </div>

        {/* Password policy */}
        <div>
          <label style={labelStyle}>Password Policy</label>
          <select value={policy} onChange={(e) => setPolicy(e.target.value as 'standard' | 'strong')} style={inputStyle}>
            <option value="standard">Standard (letters + numbers)</option>
            <option value="strong">Strong (uppercase, lowercase, numbers, symbols)</option>
          </select>
        </div>

        {/* Email integration (for verification/reset emails) */}
        <div>
          <label style={labelStyle}>Email Integration (Resend)</label>
          {enabledIntegrations.length === 0 ? (
            <div style={{
              padding: '10px 12px', borderRadius: 'var(--radius-md)',
              border: '1px dashed var(--border-default)', backgroundColor: 'var(--bg-tertiary)',
              fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)',
            }}>
              No enabled Resend integrations. Configure one in the Integrations tab.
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
                  Resend ({(i.config as Record<string, string>)['from_email'] ?? i.id})
                </option>
              ))}
            </select>
          )}
          <p style={{ margin: '4px 0 0', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
            Used for sending verification and password reset emails.
          </p>
        </div>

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
