import { useEffect, useRef, useState, type FormEvent } from 'react';
import { createRoot } from 'react-dom/client';
import { BrowserRouter, Link, Navigate, Route, Routes, useNavigate } from 'react-router-dom';
import OwnerSetup from '../src/pages/auth/OwnerSetup';
import Input from '../src/components/ui/Input';
import Button from '../src/components/ui/Button';
import { authService } from '../src/services/auth.service';
import type { Admin } from '../src/types/admin.types';
import '../src/theme/index.css';
import './owner.css';

function owner(a: Admin | null): a is Admin {
  return !!a && typeof a.id === 'string' && a.id.length > 0 && a.role === 'super_admin'
    && a.status === 'active' && a.must_change_password === false && a.deactivated_at === null;
}

function SignIn() {
  const navigate = useNavigate();
  const pending = useRef(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState(false);
  const [unverified, setUnverified] = useState(false);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (pending.current) return;
    const form = event.currentTarget;
    const data = new FormData(form);
    pending.current = true;
    setBusy(true);
    setError(false);
    try {
      // Never store the returned token. The next view verifies the HttpOnly session.
      const result = await authService.login({ email: String(data.get('email')), password: String(data.get('password')) });
      form.reset();
      const session = await authService.session();
      if (!owner(result.admin) || !owner(session) || session.id !== result.admin.id) {
        setUnverified(true);
        return;
      }
      navigate('/admin', { replace: true });
    } catch {
      setError(true);
    } finally {
      pending.current = false;
      setBusy(false);
    }
  }
  return <section className="ss-card panel">
    <h1>Owner sign in</h1>
    {unverified ? <>
      <p role="alert">Could not confirm owner access. Sign out before retrying.</p>
      <SignOut />
    </> :
    <form method="post" onSubmit={submit}>
      <Input name="email" type="email" label="Email" autoComplete="username" disabled={busy} required />
      <Input name="password" type="password" label="Password" autoComplete="current-password" disabled={busy} required />
      {error && <p role="alert">Sign in failed. Check your details and try again.</p>}
      <Button type="submit" disabled={busy} fullWidth>{busy ? 'Signing in…' : 'Sign in'}</Button>
    </form>}
  </section>;
}

function SignOut() {
  const navigate = useNavigate();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState(false);
  async function logout() {
    setBusy(true);
    setError(false);
    try {
      await authService.logout();
      if (await authService.session() !== null) throw new Error();
      navigate('/login', { replace: true });
    } catch {
      setError(true);
    } finally {
      setBusy(false);
    }
  }
  return <>
    {error && <p role="alert">Could not confirm sign out. Please retry.</p>}
    <Button type="button" onClick={logout} disabled={busy}>Sign out</Button>
  </>;
}

type Status = 'checking' | 'anonymous' | 'denied' | 'verified' | 'unavailable';

function Gate({ login = false }: { login?: boolean }) {
  const [status, setStatus] = useState<Status>('checking');
  useEffect(() => {
    let stale = false;
    async function check(): Promise<Status> {
      const session = await authService.session();
      if (!session) return 'anonymous';
      if (!owner(session)) return 'denied';
      const profile = await authService.me();
      return owner(profile) && profile.id === session.id ? 'verified' : 'denied';
    }
    void check().then(next => { if (!stale) setStatus(next); })
      .catch(() => { if (!stale) setStatus('unavailable'); });
    return () => { stale = true; };
  }, []);
  if (status === 'checking') return <p role="status">Checking session…</p>;
  if (status === 'anonymous') return login ? <SignIn /> : <Navigate to="/login" replace />;
  if (status === 'verified' && login) return <Navigate to="/admin" replace />;
  return <section className="ss-card panel">
    {status === 'verified' ? <>
      <h1>Owner home</h1>
      <p>Signed in as <strong data-testid="owner-role">super_admin</strong>.</p>
      <p>Your session is active. The dashboard and project services remain unavailable.</p>
    </> : <>
      <h1>Owner access unavailable</h1>
      <p role="alert">{status === 'denied' ? 'An active super admin account is required.' : 'Could not verify your session.'}</p>
      <a href="/login">Retry</a>
    </>}
    <SignOut />
  </section>;
}

// A restored browser history snapshot cannot prove an active session.
window.addEventListener('pageshow', event => {
  if (event.persisted) window.location.reload();
});

createRoot(document.getElementById('root')!).render(
  <BrowserRouter>
    <main className="owner-shell">
      <Link className="brand" to="/">Superso <span>Limited service</span></Link>
      <Routes>
        <Route path="/" element={<section className="ss-card panel">
          <h1>Superso</h1>
          <p>Limited service is active. Only owner account access is available.</p>
          <Link to="/login">Owner sign in</Link>
        </section>} />
        <Route path="/admin/setup" element={<OwnerSetup />} />
        <Route path="/login" element={<Gate key="login" login />} />
        <Route path="/admin" element={<Gate key="home" />} />
        <Route path="*" element={<p>Page unavailable</p>} />
      </Routes>
    </main>
  </BrowserRouter>,
);
