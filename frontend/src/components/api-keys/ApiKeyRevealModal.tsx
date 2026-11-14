import { useRef, useState } from 'react';
import { copyFailureMessage, copyToClipboard } from './clipboard';
import { useDialogAccessibility } from '../ui/useDialogAccessibility';

interface ApiKeyRevealModalProps {
  isOpen: boolean;
  plainKey: string;
  onDone: () => void;
  origin?: 'created' | 'rotated';
}

export default function ApiKeyRevealModal(props: ApiKeyRevealModalProps) {
  if (!props.isOpen) return null;
  return <OpenApiKeyRevealModal key={props.plainKey} {...props} />;
}

function OpenApiKeyRevealModal({ plainKey, onDone, origin = 'created' }: ApiKeyRevealModalProps) {
  const [copied, setCopied] = useState(false);
  const [copyError, setCopyError] = useState<string | null>(null);
  const keyRef = useRef<HTMLInputElement>(null);
  const dialogRef = useDialogAccessibility<HTMLDivElement>({
    isOpen: true,
    onClose: onDone,
    preferCancelFocus: true,
  });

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
        position: 'fixed',
        inset: 0,
        zIndex: 'var(--z-modal)',
        backgroundColor: 'var(--bg-backdrop)',
        backdropFilter: 'blur(4px)',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        padding: '16px',
      }}
    >
      <div
        ref={dialogRef}
        role="dialog"
        aria-modal="true"
        aria-label="Your API Key"
        tabIndex={-1}
        style={{
          width: '100%',
          maxWidth: 540,
          backgroundColor: 'var(--bg-surface)',
          border: '1px solid var(--border-subtle)',
          borderRadius: 'var(--radius-xl)',
          boxShadow: 'var(--shadow-xl)',
          padding: '28px',
          outline: 'none',
        }}
      >
        {/* Header */}
        <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginBottom: 20 }}>
          <div
            style={{
              width: 38,
              height: 38,
              borderRadius: 'var(--radius-md)',
              backgroundColor: 'var(--status-success-bg)',
              border: '1px solid var(--status-success-border)',
              color: 'var(--status-success-fg)',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              flexShrink: 0,
            }}
          >
            <KeySuccessIcon />
          </div>
          <div>
            <h2
              style={{
                fontSize: 'var(--text-base)',
                fontWeight: 'var(--font-semibold)',
                color: 'var(--text-primary)',
                letterSpacing: '-0.02em',
              }}
            >
              Your API Key
            </h2>
            <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', marginTop: 2 }}>
              {origin === 'rotated'
                ? 'This is the new key. You can copy it again later from the key menu.'
                : 'You can copy this key now or later from the key menu.'}
            </p>
          </div>
        </div>

        {/* Warning banner */}
        <div
          style={{
            display: 'flex',
            alignItems: 'flex-start',
            gap: 10,
            padding: '10px 14px',
            backgroundColor: 'var(--status-warning-bg)',
            border: '1px solid var(--status-warning-border)',
            borderRadius: 'var(--radius-md)',
            marginBottom: 18,
          }}
        >
          <WarningIcon />
          <p style={{ fontSize: 'var(--text-xs)', color: 'var(--status-warning-fg)', lineHeight: 1.55, margin: 0 }}>
            <strong>Keep this key secure.</strong> You can use Copy API Key in the key menu to copy it again. Never share it publicly.
          </p>
        </div>

        {/* Key display */}
        <div
          style={{
            backgroundColor: 'var(--bg-input)',
            border: '1px solid var(--border-control)',
            borderRadius: 'var(--radius-md)',
            padding: '12px 14px',
            marginBottom: 22,
            overflowX: 'auto',
          }}
        >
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
              fontSize: '0.8125rem',
              fontFamily: 'var(--font-mono)',
              color: 'var(--text-primary)',
              letterSpacing: '0.02em',
            }}
          />
        </div>

        {/* Copy result */}
        <div role="status" aria-live="polite" style={{ marginTop: -12, marginBottom: 16, minHeight: 18 }}>
          {copied && (
            <p style={{ fontSize: 'var(--text-xs)', color: 'var(--status-success-fg)', margin: 0, fontWeight: 'var(--font-medium)' }}>
              API key copied to the clipboard.
            </p>
          )}
          {copyError && (
            <p style={{ fontSize: 'var(--text-xs)', color: 'var(--status-danger-fg)', margin: 0, lineHeight: 1.5 }}>
              {copyError}
            </p>
          )}
        </div>

        {/* Actions */}
        <div style={{ display: 'flex', gap: 10, justifyContent: 'flex-end', flexWrap: 'wrap' }}>
          <button
            type="button"
            data-initial-focus="true"
            onClick={handleCopy}
            style={{
              height: 36,
              padding: '0 16px',
              borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-subtle)',
              backgroundColor: 'var(--bg-raised)',
              color: copied ? 'var(--status-success-fg)' : 'var(--text-primary)',
              fontSize: 'var(--text-sm)',
              fontWeight: 'var(--font-medium)',
              cursor: 'pointer',
              display: 'inline-flex',
              alignItems: 'center',
              gap: 6,
            }}
          >
            {copied ? <CheckIcon /> : <CopyIcon />}
            {copied ? 'Copied!' : 'Copy API Key'}
          </button>
          <button
            type="button"
            onClick={onDone}
            style={{
              height: 36,
              padding: '0 20px',
              borderRadius: 'var(--radius-md)',
              border: 'none',
              backgroundColor: 'var(--accent-primary)',
              color: 'var(--text-on-accent)',
              fontSize: 'var(--text-sm)',
              fontWeight: 'var(--font-medium)',
              cursor: 'pointer',
            }}
          >
            Done
          </button>
        </div>
      </div>
    </div>
  );
}

function KeySuccessIcon() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round">
      <path d="M21 2l-2 2m-7.61 7.61a5.5 5.5 0 1 1-7.778 7.778 5.5 5.5 0 0 1 7.777-7.777zm0 0L15.5 7.5m0 0l3 3L22 7l-3-3m-3.5 3.5L19 4" />
    </svg>
  );
}
function WarningIcon() {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="var(--status-warning-fg)" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" style={{ flexShrink: 0, marginTop: 1 }}>
      <path d="M10.29 3.86 1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z" />
      <line x1="12" y1="9" x2="12" y2="13" />
      <line x1="12" y1="17" x2="12.01" y2="17" />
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
