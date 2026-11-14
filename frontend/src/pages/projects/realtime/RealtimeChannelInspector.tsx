// RealtimeChannelInspector — enterprise channel debugger (Pusher/Ably style)
//
// Data sources (no backend changes required):
//   • Channel info + live metrics  → polls GET /realtime/channels every 3 s
//   • Live event stream            → polls GET /realtime/audit every 2.5 s,
//                                    filters by channel name, accumulates up to 200 events
//
// Channel names with "/" (e.g. presence/room-1) are URL-encoded at navigation time
// and decoded here via decodeURIComponent(channelParam).
import { useState, useEffect, useCallback, useRef } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import {
  realtimeService,
  type RealtimeChannel,
  type RealtimeAuditEntry,
} from '../../../services/realtime.service';

// ── Constants ──────────────────────────────────────────────────────────────────

const METRICS_POLL_MS = 3000;
const EVENTS_POLL_MS  = 2500;
const MAX_EVENTS      = 200;

// ── Event type colour map ──────────────────────────────────────────────────────

interface EventStyle { color: string; bg: string; label: string }

const EVENT_STYLE: Record<string, EventStyle> = {
  CONNECTED:         { color: '#10b981', bg: 'rgba(16,185,129,0.1)',   label: 'CONNECTED'       },
  DISCONNECTED:      { color: '#6b7280', bg: 'rgba(107,114,128,0.1)', label: 'DISCONNECTED'    },
  SUBSCRIBED:        { color: '#3b82f6', bg: 'rgba(59,130,246,0.1)',  label: 'SUBSCRIBED'      },
  UNSUBSCRIBED:      { color: '#f59e0b', bg: 'rgba(245,158,11,0.1)',  label: 'UNSUBSCRIBED'   },
  PUBLISHED:         { color: '#8b5cf6', bg: 'rgba(139,92,246,0.1)',  label: 'PUBLISHED'       },
  MESSAGE_RECEIVED:  { color: '#6366f1', bg: 'rgba(99,102,241,0.1)',  label: 'MSG RECEIVED'    },
  MESSAGE_DELIVERED: { color: '#14b8a6', bg: 'rgba(20,184,166,0.1)',  label: 'MSG DELIVERED'   },
  ERROR:             { color: '#ef4444', bg: 'rgba(239,68,68,0.1)',   label: 'ERROR'           },
};

const DEFAULT_EVENT_STYLE: EventStyle = {
  color: 'var(--text-secondary)',
  bg: 'var(--bg-tertiary)',
  label: '',
};

// ── Channel type colour map ────────────────────────────────────────────────────

const TYPE_COLOR: Record<string, { color: string; bg: string }> = {
  database:  { color: '#6366f1', bg: 'rgba(99,102,241,0.1)'  },
  presence:  { color: '#10b981', bg: 'rgba(16,185,129,0.1)'  },
  broadcast: { color: '#f59e0b', bg: 'rgba(245,158,11,0.1)'  },
  custom:    { color: 'var(--text-secondary)', bg: 'var(--bg-tertiary)' },
};

// ── Helpers ───────────────────────────────────────────────────────────────────

function fmtTime(iso: string): string {
  try {
    return new Date(iso).toLocaleTimeString('en-US', {
      hour12: false, hour: '2-digit', minute: '2-digit', second: '2-digit',
    });
  } catch { return '—'; }
}

function fmtRelative(iso: string): string {
  try {
    const diff = Date.now() - new Date(iso).getTime();
    if (diff < 1000)    return 'just now';
    if (diff < 60_000)  return `${Math.floor(diff / 1000)}s ago`;
    if (diff < 3_600_000) return `${Math.floor(diff / 60_000)}m ago`;
    return new Date(iso).toLocaleString();
  } catch { return '—'; }
}

function fmtDateTime(iso: string): string {
  try { return new Date(iso).toLocaleString(); } catch { return '—'; }
}

// ── Main component ────────────────────────────────────────────────────────────

