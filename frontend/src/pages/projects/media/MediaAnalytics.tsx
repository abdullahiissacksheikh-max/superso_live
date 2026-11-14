import { useState, useEffect } from 'react';
import { useParams } from 'react-router-dom';
import { mediaService, type MediaUsageDay } from '../../../services/media.service';

export default function MediaAnalyticsPage() {
  const { id } = useParams<{ id: string }>();
  const [usage, setUsage] = useState<MediaUsageDay[]>([]);
  const [days, setDays] = useState(30);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!id) return;
    setLoading(true);
    setError(null);
    mediaService
      .getUsage(id, days)
      .then((res) => setUsage(res.usage))
      .catch((e) => setError(e instanceof Error ? e.message : 'Failed to load analytics'))
      .finally(() => setLoading(false));
  }, [id, days]);

  const totalSessions     = usage.reduce((s, d) => s + d.total_sessions, 0);
  const totalParticipants = usage.reduce((s, d) => s + d.total_participants, 0);
  const peakParticipants  = usage.reduce((m, d) => Math.max(m, d.peak_concurrent_participants), 0);
  const avgDurationSec    = usage.length > 0 ? usage.reduce((s, d) => s + d.total_duration_sec, 0) / (totalSessions || 1) : 0;

  const maxParticipants = usage.reduce((m, d) => Math.max(m, d.total_participants), 1);
  const maxSessions     = usage.reduce((m, d) => Math.max(m, d.total_sessions), 1);

  return (
    <div style={{ padding: 32 }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 24 }}>
        <div>
          <h2 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>
            Analytics
          </h2>
          <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginTop: 4 }}>
            Engagement and growth metrics for your media engine.
          </p>
        </div>
        <select
          value={days}
          onChange={(e) => setDays(Number(e.target.value))}
          style={{ height: 34, padding: '0 10px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', backgroundColor: 'var(--bg-secondary)', color: 'var(--text-primary)', fontSize: 'var(--text-sm)' }}
        >
          <option value={7}>Last 7 days</option>
          <option value={14}>Last 14 days</option>
          <option value={30}>Last 30 days</option>
          <option value={90}>Last 90 days</option>
        </select>
      </div>

      {/* KPIs */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))', gap: 12, marginBottom: 28 }}>
        <KPICard label="Total Sessions"     value={String(totalSessions)}     sub="This period"               color="#6366f1" />
        <KPICard label="Total Participants" value={String(totalParticipants)} sub="Daily joins, summed"                color="#0ea5e9" />
        <KPICard label="Peak Concurrent"    value={String(peakParticipants)}  sub="Max participants at once"   color="#10b981" />
        <KPICard label="Avg Session"        value={formatDuration(avgDurationSec)} sub="Per session"           color="#f59e0b" />
      </div>

      {loading ? (
        <LoadingRow />
      ) : error ? (
        <p style={{ fontSize: 'var(--text-sm)', color: 'var(--error)' }}>{error}</p>
      ) : usage.length === 0 ? (
        <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)' }}>No data for this period.</p>
      ) : (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 24 }}>
          {/* Participant trend */}
          <ChartCard title="Participants per Day">
            {[...usage].reverse().map((day) => (
              <ChartBar
                key={day.date}
                date={day.date}
                value={day.total_participants}
                max={maxParticipants}
                color="#0ea5e9"
              />
            ))}
          </ChartCard>

          {/* Sessions trend */}
          <ChartCard title="Sessions per Day">
            {[...usage].reverse().map((day) => (
              <ChartBar
                key={day.date}
                date={day.date}
                value={day.total_sessions}
                max={maxSessions}
                color="#6366f1"
              />
            ))}
          </ChartCard>
        </div>
      )}
    </div>
  );
}

function KPICard({ label, value, sub, color }: { label: string; value: string; sub: string; color: string }) {
  return (
    <div style={{ padding: 16, borderRadius: 'var(--radius-lg)', border: '1px solid var(--border-default)', backgroundColor: 'var(--bg-secondary)' }}>
      <div style={{ display: 'flex', alignItems: 'center', gap: 6, marginBottom: 8 }}>
        <div style={{ width: 6, height: 6, borderRadius: '50%', backgroundColor: color }} />
        <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.04em' }}>{label}</span>
      </div>
      <p style={{ margin: '0 0 2px', fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>{value}</p>
      <p style={{ margin: 0, fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>{sub}</p>
    </div>
  );
}

function ChartCard({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <div style={{ padding: 20, borderRadius: 'var(--radius-lg)', border: '1px solid var(--border-default)', backgroundColor: 'var(--bg-secondary)' }}>
      <p style={{ margin: '0 0 16px', fontSize: 'var(--text-xs)', fontWeight: 'var(--font-semibold)', color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.04em' }}>
        {title}
      </p>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 5 }}>
        {children}
      </div>
    </div>
  );
}

function ChartBar({ date, value, max, color }: { date: string; value: number; max: number; color: string }) {
  const pct = max > 0 ? (value / max) * 100 : 0;
  return (
    <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
      <span style={{ width: 72, fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', flexShrink: 0, textAlign: 'right' }}>
        {new Date(date).toLocaleDateString('en', { month: 'short', day: 'numeric' })}
      </span>
      <div style={{ flex: 1, height: 16, backgroundColor: 'var(--bg-tertiary)', borderRadius: 3, overflow: 'hidden' }}>
        <div style={{ height: '100%', width: `${pct}%`, backgroundColor: color, borderRadius: 3, minWidth: pct > 0 ? 3 : 0 }} />
      </div>
      <span style={{ width: 40, fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', flexShrink: 0 }}>
        {value}
      </span>
    </div>
  );
}

function LoadingRow() {
  return (
    <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="var(--text-tertiary)" strokeWidth="2" style={{ animation: 'spin 0.7s linear infinite' }}>
        <style>{`@keyframes spin{to{transform:rotate(360deg)}}`}</style>
        <path d="M12 2v4M12 18v4M4.93 4.93l2.83 2.83M16.24 16.24l2.83 2.83M2 12h4M18 12h4M4.93 19.07l2.83-2.83M16.24 7.76l2.83-2.83" />
      </svg>
      <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)' }}>Loading analytics…</span>
    </div>
  );
}

function formatDuration(sec: number): string {
  const h = Math.floor(sec / 3600); const m = Math.floor((sec % 3600) / 60);
  return h > 0 ? `${h}h ${m}m` : `${m}m`;
}
