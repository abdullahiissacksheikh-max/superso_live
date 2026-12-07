import { useState, useEffect, useCallback, type CSSProperties, type ReactNode } from 'react';
import EditUserModal from '../../../components/auth/EditUserModal';
import { accountStatus } from '../../../components/auth/accountStatus';
import { useParams, useNavigate } from 'react-router-dom';
import { authUserService, authUserSecurityService } from '../../../services/auth-module.service';
import UserMetadataPanel from '../../../components/auth/UserMetadataPanel';
import type {
  AuthUser, UserSession, UserDevice, UserActivity, UserActivityResponse,
  UserSecurityOverride, UpsertUserSecurityOverridePayload, SessionMode,
} from '../../../types/auth-module.types';

type Tab = 'overview' | 'sessions' | 'devices' | 'activity' | 'security';

export default function AuthUserDetail() {
  const { id: projectId, userId } = useParams<{ id: string; userId: string }>();
  const navigate = useNavigate();

  const [user, setUser] = useState<AuthUser | null>(null);
  const [editing, setEditing] = useState(false);
  const [savedNotice, setSavedNotice] = useState('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [activeTab, setActiveTab] = useState<Tab>('overview');
  const [actionLoading, setActionLoading] = useState(false);
  const [actionError, setActionError] = useState<string | null>(null);
  const [roleDraft, setRoleDraft] = useState('user');

  useEffect(() => {
    if (!projectId || !userId) return;
    authUserService.get(projectId, userId)
      .then((loaded) => { setUser(loaded); setRoleDraft(loaded.role || 'user'); })
      .catch((e) => setError(e instanceof Error ? e.message : 'Failed to load user'))
      .finally(() => setLoading(false));
  }, [projectId, userId]);

  async function handleToggleDisable() {
    if (!user || !projectId) return;
    if (!user.disabled && !window.confirm(`Disable ${user.full_name || user.email || user.phone || 'this user'}?`)) return;
    setActionLoading(true);
    setActionError(null);
    try {
      const updated = user.disabled
        ? await authUserService.enable(projectId, user.id)
        : await authUserService.disable(projectId, user.id);
      setUser(updated);
    } catch (e) {
      setActionError(e instanceof Error ? e.message : 'Could not update user');
    } finally {
      setActionLoading(false);
    }
  }

  async function handleDelete() {
    if (!user || !projectId) return;
    if (!confirm('Delete this user? This cannot be undone.')) return;
    setActionError(null);
    try {
      await authUserService.delete(projectId, user.id);
      navigate(`/dashboard/projects/${projectId}/auth/users`);
    } catch (e) {
      setActionError(e instanceof Error ? e.message : 'Could not delete user');
    }
  }

  async function handleSaveRole() {
    if (!user || !projectId || !userId) return;
    const role = roleDraft.trim();
    if (!/^[a-z][a-z0-9_]{0,39}$/.test(role)) {
      setActionError('Use a lowercase role label with letters, numbers, and underscores.');
      return;
    }
    setActionLoading(true);
    setActionError(null);
    try {
      const updated = await authUserService.setRole(projectId, userId, role);
      setUser(updated);
      setRoleDraft(updated.role || role);
    } catch (e) {
      setActionError(e instanceof Error ? e.message : 'Could not save role label');
    } finally { setActionLoading(false); }
  }

  if (loading) return <Shell><LoadingSkeleton /></Shell>;
  if (error || !user) return (
    <Shell>
      <BackBtn onClick={() => navigate(`/dashboard/projects/${projectId}/auth/users`)} />
      <ErrorMsg message={error ?? 'User not found'} />
    </Shell>
  );

  const displayName = user.full_name || user.email || user.phone || 'Unknown';
  const initials = displayName.split(' ').map((w) => w[0]).join('').slice(0, 2).toUpperCase();

  function userStatus() {
    return accountStatus(user!);
  }

  const status = userStatus();

  return (
    <Shell>
      {/* Back */}
      <BackBtn onClick={() => navigate(`/dashboard/projects/${projectId}/auth/users`)} />
      {actionError && <div role="alert" style={{ marginBottom: 12 }}><ErrorMsg message={actionError} /></div>}

      {/* Header card */}
      <div style={{
        backgroundColor: 'var(--bg-secondary)', border: '1px solid var(--border-default)',
        borderRadius: 'var(--radius-lg)', padding: '24px', marginBottom: 24,
        display: 'flex', flexWrap: 'wrap', alignItems: 'flex-start', justifyContent: 'space-between', gap: 16,
      }}>
        <div style={{ display: 'flex', alignItems: 'center', flexWrap: 'wrap', gap: 16, minWidth: 0 }}>
          {user.avatar_url ? (
            <img src={user.avatar_url} alt={displayName} style={{ width: 56, height: 56, borderRadius: '50%', objectFit: 'cover' }} />
          ) : (
            <div style={{
              width: 56, height: 56, borderRadius: '50%',
              backgroundColor: 'var(--bg-tertiary)', border: '1px solid var(--border-default)',
              display: 'flex', alignItems: 'center', justifyContent: 'center',
              fontSize: 'var(--text-lg)', fontWeight: 'var(--font-bold)', color: 'var(--text-secondary)',
            }}>
              {initials || '?'}
            </div>
          )}
          <div>
            <div style={{ fontSize: 'var(--text-base)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', marginBottom: 2 }}>
              {displayName}
            </div>
            {user.username && (
              <div style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginBottom: 4 }}>
                @{user.username}
              </div>
            )}
            <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
              <code style={{ fontSize: '0.7rem', color: 'var(--text-tertiary)', fontFamily: 'monospace' }}>
                {user.public_id}
              </code>
              <div style={{ width: 4, height: 4, borderRadius: '50%', backgroundColor: 'var(--border-default)' }} />
              <span style={{
                fontSize: '0.65rem', fontWeight: 'var(--font-semibold)',
                letterSpacing: '0.04em', textTransform: 'uppercase' as const,
                color: status.color,
              }}>
                {status.label}
              </span>
              <div style={{ width: 4, height: 4, borderRadius: '50%', backgroundColor: 'var(--border-default)' }} />
              <span style={{
                fontSize: '0.65rem', fontWeight: 'var(--font-semibold)',
                letterSpacing: '0.04em', textTransform: 'uppercase' as const,
                color: 'var(--text-tertiary)',
                backgroundColor: 'var(--bg-tertiary)',
                padding: '1px 8px', borderRadius: 'var(--radius-full)',
                border: '1px solid var(--border-default)',
              }}>
                {user.provider}
              </span>
            </div>
          </div>
        </div>

        {/* Actions */}
        <div style={{ display: 'flex', gap: 8, flexShrink: 0 }}>
          <button
            type="button"
            onClick={() => { setSavedNotice(''); setEditing(true); }}
            style={{
              height: 34, padding: '0 14px', borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-default)', backgroundColor: 'transparent',
              color: 'var(--text-primary)', fontSize: 'var(--text-sm)', cursor: 'pointer',
            }}
          >
            Edit User
          </button>
          <button
            onClick={handleToggleDisable}
            disabled={actionLoading}
            style={{
              height: 34, padding: '0 14px', borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-default)', backgroundColor: 'transparent',
              color: user.disabled ? 'var(--accent)' : 'var(--text-secondary)',
              fontSize: 'var(--text-sm)', cursor: 'pointer',
            }}
          >
            {user.disabled ? 'Enable' : 'Disable'}
          </button>
          <button
            onClick={handleDelete}
            style={{
              height: 34, padding: '0 14px', borderRadius: 'var(--radius-md)',
              border: '1px solid rgba(220,38,38,0.3)', backgroundColor: 'transparent',
              color: '#dc2626', fontSize: 'var(--text-sm)', cursor: 'pointer',
            }}
          >
            Delete
          </button>
        </div>
      </div>

      <div style={{ backgroundColor: 'var(--bg-secondary)', border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', padding: 16, marginBottom: 24 }}>
        <label htmlFor="auth-user-role" style={{ display: 'block', color: 'var(--text-primary)', fontSize: 'var(--text-sm)', fontWeight: 600, marginBottom: 6 }}>Owner-managed role label</label>
        <p style={{ margin: '0 0 10px', color: 'var(--text-secondary)', fontSize: 'var(--text-xs)' }}>This label is profile data. It does not grant dashboard or API permissions.</p>
        <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
          <input id="auth-user-role" value={roleDraft} onChange={e => setRoleDraft(e.target.value)} maxLength={40} style={{ flex: '1 1 180px', minWidth: 0, height: 36, borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'var(--bg-tertiary)', color: 'var(--text-primary)', padding: '0 10px' }} />
          <button type="button" disabled={actionLoading || roleDraft.trim() === (user.role || 'user')} onClick={handleSaveRole} style={{ borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'var(--bg-tertiary)', color: 'var(--text-primary)', padding: '0 14px' }}>Save role label</button>
        </div>
      </div>

      {savedNotice && <p role="status" style={{ margin: '0 0 12px', fontSize: 'var(--text-sm)', color: '#16a34a' }}>{savedNotice}</p>}
      {editing && projectId && (
        <EditUserModal projectId={projectId} user={user} onClose={() => setEditing(false)}
          onSaved={(updated) => { setUser(updated); setEditing(false); setSavedNotice('Profile saved.'); }} />
      )}
      {projectId && <UserMetadataPanel projectId={projectId} user={user} onSaved={setUser} />}

      {/* Tabs */}
      <div style={{ display: 'flex', gap: 0, overflowX: 'auto', borderBottom: '1px solid var(--border-default)', marginBottom: 24 }}>
        {([
          ['overview',  'Overview'],
          ['sessions',  'Sessions'],
          ['devices',   'Devices'],
          ['activity',  'Activity'],
          ['security',  'Security'],
        ] as [Tab, string][]).map(([tab, label]) => (
          <button
            key={tab}
            onClick={() => setActiveTab(tab)}
            style={{
              height: 38, flexShrink: 0, padding: '0 16px',
              border: 'none', borderBottom: activeTab === tab ? '2px solid var(--accent)' : '2px solid transparent',
              backgroundColor: 'transparent',
              color: activeTab === tab ? 'var(--text-primary)' : 'var(--text-secondary)',
              fontSize: 'var(--text-sm)',
              fontWeight: activeTab === tab ? 'var(--font-medium)' : 'var(--font-regular)',
              cursor: 'pointer',
              marginBottom: -1,
            }}
          >
            {label}
          </button>
        ))}
      </div>

      {/* Tab content */}
      {activeTab === 'overview'  && <OverviewTab user={user} />}
      {activeTab === 'sessions'  && <SessionsTab projectId={projectId!} userId={userId!} />}
      {activeTab === 'devices'   && <DevicesTab projectId={projectId!} userId={userId!} />}
      {activeTab === 'activity'  && <ActivityTab projectId={projectId!} userId={userId!} />}
      {activeTab === 'security'  && <SecurityTab projectId={projectId!} userId={userId!} />}
    </Shell>
  );
}

