import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { listUploads, type StorageUpload } from '../../../services/storage.service';

const STATUS_COLORS: Record<string, string> = {
  pending: 'var(--text-tertiary)',
  in_progress: 'var(--accent)',
  complete: 'var(--success)',
  failed: 'var(--error)',
  expired: 'var(--text-tertiary)',
};

export default function StorageUploads() {
  const { id: projectId } = useParams<{ id: string }>();
  const [uploads, setUploads] = useState<StorageUpload[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [statusFilter, setStatusFilter] = useState('');
  const [error, setError] = useState('');

  useEffect(() => {
    if (!projectId) return;
    setLoading(true);
    listUploads(projectId, { status: statusFilter || undefined, limit: 50 })
      .then((r) => { setUploads(r.data.data.uploads); setTotal(r.data.data.total); })
      .catch(() => setError('Failed to load uploads'))
      .finally(() => setLoading(false));
  }, [projectId, statusFilter]);

  if (loading) return <div style={{ padding: 32, color: 'var(--text-secondary)' }}>Loading…</div>;

  return (
    <div style={{ padding: 32 }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 24 }}>
        <div>
          <h2 style={{ margin: 0, fontSize: '1.2rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
            Upload Sessions
          </h2>
          <p style={{ margin: '4px 0 0', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>
            {total} session{total !== 1 ? 's' : ''}
          </p>
        </div>
        <select
          value={statusFilter}
          onChange={(e) => setStatusFilter(e.target.value)}
          style={{
            padding: '7px 12px', borderRadius: 'var(--radius-md)',
            border: '1px solid var(--border-default)', background: 'var(--bg-secondary)',
            color: 'var(--text-primary)', fontSize: 'var(--text-sm)',
          }}
        >
          <option value="">All statuses</option>
          {['pending', 'in_progress', 'complete', 'failed', 'expired'].map((s) => (
            <option key={s} value={s}>{s}</option>
          ))}
        </select>
      </div>

      {error && <div style={{ marginBottom: 16, color: 'var(--error)', fontSize: 'var(--text-sm)' }}>{error}</div>}

      {uploads.length === 0 ? (
        <div style={{ textAlign: 'center', padding: '60px 0', color: 'var(--text-secondary)' }}>No upload sessions found.</div>
      ) : (
        <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', overflow: 'hidden' }}>
          <table style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead>
              <tr style={{ borderBottom: '1px solid var(--border-default)', background: 'var(--bg-secondary)' }}>
                {['File', 'Type', 'Progress', 'Status', 'Expires', 'Created'].map((h) => (
                  <th key={h} style={{ padding: '10px 16px', textAlign: 'left', fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-secondary)' }}>{h}</th>
                ))}
              </tr>
            </thead>
            <tbody>
              {uploads.map((u) => (
                <tr key={u.id} style={{ borderBottom: '1px solid var(--border-subtle)' }}>
                  <td style={{ padding: '10px 16px', fontSize: 'var(--text-sm)', color: 'var(--text-primary)' }}>{u.file_name}</td>
                  <td style={{ padding: '10px 16px', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>{u.mime_type}</td>
                  <td style={{ padding: '10px 16px' }}>
                    <div style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginBottom: 4 }}>
                      {u.uploaded_chunks}/{u.total_chunks} chunks ({u.progress.toFixed(0)}%)
                    </div>
                    <div style={{ height: 4, background: 'var(--bg-tertiary)', borderRadius: 2, width: 120, overflow: 'hidden' }}>
                      <div style={{
                        height: '100%', borderRadius: 2,
                        background: u.status === 'complete' ? 'var(--success)' : u.status === 'failed' ? 'var(--error)' : 'var(--accent)',
                        width: `${u.progress}%`,
                      }} />
                    </div>
                  </td>
                  <td style={{ padding: '10px 16px' }}>
                    <span style={{ fontSize: 'var(--text-sm)', color: STATUS_COLORS[u.status] ?? 'var(--text-secondary)' }}>
                      {u.status}
                    </span>
                  </td>
                  <td style={{ padding: '10px 16px', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
                    {new Date(u.expires_at).toLocaleDateString()}
                  </td>
                  <td style={{ padding: '10px 16px', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
                    {new Date(u.created_at).toLocaleDateString()}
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
