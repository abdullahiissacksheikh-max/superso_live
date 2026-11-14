import { useState, useEffect, useCallback, useRef } from 'react';
import { useParams } from 'react-router-dom';
import { sdkEndpoint } from '../../../services/api';
import { realtimeService, type RealtimeConnection } from '../../../services/realtime.service';

const POLL_INTERVAL_MS = 5000;

function fmtRelative(iso: string): string {
  try {
    const diff = Date.now() - new Date(iso).getTime();
    if (diff < 1000)    return 'just now';
    if (diff < 60000)   return `${Math.floor(diff / 1000)}s ago`;
    if (diff < 3600000) return `${Math.floor(diff / 60000)}m ago`;
    return `${Math.floor(diff / 3600000)}h ago`;
  } catch { return '—'; }
}

export default function RealtimeConnectionsPage() {
  const { id } = useParams<{ id: string }>();
  const [connections, setConnections] = useState<RealtimeConnection[]>([]);
  const [total, setTotal]             = useState(0);
  const [loading, setLoading]         = useState(true);
  const [liveActive, setLiveActive]   = useState(true);
  const [lastUpdated, setLastUpdated] = useState<Date | null>(null);
  const [error, setError]             = useState<string | null>(null);
  const [kicking, setKicking]         = useState<string | null>(null);
  const timerRef                      = useRef<ReturnType<typeof setInterval> | null>(null);

  const load = useCallback((silent = false) => {
    if (!id) return;
    if (!silent) setLoading(true);
    realtimeService.listConnections(id)
      .then((res) => {
        setConnections(res.connections ?? []);
        setTotal(res.total);
        setLastUpdated(new Date());
        setError(null);
      })
      .catch((e) => setError(e instanceof Error ? e.message : 'Failed to load connections'))
      .finally(() => { if (!silent) setLoading(false); });
  }, [id]);

  // Initial load
  useEffect(() => { load(); }, [load]);

  // Live polling
  useEffect(() => {
    if (!liveActive) {
      if (timerRef.current) clearInterval(timerRef.current);
      timerRef.current = null;
      return;
    }
    timerRef.current = setInterval(() => load(true), POLL_INTERVAL_MS);
    return () => { if (timerRef.current) clearInterval(timerRef.current); };
  }, [liveActive, load]);

  const handleKick = async (connId: string) => {
    if (!id) return;
    setKicking(connId);
    try {
      await realtimeService.disconnectClient(id, connId);
      setConnections((prev) => prev.filter((c) => c.id !== connId));
      setTotal((t) => t - 1);
    } catch (e) {
      alert(e instanceof Error ? e.message : 'Failed to disconnect');
    } finally {
      setKicking(null);
    }
  };

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 32px)', maxWidth: 1360 }}>
      <div style={{ display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between', flexWrap: 'wrap', marginBottom: 24, gap: 16 }}>
        <div>
          <h2 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0, letterSpacing: '-0.02em' }}>
            Connections
          </h2>
          <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginTop: 4, marginBottom: 0 }}>
            {total} active WebSocket connection{total !== 1 ? 's' : ''}
            {lastUpdated && (
              <span style={{ marginLeft: 8, color: 'var(--text-muted)', fontSize: 'var(--text-xs)' }}>
                — updated {fmtRelative(lastUpdated.toISOString())}
              </span>
            )}
          </p>
        </div>

        <div style={{ display: 'flex', alignItems: 'center', gap: 10, flexWrap: 'wrap', flexShrink: 0 }}>
          {/* Live toggle */}
          <button
            type="button"
            onClick={() => setLiveActive((v) => !v)}
            style={{
              display: 'flex', alignItems: 'center', gap: 6,
              height: 32, padding: '0 12px',
              borderRadius: 'var(--radius-md)',
              border: `1px solid ${liveActive ? 'var(--status-success-border)' : 'var(--border-subtle)'}`,
              background: liveActive ? 'var(--status-success-bg)' : 'var(--bg-surface)',
              color: liveActive ? 'var(--status-success-fg)' : 'var(--text-secondary)',
              fontSize: 'var(--text-xs)', cursor: 'pointer', fontWeight: 'var(--font-medium)',
            }}
          >
            <span style={{
              width: 6, height: 6, borderRadius: '50%',
              background: liveActive ? 'var(--status-success-fg)' : 'var(--text-muted)',
              animation: liveActive ? 'live-pulse 1.5s ease-in-out infinite' : 'none',
            }} />
            {liveActive ? 'Live' : 'Paused'}
          </button>

          <button type="button" onClick={() => load()} disabled={loading} style={refreshBtnStyle}>
            {loading ? 'Refreshing…' : 'Refresh'}
          </button>
        </div>
      </div>

      {error && <p style={{ color: 'var(--status-danger-fg)', fontSize: 'var(--text-sm)', marginBottom: 16 }}>{error}</p>}

      {loading && connections.length === 0 ? (
        <LoadingRows />
      ) : connections.length === 0 ? (
        <EmptyState />
      ) : (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
          {connections.map((conn) => (
            <ConnectionCard
              key={conn.id}
              conn={conn}
              kicking={kicking === conn.id}
              onKick={() => handleKick(conn.id)}
            />
          ))}
        </div>
      )}

      <style>{`
        @keyframes live-pulse { 0%,100%{opacity:1;transform:scale(1)} 50%{opacity:0.5;transform:scale(0.8)} }
        @keyframes pulse { 0%,100%{opacity:1} 50%{opacity:0.5} }
      `}</style>
    </div>
  );
}