// ── Overview Tab ──────────────────────────────────────────────────────────────

function OverviewTab({ user }: { user: AuthUser }) {
  return (
    <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(min(100%, 240px), 1fr))', gap: 16, maxWidth: 720 }}>
      <InfoCard label="Full Name" value={user.full_name || '—'} />
      <InfoCard label="Username" value={user.username ? `@${user.username}` : '—'} />
      <InfoCard label="Email" value={user.email || '—'} />
      <InfoCard label="Phone" value={user.phone || '—'} />
      <InfoCard label="Email Verified" value={user.verified ? 'Yes' : 'No'} />
      <InfoCard label="Phone Verified" value={user.phone_verified ? 'Yes' : 'No'} />
      <InfoCard label="Country" value={user.country || '—'} />
      <InfoCard label="Timezone" value={user.timezone || '—'} />
      <InfoCard label="Last Login" value={user.last_login_at ? new Date(user.last_login_at).toLocaleString() : '—'} />
      <InfoCard label="Last IP" value={user.last_ip || '—'} />
      <InfoCard label="Created" value={new Date(user.created_at).toLocaleString()} />
      <InfoCard label="Updated" value={new Date(user.updated_at).toLocaleString()} />
    </div>
  );
}

function InfoCard({ label, value }: { label: string; value: string }) {
  return (
    <div style={{
      backgroundColor: 'var(--bg-secondary)', border: '1px solid var(--border-default)',
      borderRadius: 'var(--radius-md)', padding: '14px 16px',
    }}>
      <div style={{ fontSize: '0.65rem', fontWeight: 'var(--font-semibold)', letterSpacing: '0.05em', textTransform: 'uppercase' as const, color: 'var(--text-tertiary)', marginBottom: 6 }}>
        {label}
      </div>
      <div style={{ fontSize: 'var(--text-sm)', color: 'var(--text-primary)', wordBreak: 'break-all' as const }}>
        {value}
      </div>
    </div>
  );
}

