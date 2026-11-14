import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { listActivityLogs, type ActivityLog } from '../../../services/storage.service';

const ACTIONS = ['', 'upload', 'delete', 'download', 'update', 'access'];

export default function StorageLogs() {
  const { id: projectId } = useParams<{ id: string }>();
  const [logs, setLogs] = useState<ActivityLog[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [actionFilter, setActionFilter] = useState('');
  const [offset, setOffset] = useState(0);
  const [error, setError] = useState('');
  const limit = 50;

  useEffect(() => {
    if (!projectId) return;
    setLoading(true);
    listActivityLogs(projectId, { limit, offset, action: actionFilter || undefined })
      .then((r) => { setLogs(r.data.data.logs); setTotal(r.data.data.total); })
      .catch(() => setError('Failed to load logs'))
      .finally(() => setLoading(false));
  }, [projectId, offset, actionFilter]);

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 32px)', maxWidth: 1360 }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 12, marginBottom: 24 }}>
        <div>
          <h2 style={{ margin: 0, fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', letterSpacing: '-0.02em' }}>Logs</h2>
          <p style={{ margin: '4px 0 0', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>
            {total.toLocaleString()} log entr{total !== 1 ? 'ies' : 'y'}
          </p>
        </div>
        <select
          aria-label="Filter storage logs by action"
          value={actionFilter}
          onChange={(e) => { setActionFilter(e.target.value); setOffset(0); }}
          style={{ height: 36, padding: '0 12px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-control)', background: 'var(--bg-input)', color: 'var(--text-primary)', fontSize: 'var(--text-sm)' }}
        >
          {ACTIONS.map((a) => <option key={a} value={a}>{a || 'All actions'}</option>)}
        </select>
      </div>

      {error && <div style={{ marginBottom: 16, color: 'var(--status-danger-fg)', fontSize: 'var(--text-sm)' }}>{error}</div>}

      {loading ? (
        <div style={{ padding: 32, color: 'var(--text-secondary)' }}>Loading…</div>
      ) : logs.length === 0 ? (
        <div style={{ textAlign: 'center', padding: '56px 24px', color: 'var(--text-secondary)', border: '1px dashed var(--border-default)', borderRadius: 'var(--radius-lg)', background: 'var(--bg-surface)' }}>
          No log entries found.
        </div>
      ) : (
        <>
          <div style={{ border: '1px solid var(--border-subtle)', borderRadius: 'var(--radius-lg)', background: 'var(--bg-surface)', overflowX: 'auto' }}>
            <table style={{ width: '100%', borderCollapse: 'collapse' }}>
              <thead>
                <tr style={{ borderBottom: '1px solid var(--border-subtle)', background: 'var(--bg-subtle)' }}>
                  {['Timestamp', 'Action', 'Resource', 'Resource ID', 'Actor', 'IP'].map((h) => (
                    <th key={h} style={{ padding: '10px 14px', textAlign: 'left', fontSize: '0.72rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-muted)', textTransform: 'uppercase', letterSpacing: '0.05em', whiteSpace: 'nowrap' }}>{h}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {logs.map((log) => (
                  <tr key={log.id} style={{ borderBottom: '1px solid var(--border-subtle)' }}>
                    <td style={{ padding: '9px 14px', fontSize: '0.72rem', color: 'var(--text-tertiary)', fontFamily: 'monospace', whiteSpace: 'nowrap' }}>
                      {new Date(log.created_at).toISOString().replace('T', ' ').slice(0, 19)}
                    </td>
                    <td style={{ padding: '9px 14px' }}>
                      <span style={{
                        fontSize: '0.7rem', padding: '2px 7px', borderRadius: 4,
                        background: 'var(--bg-tertiary)', color: 'var(--text-secondary)',
                        fontFamily: 'monospace',
                      }}>
                        {log.action}
                      </span>
                    </td>
                    <td style={{ padding: '9px 14px', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>{log.resource_type}</td>
                    <td style={{ padding: '9px 14px', fontSize: '0.7rem', color: 'var(--text-tertiary)', fontFamily: 'monospace' }}>
                      {log.resource_id ? log.resource_id.slice(0, 12) + '…' : '—'}
                    </td>
                    <td style={{ padding: '9px 14px', fontSize: '0.7rem', color: 'var(--text-tertiary)', fontFamily: 'monospace' }}>
                      {log.actor_id ? log.actor_id.slice(0, 12) + '…' : 'system'}
                    </td>
                    <td style={{ padding: '9px 14px', fontSize: '0.7rem', color: 'var(--text-tertiary)', fontFamily: 'monospace' }}>
                      {log.ip_address || '—'}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {/* Pagination */}
          {total > limit && (
            <div style={{ display: 'flex', gap: 12, justifyContent: 'center', marginTop: 20 }}>
              <button
                disabled={offset === 0}
                onClick={() => setOffset((o) => Math.max(0, o - limit))}
                style={{ padding: '7px 16px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'transparent', color: 'var(--text-secondary)', cursor: 'pointer', opacity: offset === 0 ? 0.4 : 1 }}
              >← Prev</button>
              <span style={{ padding: '7px 0', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>
                {offset + 1}–{Math.min(offset + limit, total)} of {total}
              </span>
              <button
                disabled={offset + limit >= total}
                onClick={() => setOffset((o) => o + limit)}
                style={{ padding: '7px 16px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'transparent', color: 'var(--text-secondary)', cursor: 'pointer', opacity: offset + limit >= total ? 0.4 : 1 }}
              >Next →</button>
            </div>
          )}
        </>
      )}
    </div>
  );
}
