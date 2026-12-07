import { useState } from 'react';
import AuthPanel from './AuthPanel';
import type { AuthIntegration, UpsertHormuudPayload } from '../../types/auth-module.types';
import { integrationVerification, NIL_UUID, VERIFICATION_TEXT } from './integrationStatus';

interface Props {
  integration: AuthIntegration | null;
  onClose: () => void;
  onSave: (payload: UpsertHormuudPayload) => Promise<void>;
  /** Re-checks stored credentials against the Hormuud token endpoint (no SMS). */
  onVerify?: () => Promise<AuthIntegration>;
}

const SENDER_ID_PATTERN = /^[A-Za-z0-9 ]{1,11}$/;
export const VERIFICATION_FAILED_PREFIX = 'provider credentials could not be verified';

export default function HormuudIntegrationModal({ integration, onClose, onSave, onVerify }: Props) {
  const cfg = (integration?.config ?? {}) as Record<string, string | number>;
  const isConfigured = integration !== null && integration.id !== NIL_UUID;

  const [username, setUsername] = useState((cfg['username'] as string) ?? '');
  const [password, setPassword] = useState('');
  const [senderId, setSenderId] = useState((cfg['sender_id'] as string) ?? '');
  const [defaultValidity, setDefaultValidity] = useState<number>((cfg['validity'] as number) ?? 3600);
  const [authType, setAuthType] = useState<'bearer_token' | 'basic_auth'>(
    (cfg['auth_type'] as 'bearer_token' | 'basic_auth') ?? 'bearer_token'
  );
  const [enabled, setEnabled] = useState(integration?.enabled ?? false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [savedDisabled, setSavedDisabled] = useState(false);
  const [verification, setVerification] = useState(() => integrationVerification(integration));
  const [verifying, setVerifying] = useState(false);
  const [verifyError, setVerifyError] = useState<string | null>(null);

  async function handleSave() {
    setError(null);
    setSavedDisabled(false);
    if (!username.trim()) { setError('Username is required'); return; }
    if (!isConfigured && password === '') { setError('Password is required'); return; }
    const sender = senderId.trim();
    if (sender && !SENDER_ID_PATTERN.test(sender)) {
      setError('Sender ID must be 1–11 letters, digits or spaces.');
      return;
    }
    setSaving(true);
    try {
      await onSave({
        username: username.trim(),
        password, // sent exactly as typed; empty keeps the stored password
        sender_id: sender || undefined,
        default_validity: defaultValidity > 0 ? defaultValidity : 3600,
        auth_type: authType,
        enabled,
      });
      onClose();
    } catch (e: unknown) {
      const message = e instanceof Error ? e.message : 'Failed to save';
      setError(message);
      if (enabled && message.toLowerCase().startsWith(VERIFICATION_FAILED_PREFIX)) {
        // The server stored the configuration but kept it disabled.
        setEnabled(false);
        setSavedDisabled(true);
      }
    } finally {
      setSaving(false);
    }
  }

  async function handleVerify() {
    if (!onVerify) return;
    setVerifying(true);
    setVerifyError(null);
    try {
      setVerification(integrationVerification(await onVerify()));
    } catch (e: unknown) {
      setVerifyError(e instanceof Error ? e.message : 'Verification failed');
    } finally {
      setVerifying(false);
    }
  }

  const verifiedOK = verification.state === 'verified';

  return (
    <AuthPanel title="Hormuud SMS — SMS Service" onClose={onClose} maxWidth={520}>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>

        <Notice color="var(--status-info-fg)" bg="var(--status-info-bg)" border="var(--status-info-border)">
          Enabling checks these credentials with Hormuud before saving; no SMS is sent. If the check fails, the settings are saved disabled.
          Sending also needs a Hormuud credit account with an active package and a tariff (SMS Services → Hormuud prepaid credit).
        </Notice>

        {error && (
          <Notice role="alert" color="var(--status-danger-fg)" bg="var(--status-danger-bg)" border="var(--status-danger-border)">
            {error}
            {savedDisabled && <div style={{ marginTop: 4 }}>The settings were saved with the integration disabled. Fix the credentials and enable it again.</div>}
          </Notice>
        )}

        {/* Username */}
        <Field label="Username">
          <input
            type="text"
            placeholder="Hormuud gateway username"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            style={inputStyle}
            autoComplete="username"
          />
        </Field>

        {/* Password */}
        <Field label="Password">
          <input
            type="password"
            placeholder={isConfigured ? 'Leave empty to keep the current password' : 'Hormuud gateway password'}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            style={inputStyle}
            autoComplete="new-password"
          />
          <Hint>{isConfigured ? 'Leave empty to keep the current password. ' : ''}Encrypted server-side. Never exposed to clients.</Hint>
        </Field>

        {/* Sender ID */}
        <Field label={<>Sender ID <OptionalTag /></>}>
          <input
            type="text"
            placeholder="e.g. SUPERSO"
            value={senderId}
            onChange={(e) => setSenderId(e.target.value)}
            style={inputStyle}
          />
          <Hint>Up to 11 letters, digits or spaces, shown to SMS recipients.</Hint>
        </Field>

        {/* Default Validity */}
        <Field label="Default Validity (seconds)">
          <input
            type="number"
            min={60}
            max={86400}
            value={defaultValidity}
            onChange={(e) => setDefaultValidity(parseInt(e.target.value) || 3600)}
            style={inputStyle}
          />
          <Hint>Message TTL — how long the gateway will attempt delivery. Default: 3600 (1 hour).</Hint>
        </Field>

        {/* Authentication Type */}
        <Field label="Authentication">
          <select
            value={authType}
            onChange={(e) => setAuthType(e.target.value as 'bearer_token' | 'basic_auth')}
            style={{ ...inputStyle, appearance: 'none' }}
          >
            <option value="bearer_token">Bearer Token</option>
            <option value="basic_auth">Basic Auth</option>
          </select>
          <Hint>Bearer Token (recommended): exchanges username/password for a short-lived token and can be verified without sending. Basic Auth: sends credentials with each request and cannot be verified without sending an SMS.</Hint>
        </Field>

        {isConfigured && onVerify && (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 12, flexWrap: 'wrap' }}>
              <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-primary)' }}>Credential check</span>
              <button type="button" onClick={handleVerify} disabled={verifying} style={cancelBtn}>
                {verifying ? 'Verifying…' : 'Verify credentials'}
              </button>
            </div>
            <Hint>Checks the saved credentials with Hormuud's token endpoint. No SMS is sent. Save changes first to verify new values.</Hint>
            <div role="status">
              {verifyError ? (
                <Notice color="var(--status-danger-fg)" bg="var(--status-danger-bg)" border="var(--status-danger-border)">{verifyError}</Notice>
              ) : verification.state ? (
                <Notice
                  color={verifiedOK ? 'var(--status-success-fg)' : 'var(--status-warning-fg)'}
                  bg={verifiedOK ? 'var(--status-success-bg)' : 'var(--status-warning-bg)'}
                  border={verifiedOK ? 'var(--status-success-border)' : 'var(--status-warning-border)'}>
                  {VERIFICATION_TEXT[verification.state]}
                  {verification.at && <> Checked {verification.at.toLocaleString()}.</>}
                </Notice>
              ) : (
                <Hint>Not checked yet.</Hint>
              )}
            </div>
          </div>
        )}

        {/* Enabled */}
        <ToggleRow label="Enable Integration" checked={enabled} onChange={setEnabled} />

        {/* Actions */}
        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8, paddingTop: 4 }}>
          <button onClick={onClose} style={cancelBtn}>Cancel</button>
          <button onClick={handleSave} disabled={saving} style={saveBtn}>
            {saving ? 'Saving…' : 'Save'}
          </button>
        </div>
      </div>
    </AuthPanel>
  );
}

function Field({ label, children }: { label: React.ReactNode; children: React.ReactNode }) {
  return (
    <div>
      <label style={labelStyle}>{label}</label>
      {children}
    </div>
  );
}

function Hint({ children }: { children: React.ReactNode }) {
  return <p style={{ margin: '4px 0 0', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>{children}</p>;
}

function OptionalTag() {
  return <span style={{ color: 'var(--text-tertiary)', fontWeight: 400 }}>(optional)</span>;
}

function Notice({ color, bg, border, role, children }: { color: string; bg: string; border: string; role?: 'alert'; children: React.ReactNode }) {
  return (
    <div role={role} style={{ padding: '10px 14px', borderRadius: 'var(--radius-md)', backgroundColor: bg, border: `1px solid ${border}`, fontSize: 'var(--text-xs)', color }}>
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
