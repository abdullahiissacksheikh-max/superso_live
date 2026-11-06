import { useState } from 'react';
import type { APIKey } from '../../types/api-key.types';

interface DeleteApiKeyModalProps {
  apiKey: APIKey | null;
  isOpen: boolean;
  isSubmitting: boolean;
  onClose: () => void;
  onDelete: (keyId: string) => Promise<void>;
}

export default function DeleteApiKeyModal({ apiKey, isOpen, isSubmitting, onClose, onDelete }: DeleteApiKeyModalProps) {
  const [confirmation, setConfirmation] = useState('');
  const [error, setError] = useState<string | null>(null);

  if (!isOpen || !apiKey) return null;

  const canDelete = confirmation === 'DELETE';

  const handleDelete = async () => {
    if (!canDelete) return;
    setError(null);
    try {
      await onDelete(apiKey.id);
      setConfirmation('');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Deletion failed');
    }
  };

  const handleClose = () => {
    if (isSubmitting) return;
    setConfirmation('');
    setError(null);
    onClose();
  };

  return (
    <div
      style={{
        position: 'fixed', inset: 0, zIndex: 100,
        backgroundColor: 'rgba(0,0,0,0.5)',
        display: 'flex', alignItems: 'center', justifyContent: 'center',
        padding: '16px',
      }}
      onClick={(e) => { if (e.target === e.currentTarget) handleClose(); }}
    >
      <div style={{
        width: '100%', maxWidth: 460,
        backgroundColor: 'var(--bg-primary)',
        border: '1px solid var(--error)',
        borderRadius: 'var(--radius-xl)',
        boxShadow: 'var(--shadow-xl)',
        padding: '28px 32px',
      }}>
        {/* Icon */}
        <div style={{
          width: 40, height: 40, borderRadius: 'var(--radius-md)',
          backgroundColor: 'var(--error-bg)',
          display: 'flex', alignItems: 'center', justifyContent: 'center',
          margin: '0 0 16px',
        }}>
          <DeleteIcon />
        </div>

        <h2 style={{ fontSize: 'var(--text-base)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', letterSpacing: '-0.02em', marginBottom: 8 }}>
          Delete API Key
        </h2>
        <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', lineHeight: 1.6, marginBottom: 20 }}>
          This will permanently delete <strong style={{ color: 'var(--text-primary)' }}>{apiKey.name}</strong>. This action is irreversible and cannot be undone.
        </p>

        {/* Confirmation input */}
        <div style={{ marginBottom: 20 }}>
          <label style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', display: 'block', marginBottom: 8 }}>
            Type <strong style={{ color: 'var(--text-primary)', fontFamily: 'var(--font-mono)' }}>DELETE</strong> to confirm
          </label>
          <input
            type="text"
            value={confirmation}
            onChange={(e) => setConfirmation(e.target.value)}
            placeholder="DELETE"
            disabled={isSubmitting}
            style={{
              width: '100%', height: 36, padding: '0 12px',
              borderRadius: 'var(--radius-md)',
              border: `1px solid ${canDelete ? 'var(--error)' : 'var(--border-default)'}`,
              backgroundColor: 'var(--bg-secondary)',
              color: 'var(--text-primary)',
              fontSize: 'var(--text-sm)', outline: 'none',
              boxSizing: 'border-box',
              fontFamily: 'var(--font-mono)',
            }}
          />
        </div>

        {error && (
          <div style={{ padding: '10px 14px', borderRadius: 'var(--radius-md)', backgroundColor: 'var(--error-bg)', border: '1px solid var(--error)', color: 'var(--error)', fontSize: 'var(--text-sm)', marginBottom: 16 }}>
            {error}
          </div>
        )}

        <div style={{ display: 'flex', gap: 10, justifyContent: 'flex-end' }}>
          <button onClick={handleClose} disabled={isSubmitting} style={{ height: 36, padding: '0 16px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', backgroundColor: 'transparent', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', cursor: 'pointer' }}>
            Cancel
          </button>
          <button
            onClick={handleDelete}
            disabled={!canDelete || isSubmitting}
            style={{
              height: 36, padding: '0 20px', borderRadius: 'var(--radius-md)',
              border: 'none',
              backgroundColor: canDelete ? 'var(--error)' : 'var(--bg-tertiary)',
              color: canDelete ? '#fff' : 'var(--text-tertiary)',
              fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)',
              cursor: canDelete && !isSubmitting ? 'pointer' : 'not-allowed',
              opacity: isSubmitting ? 0.6 : 1,
              transition: 'all var(--transition-fast)',
            }}
          >
            {isSubmitting ? 'Deleting…' : 'Delete Key'}
          </button>
        </div>
      </div>
    </div>
  );
}

function DeleteIcon() {
  return (
    <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="var(--error)" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <polyline points="3 6 5 6 21 6" />
      <path d="M19 6l-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6" />
      <path d="M10 11v6M14 11v6" />
      <path d="M9 6V4a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v2" />
    </svg>
  );
}
