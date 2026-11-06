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
    <div style={{ width: '100%', maxWidth: 420 }}>
      <h1>Set up Super Admin</h1>
      {error && <p role="alert">{error}</p>}
      {available === null && !error && <p role="status">Checking setup availability…</p>}
      {available === false && <p>{reason === 'complete' ? 'Setup is already complete. Sign in with your existing account.' : reason === 'not_configured' ? 'Setup is unavailable. The platform operator must configure the owner setup proof before first use.' : 'Setup is unavailable. Sign in with an existing account.'}</p>}
      {available && (
        <form onSubmit={submit} method="post" style={{ display: 'grid', gap: 16, marginBlock: 20 }}>
          {fields.map(([name, label, type, autoComplete]) =>
            <Input key={name} name={name} label={label} type={type} autoComplete={autoComplete} required disabled={busy} />
          )}
          <Button type="submit" disabled={busy}>{busy ? 'Creating…' : 'Create Super Admin'}</Button>
        </form>
      )}
      <Link to="/login">Back to sign in</Link>
    </div>
  );
}
