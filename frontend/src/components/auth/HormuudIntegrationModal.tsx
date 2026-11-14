import { useState } from 'react';
import AuthPanel from './AuthPanel';
import type { AuthIntegration, UpsertHormuudPayload } from '../../types/auth-module.types';

interface Props {
  integration: AuthIntegration | null;
  onClose: () => void;
  onSave: (payload: UpsertHormuudPayload) => Promise<void>;
}

const NIL_UUID = '00000000-0000-0000-0000-000000000000';

export default function HormuudIntegrationModal({ integration, onClose, onSave }: Props) {
  const cfg = (integration?.config ?? {}) as Record<string, string | number>;
  const isConfigured = integration !== null && integration.id !== NIL_UUID;

  const [username, setUsername] = useState((cfg['username'] as string) ?? '');
  const [password, setPassword] = useState('');
  const [senderId, setSenderId] = useState((cfg['sender_id'] as string) ?? '');
  const [defaultValidity, setDefaultValidity] = useState<number>((cfg['validity'] as number) ?? 3600);
  const [authType, setAuthType] = useState<'bearer_token' | 'basic_auth'>(
    (cfg['auth_type'] as 'bearer_token' | 'basic_auth') ?? 'bearer_token'
  );
  const [enabled, setEnabled] = useState(integration?.enabled ?? true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function handleSave() {
    if (!username.trim()) { setError('Username is required'); return; }
    if (!password.trim()) { setError('Password is required'); return; }
    setSaving(true);
    setError(null);
    try {
      await onSave({
        username: username.trim(),
        password: password.trim(),
        sender_id: senderId.trim() || undefined,
        default_validity: defaultValidity > 0 ? defaultValidity : 3600,
        auth_type: authType,
        enabled,
      });
      onClose();
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : 'Failed to save');
    } finally {
      setSaving(false);
    }
  }

  return (
    <AuthPanel title="Hormuud SMS — SMS Service" onClose={onClose} maxWidth={520}>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>

        {isConfigured && (
          <Notice color="#ca8a04" bg="rgba(234,179,8,0.08)" border="rgba(234,179,8,0.2)">
            Password is not shown for security. Enter it again to update.
          </Notice>
        )}

        {error && (
          <Notice color="var(--error)" bg="rgba(220,38,38,0.08)" border="rgba(220,38,38,0.2)">
            {error}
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
            placeholder={isConfigured ? '••••••••••••••••' : 'Hormuud gateway password'}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            style={inputStyle}
            autoComplete="new-password"
          />
          <Hint>Encrypted server-side. Never exposed to clients.</Hint>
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
          <Hint>Alphanumeric sender ID shown to SMS recipients.</Hint>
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
          <Hint>Bearer Token: exchanges username/password for a short-lived token. Basic Auth: sends credentials directly per request.</Hint>
        </Field>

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
