import { useState } from 'react';
import AuthPanel from './AuthPanel';
import type { CreateUserPayload, IdentityField, ProviderType } from '../../types/auth-module.types';

interface Props {
  onClose: () => void;
  onSave: (payload: CreateUserPayload) => Promise<void>;
  fields?: IdentityField[];
}

export default function AddUserModal({ onClose, onSave, fields = [] }: Props) {
  const [fullName, setFullName] = useState('');
  const [username, setUsername] = useState('');
  const [email, setEmail] = useState('');
  const [phone, setPhone] = useState('');
  const [password, setPassword] = useState('');
  const [provider, setProvider] = useState<ProviderType>('email');
  const [verified, setVerified] = useState(false);
  const [active, setActive] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [rawMetadata, setRawMetadata] = useState<Record<string, string>>({});

  async function handleSave() {
    if (!fullName.trim()) { setError('Full name is required'); return; }
    const metadata: Record<string, string | number | boolean> = {};
    for (const field of fields) {
      const raw = rawMetadata[field.key]?.trim() ?? '';
      if (!raw) {
        if (field.required && field.default_value === undefined) { setError(`${field.key} is required`); return; }
        continue;
      }
      if (field.type === 'number') {
        const value = Number(raw);
        if (!Number.isFinite(value)) { setError(`${field.key} must be a number`); return; }
        metadata[field.key] = value;
      } else if (field.type === 'boolean') {
        metadata[field.key] = raw === 'true';
      } else {
        metadata[field.key] = raw;
      }
    }
    setSaving(true);
    setError(null);
    try {
      await onSave({
        full_name: fullName.trim(),
        username: username.trim() || undefined,
        email: email.trim() || null,
        phone: phone.trim() || null,
        password: password.trim() || null,
        provider,
        verified,
        active,
        metadata,
      });
      onClose();
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : 'Failed to create user');
    } finally {
      setSaving(false);
    }
  }

  return (
    <AuthPanel title="Add User" onClose={onClose} maxWidth={520}>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>

        {error && (
          <div style={{ padding: '10px 14px', borderRadius: 'var(--radius-md)', backgroundColor: 'rgba(220,38,38,0.08)', border: '1px solid rgba(220,38,38,0.2)', fontSize: 'var(--text-sm)', color: 'var(--error)' }}>
            {error}
          </div>
        )}

        {/* Full Name */}
        <Field label="Full Name *">
          <input
            type="text"
            placeholder="Jane Doe"
            value={fullName}
            onChange={(e) => setFullName(e.target.value)}
            style={inputStyle}
            autoFocus
          />
        </Field>

        {/* Username */}
        <Field label={<>Username <OptTag /></>}>
          <input
            type="text"
            placeholder="janedoe"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            style={inputStyle}
          />
        </Field>

        {/* Two columns: email + phone */}
        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12 }}>
          <Field label={<>Email <OptTag /></>}>
            <input
              type="email"
              placeholder="jane@example.com"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              style={inputStyle}
            />
          </Field>
          <Field label={<>Phone <OptTag /></>}>
            <input
              type="tel"
              placeholder="+254700000000"
              value={phone}
              onChange={(e) => setPhone(e.target.value)}
              style={inputStyle}
            />
          </Field>
        </div>

        {/* Password */}
        <Field label={<>Password <OptTag /></>}>
          <input
            type="password"
            placeholder="Leave blank for OAuth users"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            style={inputStyle}
            autoComplete="new-password"
          />
        </Field>

        {/* Provider */}
        <Field label="Provider">
          <select
            value={provider}
            onChange={(e) => setProvider(e.target.value as ProviderType)}
            style={inputStyle}
          >
            <option value="email">Email & Password</option>
            <option value="google">Google</option>
            <option value="facebook">Facebook</option>
            <option value="phone">Phone (OTP)</option>
          </select>
        </Field>

        {/* Verified + Active toggles */}
        {fields.length > 0 && <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
          <strong>Custom profile fields</strong>
          {fields.map(field => <Field key={field.key} label={`${field.key}${field.required ? ' *' : ''}`}>
            {field.type === 'boolean' ? <select aria-label={field.key} value={rawMetadata[field.key] ?? ''} onChange={e => setRawMetadata(current => ({ ...current, [field.key]: e.target.value }))} style={inputStyle}><option value="">Use default</option><option value="true">Yes</option><option value="false">No</option></select>
              : <input aria-label={field.key} type={field.type === 'number' ? 'number' : 'text'} maxLength={field.type === 'string' ? field.max_length : undefined} value={rawMetadata[field.key] ?? ''} onChange={e => setRawMetadata(current => ({ ...current, [field.key]: e.target.value }))} style={inputStyle} />}
          </Field>)}
        </div>}

        {/* Verified + Active toggles */}
        <div style={{ display: 'flex', flexDirection: 'column', gap: 12, paddingTop: 4 }}>
          <ToggleRow label="Mark as Verified" checked={verified} onChange={setVerified} />
          <ToggleRow label="Account Active" checked={active} onChange={setActive} />
        </div>

        {/* Actions */}
        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8, paddingTop: 4 }}>
          <button onClick={onClose} style={cancelBtn}>Cancel</button>
          <button onClick={handleSave} disabled={saving} style={saveBtn}>
            {saving ? 'Creating…' : 'Create User'}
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

function OptTag() {
  return <span style={{ color: 'var(--text-tertiary)', fontWeight: 400 }}>(optional)</span>;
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
