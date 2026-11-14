import { useState, useEffect } from 'react';
import { useParams } from 'react-router-dom';
import { realtimeService, type RealtimeUsageDay } from '../../../services/realtime.service';

const DAYS_OPTIONS = [7, 14, 30, 60, 90];

export default function RealtimeUsagePage() {
  const { id } = useParams<{ id: string }>();
  const [days, setDays] = useState(30);
  const [usage, setUsage] = useState<RealtimeUsageDay[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!id) return;
    setLoading(true);
    realtimeService.getUsage(id, days)
      .then((res) => setUsage(res.usage ?? []))
      .catch((e) => setError(e instanceof Error ? e.message : 'Failed to load usage'))
      .finally(() => setLoading(false));
  }, [id, days]);

  const totals = usage.reduce(
    (acc, d) => ({
      connections: acc.connections + d.total_connections,
      messages: acc.messages + d.total_messages,
      broadcasts: acc.broadcasts + d.total_broadcasts,
      bandwidth: acc.bandwidth + d.total_bandwidth_bytes,
      errors: acc.errors + d.total_errors,
    }),
    { connections: 0, messages: 0, broadcasts: 0, bandwidth: 0, errors: 0 }
  );
  const peakConns = usage.reduce((max, d) => Math.max(max, d.peak_connections), 0);

  return (
    <div style={{ padding: 32 }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 24 }}>
        <div>
          <h2 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>
            Usage
          </h2>
          <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginTop: 4 }}>
            Realtime usage metrics over the past {days} days.
          </p>
        </div>
        {/* Day selector */}
        <div style={{ display: 'flex', gap: 4 }}>
          {DAYS_OPTIONS.map((d) => (
            <button
              key={d}
              onClick={() => setDays(d)}
              style={{
                height: 30, padding: '0 12px', borderRadius: 'var(--radius-md)',
                border: `1px solid ${days === d ? 'var(--accent)' : 'var(--border-default)'}`,
                backgroundColor: days === d ? 'var(--accent)' : 'transparent',
                color: days === d ? 'var(--text-on-accent)' : 'var(--text-secondary)',
                fontSize: 'var(--text-xs)', cursor: 'pointer',
                fontWeight: days === d ? 'var(--font-semibold)' : 'var(--font-regular)',
              }}
            >
              {d}d
            </button>
          ))}
        </div>
      </div>

      {error && <p style={{ color: 'var(--error)', fontSize: 'var(--text-sm)', marginBottom: 16 }}>{error}</p>}

      {/* Summary cards */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))', gap: 14, marginBottom: 28 }}>
        <SummaryCard label="Total Connections" value={fmt(totals.connections)} />
        <SummaryCard label="Peak Connections" value={String(peakConns)} />
        <SummaryCard label="Total Messages" value={fmt(totals.messages)} />
        <SummaryCard label="Total Broadcasts" value={fmt(totals.broadcasts)} />
        <SummaryCard label="Total Bandwidth" value={formatBytes(totals.bandwidth)} />
        <SummaryCard label="Total Errors" value={fmt(totals.errors)} color={totals.errors > 0 ? 'var(--error)' : undefined} />
      </div>

      {/* Daily table */}
      {loading ? (
        <Skeleton />
      ) : usage.length === 0 ? (
        <EmptyState />
      ) : (
        <div style={{ borderRadius: 'var(--radius-lg)', border: '1px solid var(--border-default)', overflow: 'hidden' }}>
          <table style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead>
              <tr style={{ borderBottom: '1px solid var(--border-default)', backgroundColor: 'var(--bg-secondary)' }}>
                {['Date', 'Connections', 'Peak', 'Messages', 'Broadcasts', 'Bandwidth', 'Errors'].map((h) => (
                  <th key={h} style={{ padding: '10px 14px', textAlign: 'left', fontSize: 'var(--text-xs)', fontWeight: 'var(--font-semibold)', color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.04em', whiteSpace: 'nowrap' }}>
                    {h}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {usage.map((day, i) => (
                <tr key={day.id} style={{ borderBottom: i < usage.length - 1 ? '1px solid var(--border-default)' : 'none', backgroundColor: 'var(--bg-primary)' }}>
                  <td style={{ padding: '11px 14px', fontSize: 'var(--text-sm)', color: 'var(--text-primary)', whiteSpace: 'nowrap' }}>
                    {new Date(day.date).toLocaleDateString(undefined, { month: 'short', day: 'numeric' })}
                  </td>
                  <td style={tdStyle}>{fmt(day.total_connections)}</td>
                  <td style={tdStyle}>{day.peak_connections}</td>
                  <td style={tdStyle}>{fmt(day.total_messages)}</td>
                  <td style={tdStyle}>{fmt(day.total_broadcasts)}</td>
                  <td style={tdStyle}>{formatBytes(day.total_bandwidth_bytes)}</td>
                  <td style={{ ...tdStyle, color: day.total_errors > 0 ? 'var(--error)' : 'var(--text-secondary)' }}>
                    {fmt(day.total_errors)}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}

function SummaryCard({ label, value, color }: { label: string; value: string; color?: string }) {
  return (
    <div style={{
      padding: '16px 20px', borderRadius: 'var(--radius-lg)',
      border: '1px solid var(--border-default)', backgroundColor: 'var(--bg-secondary)',
    }}>
      <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', margin: '0 0 4px', textTransform: 'uppercase', letterSpacing: '0.04em' }}>
        {label}
      </p>
      <p style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: color ?? 'var(--text-primary)', margin: 0 }}>
        {value}
      </p>
    </div>
  );
}

function EmptyState() {
  return (
    <div style={{ padding: 40, textAlign: 'center', borderRadius: 'var(--radius-lg)', border: '1px dashed var(--border-default)', backgroundColor: 'var(--bg-secondary)' }}>
      <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)', margin: 0 }}>No usage data for this period.</p>
    </div>
  );
}

function Skeleton() {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
      {[1, 2, 3, 4, 5].map((i) => (
        <div key={i} style={{ height: 40, borderRadius: 'var(--radius-md)', backgroundColor: 'var(--bg-tertiary)', animation: 'pulse 1.5s ease-in-out infinite' }} />
      ))}
      <style>{`@keyframes pulse{0%,100%{opacity:1}50%{opacity:0.5}}`}</style>
    </div>
  );
}

const tdStyle: React.CSSProperties = {
  padding: '11px 14px', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', whiteSpace: 'nowrap',
};

function fmt(n: number): string {
  if (n >= 1_000_000) return (n / 1_000_000).toFixed(1) + 'M';
  if (n >= 1_000) return (n / 1_000).toFixed(1) + 'K';
  return String(n);
}

function formatBytes(bytes: number): string {
  if (bytes >= 1_073_741_824) return (bytes / 1_073_741_824).toFixed(2) + ' GB';
  if (bytes >= 1_048_576) return (bytes / 1_048_576).toFixed(2) + ' MB';
  if (bytes >= 1_024) return (bytes / 1_024).toFixed(1) + ' KB';
  return bytes + ' B';
}
