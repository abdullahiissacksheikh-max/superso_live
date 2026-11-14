import { useState } from 'react';
import type { APIKey } from '../../types/api-key.types';
import ApiKeyRevealModal from './ApiKeyRevealModal';
import { useDialogAccessibility } from '../ui/useDialogAccessibility';

interface RotateApiKeyModalProps {
  apiKey: APIKey | null;
  isOpen: boolean;
  isSubmitting: boolean;
  onClose: () => void;
  onRotate: (keyId: string) => Promise<string>;
}

export default function RotateApiKeyModal({ apiKey, isOpen, isSubmitting, onClose, onRotate }: RotateApiKeyModalProps) {
  const [plainKey, setPlainKey] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  const handleClose = () => {
    if (isSubmitting) return;
    setError(null);
    onClose();
  };

  const dialogRef = useDialogAccessibility<HTMLDivElement>({
    isOpen: Boolean(isOpen && apiKey && !plainKey),
    onClose: handleClose,
    isDismissDisabled: isSubmitting,
    preferCancelFocus: true,
  });

  if (plainKey) {
    return (
      <ApiKeyRevealModal
        isOpen
        origin="rotated"
        plainKey={plainKey}
        onDone={() => {
          setPlainKey(null);
          setError(null);
          onClose();
        }}
      />
    );
  }

  if (!isOpen || !apiKey) return null;

  const handleRotate = async () => {
    setError(null);
    try {
      const key = await onRotate(apiKey.id);
      setPlainKey(key);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Rotation failed');
    }
  };

  return (
    <div
      ref={dialogRef}
      role="dialog"
      aria-modal="true"
      aria-labelledby="rotate-api-key-title"
      tabIndex={-1}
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
        outline: 'none',
      }}
      onClick={(e) => {
        if (e.target === e.currentTarget && !isSubmitting) {
          handleClose();
        }
      }}
    >
      <div
        style={{
          width: '100%',
          maxWidth: 460,
          backgroundColor: 'var(--bg-surface)',
          border: '1px solid var(--border-subtle)',
          borderRadius: 'var(--radius-xl)',
          boxShadow: 'var(--shadow-xl)',
          padding: '28px',
        }}
      >
        <div
          style={{
            width: 40,
            height: 40,
            borderRadius: 'var(--radius-md)',
            backgroundColor: 'var(--status-warning-bg)',
            border: '1px solid var(--status-warning-border)',
            color: 'var(--status-warning-fg)',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            margin: '0 0 16px',
          }}
        >
          <RotateIcon />
        </div>

        <h2
          id="rotate-api-key-title"
          style={{
            fontSize: 'var(--text-base)',
            fontWeight: 'var(--font-semibold)',
            color: 'var(--text-primary)',
            letterSpacing: '-0.02em',
            marginBottom: 8,
          }}
        >
          Rotate API Key
        </h2>
        <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', lineHeight: 1.6, marginBottom: 8 }}>
          Rotating <strong style={{ color: 'var(--text-primary)' }}>{apiKey.name}</strong> will immediately invalidate the current key. Any application using it will stop working until updated with the new key.
        </p>
        <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', lineHeight: 1.6, marginBottom: 24 }}>
          The new key will be shown after rotation and can be copied again from the key menu.
        </p>

        {error && (
          <div
            style={{
              padding: '10px 14px',
              borderRadius: 'var(--radius-md)',
              backgroundColor: 'var(--status-danger-bg)',
              border: '1px solid var(--status-danger-border)',
              color: 'var(--status-danger-fg)',
              fontSize: 'var(--text-sm)',
              marginBottom: 16,
            }}
          >
            {error}
          </div>
        )}

        <div style={{ display: 'flex', gap: 10, justifyContent: 'flex-end', flexWrap: 'wrap' }}>
          <button
            type="button"
            onClick={() => {
              setError(null);
              onClose();
            }}
            disabled={isSubmitting}
            style={{
              height: 36,
              padding: '0 16px',
              borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-subtle)',
              backgroundColor: 'var(--bg-surface)',
              color: 'var(--text-secondary)',
              fontSize: 'var(--text-sm)',
              fontWeight: 'var(--font-medium)',
              cursor: 'pointer',
            }}
          >
            Cancel
          </button>
          <button
            type="button"
            onClick={handleRotate}
            disabled={isSubmitting}
            style={{
              height: 36,
              padding: '0 20px',
              borderRadius: 'var(--radius-md)',
              border: '1px solid var(--status-warning-border)',
              backgroundColor: 'var(--status-warning-bg)',
              color: 'var(--status-warning-fg)',
              fontSize: 'var(--text-sm)',
              fontWeight: 'var(--font-semibold)',
              cursor: 'pointer',
              opacity: isSubmitting ? 0.6 : 1,
            }}
          >
            {isSubmitting ? 'Rotating…' : 'Rotate Key'}
          </button>
        </div>
      </div>
    </div>
  );
}

function RotateIcon() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <polyline points="23 4 23 10 17 10" />
      <path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10" />
    </svg>
  );
}