export default function RealtimeChannelInspector() {
  const { id, channelParam } = useParams<{ id: string; channelParam: string }>();
  const navigate = useNavigate();

  const channelName = decodeURIComponent(channelParam ?? '');

  // ── Channel metrics state ─────────────────────────────────────────────────
  const [channel, setChannel]           = useState<RealtimeChannel | null>(null);
  const [metricsLoading, setMetricsLoading] = useState(true);
  const [metricsError, setMetricsError] = useState<string | null>(null);

  // ── Event stream state ────────────────────────────────────────────────────
  const [events, setEvents]         = useState<RealtimeAuditEntry[]>([]);
  const [expandedId, setExpandedId] = useState<string | null>(null);
  const [liveActive, setLiveActive] = useState(true);
  const [lastEventAt, setLastEventAt] = useState<Date | null>(null);

  // Deduplication set — stable across renders (not reactive state)
  const seenIds = useRef(new Set<string>());

  const metricsTimer = useRef<ReturnType<typeof setInterval> | null>(null);
  const eventsTimer  = useRef<ReturnType<typeof setInterval> | null>(null);

  // ── Fetch channel metrics ─────────────────────────────────────────────────

  const loadMetrics = useCallback((silent = false) => {
    if (!id) return;
    if (!silent) setMetricsLoading(true);
    realtimeService
      .listChannels(id)
      .then((res) => {
        const found = (res.channels ?? []).find((c) => c.name === channelName) ?? null;
        setChannel(found);
        setMetricsError(null);
      })
      .catch((e) => setMetricsError(e instanceof Error ? e.message : 'Failed to load channel'))
      .finally(() => { if (!silent) setMetricsLoading(false); });
  }, [id, channelName]);

  // ── Fetch audit events ────────────────────────────────────────────────────

  const loadEvents = useCallback(() => {
    if (!id) return;
    realtimeService
      .getAudit(id, 100, 0)
      .then((res) => {
        const incoming: RealtimeAuditEntry[] = [];
        for (const entry of res.entries ?? []) {
          // Match events for this channel (or events whose metadata references it)
          const entryChannel = entry.channel ?? (entry.metadata as Record<string, unknown> | null)?.channel as string ?? '';
          if (entryChannel !== channelName) continue;
          if (seenIds.current.has(entry.id)) continue;
          seenIds.current.add(entry.id);
          incoming.push(entry);
        }
        if (incoming.length > 0) {
          setEvents((prev) => [...incoming, ...prev].slice(0, MAX_EVENTS));
          setLastEventAt(new Date());
        }
      })
      .catch(() => { /* event stream errors are silent — metrics still work */ });
  }, [id, channelName]);

  // ── Effects ───────────────────────────────────────────────────────────────

  // Initial loads
  useEffect(() => { loadMetrics(); }, [loadMetrics]);
  useEffect(() => { loadEvents();  }, [loadEvents]);

  // Metrics polling (always runs, even when event stream is paused)
  useEffect(() => {
    metricsTimer.current = setInterval(() => loadMetrics(true), METRICS_POLL_MS);
    return () => { if (metricsTimer.current) clearInterval(metricsTimer.current); };
  }, [loadMetrics]);

  // Event stream polling
  useEffect(() => {
    if (!liveActive) {
      if (eventsTimer.current) clearInterval(eventsTimer.current);
      eventsTimer.current = null;
      return;
    }
    eventsTimer.current = setInterval(loadEvents, EVENTS_POLL_MS);
    return () => { if (eventsTimer.current) clearInterval(eventsTimer.current); };
  }, [liveActive, loadEvents]);

  // ── Helpers ───────────────────────────────────────────────────────────────

  const handleClearEvents = () => {
    setEvents([]);
    seenIds.current.clear();
    setLastEventAt(null);
  };

  const tc = TYPE_COLOR[channel?.type ?? 'custom'] ?? TYPE_COLOR.custom;
  const isActive = channel?.status === 'active';

  // ── Render ────────────────────────────────────────────────────────────────

  return (
    <div style={{ padding: 28, minHeight: '100%', display: 'flex', flexDirection: 'column', gap: 24 }}>

      {/* ── Page header ──────────────────────────────────────────────────── */}
      <div style={{ display: 'flex', alignItems: 'center', gap: 14, flexWrap: 'wrap' }}>
        {/* Back button */}
        <button
          onClick={() => navigate(`/dashboard/projects/${id}/realtime/channels`)}
          style={{
            display: 'flex', alignItems: 'center', gap: 6,
            height: 32, padding: '0 12px',
            borderRadius: 'var(--radius-md)',
            border: '1px solid var(--border-default)',
            background: 'transparent',
            color: 'var(--text-secondary)',
            fontSize: 'var(--text-sm)', cursor: 'pointer', flexShrink: 0,
          }}
        >
          ← Channels
        </button>

        {/* Channel name */}
        <code style={{
          fontSize: 'var(--text-lg)', fontWeight: 'var(--font-semibold)',
          color: 'var(--text-primary)', fontFamily: 'monospace',
          overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap',
          maxWidth: 320,
        }}>
          {channelName}
        </code>

        {/* Badges — shown once channel data arrives */}
        {channel && (
          <>
            <Chip color={tc.color} bg={tc.bg}>{channel.type}</Chip>
            <Chip
              color={isActive ? '#10b981' : 'var(--text-tertiary)'}
              bg={isActive ? 'rgba(16,185,129,0.1)' : 'var(--bg-tertiary)'}
              dot={isActive ? '#10b981' : 'var(--text-tertiary)'}
            >
              {channel.status}
            </Chip>
          </>
        )}

        {metricsLoading && !channel && (
          <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)' }}>Loading…</span>
        )}
        {metricsError && (
          <span style={{ fontSize: 'var(--text-sm)', color: 'var(--error)' }}>⚠ {metricsError}</span>
        )}
      </div>

      {/* ── Body: info+metrics (left) + event stream (right) ─────────────── */}
      <div style={{
        display: 'grid',
        gridTemplateColumns: 'minmax(300px, 380px) 1fr',
        gap: 20,
        alignItems: 'start',
        flex: 1,
      }}>

        {/* ── Left column ────────────────────────────────────────────────── */}
        <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>

          {/* Channel Information */}
          <Panel title="Channel Information">
            <InfoRow label="Name">
              <code style={{ fontFamily: 'monospace', fontSize: 'var(--text-sm)', color: 'var(--text-primary)' }}>
                {channelName}
              </code>
            </InfoRow>
            <InfoRow label="Type">
              {channel
                ? <Chip color={tc.color} bg={tc.bg}>{channel.type}</Chip>
                : <Skeleton w={60} />}
            </InfoRow>
            <InfoRow label="Status">
              {channel
                ? <span style={{ color: isActive ? '#10b981' : 'var(--text-tertiary)', fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)' }}>{channel.status}</span>
                : <Skeleton w={50} />}
            </InfoRow>
            <InfoRow label="Created">
              {channel
                ? <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>{fmtDateTime(channel.created_at)}</span>
                : <Skeleton w={120} />}
            </InfoRow>
            <InfoRow label="Last Activity" last>
              {channel
                ? <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>{fmtRelative(channel.last_activity)}</span>
                : <Skeleton w={80} />}
            </InfoRow>
          </Panel>

          {/* Live Metrics */}
          <Panel title="Live Metrics">
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 10, padding: '12px 14px 14px' }}>
              <Metric
                value={channel?.subscribers      ?? 0}
                label="Subscribers"
                color="#3b82f6"
                loading={metricsLoading && !channel}
              />
              <Metric
                value={channel?.publishers       ?? 0}
                label="Publishers"
                color="#8b5cf6"
                loading={metricsLoading && !channel}
              />
              <Metric
                value={channel?.messages_received ?? 0}
                label="Msgs Published"
                color="#6366f1"
                loading={metricsLoading && !channel}
              />
              <Metric
                value={channel?.messages_sent     ?? 0}
                label="Msgs Delivered"
                color="#10b981"
                loading={metricsLoading && !channel}
              />
              <Metric
                value={channel?.subscribers       ?? 0}
                label="Active Connections"
                color="#f59e0b"
                loading={metricsLoading && !channel}
                span2
              />
            </div>
          </Panel>
        </div>

        {/* ── Right column: event stream ─────────────────────────────────── */}
        <LiveEventStream
          channelName={channelName}
          events={events}
          expandedId={expandedId}
          onExpand={(eid) => setExpandedId((prev) => (prev === eid ? null : eid))}
          liveActive={liveActive}
          onToggleLive={() => setLiveActive((v) => !v)}
          onClear={handleClearEvents}
          lastEventAt={lastEventAt}
        />
      </div>

      <style>{`
        @keyframes pulse       { 0%,100%{opacity:1} 50%{opacity:0.4} }
        @keyframes live-pulse  { 0%,100%{opacity:1;transform:scale(1)} 50%{opacity:0.6;transform:scale(0.8)} }
        @keyframes slide-in    { from{opacity:0;transform:translateY(-3px)} to{opacity:1;transform:translateY(0)} }
      `}</style>
    </div>
  );
}

