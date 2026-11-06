import { useState } from 'react';
import Modal from '../ui/Modal';
import type { Project } from '../../types/project.types';
import { DELETE_CATEGORIES, isExternalCleanupFailure } from './projectLifecycle';

interface DeleteProjectModalProps {
  project: Project | null;
  isOpen: boolean;
  onClose: () => void;
  onDelete: (id: string, opts?: { forceExternal?: boolean }) => Promise<void>;
}

export default function DeleteProjectModal({ project, isOpen, onClose, onDelete }: DeleteProjectModalProps) {
  const [confirmInput, setConfirmInput] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  // Set after a failure to remove stored objects from the storage provider:
  // the user may explicitly continue and leave those objects behind.
  const [canForce, setCanForce] = useState(false);
  const [force, setForce] = useState(false);

  const expectedName = project?.name ?? '';
  const isMatch = confirmInput === expectedName;

  const handleClose = () => {
    if (loading) return;
    setConfirmInput('');
    setError(null);
    setCanForce(false);
    setForce(false);
    onClose();
  };

  const handleConfirm = async () => {
    if (!project || !isMatch) return;
    setError(null);
    setLoading(true);
    try {
      await onDelete(project.id, force ? { forceExternal: true } : undefined);
      setConfirmInput('');
      setCanForce(false);
      setForce(false);
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to delete project');
      if (isExternalCleanupFailure(err)) setCanForce(true);
    } finally {
      setLoading(false);
    }
  };

  return (
    <Modal
      isOpen={isOpen}
      onClose={handleClose}
      onConfirm={handleConfirm}
      title="Delete this project?"
      confirmLabel="Delete Project"
      cancelLabel="Cancel"
      variant="danger"
      isLoading={loading}
      confirmDisabled={!isMatch}
    >
      <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', lineHeight: 1.6 }}>
        This will permanently delete{' '}
        <strong style={{ color: 'var(--text-primary)' }}>{expectedName}</strong>{' '}
        and all its data. This action <strong style={{ color: 'var(--error)' }}>cannot be undone</strong>.
      </p>
      <ul style={{ margin: 0, paddingLeft: 18, fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', lineHeight: 1.6 }}>
        {DELETE_CATEGORIES.map((c) => <li key={c}>{c}</li>)}
      </ul>
      <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', lineHeight: 1.5 }}>
        The project is archived first. If any cleanup step fails, nothing is deleted and you can retry.
      </p>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
        <label style={{ fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)', color: 'var(--text-secondary)', textTransform: 'uppercase', letterSpacing: '0.01em' }}>
          Type the project name to confirm
        </label>
        <input
          type="text"
          value={confirmInput}
          onChange={(e) => setConfirmInput(e.target.value)}
          placeholder={expectedName}
          autoFocus
          disabled={loading}
          style={{
            height: 38, width: '100%', padding: '0 12px',
            borderRadius: 'var(--radius-md)',
            border: `1px solid ${isMatch ? 'var(--error)' : 'var(--border-default)'}`,
            backgroundColor: 'var(--bg-primary)',
            color: 'var(--text-primary)',
            fontSize: 'var(--text-sm)', outline: 'none',
            fontFamily: 'var(--font-mono)',
            transition: 'border-color var(--transition-fast)',
          }}
        />
      </div>
      {error && (
        <p role="alert" style={{ fontSize: 'var(--text-sm)', color: 'var(--error)' }}>{error}</p>
      )}
      {canForce && (
        <label style={{ display: 'flex', gap: 8, alignItems: 'flex-start', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', lineHeight: 1.5 }}>
          <input type="checkbox" checked={force} onChange={(e) => setForce(e.target.checked)} disabled={loading} />
          Delete anyway and leave the objects that could not be removed in my storage provider account (I will remove them there).
        </label>
      )}
    </Modal>
  );
}
