import { useState, useEffect, useCallback } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { mediaService } from '../../../services/media.service';
import { useMediaEvents } from '../../../hooks/useMediaEvents';
import type { LiveSession, MediaOverview, MediaStreamEvent } from '../../../types/media.types';
import {
  card, cardLabel, ErrBanner, errorText, formatBytes, formatDuration, formatTime, ghostBtn, LiveFeedBadge,
  Loader, PageHeader, Pill, StatCard, StatusBadge, tableWrap, td, th, emptyCell,
} from './shared';

/**
 * GET /overview + GET /sessions?status=live, refreshed by the project-wide
 * live feed (GET /events, SSE). Recent feed events are listed for visibility.
 */
export default function MediaOverviewPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [overview, setOverview] = useState<MediaOverview | null>(null);
  const [live, setLive] = useState<LiveSession[]>([]);
  const [recent, setRecent] = useState<MediaStreamEvent[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(() => {
    if (!id) return;
    Promise.all([mediaService.getOverview(id), mediaService.listSessions(id, { status: 'live', limit: 20 })])
      .then(([o, s]) => { setOverview(o); setLive(s.items); setError(null); })
      .catch((e) => setError(errorText(e, 'Failed to load overview')))
      .finally(() => setLoading(false));
  }, [id]);

  useEffect(() => { load(); }, [load]);

  const feed = useMediaEvents(id, null, () => load(), {
    throttleMs: 2000,
    filter: (e) => e.event !== 'participant_speaking_changed',
    onEvent: (e) => { if (e.event !== 'participant_speaking_changed') setRecent((r) => [e, ...r].slice(0, 15)); },
  });

  if (loading) return <Loader label="Loading overview…" />;
  if (!overview) return (
    <div style={{ padding: 'clamp(16px, 3vw, 32px)' }}>
      <ErrBanner msg={error ?? 'No data'} />
      <button onClick={load} style={{ height: 32, padding: '0 14px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', backgroundColor: 'var(--bg-secondary)', color: 'var(--text-primary)', cursor: 'pointer', fontSize: 'var(--text-sm)' }}>Retry</button>
    </div>
  );

  const ps = overview.permission_stats;
  const base = `/dashboard/projects/${id}/media`;

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 32px)', maxWidth: 1200 }}>
      <PageHeader title="Media Overview" subtitle="Live SFU activity and today's totals.">
        <LiveFeedBadge feed={feed} />
        <Pill label={overview.media_enabled ? 'media enabled' : 'media disabled'} color={overview.media_enabled ? '#16a34a' : 'var(--text-tertiary)'} />
        <button style={ghostBtn} onClick={load}>Refresh</button>
      </PageHeader>
      {error && <ErrBanner msg={error} />}

      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(180px, 1fr))', gap: 16, marginBottom: 24 }}>
        <StatCard label="Live sessions" value={overview.live_sessions} />
        <StatCard label="Active sessions" value={overview.active_sessions} />
        <StatCard label="Active publishers" value={overview.active_publishers} />
        <StatCard label="Active subscribers" value={overview.active_subscribers} />
        <StatCard label="Sessions today" value={overview.today_sessions} />
        <StatCard label="Participants today" value={overview.today_participants} />
        <StatCard label="Publishers today" value={overview.today_publishers} />
        <StatCard label="Duration today" value={formatDuration(overview.today_duration_sec)} />
        <StatCard label="Bandwidth today" value={formatBytes(overview.today_bandwidth_bytes)} />
        <StatCard label="Peak participants" value={overview.peak_concurrent_participants} />
        <StatCard label="Peak publishers" value={overview.peak_concurrent_publishers} />
      </div>

      {ps && (
        <div style={{ ...card, marginBottom: 24 }}>
          <div style={cardLabel}>Live permission state</div>
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(140px, 1fr))', gap: 10, marginTop: 10 }}>
            {([
              ['Pending requests', ps.pending_requests], ['Waiting users', ps.waiting_users], ['Audience', ps.audience],
              ['On stage', ps.on_stage], ['Publishing', ps.publishing], ['Screen sharing', ps.screen_sharing],
              ['Muted', ps.muted], ['Camera disabled', ps.camera_disabled], ['Pinned', ps.pinned], ['Spotlighted', ps.spotlighted],
            ] as [string, number][]).map(([l, v]) => (
              <div key={l}><div style={{ fontSize: 11, color: 'var(--text-tertiary)' }}>{l}</div><div style={{ fontSize: 'var(--text-lg)', color: 'var(--text-primary)', fontWeight: 600 }}>{v}</div></div>
            ))}
          </div>
        </div>
      )}

      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(min(100%, 340px), 1fr))', gap: 16 }}>
        <div>
          <div style={{ ...cardLabel, marginBottom: 8 }}>Live sessions</div>
          <div style={tableWrap}>
            <table style={{ width: '100%', borderCollapse: 'collapse' }}>
              <thead><tr style={{ backgroundColor: 'var(--bg-tertiary)' }}>{['Title', 'Mode', 'Participants', 'Status'].map((h) => <th key={h} style={th}>{h}</th>)}</tr></thead>
              <tbody>
                {live.length === 0 ? <tr><td colSpan={4} style={emptyCell}>No live sessions.</td></tr> : live.map((s) => (
                  <tr key={s.id} style={{ borderTop: '1px solid var(--border-default)', cursor: 'pointer' }}
                    onClick={() => navigate(s.voice_room ? `${base}/voice-rooms/${s.id}` : `${base}/sessions/${s.id}`)}>
                    <td style={{ ...td, color: 'var(--text-primary)' }}>{s.title}</td>
                    <td style={td}>{s.voice_room ? 'voice' : s.session_mode}</td>
                    <td style={td}>{s.total_participants}</td>
                    <td style={td}><StatusBadge status={s.status} /></td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
        <div>
          <div style={{ ...cardLabel, marginBottom: 8 }}>Recent live events</div>
          <div style={{ ...card, padding: 0 }}>
            {recent.length === 0 ? <div style={emptyCell}>Waiting for events…</div> : recent.map((e, i) => (
              <div key={`${e.at}-${i}`} style={{ display: 'flex', gap: 10, padding: '6px 12px', borderTop: i ? '1px solid var(--border-default)' : undefined, fontSize: 12 }}>
                <span style={{ color: 'var(--text-tertiary)', width: 80, flexShrink: 0 }}>{formatTime(e.at)}</span>
                <span style={{ fontFamily: 'monospace', color: 'var(--text-primary)', flex: 1 }}>{e.event}</span>
                <span style={{ fontFamily: 'monospace', color: 'var(--text-tertiary)' }}>{e.session_id.slice(0, 8)}</span>
              </div>
            ))}
          </div>
        </div>
      </div>

      <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', marginTop: 16 }}>Last updated: {new Date(overview.updated_at).toLocaleTimeString()}</p>
    </div>
  );
}
