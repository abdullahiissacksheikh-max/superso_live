import { useLayoutEffect, useRef, useState } from 'react';
import type { Collection, Index, IndexField, IndexType } from '../../../types/database.types';
import { canonicalRevision, canonicalUUID, canApplyIntent, pendingIntent, type IndexIntentKind, type IndexIntentRequest, type IndexIntentView } from '../../../types/dashboardManagement.types';
import { dashboardManagementService as management } from '../../../services/dashboardManagement.service';
import { databaseService } from '../../../services/database.service';
import { ApiError } from '../../../services/api';
export interface IndexIntentAction {
  kind: IndexIntentKind | 'resume';
  index?: Index;
}
const terminal = (v: IndexIntentView) => !!v.operation && ['succeeded', 'failed', 'cancelled', 'recovery_required'].includes(v.operation.state);
const style = { display: 'block', margin: '8px 0' };
const pre = { whiteSpace: 'pre-wrap' as const, overflowWrap: 'anywhere' as const, maxHeight: 300, overflow: 'auto', background: 'var(--bg-primary)', padding: 12 };
export default function IndexManagementIntent({ projectId, action, onClose, onChanged }: {
  projectId: string;
  action: IndexIntentAction;
  onClose: () => void;
  onChanged: () => void;
}) {
  const [collections, setCollections] = useState<Collection[]>([]);
  const [base, setBase] = useState<string>();
  const [name, setName] = useState('');
  const [collection, setCollection] = useState('');
  const [indexType, setType] = useState<IndexType>('single_field');
  const [fields, setFields] = useState<IndexField[]>([{ field: '', order: 'asc', type: 'string' }]);
  const [expiry, setExpiry] = useState('3600');
  const [ttlState, setTTLState] = useState<'paused' | 'active'>('paused');
  const [grace, setGrace] = useState('86400');
  const [catchUp, setCatchUp] = useState('');
  const [now, setNow] = useState(Date.now());
  const pollWindow = useRef<{
    id: string;
    until: number;
  } | null>(null);
  const [resume, setResume] = useState('');
  const [prior, setPrior] = useState('');
  const [view, setView] = useState<IndexIntentView>();
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const [reauth, setReauth] = useState(false);
  useLayoutEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), 1000);
    return () => clearInterval(timer);
  }, []);
  const generation = useRef(0);
  // Reads begun before a later explicit action cannot overwrite its outcome,
  // even when the project and intent remain unchanged. Server writes continue.
  const responseSequence = useRef(0);
  const inflight = useRef(false);
  const request = useRef<{
    body: IndexIntentRequest;
    key: string;
  } | null>(null);
  useLayoutEffect(() => {
    const epoch = ++generation.current;
    ++responseSequence.current;
    const controller = new AbortController();
    inflight.current = false;
    request.current = null;
    pollWindow.current = null;
    setView(undefined);
    setError('');
    setReauth(false);
    setBusy(false);
    setBase(undefined);
    setCollections([]);
    setName('');
    setCollection('');
    setType('single_field');
    setFields([{ field: '', order: 'asc', type: 'string' }]);
    setResume('');
    setPrior('');
    setTTLState('paused');
    setGrace('86400');
    setCatchUp('');
    Promise.all([management.context(projectId, controller.signal), databaseService.listCollections(projectId)]).then(([revision, items]) => {
      if (epoch === generation.current) {
        setBase(revision);
        setCollections(items);
      }
    }).catch(() => {
      if (epoch === generation.current)
        setError('Unable to read project context. No preparation was sent.');
    });
    return () => {
      ++generation.current;
      controller.abort();
    };
  }, [projectId, action.kind, action.index?.id]);
  function failure(e: unknown) {
    if (e instanceof ApiError && e.code === 'REAUTHENTICATION_REQUIRED') {
      setReauth(true);
      setError('Sign in again using the account menu, then resume this intent. No action is retried automatically.');
    }
    else
      setError('The outcome could not be confirmed. Refresh the server state before another action. A failed response does not prove that nothing was applied.');
  }
  async function mutate(run: () => Promise<IndexIntentView>) {
    if (inflight.current)
      return;
    const epoch = generation.current;
    const sequence = ++responseSequence.current;
    inflight.current = true;
    setBusy(true);
    setError('');
    try {
      const next = await run();
      if (epoch !== generation.current || sequence !== responseSequence.current)
        return;
      setView(next);
      if (terminal(next))
        onChanged();
    }
    catch (e) {
      if (epoch === generation.current && sequence === responseSequence.current)
        failure(e);
    }
    finally {
      if (epoch === generation.current) {
        inflight.current = false;
        setBusy(false);
      }
    }
  }
  async function refresh() {
    if (!view)
      return;
    await mutate(() => management.get(projectId, view.id));
  }
  useLayoutEffect(() => {
    if (!view || !['planning', 'planned', 'queued'].includes(view.state) || terminal(view) || Date.parse(view.expires_at) <= Date.now())
      return;
    const epoch = generation.current;
    const id = view.id;
    if (pollWindow.current?.id !== id)
      pollWindow.current = { id, until: Date.now() + 300000 };
    const deadline = pollWindow.current.until;
    let stopped = false;
    let count = 0;
    let timer: ReturnType<typeof setTimeout>;
    const controller = new AbortController();
    const poll = async () => {
      if (stopped || epoch !== generation.current || Date.now() >= deadline)
        return;
      if (inflight.current) {
        timer = setTimeout(poll, 2000);
        return;
      }
      const sequence = ++responseSequence.current;
      try {
        const next = await management.get(projectId, id, controller.signal);
        if (stopped || epoch !== generation.current || sequence !== responseSequence.current)
          return;
        setView(next);
        if (terminal(next)) {
          onChanged();
          return;
        }
        if (Date.parse(next.expires_at) <= Date.now() || Date.now() >= deadline || ++count >= 150)
          return;
        timer = setTimeout(poll, 2000);
      }
      catch (e) {
        if (!stopped && epoch === generation.current && sequence === responseSequence.current)
          failure(e);
      }
    };
    timer = setTimeout(poll, 2000);
    return () => {
      stopped = true;
      controller.abort();
      clearTimeout(timer);
    };
  }, [projectId, view?.id, view?.state, view?.operation?.state, onChanged]);
  function build(): IndexIntentRequest {
    if (!canonicalRevision(base))
      throw new Error('Project revision unavailable');
    if (action.kind === 'index.recover') {
      if (!canonicalUUID(prior))
        throw new Error('Enter a canonical prior operation ID');
      return { kind: 'index.recover', base_revision: base, prior_operation_id: prior };
    }
    if (action.kind === 'index.create') {
      if (!name.trim() || !canonicalUUID(collection) || fields.some(f => !f.field.trim()))
        throw new Error('Name, collection and every field are required');
      const expire = Number(expiry);
      if (indexType === 'ttl' && (!Number.isSafeInteger(expire) || expire < 1))
        throw new Error('TTL lifetime must be a positive whole number');
      return { kind: 'index.create', base_revision: base, index: { name: name.trim(), collection_id: collection, index_type: indexType, fields: fields.map(f => ({ ...f, field: f.field.trim() })), ...(indexType === 'ttl' ? { expire_after_seconds: expire, ttl: { state: 'paused', grace_seconds: 86400 } } : {}) } };
    }
    const index = action.index;
    if (!index || !canonicalUUID(index.id) || !canonicalRevision(index.revision, true))
      throw new Error('Refresh the index to obtain its current revision');
    const binding = { base_revision: base, resource_id: index.id, expected_revision: index.revision };
    if (action.kind === 'index.rebuild') {
      if (!canonicalRevision(index.generation))
        throw new Error('Generation unavailable');
      return { ...binding, kind: 'index.rebuild', expected_generation: index.generation };
    }
    if (action.kind === 'index.delete')
      return { ...binding, kind: 'index.delete' };
    if (action.kind === 'index.ttl') {
      const seconds = Number(grace);
      if (!Number.isSafeInteger(seconds) || seconds < 86400)
        throw new Error('TTL grace must be at least 86400 whole seconds');
      let cutoff: string | undefined;
      if (catchUp) {
        const date = new Date(catchUp);
        if (!Number.isFinite(date.getTime()))
          throw new Error('Invalid catch-up cutoff');
        cutoff = date.toISOString();
      }
      return { ...binding, kind: 'index.ttl', ttl: { state: ttlState, grace_seconds: seconds, ...(ttlState === 'active' && cutoff ? { catch_up_through: cutoff } : {}) } };
    }
    throw new Error('Select an action');
  }
  async function prepare() {
    if (inflight.current)
      return;
    try {
      if (!request.current)
        request.current = { body: build(), key: crypto.randomUUID() };
    }
    catch (e) {
      setError(e instanceof Error ? e.message : 'Invalid input');
      return;
    }
    const frozen = request.current;
    await mutate(() => management.prepare(projectId, frozen.body, frozen.key));
  }
  const canApply = !!view && canApplyIntent(view) && !busy;
  return <section role="dialog" aria-label="Physical index management" style={{ margin: '20px 0', padding: 20, border: '1px solid var(--border-default)', borderRadius: 12 }}>
    <h2>Physical index management</h2><p>Prepare a server plan, review and approve it separately, then choose Apply. Preparation and approval do not apply changes.</p>
    <button onClick={onClose} disabled={busy}>Close panel</button>
    {error && <p role="alert">{error}</p>}{reauth && <p>Keep the intent ID below before signing out.</p>}
    {!view && <fieldset disabled={busy || !!request.current} style={{ border: 0, padding: 0 }}><legend>{action.kind === 'resume' ? 'Resume an existing intent' : action.kind}</legend>
      {action.kind === 'resume' ? <label style={style}>Intent ID<input value={resume} onChange={e => setResume(e.target.value)} /></label> : <p>Base project revision: {base ?? 'Loading…'}</p>}
      {action.index && <p>Index {action.index.name} · revision {action.index.revision ?? 'unavailable'} · generation {action.index.generation ?? 'unavailable'}</p>}
      {action.kind === 'index.create' && <><label style={style}>Index name<input value={name} onChange={e => setName(e.target.value)} /></label><label style={style}>Collection<select value={collection} onChange={e => setCollection(e.target.value)}><option value="">Select collection</option>{collections.map(c => <option key={c.id} value={c.id}>{c.path}</option>)}</select></label><label style={style}>Index type<select value={indexType} onChange={e => setType(e.target.value as IndexType)}>{['single_field', 'composite', 'unique', 'text', 'ttl'].map(t => <option key={t}>{t}</option>)}</select></label>
        {fields.map((field, i) => <div key={i}><label>Field {i + 1}<input value={field.field} onChange={e => setFields(old => old.map((f, n) => n === i ? { ...f, field: e.target.value } : f))} /></label><select aria-label={`Order ${i + 1}`} value={field.order} onChange={e => setFields(old => old.map((f, n) => n === i ? { ...f, order: e.target.value as IndexField['order'] } : f))}><option value="asc">ASC</option><option value="desc">DESC</option></select><select aria-label={`Type ${i + 1}`} value={field.type} onChange={e => setFields(old => old.map((f, n) => n === i ? { ...f, type: e.target.value as IndexField['type'] } : f))}>{['string', 'number', 'boolean', 'timestamp'].map(t => <option key={t}>{t}</option>)}</select>{fields.length > 1 && <button onClick={() => setFields(old => old.filter((_, n) => n !== i))}>Remove field {i + 1}</button>}</div>)}<button onClick={() => setFields(old => [...old, { field: '', order: 'asc', type: 'string' }])}>Add field</button>
        {indexType === 'ttl' && <><label style={style}>Expire after seconds<input type="number" min="1" value={expiry} onChange={e => setExpiry(e.target.value)} /></label><p>TTL is created paused with a one-day grace period. Activating deletion requires a separate approved TTL plan.</p></>}
      </>}
      {action.kind === 'index.ttl' && <><label style={style}>TTL state<select value={ttlState} onChange={e => setTTLState(e.target.value as 'paused' | 'active')}><option value="paused">paused</option><option value="active">active</option></select></label><label style={style}>Grace seconds<input type="number" min="86400" value={grace} onChange={e => setGrace(e.target.value)} /></label>{ttlState === 'active' && <label style={style}>Optional catch-up cutoff<input type="datetime-local" value={catchUp} onChange={e => setCatchUp(e.target.value)} /></label>}<p>Active TTL deletes eligible documents. Review the server deletion impact and cutoff before approving.</p></>}
      {action.kind === 'index.recover' && <><label style={style}>Prior operation ID<input value={prior} onChange={e => setPrior(e.target.value)} /></label><p>Cleanup only. No original commands are replayed. Cancelled catalogue definitions may remain reserved until a separately approved deletion or rebuild.</p></>}
    </fieldset>}
    {!view && request.current && <p>This retry uses the same frozen request and creation key. To prepare a changed request, close and reopen this panel; the previous request may still exist on the server.</p>}
    {!view && (action.kind === 'resume' ? <button disabled={busy || !canonicalUUID(resume)} onClick={() => mutate(() => management.get(projectId, resume))}>Load intent</button> : <button disabled={busy || !base} onClick={prepare}>{busy ? 'Preparing…' : request.current ? 'Retry same preparation' : 'Prepare plan'}</button>)}
    {view && <><dl><dt>Intent ID (keep to resume)</dt><dd>{view.id}</dd><dt>Intent state</dt><dd>{view.state}</dd><dt>Authority expires</dt><dd>{view.expires_at}</dd></dl>
      {Date.parse(view.expires_at) <= now && <p role="alert">This intent authority has expired. Refreshing or signing in does not renew it.</p>}
      {view.plan && <><p>Plan {view.plan.id} · digest <code style={{ overflowWrap: 'anywhere' }}>{view.plan.digest}</code></p><h3>Server plan and impact</h3><pre style={pre}>{JSON.stringify({ base_revision: view.plan.base_revision, commands: view.plan.commands, impact: view.plan.impact }, null, 2)}</pre><a href={`/dashboard/projects/${projectId}/management/plans/${view.plan.id}`} target="_blank" rel="noopener noreferrer">Review and approve in owner confirmation</a><p>Approval is recorded in that page. Return here and refresh; Apply remains a separate action.</p>
        <p>{view.approval ? 'Server approval receipt available.' : 'Awaiting separate owner approval.'}</p><button disabled={!canApply} onClick={() => view && mutate(() => management.apply(projectId, view))}>Apply approved plan</button></>}
      {view.operation && <><h3>Operation {view.operation.id}</h3><p>State: {view.operation.state} · phase: {view.operation.phase ?? 'not reported'} · project revision: {view.operation.project_revision}</p><pre style={pre}>{JSON.stringify({ steps: view.operation.steps, residual_resources: view.operation.residual_resources }, null, 2)}</pre>{view.operation.state === 'recovery_required' && <p role="alert">Recovery is required. Retain this operation ID and prepare a new cleanup recovery plan. Do not replay the original commands.</p>}{view.operation.residual_resources.length > 0 && <p>Residual resources remain recorded. Inspect the operation and use a separately approved cleanup plan when required.</p>}{pendingIntent(view) && <button disabled={busy || Date.parse(view.expires_at) <= now} onClick={() => mutate(() => management.cancel(projectId, view.id))}>Request cancellation</button>}</>}
      <button disabled={busy} onClick={refresh}>Refresh server state</button><p>Automatic reads stop after five minutes or an error. Refresh manually to continue. Closing this panel does not cancel server work; keep the intent ID.</p>
    </>}
  </section>;
}
