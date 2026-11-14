import { useState, useEffect, useCallback, useRef } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { realtimeService, type RealtimeChannel, type CreateChannelRequest } from '../../../services/realtime.service';
import { useDialogAccessibility } from '../../../components/ui/useDialogAccessibility';

// Local extension — 'offline' means the channel was seen in this session
// but is no longer returned by the backend (ephemeral channel whose clients
// have all disconnected).
type ChannelStatus = 'active' | 'idle' | 'offline';
type DisplayChannel = Omit<RealtimeChannel, 'status'> & { status: ChannelStatus };

// ── Constants ─────────────────────────────────────────────────────────────────

const POLL_INTERVAL_MS = 3000; // live update interval

const TYPE_COLOR: Record<string, { color: string; bg: string }> = {
  database:  { color: '#6366f1', bg: 'rgba(99,102,241,0.1)'  },
  presence:  { color: '#10b981', bg: 'rgba(16,185,129,0.1)'  },
  broadcast: { color: '#f59e0b', bg: 'rgba(245,158,11,0.1)'  },
  custom:    { color: 'var(--text-secondary)', bg: 'var(--bg-tertiary)' },
};

const STATUS_COLOR: Record<ChannelStatus, { color: string; bg: string; dot: string }> = {
  active:  { color: '#10b981', bg: 'rgba(16,185,129,0.1)',  dot: '#10b981'  },
  idle:    { color: '#f59e0b', bg: 'rgba(245,158,11,0.08)', dot: '#f59e0b'  },
  offline: { color: '#9ca3af', bg: 'rgba(156,163,175,0.1)', dot: '#9ca3af'  },
};

const STATUS_SORT: Record<ChannelStatus, number> = { active: 0, idle: 1, offline: 2 };

// ── Helpers ───────────────────────────────────────────────────────────────────

function fmtRelative(iso: string): string {
  try {
    const diff = Date.now() - new Date(iso).getTime();
    if (diff < 1000)  return 'just now';
    if (diff < 60000) return `${Math.floor(diff / 1000)}s ago`;
    if (diff < 3600000) return `${Math.floor(diff / 60000)}m ago`;
    if (diff < 86400000) return `${Math.floor(diff / 3600000)}h ago`;
    return new Date(iso).toLocaleDateString();
  } catch {
    return '—';
  }
}