// ── Panel ─────────────────────────────────────────────────────────────────────

function Panel({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <div style={{
      borderRadius: 'var(--radius-lg)',
      border: '1px solid var(--border-default)',
      backgroundColor: 'var(--bg-primary)',
      overflow: 'hidden',
    }}>
      <div style={{
        padding: '10px 16px',
        borderBottom: '1px solid var(--border-default)',
        backgroundColor: 'var(--bg-secondary)',
        fontSize: 'var(--text-xs)', fontWeight: 'var(--font-semibold)',
        color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.06em',
      }}>
        {title}
      </div>
      {children}
    </div>
  );
}

// ── InfoRow ───────────────────────────────────────────────────────────────────

function InfoRow({ label, children, last }: { label: string; children: React.ReactNode; last?: boolean }) {
  return (
    <div style={{
      display: 'flex', alignItems: 'center', justifyContent: 'space-between',
      padding: '9px 16px',
      borderBottom: last ? 'none' : '1px solid var(--border-default)',
      gap: 8,
    }}>
      <span style={{
        fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)',
        color: 'var(--text-tertiary)', textTransform: 'uppercase',
        letterSpacing: '0.04em', flexShrink: 0,
      }}>
        {label}
      </span>
      <div style={{ overflow: 'hidden', textOverflow: 'ellipsis' }}>{children}</div>
    </div>
  );
}