// ── Sessions Tab ──────────────────────────────────────────────────────────────

function SessionsTab({ projectId, userId }: { projectId: string; userId: string }) {
  const [sessions, setSessions] = useState<UserSession[]>([]);
  const [loading, setLoading] = useState(true);
  const [revoking, setRevoking] = useState<string | null>(null);

  const load = useCallback(() => {
    setLoading(true);
    authUserService.getSessions(projectId, userId)
      .then(setSessions)
      .catch(() => setSessions([]))
      .finally(() => setLoading(false));
  }, [projectId, userId]);

  useEffect(() => { load(); }, [load]);

  async function handleRevoke(sessionId: string) {
    setRevoking(sessionId);
    try {
      await authUserService.revokeSession(projectId, userId, sessionId);
      load();
    } finally {
      setRevoking(null);
    }
  }

  if (loading) return <TabSkeleton />;
  if (!sessions.length) return <EmptyState label="No sessions found" description="Sessions are created when the user signs in." />;

  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 10, maxWidth: 800 }}>
      {sessions.map((s) => {
        const isRevoked = !!s.revoked_at;
        const isExpired = new Date(s.expires_at) < new Date();
        const isActive = !isRevoked && !isExpired;
        return (
          <div key={s.id} style={{
            backgroundColor: 'var(--bg-secondary)', border: '1px solid var(--border-default)',
            borderRadius: 'var(--radius-md)', padding: '14px 16px',
            display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between', gap: 12,
          }}>
            <div style={{ flex: 1, minWidth: 0 }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 6, flexWrap: 'wrap' as const }}>
                <span style={{
                  fontSize: '0.65rem', fontWeight: 'var(--font-semibold)',
                  letterSpacing: '0.04em', textTransform: 'uppercase' as const,
                  padding: '2px 8px', borderRadius: 'var(--radius-full)',
                  backgroundColor: isActive ? 'rgba(22,163,74,0.1)' : 'var(--bg-tertiary)',
                  color: isActive ? '#16a34a' : 'var(--text-tertiary)',
                  border: `1px solid ${isActive ? 'rgba(22,163,74,0.2)' : 'var(--border-default)'}`,
                }}>
                  {isRevoked ? 'Revoked' : isExpired ? 'Expired' : 'Active'}
                </span>
                {s.browser && <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>{s.browser}</span>}
                {s.os && <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>{s.os}</span>}
                {s.device_name && <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>{s.device_name}</span>}
              </div>
              <div style={{ display: 'flex', gap: 16, flexWrap: 'wrap' as const }}>
                {s.ip_address && <Meta label="IP" value={s.ip_address} />}
                <Meta label="Last Seen" value={fmtDate(s.last_seen_at)} />
                <Meta label="Created" value={fmtDate(s.created_at)} />
                <Meta label="Expires" value={fmtDate(s.expires_at)} />
              </div>
            </div>
            {isActive && (
              <button
                onClick={() => handleRevoke(s.id)}
                disabled={revoking === s.id}
                style={{
                  height: 30, padding: '0 12px', flexShrink: 0,
                  border: '1px solid rgba(220,38,38,0.3)', borderRadius: 'var(--radius-md)',
                  backgroundColor: 'transparent', color: '#dc2626',
                  fontSize: 'var(--text-xs)', cursor: 'pointer',
                }}
              >
                {revoking === s.id ? '...' : 'Revoke'}
              </button>
            )}
          </div>
        );
      })}
    </div>
  );
}

// ── Devices Tab ───────────────────────────────────────────────────────────────

