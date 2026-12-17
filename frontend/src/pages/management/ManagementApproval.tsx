import { useLayoutEffect, useRef, useState } from 'react';
import { Link, useNavigate, useParams, useSearchParams } from 'react-router-dom';
import AppLayout from '../../layouts/AppLayout';
import Button from '../../components/ui/Button';
import Input from '../../components/ui/Input';
import api, { ApiError } from '../../services/api';
import { useAuth } from '../../store/authStore';
import { confirmationNames, isAuthorization, isPlan, planConfirmation, unexpired, validID, type AuthorizationView, type PlanView } from './approvalModel';

// Dashboard owner session only. This page never obtains or persists a management grant.
export default function ManagementApproval({ kind }: { kind: 'authorization' | 'plan' }) {
  const [query] = useSearchParams();
  const params = useParams();
  const project = params.id ?? query.get('project_id') ?? '';
  const id = kind === 'authorization' ? query.get('authorization_id') ?? '' : params.planId ?? query.get('plan_id') ?? '';
  const [authorization, setAuthorization] = useState<AuthorizationView>();
  const [plan, setPlan] = useState<PlanView>();
  const [code, setCode] = useState('');
  const [names, setNames] = useState<string[]>([]);
  const [acknowledged, setAcknowledged] = useState(false);
  const [loading, setLoading] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const [reauth, setReauth] = useState(false);
  const [result, setResult] = useState('');
  const [, tick] = useState(0);
  const inFlight = useRef(false);
  const requestGeneration = useRef(0);
  const { logout } = useAuth();
  const navigate = useNavigate();
  const base = `/projects/${project}/management/${kind === 'authorization' ? 'authorizations' : 'plans'}/${id}`;
  const valid = validID(project) && validID(id);

  useLayoutEffect(() => {
    // Invalidate old POST continuations at route commit, including A → B → A.
    requestGeneration.current++;
    inFlight.current = false; setBusy(false);
    let alive = true;
    const controller = new AbortController();
    setAuthorization(undefined); setPlan(undefined); setCode(''); setNames([]);
    setAcknowledged(false); setResult(''); setError(''); setReauth(false); setLoading(true);
    if (!valid) { setError('This approval link is invalid. Obtain a new link from your trusted tool.'); setLoading(false); return; }
    api.get(base, { signal: controller.signal }).then(({data}) => {
      if (!alive) return;
      const value: unknown = data.data;
      if (!(kind === 'authorization' ? isAuthorization(value) : isPlan(value))) throw new Error('Invalid approval response');
      const view = value as AuthorizationView | PlanView;
      if (view.project_id !== project || (kind === 'authorization' ? (view as AuthorizationView).authorization_id : (view as PlanView).id) !== id) throw new Error('Unexpected approval response');
      if (kind === 'authorization') setAuthorization(value as AuthorizationView);
      else { const typed = value as PlanView; const expected = confirmationNames(typed); if (expected === null) throw new Error('Invalid confirmation requirements'); setPlan(typed); setNames(expected.map(() => '')); }
    }).catch(() => { if (alive) setError('Unable to inspect this request. It may be unavailable, expired or outside your project authority.'); })
      .finally(() => { if (alive) setLoading(false); });
    const timer = window.setInterval(() => tick(n => n + 1), 1000);
    return () => { requestGeneration.current++; alive = false; controller.abort(); window.clearInterval(timer); };
  }, [base, valid, project, id, kind]);

  const active = authorization ? authorization.authorization_id === id && authorization.project_id === project && authorization.state === 'pending' && unexpired(authorization.expires_at) : plan ? plan.id === id && plan.project_id === project && plan.status === 'prepared' && unexpired(plan.expires_at) : false;
  const canConfirm = !loading && !busy && !result && active && !error && (authorization ? code.trim().length > 0 && acknowledged : plan ? planConfirmation(plan, names, acknowledged) : false);
  async function decide(decision: 'approve' | 'deny') {
    if (!canConfirm || inFlight.current) return;
    const generation = requestGeneration.current;
    const current = () => generation === requestGeneration.current;
    inFlight.current = true; setBusy(true); setError('');
    try {
      const body = authorization ? { user_code: code.trim(), scopes: authorization.requested_scopes, ttl_seconds: 900, decision }
        : { digest: plan!.digest, expected_revision: plan!.base_revision, decision, confirmation_names: names };
      await api.post(`${base}/confirm`, body);
      if (!current()) return;
      setCode(''); setNames([]); setAcknowledged(false);
      setResult(authorization ? (decision === 'approve' ? 'Authorization approved. Return to your trusted tool.' : 'Authorization denied.') : 'Plan approval recorded. The trusted tool must apply it separately; no changes were applied by this page.');
    } catch (e) {
      if (!current()) return;
      if (e instanceof ApiError && e.code === 'REAUTHENTICATION_REQUIRED') { setReauth(true); setError('Sign in again to confirm this sensitive action. Keep this approval URL and reopen it after signing in.'); }
      else setError('The decision could not be recorded. Reload and inspect the current server state before trying again.');
    } finally { if (current()) { setBusy(false); inFlight.current = false; } }
  }
  async function signInAgain() {
    try { await logout(); navigate('/login'); }
    catch { setError('Unable to end this session. Use the existing account sign-out flow and sign in again.'); }
  }
  const pre = { whiteSpace: 'pre-wrap' as const, overflowWrap: 'anywhere' as const, padding: 16, background: 'var(--bg-secondary)', border: '1px solid var(--border)', borderRadius: 8, maxHeight: 420, overflow: 'auto' };
  return <AppLayout><main style={{maxWidth: 960, margin: '0 auto', padding: 24}}>
    <h1>{kind === 'authorization' ? 'Authorize developer tooling' : 'Review infrastructure plan'}</h1>
    <p>Only approve requests you started in a trusted tool. Review the project and every requested permission or change.</p>
    {loading && <p role="status">Loading server request…</p>}
    {error && <div role="alert"><p>{error}</p>{reauth ? <Button onClick={signInAgain}>Sign in again</Button> : <Button variant="secondary" onClick={() => window.location.reload()}>Reload request</Button>}</div>}
    {result && <p role="status">{result}</p>}
    {(authorization || plan) && <>
      <dl><dt>Project ID</dt><dd>{project}</dd><dt>Request ID</dt><dd>{id}</dd><dt>Expires</dt><dd>{authorization?.expires_at ?? plan?.expires_at}</dd></dl>
      {!active && !result && <p role="alert">This request is no longer pending or has expired. Obtain a new request from your trusted tool.</p>}
      {authorization && <><h2>Tool: {authorization.client_label}</h2><p>Requested management scopes (15-minute grant):</p><ul>{authorization.requested_scopes.map(s => <li key={s}><code>{s}</code></li>)}</ul>
        <Input label="User code shown by your trusted tool" value={code} autoComplete="off" onChange={e => setCode(e.target.value)} disabled={!active || busy || !!result} /></>}
      {plan && <><dl><dt>Digest</dt><dd style={{overflowWrap:'anywhere'}}><code>{plan.digest}</code></dd><dt>Base project revision</dt><dd>{plan.base_revision}</dd><dt>Requesting actor / grant</dt><dd>{plan.actor_id} / {plan.grant_id}</dd><dt>Plan status</dt><dd>{plan.status}</dd></dl>
        <h2>Impact and before/after state</h2><pre style={pre}>{JSON.stringify(plan.impact, null, 2)}</pre>
        <h2>Proposed commands and required scopes</h2><pre style={pre}>{JSON.stringify(plan.commands, null, 2)}</pre>
        {(confirmationNames(plan) ?? []).map((name,i) => <Input key={`${i}-${name}`} label={`Type exactly: ${name}`} value={names[i] ?? ''} autoComplete="off" onChange={e => setNames(old => old.map((v,j) => i === j ? e.target.value : v))} disabled={!active || busy || !!result} />)}
      </>}
      {!result && <><label style={{display:'block',margin:'20px 0'}}><input type="checkbox" checked={acknowledged} disabled={!active || busy} onChange={e => setAcknowledged(e.target.checked)} /> I reviewed this request and its project, permissions and impact.</label>
        <div style={{display:'flex',gap:12,flexWrap:'wrap'}}><Button disabled={!canConfirm} isLoading={busy} onClick={() => decide('approve')}>{authorization ? 'Approve authorization' : 'Approve plan'}</Button>
        {authorization ? <Button variant="danger" disabled={!canConfirm} onClick={() => decide('deny')}>Deny authorization</Button> : <Link to="/dashboard">Leave without approving</Link>}</div></>}
    </>}
    <p><Link to="/dashboard">Back to dashboard</Link></p>
  </main></AppLayout>;
}
