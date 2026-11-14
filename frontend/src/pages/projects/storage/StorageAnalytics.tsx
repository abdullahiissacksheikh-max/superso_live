import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { getStorageUsage, type UsageSummary } from '../../../services/storage.service';

function formatBytes(b: number) {
  if (b < 1024) return `${b} B`;
  if (b < 1048576) return `${(b / 1024).toFixed(1)} KB`;
  if (b < 1073741824) return `${(b / 1048576).toFixed(1)} MB`;
  return `${(b / 1073741824).toFixed(1)} GB`;
}

export default function StorageAnalytics() {
  const { id: projectId } = useParams<{ id: string }>();
  const [summary, setSummary] = useState<UsageSummary | null>(null);
  const [days, setDays] = useState(30);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!projectId) return;
    setLoading(true);
    getStorageUsage(projectId, days)
      .then((r) => setSummary(r.data.data))
      .catch(() => setError('Failed to load analytics'))
      .finally(() => setLoading(false));
  }, [projectId, days]);

  if (loading) return <div style={{ padding: 'clamp(16px, 3vw, 32px)', color: 'var(--text-secondary)' }}>Loading…</div>;
  if (error) return <div style={{ padding: 'clamp(16px, 3vw, 32px)', color: 'var(--status-danger-fg)' }}>{error}</div>;
  if (!summary) return null;

  const totalUploads = summary.daily.reduce((acc, d) => acc + d.uploads_count, 0);
  const totalBytes = summary.daily.reduce((acc, d) => acc + d.bytes_uploaded, 0);
  const avgUploadsPerDay = totalUploads / Math.max(summary.daily.length, 1);
  const avgBytesPerDay = totalBytes / Math.max(summary.daily.length, 1);
  const peakDay = summary.daily.reduce((best, d) => d.uploads_count > best.uploads_count ? d : best, summary.daily[0] ?? { date: '—', uploads_count: 0, bytes_uploaded: 0 });

  const maxUploads = Math.max(...summary.daily.map((d) => d.uploads_count), 1);

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 32px)', maxWidth: 1360 }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 12, marginBottom: 24 }}>
        <div>
          <h2 style={{ margin: 0, fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', letterSpacing: '-0.02em' }}>Analytics</h2>
          <p style={{ margin: '4px 0 0', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>Upload trends and storage analytics</p>
        </div>
        <select
          aria-label="Analytics time window"
          value={days}
          onChange={(e) => setDays(Number(e.target.value))}
          style={{ height: 36, padding: '0 12px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-control)', background: 'var(--bg-input)', color: 'var(--text-primary)', fontSize: 'var(--text-sm)' }}
        >
          {[7, 14, 30, 60, 90].map((d) => <option key={d} value={d}>Last {d} days</option>)}
        </select>
      </div>

      {/* Key metrics */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(190px, 1fr))', gap: 14, marginBottom: 32 }}>
        {[
          { label: 'Total Uploads', value: totalUploads.toLocaleString(), sub: `${days}-day window` },
          { label: 'Data Transferred', value: formatBytes(totalBytes), sub: `${days}-day window` },
          { label: 'Avg / Day', value: avgUploadsPerDay.toFixed(1) + ' files', sub: formatBytes(avgBytesPerDay) + '/day' },
          { label: 'Peak Day', value: peakDay.date, sub: `${peakDay.uploads_count} uploads` },
        ].map((m) => (
          <div key={m.label} className="ss-card" style={{ padding: '18px 20px', borderRadius: 'var(--radius-lg)', border: '1px solid var(--border-subtle)', background: 'var(--bg-surface)' }}>
            <div style={{ fontSize: '0.72rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-muted)', marginBottom: 6, textTransform: 'uppercase', letterSpacing: '0.05em' }}>{m.label}</div>
            <div style={{ fontSize: '1.35rem', fontWeight: 'var(--font-bold)', color: 'var(--text-primary)', letterSpacing: '-0.02em' }}>{m.value}</div>
            <div style={{ fontSize: '0.72rem', color: 'var(--text-secondary)', marginTop: 4 }}>{m.sub}</div>
          </div>
        ))}
      </div>

      {/* Upload trend */}
      {summary.daily.length > 0 && (
        <div style={{ marginBottom: 32, border: '1px solid var(--border-subtle)', borderRadius: 'var(--radius-lg)', padding: '20px 24px', background: 'var(--bg-surface)' }}>
          <h3 style={{ margin: '0 0 20px', fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>Upload Trend</h3>
          <div style={{ display: 'flex', alignItems: 'flex-end', gap: 3, height: 140 }}>
            {[...summary.daily].reverse().map((d, i) => {
              const pct = (d.uploads_count / maxUploads) * 100;
              return (
                <div key={i} style={{ flex: 1, display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 4 }}>
                  <div
                    title={`${d.date}\n${d.uploads_count} uploads\n${formatBytes(d.bytes_uploaded)}`}
                    style={{
                      width: '100%',
                      height: `${pct}%`,
                      minHeight: d.uploads_count > 0 ? 3 : 0,
                      background: 'linear-gradient(to top, var(--accent-primary), var(--accent-hover))',
                      borderRadius: '2px 2px 0 0',
                      cursor: 'default',
                    }}
                  />
                </div>
              );
            })}
          </div>
          <div style={{ display: 'flex', justifyContent: 'space-between', marginTop: 8, fontSize: '0.72rem', color: 'var(--text-muted)' }}>
            <span>{[...summary.daily].reverse()[0]?.date ?? ''}</span>
            <span>{summary.daily[0]?.date ?? ''}</span>
          </div>
        </div>
      )}

      {/* Daily breakdown table */}
      {summary.daily.length > 0 && (
        <div>
          <h3 style={{ margin: '0 0 14px', fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>Daily Breakdown</h3>
          <div style={{ border: '1px solid var(--border-subtle)', borderRadius: 'var(--radius-lg)', background: 'var(--bg-surface)', overflowX: 'auto' }}>
            <table style={{ width: '100%', borderCollapse: 'collapse' }}>
              <thead>
                <tr style={{ background: 'var(--bg-subtle)', borderBottom: '1px solid var(--border-subtle)' }}>
                  {['Date', 'Uploads', 'Bytes Uploaded', 'Deletes', 'Bytes Deleted'].map((h) => (
                    <th key={h} style={{ padding: '10px 16px', textAlign: 'left', fontSize: '0.72rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-muted)', textTransform: 'uppercase', letterSpacing: '0.05em', whiteSpace: 'nowrap' }}>{h}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {[...summary.daily].reverse().map((d, i) => (
                  <tr key={i} style={{ borderBottom: '1px solid var(--border-subtle)' }}>
                    <td style={{ padding: '9px 16px', fontSize: 'var(--text-sm)', color: 'var(--text-primary)', fontFamily: 'monospace' }}>{d.date}</td>
                    <td style={{ padding: '9px 16px', fontSize: 'var(--text-sm)', color: 'var(--text-primary)' }}>{d.uploads_count.toLocaleString()}</td>
                    <td style={{ padding: '9px 16px', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>{formatBytes(d.bytes_uploaded)}</td>
                    <td style={{ padding: '9px 16px', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>{d.deletes_count.toLocaleString()}</td>
                    <td style={{ padding: '9px 16px', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>{formatBytes(d.bytes_deleted)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}
    </div>
  );
}