function DevicesTab({ projectId, userId }: { projectId: string; userId: string }) {
  const [devices, setDevices] = useState<UserDevice[]>([]);
  const [loading, setLoading] = useState(true);
  const [trusting, setTrusting] = useState<string | null>(null);

  const load = useCallback(() => {
    authUserService.getDevices(projectId, userId)
      .then(setDevices)
      .catch(() => setDevices([]))
      .finally(() => setLoading(false));
  }, [projectId, userId]);

  useEffect(() => { load(); }, [load]);

  async function handleToggleTrust(device: UserDevice) {
    setTrusting(device.id);
    try {
      if (device.trusted) {
        await authUserService.untrustDevice(projectId, userId, device.id);
      } else {
        await authUserService.trustDevice(projectId, userId, device.id);
      }
      load();
    } catch {
      /* best-effort */
    } finally {
      setTrusting(null);
    }
  }

  if (loading) return <TabSkeleton />;
  if (!devices.length) return (
    <EmptyState
      label="No devices found"
      description="Devices are detected automatically when the user signs in. Device type, OS, browser, location, and fingerprint are captured on each login."
    />
  );

  // Most recently seen device = index 0 (ordered DESC by last_seen_at).
  const mostRecentId = devices[0]?.id;

  return (
    <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(300px, 1fr))', gap: 12, maxWidth: 900 }}>
      {devices.map((d) => (
        <DeviceCard
          key={d.id}
          device={d}
          isCurrent={d.is_current ?? d.id === mostRecentId}
          trusting={trusting === d.id}
          onToggleTrust={() => handleToggleTrust(d)}
        />
      ))}
    </div>
  );
}

