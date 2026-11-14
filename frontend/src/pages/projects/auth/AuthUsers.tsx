import { useState, useEffect, useCallback, useRef } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { authUserService } from '../../../services/auth-module.service';
import type { AuthUser, AuthUserFilters, AuthUserListResponse, CreateUserPayload } from '../../../types/auth-module.types';
import AddUserModal from '../../../components/auth/AddUserModal';

export default function AuthUsers() {
  const { id: projectId } = useParams<{ id: string }>();
  const navigate = useNavigate();

  const [result, setResult] = useState<AuthUserListResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [filters, setFilters] = useState<AuthUserFilters>({
    search: '', provider: '', status: '', sort: 'newest', page: 1, limit: 20,
  });
  const [showAddModal, setShowAddModal] = useState(false);
  const [menuOpenId, setMenuOpenId] = useState<string | null>(null);

  const searchRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const fetchUsers = useCallback((f: AuthUserFilters) => {
    if (!projectId) return;
    setLoading(true);
    authUserService.list(projectId, f)
      .then(setResult)
      .catch((e) => setError(e instanceof Error ? e.message : 'Failed to load users'))
      .finally(() => setLoading(false));
  }, [projectId]);

  useEffect(() => { fetchUsers(filters); }, []); // eslint-disable-line react-hooks/exhaustive-deps

  // Close menu on outside click
  useEffect(() => {
    function handler() { setMenuOpenId(null); }
    document.addEventListener('click', handler);
    return () => document.removeEventListener('click', handler);
  }, []);

  function onSearchChange(value: string) {
    const next = { ...filters, search: value, page: 1 };
    setFilters(next);
    if (searchRef.current) clearTimeout(searchRef.current);
    searchRef.current = setTimeout(() => fetchUsers(next), 300);
  }

  function onFilterChange(key: keyof AuthUserFilters, value: string) {
    const next = { ...filters, [key]: value, page: 1 };
    setFilters(next);
    fetchUsers(next);
  }

  function onPageChange(page: number) {
    const next = { ...filters, page };
    setFilters(next);
    fetchUsers(next);
  }

  async function handleCreateUser(payload: CreateUserPayload) {
    await authUserService.create(projectId!, payload);
    fetchUsers(filters);
  }

  async function handleDisable(userId: string) {
    await authUserService.disable(projectId!, userId);
    fetchUsers(filters);
  }

  async function handleEnable(userId: string) {
    await authUserService.enable(projectId!, userId);
    fetchUsers(filters);
  }

  async function handleDelete(userId: string) {
    if (!confirm('Delete this user? This action cannot be undone.')) return;
    await authUserService.delete(projectId!, userId);
    fetchUsers(filters);
  }

  const users = result?.users ?? [];
  const total = result?.total ?? 0;
  const totalPages = result?.total_pages ?? 1;

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)' }}>
      {/* Header */}
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 24 }}>
        <div>
          <h1 style={{ margin: 0, fontSize: 'var(--text-lg)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
            Users
          </h1>
          <p style={{ margin: '6px 0 0', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
            {total > 0 ? `${total.toLocaleString()} registered user${total === 1 ? '' : 's'}` : 'No users yet'}
          </p>
        </div>
        <button
          onClick={() => setShowAddModal(true)}
          style={{
            height: 36, padding: '0 16px', borderRadius: 'var(--radius-md)', border: 'none',
            backgroundColor: 'var(--accent)', color: 'var(--text-on-accent)',
            fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', cursor: 'pointer',
          }}
        >
          + Add User
        </button>
      </div>

      {/* Filters */}
      <div style={{ display: 'flex', alignItems: 'center', gap: 10, marginBottom: 16, flexWrap: 'wrap' as const }}>
        <input
          type="text"
          placeholder="Search name, email, phone, username…"
          value={filters.search}
          onChange={(e) => onSearchChange(e.target.value)}
          style={{
            height: 34, padding: '0 12px', borderRadius: 'var(--radius-md)',
            border: '1px solid var(--border-default)', backgroundColor: 'var(--bg-tertiary)',
            color: 'var(--text-primary)', fontSize: 'var(--text-sm)', outline: 'none',
            width: 260,
          }}
        />
        <FilterSelect
          value={filters.provider}
          onChange={(v) => onFilterChange('provider', v)}
          options={[
            { value: '', label: 'All Providers' },
            { value: 'email', label: 'Email' },
            { value: 'google', label: 'Google' },
            { value: 'facebook', label: 'Facebook' },
            { value: 'phone', label: 'Phone' },
          ]}
        />
        <FilterSelect
          value={filters.status}
          onChange={(v) => onFilterChange('status', v)}
          options={[
            { value: '', label: 'All Status' },
            { value: 'active', label: 'Active' },
            { value: 'disabled', label: 'Disabled' },
            { value: 'unverified', label: 'Unverified' },
          ]}
        />
        <FilterSelect
          value={filters.sort}
          onChange={(v) => onFilterChange('sort', v)}
          options={[
            { value: 'newest', label: 'Newest First' },
            { value: 'oldest', label: 'Oldest First' },
            { value: 'last_login', label: 'Last Login' },
          ]}
        />
      </div>

      {/* Table */}
      {error ? (
        <ErrorMsg message={error} />
      ) : loading ? (
        <LoadingSkeleton />
      ) : users.length === 0 ? (
        <EmptyState />
      ) : (
        <>
          <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', overflow: 'hidden' }}>
            <table style={{ width: '100%', borderCollapse: 'collapse' as const }}>
              <thead>
                <tr style={{ borderBottom: '1px solid var(--border-default)', backgroundColor: 'var(--bg-secondary)' }}>
                  {['User', 'Public ID', 'Email / Phone', 'Provider', 'Verified', 'Status', 'Created', ''].map((h) => (
                    <th key={h} style={{
                      padding: '10px 14px', textAlign: 'left',
                      fontSize: '0.65rem', fontWeight: 'var(--font-semibold)',
                      letterSpacing: '0.05em', textTransform: 'uppercase' as const,
                      color: 'var(--text-tertiary)', whiteSpace: 'nowrap' as const,
                    }}>
                      {h}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {users.map((user) => (
                  <UserRow
                    key={user.id}
                    user={user}
                    menuOpen={menuOpenId === user.id}
                    onMenuToggle={(e) => {
                      e.stopPropagation();
                      setMenuOpenId(menuOpenId === user.id ? null : user.id);
                    }}
                    onViewDetail={() => navigate(`/dashboard/projects/${projectId}/auth/users/${user.id}`)}
                    onDisable={() => handleDisable(user.id)}
                    onEnable={() => handleEnable(user.id)}
                    onDelete={() => handleDelete(user.id)}
                  />
                ))}
              </tbody>
            </table>
          </div>

          {/* Pagination */}
          {totalPages > 1 && (
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginTop: 16 }}>
              <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
                Page {filters.page} of {totalPages} · {total.toLocaleString()} users
              </span>
              <div style={{ display: 'flex', gap: 6 }}>
                <PageBtn disabled={filters.page <= 1} onClick={() => onPageChange(filters.page - 1)}>← Prev</PageBtn>
                <PageBtn disabled={filters.page >= totalPages} onClick={() => onPageChange(filters.page + 1)}>Next →</PageBtn>
              </div>
            </div>
          )}
        </>
      )}

      {showAddModal && (
        <AddUserModal
          onClose={() => setShowAddModal(false)}
          onSave={handleCreateUser}
        />
      )}
    </div>
  );
}

// ── UserRow ───────────────────────────────────────────────────────────────────

function UserRow({ user, menuOpen, onMenuToggle, onViewDetail, onDisable, onEnable, onDelete }: {
  user: AuthUser;
  menuOpen: boolean;
  onMenuToggle: (e: React.MouseEvent) => void;
  onViewDetail: () => void;
  onDisable: () => void;
  onEnable: () => void;
  onDelete: () => void;
}) {
  const displayName = user.full_name || user.email || user.phone || 'Unknown';
  const initials = displayName.split(' ').map((w) => w[0]).join('').slice(0, 2).toUpperCase();

  function userStatus() {
    if (user.disabled) return { label: 'Disabled', color: '#6b7280' };
    if (!user.verified) return { label: 'Unverified', color: '#d97706' };
    return { label: 'Active', color: '#16a34a' };
  }

  const status = userStatus();

  return (
    <tr
      style={{ borderBottom: '1px solid var(--border-default)', cursor: 'pointer' }}
      onClick={onViewDetail}
      onMouseEnter={(e) => { (e.currentTarget as HTMLElement).style.backgroundColor = 'var(--bg-overlay)'; }}
      onMouseLeave={(e) => { (e.currentTarget as HTMLElement).style.backgroundColor = 'transparent'; }}
    >
      {/* Avatar + Name */}
      <td style={{ padding: '12px 14px' }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
          {user.avatar_url ? (
            <img
              src={user.avatar_url}
              alt={displayName}
              style={{ width: 32, height: 32, borderRadius: '50%', objectFit: 'cover', flexShrink: 0 }}
            />
          ) : (
            <div style={{
              width: 32, height: 32, borderRadius: '50%',
              backgroundColor: 'var(--bg-tertiary)', border: '1px solid var(--border-default)',
              display: 'flex', alignItems: 'center', justifyContent: 'center',
              fontSize: '0.65rem', fontWeight: 'var(--font-bold)', color: 'var(--text-secondary)',
              flexShrink: 0,
            }}>
              {initials || '?'}
            </div>
          )}
          <div>
            <div style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)' }}>
              {displayName}
            </div>
            {user.username && (
              <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>@{user.username}</div>
            )}
          </div>
        </div>
      </td>

      {/* Public ID */}
      <td style={{ padding: '12px 14px' }}>
        <code style={{ fontSize: '0.7rem', color: 'var(--text-tertiary)', fontFamily: 'monospace' }}>
          {user.public_id || '—'}
        </code>
      </td>

      {/* Email / Phone */}
      <td style={{ padding: '12px 14px' }}>
        <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>
          {user.email && <div>{user.email}</div>}
          {user.phone && <div>{user.phone}</div>}
          {!user.email && !user.phone && <span style={{ color: 'var(--text-tertiary)' }}>—</span>}
        </div>
      </td>

      {/* Provider */}
      <td style={{ padding: '12px 14px' }}>
        <span style={{
          fontSize: '0.65rem', fontWeight: 'var(--font-semibold)',
          letterSpacing: '0.04em', textTransform: 'uppercase' as const,
          color: 'var(--text-secondary)', backgroundColor: 'var(--bg-tertiary)',
          padding: '2px 8px', borderRadius: 'var(--radius-full)',
          border: '1px solid var(--border-default)',
        }}>
          {user.provider}
        </span>
      </td>

      {/* Verified */}
      <td style={{ padding: '12px 14px' }}>
        {user.verified ? (
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="#16a34a" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
            <polyline points="20 6 9 17 4 12" />
          </svg>
        ) : (
          <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="#d97706" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round">
            <line x1="18" y1="6" x2="6" y2="18" /><line x1="6" y1="6" x2="18" y2="18" />
          </svg>
        )}
      </td>

      {/* Status */}
      <td style={{ padding: '12px 14px' }}>
        <span style={{
          fontSize: '0.65rem', fontWeight: 'var(--font-semibold)',
          letterSpacing: '0.04em', textTransform: 'uppercase' as const,
          color: status.color,
        }}>
          {status.label}
        </span>
      </td>

      {/* Created */}
      <td style={{ padding: '12px 14px', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', whiteSpace: 'nowrap' as const }}>
        {new Date(user.created_at).toLocaleDateString()}
      </td>

      {/* Actions menu */}
      <td style={{ padding: '12px 14px' }} onClick={(e) => e.stopPropagation()}>
        <div style={{ position: 'relative' }}>
          <button
            onClick={onMenuToggle}
            style={{
              width: 28, height: 28, borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-default)', backgroundColor: 'transparent',
              color: 'var(--text-tertiary)', cursor: 'pointer',
              display: 'flex', alignItems: 'center', justifyContent: 'center',
            }}
          >
            <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor">
              <circle cx="12" cy="5" r="1.5" /><circle cx="12" cy="12" r="1.5" /><circle cx="12" cy="19" r="1.5" />
            </svg>
          </button>

          {menuOpen && (
            <div style={{
              position: 'absolute', right: 0, top: '100%', marginTop: 4, zIndex: 100,
              backgroundColor: 'var(--bg-primary)', border: '1px solid var(--border-default)',
              borderRadius: 'var(--radius-md)', boxShadow: 'var(--shadow-md)',
              minWidth: 140, overflow: 'hidden',
            }}>
              <MenuItem onClick={onViewDetail}>View Details</MenuItem>
              <div style={{ height: 1, backgroundColor: 'var(--border-default)' }} />
              {user.disabled
                ? <MenuItem onClick={onEnable}>Enable</MenuItem>
                : <MenuItem onClick={onDisable}>Disable</MenuItem>
              }
              <div style={{ height: 1, backgroundColor: 'var(--border-default)' }} />
              <MenuItem onClick={onDelete} color="#dc2626">Delete</MenuItem>
            </div>
          )}
        </div>
      </td>
    </tr>
  );
}

function MenuItem({ onClick, color = 'var(--text-secondary)', children }: {
  onClick: () => void; color?: string; children: React.ReactNode;
}) {
  return (
    <button
      onClick={onClick}
      style={{
        width: '100%', textAlign: 'left', padding: '8px 14px',
        border: 'none', backgroundColor: 'transparent',
        color, fontSize: 'var(--text-xs)', cursor: 'pointer',
      }}
      onMouseEnter={(e) => { e.currentTarget.style.backgroundColor = 'var(--bg-overlay)'; }}
      onMouseLeave={(e) => { e.currentTarget.style.backgroundColor = 'transparent'; }}
    >
      {children}
    </button>
  );
}

// ── Shared ────────────────────────────────────────────────────────────────────

function FilterSelect({ value, onChange, options }: {
  value: string;
  onChange: (v: string) => void;
  options: { value: string; label: string }[];
}) {
  return (
    <select
      value={value}
      onChange={(e) => onChange(e.target.value)}
      style={{
        height: 34, padding: '0 10px', borderRadius: 'var(--radius-md)',
        border: '1px solid var(--border-default)', backgroundColor: 'var(--bg-tertiary)',
        color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', outline: 'none', cursor: 'pointer',
      }}
    >
      {options.map((o) => <option key={o.value} value={o.value}>{o.label}</option>)}
    </select>
  );
}

function PageBtn({ onClick, disabled, children }: {
  onClick: () => void; disabled: boolean; children: React.ReactNode;
}) {
  return (
    <button
      onClick={onClick}
      disabled={disabled}
      style={{
        height: 32, padding: '0 14px', borderRadius: 'var(--radius-md)',
        border: '1px solid var(--border-default)', backgroundColor: 'transparent',
        color: disabled ? 'var(--text-tertiary)' : 'var(--text-secondary)',
        fontSize: 'var(--text-sm)', cursor: disabled ? 'default' : 'pointer',
      }}
    >
      {children}
    </button>
  );
}

function LoadingSkeleton() {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
      {[1, 2, 3, 4, 5].map((i) => (
        <div key={i} style={{
          height: 52, borderRadius: 'var(--radius-md)',
          backgroundColor: 'var(--bg-secondary)', border: '1px solid var(--border-default)',
          animation: 'pulse 1.5s ease-in-out infinite',
        }} />
      ))}
      <style>{`@keyframes pulse{0%,100%{opacity:1}50%{opacity:.5}}`}</style>
    </div>
  );
}

function EmptyState() {
  return (
    <div style={{
      border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)',
      padding: '60px 24px', textAlign: 'center',
    }}>
      <div style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)' }}>
        No users found. Users appear here once they register through your auth endpoints.
      </div>
    </div>
  );
}

function ErrorMsg({ message }: { message: string }) {
  return (
    <div style={{ padding: '12px 16px', borderRadius: 'var(--radius-md)', backgroundColor: 'rgba(220,38,38,0.08)', border: '1px solid rgba(220,38,38,0.2)', fontSize: 'var(--text-sm)', color: 'var(--error)' }}>
      {message}
    </div>
  );
}
