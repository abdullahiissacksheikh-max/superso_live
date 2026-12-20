import { ownerProjects } from '../../ownerProjects';
import { useState, useRef, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { useAuth } from '../../store/authStore';

function getInitials(name: string): string {
  return name
    .split(' ')
    .slice(0, 2)
    .map((n) => n[0])
    .join('')
    .toUpperCase();
}

export default function AvatarDropdown() {
  const { admin, logout } = useAuth();
  const navigate = useNavigate();
  const [open, setOpen] = useState(false);
  const [logoutError, setLogoutError] = useState('');
  const [loggingOut, setLoggingOut] = useState(false);
  const containerRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!open) return;
    const handler = (e: MouseEvent) => {
      if (containerRef.current && !containerRef.current.contains(e.target as Node)) {
        setOpen(false);
      }
    };
    document.addEventListener('mousedown', handler);
    return () => document.removeEventListener('mousedown', handler);
  }, [open]);

  useEffect(() => {
    if (!open) return;
    const handler = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setOpen(false);
    };
    document.addEventListener('keydown', handler);
    return () => document.removeEventListener('keydown', handler);
  }, [open]);

  const go = (path: string) => {
    setOpen(false);
    navigate(path);
  };

  const handleLogout = async () => {
    if (loggingOut) return;
    setLoggingOut(true);
    setLogoutError('');
    try {
      await logout();
      setOpen(false);
      navigate('/login', { replace: true });
    } catch (error) {
      setLogoutError(error instanceof Error ? error.message : 'Sign out failed. Please try again.');
    } finally {
      setLoggingOut(false);
    }
  };

  const hasAvatar = Boolean(admin?.avatar_url);
  const displayName = admin?.full_name ?? 'Admin';
  const initials = getInitials(displayName);
  const roleLabel = admin?.role === 'super_admin' ? 'Platform Owner' : 'Developer';

  return (
    <div ref={containerRef} style={{ position: 'relative' }}>
      {logoutError && (
        <p role="alert" style={{ color: 'var(--status-danger-fg)', maxWidth: 260, fontSize: 'var(--text-xs)' }}>
          {logoutError}
        </p>
      )}
      {/* Avatar trigger */}
      <button
        type="button"
        onClick={() => setOpen((p) => !p)}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-label="Account menu"
        style={{
          width: 34,
          height: 34,
          borderRadius: 'var(--radius-full)',
          border: open ? '2px solid var(--accent-primary)' : '1px solid var(--border-subtle)',
          padding: 0,
          overflow: 'hidden',
          cursor: 'pointer',
          flexShrink: 0,
          transition: 'border-color var(--transition-fast), box-shadow var(--transition-fast)',
          boxShadow: open ? '0 0 0 3px var(--accent-subtle)' : 'none',
        }}
      >
        {hasAvatar ? (
          <img
            src={admin!.avatar_url!}
            alt={displayName}
            style={{ width: '100%', height: '100%', objectFit: 'cover' }}
          />
        ) : (
          <div
            style={{
              width: '100%',
              height: '100%',
              backgroundColor: 'var(--accent-primary)',
              color: 'var(--text-on-accent)',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              fontSize: 'var(--text-xs)',
              fontWeight: 'var(--font-semibold)',
              letterSpacing: '0.02em',
              userSelect: 'none',
            }}
          >
            {initials}
          </div>
        )}
      </button>

      {/* Dropdown panel */}
      {open && (
        <div
          role="menu"
          aria-label="Account options"
          style={{
            position: 'absolute',
            top: 'calc(100% + 8px)',
            right: 0,
            minWidth: 228,
            backgroundColor: 'var(--bg-surface)',
            border: '1px solid var(--border-subtle)',
            borderRadius: 'var(--radius-xl)',
            boxShadow: 'var(--shadow-lg)',
            padding: '6px',
            zIndex: 'var(--z-dropdown)',
            display: 'flex',
            flexDirection: 'column',
          }}
        >
          {/* User info header */}
          <div
            style={{
              padding: '10px 12px',
              borderBottom: '1px solid var(--border-subtle)',
              marginBottom: 4,
            }}
          >
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
              <p
                style={{
                  fontSize: 'var(--text-sm)',
                  fontWeight: 'var(--font-semibold)',
                  color: 'var(--text-primary)',
                  letterSpacing: '-0.01em',
                  overflow: 'hidden',
                  textOverflow: 'ellipsis',
                  whiteSpace: 'nowrap',
                }}
              >
                {displayName}
              </p>
              <span className="ss-badge ss-badge--accent" style={{ fontSize: '0.6875rem', padding: '1px 6px' }}>
                {roleLabel}
              </span>
            </div>
            <p
              style={{
                fontSize: 'var(--text-xs)',
                color: 'var(--text-muted)',
                marginTop: 3,
                overflow: 'hidden',
                textOverflow: 'ellipsis',
                whiteSpace: 'nowrap',
              }}
            >
              {admin?.email ?? ''}
            </p>
          </div>

          {admin?.role === 'super_admin' && !admin.must_change_password && (
            <MenuItem
              label="Admin dashboard"
              icon={<ShieldIcon />}
              onClick={() => go('/admin')}
            />
          )}
          {!ownerProjects && <>
          <MenuItem
            label="My Profile"
            icon={<ProfileIcon />}
            onClick={() => go('/dashboard/profile')}
          />
          <MenuItem
            label="Change Password"
            icon={<LockIcon />}
            onClick={() => go('/dashboard/change-password')}
          />

          <Divider />

          <MenuItem
            label="Delete Account"
            icon={<TrashIcon />}
            onClick={() => go('/dashboard/delete-account')}
            variant="danger"
          />

          <Divider />

          </>}
          <MenuItem
            label="Sign Out"
            icon={<SignOutIcon />}
            onClick={() => void handleLogout()}
            disabled={loggingOut}
          />
        </div>
      )}
    </div>
  );
}