function DeviceCard({ device: d, isCurrent, trusting, onToggleTrust }: {
  device: UserDevice;
  isCurrent: boolean;
  trusting: boolean;
  onToggleTrust: () => void;
}) {
  const icon = deviceIcon(d.device_type, d.platform);
  const osLabel      = [d.os, d.os_version].filter(Boolean).join(' ');
  const browserLabel = [d.browser, d.browser_version].filter(Boolean).join(' ');
  const location     = [d.city, d.country].filter(Boolean).join(', ');

  return (
    <div style={{
      backgroundColor: 'var(--bg-secondary)',
      border: d.trusted
        ? '1px solid #16a34a'
        : isCurrent
          ? '1px solid var(--accent)'
          : '1px solid var(--border-default)',
      borderRadius: 'var(--radius-md)',
      padding: '16px',
      position: 'relative' as const,
      display: 'flex',
      flexDirection: 'column' as const,
      gap: 10,
    }}>
      {/* Header */}
      <div style={{ display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between', gap: 8 }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
          <span style={{ fontSize: 22, lineHeight: 1 }}>{icon}</span>
          <div>
            <div style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', marginBottom: 1 }}>
              {d.device_name}
            </div>
            {osLabel && (
              <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>{osLabel}</div>
            )}
          </div>
        </div>

        {/* Badges */}
        <div style={{ display: 'flex', flexDirection: 'column' as const, alignItems: 'flex-end', gap: 3, flexShrink: 0 }}>
          {d.trusted && <Badge label="Trusted" color="#16a34a" bg="rgba(22,163,74,0.08)" border="rgba(22,163,74,0.25)" />}
          {isCurrent && !d.trusted && <Badge label="Most Recent" color="var(--accent)" bg="rgba(79,70,229,0.08)" border="rgba(79,70,229,0.2)" />}
          {d.is_new_device && !isCurrent && <Badge label="New Device" color="#2563eb" bg="rgba(37,99,235,0.08)" border="rgba(37,99,235,0.2)" />}
          {d.is_emulator && <Badge label="Emulator" color="#d97706" bg="rgba(217,119,6,0.08)" border="rgba(217,119,6,0.2)" />}
          {d.platform && d.platform !== 'web' && (
            <Badge label={d.platform.replace(/_/g, ' ')} color="var(--text-tertiary)" bg="var(--bg-tertiary)" border="var(--border-default)" />
          )}
        </div>
      </div>

      {/* Details */}
      <div style={{ display: 'flex', flexDirection: 'column' as const, gap: 4 }}>
        {browserLabel && <DeviceMeta icon="🌐" value={browserLabel} />}
        {location      && <DeviceMeta icon="📍" value={location} />}
        {d.isp         && <DeviceMeta icon="🏢" value={d.isp} />}
        {d.last_ip     && <DeviceMeta icon="🔌" value={d.last_ip} mono />}
        {d.app_version && <DeviceMeta icon="📦" value={`App v${d.app_version}`} />}
        {d.fingerprint && (
          <DeviceMeta icon="🔑" value={`ID: ${d.fingerprint}`} mono />
        )}
        {d.login_count > 0 && (
          <DeviceMeta icon="🔢" value={`${d.login_count} login${d.login_count !== 1 ? 's' : ''}`} />
        )}
      </div>

      {/* Timestamps */}
      <div style={{
        borderTop: '1px solid var(--border-default)', paddingTop: 8,
        display: 'flex', gap: 12,
      }}>
        <Meta label="First" value={fmtDate(d.first_seen_at)} />
        <Meta label="Last"  value={fmtDate(d.last_seen_at)} />
      </div>

      {/* Trust button */}
      <button
        onClick={onToggleTrust}
        disabled={trusting}
        style={{
          width: '100%', padding: '6px 0', borderRadius: 'var(--radius-md)',
          border: d.trusted
            ? '1px solid rgba(220,38,38,0.3)'
            : '1px solid rgba(22,163,74,0.3)',
          backgroundColor: 'transparent',
          color: d.trusted ? '#dc2626' : '#16a34a',
          fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)',
          cursor: trusting ? 'not-allowed' : 'pointer',
          opacity: trusting ? 0.6 : 1,
        }}
      >
        {trusting ? '...' : d.trusted ? 'Remove Trust' : 'Trust This Device'}
      </button>
    </div>
  );
}

function Badge({ label, color, bg, border }: { label: string; color: string; bg: string; border: string }) {
  return (
    <span style={{
      fontSize: '0.6rem', fontWeight: 'var(--font-semibold)',
      letterSpacing: '0.05em', textTransform: 'uppercase' as const,
      color, backgroundColor: bg, padding: '2px 7px',
      borderRadius: 'var(--radius-full)', border: `1px solid ${border}`,
    }}>
      {label}
    </span>
  );
}

function DeviceMeta({ icon, value, mono }: { icon: string; value: string; mono?: boolean }) {
  return (
    <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
      <span style={{ fontSize: 11, lineHeight: 1 }}>{icon}</span>
      <span style={{
        fontSize: 'var(--text-xs)', color: 'var(--text-secondary)',
        fontFamily: mono ? 'monospace' : undefined,
        wordBreak: 'break-all' as const,
      }}>
        {value}
      </span>
    </div>
  );
}

function deviceIcon(type: UserDevice['device_type'], platform: string | null): string {
  if (platform === 'flutter' || platform === 'flutter_ios' || platform === 'flutter_android') return '⚡';
  if (platform === 'api_client') return '🔧';
  if (platform === 'android') return '📲';
  if (type === 'mobile')  return '📱';
  if (type === 'tablet')  return '📟';
  if (type === 'desktop') return '💻';
  return '🖥️';
}

// ── Activity Tab ──────────────────────────────────────────────────────────────

const EVENT_LABELS: Record<string, string> = {
  register: 'Registered',
  login: 'Logged In',
  logout: 'Logged Out',
  refresh_token: 'Token Refreshed',
  email_verified: 'Email Verified',
  phone_verified: 'Phone Verified',
  otp_sent: 'OTP Sent',
  otp_verified: 'OTP Verified',
  forgot_password: 'Forgot Password',
  password_reset: 'Password Reset',
  email_change_initiated: 'Email Change Started',
  email_changed: 'Email Changed',
  phone_change_initiated: 'Phone Change Started',
  phone_changed: 'Phone Changed',
  google_login: 'Google Login',
  facebook_login: 'Facebook Login',
  account_disabled: 'Account Disabled',
  account_enabled: 'Account Enabled',
  session_revoked: 'Session Revoked',
  verification_sent: 'Verification Sent',
  link_verified: 'Link Verified',
  // Enterprise security events
  new_device: 'New Device Detected',
  trusted_device_added: 'Device Trusted',
  trusted_device_removed: 'Trust Removed',
  impossible_travel: 'Impossible Travel',
  password_changed: 'Password Changed',
  sessions_revoked: 'All Sessions Revoked',
};

const EVENT_COLOR: Record<string, string> = {
  register: '#16a34a',
  login: '#2563eb',
  logout: '#6b7280',
  refresh_token: '#6b7280',
  email_verified: '#16a34a',
  phone_verified: '#16a34a',
  link_verified: '#16a34a',
  password_reset: '#d97706',
  forgot_password: '#d97706',
  account_disabled: '#dc2626',
  session_revoked: '#dc2626',
  // Enterprise security events
  new_device: '#2563eb',
  trusted_device_added: '#16a34a',
  trusted_device_removed: '#6b7280',
  impossible_travel: '#dc2626',
  password_changed: '#d97706',
  sessions_revoked: '#dc2626',
};

function ActivityTab({ projectId, userId }: { projectId: string; userId: string }) {
  const [data, setData] = useState<UserActivityResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [page, setPage] = useState(0);
  const limit = 20;

  const load = useCallback((offset: number) => {
    setLoading(true);
    authUserService.getActivity(projectId, userId, limit, offset)
      .then(setData)
      .catch(() => setData(null))
      .finally(() => setLoading(false));
  }, [projectId, userId]);

  useEffect(() => { load(page * limit); }, [load, page]);

  if (loading) return <TabSkeleton />;
  if (!data || !data.activity?.length) return <EmptyState label="No activity recorded" description="Activity is logged automatically for all authentication events." />;

  const totalPages = Math.ceil(data.total / limit);

  return (
    <div style={{ maxWidth: 800 }}>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 0 }}>
        {data.activity.map((a: UserActivity, idx: number) => (
          <div key={a.id} style={{
            display: 'flex', gap: 12, padding: '12px 0',
            borderBottom: idx < data.activity.length - 1 ? '1px solid var(--border-default)' : 'none',
            alignItems: 'flex-start',
          }}>
            {/* Event dot */}
            <div style={{
              width: 8, height: 8, borderRadius: '50%', flexShrink: 0, marginTop: 6,
              backgroundColor: EVENT_COLOR[a.event_type] ?? 'var(--border-default)',
            }} />
            <div style={{ flex: 1, minWidth: 0 }}>
              <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8, marginBottom: 2 }}>
                <span style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)' }}>
                  {EVENT_LABELS[a.event_type] ?? a.event_type}
                </span>
                <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', flexShrink: 0 }}>
                  {fmtDate(a.created_at)}
                </span>
              </div>
              <div style={{ display: 'flex', gap: 12, flexWrap: 'wrap' as const }}>
                {a.ip_address && <Meta label="IP" value={a.ip_address} />}
                {a.metadata && Object.entries(a.metadata).map(([k, v]) => (
                  <Meta key={k} label={k.replace(/_/g, ' ')} value={String(v)} />
                ))}
              </div>
            </div>
          </div>
        ))}
      </div>

      {totalPages > 1 && (
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginTop: 16, paddingTop: 16, borderTop: '1px solid var(--border-default)' }}>
          <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
            {data.total} events · page {page + 1} of {totalPages}
          </span>
          <div style={{ display: 'flex', gap: 8 }}>
            <PagerBtn label="← Prev" disabled={page === 0} onClick={() => setPage(p => p - 1)} />
            <PagerBtn label="Next →" disabled={page >= totalPages - 1} onClick={() => setPage(p => p + 1)} />
          </div>
        </div>
      )}
    </div>
  );
}

