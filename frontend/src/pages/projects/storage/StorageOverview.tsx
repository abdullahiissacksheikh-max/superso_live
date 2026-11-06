import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { getStorageOverview, type StorageOverview } from '../../../services/storage.service';

export default function StorageOverview() {
  const { id: projectId } = useParams<{ id: string }>();
  const [overview, setOverview] = useState<StorageOverview | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!projectId) return;
    setLoading(true);
    getStorageOverview(projectId)
      .then((r) => setOverview(r.data.data))
      .catch(() => setError('Failed to load storage overview'))
      .finally(() => setLoading(false));
  }, [projectId]);

  if (loading) return <div style={{ padding: 32, color: 'var(--text-secondary)' }}>Loading…</div>;
  if (error) return <div style={{ padding: 32, color: 'var(--error)' }}>{error}</div>;
  if (!overview) return null;

  const stats = [
    { label: 'Total Files',    value: overview.total_files.toLocaleString() },
    { label: 'Total Storage',  value: overview.total_bytes_human },
    { label: 'Total Buckets',  value: overview.total_buckets.toLocaleString() },
    { label: 'Active Buckets', value: overview.active_buckets.toLocaleString() },
  ];

  return (
    <div style={{ padding: 32 }}>
      <div style={{ marginBottom: 28 }}>
        <h2 style={{ margin: 0, fontSize: '1.2rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
          Storage Overview
        </h2>
        <p style={{ margin: '4px 0 0', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>
          Enterprise file storage powered by {overview.provider_status.find(p => p.is_default)?.provider ?? 'your provider'}
        </p>
      </div>

      {/* Stats grid */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(200px, 1fr))', gap: 16, marginBottom: 32 }}>
        {stats.map((s) => (
          <div key={s.label} style={{
            padding: '20px 24px',
            borderRadius: 'var(--radius-lg)',
            border: '1px solid var(--border-default)',
            background: 'var(--bg-secondary)',
          }}>
            <div style={{ fontSize: '1.6rem', fontWeight: 'var(--font-bold)', color: 'var(--text-primary)' }}>{s.value}</div>
            <div style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginTop: 4 }}>{s.label}</div>
          </div>
        ))}
      </div>

      {/* Provider status */}
      <div style={{ marginBottom: 32 }}>
        <h3 style={{ margin: '0 0 16px', fontSize: '0.9rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
          Provider Status
        </h3>
        <div style={{ display: 'flex', gap: 12, flexWrap: 'wrap' }}>
          {overview.provider_status.map((p) => (
            <div key={p.provider} style={{
              display: 'flex', alignItems: 'center', gap: 8,
              padding: '8px 16px',
              borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-default)',
              background: 'var(--bg-secondary)',
            }}>
              <span style={{
                width: 8, height: 8, borderRadius: '50%',
                background: p.is_healthy ? 'var(--success)' : 'var(--error)',
                flexShrink: 0,
              }} />
              <span style={{ fontWeight: 'var(--font-medium)', color: 'var(--text-primary)', fontSize: 'var(--text-sm)' }}>
                {p.provider}
              </span>
              {p.is_default && (
                <span style={{ fontSize: '0.65rem', color: 'var(--text-tertiary)', background: 'var(--bg-tertiary)', padding: '2px 6px', borderRadius: 4 }}>
                  default
                </span>
              )}
              {!p.is_enabled && (
                <span style={{ fontSize: '0.65rem', color: 'var(--text-tertiary)' }}>disabled</span>
              )}
            </div>
          ))}
        </div>
      </div>

      {/* Recent files */}
      {overview.recent_files.length > 0 && (
        <div>
          <h3 style={{ margin: '0 0 16px', fontSize: '0.9rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
            Recent Uploads
          </h3>
          <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', overflow: 'hidden' }}>
            <table style={{ width: '100%', borderCollapse: 'collapse' }}>
              <thead>
                <tr style={{ borderBottom: '1px solid var(--border-default)', background: 'var(--bg-secondary)' }}>
                  {['Name', 'Type', 'Size', 'Bucket', 'Uploaded'].map((h) => (
                    <th key={h} style={{ padding: '10px 16px', textAlign: 'left', fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-secondary)' }}>{h}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {overview.recent_files.map((f) => (
                  <tr key={f.id} style={{ borderBottom: '1px solid var(--border-subtle)' }}>
                    <td style={{ padding: '10px 16px', fontSize: 'var(--text-sm)', color: 'var(--text-primary)' }}>{f.name}</td>
                    <td style={{ padding: '10px 16px', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>{f.mime_type}</td>
                    <td style={{ padding: '10px 16px', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>{f.size_human}</td>
                    <td style={{ padding: '10px 16px', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>{f.bucket_id.slice(0, 8)}…</td>
                    <td style={{ padding: '10px 16px', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
                      {new Date(f.created_at).toLocaleDateString()}
                    </td>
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