// ── Metric tile ───────────────────────────────────────────────────────────────

function Metric({
  value, label, color, loading, span2,
}: {
  value: number; label: string; color: string; loading?: boolean; span2?: boolean;
}) {
  return (
    <div style={{
      padding: '12px 14px',
      borderRadius: 'var(--radius-md)',
      border: '1px solid var(--border-default)',
      backgroundColor: 'var(--bg-secondary)',
      ...(span2 ? { gridColumn: '1 / -1' } : {}),
    }}>
      {loading ? (
        <div style={{ height: 28, width: 48, borderRadius: 4, backgroundColor: 'var(--bg-tertiary)', animation: 'pulse 1.5s ease-in-out infinite', marginBottom: 4 }} />
      ) : (
        <div style={{
          fontSize: 'var(--text-xl)', fontWeight: 'var(--font-bold)',
          color, fontVariantNumeric: 'tabular-nums', lineHeight: 1.1,
        }}>
          {value.toLocaleString()}
        </div>
      )}
      <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', marginTop: 3 }}>
        {label}
      </div>
    </div>
  );
}

// ── Chip badge ────────────────────────────────────────────────────────────────

function Chip({ color, bg, dot, children }: { color: string; bg: string; dot?: string; children: React.ReactNode }) {
  return (
    <span style={{
      display: 'inline-flex', alignItems: 'center', gap: 5,
      fontSize: '0.65rem', fontWeight: 'var(--font-semibold)', textTransform: 'uppercase',
      letterSpacing: '0.04em', padding: '2px 8px', borderRadius: 'var(--radius-full)',
      color, backgroundColor: bg, border: `1px solid ${color}30`,
      flexShrink: 0,
    }}>
      {dot && <span style={{ width: 5, height: 5, borderRadius: '50%', background: dot, flexShrink: 0 }} />}
      {children}
    </span>
  );
}

// ── Skeleton ──────────────────────────────────────────────────────────────────

function Skeleton({ w }: { w: number }) {
  return (
    <div style={{
      height: 14, width: w, borderRadius: 4,
      backgroundColor: 'var(--bg-tertiary)',
      animation: 'pulse 1.5s ease-in-out infinite',
    }} />
  );
}

// ── Live Event Stream ─────────────────────────────────────────────────────────

