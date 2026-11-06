import { useState } from 'react';
import Modal from '../ui/Modal';
import type { Project } from '../../types/project.types';
import { ARCHIVE_IMPACT } from './projectLifecycle';

interface ArchiveProjectModalProps {
  project: Project | null;
  isOpen: boolean;
  onClose: () => void;
  onArchive: (project: Project) => Promise<void>;
}

/** Confirms archiving, naming the project and explaining the impact. */
export default function ArchiveProjectModal({ project, isOpen, onClose, onArchive }: ArchiveProjectModalProps) {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleClose = () => {
    if (loading) return;
    setError(null);
    onClose();
  };

  const handleConfirm = async () => {
    if (!project || loading) return;
    setLoading(true);
    setError(null);
    try {
      await onArchive(project);
      onClose();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to archive project');
    } finally {
      setLoading(false);
    }
  };

  return (
    <Modal
      isOpen={isOpen}
      onClose={handleClose}
      onConfirm={handleConfirm}
      title={`Archive ${project?.name ?? 'project'}?`}
      confirmLabel="Archive Project"
      cancelLabel="Cancel"
      isLoading={loading}
    >
      <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', lineHeight: 1.6 }}>
        <strong style={{ color: 'var(--text-primary)' }}>{project?.name}</strong> will be archived. {ARCHIVE_IMPACT}
      </p>
      {error && <p role="alert" style={{ fontSize: 'var(--text-sm)', color: 'var(--error)' }}>{error}</p>}
    </Modal>
  );
}
