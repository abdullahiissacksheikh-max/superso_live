import { useState, useEffect, useCallback } from 'react';
import { useParams } from 'react-router-dom';
import { realtimeService, type RealtimePresence } from '../../../services/realtime.service';

const STATUS_STYLE: Record<string, { color: string; dot: string }> = {
  online:    { color: '#16a34a', dot: '#16a34a' },
  away:      { color: '#d97706', dot: '#d97706' },
  busy:      { color: '#dc2626', dot: '#dc2626' },
  invisible: { color: 'var(--text-tertiary)', dot: 'var(--border-default)' },
  offline:   { color: 'var(--text-tertiary)', dot: 'var(--border-default)' },
};

export default function RealtimePresencePage() {
  const { id } = useParams<{ id: string }>();
  const [channel, setChannel] = useState('presence/default');
  const [inputChannel, setInputChannel] = useState('presence/default');
  const [presence, setPresence] = useState<RealtimePresence[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback((ch: string) => {
    if (!id) return;
    setLoading(true);
    setError(null);
    realtimeService.getPresence(id, ch)
      .then((res) => { setPresence(res.presence ?? []); setTotal(res.total); })
      .catch((e) => setError(e instanceof Error ? e.message : 'Failed to load presence'))
      .finally(() => setLoading(false));
  }, [id]);

  useEffect(() => { load(channel); }, [load, channel]);

  return (
    <div style={{ padding: 32 }}>
      <div style={{ marginBottom: 24 }}>
        <h2 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: '0 0 4px' }}>
          Presence
        </h2>
        <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', margin: 0 }}>
          View online status of users in a presence channel.
        </p>
      </div>

      {/* Channel picker */}
      <div style={{ display: 'flex', gap: 10, marginBottom: 24 }}>
        <input
          value={inputChannel}
          onChange={(e) => setInputChannel(e.target.value)}
          placeholder="presence/default"
          style={{
            flex: 1, height: 36, padding: '0 12px',
            borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)',
            backgroundColor: 'var(--bg-secondary)', color: 'var(--text-primary)',
            fontSize: 'var(--text-sm)', outline: 'none',
          }}
          onKeyDown={(e) => {
            if (e.key === 'Enter' && inputChannel.trim()) {
              setChannel(inputChannel.trim());
            }
          }}
        />
        <button
          onClick={() => { if (inputChannel.trim()) setChannel(inputChannel.trim()); }}
          style={{
            height: 36, padding: '0 16px', borderRadius: 'var(--radius-md)',
            border: 'none', backgroundColor: 'var(--accent)', color: 'var(--text-on-accent)',
            fontSize: 'var(--text-sm)', cursor: 'pointer', fontWeight: 'var(--font-medium)',
          }}
        >
          Load
        </button>
      </div>

      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 16 }}>
        <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', margin: 0 }}>
          <code style={{ fontSize: '0.85em' }}>{channel}</code> — {total} user{total !== 1 ? 's' : ''}
        </p>
        <button onClick={() => load(channel)} disabled={loading} style={refreshBtnStyle}>
          {loading ? 'Refreshing…' : 'Refresh'}
        </button>
      </div>

      {error && <p style={{ color: 'var(--error)', fontSize: 'var(--text-sm)', marginBottom: 16 }}>{error}</p>}

      {loading ? (
        <LoadingRows />
      ) : presence.length === 0 ? (
        <EmptyState />
      ) : (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
          {presence.map((p) => {
            const s = STATUS_STYLE[p.status] ?? STATUS_STYLE.offline;
            return (
              <div key={p.user_id} style={{
                display: 'flex', alignItems: 'center', gap: 12,
                padding: '12px 16px', borderRadius: 'var(--radius-lg)',
                border: '1px solid var(--border-default)', backgroundColor: 'var(--bg-secondary)',
              }}>
                <div style={{
                  width: 32, height: 32, borderRadius: '50%',
                  backgroundColor: 'var(--bg-tertiary)',
                  display: 'flex', alignItems: 'center', justifyContent: 'center',
                  fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--text-secondary)',
                  flexShrink: 0, position: 'relative',
                }}>
                  {p.user_id[0]?.toUpperCase() ?? '?'}
                  <span style={{
                    position: 'absolute', bottom: 0, right: 0,
                    width: 9, height: 9, borderRadius: '50%',
                    backgroundColor: s.dot, border: '2px solid var(--bg-secondary)',
                  }} />
                </div>
                <div style={{ flex: 1, minWidth: 0 }}>
                  <p style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)', margin: 0, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                    {p.user_id}
                  </p>
                  <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', margin: 0 }}>
                    Updated: {new Date(p.updated_at).toLocaleTimeString()}
                  </p>
                </div>
                <span style={{ fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)', color: s.color, textTransform: 'capitalize' }}>
                  {p.status}
                </span>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}

function EmptyState() {
  return (
    <div style={{
      padding: 48, textAlign: 'center', borderRadius: 'var(--radius-lg)',
      border: '1px dashed var(--border-default)', backgroundColor: 'var(--bg-secondary)',
    }}>
      <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)', margin: 0 }}>
        No users present in this channel.
      </p>
    </div>
  );
}

function LoadingRows() {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
      {[1, 2, 3].map((i) => (
        <div key={i} style={{ height: 56, borderRadius: 'var(--radius-lg)', backgroundColor: 'var(--bg-tertiary)', animation: 'pulse 1.5s ease-in-out infinite' }} />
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