interface LiveEventStreamProps {
  channelName:  string;
  events:       RealtimeAuditEntry[];
  expandedId:   string | null;
  onExpand:     (id: string) => void;
  liveActive:   boolean;
  onToggleLive: () => void;
  onClear:      () => void;
  lastEventAt:  Date | null;
}

function LiveEventStream({
  channelName, events, expandedId, onExpand,
  liveActive, onToggleLive, onClear, lastEventAt,
}: LiveEventStreamProps) {
  return (
    <div style={{
      borderRadius: 'var(--radius-lg)',
      border: '1px solid var(--border-default)',
      backgroundColor: 'var(--bg-primary)',
      display: 'flex', flexDirection: 'column',
      // Fills available vertical space without overflowing the page
      maxHeight: 'calc(100vh - 200px)',
      overflow: 'hidden',
    }}>

      {/* ── Stream toolbar ─────────────────────────────────────────────── */}
      <div style={{
        padding: '10px 16px',
        borderBottom: '1px solid var(--border-default)',
        backgroundColor: 'var(--bg-secondary)',
        display: 'flex', alignItems: 'center', justifyContent: 'space-between',
        flexShrink: 0,
        gap: 12,
      }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
          <span style={{
            fontSize: 'var(--text-xs)', fontWeight: 'var(--font-semibold)',
            color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.06em',
          }}>
            Live Event Stream
          </span>

          {events.length > 0 && (
            <span style={{
              fontSize: '0.6rem', fontWeight: 'var(--font-semibold)',
              padding: '1px 6px', borderRadius: 'var(--radius-full)',
              backgroundColor: 'var(--bg-tertiary)', color: 'var(--text-tertiary)',
            }}>
              {events.length}{events.length >= MAX_EVENTS ? '+' : ''}
            </span>
          )}

          {lastEventAt && (
            <span style={{ fontSize: '0.65rem', color: 'var(--text-tertiary)' }}>
              — {fmtRelative(lastEventAt.toISOString())}
            </span>
          )}
        </div>

        <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexShrink: 0 }}>
          {events.length > 0 && (
            <button
              onClick={onClear}
              style={{
                height: 28, padding: '0 10px',
                borderRadius: 'var(--radius-md)',
                border: '1px solid var(--border-default)',
                background: 'transparent',
                color: 'var(--text-tertiary)',
                fontSize: 'var(--text-xs)', cursor: 'pointer',
              }}
            >
              Clear
            </button>
          )}
          <button
            onClick={onToggleLive}
            style={{
              display: 'flex', alignItems: 'center', gap: 5,
              height: 28, padding: '0 10px',
              borderRadius: 'var(--radius-md)',
              border: `1px solid ${liveActive ? 'var(--success)' : 'var(--border-default)'}`,
              background: liveActive ? 'rgba(16,185,129,0.08)' : 'transparent',
              color: liveActive ? 'var(--success)' : 'var(--text-secondary)',
              fontSize: 'var(--text-xs)', cursor: 'pointer', fontWeight: 'var(--font-medium)',
            }}
          >
            <span style={{
              width: 5, height: 5, borderRadius: '50%',
              background: liveActive ? 'var(--success)' : 'var(--text-tertiary)',
              animation: liveActive ? 'live-pulse 1.5s ease-in-out infinite' : 'none',
            }} />
            {liveActive ? 'Live' : 'Paused'}
          </button>
        </div>
      </div>

      {/* ── Column headers (visible when there are events) ────────────── */}
      {events.length > 0 && (
        <div style={{
          display: 'grid',
          gridTemplateColumns: '76px 128px 1fr 1fr 58px 20px',
          padding: '5px 16px',
          borderBottom: '1px solid var(--border-default)',
          backgroundColor: 'var(--bg-secondary)',
          flexShrink: 0,
        }}>
          {['TIME', 'EVENT', 'USER ID', 'CHANNEL', 'RESULT', ''].map((h) => (
            <span key={h} style={{
              fontSize: '0.58rem', fontWeight: 'var(--font-semibold)',
              color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.05em',
            }}>
              {h}
            </span>
          ))}
        </div>
      )}

      {/* ── Events list ────────────────────────────────────────────────── */}
      <div style={{ overflowY: 'auto', flex: 1 }}>
        {events.length === 0 ? (
          <EmptyStream channelName={channelName} liveActive={liveActive} />
        ) : (
          events.map((entry) => (
            <EventRow
              key={entry.id}
              entry={entry}
              expanded={expandedId === entry.id}
              onExpand={() => onExpand(entry.id)}
            />
          ))
        )}
      </div>
    </div>
  );
}

