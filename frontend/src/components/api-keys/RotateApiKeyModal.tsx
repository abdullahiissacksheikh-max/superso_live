import { useState } from 'react';
import type { APIKey } from '../../types/api-key.types';
import ApiKeyRevealModal from './ApiKeyRevealModal';

interface RotateApiKeyModalProps {
  apiKey: APIKey | null;
  isOpen: boolean;
  isSubmitting: boolean;
  onClose: () => void;
  onRotate: (keyId: string) => Promise<string>; // returns the plain key
}

export default function RotateApiKeyModal({ apiKey, isOpen, isSubmitting, onClose, onRotate }: RotateApiKeyModalProps) {
  const [plainKey, setPlainKey] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  // The reveal branch is checked BEFORE the isOpen/apiKey guard: once a new
  // secret exists it is shown until the user dismisses it, so a parent that
  // clears its rotate target can never unmount an uncopied secret.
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
      style={{
        position: 'fixed', inset: 0, zIndex: 100,
        backgroundColor: 'rgba(0,0,0,0.5)',
        display: 'flex', alignItems: 'center', justifyContent: 'center',
        padding: '16px',
      }}
      onClick={(e) => { if (e.target === e.currentTarget && !isSubmitting) { setError(null); onClose(); } }}
    >
      <div style={{
        width: '100%', maxWidth: 460,
        backgroundColor: 'var(--bg-primary)',
        border: '1px solid var(--border-default)',
        borderRadius: 'var(--radius-xl)',
        boxShadow: 'var(--shadow-xl)',
        padding: '28px 32px',
      }}>
        {/* Icon */}
        <div style={{
          width: 40, height: 40, borderRadius: 'var(--radius-md)',
          backgroundColor: 'rgba(217,119,6,0.1)',
          display: 'flex', alignItems: 'center', justifyContent: 'center',
          margin: '0 0 16px',
        }}>
          <RotateIcon />
        </div>

        <h2 style={{ fontSize: 'var(--text-base)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', letterSpacing: '-0.02em', marginBottom: 8 }}>
          Rotate API Key
        </h2>
        <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', lineHeight: 1.6, marginBottom: 8 }}>
          Rotating <strong style={{ color: 'var(--text-primary)' }}>{apiKey.name}</strong> will immediately invalidate the current key. Any application using it will stop working until updated with the new key.
        </p>
        <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', lineHeight: 1.6, marginBottom: 24 }}>
          The new key will be shown after rotation and can be copied again from the key menu.
        </p>

        {error && (
          <div style={{ padding: '10px 14px', borderRadius: 'var(--radius-md)', backgroundColor: 'var(--error-bg)', border: '1px solid var(--error)', color: 'var(--error)', fontSize: 'var(--text-sm)', marginBottom: 16 }}>
            {error}
          </div>
        )}

        <div style={{ display: 'flex', gap: 10, justifyContent: 'flex-end' }}>
          <button
            onClick={() => { setError(null); onClose(); }}
            disabled={isSubmitting}
            style={{ height: 36, padding: '0 16px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', backgroundColor: 'transparent', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', cursor: 'pointer' }}
          >
            Cancel
          </button>
          <button
            onClick={handleRotate}
            disabled={isSubmitting}
            style={{ height: 36, padding: '0 20px', borderRadius: 'var(--radius-md)', border: 'none', backgroundColor: '#d97706', color: '#fff', fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', cursor: 'pointer', opacity: isSubmitting ? 0.6 : 1 }}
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
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="#d97706" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <polyline points="23 4 23 10 17 10" />
      <path d="M20.49 15a9 9 0 1 1-2.12-9.36L23 10" />
    </svg>
  );
}
