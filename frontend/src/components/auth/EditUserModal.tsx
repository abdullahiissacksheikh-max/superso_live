import { useState } from 'react';
import type { FormEvent } from 'react';
import AuthPanel from './AuthPanel';
import { authUserService } from '../../services/auth-module.service';
import type { AuthUser, UpdateUserProfilePayload } from '../../types/auth-module.types';

const FIELDS = ['full_name', 'username', 'email', 'phone', 'country', 'timezone'] as const;
type Field = (typeof FIELDS)[number];

const LABELS: Record<Field, string> = {
  full_name: 'Full name',
  username: 'Username',
  email: 'Email',
  phone: 'Phone number',
  country: 'Country',
  timezone: 'Timezone',
};

const HINTS: Partial<Record<Field, string>> = {
  username: 'Letters, digits, dot, dash or underscore (up to 64).',
  email: 'A new email is saved as unverified and follows its own verification.',
  phone: 'International format, for example +252612345678. A new number is saved as unverified.',
  timezone: 'IANA name, for example Africa/Mogadishu.',
};

/** Client-side checks mirroring the server; the server stays authoritative. */
export function validateProfileForm(values: Record<Field, string>): Partial<Record<Field, string>> {
  const errors: Partial<Record<Field, string>> = {};
  if (values.full_name.length > 200) errors.full_name = 'Full name must be at most 200 characters.';
  if (values.username && !/^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$/.test(values.username)) errors.username = HINTS.username;
  if (values.email && !/^[^\s@]+@[^\s@]+$/.test(values.email)) errors.email = 'Enter a valid email address.';
  if (values.phone && !/^\+[1-9][\d\s().-]{6,20}$/.test(values.phone)) errors.phone = 'Use international format starting with +.';
  if (values.timezone && !/^[A-Za-z][A-Za-z0-9_+-]*(\/[A-Za-z0-9_+-]+)*$/.test(values.timezone)) errors.timezone = HINTS.timezone;
  return errors;
}

/** Only the fields that changed are sent; "" clears an optional field. */
export function profileChanges(user: AuthUser, values: Record<Field, string>): UpdateUserProfilePayload {
  const out: UpdateUserProfilePayload = {};
  for (const f of FIELDS) {
    const before = (user[f] ?? '') as string;
    const after = values[f].trim();
    if (after !== before) out[f] = after;
  }
  return out;
}

export default function EditUserModal({ projectId, user, onClose, onSaved }: {
  projectId: string;
  user: AuthUser;
  onClose: () => void;
  onSaved: (user: AuthUser) => void;
}) {
  const [values, setValues] = useState<Record<Field, string>>(() => {
    const v = {} as Record<Field, string>;
    for (const f of FIELDS) v[f] = (user[f] ?? '') as string;
    return v;
  });
  const [errors, setErrors] = useState<Partial<Record<Field, string>>>({});
  const [serverError, setServerError] = useState('');
  const [saving, setSaving] = useState(false);
  const signInField: Field | null = user.provider === 'phone' ? 'phone' : user.provider === 'email' ? 'email' : null;

  async function submit(e: FormEvent) {
    e.preventDefault();
    setServerError('');
    // Only changed fields are checked and sent: stored legacy values (for
    // example a national-format phone) never block editing other fields.
    const changes = profileChanges(user, values);
    const all = validateProfileForm(values);
    const found: Partial<Record<Field, string>> = {};
    for (const f of Object.keys(changes) as Field[]) if (all[f]) found[f] = all[f];
    if (signInField && user[signInField] && changes[signInField] === '') found[signInField] = `This account signs in with its ${LABELS[signInField].toLowerCase()}; it cannot be removed.`;
    setErrors(found);
    if (Object.keys(found).length > 0) return;
    if (Object.keys(changes).length === 0) { onClose(); return; }
    setSaving(true);
    try {
      onSaved(await authUserService.updateProfile(projectId, user.id, changes));
    } catch (err) {
      setServerError(err instanceof Error ? err.message : 'Could not save the profile.');
      setSaving(false);
    }
  }

  return (
    <AuthPanel title="Edit user" onClose={onClose} maxWidth={560}>
      <form onSubmit={submit} noValidate style={{ display: 'grid', gap: 14 }} aria-label="Edit user profile">
        <p style={{ margin: 0, fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>
          IDs, sign-in provider, verification status and security data cannot be edited here. Custom fields are edited in the
          user's Custom fields section.
        </p>
        {FIELDS.map((f) => (
          <div key={f}>
            <label htmlFor={`edit-${f}`} style={{ display: 'block', fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)', color: 'var(--text-secondary)', marginBottom: 6 }}>
              {LABELS[f]}{f === signInField ? ' (sign-in identity)' : ''}
            </label>
            <input
              id={`edit-${f}`}
              value={values[f]}
              onChange={(e) => setValues({ ...values, [f]: e.target.value })}
              type={f === 'email' ? 'email' : f === 'phone' ? 'tel' : 'text'}
              aria-invalid={Boolean(errors[f])}
              aria-describedby={errors[f] || HINTS[f] ? `edit-${f}-note` : undefined}
              style={{
                width: '100%', boxSizing: 'border-box', height: 36, padding: '0 10px', borderRadius: 'var(--radius-md)',
                border: `1px solid ${errors[f] ? 'var(--error)' : 'var(--border-default)'}`,
                backgroundColor: 'var(--bg-secondary)', color: 'var(--text-primary)', fontSize: 'var(--text-sm)',
              }}
            />
            {(errors[f] || HINTS[f]) && (
              <p id={`edit-${f}-note`} style={{ margin: '4px 0 0', fontSize: 'var(--text-xs)', color: errors[f] ? 'var(--error)' : 'var(--text-tertiary)' }}>
                {errors[f] ?? HINTS[f]}
              </p>
            )}
          </div>
        ))}
        {serverError && (
          <div role="alert" style={{ padding: '10px 12px', borderRadius: 'var(--radius-md)', backgroundColor: 'rgba(220,38,38,0.08)', border: '1px solid rgba(220,38,38,0.2)', color: 'var(--error)', fontSize: 'var(--text-sm)' }}>
            {serverError}
          </div>
        )}
        <div style={{ display: 'flex', gap: 8, justifyContent: 'flex-end' }}>
          <button type="button" onClick={onClose} disabled={saving}
            style={{ height: 34, padding: '0 14px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', backgroundColor: 'transparent', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', cursor: 'pointer' }}>
            Cancel
          </button>
          <button type="submit" disabled={saving}
            style={{ height: 34, padding: '0 16px', borderRadius: 'var(--radius-md)', border: 'none', backgroundColor: 'var(--accent)', color: 'var(--text-on-accent)', fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', cursor: saving ? 'wait' : 'pointer' }}>
            {saving ? 'Saving…' : 'Save changes'}
          </button>
        </div>
      </form>
    </AuthPanel>
  );
}