// ── Event Row ─────────────────────────────────────────────────────────────────

function EventRow({
  entry,
  expanded,
  onExpand,
}: {
  entry:    RealtimeAuditEntry;
  expanded: boolean;
  onExpand: () => void;
}) {
  const style = EVENT_STYLE[entry.event_type] ?? DEFAULT_EVENT_STYLE;
  const label = style.label || entry.event_type;
  const isFail = entry.result === 'failure' || entry.result === 'error' || entry.result === 'fail';

  // Full payload shown in expanded JSON
  const fullPayload = {
    ...entry.metadata,
    _meta: {
      id:          entry.id,
      event_type:  entry.event_type,
      actor_id:    entry.actor_id,
      actor_type:  entry.actor_type,
      channel:     entry.channel,
      result:      entry.result,
      message:     entry.message,
      ip_address:  entry.ip_address,
      user_agent:  entry.user_agent,
      created_at:  entry.created_at,
    },
  };

  return (
    <div
      style={{
        borderBottom: '1px solid var(--border-default)',
        animation: 'slide-in 0.15s ease-out',
      }}
    >
      {/* Main clickable row */}
      <div
        role="button"
        tabIndex={0}
        onClick={onExpand}
        onKeyDown={(e) => e.key === 'Enter' && onExpand()}
        style={{
          display: 'grid',
          gridTemplateColumns: '76px 128px 1fr 1fr 58px 20px',
          padding: '8px 16px',
          cursor: 'pointer',
          alignItems: 'center',
          backgroundColor: expanded ? 'var(--bg-secondary)' : 'transparent',
          transition: 'background 0.1s',
        }}
        onMouseEnter={(e) => {
          if (!expanded) e.currentTarget.style.backgroundColor = 'var(--bg-overlay)';
        }}
        onMouseLeave={(e) => {
          if (!expanded) e.currentTarget.style.backgroundColor = 'transparent';
        }}
      >
        {/* Timestamp */}
        <span style={{
          fontFamily: 'monospace', fontSize: '0.7rem',
          color: 'var(--text-tertiary)', whiteSpace: 'nowrap',
        }}>
          {fmtTime(entry.created_at)}
        </span>

        {/* Event type badge */}
        <span style={{
          display: 'inline-block',
          fontSize: '0.58rem', fontWeight: 'var(--font-semibold)', letterSpacing: '0.04em',
          padding: '2px 7px', borderRadius: 'var(--radius-full)',
          color: style.color, backgroundColor: style.bg,
          maxWidth: 118, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap',
        }}>
          {label}
        </span>

        {/* User ID */}
        <span style={{
          fontFamily: 'monospace', fontSize: '0.7rem',
          color: 'var(--text-secondary)', overflow: 'hidden',
          textOverflow: 'ellipsis', whiteSpace: 'nowrap', paddingRight: 8,
        }}>
          {entry.actor_id ?? '—'}
        </span>

        {/* Channel */}
        <span style={{
          fontFamily: 'monospace', fontSize: '0.7rem',
          color: 'var(--text-tertiary)', overflow: 'hidden',
          textOverflow: 'ellipsis', whiteSpace: 'nowrap', paddingRight: 8,
        }}>
          {entry.channel ?? '—'}
        </span>

        {/* Result */}
        <span style={{
          fontSize: '0.6rem', fontWeight: 'var(--font-semibold)',
          textTransform: 'uppercase', letterSpacing: '0.04em',
          color: isFail ? '#ef4444' : '#10b981',
        }}>
          {isFail ? 'FAIL' : 'OK'}
        </span>

        {/* Expand chevron */}
        <span style={{
          color: 'var(--text-tertiary)', fontSize: '0.7rem',
          textAlign: 'right', userSelect: 'none',
          transition: 'transform 0.15s',
          display: 'inline-block',
          transform: expanded ? 'rotate(90deg)' : 'none',
        }}>
          ▸
        </span>
      </div>

      {/* ── Expanded panel ──────────────────────────────────────────────── */}
      {expanded && (
        <div style={{
          borderTop: '1px solid var(--border-default)',
          backgroundColor: 'var(--bg-secondary)',
          padding: '14px 16px 18px',
        }}>
          {/* Optional message */}
          {entry.message && (
            <div style={{
              marginBottom: 14, padding: '8px 12px',
              backgroundColor: isFail ? 'rgba(239,68,68,0.08)' : 'rgba(16,185,129,0.08)',
              borderLeft: `3px solid ${isFail ? '#ef4444' : '#10b981'}`,
              borderRadius: '0 var(--radius-sm) var(--radius-sm) 0',
              fontSize: 'var(--text-sm)', color: 'var(--text-primary)',
            }}>
              {entry.message}
            </div>
          )}

          {/* Metadata fields */}
          <div style={{
            display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))',
            gap: 10, marginBottom: 14,
          }}>
            <FieldBox label="Event Type"  value={entry.event_type} />
            <FieldBox label="Actor Type"  value={entry.actor_type} />
            <FieldBox label="Result"      value={entry.result} />
            <FieldBox label="Actor ID"    value={entry.actor_id   ?? '—'} mono />
            <FieldBox label="Channel"     value={entry.channel    ?? '—'} mono />
            <FieldBox label="IP Address"  value={entry.ip_address ?? '—'} mono />
          </div>

          {/* JSON payload viewer */}
          <div>
            <div style={{
              fontSize: '0.6rem', fontWeight: 'var(--font-semibold)',
              color: 'var(--text-tertiary)', textTransform: 'uppercase',
              letterSpacing: '0.05em', marginBottom: 6,
            }}>
              Event Payload (JSON)
            </div>
            <pre style={{
              margin: 0, padding: '10px 14px',
              borderRadius: 'var(--radius-md)',
              backgroundColor: 'var(--bg-primary)',
              border: '1px solid var(--border-default)',
              fontSize: '0.7rem', fontFamily: 'monospace',
              color: 'var(--text-secondary)',
              overflowX: 'auto', overflowY: 'auto',
              whiteSpace: 'pre-wrap', wordBreak: 'break-word',
              maxHeight: 300, lineHeight: 1.6,
            }}>
              {JSON.stringify(fullPayload, null, 2)}
            </pre>
          </div>
        </div>
      )}
    </div>
  );
}

