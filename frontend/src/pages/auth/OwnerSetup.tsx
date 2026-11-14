import { useEffect, useRef, useState, type FormEvent } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import Input from '../../components/ui/Input';
import Button from '../../components/ui/Button';
import api from '../../services/api';

const fields = [
  ['full_name', 'Full Name', 'text', 'name'],
  ['username', 'Username', 'text', 'username'],
  ['email', 'Email', 'email', 'email'],
  ['phone', 'Phone', 'tel', 'tel'],
  ['password', 'Password', 'password', 'new-password'],
  ['confirm_password', 'Confirm Password', 'password', 'new-password'],
  ['setup_code', 'Owner setup code', 'password', 'off'],
] as const;

export default function OwnerSetup() {
  const [available, setAvailable] = useState<boolean | null>(null);
  const [reason, setReason] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const submitting = useRef(false);
  const navigate = useNavigate();

  useEffect(() => {
    const controller = new AbortController();
    api.get<{ data: { available: boolean; reason?: string } }>('/admin/setup', { signal: controller.signal })
      .then(({ data }) => { setAvailable(data.data.available); setReason(data.data.reason ?? ''); })
      .catch(() => { if (!controller.signal.aborted) setError('Could not check setup availability. Reload to retry.'); });
    return () => controller.abort();
  }, []);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!available || submitting.current) return;
    const form = event.currentTarget;
    const values = Object.fromEntries(new FormData(form));
    if (values.password !== values.confirm_password) {
      setError('Passwords must match.');
      return;
    }
    submitting.current = true;
    setBusy(true);
    setError('');
    try {
      await api.post('/admin/setup', values);
      form.reset();
      navigate('/login', { replace: true });
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Setup could not be completed.');
    } finally {
      submitting.current = false;
      setBusy(false);
    }
  }

  return (
    <div className="ss-card" style={{ width: '100%', maxWidth: 460, padding: 'clamp(22px, 4vw, 32px)' }}>
      <h1 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', letterSpacing: '-0.025em', color: 'var(--text-primary)', margin: '0 0 8px' }}>
        Set up Super Admin
      </h1>
      {error && (
        <p role="alert" style={{
          padding: '10px 14px',
          borderRadius: 'var(--radius-md)',
          backgroundColor: 'var(--status-danger-bg)',
          border: '1px solid var(--status-danger-border)',
          color: 'var(--status-danger-fg)',
          fontSize: 'var(--text-sm)',
          margin: '12px 0',
        }}>
          {error}
        </p>
      )}
      {available === null && !error && (
        <p role="status" style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', margin: '12px 0 18px' }}>
          Checking setup availability…
        </p>
      )}
      {available === false && (
        <p style={{
          fontSize: 'var(--text-sm)',
          color: 'var(--text-secondary)',
          lineHeight: 1.6,
          padding: '12px 14px',
          borderRadius: 'var(--radius-md)',
          backgroundColor: 'var(--bg-subtle)',
          border: '1px solid var(--border-subtle)',
          margin: '12px 0 18px',
        }}>
          {reason === 'complete'
            ? 'Setup is already complete. Sign in with your existing account.'
            : reason === 'not_configured'
              ? 'Setup is unavailable. The platform operator must configure the owner setup proof before first use.'
              : 'Setup is unavailable. Sign in with an existing account.'}
        </p>
      )}
      {available && (
        <form onSubmit={submit} method="post" style={{ display: 'grid', gap: 14, marginBlock: 18 }}>
          {fields.map(([name, label, type, autoComplete]) =>
            <Input key={name} name={name} label={label} type={type} autoComplete={autoComplete} required disabled={busy} />
          )}
          <Button type="submit" disabled={busy} fullWidth>{busy ? 'Creating…' : 'Create Super Admin'}</Button>
        </form>
      )}
      <div style={{ marginTop: 14, paddingTop: 14, borderTop: '1px solid var(--border-subtle)' }}>
        <Link to="/login" style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--accent-primary)' }}>
          Back to sign in
        </Link>
      </div>
    </div>
  );
}