function ConnectionCard({ conn, kicking, onKick }: {
  conn: RealtimeConnection;
  kicking: boolean;
  onKick: () => void;
}) {
  const duration = formatDuration(conn.duration_sec);
  return (
    <div style={{
      padding: '16px 20px',
      borderRadius: 'var(--radius-lg)',
      border: '1px solid var(--border-subtle)',
      backgroundColor: 'var(--bg-surface)',
      display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between', flexWrap: 'wrap', gap: 16,
    }}>
      <div style={{ flex: 1, minWidth: 0 }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 6 }}>
          <span style={{ fontSize: 'var(--text-xs)', fontFamily: 'monospace', color: 'var(--text-primary)', fontWeight: 'var(--font-medium)' }}>
            {conn.id.slice(0, 16)}…
          </span>
          {conn.user_id && (
            <span style={{
              fontSize: '0.6rem', fontWeight: 'var(--font-semibold)', textTransform: 'uppercase',
              color: '#6366f1', backgroundColor: 'rgba(99,102,241,0.1)',
              padding: '1px 6px', borderRadius: 'var(--radius-full)', border: '1px solid rgba(99,102,241,0.2)',
            }}>
              Authenticated
            </span>
          )}
        </div>
        <div style={{ display: 'flex', flexWrap: 'wrap', gap: '4px 16px', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
          {conn.user_id && <span>User: {conn.user_id.slice(0, 20)}{conn.user_id.length > 20 ? '…' : ''}</span>}
          <span>IP: {conn.ip_address}</span>
          <span>Duration: {duration}</span>
          <span>Connected: {new Date(conn.connected_at).toLocaleTimeString()}</span>
        </div>
        {conn.channels.length > 0 && (
          <div style={{ marginTop: 8, display: 'flex', flexWrap: 'wrap', gap: 4 }}>
            {conn.channels.slice(0, 5).map((ch) => (
              <span key={ch} style={{
                fontSize: '0.65rem', padding: '2px 8px', borderRadius: 'var(--radius-full)',
                backgroundColor: 'var(--bg-tertiary)', border: '1px solid var(--border-default)',
                color: 'var(--text-secondary)',
              }}>
                {ch}
              </span>
            ))}
            {conn.channels.length > 5 && (
              <span style={{ fontSize: '0.65rem', color: 'var(--text-tertiary)' }}>+{conn.channels.length - 5} more</span>
            )}
          </div>
        )}
      </div>
      <button
        onClick={onKick}
        disabled={kicking}
        style={{
          flexShrink: 0, padding: '5px 12px', borderRadius: 'var(--radius-md)',
          border: '1px solid var(--border-default)', backgroundColor: 'transparent',
          color: kicking ? 'var(--text-tertiary)' : 'var(--error)',
          fontSize: 'var(--text-xs)', cursor: kicking ? 'default' : 'pointer',
          transition: 'all var(--transition-fast)',
        }}
      >
        {kicking ? 'Closing…' : 'Disconnect'}
      </button>
    </div>
  );
}

function EmptyState() {
  const endpoint = sdkEndpoint('realtime');
  endpoint.protocol = endpoint.protocol === 'https:' ? 'wss:' : 'ws:';
  return (
    <div style={{
      padding: '48px 32px', textAlign: 'center', borderRadius: 'var(--radius-lg)',
      border: '1px dashed var(--border-default)', backgroundColor: 'var(--bg-secondary)',
    }}>
      {/* WebSocket icon */}
      <svg width="40" height="40" viewBox="0 0 24 24" fill="none" stroke="var(--text-tertiary)" strokeWidth="1.5" style={{ marginBottom: 12 }}>
        <path strokeLinecap="round" strokeLinejoin="round" d="M8.288 15.038a5.25 5.25 0 0 1 7.424 0M5.106 11.856c3.807-3.808 9.98-3.808 13.788 0M1.924 8.674c5.565-5.565 14.587-5.565 20.152 0M12.53 18.22l-.53.53-.53-.53a.75.75 0 0 1 1.06 0Z" />
      </svg>
      <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', margin: '0 0 6px', fontWeight: 'var(--font-medium)' }}>
        No active connections
      </p>
      <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)', margin: '0 0 4px', maxWidth: 460, marginLeft: 'auto', marginRight: 'auto' }}>
        SDK clients appear here when they connect via WebSocket.
        This list updates automatically every 5 seconds while Live mode is on.
      </p>
      <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', margin: 0, fontFamily: 'monospace' }}>
        {endpoint.href}?api_key=&lt;key&gt;
      </p>
    </div>
  );
}

function LoadingRows() {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
      {[1, 2, 3].map((i) => (
        <div key={i} style={{ height: 80, borderRadius: 'var(--radius-lg)', backgroundColor: 'var(--bg-tertiary)', animation: 'pulse 1.5s ease-in-out infinite' }} />
      ))}
    </div>
  );
}

function formatDuration(sec: number): string {
  if (sec < 60) return `${sec}s`;
  if (sec < 3600) return `${Math.floor(sec / 60)}m ${sec % 60}s`;
  return `${Math.floor(sec / 3600)}h ${Math.floor((sec % 3600) / 60)}m`;
}

const refreshBtnStyle: React.CSSProperties = {
  height: 32, padding: '0 14px', borderRadius: 'var(--radius-md)',
  border: '1px solid var(--border-default)', backgroundColor: 'transparent',
  color: 'var(--text-secondary)', fontSize: 'var(--text-xs)', cursor: 'pointer',
};
