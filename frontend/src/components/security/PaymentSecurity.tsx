import { useEffect, useState } from 'react';
import { sdkEndpoint } from '../../services/api';
import { securityService } from '../../services/security.service';
import { MAX_CALLBACK_HOSTS, normalizeCallbackHost, policyErrorMessage } from '../../services/securityApi';
import { copyToClipboard } from '../api-keys/clipboard';

const card: React.CSSProperties = {
  border: '1px solid var(--border-default)',
  borderRadius: 'var(--radius-lg)',
  backgroundColor: 'var(--bg-secondary)',
  padding: '16px 18px',
  marginTop: 20,
};

const input: React.CSSProperties = {
  flex: 1,
  minWidth: 0,
  height: 34,
  padding: '0 10px',
  borderRadius: 'var(--radius-md)',
  border: '1px solid var(--border-default)',
  background: 'var(--bg-input)',
  color: 'var(--text-primary)',
  fontSize: 'var(--text-sm)',
  boxSizing: 'border-box',
};

const btn = (primary = false): React.CSSProperties => ({
  height: 34,
  padding: '0 14px',
  borderRadius: 'var(--radius-md)',
  border: primary ? 'none' : '1px solid var(--border-default)',
  background: primary ? 'var(--accent)' : 'transparent',
  color: primary ? 'var(--text-on-accent)' : 'var(--text-secondary)',
  fontSize: 'var(--text-xs)',
  fontWeight: 'var(--font-medium)',
  cursor: 'pointer',
  flexShrink: 0,
});

const heading: React.CSSProperties = {
  margin: '0 0 4px',
  fontSize: 'var(--text-sm)',
  fontWeight: 'var(--font-semibold)',
  color: 'var(--text-primary)',
};