function PagerBtn({ label, disabled, onClick }: { label: string; disabled: boolean; onClick: () => void }) {
  return (
    <button
      onClick={onClick}
      disabled={disabled}
      style={{
        height: 30, padding: '0 12px', borderRadius: 'var(--radius-md)',
        border: '1px solid var(--border-default)', backgroundColor: 'transparent',
        color: disabled ? 'var(--text-tertiary)' : 'var(--text-secondary)',
        fontSize: 'var(--text-xs)', cursor: disabled ? 'not-allowed' : 'pointer',
      }}
    >
      {label}
    </button>
  );
}

// ── Shared helpers ────────────────────────────────────────────────────────────

function Meta({ label, value }: { label: string; value: string }) {
  return (
    <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
      <span style={{ textTransform: 'capitalize' as const }}>{label}</span>:{' '}
      <span style={{ color: 'var(--text-secondary)' }}>{value}</span>
    </span>
  );
}

function fmtDate(iso: string) {
  return new Date(iso).toLocaleString(undefined, { dateStyle: 'short', timeStyle: 'short' });
}

function TabSkeleton() {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
      {[1, 2, 3].map((i) => (
        <div key={i} style={{
          height: 68, borderRadius: 'var(--radius-md)',
          backgroundColor: 'var(--bg-secondary)', border: '1px solid var(--border-default)',
          animation: 'pulse 1.5s ease-in-out infinite', opacity: 1 - i * 0.2,
        }} />
      ))}
      <style>{`@keyframes pulse{0%,100%{opacity:1}50%{opacity:.5}}`}</style>
    </div>
  );
}

function EmptyState({ label, description }: { label: string; description: string }) {
  return (
    <div style={{
      border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)',
      padding: '60px 24px', textAlign: 'center', maxWidth: 720,
    }}>
      <div style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-secondary)', marginBottom: 6 }}>
        {label}
      </div>
      <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
        {description}
      </div>
    </div>
  );
}

// ── Utilities ─────────────────────────────────────────────────────────────────

function BackBtn({ onClick }: { onClick: () => void }) {
  return (
    <button
      onClick={onClick}
      style={{
        display: 'flex', alignItems: 'center', gap: 6, marginBottom: 20,
        background: 'none', border: 'none', color: 'var(--text-secondary)',
        fontSize: 'var(--text-sm)', cursor: 'pointer', padding: 0,
      }}
    >
      <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
        <polyline points="15 18 9 12 15 6" />
      </svg>
      Back to Users
    </button>
  );
}

function Shell({ children }: { children: ReactNode }) {
  return <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)', maxWidth: 900 }}>{children}</div>;
}

