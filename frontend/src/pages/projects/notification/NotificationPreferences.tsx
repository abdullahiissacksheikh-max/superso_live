import { useEffect, useState, useCallback } from 'react';
import { useParams } from 'react-router-dom';
import api from '../../../services/api';
import { listAllPreferences, type NotificationPreferences as ServicePreferences } from '../../../services/notification.service';

// ── Types ────────────────────────────────────────────────────────────────────

interface NotificationPreferences {
  id?: string;
  project_id?: string;
  user_id: string;
  receive_notifications: boolean;
  inapp_enabled: boolean;
  push_enabled: boolean;
  email_enabled: boolean;
  sms_enabled: boolean;
  quiet_hours_enabled: boolean;
  quiet_hours_start: string;
  quiet_hours_end: string;
  timezone: string;
  delivery_frequency: string;
  sound_settings: string;
  badge_enabled: boolean;
  device_overrides: Record<string, boolean>;
  updated_by?: string;
  created_at?: string;
  updated_at?: string;
}

// ── Helpers ──────────────────────────────────────────────────────────────────

function fmtDateTime(iso: string | undefined): string {
  if (!iso) return '—';
  return new Date(iso).toLocaleString('en-US', {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
    hour: 'numeric',
    minute: '2-digit',
  });
}

// ── Sub-components ───────────────────────────────────────────────────────────

function Toggle({
  on,
  onChange,
  disabled,
}: {
  on: boolean;
  onChange: (v: boolean) => void;
  disabled?: boolean;
}) {
  return (
    <button
      type="button"
      onClick={() => !disabled && onChange(!on)}
      style={{
        position: 'relative',
        display: 'inline-flex',
        alignItems: 'center',
        width: 44,
        height: 24,
        borderRadius: 12,
        border: 'none',
        background: on ? 'var(--accent-primary)' : 'var(--bg-tertiary)',
        cursor: disabled ? 'not-allowed' : 'pointer',
        transition: 'background var(--transition-fast)',
        flexShrink: 0,
        opacity: disabled ? 0.5 : 1,
        padding: 0,
      }}
    >
      <span
        style={{
          position: 'absolute',
          left: on ? 22 : 2,
          width: 20,
          height: 20,
          borderRadius: '50%',
          background: 'white',
          boxShadow: '0 1px 3px rgba(0,0,0,0.25)',
          transition: 'left var(--transition-fast)',
        }}
      />
    </button>
  );
}

function BigToggle({ on, onChange }: { on: boolean; onChange: (v: boolean) => void }) {
  return (
    <button
      type="button"
      onClick={() => onChange(!on)}
      style={{
        display: 'inline-flex',
        alignItems: 'center',
        gap: 10,
        padding: '10px 22px',
        borderRadius: 24,
        border: `2px solid ${on ? 'var(--accent-primary)' : 'var(--border-default)'}`,
        background: on ? 'rgba(59,130,246,0.1)' : 'var(--bg-secondary)',
        color: on ? 'var(--accent-primary)' : 'var(--text-secondary)',
        fontSize: '0.9rem',
        fontWeight: 'var(--font-semibold)',
        cursor: 'pointer',
        transition: 'all var(--transition-fast)',
        flexShrink: 0,
      }}
    >
      <span
        style={{
          width: 12,
          height: 12,
          borderRadius: '50%',
          background: on ? 'var(--accent-primary)' : 'var(--text-tertiary)',
          display: 'inline-block',
          transition: 'background var(--transition-fast)',
        }}
      />
      {on ? 'ON' : 'OFF'}
    </button>
  );
}

function SectionCard({
  title,
  subtitle,
  children,
}: {
  title: string;
  subtitle?: string;
  children: React.ReactNode;
}) {
  return (
    <div
      style={{
        border: '1px solid var(--border-default)',
        borderRadius: 'var(--radius-lg)',
        overflow: 'hidden',
        marginBottom: 20,
      }}
    >
      <div
        style={{
          padding: '16px 20px',
          borderBottom: '1px solid var(--border-default)',
          background: 'var(--bg-secondary)',
        }}
      >
        <div
          style={{
            fontSize: '0.9rem',
            fontWeight: 'var(--font-semibold)',
            color: 'var(--text-primary)',
          }}
        >
          {title}
        </div>
        {subtitle && (
          <div
            style={{
              fontSize: 'var(--text-sm)',
              color: 'var(--text-tertiary)',
              marginTop: 2,
            }}
          >
            {subtitle}
          </div>
        )}
      </div>
      <div style={{ padding: '20px' }}>{children}</div>
    </div>
  );
}

