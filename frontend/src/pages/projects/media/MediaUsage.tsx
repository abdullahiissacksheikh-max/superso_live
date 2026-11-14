import { useState, useEffect } from 'react';
import { useParams } from 'react-router-dom';
import { mediaService, type MediaUsageDay } from '../../../services/media.service';

export default function MediaUsagePage() {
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
      .catch((e) => setError(e instanceof Error ? e.message : 'Failed to load usage'))
      .finally(() => setLoading(false));
  }, [id, days]);

  const totals = usage.reduce(
    (acc, d) => ({
      total_sessions:        acc.total_sessions        + d.total_sessions,
      total_publishers:      acc.total_publishers      + d.total_publishers,
      total_participants:    acc.total_participants    + d.total_participants,
      total_duration_sec:    acc.total_duration_sec    + d.total_duration_sec,
      total_bandwidth_bytes: acc.total_bandwidth_bytes + d.total_bandwidth_bytes,
      total_errors:          acc.total_errors          + d.total_errors,
    }),
    { total_sessions: 0, total_publishers: 0, total_participants: 0, total_duration_sec: 0, total_bandwidth_bytes: 0, total_errors: 0 }
  );

  return (
    <div style={{ padding: 32 }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 24 }}>
        <div>
          <h2 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>
            Usage
          </h2>
          <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginTop: 4 }}>
            Daily aggregated usage metrics for your media engine.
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

      {/* Summary cards */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))', gap: 12, marginBottom: 28 }}>
        <SummaryCard label="Sessions"     value={totals.total_sessions}                    color="#6366f1" />
        <SummaryCard label="Publishers"   value={totals.total_publishers}                  color="#ec4899" />
        <SummaryCard label="Duration"     value={formatDuration(totals.total_duration_sec)} color="#10b981" />
        <SummaryCard label="Bandwidth"    value={formatBytes(totals.total_bandwidth_bytes)} color="#f59e0b" />
      </div>

      {loading ? (
        <LoadingRow />
      ) : error ? (
        <p style={{ fontSize: 'var(--text-sm)', color: 'var(--error)' }}>{error}</p>
      ) : usage.length === 0 ? (
        <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)' }}>No usage data for this period.</p>
      ) : (
        <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', overflow: 'hidden' }}>
          {/* Table header */}
          <div style={rowStyle(true)}>
            <Cell text="Date"         isHeader />
            <Cell text="Sessions"     isHeader />
            <Cell text="Publishers"   isHeader />
            <Cell text="Participants" isHeader />
            <Cell text="Peak Conc."   isHeader />
            <Cell text="Duration"     isHeader />
            <Cell text="Bandwidth"    isHeader />
            <Cell text="Errors"       isHeader />
          </div>

          {[...usage].reverse().map((day, idx) => (
            <div key={day.date} style={rowStyle(false, idx % 2 === 0)}>
              <Cell text={new Date(day.date).toLocaleDateString('en', { month: 'short', day: 'numeric' })} />
              <Cell text={String(day.total_sessions)} />
              <Cell text={String(day.total_publishers)} />
              <Cell text={String(day.total_participants)} />
              <Cell text={String(day.peak_concurrent_participants)} />
              <Cell text={formatDuration(day.total_duration_sec)} />
              <Cell text={formatBytes(day.total_bandwidth_bytes)} />
              <Cell text={String(day.total_errors)} color={day.total_errors > 0 ? 'var(--error)' : undefined} />
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

function SummaryCard({ label, value, color }: { label: string; value: number | string; color: string }) {
  return (
    <div style={{ padding: 16, borderRadius: 'var(--radius-lg)', border: '1px solid var(--border-default)', backgroundColor: 'var(--bg-secondary)' }}>
      <div style={{ display: 'flex', alignItems: 'center', gap: 6, marginBottom: 8 }}>
        <div style={{ width: 6, height: 6, borderRadius: '50%', backgroundColor: color }} />
        <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.04em' }}>{label}</span>
      </div>
      <p style={{ margin: 0, fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>{value}</p>
    </div>
  );
}

function rowStyle(isHeader: boolean, isEven = false): React.CSSProperties {
  return {
    display: 'grid',
    gridTemplateColumns: '100px repeat(7, 1fr)',
    padding: '8px 16px',
    backgroundColor: isHeader ? 'var(--bg-tertiary)' : isEven ? 'var(--bg-secondary)' : 'var(--bg-primary)',
    borderBottom: '1px solid var(--border-default)',
  };
}

function Cell({ text, isHeader, color }: { text: string; isHeader?: boolean; color?: string }) {
  return (
    <span style={{
      fontSize: isHeader ? '0.65rem' : 'var(--text-xs)',
      fontWeight: isHeader ? 'var(--font-semibold)' : 'var(--font-regular)',
      color: color ?? (isHeader ? 'var(--text-tertiary)' : 'var(--text-secondary)'),
      textTransform: isHeader ? 'uppercase' : 'none',
      letterSpacing: isHeader ? '0.04em' : 'normal',
    }}>
      {text}
    </span>
  );
}

function LoadingRow() {
  return (
    <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="var(--text-tertiary)" strokeWidth="2" style={{ animation: 'spin 0.7s linear infinite' }}>
        <style>{`@keyframes spin{to{transform:rotate(360deg)}}`}</style>
        <path d="M12 2v4M12 18v4M4.93 4.93l2.83 2.83M16.24 16.24l2.83 2.83M2 12h4M18 12h4M4.93 19.07l2.83-2.83M16.24 7.76l2.83-2.83" />
      </svg>
      <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)' }}>Loading usage…</span>
    </div>
  );
}

function formatBytes(b: number): string {
  if (b >= 1_073_741_824) return (b / 1_073_741_824).toFixed(2) + ' GB';
  if (b >= 1_048_576) return (b / 1_048_576).toFixed(2) + ' MB';
  if (b >= 1_024) return (b / 1_024).toFixed(1) + ' KB';
  return b + ' B';
}

function formatDuration(sec: number): string {
  const h = Math.floor(sec / 3600); const m = Math.floor((sec % 3600) / 60);
  return h > 0 ? `${h}h ${m}m` : `${m}m`;
}