function LoadingSkeleton() {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
      <div style={{ height: 120, borderRadius: 'var(--radius-lg)', backgroundColor: 'var(--bg-secondary)', border: '1px solid var(--border-default)', animation: 'pulse 1.5s ease-in-out infinite' }} />
      <style>{`@keyframes pulse{0%,100%{opacity:1}50%{opacity:.5}}`}</style>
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

// ── Security Tab ──────────────────────────────────────────────────────────────

function SecurityTab({ projectId, userId }: { projectId: string; userId: string }) {
  const [override, setOverride] = useState<UserSecurityOverride | null>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [removing, setRemoving] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState(false);

  // Form state — mirrors UpsertUserSecurityOverridePayload
  const [sessionMode, setSessionMode] = useState<SessionMode | ''>('');
  const [maxDevices, setMaxDevices] = useState<number>(3);
  const [trustedDevicesEnabled, setTrustedDevicesEnabled] = useState<boolean | null>(null);
  const [trustedMax, setTrustedMax] = useState<number>(5);
  const [accessTokenMinutes, setAccessTokenMinutes] = useState<number | null>(null);
  const [refreshTokenDays, setRefreshTokenDays] = useState<number | null>(null);
  const [sessionTimeoutMinutes, setSessionTimeoutMinutes] = useState<number | null>(null);
  const [allowBypassOTP, setAllowBypassOTP] = useState(false);
  const [allowMultipleSessions, setAllowMultipleSessions] = useState(false);
  const [expiresAt, setExpiresAt] = useState('');

  const load = useCallback(() => {
    setLoading(true);
    authUserSecurityService.get(projectId, userId)
      .then((o) => {
        setOverride(o);
        if (o) {
          setSessionMode(o.session_mode ?? '');
          setMaxDevices(o.session_max_devices ?? 3);
          setTrustedDevicesEnabled(o.trusted_devices_enabled ?? null);
          setTrustedMax(o.trusted_devices_max ?? 5);
          setAccessTokenMinutes(o.access_token_minutes ?? null);
          setRefreshTokenDays(o.refresh_token_days ?? null);
          setSessionTimeoutMinutes(o.session_timeout_minutes ?? null);
          setAllowBypassOTP(o.allow_bypass_otp);
          setAllowMultipleSessions(o.allow_multiple_sessions);
          setExpiresAt(o.expires_at ? o.expires_at.slice(0, 16) : '');
        }
      })
      .catch((e) => setError(e instanceof Error ? e.message : 'Failed to load'))
      .finally(() => setLoading(false));
  }, [projectId, userId]);

  useEffect(() => { load(); }, [load]);

  async function handleSave() {
    setSaving(true); setError(null); setSuccess(false);
    try {
      const payload: UpsertUserSecurityOverridePayload = {
        session_mode: sessionMode || null,
        session_max_devices: (sessionMode === 'custom' || sessionMode === 'max_2' || sessionMode === 'max_3') ? maxDevices : null,
        trusted_devices_enabled: trustedDevicesEnabled,
        trusted_devices_max: trustedDevicesEnabled ? trustedMax : null,
        access_token_minutes: accessTokenMinutes,
        refresh_token_days: refreshTokenDays,
        session_timeout_minutes: sessionTimeoutMinutes,
        allow_bypass_otp: allowBypassOTP,
        allow_multiple_sessions: allowMultipleSessions,
        expires_at: expiresAt ? new Date(expiresAt).toISOString() : null,
      };
      const result = await authUserSecurityService.upsert(projectId, userId, payload);
      setOverride(result);
      setSuccess(true); setTimeout(() => setSuccess(false), 3000);
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : 'Failed to save');
    } finally { setSaving(false); }
  }

  async function handleRemove() {
    if (!confirm('Remove override? This user will revert to project defaults.')) return;
    setRemoving(true);
    try {
      await authUserSecurityService.remove(projectId, userId);
      setOverride(null);
      setSessionMode(''); setTrustedDevicesEnabled(null);
      setAllowBypassOTP(false); setAllowMultipleSessions(false);
      setExpiresAt(''); setAccessTokenMinutes(null);
      setRefreshTokenDays(null); setSessionTimeoutMinutes(null);
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : 'Failed to remove');
    } finally { setRemoving(false); }
  }

  if (loading) return <TabSkeleton />;

  return (
    <div style={{ maxWidth: 600 }}>
      {error && <div style={{ marginBottom: 16, padding: '10px 14px', borderRadius: 'var(--radius-md)', backgroundColor: 'rgba(220,38,38,0.08)', border: '1px solid rgba(220,38,38,0.2)', fontSize: 'var(--text-sm)', color: 'var(--error)' }}>{error}</div>}
      {success && <div style={{ marginBottom: 16, padding: '10px 14px', borderRadius: 'var(--radius-md)', backgroundColor: 'rgba(22,163,74,0.08)', border: '1px solid rgba(22,163,74,0.2)', fontSize: 'var(--text-sm)', color: '#16a34a' }}>Override saved.</div>}

      {/* Status banner */}
      {override ? (
        <div style={{ marginBottom: 20, padding: '12px 14px', borderRadius: 'var(--radius-md)', backgroundColor: 'rgba(79,70,229,0.06)', border: '1px solid rgba(79,70,229,0.2)', display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
          <div>
            <span style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--accent)' }}>Active Override</span>
            {override.expires_at && (
              <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', marginLeft: 10 }}>
                Expires {new Date(override.expires_at).toLocaleDateString()}
              </span>
            )}
            {override.expired && (
              <span style={{ fontSize: 'var(--text-xs)', color: '#dc2626', marginLeft: 10 }}>EXPIRED</span>
            )}
          </div>
          <button onClick={handleRemove} disabled={removing} style={{ fontSize: 'var(--text-xs)', color: '#dc2626', background: 'none', border: 'none', cursor: 'pointer', padding: 0, fontWeight: 'var(--font-medium)' }}>
            {removing ? '...' : 'Remove Override'}
          </button>
        </div>
      ) : (
        <div style={{ marginBottom: 20, padding: '10px 14px', borderRadius: 'var(--radius-md)', backgroundColor: 'var(--bg-secondary)', border: '1px solid var(--border-default)', fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)' }}>
          No override — this user inherits project security policy.
        </div>
      )}

      <div style={{ display: 'flex', flexDirection: 'column' as const, gap: 24 }}>

        {/* Session Override */}
        <OverrideSection title="Session Override" description="Leave as 'Inherit' to use the project default.">
          <SecFormField label="Session Mode">
            <select value={sessionMode} onChange={(e) => setSessionMode(e.target.value as SessionMode | '')} style={overrideSelectStyle}>
              <option value="">Inherit from project</option>
              <option value="unlimited">Unlimited</option>
              <option value="single">Single Device</option>
              <option value="max_2">Maximum 2</option>
              <option value="max_3">Maximum 3</option>
              <option value="custom">Custom</option>
            </select>
          </SecFormField>
          {(sessionMode === 'custom') && (
            <SecFormField label="Maximum Devices">
              <input type="number" min={1} max={50} value={maxDevices}
                onChange={(e) => setMaxDevices(parseInt(e.target.value, 10) || 1)}
                style={overrideInputStyle} />
            </SecFormField>
          )}
        </OverrideSection>

        {/* Token Overrides */}
        <OverrideSection title="Token Lifetime Override" description="Override JWT and refresh token lifetimes. Leave blank to inherit.">
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12 }}>
            <SecFormField label="Access Token (minutes)">
              <NullableNumberInput value={accessTokenMinutes} placeholder="Inherit" min={1} max={43200} onChange={setAccessTokenMinutes} />
            </SecFormField>
            <SecFormField label="Refresh Token (days)">
              <NullableNumberInput value={refreshTokenDays} placeholder="Inherit" min={1} max={365} onChange={setRefreshTokenDays} />
            </SecFormField>
          </div>
          <SecFormField label="Session Timeout (minutes)">
            <NullableNumberInput value={sessionTimeoutMinutes} placeholder="Inherit" min={5} max={100000} onChange={setSessionTimeoutMinutes} />
          </SecFormField>
        </OverrideSection>

        {/* Trusted Device Override */}
        <OverrideSection title="Trusted Devices Override">
          <SecFormField label="Trusted Devices">
            <select value={trustedDevicesEnabled === null ? '' : trustedDevicesEnabled ? 'true' : 'false'}
              onChange={(e) => {
                const v = e.target.value;
                setTrustedDevicesEnabled(v === '' ? null : v === 'true');
              }} style={overrideSelectStyle}>
              <option value="">Inherit from project</option>
              <option value="true">Enabled</option>
              <option value="false">Disabled</option>
            </select>
          </SecFormField>
          {trustedDevicesEnabled === true && (
            <SecFormField label="Maximum Trusted Devices">
              <input type="number" min={1} max={50} value={trustedMax}
                onChange={(e) => setTrustedMax(parseInt(e.target.value, 10) || 1)}
                style={overrideInputStyle} />
            </SecFormField>
          )}
        </OverrideSection>

        {/* Behaviour Flags */}
        <OverrideSection title="Behaviour Flags">
          <SecToggle label="Allow bypass OTP" description="User can skip OTP verification even if project requires it."
            checked={allowBypassOTP} onChange={setAllowBypassOTP} />
          <SecToggle label="Allow multiple sessions" description="Override single-device policy for this user."
            checked={allowMultipleSessions} onChange={setAllowMultipleSessions} />
        </OverrideSection>

        {/* Expiration */}
        <OverrideSection title="Override Expiration" description="Automatically revert to project defaults after this date/time. Leave empty for a permanent override.">
          <SecFormField label="Expires At (local time)">
            <input type="datetime-local" value={expiresAt} onChange={(e) => setExpiresAt(e.target.value)} style={overrideInputStyle} />
          </SecFormField>
        </OverrideSection>

        {/* Save */}
        <div style={{ display: 'flex', justifyContent: 'flex-end' }}>
          <button onClick={handleSave} disabled={saving} style={{
            height: 38, padding: '0 20px', borderRadius: 'var(--radius-md)', border: 'none',
            backgroundColor: 'var(--accent)', color: 'var(--text-on-accent)', fontSize: 'var(--text-sm)',
            fontWeight: 'var(--font-medium)', cursor: saving ? 'default' : 'pointer', opacity: saving ? 0.7 : 1,
          }}>
            {saving ? 'Saving…' : override ? 'Update Override' : 'Apply Override'}
          </button>
        </div>
      </div>
    </div>
  );
}