function Divider() {
  return (
    <div
      style={{
        height: 1,
        backgroundColor: 'var(--border-subtle)',
        margin: '4px 0',
      }}
    />
  );
}

interface MenuItemProps {
  label: string;
  icon: React.ReactNode;
  onClick: () => void;
  variant?: 'default' | 'danger';
  disabled?: boolean;
}

function MenuItem({ label, icon, onClick, disabled = false, variant = 'default' }: MenuItemProps) {
  const [hovered, setHovered] = useState(false);
  const isDanger = variant === 'danger';

  return (
    <button
      type="button"
      role="menuitem"
      disabled={disabled}
      onClick={onClick}
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
      style={{
        display: 'flex',
        alignItems: 'center',
        gap: 10,
        width: '100%',
        padding: '8px 10px',
        borderRadius: 'var(--radius-md)',
        border: 'none',
        backgroundColor: hovered
          ? isDanger
            ? 'var(--status-danger-bg)'
            : 'var(--bg-raised)'
          : 'transparent',
        color: isDanger
          ? 'var(--status-danger-fg)'
          : hovered
          ? 'var(--text-primary)'
          : 'var(--text-secondary)',
        fontSize: 'var(--text-sm)',
        fontWeight: 'var(--font-medium)',
        letterSpacing: '-0.01em',
        cursor: 'pointer',
        textAlign: 'left',
        transition: 'background-color var(--transition-fast), color var(--transition-fast)',
      }}
    >
      <span
        style={{
          width: 16,
          height: 16,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          flexShrink: 0,
          opacity: 0.82,
        }}
      >
        {icon}
      </span>
      {label}
    </button>
  );
}

function ShieldIcon() {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <path d="M12 22s8-4 8-10V5l-8-3-8 3v7c0 6 8 10 8 10z" />
    </svg>
  );
}

function ProfileIcon() {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <circle cx="12" cy="8" r="4" />
      <path d="M4 20c0-4 3.6-7 8-7s8 3 8 7" />
    </svg>
  );
}

function LockIcon() {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <rect x="3" y="11" width="18" height="11" rx="2" />
      <path d="M7 11V7a5 5 0 0 1 10 0v4" />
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

function SignOutIcon() {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4" />
      <polyline points="16 17 21 12 16 7" />
      <line x1="21" y1="12" x2="9" y2="12" />
    </svg>
  );
}
