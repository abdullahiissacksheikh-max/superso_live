import { ownerProjects } from '../../ownerProjects';
import { defaultWebsiteSettings } from '../../services/websiteSettings';
import { useEffect, useRef, useState, type FormEvent, type ReactNode } from 'react';
import { Link, NavLink, Outlet, useNavigate, useParams } from 'react-router-dom';
import Button from '../../components/ui/Button';
import Input from '../../components/ui/Input';
import { useAuth } from '../../store/authStore';
import { useTheme } from '../../theme/ThemeContext';
import { developerAccessService as service, type DeveloperAudit, type DeveloperPage, type DeveloperProfile, type DeveloperStats } from '../../services/developer-access.service';
import type { Admin, RegisterPayload } from '../../types/admin.types';
import DeveloperLoginControl from './DeveloperLoginControl';
import './admin-access.css';

const message = (error: unknown) => error instanceof Error ? error.message : 'Request failed. Please try again.';
const date = (value?: string | null) => value ? new Date(value).toLocaleString() : 'Not available';
const status = (developer: Admin) => developer.deactivated_at ? 'Deactivated' : developer.status === 'active' ? 'Enabled' : developer.status === 'banned' ? 'Banned' : 'Disabled';
function Notice({ children, error = false }: { children: ReactNode; error?: boolean }) {
  return <p role={error ? 'alert' : 'status'} className={`admin-notice ${error ? 'is-error' : ''}`}>{children}</p>;
}
export default function AdminArea() {
  const { admin, logout } = useAuth();
  const [logoutError, setLogoutError] = useState(''); const [loggingOut, setLoggingOut] = useState(false);
  async function signOut() { if (loggingOut) return; setLoggingOut(true); setLogoutError(''); try { await logout(); } catch(e) { setLogoutError(message(e)); } finally { setLoggingOut(false); } }
  const { theme, toggleTheme } = useTheme();
  return <div className="admin-access">
    <header className="admin-top"><Link to="/admin" className="admin-brand">{defaultWebsiteSettings.name} <span>Admin</span></Link><div className="admin-actions"><span>{admin?.full_name}</span><Button variant="ghost" onClick={toggleTheme} aria-label={`Switch to ${theme === 'dark' ? 'light' : 'dark'} mode`}>Theme</Button><Button variant="ghost" isLoading={loggingOut} onClick={() => void signOut()}>Sign out</Button></div></header>
    {logoutError && <Notice error>{logoutError}</Notice>}<div className="admin-shell"><nav className="admin-nav" aria-label="Administration"><small>PLATFORM ACCESS</small><NavLink to="/admin" end>Overview</NavLink>{!ownerProjects && <><NavLink to="/admin/developers">Developers</NavLink><NavLink to="/admin/website-settings">Website Settings</NavLink></>}<Link to="/dashboard">Developer dashboard ↗</Link>{!ownerProjects && <Link to="/dashboard/change-password">Change password</Link>}</nav><main className="admin-main" id="admin-main"><Outlet /></main></div>
  </div>;
}
export function AdminOverview() {
  if (!ownerProjects) return <DeveloperOverview />;
  return <>
    <div className="admin-heading"><div><h1>Projects</h1><p>Signed in as the platform owner.</p></div>
      <Link className="admin-link-button" to="/dashboard">Manage projects</Link>
    </div>
    <section className="admin-panel"><h2>Owner access</h2>
      <p>Create, edit, archive and restore projects. Developer accounts, public APIs and project services remain disabled during rollout.</p>
    </section>
  </>;
}
function DeveloperOverview() {
  const [stats, setStats] = useState<DeveloperStats | null>(null);
  const [error, setError] = useState('');
  const [revision, refresh] = useState(0);
  useEffect(() => { let current = true; setError(''); service.stats().then(v => { if (current) setStats(v); }).catch(e => { if (current) setError(message(e)); }); return () => { current = false; }; }, [revision]);
  return <><div className="admin-heading"><div><h1>Developer access</h1><p>Manage who can build with {defaultWebsiteSettings.name}.</p></div><Link className="admin-link-button" to="/admin/developers/new">Create developer</Link></div>
    {error ? <><Notice error>{error}</Notice><Button variant="ghost" onClick={() => refresh(v => v + 1)}>Retry</Button></> : !stats ? <Notice>Loading developer counts…</Notice> : <div className="admin-metrics">{([['Total developers', stats.total], ['Enabled', stats.enabled], ['Disabled', stats.disabled], ['Created in last 30 days', stats.recently_created]] as const).map(([label, count]) => <article className="admin-panel" key={label}><p>{label}</p><strong>{count}</strong></article>)}</div>}
    <DeveloperLoginControl />
    <section className="admin-panel"><h2>Administrator controlled access</h2><p>Public registration is closed. Create developer accounts here, manage their profiles, and review account activity. Disabling or deactivating an account revokes its authenticated access.</p><Link to="/admin/developers">View developers →</Link></section>
  </>;
}
export function DeveloperList() {
  const [query, setQuery] = useState(''); const [filter, setFilter] = useState(''); const [page, setPage] = useState(1);
  const [data, setData] = useState<DeveloperPage | null>(null); const [error, setError] = useState(''); const [loading, setLoading] = useState(true); const [revision, refresh] = useState(0);
  useEffect(() => { let current = true; setLoading(true); setError(''); const timer = setTimeout(() => { service.list({ q: query, status: filter, page, page_size: 20 }).then(v => { if (current) setData(v); }).catch(e => { if (current) setError(message(e)); }).finally(() => { if (current) setLoading(false); }); }, 200); return () => { current = false; clearTimeout(timer); }; }, [query, filter, page, revision]);
  return <><div className="admin-heading"><div><h1>Developers</h1><p>Accounts with access to the Developer Dashboard.</p></div><Link className="admin-link-button" to="/admin/developers/new">Create developer</Link></div>
    <div className="admin-filters"><Input label="Search developers" type="search" placeholder="Name, username or email" value={query} onChange={e => { setQuery(e.target.value); setPage(1); }} /><label>Status<select value={filter} onChange={e => { setFilter(e.target.value); setPage(1); }}><option value="">All statuses</option><option value="active">Enabled</option><option value="inactive">Disabled</option><option value="banned">Banned</option><option value="deactivated">Deactivated</option></select></label></div>
    {error ? <><Notice error>{error}</Notice><Button variant="ghost" onClick={() => refresh(v => v + 1)}>Retry</Button></> : loading ? <Notice>Loading developers…</Notice> : !data?.developers?.length ? <Notice>No developers match these filters.</Notice> : <div className="admin-table-scroll"><table><caption className="admin-sr-only">Developer accounts</caption><thead><tr>{['Full name', 'Username', 'Email', 'Phone', 'Status', 'Created', 'Last sign in'].map(v => <th key={v} scope="col">{v}</th>)}</tr></thead><tbody>{data.developers.map(d => <tr key={d.id}><td><Link to={`/admin/developers/${d.id}`}>{d.full_name}</Link></td><td>{d.username}</td><td>{d.email}</td><td>{d.phone || '—'}</td><td><span className={`admin-badge ${d.status === 'active' && !d.deactivated_at ? 'enabled' : ''}`}>{status(d)}</span></td><td>{date(d.created_at)}</td><td>{date(d.last_login_at)}</td></tr>)}</tbody></table></div>}
    {data && !loading && !error && <div className="admin-pagination"><span>{data.total} developers · Page {page} of {Math.max(1, Math.ceil(data.total / 20))}</span><div className="admin-actions"><Button variant="ghost" disabled={page === 1} onClick={() => setPage(v => v - 1)}>Previous</Button><Button variant="ghost" disabled={page * 20 >= data.total} onClick={() => setPage(v => v + 1)}>Next</Button></div></div>}
  </>;
}
const initialProfile: DeveloperProfile = { full_name: '', username: '', email: '', phone: '' };
const fieldConfig = [ ['full_name', 'Full Name', 'text', 100], ['username', 'Username', 'text', 30], ['email', 'Email', 'email', 255], ['phone', 'Phone', 'tel', 16] ] as const;
export function DeveloperCreate() {
  const navigate = useNavigate(); const [form, setForm] = useState<RegisterPayload>({ ...initialProfile, password: '', confirm_password: '' });
  const [error, setError] = useState(''); const [saving, setSaving] = useState(false);
  async function submit(event: FormEvent) { event.preventDefault(); if (saving) return; setError(''); if (form.password !== form.confirm_password) { setError('Password confirmation must match.'); return; } setSaving(true); try { const developer = await service.create(form); setForm({ ...initialProfile, password: '', confirm_password: '' }); navigate(`/admin/developers/${developer.id}`, { state: { created: true } }); } catch(e) { setError(message(e)); } finally { setSaving(false); } }
  return <><Link to="/admin/developers">← Developers</Link><div className="admin-heading"><div><h1>Create developer</h1><p>Create an enabled Developer Dashboard account.</p></div></div><form className="admin-panel admin-form" onSubmit={submit}>
    {error && <Notice error>{error}</Notice>}{fieldConfig.map(([name, label, type, maxLength]) => <Input key={name} name={name} label={label} type={type} required maxLength={maxLength} pattern={name === 'username' ? '[a-zA-Z0-9_]{3,30}' : name === 'phone' ? '\\+?[0-9]{7,15}' : undefined} minLength={name === 'full_name' ? 2 : undefined} value={form[name]} autoComplete="off" onChange={e => setForm(v => ({ ...v, [name]: e.target.value }))} />)}
    <Input label="Password" name="password" type="password" required minLength={8} maxLength={72} autoComplete="new-password" value={form.password} onChange={e => setForm(v => ({ ...v, password: e.target.value }))} /><Input label="Confirm Password" name="confirm_password" type="password" required minLength={8} maxLength={72} autoComplete="new-password" value={form.confirm_password} onChange={e => setForm(v => ({ ...v, confirm_password: e.target.value }))} /><p className="admin-muted">Use at least 8 characters. Passwords are never shown after creation.</p><div className="admin-actions"><Button type="submit" isLoading={saving}>Create developer</Button><Link to="/admin/developers">Cancel</Link></div>
  </form></>;
}
export function DeveloperDetail() {
  const { developerId = '' } = useParams(); const [developer, setDeveloper] = useState<Admin | null>(null); const [form, setForm] = useState<DeveloperProfile>(initialProfile); const [events, setEvents] = useState<DeveloperAudit[]>([]); const [auditError, setAuditError] = useState(''); const [error, setError] = useState(''); const [notice, setNotice] = useState(''); const [loading, setLoading] = useState(true); const [saving, setSaving] = useState(false); const [confirm, setConfirm] = useState<'disable' | 'deactivate' | null>(null); const [revision, refresh] = useState(0);
  const [resetOpen, setResetOpen] = useState(false); const [temporaryPassword, setTemporaryPassword] = useState(''); const [confirmPassword, setConfirmPassword] = useState('');
  useEffect(() => { let current = true; setLoading(true); setError(''); setAuditError(''); service.get(developerId).then(d => { if (current) { setDeveloper(d); setForm({ full_name: d.full_name, username: d.username, email: d.email, phone: d.phone }); } }).catch(e => { if (current) setError(message(e)); }).finally(() => { if (current) setLoading(false); }); service.audit(developerId).then(v => { if (current) setEvents(v); }).catch(e => { if (current) setAuditError(message(e)); }); return () => { current = false; }; }, [developerId, revision]);
  async function action(run: () => Promise<unknown>, success: string) { if (saving) return; setSaving(true); setError(''); setNotice(''); try { await run(); setNotice(success); setConfirm(null); refresh(v => v + 1); } catch(e) { setError(message(e)); } finally { setSaving(false); } }
  if (loading) return <Notice>Loading developer…</Notice>;
  if (!developer) return <><Notice error>{error || 'Developer not found.'}</Notice><Button onClick={() => refresh(v => v + 1)}>Retry</Button></>;
  return <><Link to="/admin/developers">← Developers</Link><div className="admin-heading"><div><h1>{developer.full_name}</h1><p>@{developer.username} · <span className="admin-badge">{status(developer)}</span></p></div></div>{notice && <Notice>{notice}</Notice>}{error && <Notice error>{error}</Notice>}
    <section className="admin-panel"><h2>Account details</h2><dl className="admin-details"><div><dt>Created</dt><dd>{date(developer.created_at)}</dd></div><div><dt>Last sign in</dt><dd>{date(developer.last_login_at)}</dd></div><div><dt>Role</dt><dd>Developer</dd></div>{developer.deactivated_at && <div><dt>Deactivated</dt><dd>{date(developer.deactivated_at)}</dd></div>}</dl>
    <form className="admin-form" onSubmit={e => { e.preventDefault(); void action(() => service.update(developerId, form), 'Developer profile saved.'); }}>{fieldConfig.map(([name, label, type, maxLength]) => <Input key={name} name={name} label={label} type={type} required maxLength={maxLength} pattern={name === 'username' ? '[a-zA-Z0-9_]{3,30}' : name === 'phone' ? '\\+?[0-9]{7,15}' : undefined} value={form[name]} disabled={!!developer.deactivated_at} onChange={e => setForm(v => ({ ...v, [name]: e.target.value }))} />)}<Button type="submit" isLoading={saving} disabled={!!developer.deactivated_at}>Save profile</Button></form></section>
    <section className="admin-panel"><h2>Access controls</h2><p>Disabling revokes existing access. Re-enabling requires a new sign in and does not restore revoked sessions.</p><div className="admin-actions"><Button variant="ghost" disabled={saving || !!developer.deactivated_at} onClick={() => developer.status === 'active' ? setConfirm('disable') : void action(() => service.status(developerId, true), 'Developer enabled. A new sign in is required.')}>{developer.status === 'active' ? 'Disable developer' : 'Enable developer'}</Button><Button variant="ghost" disabled={saving || !!developer.deactivated_at} onClick={() => { setResetOpen(v => !v); setTemporaryPassword(''); setConfirmPassword(''); }}>Initiate password reset</Button></div><p className="admin-muted">Set a temporary replacement password and deliver it through your trusted channel. The developer must change it at next sign in. Existing passwords are never revealed.</p>{resetOpen && <form className="admin-form" onSubmit={e => { e.preventDefault(); if (temporaryPassword !== confirmPassword) { setError('Password confirmation must match.'); return; } void action(async () => { await service.resetPassword(developerId, { password: temporaryPassword, confirm_password: confirmPassword }); setTemporaryPassword(''); setConfirmPassword(''); setResetOpen(false); }, 'Password reset complete. Sessions revoked; the developer must change their temporary password at next sign in.'); }}><Input label="Temporary password" type="password" name="temporary_password" required minLength={8} maxLength={72} autoComplete="new-password" value={temporaryPassword} onChange={e => setTemporaryPassword(e.target.value)} /><Input label="Confirm temporary password" type="password" name="confirm_temporary_password" required minLength={8} maxLength={72} autoComplete="new-password" value={confirmPassword} onChange={e => setConfirmPassword(e.target.value)} /><div className="admin-actions"><Button type="submit" isLoading={saving}>Reset password and revoke sessions</Button><Button type="button" variant="ghost" disabled={saving} onClick={() => { setResetOpen(false); setTemporaryPassword(''); setConfirmPassword(''); }}>Cancel reset</Button></div></form>}</section>
    <section className="admin-panel"><h2>Deactivate account</h2><p>Permanently close developer access while retaining the account, owned projects and audit history. This does not delete project data.</p><Button variant="ghost" disabled={saving || !!developer.deactivated_at} onClick={() => setConfirm('deactivate')}>Deactivate developer</Button></section>
    <section className="admin-panel"><h2>Audit history</h2>{auditError ? <Notice error>{auditError}</Notice> : events.length === 0 ? <p>No account events recorded.</p> : <ol className="admin-audit">{events.map(event => <li key={event.id}><strong>{event.action.replaceAll('_', ' ')}</strong><time dateTime={event.created_at}>{date(event.created_at)}</time><span>Actor: {event.actor_id} · Target: {event.target_id}</span></li>)}</ol>}</section>
    {confirm && <ConfirmAccountAction title={confirm === 'disable' ? 'Disable developer?' : 'Deactivate developer?'} busy={saving} onCancel={() => setConfirm(null)} onConfirm={() => void action(() => confirm === 'disable' ? service.status(developerId, false) : service.deactivate(developerId), confirm === 'disable' ? 'Developer disabled. Existing access revoked.' : 'Developer deactivated. Existing access revoked.')}><p>{confirm === 'disable' ? `Disable ${developer.email} and revoke authenticated access? They cannot sign in until re-enabled.` : `Deactivate ${developer.email}? This permanently closes their access and preserves owned projects and audit history.`}</p></ConfirmAccountAction>}
  </>;
}
function ConfirmAccountAction({ title, children, busy, onCancel, onConfirm }: { title: string; children: ReactNode; busy: boolean; onCancel: () => void; onConfirm: () => void }) {
  const dialog = useRef<HTMLDivElement>(null);
  useEffect(() => { const prior = document.activeElement as HTMLElement | null; const first = dialog.current?.querySelector<HTMLButtonElement>('button'); first?.focus(); const previousOverflow = document.body.style.overflow; document.body.style.overflow = 'hidden'; return () => { document.body.style.overflow = previousOverflow; prior?.focus(); }; }, []);
  return <div className="admin-dialog-backdrop"><div className="admin-panel admin-dialog" ref={dialog} role="dialog" aria-modal="true" aria-labelledby="account-action-title" tabIndex={-1} onKeyDown={e => { if (e.key === 'Escape' && !busy) onCancel(); if (e.key === 'Tab') { const buttons = dialog.current?.querySelectorAll<HTMLButtonElement>('button:not(:disabled)'); if (!buttons?.length) { e.preventDefault(); return; } const first = buttons[0]; const last = buttons[buttons.length - 1]; if (e.shiftKey && document.activeElement === first) { e.preventDefault(); last.focus(); } else if (!e.shiftKey && document.activeElement === last) { e.preventDefault(); first.focus(); } } }}><h2 id="account-action-title">{title}</h2>{children}<div className="admin-actions"><Button variant="ghost" disabled={busy} onClick={onCancel}>Cancel</Button><Button isLoading={busy} onClick={onConfirm}>Confirm</Button></div></div></div>;
}