function ChannelPill({
  label,
  color,
  bgColor,
  on,
  onChange,
}: {
  label: string;
  color: string;
  bgColor: string;
  on: boolean;
  onChange: (v: boolean) => void;
}) {
  return (
    <div
      style={{
        padding: '16px',
        borderRadius: 'var(--radius-lg)',
        border: `1px solid ${on ? color + '55' : 'var(--border-default)'}`,
        background: on ? bgColor : 'var(--bg-secondary)',
        display: 'flex',
        justifyContent: 'space-between',
        alignItems: 'center',
        gap: 12,
        transition: 'all var(--transition-fast)',
      }}
    >
      <span
        style={{
          fontSize: '0.8rem',
          fontWeight: 'var(--font-semibold)',
          padding: '3px 12px',
          borderRadius: 'var(--radius-full)',
          background: on ? color + '22' : 'var(--bg-tertiary)',
          color: on ? color : 'var(--text-tertiary)',
          border: `1px solid ${on ? color + '33' : 'transparent'}`,
          transition: 'all var(--transition-fast)',
        }}
      >
        {label}
      </span>
      <Toggle on={on} onChange={onChange} />
    </div>
  );
}

function ResetConfirmModal({
  onConfirm,
  onCancel,
  loading,
}: {
  onConfirm: () => void;
  onCancel: () => void;
  loading: boolean;
}) {
  useEffect(() => {
    const handler = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onCancel();
    };
    window.addEventListener('keydown', handler);
    return () => window.removeEventListener('keydown', handler);
  }, [onCancel]);

  return (
    <>
      <div
        onClick={onCancel}
        style={{
          position: 'fixed',
          inset: 0,
          background: 'rgba(0,0,0,0.5)',
          zIndex: 200,
        }}
      />
      <div
        style={{
          position: 'fixed',
          top: '50%',
          left: '50%',
          transform: 'translate(-50%, -50%)',
          zIndex: 201,
          background: 'var(--bg-primary)',
          border: '1px solid var(--border-default)',
          borderRadius: 'var(--radius-lg)',
          padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)',
          width: 440,
          maxWidth: '90vw',
          boxShadow: '0 8px 48px rgba(0,0,0,0.28)',
        }}
      >
        <div
          style={{
            fontSize: '1rem',
            fontWeight: 'var(--font-semibold)',
            color: 'var(--text-primary)',
            marginBottom: 10,
          }}
        >
          Reset to Defaults
        </div>
        <div
          style={{
            fontSize: 'var(--text-sm)',
            color: 'var(--text-secondary)',
            marginBottom: 24,
            lineHeight: 1.65,
          }}
        >
          This will reset all notification preferences for this user to the system
          defaults. This action cannot be undone.
        </div>
        <div style={{ display: 'flex', gap: 10, justifyContent: 'flex-end' }}>
          <button
            onClick={onCancel}
            style={{
              padding: '8px 18px',
              borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-default)',
              background: 'transparent',
              color: 'var(--text-secondary)',
              fontSize: '0.82rem',
              cursor: 'pointer',
            }}
          >
            Cancel
          </button>
          <button
            onClick={onConfirm}
            disabled={loading}
            style={{
              padding: '8px 20px',
              borderRadius: 'var(--radius-md)',
              border: 'none',
              background: 'var(--text-danger)',
              color: 'white',
              fontSize: '0.82rem',
              fontWeight: 'var(--font-semibold)',
              cursor: loading ? 'wait' : 'pointer',
              opacity: loading ? 0.7 : 1,
            }}
          >
            {loading ? 'Resetting…' : 'Reset to Defaults'}
          </button>
        </div>
      </div>
    </>
  );
}

// ── Main Component ───────────────────────────────────────────────────────────

const INPUT_STYLE: React.CSSProperties = {
  padding: '8px 12px',
  borderRadius: 'var(--radius-md)',
  border: '1px solid var(--border-default)',
  background: 'var(--bg-secondary)',
  color: 'var(--text-primary)',
  fontSize: 'var(--text-sm)',
  outline: 'none',
  width: '100%',
  boxSizing: 'border-box',
};

const LABEL_STYLE: React.CSSProperties = {
  fontSize: '0.75rem',
  fontWeight: 'var(--font-medium)',
  color: 'var(--text-secondary)',
  marginBottom: 6,
  display: 'block',
};

const FALLBACK_FREQUENCIES = [
  { value: 'immediately', label: 'Immediately',    description: 'Send notifications as they arrive' },
  { value: 'hourly',      label: 'Hourly Digest',  description: 'Bundle and deliver every hour' },
  { value: 'daily',       label: 'Daily Digest',   description: 'Bundle and deliver once per day' },
  { value: 'weekly',      label: 'Weekly Digest',  description: 'Bundle and deliver once per week' },
];

