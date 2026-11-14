import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { listActivityLogs, type ActivityLog } from '../../../services/storage.service';

const ACTION_STYLES: Record<string, { fg: string; bg: string }> = {
  upload:   { fg: 'var(--accent-primary)',    bg: 'var(--accent-surface)' },
  delete:   { fg: 'var(--status-danger-fg)',  bg: 'var(--status-danger-bg)' },
  download: { fg: 'var(--status-success-fg)', bg: 'var(--status-success-bg)' },
  update:   { fg: 'var(--status-warning-fg)', bg: 'var(--status-warning-bg)' },
  access:   { fg: 'var(--text-secondary)',    bg: 'var(--bg-raised)' },
};

const ACTION_ICON: Record<string, string> = {
  upload: '↑',
  delete: '✕',
  download: '↓',
  update: '✎',
  access: '•',
};

export default function StorageActivity() {
  const { id: projectId } = useParams<{ id: string }>();
  const [logs, setLogs] = useState<ActivityLog[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [offset, setOffset] = useState(0);
  const [error, setError] = useState('');
  const limit = 30;

  useEffect(() => {
    if (!projectId) return;
    setLoading(true);
    listActivityLogs(projectId, { limit, offset })
      .then((r) => { setLogs(r.data.data.logs); setTotal(r.data.data.total); })
      .catch(() => setError('Failed to load activity'))
      .finally(() => setLoading(false));
  }, [projectId, offset]);

  if (loading) return <div style={{ padding: 'clamp(16px, 3vw, 32px)', color: 'var(--text-secondary)' }}>Loading…</div>;

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 32px)', maxWidth: 1360 }}>
      <div style={{ marginBottom: 24 }}>
        <h2 style={{ margin: 0, fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', letterSpacing: '-0.02em' }}>Activity</h2>
        <p style={{ margin: '4px 0 0', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>
          Real-time audit stream — {total.toLocaleString()} event{total !== 1 ? 's' : ''}
        </p>
      </div>

      {error && <div style={{ marginBottom: 16, color: 'var(--status-danger-fg)', fontSize: 'var(--text-sm)' }}>{error}</div>}

      {logs.length === 0 ? (
        <div style={{ textAlign: 'center', padding: '56px 24px', color: 'var(--text-secondary)', border: '1px dashed var(--border-default)', borderRadius: 'var(--radius-lg)', background: 'var(--bg-surface)' }}>
          No activity recorded yet.
        </div>
      ) : (
        <div style={{ border: '1px solid var(--border-subtle)', borderRadius: 'var(--radius-lg)', background: 'var(--bg-surface)', padding: '4px 20px' }}>
          {logs.map((log, i) => {
            const st = ACTION_STYLES[log.action] ?? { fg: 'var(--text-secondary)', bg: 'var(--bg-raised)' };
            return (
              <div
                key={log.id}
                style={{
                  display: 'flex', alignItems: 'flex-start', gap: 16, padding: '14px 0',
                  borderBottom: i < logs.length - 1 ? '1px solid var(--border-subtle)' : 'none',
                }}
              >
                {/* Action badge */}
                <div style={{
                  width: 28, height: 28, borderRadius: '50%', flexShrink: 0,
                  display: 'flex', alignItems: 'center', justifyContent: 'center',
                  background: st.bg,
                  color: st.fg,
                  fontSize: '0.75rem', fontWeight: 700,
                }}>
                  {ACTION_ICON[log.action] ?? '•'}
                </div>

                {/* Content */}
                <div style={{ flex: 1, minWidth: 0 }}>
                  <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
                    <span style={{
                      fontSize: '0.7rem', padding: '2px 7px', borderRadius: 4,
                      background: st.bg,
                      color: st.fg,
                      fontWeight: 600, textTransform: 'uppercase', letterSpacing: '0.04em',
                    }}>
                      {log.action}
                    </span>
                    <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-primary)', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap', maxWidth: 300 }}>
                      {log.resource_type}/{log.resource_id ? log.resource_id.slice(0, 12) + '…' : '—'}
                    </span>
                  </div>
                  <div style={{ display: 'flex', gap: 16, marginTop: 4, fontSize: '0.72rem', color: 'var(--text-muted)', flexWrap: 'wrap' }}>
                    <span>by {log.actor_id ? log.actor_id.slice(0, 8) + '…' : 'system'}</span>
                    {log.ip_address && <span>from {log.ip_address}</span>}
                    <span className="ss-mono">{new Date(log.created_at).toISOString().replace('T', ' ').slice(0, 19)}</span>
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      )}

      {/* Pagination */}
      {total > limit && (
        <div style={{ display: 'flex', gap: 12, justifyContent: 'center', marginTop: 24 }}>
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
    </div>
  );
}