const note: React.CSSProperties = { margin: '0 0 12px', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', lineHeight: 1.6 };

/** Stripe webhook endpoint to register in the Stripe Dashboard (POST /v1/stripe/webhook/:projectId). */
export function StripeWebhookEndpoint({ projectId, hasSecret }: { projectId: string; hasSecret: boolean }) {
  const url = sdkEndpoint(`stripe/webhook/${encodeURIComponent(projectId)}`).toString();
  const [status, setStatus] = useState('');
  return (
    <section aria-labelledby="stripe-webhook-endpoint" style={{ marginBottom: 16 }}>
      <h3 id="stripe-webhook-endpoint" style={heading}>Webhook endpoint</h3>
      <p style={note}>
        Add this URL as an endpoint in the Stripe Dashboard → Developers → Webhooks, then paste its signing secret below.
        Signing secret: <strong>{hasSecret ? 'set' : 'not set'}</strong>.
      </p>
      <div style={{ display: 'flex', gap: 8 }}>
        <input readOnly value={url} aria-label="Stripe webhook endpoint URL" style={{ ...input, fontFamily: 'var(--font-mono, monospace)', fontSize: 'var(--text-xs)' }} onFocus={(e) => e.currentTarget.select()} />
        <button
          type="button"
          style={btn()}
          onClick={async () => {
            const r = await copyToClipboard(url);
            setStatus(r.ok ? 'Copied.' : 'Copy failed: select the URL and copy it manually.');
          }}
        >
          Copy
        </button>
      </div>
      <span role="status" style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>{status}</span>
    </section>
  );
}

/** Refund / merchant-operation requirements (payments:server gate). */
export function MerchantOperationsNote() {
  return (
    <p style={{ ...note, margin: '0 0 12px', padding: '8px 10px', borderRadius: 'var(--radius-md)', border: '1px solid var(--status-info-border)', background: 'var(--status-info-bg)', color: 'var(--status-info-fg)' }}>
      Refunds and other merchant operations require a trusted server key (or a legacy key with <code>payments:server</code>),
      or a signed-in user allowed by the <code>payments.merchant</code> policy below. Never call them with a key embedded in a client app.
    </p>
  );
}

/** WaafiPay HPP callback host allowlist (GET/PUT …/payment/gateway/callback-hosts). */
export function WaafiCallbackHosts({ projectId, connected }: { projectId: string; connected: boolean }) {
  const [hosts, setHosts] = useState<string[] | null>(null);
  const [draft, setDraft] = useState<string[]>([]);
  const [entry, setEntry] = useState('');
  const [err, setErr] = useState<string | null>(null);
  const [status, setStatus] = useState('');
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    if (!connected) return;
    securityService
      .getCallbackHosts(projectId)
      .then((h) => { setHosts(h); setDraft(h); })
      .catch((e) => setErr(policyErrorMessage(e, 'Failed to load callback hosts')));
  }, [projectId, connected]);

  const add = () => {
    const r = normalizeCallbackHost(entry);
    if ('error' in r) { setErr(r.error); return; }
    if (draft.length >= MAX_CALLBACK_HOSTS && !draft.includes(r.value)) { setErr(`At most ${MAX_CALLBACK_HOSTS} hosts.`); return; }
    setErr(null);
    setDraft((d) => (d.includes(r.value) ? d : [...d, r.value]));
    setEntry('');
  };

  const save = async () => {
    setBusy(true);
    setErr(null);
    setStatus('');
    try {
      const saved = await securityService.setCallbackHosts(projectId, draft);
      setHosts(saved);
      setDraft(saved);
      setStatus('Saved.');
    } catch (e) {
      const code = (e as { code?: string }).code;
      setErr(code === 'INVALID_CALLBACK_HOST'
        ? 'Callback hosts must be host names such as shop.example.com or *.example.com (no scheme, port or path; at most 20).'
        : policyErrorMessage(e, 'Failed to save callback hosts'));
    } finally {
      setBusy(false);
    }
  };

  const dirty = hosts !== null && JSON.stringify(draft) !== JSON.stringify(hosts);

  return (
    <section aria-labelledby="waafi-callback-hosts" style={card}>
      <h3 id="waafi-callback-hosts" style={heading}>Hosted payment page callback hosts</h3>
      <p style={note}>
        Success and failure URLs passed to the hosted payment page must use one of these hosts (https).
        {' '}<strong>Empty list = transition mode:</strong> any https host is accepted and logged. Add your shop's hosts to enforce.
      </p>
      {!connected && <p style={note}>Connect WaafiPay first.</p>}
      {connected && hosts === null && !err && <p style={note}>Loading…</p>}
      {connected && hosts !== null && (
        <>
          <div style={{ display: 'flex', gap: 8, marginBottom: 8 }}>
            <input
              value={entry}
              aria-label="Callback host"
              placeholder="shop.example.com or *.example.com"
              style={input}
              disabled={busy}
              onChange={(e) => setEntry(e.target.value)}
              onKeyDown={(e) => { if (e.key === 'Enter') { e.preventDefault(); add(); } }}
            />
            <button type="button" style={btn()} onClick={add} disabled={busy || !entry.trim()}>Add</button>
          </div>
          {draft.length === 0 ? (
            <p style={{ ...note, fontStyle: 'italic' }}>No hosts: transition mode.</p>
          ) : (
            <ul aria-label="Allowed callback hosts" style={{ listStyle: 'none', padding: 0, margin: '0 0 10px', display: 'flex', flexWrap: 'wrap', gap: 6 }}>
              {draft.map((h) => (
                <li key={h} style={{ display: 'inline-flex', alignItems: 'center', gap: 6, padding: '3px 10px', borderRadius: 'var(--radius-full)', border: '1px solid var(--border-default)', fontSize: 'var(--text-xs)', fontFamily: 'var(--font-mono, monospace)', color: 'var(--text-secondary)' }}>
                  {h}
                  <button type="button" aria-label={`Remove ${h}`} disabled={busy} onClick={() => setDraft((d) => d.filter((x) => x !== h))} style={{ background: 'none', border: 'none', cursor: 'pointer', color: 'var(--text-tertiary)', padding: 0 }}>✕</button>
                </li>
              ))}
            </ul>
          )}
          <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
            <button type="button" style={{ ...btn(true), opacity: dirty && !busy ? 1 : 0.6 }} disabled={!dirty || busy} onClick={save}>
              {busy ? 'Saving…' : 'Save hosts'}
            </button>
            {dirty && <button type="button" style={btn()} disabled={busy} onClick={() => { setDraft(hosts); setErr(null); }}>Discard</button>}
            <span role="status" style={{ fontSize: 'var(--text-xs)', color: 'var(--status-success-fg)' }}>{status}</span>
          </div>
        </>
      )}
      {err && <p role="alert" style={{ margin: '8px 0 0', color: 'var(--error)', fontSize: 'var(--text-xs)' }}>{err}</p>}
    </section>
  );
}