export default function NotificationPreferences() {
  const { id: projectId } = useParams<{ id: string }>();
  const base = `/projects/${projectId}/notifications`;

  // ── Project-wide list state ──────────────────────────────────────────────
  const [listViewMode,   setListViewMode]   = useState<'list' | 'single'>('list');
  const [listSearch,     setListSearch]     = useState('');
  const [listChannel,    setListChannel]    = useState('');
  const [listEnabled,    setListEnabled]    = useState('');
  const [listOffset,     setListOffset]     = useState(0);
  const [allPrefs,       setAllPrefs]       = useState<ServicePreferences[]>([]);
  const [allTotal,       setAllTotal]       = useState(0);
  const [listLoading,    setListLoading]    = useState(false);
  const LIST_LIMIT = 20;

  // ── Single-user state ────────────────────────────────────────────────────
  const [userIdInput,      setUserIdInput]      = useState('');
  const [loadedUserId,     setLoadedUserId]     = useState('');
  const [prefs,            setPrefs]            = useState<NotificationPreferences | null>(null);
  const [timezones,        setTimezones]        = useState<{ value: string; label: string }[]>([]);
  const [frequencies,      setFrequencies]      = useState<{ value: string; label: string; description: string }[]>([]);
  const [loading,          setLoading]          = useState(false);
  const [saving,           setSaving]           = useState(false);
  const [resetting,        setResetting]        = useState(false);
  const [showResetConfirm, setShowResetConfirm] = useState(false);
  const [error,            setError]            = useState('');
  const [successMsg,       setSuccessMsg]       = useState('');

  // Load static reference data on mount
  useEffect(() => {
    if (!projectId) return;
    api
      .get<{ success: boolean; data: { value: string; label: string }[] }>(
        `${base}/preferences/timezones`
      )
      .then((r) => setTimezones(r.data.data ?? []))
      .catch(() => {});
    api
      .get<{ success: boolean; data: { value: string; label: string; description: string }[] }>(
        `${base}/preferences/frequencies`
      )
      .then((r) => setFrequencies(r.data.data ?? []))
      .catch(() => {});
  }, [projectId, base]);

  const loadAllPrefs = useCallback(() => {
    if (!projectId) return;
    setListLoading(true);
    const enabledParam = listEnabled === 'true' ? true : listEnabled === 'false' ? false : undefined;
    listAllPreferences(projectId, {
      search: listSearch || undefined,
      channel: (listChannel as 'inapp' | 'email' | 'sms' | 'push') || undefined,
      enabled: enabledParam,
      limit: LIST_LIMIT,
      offset: listOffset,
    })
      .then((r) => {
        setAllPrefs(r.data.data?.items ?? []);
        setAllTotal(r.data.data?.total ?? 0);
      })
      .catch(() => {})
      .finally(() => setListLoading(false));
  }, [projectId, listSearch, listChannel, listEnabled, listOffset]);

  useEffect(() => {
    if (listViewMode === 'list') loadAllPrefs();
  }, [listViewMode, loadAllPrefs]);

  const openSingleUser = (userId: string) => {
    setUserIdInput(userId);
    setListViewMode('single');
    // Pass uid directly since state update is async
    loadPreferences(userId);
  };

  const loadPreferences = useCallback(async (overrideUid?: string) => {
    const uid = overrideUid ?? userIdInput.trim();
    if (!uid || !projectId) return;
    setLoading(true);
    setError('');
    try {
      const prefsRes = await api.get<{ success: boolean; data: NotificationPreferences }>(
        `${base}/preferences?user_id=${encodeURIComponent(uid)}`
      );
      setPrefs(prefsRes.data.data);
      setLoadedUserId(uid);
    } catch (e: unknown) {
      const err = e as { response?: { data?: { message?: string } } };
      setError(err?.response?.data?.message ?? 'Failed to load preferences');
    } finally {
      setLoading(false);
    }
  }, [userIdInput, projectId, base]);

  const handleSave = async () => {
    if (!prefs || !loadedUserId) return;
    setSaving(true);
    setError('');
    setSuccessMsg('');
    try {
      const res = await api.patch<{ success: boolean; data: NotificationPreferences }>(
        `${base}/preferences`,
        { ...prefs, user_id: loadedUserId }
      );
      setPrefs(res.data.data);
      setSuccessMsg('Preferences saved successfully.');
      setTimeout(() => setSuccessMsg(''), 4000);
    } catch (e: unknown) {
      const err = e as { response?: { data?: { message?: string } } };
      setError(err?.response?.data?.message ?? 'Failed to save preferences');
    } finally {
      setSaving(false);
    }
  };

  const handleReset = async () => {
    if (!loadedUserId) return;
    setResetting(true);
    setError('');
    setShowResetConfirm(false);
    try {
      const res = await api.post<{ success: boolean; data: NotificationPreferences }>(
        `${base}/preferences/reset`,
        { user_id: loadedUserId }
      );
      setPrefs(res.data.data);
      setSuccessMsg('Preferences reset to defaults.');
      setTimeout(() => setSuccessMsg(''), 4000);
    } catch (e: unknown) {
      const err = e as { response?: { data?: { message?: string } } };
      setError(err?.response?.data?.message ?? 'Failed to reset preferences');
    } finally {
      setResetting(false);
    }
  };

  const updatePref = (
    key: keyof NotificationPreferences,
    value: NotificationPreferences[keyof NotificationPreferences]
  ) => {
    setPrefs((prev) => (prev ? { ...prev, [key]: value } : prev));
  };

  const freqList = frequencies.length > 0 ? frequencies : FALLBACK_FREQUENCIES;
  const actionsDisabled = saving || resetting;

  return (
    <div style={{ padding: 32, paddingBottom: 100 }}>
      <style>{`
        @keyframes pFadeIn {
          from { opacity: 0; transform: translateY(8px); }
          to   { opacity: 1; transform: translateY(0); }
        }
      `}</style>

      {/* ── Header ──────────────────────────────────────────────────────────── */}
      <div style={{ marginBottom: 20, display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between', flexWrap: 'wrap', gap: 12 }}>
        <div>
          <h2 style={{ margin: 0, fontSize: '1.2rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
            Notification Preferences
          </h2>
          <p style={{ margin: '4px 0 0', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>
            {listViewMode === 'list' ? 'All users — project-wide preferences' : `Editing preferences for: ${loadedUserId || userIdInput}`}
          </p>
        </div>
        {/* Mode switcher */}
        <div style={{ display: 'flex', gap: 8, alignItems: 'center' }}>
          {listViewMode === 'single' && (
            <button
              onClick={() => { setListViewMode('list'); setPrefs(null); setLoadedUserId(''); }}
              style={{
                padding: '6px 14px', borderRadius: 'var(--radius-md)',
                border: '1px solid var(--border-default)', background: 'transparent',
                color: 'var(--text-secondary)', fontSize: '0.82rem', cursor: 'pointer',
              }}
            >
              ← All Users
            </button>
          )}
          <div style={{ display: 'flex', gap: 3, background: 'var(--bg-muted)', borderRadius: 'var(--radius-md)', padding: 3 }}>
            {(['list', 'single'] as const).map((m) => (
              <button
                key={m}
                onClick={() => setListViewMode(m)}
                style={{
                  padding: '4px 12px', borderRadius: 'var(--radius-sm)', border: 'none',
                  background: listViewMode === m ? 'var(--bg-surface)' : 'transparent',
                  color: listViewMode === m ? 'var(--text-primary)' : 'var(--text-secondary)',
                  fontSize: '0.78rem', cursor: 'pointer', fontWeight: listViewMode === m ? 600 : 400,
                  boxShadow: listViewMode === m ? 'var(--shadow-xs)' : 'none',
                }}
              >
                {m === 'list' ? 'All Users' : 'Single User'}
              </button>
            ))}
          </div>
        </div>
      </div>

      {/* ── Project-wide list view ───────────────────────────────────────────── */}
      {listViewMode === 'list' && (
        <div style={{ marginBottom: 28 }}>
          {/* Filters */}
          <div style={{ display: 'flex', gap: 10, marginBottom: 14, flexWrap: 'wrap', alignItems: 'center' }}>
            <input
              value={listSearch}
              onChange={(e) => { setListSearch(e.target.value); setListOffset(0); }}
              placeholder="Search user ID…"
              style={{
                padding: '6px 12px', borderRadius: 'var(--radius-md)',
                border: '1px solid var(--border-default)', background: 'var(--bg-surface)',
                color: 'var(--text-primary)', fontSize: '0.82rem', width: 220, outline: 'none',
              }}
            />
            <select
              value={listChannel}
              onChange={(e) => { setListChannel(e.target.value); setListOffset(0); }}
              style={{
                padding: '6px 10px', borderRadius: 'var(--radius-md)',
                border: '1px solid var(--border-default)', background: 'var(--bg-surface)',
                color: 'var(--text-secondary)', fontSize: '0.82rem', cursor: 'pointer',
              }}
            >
              <option value="">All channels</option>
              <option value="inapp">In-App</option>
              <option value="email">Email</option>
              <option value="sms">SMS</option>
              <option value="push">Push</option>
            </select>
            <select
              value={listEnabled}
              onChange={(e) => { setListEnabled(e.target.value); setListOffset(0); }}
              style={{
                padding: '6px 10px', borderRadius: 'var(--radius-md)',
                border: '1px solid var(--border-default)', background: 'var(--bg-surface)',
                color: 'var(--text-secondary)', fontSize: '0.82rem', cursor: 'pointer',
              }}
            >
              <option value="">All statuses</option>
              <option value="true">Enabled</option>
              <option value="false">Disabled</option>
            </select>
            <button
              onClick={() => { setListSearch(''); setListChannel(''); setListEnabled(''); setListOffset(0); }}
              style={{
                padding: '6px 12px', borderRadius: 'var(--radius-md)',
                border: '1px solid var(--border-default)', background: 'transparent',
                color: 'var(--text-tertiary)', fontSize: '0.78rem', cursor: 'pointer',
              }}
            >
              Clear
            </button>
            <div style={{ flex: 1 }} />
            <span style={{ fontSize: '0.78rem', color: 'var(--text-tertiary)' }}>
              {allTotal} user{allTotal !== 1 ? 's' : ''}
            </span>
          </div>

          {/* Table */}
          {listLoading ? (
            <div style={{ padding: 32, textAlign: 'center', color: 'var(--text-tertiary)', fontSize: '0.82rem' }}>
              Loading…
            </div>
          ) : allPrefs.length === 0 ? (
            <div style={{
              padding: 40, textAlign: 'center', borderRadius: 'var(--radius-lg)',
              border: '1px dashed var(--border-default)', color: 'var(--text-secondary)',
            }}>
              No preferences found
            </div>
          ) : (
            <>
              <div style={{ borderRadius: 'var(--radius-lg)', border: '1px solid var(--border-default)', overflow: 'hidden' }}>
                <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: '0.82rem' }}>
                  <thead>
                    <tr style={{ background: 'var(--bg-muted)' }}>
                      {['User ID', 'Global', 'In-App', 'Email', 'SMS', 'Push', 'Updated'].map((h) => (
                        <th key={h} style={{ padding: '10px 14px', textAlign: 'left', color: 'var(--text-tertiary)', fontWeight: 600, fontSize: '0.72rem', whiteSpace: 'nowrap', borderBottom: '1px solid var(--border-default)' }}>
                          {h}
                        </th>
                      ))}
                      <th style={{ padding: '10px 14px', borderBottom: '1px solid var(--border-default)' }} />
                    </tr>
                  </thead>
                  <tbody>
                    {allPrefs.map((p, i) => (
                      <tr
                        key={p.user_id}
                        style={{ borderTop: i > 0 ? '1px solid var(--border-default)' : 'none', cursor: 'pointer' }}
                        onClick={() => openSingleUser(p.user_id)}
                      >
                        <td style={{ padding: '10px 14px', fontFamily: 'monospace', color: 'var(--text-primary)', fontSize: '0.78rem' }}>
                          {p.user_id}
                        </td>
                        <td style={{ padding: '10px 14px' }}><StatusDot on={p.receive_notifications} /></td>
                        <td style={{ padding: '10px 14px' }}><StatusDot on={p.inapp_enabled} /></td>
                        <td style={{ padding: '10px 14px' }}><StatusDot on={p.email_enabled} /></td>
                        <td style={{ padding: '10px 14px' }}><StatusDot on={p.sms_enabled} /></td>
                        <td style={{ padding: '10px 14px' }}><StatusDot on={p.push_enabled} /></td>
                        <td style={{ padding: '10px 14px', color: 'var(--text-tertiary)', fontSize: '0.72rem', whiteSpace: 'nowrap' }}>
                          {p.updated_at ? new Date(p.updated_at).toLocaleDateString() : '—'}
                        </td>
                        <td style={{ padding: '10px 14px', textAlign: 'right' }}>
                          <button
                            onClick={(e) => { e.stopPropagation(); openSingleUser(p.user_id); }}
                            style={{
                              padding: '4px 10px', borderRadius: 'var(--radius-sm)',
                              border: '1px solid var(--border-default)', background: 'transparent',
                              color: 'var(--accent)', fontSize: '0.72rem', cursor: 'pointer',
                            }}
                          >
                            Edit
                          </button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>

              {/* Pagination */}
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginTop: 12 }}>
                <span style={{ fontSize: '0.78rem', color: 'var(--text-secondary)' }}>
                  {listOffset + 1}–{Math.min(listOffset + LIST_LIMIT, allTotal)} of {allTotal}
                </span>
                <div style={{ display: 'flex', gap: 8 }}>
                  <button
                    onClick={() => setListOffset((v) => Math.max(0, v - LIST_LIMIT))}
                    disabled={listOffset === 0}
                    style={{
                      padding: '5px 12px', borderRadius: 'var(--radius-md)',
                      border: '1px solid var(--border-default)', background: 'transparent',
                      color: 'var(--text-secondary)', fontSize: '0.78rem', cursor: 'pointer',
                      opacity: listOffset === 0 ? 0.4 : 1,
                    }}
                  >
                    ← Prev
                  </button>
                  <button
                    onClick={() => setListOffset((v) => v + LIST_LIMIT)}
                    disabled={listOffset + LIST_LIMIT >= allTotal}
                    style={{
                      padding: '5px 12px', borderRadius: 'var(--radius-md)',
                      border: '1px solid var(--border-default)', background: 'transparent',
                      color: 'var(--text-secondary)', fontSize: '0.78rem', cursor: 'pointer',
                      opacity: listOffset + LIST_LIMIT >= allTotal ? 0.4 : 1,
                    }}
                  >
                    Next →
                  </button>
                </div>
              </div>
            </>
          )}
        </div>
      )}

      {/* ── Single-user editor ──────────────────────────────────────────────── */}
      {listViewMode === 'single' && (
        <>{/* wrapper — content below renders the existing editor */}</>
      )}
      {listViewMode !== 'single' ? null : <>

      {/* ── User ID Search ──────────────────────────────────────────────────── */}
      <div
        style={{
          display: 'flex',
          gap: 12,
          marginBottom: 28,
          padding: '20px',
          border: '1px solid var(--border-default)',
          borderRadius: 'var(--radius-lg)',
          background: 'var(--bg-secondary)',
          alignItems: 'flex-end',
          flexWrap: 'wrap',
        }}
      >
        <div style={{ flex: '1 1 260px', maxWidth: 400 }}>
          <label style={LABEL_STYLE}>User ID</label>
          <input
            type="text"
            placeholder="Enter user ID to load preferences…"
            value={userIdInput}
            onChange={(e) => setUserIdInput(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === 'Enter') loadPreferences();
            }}
            style={INPUT_STYLE}
          />
        </div>
        <button
          onClick={() => loadPreferences()}
          disabled={loading || !userIdInput.trim()}
          style={{
            padding: '8px 22px',
            borderRadius: 'var(--radius-md)',
            border: 'none',
            background: 'var(--accent-primary)',
            color: 'white',
            fontSize: '0.82rem',
            fontWeight: 'var(--font-semibold)',
            cursor: loading || !userIdInput.trim() ? 'not-allowed' : 'pointer',
            opacity: loading || !userIdInput.trim() ? 0.6 : 1,
            whiteSpace: 'nowrap',
            height: 37,
          }}
        >
          {loading ? 'Loading…' : 'Load Preferences'}
        </button>
        {loadedUserId && (
          <div
            style={{
              fontSize: '0.75rem',
              color: 'var(--text-tertiary)',
              alignSelf: 'center',
            }}
          >
            Loaded:{' '}
            <code style={{ color: 'var(--accent-primary)' }}>{loadedUserId}</code>
          </div>
        )}
      </div>

      {/* ── Error banner ───────────────────────────────────────────────────── */}
      {error && (
        <div
          style={{
            marginBottom: 20,
            padding: '12px 16px',
            borderRadius: 'var(--radius-md)',
            background: 'rgba(239,68,68,0.1)',
            border: '1px solid rgba(239,68,68,0.3)',
            color: 'var(--text-danger)',
            fontSize: 'var(--text-sm)',
          }}
        >
          {error}
        </div>
      )}

      {/* ── Success banner ─────────────────────────────────────────────────── */}
      {successMsg && (
        <div
          style={{
            marginBottom: 20,
            padding: '12px 16px',
            borderRadius: 'var(--radius-md)',
            background: 'rgba(34,197,94,0.1)',
            border: '1px solid rgba(34,197,94,0.3)',
            color: 'var(--success)',
            fontSize: 'var(--text-sm)',
            animation: 'pFadeIn 0.2s ease',
          }}
        >
          {successMsg}
        </div>
      )}

      {/* ── Preferences form ───────────────────────────────────────────────── */}
      {prefs && (
        <div style={{ animation: 'pFadeIn 0.25s ease' }}>

          {/* 1. Global Settings */}
          <SectionCard
            title="Global Settings"
            subtitle="Master switch and regional preferences"
          >
            <div
              style={{
                display: 'flex',
                alignItems: 'center',
                gap: 20,
                marginBottom: 20,
              }}
            >
              <div style={{ flex: 1 }}>
                <div
                  style={{
                    fontSize: '0.88rem',
                    fontWeight: 'var(--font-medium)',
                    color: 'var(--text-primary)',
                    marginBottom: 3,
                  }}
                >
                  Global Notifications
                </div>
                <div
                  style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}
                >
                  Master on/off switch for all notification delivery
                </div>
              </div>
              <BigToggle
                on={prefs.receive_notifications}
                onChange={(v) => updatePref('receive_notifications', v)}
              />
            </div>

            {!prefs.receive_notifications && (
              <div
                style={{
                  padding: '12px 16px',
                  borderRadius: 'var(--radius-md)',
                  background: 'rgba(234,179,8,0.1)',
                  border: '1px solid rgba(234,179,8,0.35)',
                  color: '#92400e',
                  fontSize: 'var(--text-sm)',
                  marginBottom: 20,
                  display: 'flex',
                  alignItems: 'center',
                  gap: 10,
                }}
              >
                <span>⚠</span>
                All notifications are disabled for this user.
              </div>
            )}

            <div style={{ maxWidth: 320 }}>
              <label style={LABEL_STYLE}>Timezone</label>
              <select
                value={prefs.timezone}
                onChange={(e) => updatePref('timezone', e.target.value)}
                style={{ ...INPUT_STYLE, cursor: 'pointer' }}
              >
                <option value="">Select timezone…</option>
                {timezones.map((tz) => (
                  <option key={tz.value} value={tz.value}>
                    {tz.label}
                  </option>
                ))}
              </select>
            </div>
          </SectionCard>

          {/* 2. Quiet Hours */}
          <SectionCard
            title="Quiet Hours"
            subtitle="Suppress notifications during specified hours"
          >
            <div
              style={{
                display: 'flex',
                justifyContent: 'space-between',
                alignItems: 'center',
                marginBottom: prefs.quiet_hours_enabled ? 20 : 0,
              }}
            >
              <div>
                <div
                  style={{
                    fontSize: '0.85rem',
                    fontWeight: 'var(--font-medium)',
                    color: 'var(--text-primary)',
                  }}
                >
                  Enable Quiet Hours
                </div>
                <div
                  style={{
                    fontSize: 'var(--text-xs)',
                    color: 'var(--text-tertiary)',
                    marginTop: 2,
                  }}
                >
                  Notifications sent during quiet hours will be skipped
                </div>
              </div>
              <Toggle
                on={prefs.quiet_hours_enabled}
                onChange={(v) => updatePref('quiet_hours_enabled', v)}
              />
            </div>

            {prefs.quiet_hours_enabled && (
              <div
                style={{
                  display: 'grid',
                  gridTemplateColumns: 'repeat(auto-fill, minmax(180px, 1fr))',
                  gap: 16,
                }}
              >
                <div>
                  <label style={LABEL_STYLE}>Start Time (HH:MM)</label>
                  <input
                    type="time"
                    value={prefs.quiet_hours_start}
                    onChange={(e) => updatePref('quiet_hours_start', e.target.value)}
                    style={INPUT_STYLE}
                  />
                </div>
                <div>
                  <label style={LABEL_STYLE}>End Time (HH:MM)</label>
                  <input
                    type="time"
                    value={prefs.quiet_hours_end}
                    onChange={(e) => updatePref('quiet_hours_end', e.target.value)}
                    style={INPUT_STYLE}
                  />
                </div>
              </div>
            )}
          </SectionCard>

          {/* 3. Channel Preferences */}
          <SectionCard
            title="Channel Preferences"
            subtitle="Control which delivery channels are active for this user"
          >
            <div
              style={{
                display: 'grid',
                gridTemplateColumns: 'repeat(auto-fill, minmax(160px, 1fr))',
                gap: 12,
              }}
            >
              <ChannelPill
                label="In-App"
                color="#7c3aed"
                bgColor="rgba(124,58,237,0.07)"
                on={prefs.inapp_enabled}
                onChange={(v) => updatePref('inapp_enabled', v)}
              />
              <ChannelPill
                label="Push"
                color="#2563eb"
                bgColor="rgba(37,99,235,0.07)"
                on={prefs.push_enabled}
                onChange={(v) => updatePref('push_enabled', v)}
              />
              <ChannelPill
                label="Email"
                color="#ea580c"
                bgColor="rgba(234,88,12,0.07)"
                on={prefs.email_enabled}
                onChange={(v) => updatePref('email_enabled', v)}
              />
              <ChannelPill
                label="SMS"
                color="#16a34a"
                bgColor="rgba(22,163,74,0.07)"
                on={prefs.sms_enabled}
                onChange={(v) => updatePref('sms_enabled', v)}
              />
            </div>
          </SectionCard>

          {/* 4. Delivery Frequency */}
          <SectionCard
            title="Delivery Frequency"
            subtitle="How often notifications are delivered to this user"
          >
            <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
              {freqList.map((freq) => (
                <label
                  key={freq.value}
                  style={{
                    display: 'flex',
                    alignItems: 'flex-start',
                    gap: 12,
                    padding: '12px 16px',
                    borderRadius: 'var(--radius-md)',
                    border: `1px solid ${
                      prefs.delivery_frequency === freq.value
                        ? 'var(--accent-primary)'
                        : 'var(--border-default)'
                    }`,
                    background:
                      prefs.delivery_frequency === freq.value
                        ? 'rgba(59,130,246,0.06)'
                        : 'var(--bg-secondary)',
                    cursor: 'pointer',
                    transition: 'all var(--transition-fast)',
                  }}
                >
                  <input
                    type="radio"
                    name="delivery_frequency"
                    value={freq.value}
                    checked={prefs.delivery_frequency === freq.value}
                    onChange={() => updatePref('delivery_frequency', freq.value)}
                    style={{ marginTop: 3, accentColor: 'var(--accent-primary)' }}
                  />
                  <div>
                    <div
                      style={{
                        fontSize: '0.85rem',
                        fontWeight: 'var(--font-medium)',
                        color: 'var(--text-primary)',
                      }}
                    >
                      {freq.label}
                    </div>
                    {freq.description && (
                      <div
                        style={{
                          fontSize: 'var(--text-xs)',
                          color: 'var(--text-tertiary)',
                          marginTop: 2,
                        }}
                      >
                        {freq.description}
                      </div>
                    )}
                  </div>
                </label>
              ))}
            </div>
          </SectionCard>

          {/* 5. Notification Settings */}
          <SectionCard
            title="Notification Settings"
            subtitle="Sound and badge counter behavior"
          >
            <div style={{ marginBottom: 20 }}>
              <label style={LABEL_STYLE}>Sound Settings</label>
              <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap' }}>
                {(['default', 'silent', 'custom'] as const).map((opt) => (
                  <label
                    key={opt}
                    style={{
                      display: 'flex',
                      alignItems: 'center',
                      gap: 8,
                      padding: '8px 18px',
                      borderRadius: 'var(--radius-md)',
                      border: `1px solid ${
                        prefs.sound_settings === opt
                          ? 'var(--accent-primary)'
                          : 'var(--border-default)'
                      }`,
                      background:
                        prefs.sound_settings === opt
                          ? 'rgba(59,130,246,0.07)'
                          : 'var(--bg-secondary)',
                      cursor: 'pointer',
                      fontSize: '0.82rem',
                      color:
                        prefs.sound_settings === opt
                          ? 'var(--accent-primary)'
                          : 'var(--text-secondary)',
                      fontWeight:
                        prefs.sound_settings === opt
                          ? 'var(--font-medium)'
                          : 'normal',
                      transition: 'all var(--transition-fast)',
                    }}
                  >
                    <input
                      type="radio"
                      name="sound_settings"
                      value={opt}
                      checked={prefs.sound_settings === opt}
                      onChange={() => updatePref('sound_settings', opt)}
                      style={{ accentColor: 'var(--accent-primary)' }}
                    />
                    {opt.charAt(0).toUpperCase() + opt.slice(1)}
                  </label>
                ))}
              </div>
            </div>

            <div
              style={{
                display: 'flex',
                justifyContent: 'space-between',
                alignItems: 'center',
                paddingTop: 18,
                borderTop: '1px solid var(--border-default)',
              }}
            >
              <div>
                <div
                  style={{
                    fontSize: '0.85rem',
                    fontWeight: 'var(--font-medium)',
                    color: 'var(--text-primary)',
                  }}
                >
                  Badge Counter
                </div>
                <div
                  style={{
                    fontSize: 'var(--text-xs)',
                    color: 'var(--text-tertiary)',
                    marginTop: 2,
                  }}
                >
                  Show unread notification count on app icon
                </div>
              </div>
              <Toggle
                on={prefs.badge_enabled}
                onChange={(v) => updatePref('badge_enabled', v)}
              />
            </div>
          </SectionCard>

          {/* 6. Last Updated */}
          {(prefs.updated_at || prefs.updated_by) && (
            <div
              style={{
                padding: '12px 18px',
                borderRadius: 'var(--radius-md)',
                background: 'var(--bg-secondary)',
                border: '1px solid var(--border-default)',
                marginBottom: 20,
                display: 'flex',
                gap: 24,
                flexWrap: 'wrap',
              }}
            >
              {prefs.updated_at && (
                <div>
                  <span
                    style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}
                  >
                    Last updated:{' '}
                  </span>
                  <span
                    style={{
                      fontSize: 'var(--text-xs)',
                      color: 'var(--text-secondary)',
                      fontWeight: 'var(--font-medium)',
                    }}
                  >
                    {fmtDateTime(prefs.updated_at)}
                  </span>
                </div>
              )}
              {prefs.updated_by && (
                <div>
                  <span
                    style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}
                  >
                    Updated by:{' '}
                  </span>
                  <code
                    style={{
                      fontSize: 'var(--text-xs)',
                      color: 'var(--text-secondary)',
                    }}
                  >
                    {prefs.updated_by}
                  </code>
                </div>
              )}
            </div>
          )}

          {/* 12. Actions bar — sticky bottom */}
          <div
            style={{
              position: 'sticky',
              bottom: 0,
              margin: '0 -32px',
              padding: '14px 32px',
              background: 'var(--bg-primary)',
              borderTop: '1px solid var(--border-default)',
              display: 'flex',
              gap: 10,
              justifyContent: 'flex-end',
              alignItems: 'center',
              zIndex: 10,
            }}
          >
            <button
              onClick={() => setShowResetConfirm(true)}
              disabled={actionsDisabled}
              style={{
                padding: '9px 20px',
                borderRadius: 'var(--radius-md)',
                border: '1px solid var(--border-default)',
                background: 'transparent',
                color: 'var(--text-danger)',
                fontSize: '0.82rem',
                fontWeight: 'var(--font-medium)',
                cursor: actionsDisabled ? 'not-allowed' : 'pointer',
                opacity: actionsDisabled ? 0.5 : 1,
              }}
            >
              {resetting ? 'Resetting…' : 'Reset to Defaults'}
            </button>
            <button
              onClick={handleSave}
              disabled={actionsDisabled}
              style={{
                padding: '9px 26px',
                borderRadius: 'var(--radius-md)',
                border: 'none',
                background: actionsDisabled ? 'var(--bg-tertiary)' : 'var(--accent-primary)',
                color: actionsDisabled ? 'var(--text-tertiary)' : 'var(--text-on-accent)',
                fontSize: '0.82rem',
                fontWeight: 'var(--font-semibold)',
                cursor: actionsDisabled ? 'not-allowed' : 'pointer',
                transition: 'background var(--transition-fast)',
              }}
            >
              {saving ? 'Saving…' : 'Save Changes'}
            </button>
          </div>
        </div>
      )}

      {/* Reset Confirmation Modal */}
      {showResetConfirm && (
        <ResetConfirmModal
          onConfirm={handleReset}
          onCancel={() => setShowResetConfirm(false)}
          loading={resetting}
        />
      )}

      </> /* end listViewMode === 'single' */}
    </div>
  );
}

// ── StatusDot — compact enabled/disabled indicator ────────────────────────────

function StatusDot({ on }: { on: boolean }) {
  return (
    <span style={{
      display: 'inline-flex', alignItems: 'center', gap: 4,
      fontSize: '0.72rem', color: on ? 'var(--success)' : 'var(--text-tertiary)',
    }}>
      <span style={{
        width: 7, height: 7, borderRadius: '50%',
        background: on ? 'var(--success)' : 'var(--border-default)',
        display: 'inline-block',
      }} />
      {on ? 'On' : 'Off'}
    </span>
  );
}
