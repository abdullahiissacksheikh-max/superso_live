import { useState, useEffect, useCallback } from 'react';
import { useParams } from 'react-router-dom';
import { realtimeService, type RealtimeAuditEntry } from '../../../services/realtime.service';

const RESULT_STYLE: Record<string, { color: string; bg: string }> = {
  success: { color: '#16a34a', bg: 'rgba(22,163,74,0.1)' },
  failure: { color: '#dc2626', bg: 'rgba(220,38,38,0.1)' },
  denied:  { color: '#d97706', bg: 'rgba(217,119,6,0.1)' },
};

const EVENT_ICONS: Record<string, string> = {
  connect:       '→',
  disconnect:    '←',
  subscribe:     '+',
  unsubscribe:   '−',
  broadcast:     '⊕',
  publish:       '↑',
  auth_failed:   '✕',
  rate_limited:  '⚠',
};

const PAGE_SIZE = 50;

export default function RealtimeAuditPage() {
  const { id } = useParams<{ id: string }>();
  const [entries, setEntries] = useState<RealtimeAuditEntry[]>([]);
  const [total, setTotal] = useState(0);
  const [offset, setOffset] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback((off: number) => {
    if (!id) return;
    setLoading(true);
    realtimeService.getAudit(id, PAGE_SIZE, off)
      .then((res) => {
        setEntries(res.entries ?? []);
        setTotal(res.total);
      })
      .catch((e) => setError(e instanceof Error ? e.message : 'Failed to load audit logs'))
      .finally(() => setLoading(false));
  }, [id]);

  useEffect(() => { load(offset); }, [load, offset]);

  const totalPages = Math.ceil(total / PAGE_SIZE);
  const currentPage = Math.floor(offset / PAGE_SIZE) + 1;

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 32px)', maxWidth: 1360 }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', flexWrap: 'wrap', gap: 12, marginBottom: 24 }}>
        <div>
          <h2 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0, letterSpacing: '-0.02em' }}>
            Audit Logs
          </h2>
          <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginTop: 4, marginBottom: 0 }}>
            {total.toLocaleString()} realtime event{total !== 1 ? 's' : ''} recorded.
          </p>
        </div>
        <button type="button" onClick={() => load(offset)} disabled={loading} style={refreshBtnStyle}>
          {loading ? 'Refreshing…' : 'Refresh'}
        </button>
      </div>

      {error && <p style={{ color: 'var(--status-danger-fg)', fontSize: 'var(--text-sm)', marginBottom: 16 }}>{error}</p>}

      {loading && entries.length === 0 ? (
        <Skeleton />
      ) : entries.length === 0 ? (
        <EmptyState />
      ) : (
        <>
          <div style={{ borderRadius: 'var(--radius-lg)', border: '1px solid var(--border-subtle)', background: 'var(--bg-surface)', overflowX: 'auto', marginBottom: 16 }}>
            <table style={{ width: '100%', borderCollapse: 'collapse' }}>
              <thead>
                <tr style={{ borderBottom: '1px solid var(--border-subtle)', backgroundColor: 'var(--bg-subtle)' }}>
                  {['Event', 'Actor', 'Channel', 'Result', 'Time'].map((h) => (
                    <th key={h} style={{ padding: '10px 14px', textAlign: 'left', fontSize: '0.72rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-muted)', textTransform: 'uppercase', letterSpacing: '0.05em', whiteSpace: 'nowrap' }}>
                      {h}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {entries.map((entry, i) => {
                  const rs = RESULT_STYLE[entry.result] ?? RESULT_STYLE.failure;
                  const icon = EVENT_ICONS[entry.event_type] ?? '•';
                  return (
                    <tr key={entry.id} style={{ borderBottom: i < entries.length - 1 ? '1px solid var(--border-default)' : 'none', backgroundColor: 'var(--bg-primary)' }}>
                      <td style={{ padding: '10px 14px', whiteSpace: 'nowrap' }}>
                        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                          <span style={{ fontSize: 'var(--text-xs)', width: 16, textAlign: 'center', color: 'var(--text-tertiary)' }}>{icon}</span>
                          <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-primary)', fontWeight: 'var(--font-medium)' }}>
                            {entry.event_type}
                          </span>
                        </div>
                      </td>
                      <td style={{ padding: '10px 14px', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', whiteSpace: 'nowrap' }}>
                        {entry.actor_id ? (
                          <span title={entry.actor_id}>{entry.actor_id.slice(0, 16)}…</span>
                        ) : (
                          <span style={{ color: 'var(--text-tertiary)' }}>—</span>
                        )}
                        {' '}
                        <span style={{ color: 'var(--text-tertiary)' }}>({entry.actor_type})</span>
                      </td>
                      <td style={{ padding: '10px 14px', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', fontFamily: 'monospace', maxWidth: 200, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                        {entry.channel ?? <span style={{ color: 'var(--text-tertiary)' }}>—</span>}
                      </td>
                      <td style={{ padding: '10px 14px', whiteSpace: 'nowrap' }}>
                        <span style={{
                          fontSize: '0.65rem', fontWeight: 'var(--font-semibold)', textTransform: 'uppercase',
                          padding: '2px 7px', borderRadius: 'var(--radius-full)',
                          color: rs.color, backgroundColor: rs.bg,
                        }}>
                          {entry.result}
                        </span>
                      </td>
                      <td style={{ padding: '10px 14px', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', whiteSpace: 'nowrap' }}>
                        {new Date(entry.created_at).toLocaleString()}
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>

          {/* Pagination */}
          {totalPages > 1 && (
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
              <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
                Page {currentPage} of {totalPages}
              </span>
              <div style={{ display: 'flex', gap: 8 }}>
                <button
                  onClick={() => setOffset(Math.max(0, offset - PAGE_SIZE))}
                  disabled={offset === 0 || loading}
                  style={paginationBtn}
                >
                  ← Prev
                </button>
                <button
                  onClick={() => setOffset(offset + PAGE_SIZE)}
                  disabled={offset + PAGE_SIZE >= total || loading}
                  style={paginationBtn}
                >
                  Next →
                </button>
              </div>
            </div>
          )}
        </>
      )}
    </div>
  );
}

function EmptyState() {
  return (
    <div style={{ padding: 40, textAlign: 'center', borderRadius: 'var(--radius-lg)', border: '1px dashed var(--border-default)', backgroundColor: 'var(--bg-secondary)' }}>
      <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)', margin: 0 }}>No audit events recorded yet.</p>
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

const refreshBtnStyle: React.CSSProperties = {
  height: 32, padding: '0 14px', borderRadius: 'var(--radius-md)',
  border: '1px solid var(--border-default)', backgroundColor: 'transparent',
  color: 'var(--text-secondary)', fontSize: 'var(--text-xs)', cursor: 'pointer',
};

const paginationBtn: React.CSSProperties = {
  height: 30, padding: '0 14px', borderRadius: 'var(--radius-md)',
  border: '1px solid var(--border-default)', backgroundColor: 'transparent',
  color: 'var(--text-secondary)', fontSize: 'var(--text-xs)', cursor: 'pointer',
};
