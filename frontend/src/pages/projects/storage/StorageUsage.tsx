import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { getStorageUsage, type UsageSummary } from '../../../services/storage.service';

function formatBytes(b: number) {
  if (b < 1024) return `${b} B`;
  if (b < 1048576) return `${(b / 1024).toFixed(1)} KB`;
  if (b < 1073741824) return `${(b / 1048576).toFixed(1)} MB`;
  return `${(b / 1073741824).toFixed(1)} GB`;
}

export default function StorageUsage() {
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
      .catch(() => setError('Failed to load usage'))
      .finally(() => setLoading(false));
  }, [projectId, days]);

  if (loading) return <div style={{ padding: 32, color: 'var(--text-secondary)' }}>Loading…</div>;
  if (error) return <div style={{ padding: 32, color: 'var(--error)' }}>{error}</div>;
  if (!summary) return null;

  const maxUploads = Math.max(...(summary.daily.map((d) => d.uploads_count)), 1);
  const maxBytes = Math.max(...(summary.daily.map((d) => d.bytes_uploaded)), 1);

  return (
    <div style={{ padding: 32 }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 24 }}>
        <div>
          <h2 style={{ margin: 0, fontSize: '1.2rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>Usage</h2>
          <p style={{ margin: '4px 0 0', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>Storage consumption over time</p>
        </div>
        <select
          value={days}
          onChange={(e) => setDays(Number(e.target.value))}
          style={{ padding: '7px 12px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'var(--bg-secondary)', color: 'var(--text-primary)', fontSize: 'var(--text-sm)' }}
        >
          {[7, 14, 30, 60, 90].map((d) => <option key={d} value={d}>Last {d} days</option>)}
        </select>
      </div>

      {/* Summary stats */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(180px, 1fr))', gap: 16, marginBottom: 32 }}>
        {[
          { label: 'Total Files', value: summary.total_files.toLocaleString() },
          { label: 'Used Storage', value: summary.total_bytes_human },
          summary.has_unlimited_bucket
            ? { label: 'Capacity', value: 'Unlimited' }
            : { label: 'Quota Used', value: `${summary.quota_used_percent.toFixed(1)}%` },
          { label: 'Uploads Today', value: summary.uploads_today.toLocaleString() },
          { label: 'Uploaded Today', value: formatBytes(summary.bytes_uploaded_today) },
          { label: 'Bandwidth', value: formatBytes(summary.total_bandwidth) },
        ].map((s) => (
          <div key={s.label} style={{ padding: '16px 20px', borderRadius: 'var(--radius-lg)', border: '1px solid var(--border-default)', background: 'var(--bg-secondary)' }}>
            <div style={{ fontSize: '1.4rem', fontWeight: 'var(--font-bold)', color: 'var(--text-primary)' }}>{s.value}</div>
            <div style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginTop: 4 }}>{s.label}</div>
          </div>
        ))}
      </div>

      {/* Uploads chart */}
      {summary.daily.length > 0 && (
        <div style={{ marginBottom: 32 }}>
          <h3 style={{ margin: '0 0 16px', fontSize: '0.9rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
            Daily Uploads
          </h3>
          <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', padding: '24px 16px', background: 'var(--bg-secondary)' }}>
            <div style={{ display: 'flex', alignItems: 'flex-end', gap: 4, height: 120 }}>
              {[...summary.daily].reverse().map((d, i) => (
                <div key={i} style={{ flex: 1, display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 4 }}>
                  <div
                    title={`${d.date}: ${d.uploads_count} uploads, ${formatBytes(d.bytes_uploaded)}`}
                    style={{
                      width: '100%', background: 'var(--accent)', borderRadius: '2px 2px 0 0',
                      height: `${(d.uploads_count / maxUploads) * 100}%`,
                      minHeight: d.uploads_count > 0 ? 4 : 0,
                      opacity: 0.85,
                      transition: 'opacity 0.2s',
                      cursor: 'default',
                    }}
                  />
                </div>
              ))}
            </div>
            <div style={{ display: 'flex', justifyContent: 'space-between', marginTop: 8, fontSize: '0.7rem', color: 'var(--text-tertiary)' }}>
              <span>{summary.daily.length > 0 ? [...summary.daily].reverse()[0]?.date : ''}</span>
              <span>{summary.daily.length > 0 ? summary.daily[0]?.date : ''}</span>
            </div>
          </div>
        </div>
      )}

      {/* Bytes uploaded chart */}
      {summary.daily.length > 0 && (
        <div>
          <h3 style={{ margin: '0 0 16px', fontSize: '0.9rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
            Daily Bytes Uploaded
          </h3>
          <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', padding: '24px 16px', background: 'var(--bg-secondary)' }}>
            <div style={{ display: 'flex', alignItems: 'flex-end', gap: 4, height: 120 }}>
              {[...summary.daily].reverse().map((d, i) => (
                <div key={i} style={{ flex: 1, display: 'flex', flexDirection: 'column', alignItems: 'center' }}>
                  <div
                    title={`${d.date}: ${formatBytes(d.bytes_uploaded)}`}
                    style={{
                      width: '100%', background: 'rgba(139,92,246,0.7)', borderRadius: '2px 2px 0 0',
                      height: `${(d.bytes_uploaded / maxBytes) * 100}%`,
                      minHeight: d.bytes_uploaded > 0 ? 4 : 0,
                      cursor: 'default',
                    }}
                  />
                </div>
              ))}
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
