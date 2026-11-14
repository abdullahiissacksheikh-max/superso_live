import { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { adminService } from '../../services/admin.service';
import { useAuth } from '../../store/authStore';
import AppLayout from '../../layouts/AppLayout';
import Modal from '../../components/ui/Modal';

const CONFIRMATION_WORD = 'DELETE';

export default function DeleteAccount() {
  const { logout } = useAuth();
  const navigate = useNavigate();

  const [modalOpen, setModalOpen] = useState(false);
  const [confirmInput, setConfirmInput] = useState('');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const handleOpenModal = () => {
    setConfirmInput('');
    setError(null);
    setModalOpen(true);
  };

  const handleCloseModal = () => {
    if (loading) return;
    setModalOpen(false);
    setConfirmInput('');
    setError(null);
  };

  const handleConfirm = async () => {
    if (confirmInput !== CONFIRMATION_WORD) return;

    setError(null);
    setLoading(true);
    try {
      await adminService.deleteAccount();
      await logout();
      navigate('/login', { replace: true });
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to delete account');
      setLoading(false);
    }
  };

  return (
    <AppLayout>
      <div className="ss-page" style={{ maxWidth: 760 }}>
        {/* Account Navigation Tabs */}
        <AccountTabs active="delete" />

        {/* Heading */}
        <div style={{ marginBottom: 24 }}>
          <h1 className="ss-page-title">Delete Account</h1>
          <p className="ss-page-subtitle">
            Permanently remove your developer account and all associated profile data.
          </p>
        </div>

        {/* Danger zone card */}
        <div
          className="ss-card"
          style={{
            border: '1px solid var(--status-danger-border)',
            overflow: 'hidden',
          }}
        >
          {/* Card header */}
          <div
            style={{
              padding: '14px 20px',
              backgroundColor: 'var(--status-danger-bg)',
              borderBottom: '1px solid var(--status-danger-border)',
              display: 'flex',
              alignItems: 'center',
              gap: 8,
            }}
          >
            <WarningIcon />
            <span
              style={{
                fontSize: 'var(--text-sm)',
                fontWeight: 'var(--font-semibold)',
                color: 'var(--status-danger-fg)',
                letterSpacing: '-0.01em',
              }}
            >
              Danger Zone
            </span>
          </div>

          {/* Card body */}
          <div style={{ padding: '24px' }}>
            <p
              style={{
                fontSize: 'var(--text-sm)',
                color: 'var(--text-secondary)',
                lineHeight: 1.65,
                marginBottom: 20,
              }}
            >
              Deleting your account is <strong style={{ color: 'var(--text-primary)' }}>permanent and irreversible</strong>.
              Your profile, settings, and all data associated with this account will be
              removed immediately. This action cannot be undone.
            </p>

            <button
              type="button"
              onClick={handleOpenModal}
              style={{
                height: 38,
                padding: '0 16px',
                borderRadius: 'var(--radius-md)',
                border: '1px solid var(--status-danger-border)',
                backgroundColor: 'var(--status-danger-bg)',
                color: 'var(--status-danger-fg)',
                fontSize: 'var(--text-sm)',
                fontWeight: 'var(--font-medium)',
                cursor: 'pointer',
                transition: 'all var(--transition-fast)',
                display: 'inline-flex',
                alignItems: 'center',
                gap: 6,
              }}
            >
              <TrashIcon />
              Delete my account
            </button>
          </div>
        </div>

        {/* Top-level error */}
        {error && !modalOpen && (
          <div
            role="alert"
            style={{
              marginTop: 16,
              padding: '10px 14px',
              borderRadius: 'var(--radius-md)',
              backgroundColor: 'var(--status-danger-bg)',
              border: '1px solid var(--status-danger-border)',
              color: 'var(--status-danger-fg)',
              fontSize: 'var(--text-sm)',
            }}
          >
            {error}
          </div>
        )}
      </div>

      {/* Confirmation modal */}
      <Modal
        isOpen={modalOpen}
        onClose={handleCloseModal}
        onConfirm={handleConfirm}
        title="Delete your account?"
        confirmLabel="Delete Account"
        cancelLabel="Cancel"
        variant="danger"
        isLoading={loading}
        confirmDisabled={confirmInput !== CONFIRMATION_WORD}
      >
        <p
          style={{
            fontSize: 'var(--text-sm)',
            color: 'var(--text-secondary)',
            lineHeight: 1.6,
          }}
        >
          This action is <strong style={{ color: 'var(--text-primary)' }}>permanent</strong>.
          To confirm, type <strong style={{ color: 'var(--status-danger-fg)', fontFamily: 'var(--font-mono)' }}>{CONFIRMATION_WORD}</strong> in the field below.
        </p>

        <input
          type="text"
          value={confirmInput}
          onChange={(e) => setConfirmInput(e.target.value)}
          placeholder={CONFIRMATION_WORD}
          autoFocus
          disabled={loading}
          style={{
            height: 38,
            width: '100%',
            padding: '0 12px',
            borderRadius: 'var(--radius-md)',
            border: `1px solid ${confirmInput === CONFIRMATION_WORD ? 'var(--status-danger-fg)' : 'var(--border-control)'}`,
            backgroundColor: 'var(--bg-input)',
            color: 'var(--text-primary)',
            fontSize: 'var(--text-sm)',
            fontFamily: 'var(--font-mono)',
            letterSpacing: '0.05em',
            outline: 'none',
            transition: 'border-color var(--transition-fast)',
          }}
        />

        {error && (
          <p style={{ fontSize: 'var(--text-sm)', color: 'var(--status-danger-fg)' }}>{error}</p>
        )}
      </Modal>
    </AppLayout>
  );
}

function AccountTabs({ active }: { active: 'profile' | 'password' | 'delete' }) {
  const tabs = [
    { id: 'profile', label: 'My Profile', to: '/dashboard/profile' },
    { id: 'password', label: 'Change Password', to: '/dashboard/change-password' },
    { id: 'delete', label: 'Delete Account', to: '/dashboard/delete-account' },
  ] as const;

  return (
    <nav aria-label="Account settings" style={{ marginBottom: 24, borderBottom: '1px solid var(--border-subtle)' }}>
      <div className="ss-module-tabs-scroll">
        <div className="ss-module-tabs">
          {tabs.map((tab) => (
            <Link
              key={tab.id}
              to={tab.to}
              aria-current={active === tab.id ? 'page' : undefined}
              className={`ss-module-tab${active === tab.id ? ' is-active' : ''}`}
            >
              {tab.label}
            </Link>
          ))}
        </div>
      </div>
    </nav>
  );
}

function WarningIcon() {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="var(--status-danger-fg)" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z" />
      <line x1="12" y1="9" x2="12" y2="13" />
      <line x1="12" y1="17" x2="12.01" y2="17" />
    </svg>
  );
}

function TrashIcon() {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <polyline points="3 6 5 6 21 6" />
      <path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6m3 0V4a1 1 0 0 1 1-1h4a1 1 0 0 1 1 1v2" />
    </svg>
  );
}
