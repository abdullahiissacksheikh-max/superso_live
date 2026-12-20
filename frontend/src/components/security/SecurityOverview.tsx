import { storageEnabled } from '../../storageAvailability';
import { useCallback, useEffect, useRef, useState } from 'react';
import { Link, useLocation } from 'react-router-dom';
import { securityService } from '../../services/security.service';
import {
  ENFORCED_SERVICES,
  policyErrorMessage,
  type EnforcedService,
  type EnforcementMode,
  type RoleReviewItem,
  type VersionedModes,
  type WouldDenyCount,
} from '../../services/securityApi';
import PolicySettings, { ModeBadge } from './PolicySettings';

const SERVICE_LABEL: Record<EnforcedService, string> = {
  notifications: 'Notifications',
  storage: 'Storage',
  ai: 'AI',
};

const SERVICE_EFFECT: Record<EnforcedService, string> = {
  notifications: 'Key-only sends, and inbox, preference and device access by user_id, are denied unless the caller is a trusted server key, a signed-in user acting on their own data, or allowed by notifications.send.',
  storage: 'Uploads, deletes and bucket management need a signed-in user allowed by storage.write / storage.manage, or a trusted server key.',
  ai: 'AI chat needs a signed-in user allowed by ai.chat, or a trusted server key.',
};

const btn = (primary = false): React.CSSProperties => ({
  height: 30,
  padding: '0 12px',
  borderRadius: 'var(--radius-md)',
  border: primary ? 'none' : '1px solid var(--border-subtle)',
  backgroundColor: primary ? 'var(--accent-primary)' : 'transparent',
  color: primary ? 'var(--text-on-accent)' : 'var(--text-secondary)',
  fontSize: 'var(--text-xs)',
  fontWeight: 'var(--font-medium)',
  cursor: 'pointer',
});

const sub: React.CSSProperties = {
  fontSize: 'var(--text-sm)',
  fontWeight: 'var(--font-semibold)',
  color: 'var(--text-primary)',
  margin: '0 0 6px',
};

const muted: React.CSSProperties = { fontSize: 'var(--text-xs)', color: 'var(--text-muted)', margin: '0 0 12px', lineHeight: 1.6 };

/** Project Settings → Security (ARCH-09): enforcement per service, role-source review, policy links. */
export default function SecurityOverview({ projectId }: { projectId: string }) {
  return <ProjectSecurityOverview key={projectId} projectId={projectId} />;
}