// ── FieldBox ──────────────────────────────────────────────────────────────────

function FieldBox({ label, value, mono }: { label: string; value: string; mono?: boolean }) {
  return (
    <div>
      <div style={{
        fontSize: '0.58rem', fontWeight: 'var(--font-semibold)',
        color: 'var(--text-tertiary)', textTransform: 'uppercase',
        letterSpacing: '0.05em', marginBottom: 3,
      }}>
        {label}
      </div>
      <div style={{
        fontSize: 'var(--text-xs)', color: 'var(--text-primary)',
        fontFamily: mono ? 'monospace' : 'inherit',
        overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap',
      }}>
        {value}
      </div>
    </div>
  );
}

// ── Empty state ───────────────────────────────────────────────────────────────

function EmptyStream({ channelName, liveActive }: { channelName: string; liveActive: boolean }) {
  return (
    <div style={{ padding: '52px 32px', textAlign: 'center' }}>
      <div style={{ fontSize: 28, marginBottom: 12 }}>📡</div>
      <p style={{
        fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)',
        color: 'var(--text-secondary)', margin: '0 0 8px',
      }}>
        {liveActive ? 'Waiting for events…' : 'Stream paused'}
      </p>
      <p style={{
        fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)',
        margin: 0, maxWidth: 400, marginLeft: 'auto', marginRight: 'auto', lineHeight: 1.5,
      }}>
        {liveActive ? (
          <>
            Events on <code style={{ fontFamily: 'monospace' }}>{channelName}</code> will appear
            here as they are logged. Make sure <strong>Audit Logs</strong> are enabled in{' '}
            Realtime → Settings.
          </>
        ) : (
          'Click Live to resume the event stream.'
        )}
      </p>
    </div>
  );
}
