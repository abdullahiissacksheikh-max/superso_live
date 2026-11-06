import { useRef, useState } from 'react';
import { copyFailureMessage, copyToClipboard } from './clipboard';

interface ApiKeyRevealModalProps {
  isOpen: boolean;
  plainKey: string;
  onDone: () => void;
  /** Where this secret came from — only the wording differs. */
  origin?: 'created' | 'rotated';
}

/**
 * One-time reveal of a newly issued API key secret (create or rotate).
 *
 * The secret exists only in this component's props (React state of the
 * caller) and, once the user copies it, in the clipboard. It is never
 * written to browser storage, logs or the URL. Later owner-initiated copying
 * retrieves the encrypted original from the server for that operation only.
 */
export default function ApiKeyRevealModal(props: ApiKeyRevealModalProps) {
  // Mount a fresh reveal for each issued secret. Copy feedback must never carry
  // over from a dismissed key to a newly issued, as-yet-uncopied key.
  if (!props.isOpen) return null;
  return <OpenApiKeyRevealModal key={props.plainKey} {...props} />;
}

function OpenApiKeyRevealModal({ plainKey, onDone, origin = 'created' }: ApiKeyRevealModalProps) {
  const [copied, setCopied] = useState(false);
  const [copyError, setCopyError] = useState<string | null>(null);
  const keyRef = useRef<HTMLInputElement>(null);


  // Success is reported only when the browser confirms the write; a blocked
  // or unsupported clipboard shows how to copy manually instead.
  const handleCopy = async () => {
    setCopyError(null);
    const result = await copyToClipboard(plainKey);
    if (result.ok) {
      setCopied(true);
      return;
    }
    setCopied(false);
    setCopyError(copyFailureMessage(result.reason));
    keyRef.current?.select();
  };

  return (
    <div
      style={{
        position: 'fixed', inset: 0, zIndex: 200,
        backgroundColor: 'rgba(0,0,0,0.5)',
        display: 'flex', alignItems: 'center', justifyContent: 'center',
        padding: '16px',
      }}
    >
      <div role="dialog" aria-modal="true" aria-label="Your API Key" style={{
        width: '100%', maxWidth: 540,
        backgroundColor: 'var(--bg-primary)',
        border: '1px solid var(--border-default)',
        borderRadius: 'var(--radius-xl)',
        boxShadow: 'var(--shadow-xl)',
        padding: '32px',
      }}>
        {/* Header */}
        <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginBottom: 24 }}>
          <div style={{
            width: 36, height: 36, borderRadius: 'var(--radius-md)',
            backgroundColor: 'rgba(22,163,74,0.1)',
            display: 'flex', alignItems: 'center', justifyContent: 'center', flexShrink: 0,
          }}>
            <KeySuccessIcon />
          </div>
          <div>
            <h2 style={{ fontSize: 'var(--text-base)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', letterSpacing: '-0.02em' }}>
              Your API Key
            </h2>
            <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', marginTop: 2 }}>
              {origin === 'rotated'
                ? 'This is the new key. You can copy it again later from the key menu.'
                : 'You can copy this key now or later from the key menu.'}
            </p>
          </div>
        </div>

        {/* Warning banner */}
        <div style={{
          display: 'flex', alignItems: 'flex-start', gap: 10,
          padding: '10px 14px',
          backgroundColor: 'rgba(217,119,6,0.08)',
          border: '1px solid rgba(217,119,6,0.25)',
          borderRadius: 'var(--radius-md)',
          marginBottom: 20,
        }}>
          <WarningIcon />
          <p style={{ fontSize: 'var(--text-xs)', color: '#d97706', lineHeight: 1.55, margin: 0 }}>
            <strong>Keep this key secure.</strong> You can use Copy API Key in the key menu to copy it again. Never share it publicly.
          </p>
        </div>

        {/* Key display */}
        <div style={{
          backgroundColor: 'var(--bg-secondary)',
          border: '1px solid var(--border-default)',
          borderRadius: 'var(--radius-md)',
          padding: '14px 16px',
          marginBottom: 24,
          overflowX: 'auto',
        }}>
          <input
            ref={keyRef}
            type="text"
            autoComplete="off"
            spellCheck={false}
            readOnly
            aria-label="New API key"
            value={plainKey}
            onFocus={(e) => e.currentTarget.select()}
            style={{
              width: '100%',
              border: 'none',
              outline: 'none',
              background: 'transparent',
              padding: 0,
              fontSize: '0.78rem',
              fontFamily: 'var(--font-mono)',
              color: 'var(--text-primary)',
              letterSpacing: '0.02em',
            }}
          />
        </div>

        {/* Copy result — announced, never colour-only */}
        <div role="status" aria-live="polite" style={{ marginTop: -14, marginBottom: 16, minHeight: 18 }}>
          {copied && (
            <p style={{ fontSize: 'var(--text-xs)', color: '#16a34a', margin: 0 }}>
              API key copied to the clipboard.
            </p>
          )}
          {copyError && (
            <p style={{ fontSize: 'var(--text-xs)', color: 'var(--error)', margin: 0, lineHeight: 1.5 }}>
              {copyError}
            </p>
          )}
        </div>

        {/* Actions */}
        <div style={{ display: 'flex', gap: 10, justifyContent: 'flex-end' }}>
          <button
            onClick={handleCopy}
            style={{
              height: 36, padding: '0 16px',
              borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-default)',
              backgroundColor: 'var(--bg-secondary)',
              color: copied ? '#16a34a' : 'var(--text-secondary)',
              fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)',
              cursor: 'pointer',
              display: 'flex', alignItems: 'center', gap: 6,
              transition: 'all var(--transition-fast)',
            }}
          >
            {copied ? <CheckIcon /> : <CopyIcon />}
            {copied ? 'Copied!' : 'Copy API Key'}
          </button>
          <button
            onClick={onDone}
            style={{
              height: 36, padding: '0 20px',
              borderRadius: 'var(--radius-md)',
              border: 'none',
              backgroundColor: 'var(--accent)',
              color: 'var(--text-inverse)',
              fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)',
              cursor: 'pointer',
              transition: 'opacity var(--transition-fast)',
            }}
            onMouseEnter={(e) => { e.currentTarget.style.opacity = '0.85'; }}
            onMouseLeave={(e) => { e.currentTarget.style.opacity = '1'; }}
          >
            Done
          </button>
        </div>
      </div>
    </div>
  );
}

// ── Icons ─────────────────────────────────────────────────────────────────────
function KeySuccessIcon() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="#16a34a" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round">
      <path d="M21 2l-2 2m-7.61 7.61a5.5 5.5 0 1 1-7.778 7.778 5.5 5.5 0 0 1 7.777-7.777zm0 0L15.5 7.5m0 0l3 3L22 7l-3-3m-3.5 3.5L19 4" />
    </svg>
  );
}
function WarningIcon() {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="#d97706" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" style={{ flexShrink: 0, marginTop: 1 }}>
      <path d="M10.29 3.86 1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z" />
      <line x1="12" y1="9" x2="12" y2="13" /><line x1="12" y1="17" x2="12.01" y2="17" />
    </svg>
  );
}
function CopyIcon() {
  return (
    <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round">
      <rect x="9" y="9" width="13" height="13" rx="2" />
      <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1" />
    </svg>
  );
}
function CheckIcon() {
  return (
    <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round">
      <polyline points="20 6 9 17 4 12" />
    </svg>
  );
}