function fmtCount(n: number): string {
  if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(1)}M`;
  if (n >= 1_000)     return `${(n / 1_000).toFixed(1)}K`;
  return String(n);
}

// ── Column header ─────────────────────────────────────────────────────────────

const TH_STYLE: React.CSSProperties = {
  padding: '10px 14px',
  textAlign: 'left',
  fontSize: 'var(--text-xs)',
  fontWeight: 'var(--font-semibold)',
  color: 'var(--text-tertiary)',
  textTransform: 'uppercase',
  letterSpacing: '0.04em',
  whiteSpace: 'nowrap',
};

const TD_STYLE: React.CSSProperties = {
  padding: '12px 14px',
  fontSize: 'var(--text-sm)',
  color: 'var(--text-secondary)',
  whiteSpace: 'nowrap',
};

// ── Main page ─────────────────────────────────────────────────────────────────

export default function RealtimeChannelsPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [channels, setChannels]       = useState<DisplayChannel[]>([]);
  const [apiTotal, setApiTotal]       = useState(0);
  const [loading, setLoading]         = useState(true);
  const [liveActive, setLiveActive]   = useState(true);
  const [lastUpdated, setLastUpdated] = useState<Date | null>(null);
  const [error, setError]             = useState<string | null>(null);
  const [filter, setFilter]           = useState('');
  const [showCreate, setShowCreate]   = useState(false);
  const timerRef                      = useRef<ReturnType<typeof setInterval> | null>(null);

  // Accumulate all channels seen in this session so ephemeral SDK channels
  // appear as "offline" after their clients disconnect (the backend no longer
  // returns them, but we still show them with a distinct status).
  const channelCacheRef = useRef<Map<string, DisplayChannel>>(new Map());

  const load = useCallback((silent = false) => {
    if (!id) return;
    if (!silent) setLoading(true);
    realtimeService.listChannels(id)
      .then((res) => {
        const fresh: DisplayChannel[] = (res.channels ?? []).map(ch => ({ ...ch }));

        // Update cache with latest data from the API
        fresh.forEach(ch => channelCacheRef.current.set(ch.name, ch));

        // Build offline list: channels we've seen before that the API no longer returns
        const freshNames = new Set(fresh.map(c => c.name));
        const offline: DisplayChannel[] = [];
        channelCacheRef.current.forEach((ch, name) => {
          if (!freshNames.has(name)) {
            offline.push({ ...ch, status: 'offline', subscribers: 0 });
          }
        });

        // Sort: active → idle → offline; secondary: name ascending
        const merged = [...fresh, ...offline].sort((a, b) => {
          const diff = STATUS_SORT[a.status] - STATUS_SORT[b.status];
          return diff !== 0 ? diff : a.name.localeCompare(b.name);
        });

        setChannels(merged);
        setApiTotal(res.total);
        setLastUpdated(new Date());
        setError(null);
      })
      .catch((e) => setError(e instanceof Error ? e.message : 'Failed to load channels'))
      .finally(() => { if (!silent) setLoading(false); });
  }, [id]);

  // Initial load
  useEffect(() => { load(); }, [load]);

  // Live polling
  useEffect(() => {
    if (!liveActive) {
      if (timerRef.current) clearInterval(timerRef.current);
      timerRef.current = null;
      return;
    }
    timerRef.current = setInterval(() => load(true), POLL_INTERVAL_MS);
    return () => {
      if (timerRef.current) clearInterval(timerRef.current);
    };
  }, [liveActive, load]);

  const filtered = channels.filter((c) =>
    !filter || c.name.toLowerCase().includes(filter.toLowerCase())
  );

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 32px)', maxWidth: 1360 }}>
      {/* Header */}
      <div style={{ display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between', flexWrap: 'wrap', marginBottom: 24, gap: 16 }}>
        <div>
          <h2 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0, letterSpacing: '-0.02em' }}>
            Channels
          </h2>
          <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginTop: 4, marginBottom: 0 }}>
            {(() => {
              const active  = channels.filter(c => c.status === 'active').length;
              const idle    = channels.filter(c => c.status === 'idle').length;
              const offline = channels.filter(c => c.status === 'offline').length;
              const parts: string[] = [];
              if (active)  parts.push(`${active} active`);
              if (idle)    parts.push(`${idle} idle`);
              if (offline) parts.push(`${offline} offline`);
              return parts.length ? parts.join(' · ') : `${apiTotal} channel${apiTotal !== 1 ? 's' : ''}`;
            })()}
            {lastUpdated && (
              <span style={{ marginLeft: 8, color: 'var(--text-muted)', fontSize: 'var(--text-xs)' }}>
                — updated {fmtRelative(lastUpdated.toISOString())}
              </span>
            )}
          </p>
        </div>

        <div style={{ display: 'flex', alignItems: 'center', gap: 10, flexWrap: 'wrap', flexShrink: 0 }}>
          {/* Live toggle */}
          <button
            type="button"
            onClick={() => setLiveActive((v) => !v)}
            style={{
              display: 'flex', alignItems: 'center', gap: 6,
              height: 32, padding: '0 12px',
              borderRadius: 'var(--radius-md)',
              border: `1px solid ${liveActive ? 'var(--status-success-border)' : 'var(--border-subtle)'}`,
              background: liveActive ? 'var(--status-success-bg)' : 'var(--bg-surface)',
              color: liveActive ? 'var(--status-success-fg)' : 'var(--text-secondary)',
              fontSize: 'var(--text-xs)', cursor: 'pointer', fontWeight: 'var(--font-medium)',
            }}
          >
            <span style={{
              width: 6, height: 6, borderRadius: '50%',
              background: liveActive ? 'var(--status-success-fg)' : 'var(--text-muted)',
              animation: liveActive ? 'live-pulse 1.5s ease-in-out infinite' : 'none',
            }} />
            {liveActive ? 'Live' : 'Paused'}
          </button>

          <button
            type="button"
            onClick={() => load()}
            disabled={loading}
            style={{
              height: 32, padding: '0 14px',
              borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-subtle)',
              background: 'var(--bg-surface)',
              color: 'var(--text-secondary)',
              fontSize: 'var(--text-xs)', cursor: 'pointer',
              opacity: loading ? 0.6 : 1,
            }}
          >
            {loading ? 'Refreshing…' : 'Refresh'}
          </button>

          <button
            type="button"
            onClick={() => setShowCreate(true)}
            style={{
              height: 32, padding: '0 14px',
              borderRadius: 'var(--radius-md)',
              border: '1px solid var(--accent-primary)',
              background: 'var(--accent-primary)',
              color: 'var(--text-on-accent)',
              fontSize: 'var(--text-xs)', cursor: 'pointer', fontWeight: 'var(--font-medium)',
            }}
          >
            + Create Channel
          </button>
        </div>
      </div>

      {/* Filter */}
      <input
        aria-label="Filter channels"
        value={filter}
        onChange={(e) => setFilter(e.target.value)}
        placeholder="Filter channels…"
        style={{
          width: '100%', height: 36, padding: '0 12px', marginBottom: 20,
          borderRadius: 'var(--radius-md)', border: '1px solid var(--border-control)',
          backgroundColor: 'var(--bg-input)', color: 'var(--text-primary)',
          fontSize: 'var(--text-sm)', outline: 'none', boxSizing: 'border-box',
        }}
      />

      {error && (
        <p style={{ color: 'var(--error)', fontSize: 'var(--text-sm)', marginBottom: 16 }}>{error}</p>
      )}

      {loading && channels.length === 0 ? (
        <LoadingRows />
      ) : filtered.length === 0 ? (
        <EmptyState hasFilter={!!filter} />
      ) : (
        <div style={{
          borderRadius: 'var(--radius-lg)',
          border: '1px solid var(--border-default)',
          overflow: 'auto',
        }}>
          <table style={{ width: '100%', borderCollapse: 'collapse', minWidth: 900 }}>
            <thead>
              <tr style={{ borderBottom: '1px solid var(--border-default)', backgroundColor: 'var(--bg-secondary)' }}>
                <th style={TH_STYLE}>Channel</th>
                <th style={TH_STYLE}>Type</th>
                <th style={TH_STYLE}>Status</th>
                <th style={{ ...TH_STYLE, textAlign: 'right' }}>Subscribers</th>
                <th style={{ ...TH_STYLE, textAlign: 'right' }}>Publishers</th>
                <th style={{ ...TH_STYLE, textAlign: 'right' }}>Msgs Sent</th>
                <th style={{ ...TH_STYLE, textAlign: 'right' }}>Msgs Received</th>
                <th style={TH_STYLE}>Last Activity</th>
                <th style={TH_STYLE}>Created At</th>
                <th style={{ ...TH_STYLE, maxWidth: 120 }}>Project ID</th>
              </tr>
            </thead>
            <tbody>
              {filtered.map((ch, i) => {
                const tc = TYPE_COLOR[ch.type] ?? TYPE_COLOR.custom;
                const sc = STATUS_COLOR[ch.status] ?? STATUS_COLOR.idle;
                const isLast = i === filtered.length - 1;
                return (
                  <tr
                    key={ch.name}
                    onClick={() => navigate(`/dashboard/projects/${id}/realtime/channels/${encodeURIComponent(ch.name)}`)}
                    style={{
                      borderBottom: isLast ? 'none' : '1px solid var(--border-default)',
                      backgroundColor: 'var(--bg-primary)',
                      transition: 'background 0.1s',
                      cursor: 'pointer',
                    }}
                    onMouseEnter={(e) => { e.currentTarget.style.backgroundColor = 'var(--bg-secondary)'; }}
                    onMouseLeave={(e) => { e.currentTarget.style.backgroundColor = 'var(--bg-primary)'; }}
                  >
                    {/* Channel name */}
                    <td style={{ ...TD_STYLE, fontFamily: 'monospace', color: 'var(--text-primary)', fontWeight: 'var(--font-medium)' }}>
                      {ch.name}
                    </td>

                    {/* Type badge */}
                    <td style={TD_STYLE}>
                      <span style={{
                        fontSize: '0.65rem', fontWeight: 'var(--font-semibold)', textTransform: 'uppercase',
                        letterSpacing: '0.04em', padding: '2px 8px', borderRadius: 'var(--radius-full)',
                        color: tc.color, backgroundColor: tc.bg, border: `1px solid ${tc.color}30`,
                      }}>
                        {ch.type}
                      </span>
                    </td>

                    {/* Status badge */}
                    <td style={TD_STYLE}>
                      <span style={{
                        display: 'inline-flex', alignItems: 'center', gap: 5,
                        fontSize: '0.65rem', fontWeight: 'var(--font-semibold)', textTransform: 'uppercase',
                        letterSpacing: '0.04em', padding: '2px 8px', borderRadius: 'var(--radius-full)',
                        color: sc.color, backgroundColor: sc.bg, border: `1px solid ${sc.dot}30`,
                      }}>
                        <span style={{ width: 5, height: 5, borderRadius: '50%', background: sc.dot }} />
                        {ch.status}
                      </span>
                    </td>

                    {/* Numeric cells */}
                    <td style={{ ...TD_STYLE, textAlign: 'right', fontVariantNumeric: 'tabular-nums' }}>
                      {ch.subscribers}
                    </td>
                    <td style={{ ...TD_STYLE, textAlign: 'right', fontVariantNumeric: 'tabular-nums' }}>
                      {ch.publishers}
                    </td>
                    <td style={{ ...TD_STYLE, textAlign: 'right', fontVariantNumeric: 'tabular-nums' }}>
                      {fmtCount(ch.messages_sent)}
                    </td>
                    <td style={{ ...TD_STYLE, textAlign: 'right', fontVariantNumeric: 'tabular-nums' }}>
                      {fmtCount(ch.messages_received)}
                    </td>

                    {/* Timestamps */}
                    <td style={{ ...TD_STYLE, color: 'var(--text-tertiary)' }}>
                      {fmtRelative(ch.last_activity)}
                    </td>
                    <td style={{ ...TD_STYLE, color: 'var(--text-tertiary)' }}>
                      {fmtRelative(ch.created_at)}
                    </td>

                    {/* Project ID (truncated) */}
                    <td style={{ ...TD_STYLE, fontFamily: 'monospace', fontSize: '0.68rem', color: 'var(--text-tertiary)', maxWidth: 120, overflow: 'hidden', textOverflow: 'ellipsis' }}>
                      {ch.project_id ? ch.project_id.split('-')[0] + '…' : '—'}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}

      {showCreate && id && (
        <CreateChannelModal
          projectId={id}
          onClose={() => setShowCreate(false)}
          onCreated={(ch) => {
            const display: DisplayChannel = { ...ch };
            channelCacheRef.current.set(ch.name, display);
            setChannels((prev) => [display, ...prev.filter(c => c.name !== ch.name)]);
            setApiTotal((t) => t + 1);
            setShowCreate(false);
          }}
        />
      )}

      <style>{`
        @keyframes pulse { 0%,100%{opacity:1} 50%{opacity:0.5} }
        @keyframes live-pulse { 0%,100%{opacity:1;transform:scale(1)} 50%{opacity:0.5;transform:scale(0.8)} }
      `}</style>
    </div>
  );
}

// ── Sub-components ────────────────────────────────────────────────────────────

function EmptyState({ hasFilter }: { hasFilter: boolean }) {
  return (
    <div style={{
      padding: '48px 32px', textAlign: 'center', borderRadius: 'var(--radius-lg)',
      border: '1px dashed var(--border-default)', backgroundColor: 'var(--bg-secondary)',
    }}>
      {hasFilter ? (
        <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)', margin: 0 }}>
          No channels match your filter.
        </p>
      ) : (
        <>
          <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', margin: '0 0 8px', fontWeight: 'var(--font-medium)' }}>
            No channels yet.
          </p>
          <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)', margin: '0 0 6px', maxWidth: 520, marginLeft: 'auto', marginRight: 'auto' }}>
            Channels are shown here whether active, idle, or offline. SDK clients that subscribe via WebSocket appear as <strong>active</strong>; dashboard-created channels with no subscribers show as <strong>idle</strong>; channels seen in this session whose clients have since disconnected appear as <strong>offline</strong>.
          </p>
          <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)', margin: 0, maxWidth: 520, marginLeft: 'auto', marginRight: 'auto' }}>
            Use <strong>Create Channel</strong> to persist a channel, or connect an SDK client to see live channels appear automatically.
          </p>
        </>
      )}
    </div>
  );
}

function LoadingRows() {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
      {[1, 2, 3, 4].map((i) => (
        <div
          key={i}
          style={{ height: 44, borderRadius: 'var(--radius-md)', backgroundColor: 'var(--bg-tertiary)', animation: 'pulse 1.5s ease-in-out infinite' }}
        />
      ))}
    </div>
  );
}

// ── Create Channel Modal ───────────────────────────────────────────────────────

interface CreateChannelModalProps {
  projectId: string;
  onClose: () => void;
  onCreated: (ch: RealtimeChannel) => void;
}

function CreateChannelModal({ projectId, onClose, onCreated }: CreateChannelModalProps) {
  const [form, setForm] = useState<CreateChannelRequest>({
    name:        '',
    description: '',
    visibility:  'public',
    persistence: 'temporary',
  });
  const [saving, setSaving]   = useState(false);
  const [error, setError]     = useState<string | null>(null);

  const set = <K extends keyof CreateChannelRequest>(k: K, v: CreateChannelRequest[K]) =>
    setForm((f) => ({ ...f, [k]: v }));

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!form.name.trim()) { setError('Channel name is required.'); return; }
    setSaving(true);
    setError(null);
    try {
      const ch = await realtimeService.createChannel(projectId, form);
      onCreated(ch);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create channel');
    } finally {
      setSaving(false);
    }
  };

  const dialogRef = useDialogAccessibility<HTMLDivElement>({
    isOpen: true,
    onClose,
    isDismissDisabled: saving,
  });

  const LABEL: React.CSSProperties = {
    display: 'block', fontSize: 'var(--text-xs)', fontWeight: 'var(--font-semibold)',
    color: 'var(--text-secondary)', marginBottom: 6, textTransform: 'uppercase', letterSpacing: '0.04em',
  };

  const INPUT: React.CSSProperties = {
    width: '100%', height: 36, padding: '0 12px', boxSizing: 'border-box',
    borderRadius: 'var(--radius-md)', border: '1px solid var(--border-control)',
    backgroundColor: 'var(--bg-input)', color: 'var(--text-primary)',
    fontSize: 'var(--text-sm)', outline: 'none',
  };

  const SEG_BTN = (active: boolean): React.CSSProperties => ({
    flex: 1, height: 32, border: `1px solid ${active ? 'var(--accent-primary)' : 'var(--border-subtle)'}`,
    borderRadius: 'var(--radius-md)', cursor: 'pointer',
    fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)',
    background: active ? 'var(--accent-primary)' : 'var(--bg-raised)',
    color: active ? 'var(--text-on-accent)' : 'var(--text-secondary)',
    transition: 'background 0.15s, color 0.15s',
  });

  return (
    <div
      ref={dialogRef}
      role="dialog"
      aria-modal="true"
      aria-labelledby="create-channel-title"
      tabIndex={-1}
      onClick={onClose}
      style={{
        position: 'fixed', inset: 0, zIndex: 'var(--z-modal)',
        backgroundColor: 'var(--bg-backdrop)',
        backdropFilter: 'blur(4px)',
        display: 'flex', alignItems: 'center', justifyContent: 'center',
        padding: 16,
        outline: 'none',
      }}
    >
      <div
        onClick={(e) => e.stopPropagation()}
        style={{
          width: 480, maxWidth: '100%',
          backgroundColor: 'var(--bg-surface)',
          borderRadius: 'var(--radius-xl)',
          border: '1px solid var(--border-subtle)',
          boxShadow: 'var(--shadow-xl)',
          padding: 28,
        }}
      >
        {/* Header */}
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 24 }}>
          <h3 id="create-channel-title" style={{ margin: 0, fontSize: 'var(--text-lg)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
            Create Channel
          </h3>
          <button
            type="button"
            aria-label="Close dialog"
            onClick={onClose}
            style={{
              width: 28, height: 28, borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-subtle)', background: 'transparent',
              color: 'var(--text-secondary)', cursor: 'pointer', fontSize: 16, lineHeight: 1,
            }}
          >
            ×
          </button>
        </div>

        <form onSubmit={handleSubmit}>
          {/* Name */}
          <div style={{ marginBottom: 16 }}>
            <label style={LABEL}>Channel Name <span style={{ color: 'var(--error)' }}>*</span></label>
            <input
              style={INPUT}
              value={form.name}
              onChange={(e) => set('name', e.target.value)}
              placeholder="e.g. chat, notifications, presence/room-1"
              autoFocus
            />
            <p style={{ margin: '4px 0 0', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
              Prefix with <code style={{ fontFamily: 'monospace' }}>presence/</code>, <code style={{ fontFamily: 'monospace' }}>broadcast/</code>, or <code style={{ fontFamily: 'monospace' }}>database/</code> to set type automatically.
            </p>
          </div>

          {/* Description */}
          <div style={{ marginBottom: 16 }}>
            <label style={LABEL}>Description <span style={{ color: 'var(--text-tertiary)', fontWeight: 'var(--font-normal)' }}>(optional)</span></label>
            <input
              style={INPUT}
              value={form.description}
              onChange={(e) => set('description', e.target.value)}
              placeholder="What is this channel for?"
            />
          </div>

          {/* Visibility */}
          <div style={{ marginBottom: 16 }}>
            <label style={LABEL}>Visibility</label>
            <div style={{ display: 'flex', gap: 8 }}>
              <button type="button" style={SEG_BTN(form.visibility === 'public')}  onClick={() => set('visibility', 'public')}>Public</button>
              <button type="button" style={SEG_BTN(form.visibility === 'private')} onClick={() => set('visibility', 'private')}>Private</button>
            </div>
            <p style={{ margin: '4px 0 0', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
              {form.visibility === 'public'
                ? 'Any SDK client can subscribe to this channel.'
                : 'Only authenticated clients can subscribe to this channel.'}
            </p>
          </div>

          {/* Persistence */}
          <div style={{ marginBottom: 24 }}>
            <label style={LABEL}>Persistence</label>
            <div style={{ display: 'flex', gap: 8 }}>
              <button type="button" style={SEG_BTN(form.persistence === 'temporary')}  onClick={() => set('persistence', 'temporary')}>Temporary</button>
              <button type="button" style={SEG_BTN(form.persistence === 'persistent')} onClick={() => set('persistence', 'persistent')}>Persistent</button>
            </div>
            <p style={{ margin: '4px 0 0', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
              {form.persistence === 'temporary'
                ? 'Channel is removed when all subscribers disconnect.'
                : 'Channel persists even when there are no active subscribers.'}
            </p>
          </div>

          {error && (
            <p style={{ color: 'var(--error)', fontSize: 'var(--text-sm)', marginBottom: 16 }}>{error}</p>
          )}

          {/* Actions */}
          <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 10 }}>
            <button
              type="button"
              onClick={onClose}
              style={{
                height: 36, padding: '0 18px', borderRadius: 'var(--radius-md)',
                border: '1px solid var(--border-default)', background: 'transparent',
                color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', cursor: 'pointer',
              }}
            >
              Cancel
            </button>
            <button
              type="submit"
              disabled={saving}
              style={{
                height: 36, padding: '0 20px', borderRadius: 'var(--radius-md)',
                border: '1px solid var(--accent-primary)', background: 'var(--accent-primary)',
                color: 'var(--text-on-accent)', fontSize: 'var(--text-sm)', cursor: 'pointer',
                fontWeight: 'var(--font-medium)', opacity: saving ? 0.7 : 1,
              }}
            >
              {saving ? 'Creating…' : 'Create Channel'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