function ProjectSecurityOverview({ projectId }: { projectId: string }) {
  const [modes, setModes] = useState<VersionedModes | null>(null);
  const [modesErr, setModesErr] = useState<string | null>(null);
  const [review, setReview] = useState<RoleReviewItem[] | null>(null);
  const [reviewErr, setReviewErr] = useState<string | null>(null);
  const [wouldDeny, setWouldDeny] = useState<WouldDenyCount[] | null>(null);
  const [wouldDenyErr, setWouldDenyErr] = useState<string | null>(null);

  const [refresh, setRefresh] = useState(0);
  const reloadSecurity = useCallback(() => setRefresh(previous => previous + 1), []);

  useEffect(() => {
    let current = true;
    setModesErr(null);
    setWouldDeny(null);
    setWouldDenyErr(null);
    securityService.getVersionedModes(projectId).then(
      result => { if (current) setModes(result); },
      error => {
        if (!current) return;
        setModes(null);
        setModesErr(policyErrorMessage(error, 'Failed to load enforcement modes'));
      },
    );
    securityService.wouldDeny(projectId, 7).then(
      counts => { if (current) setWouldDeny(counts); },
      error => { if (current) setWouldDenyErr(policyErrorMessage(error, 'Failed to load would-deny counts')); },
    );
    return () => { current = false; };
  }, [projectId, refresh]);

  useEffect(() => {
    securityService.roleSourceReview(projectId).then(setReview).catch((e) => setReviewErr(policyErrorMessage(e, 'Failed to load role documents')));
  }, [projectId]);

  const base = `/dashboard/projects/${projectId}`;
  const { hash } = useLocation();
  useEffect(() => {
    if (hash === '#security') document.getElementById('security')?.scrollIntoView({ block: 'start' });
  }, [hash]);

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 24 }}>
      <div>
        <h3 style={sub}>Enforcement</h3>
        <p style={muted}>
          Existing projects started in <strong>report-only</strong> mode for these services: requests a policy would deny are
          allowed and logged (header <code>X-Superso-Policy: would-deny</code>). Switch each service to <strong>enforced</strong> once
          your apps send user tokens or use a trusted server key.
        </p>
        {modesErr && <p role="alert" style={{ color: 'var(--status-danger-fg)', fontSize: 'var(--text-sm)' }}>{modesErr}</p>}
        {modesErr && <button type="button" style={btn()} onClick={reloadSecurity}>Retry enforcement settings</button>}
        {!modes && !modesErr && <p style={muted}>Loading…</p>}
        {modes && (
          <ul style={{ listStyle: 'none', margin: 0, padding: 0, display: 'flex', flexDirection: 'column', gap: 10 }}>
            {ENFORCED_SERVICES.map((svc) => (
              <ModeRow key={svc} projectId={projectId} service={svc} mode={modes[svc].mode} version={modes[svc].version} onChanged={reloadSecurity} />
            ))}
          </ul>
        )}
      </div>

      <div>
        <h3 style={sub}>Would-deny in the last 7 days</h3>
        <p style={muted}>
          These counts show requests that enforcement would refuse. Recent requests may still be buffered.
          Test each application flow before enforcing, even when no requests appear here.
        </p>
        {wouldDenyErr && <p role="alert" style={{ color: 'var(--status-danger-fg)', fontSize: 'var(--text-sm)' }}>{wouldDenyErr}</p>}
        {!wouldDeny && !wouldDenyErr && <p style={muted}>Loading…</p>}
        {wouldDeny && wouldDeny.length === 0 && <p style={{ ...muted, margin: 0 }}>No would-deny requests recorded.</p>}
        {wouldDeny && wouldDeny.length > 0 && (
          <ul style={{ margin: 0, paddingLeft: 18, fontSize: 'var(--text-sm)', lineHeight: 1.9 }}>
            {wouldDeny.map((w) => (
              <li key={w.policy}><code>{w.policy}</code>: {w.count}</li>
            ))}
          </ul>
        )}
      </div>

      <div>
        <h3 style={sub}>Policies</h3>
        <p style={muted}>Who may do what with a user token. Trusted server keys bypass these policies inside this project.</p>
        <ul style={{ margin: 0, paddingLeft: 18, fontSize: 'var(--text-sm)', lineHeight: 1.9 }}>
          <li><Link to={`${base}/auth/settings?tab=user_access`}>Authentication → Settings → User management access</Link> (users.*)</li>
          <li><Link to={`${base}/notifications/settings`}>Notifications → Settings → Access</Link> (notifications.send)</li>
          {storageEnabled && <li><Link to={`${base}/storage/settings`}>Storage → Settings</Link> (storage.write, storage.manage)</li>}
          <li><Link to={`${base}/payment/gateways`}>Payments → Gateways</Link> (payments.merchant, callback hosts, Stripe webhook)</li>
          <li><Link to={`${base}/database/rules`}>Database → Rules</Link> (per-collection rules, role sources)</li>
        </ul>
      </div>

      <PolicySettings
        projectId={projectId}
        title="Other policies"
        description="AI chat and database collection management (rename/delete collections through the SDK)."
        rows={[
          { name: 'ai.chat', label: 'Use AI chat' },
          { name: 'database.manage', label: 'Rename and delete collections' },
        ]}
      />

      <div>
        <h3 style={sub}>Role documents to review</h3>
        <p style={muted}>
          Role documents (in collections used as role sources) that were written by the user they describe — for example
          before the collection became write-protected. Check each in Database → Data and correct or delete it if the role was
          self-assigned. The list is capped per collection and does not include later edits by other users.
        </p>
        {reviewErr && <p role="alert" style={{ color: 'var(--status-danger-fg)', fontSize: 'var(--text-sm)' }}>{reviewErr}</p>}
        {!review && !reviewErr && <p style={muted}>Loading…</p>}
        {review && review.length === 0 && <p style={{ ...muted, margin: 0 }}>Nothing to review.</p>}
        {review && review.length > 0 && (
          <div style={{ overflowX: 'auto' }}>
            <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 'var(--text-xs)' }}>
              <caption style={{ textAlign: 'left', ...muted, margin: '0 0 6px' }}>{review.length} document(s) to review</caption>
              <thead>
                <tr>
                  {['Collection', 'Document (user id)', 'Created by', 'Updated by'].map((h) => (
                    <th key={h} scope="col" style={{ textAlign: 'left', padding: '6px 8px', borderBottom: '1px solid var(--border-subtle)', color: 'var(--text-secondary)', fontWeight: 'var(--font-medium)' }}>{h}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {review.map((r) => (
                  <tr key={`${r.collection}/${r.doc_id}`}>
                    {[r.collection, r.doc_id, r.created_by ?? '—', r.updated_by ?? '—'].map((v, i) => (
                      <td key={i} style={{ padding: '6px 8px', borderBottom: '1px solid var(--border-subtle)', fontFamily: 'var(--font-mono, monospace)', color: 'var(--text-primary)', wordBreak: 'break-all' }}>{v}</td>
                    ))}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </div>
    </div>
  );
}

function ModeRow({
  projectId,
  service,
  mode,
  version,
  onChanged,
}: {
  projectId: string;
  service: EnforcedService;
  mode: EnforcementMode;
  version: string;
  onChanged: () => void;
}) {
  // Pending change awaiting confirmation; both directions are confirmed.
  const [confirming, setConfirming] = useState<{ target: EnforcementMode; version: string } | null>(null);
  const panelRef = useRef<HTMLDivElement>(null);
  const [busy, setBusy] = useState(false);
  const [err, setErr] = useState<string | null>(null);
  const enforced = mode === 'enforced';
  const id = `security-mode-${service}`;

  const apply = async () => {
    if (!confirming) return;
    setBusy(true);
    setErr(null);
    try {
      await securityService.setMode(projectId, service, confirming.target, confirming.version);
      setConfirming(null);
      onChanged();
    } catch (e) {
      if ((e as { code?: string })?.code === 'VERSION_CONFLICT') {
        setConfirming(null);
        onChanged();
      }
      setErr(policyErrorMessage(e, 'Failed to change enforcement mode'));
    } finally {
      setBusy(false);
    }
  };

  useEffect(() => {
    if (confirming) panelRef.current?.focus();
  }, [confirming]);

  const target = confirming?.target;
  return (
    <li style={{ padding: '10px 12px', border: '1px solid var(--border-subtle)', borderRadius: 'var(--radius-md)' }}>
      <div style={{ display: 'flex', alignItems: 'center', gap: 10, flexWrap: 'wrap' }}>
        <label htmlFor={id} style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)', minWidth: 110 }}>
          {SERVICE_LABEL[service]}
        </label>
        <ModeBadge mode={mode} />
        <span style={{ flex: 1 }} />
        <input
          id={id}
          type="checkbox"
          role="switch"
          aria-checked={enforced}
          aria-describedby={`${id}-effect`}
          checked={enforced}
          disabled={busy}
          onChange={(e) => { setErr(null); setConfirming({ target: e.target.checked ? 'enforced' : 'report_only', version }); }}
          style={{ width: 16, height: 16, accentColor: 'var(--accent-primary)' }}
        />
        <span aria-hidden="true" style={{ fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>Enforce</span>
      </div>
      <p id={`${id}-effect`} style={{ ...muted, margin: '6px 0 0' }}>{SERVICE_EFFECT[service]}</p>
      {target && target !== mode && (
        <div
          ref={panelRef}
          tabIndex={-1}
          role="alertdialog"
          aria-label={`${target === 'enforced' ? 'Enforce' : 'Switch to report-only for'} ${SERVICE_LABEL[service]} policies`}
          aria-describedby={`${id}-confirm-text`}
          onKeyDown={(e) => { if (e.key === 'Escape' && !busy) setConfirming(null); }}
          style={{ marginTop: 8, padding: '8px 10px', borderRadius: 'var(--radius-md)', border: '1px solid var(--status-warning-border)', background: 'var(--status-warning-bg)', color: 'var(--status-warning-fg)', fontSize: 'var(--text-xs)', outline: 'none' }}
        >
          <span id={`${id}-confirm-text`}>
            {target === 'enforced'
              ? 'Requests that are only logged today will be refused (403). Review the counts and verify each application flow before enforcing.'
              : 'This weakens security: requests the policies deny will be allowed again and only logged. Use it only temporarily while you fix an integration.'}
          </span>
          <div style={{ display: 'flex', gap: 8, marginTop: 8 }}>
            <button type="button" style={btn(true)} disabled={busy} onClick={apply}>
              {busy ? 'Saving…' : target === 'enforced' ? 'Enforce now' : 'Switch to report-only'}
            </button>
            <button type="button" style={btn()} disabled={busy} onClick={() => setConfirming(null)}>Cancel</button>
          </div>
        </div>
      )}
      {err && <p role="alert" style={{ margin: '6px 0 0', color: 'var(--status-danger-fg)', fontSize: 'var(--text-xs)' }}>{err}</p>}
    </li>
  );
}
