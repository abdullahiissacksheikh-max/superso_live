import { useId, useState } from 'react';
import { parseOAuthRedirects } from './oauthRedirects';

interface Props {
  providerLabel: string;
  /** Server-issued callback URL; null/absent means OAuth is not configured on this server. */
  callbackURL: string | null | undefined;
  redirectURLs: string[];
  onRedirectURLsChange: (urls: string[]) => void;
  allowRegistration: boolean;
  onAllowRegistrationChange: (v: boolean) => void;
}

// Callback URL (read-only), exact return URL allowlist editor and the
// new-account toggle shared by the Google and Facebook provider dialogs.
export default function OAuthProviderOptions({ callbackURL, providerLabel, redirectURLs, onRedirectURLsChange, allowRegistration, onAllowRegistrationChange }: Props) {
  const ids = { callback: useId(), list: useId(), draft: useId(), hint: useId(), reg: useId() };
  const [draft, setDraft] = useState('');
  const [draftError, setDraftError] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);
  const callback = callbackURL?.trim() || null;

  function add() {
    const value = draft.trim();
    if (!value) return;
    try {
      parseOAuthRedirects([...redirectURLs, value].join('\n'));
      onRedirectURLsChange([...redirectURLs, value]);
      setDraft('');
      setDraftError(null);
    } catch (e) {
      setDraftError(e instanceof Error ? e.message : 'Invalid return URL');
    }
  }

  async function copy() {
    if (!callback) return;
    try { await navigator.clipboard.writeText(callback); setCopied(true); } catch { setCopied(false); }
  }

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>
      <div>
        <label htmlFor={ids.callback} style={labelStyle}>Callback URL to register with {providerLabel}</label>
        {callback ? (
          <div style={{ display: 'flex', gap: 8 }}>
            <input id={ids.callback} readOnly value={callback} onFocus={e => e.currentTarget.select()}
              style={{ ...inputStyle, fontFamily: 'var(--font-mono)', fontSize: 'var(--text-xs)' }} />
            {typeof navigator !== 'undefined' && navigator.clipboard && (
              <button type="button" onClick={copy} style={smallBtn} aria-label="Copy callback URL">{copied ? 'Copied' : 'Copy'}</button>
            )}
          </div>
        ) : (
          <div id={ids.callback} role="note" style={{ padding: '10px 12px', borderRadius: 'var(--radius-md)', border: '1px solid var(--status-warning-border)', backgroundColor: 'var(--status-warning-bg)', color: 'var(--status-warning-fg)', fontSize: 'var(--text-xs)' }}>
            OAuth is not configured on this server.
          </div>
        )}
        {callback && <p style={hintStyle}>Add this exact URL as an authorised redirect URI in the {providerLabel} developer console.</p>}
      </div>

      <div>
        <span id={ids.list} style={labelStyle}>Allowed return URLs</span>
        {redirectURLs.length === 0 ? (
          <p style={{ ...hintStyle, marginTop: 0 }}>No return URLs. Sign-in cannot return users to your app until you add one.</p>
        ) : (
          <ul aria-labelledby={ids.list} style={{ listStyle: 'none', margin: '0 0 8px', padding: 0, display: 'flex', flexDirection: 'column', gap: 6 }}>
            {redirectURLs.map(url => (
              <li key={url} style={{ display: 'flex', alignItems: 'center', gap: 8, padding: '6px 6px 6px 10px', border: '1px solid var(--border-default)', borderRadius: 'var(--radius-md)', backgroundColor: 'var(--bg-tertiary)' }}>
                <span style={{ flex: 1, minWidth: 0, overflowWrap: 'anywhere', fontFamily: 'var(--font-mono)', fontSize: 'var(--text-xs)', color: 'var(--text-primary)' }}>{url}</span>
                <button type="button" style={smallBtn} aria-label={`Remove return URL ${url}`} onClick={() => onRedirectURLsChange(redirectURLs.filter(u => u !== url))}>Remove</button>
              </li>
            ))}
          </ul>
        )}
        <div style={{ display: 'flex', gap: 8 }}>
          <input id={ids.draft} aria-label="New return URL" aria-describedby={ids.hint} aria-invalid={draftError ? true : undefined}
            placeholder="https://app.example.com/auth/callback" value={draft}
            onChange={e => { setDraft(e.target.value); setDraftError(null); }}
            onKeyDown={e => { if (e.key === 'Enter') { e.preventDefault(); add(); } }}
            style={inputStyle} />
          <button type="button" onClick={add} style={smallBtn}>Add URL</button>
        </div>
        {draftError && <p role="alert" style={{ ...hintStyle, color: 'var(--status-danger-fg)' }}>{draftError}</p>}
        <p id={ids.hint} style={hintStyle}>
          Exact URLs only, up to 20. Use HTTPS, loopback HTTP for local development, or an app scheme such as com.example.app://callback. Wildcards and fragments are not allowed.
        </p>
      </div>

      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 12 }}>
        <div>
          <span id={ids.reg} style={{ fontSize: 'var(--text-sm)', color: 'var(--text-primary)' }}>Allow new accounts</span>
          <p style={{ ...hintStyle, margin: '2px 0 0' }}>When off, only existing users can sign in with {providerLabel}.</p>
        </div>
        <button type="button" role="switch" aria-checked={allowRegistration} aria-labelledby={ids.reg}
          onClick={() => onAllowRegistrationChange(!allowRegistration)}
          style={{
            width: 40, height: 22, flexShrink: 0, borderRadius: 'var(--radius-full)', padding: 2, cursor: 'pointer',
            backgroundColor: allowRegistration ? 'var(--accent)' : 'var(--bg-tertiary)', border: '1px solid var(--border-default)',
            display: 'flex', alignItems: 'center',
          }}>
          <span style={{ width: 16, height: 16, borderRadius: '50%', backgroundColor: allowRegistration ? '#fff' : 'var(--text-tertiary)', transform: allowRegistration ? 'translateX(18px)' : 'none', transition: 'transform var(--transition-fast)' }} />
        </button>
      </div>
    </div>
  );
}

const labelStyle: React.CSSProperties = {
  display: 'block', fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)', color: 'var(--text-secondary)',
  marginBottom: 6, textTransform: 'uppercase', letterSpacing: '0.04em',
};
const hintStyle: React.CSSProperties = { margin: '6px 0 0', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' };
const inputStyle: React.CSSProperties = {
  flex: 1, minWidth: 0, width: '100%', height: 36, padding: '0 10px', borderRadius: 'var(--radius-md)',
  border: '1px solid var(--border-default)', backgroundColor: 'var(--bg-tertiary)', color: 'var(--text-primary)',
  fontSize: 'var(--text-sm)', boxSizing: 'border-box',
};
const smallBtn: React.CSSProperties = {
  height: 32, padding: '0 12px', flexShrink: 0, borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)',
  backgroundColor: 'transparent', color: 'var(--text-secondary)', fontSize: 'var(--text-xs)', cursor: 'pointer',
};
