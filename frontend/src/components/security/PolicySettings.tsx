import { useCallback, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import ExpressionPicker from './ExpressionPicker';
import { parseExpr, validateExpr, type PolicyExpr } from './policyExpression';
import { securityService } from '../../services/security.service';
import { databaseService } from '../../services/database.service';
import {
  policyErrorMessage,
  type EnforcedService,
  type EnforcementMode,
  type PolicyName,
  type PolicyView,
} from '../../services/securityApi';

/**
 * Service policy rows (ARCH-09): one ExpressionPicker per policy in service
 * mode (no ownership forms), with Save and Reset to default. Optionally shows
 * the service's enforcement mode (switched in Project Settings → Security).
 */
export interface PolicyRowSpec {
  name: PolicyName;
  label: string;
  hint?: string;
}

export const MODE_LABEL: Record<EnforcementMode, string> = {
  report_only: 'Report-only',
  enforced: 'Enforced',
};

const card: React.CSSProperties = {
  border: '1px solid var(--border-default)',
  borderRadius: 'var(--radius-lg)',
  backgroundColor: 'var(--bg-secondary)',
  padding: '16px 18px',
};

const btn = (primary: boolean): React.CSSProperties => ({
  height: 32,
  padding: '0 14px',
  borderRadius: 'var(--radius-md)',
  border: primary ? 'none' : '1px solid var(--border-default)',
  backgroundColor: primary ? 'var(--accent-primary)' : 'transparent',
  color: primary ? 'var(--text-on-accent)' : 'var(--text-secondary)',
  fontSize: 'var(--text-xs)',
  fontWeight: 'var(--font-medium)',
  cursor: 'pointer',
});

export function ModeBadge({ mode }: { mode: EnforcementMode }) {
  const enforced = mode === 'enforced';
  return (
    <span
      style={{
        display: 'inline-flex',
        alignItems: 'center',
        padding: '2px 8px',
        borderRadius: 'var(--radius-full)',
        fontSize: '0.6875rem',
        fontWeight: 'var(--font-medium)',
        color: enforced ? 'var(--status-success-fg)' : 'var(--status-warning-fg)',
        backgroundColor: enforced ? 'var(--status-success-bg)' : 'var(--status-warning-bg)',
        border: `1px solid ${enforced ? 'var(--status-success-border)' : 'var(--status-warning-border)'}`,
      }}
    >
      {enforced ? '● ' : '◐ '}
      {MODE_LABEL[mode]}
    </span>
  );
}

function ProjectPolicySettings({
  projectId,
  title,
  description,
  rows,
  service,
}: {
  projectId: string;
  title: string;
  description: string;
  rows: PolicyRowSpec[];
  service?: EnforcedService;
}) {
  const [policies, setPolicies] = useState<PolicyView[] | null>(null);
  const [mode, setMode] = useState<EnforcementMode | null>(null);
  const [collections, setCollections] = useState<string[]>([]);
  const [loadErr, setLoadErr] = useState<string | null>(null);

  const load = useCallback(() => {
    setLoadErr(null);
    const refreshed = securityService.listPolicies(projectId).then((latest) => {
      setPolicies(latest);
      return true;
    }).catch((e) => {
      setLoadErr(policyErrorMessage(e, 'Failed to load policies'));
      return false;
    });
    if (service) {
      securityService
        .getModes(projectId)
        .then((m) => setMode(m[service] ?? 'enforced'))
        .catch(() => setMode(null));
    }
    return refreshed;
  }, [projectId, service]);

  useEffect(() => {
    load();
    databaseService
      .listCollections(projectId)
      .then((cs) => setCollections(cs.map((c) => c.path || c.name).filter((c) => !!c && !c.includes('/'))))
      .catch(() => setCollections([]));
  }, [load, projectId]);

  return (
    <section aria-labelledby={`policies-${title.replace(/\W+/g, '-')}`} style={card}>
      <div style={{ display: 'flex', alignItems: 'center', gap: 10, flexWrap: 'wrap', marginBottom: 4 }}>
        <h2
          id={`policies-${title.replace(/\W+/g, '-')}`}
          style={{ margin: 0, fontSize: 'var(--text-base)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}
        >
          {title}
        </h2>
        {service && mode && <ModeBadge mode={mode} />}
      </div>
      <p style={{ margin: '0 0 14px', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', lineHeight: 1.6 }}>
        {description}
        {service && mode === 'report_only' && (
          <>
            {' '}This service is in <strong>report-only</strong> mode: requests a policy would deny are still allowed and
            logged (response header <code>X-Superso-Policy: would-deny</code>).
          </>
        )}
        {service && (
          <>
            {' '}<Link to={`/dashboard/projects/${projectId}/settings#security`}>Change enforcement in Project Settings → Security</Link>.
          </>
        )}
      </p>
      {loadErr && <p role="alert" style={{ color: 'var(--error)', fontSize: 'var(--text-sm)' }}>{loadErr}</p>}
      {!policies && !loadErr && <p style={{ color: 'var(--text-tertiary)', fontSize: 'var(--text-sm)' }}>Loading policies…</p>}
      {policies && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
          {rows.map((r) => {
            const current = policies.find((p) => p.name === r.name);
            return (
              <PolicyRow
                key={r.name}
                projectId={projectId}
                spec={r}
                current={current}
                collections={collections}
                onSaved={load}
              />
            );
          })}
        </div>
      )}
    </section>
  );
}

export default function PolicySettings(props: Parameters<typeof ProjectPolicySettings>[0]) {
  return <ProjectPolicySettings key={props.projectId} {...props} />;
}

function PolicyRow({
  projectId,
  spec,
  current,
  collections,
  onSaved,
}: {
  projectId: string;
  spec: PolicyRowSpec;
  current: PolicyView | undefined;
  collections: string[];
  onSaved: () => Promise<boolean>;
}) {
  const stored = (current?.expression ?? false) as PolicyExpr;
  const [edit, setEdit] = useState<{ value: PolicyExpr; version: number } | null>(null);
  const draft = edit?.value ?? stored;
  const [conflict, setConflict] = useState(false);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<string | null>(null);
  const [status, setStatus] = useState('');

  const storedJson = JSON.stringify(stored);
  const dirty = edit !== null && JSON.stringify(draft) !== storedJson;
  const writable = current !== undefined && Number.isSafeInteger(current.version) && current.version >= 0;
  const invalid = validateExpr(parseExpr(draft), 'service').length > 0;

  const run = async (action: () => Promise<unknown>, done: string, fallback: string) => {
    setBusy(true);
    setErr(null);
    setStatus('');
    try {
      await action();
      setEdit(null);
      setStatus(done);
      await onSaved();
    } catch (e) {
      setConflict((e as { code?: string })?.code === 'VERSION_CONFLICT');
      setErr(policyErrorMessage(e, fallback));
    } finally {
      setBusy(false);
    }
  };

  return (
    <div style={{ paddingTop: 12, borderTop: '1px solid var(--border-default)' }}>
      <div style={{ display: 'flex', alignItems: 'baseline', gap: 8, flexWrap: 'wrap', marginBottom: 4 }}>
        <code style={{ fontFamily: 'var(--font-mono, monospace)', fontSize: 'var(--text-xs)', color: 'var(--text-primary)', fontWeight: 600 }}>
          {spec.name}
        </code>
        <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
          {current?.is_default !== false ? 'default' : `custom · v${current.version}`}
        </span>
      </div>
      {spec.hint && <p style={{ margin: '0 0 8px', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>{spec.hint}</p>}
      <ExpressionPicker
        label={spec.label}
        value={draft}
        onChange={(v) => current && setEdit({ value: v ?? false, version: edit?.version ?? current.version })}
        mode="service"
        collections={collections}
        disabled={busy || !writable || conflict}
      />
      <div style={{ display: 'flex', gap: 8, alignItems: 'center', flexWrap: 'wrap' }}>
        <button
          type="button"
          style={{ ...btn(true), opacity: !dirty || invalid || busy ? 0.6 : 1 }}
          disabled={!dirty || invalid || busy || !writable || conflict}
          onClick={() => run(() => securityService.setPolicy(projectId, spec.name, draft, edit!.version), 'Saved.', 'Failed to save policy')}
        >
          {busy ? 'Saving…' : 'Save'}
        </button>
        {dirty && !conflict && (
          <button type="button" style={btn(false)} disabled={busy} onClick={() => { setEdit(null); setErr(null); }}>
            Discard
          </button>
        )}
        {current && !current.is_default && (
          <button
            type="button"
            style={btn(false)}
            disabled={busy || conflict || !writable}
            onClick={() => run(() => securityService.resetPolicy(projectId, spec.name, edit?.version ?? current.version), 'Reset to default.', 'Failed to reset policy')}
          >
            Reset to default
          </button>
        )}
        {conflict && (
          <button type="button" style={btn(false)} disabled={busy} onClick={async () => {
            setBusy(true);
            if (await onSaved()) { setConflict(false); setEdit(null); setErr(null); }
            setBusy(false);
          }}>
            Reload and discard local edits
          </button>
        )}
        <span role="status" style={{ fontSize: 'var(--text-xs)', color: 'var(--status-success-fg)' }}>{status}</span>
      </div>
      {err && <p role="alert" style={{ margin: '6px 0 0', color: 'var(--status-danger-fg, var(--error))', fontSize: 'var(--text-xs)' }}>{err}</p>}
    </div>
  );
}