function OverrideSection({ title, description, children }: { title: string; description?: string; children: ReactNode }) {
  return (
    <div>
      <div style={{ fontSize: '0.65rem', fontWeight: 'var(--font-semibold)', letterSpacing: '0.06em', textTransform: 'uppercase' as const, color: 'var(--text-tertiary)', paddingBottom: 10, borderBottom: '1px solid var(--border-default)', marginBottom: 12 }}>
        {title}
      </div>
      {description && <p style={{ margin: '0 0 12px', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>{description}</p>}
      <div style={{ display: 'flex', flexDirection: 'column' as const, gap: 12 }}>{children}</div>
    </div>
  );
}

function SecFormField({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div>
      <label style={{ display: 'block', fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)', color: 'var(--text-secondary)', marginBottom: 5, textTransform: 'uppercase' as const, letterSpacing: '0.04em' }}>{label}</label>
      {children}
    </div>
  );
}

function SecToggle({ label, description, checked, onChange }: { label: string; description?: string; checked: boolean; onChange: (v: boolean) => void }) {
  return (
    <div style={{ display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between', gap: 12 }}>
      <div>
        <div style={{ fontSize: 'var(--text-sm)', color: 'var(--text-primary)' }}>{label}</div>
        {description && <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', marginTop: 2 }}>{description}</div>}
      </div>
      <button role="switch" aria-checked={checked} onClick={() => onChange(!checked)} style={{
        flexShrink: 0, width: 40, height: 22, borderRadius: 'var(--radius-full)',
        backgroundColor: checked ? 'var(--accent)' : 'var(--bg-tertiary)',
        border: '1px solid var(--border-default)', cursor: 'pointer', padding: 2,
        transition: 'background-color var(--transition-fast)', display: 'flex', alignItems: 'center',
      }}>
        <div style={{ width: 16, height: 16, borderRadius: '50%', backgroundColor: checked ? '#fff' : 'var(--text-tertiary)', transform: checked ? 'translateX(18px)' : 'translateX(0)', transition: 'transform var(--transition-fast)' }} />
      </button>
    </div>
  );
}

function NullableNumberInput({ value, placeholder, min, max, onChange }: {
  value: number | null; placeholder: string; min: number; max: number; onChange: (v: number | null) => void;
}) {
  return (
    <input type="number" min={min} max={max}
      value={value ?? ''}
      placeholder={placeholder}
      onChange={(e) => {
        const raw = e.target.value;
        onChange(raw === '' ? null : parseInt(raw, 10) || min);
      }}
      style={overrideInputStyle} />
  );
}

const overrideInputStyle: CSSProperties = {
  width: '100%', height: 36, padding: '0 10px',
  borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)',
  backgroundColor: 'var(--bg-tertiary)', color: 'var(--text-primary)',
  fontSize: 'var(--text-sm)', outline: 'none', boxSizing: 'border-box',
};

const overrideSelectStyle: CSSProperties = {
  width: '100%', height: 36, padding: '0 10px',
  borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)',
  backgroundColor: 'var(--bg-tertiary)', color: 'var(--text-primary)',
  fontSize: 'var(--text-sm)', outline: 'none', cursor: 'pointer',
};
