import { useState, useEffect } from 'react';
import { useParams } from 'react-router-dom';
import { realtimeService, type RealtimeOverview } from '../../../services/realtime.service';

export default function RealtimeOverviewPage() {
  const { id } = useParams<{ id: string }>();
  const [overview, setOverview] = useState<RealtimeOverview | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    if (!id) return;
    setLoading(true);
    realtimeService.getOverview(id)
      .then(setOverview)
      .catch((e) => setError(e instanceof Error ? e.message : 'Failed to load overview'))
      .finally(() => setLoading(false));
  }, [id]);

  if (loading) return <PageLoading />;
  if (error) return <PageError message={error} />;
  if (!overview) return null;

  const cards = [
    { label: 'Active Connections', value: overview.active_connections, color: '#6366f1' },
    { label: 'Active Channels',    value: overview.active_channels,    color: '#0ea5e9' },
    { label: 'Active Subscribers', value: overview.active_subscribers, color: '#10b981' },
    { label: 'Messages Today',     value: fmt(overview.today_messages),    color: '#f59e0b' },
    { label: 'Broadcasts Today',   value: fmt(overview.today_broadcasts),  color: '#8b5cf6' },
    { label: 'Connections Today',  value: fmt(overview.today_connections), color: '#ec4899' },
  ];

  return (
    <div style={{ padding: 32 }}>
      {/* Header */}
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 28 }}>
        <div>
          <h2 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>
            Realtime Overview
          </h2>
          <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginTop: 4 }}>
            Live connection and usage metrics for your project.
          </p>
        </div>
        <StatusBadge enabled={overview.realtime_enabled} />
      </div>

      {/* Stat cards */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))', gap: 16, marginBottom: 32 }}>
        {cards.map((card) => (
          <StatCard key={card.label} {...card} />
        ))}
      </div>

      {/* Bandwidth */}
      <div style={{
        padding: 20,
        borderRadius: 'var(--radius-lg)',
        border: '1px solid var(--border-default)',
        backgroundColor: 'var(--bg-secondary)',
        marginBottom: 16,
      }}>
        <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', margin: '0 0 4px', textTransform: 'uppercase', letterSpacing: '0.04em' }}>
          Bandwidth Today
        </p>
        <p style={{ fontSize: 'var(--text-2xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>
          {formatBytes(overview.today_bandwidth_bytes)}
        </p>
      </div>

      <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
        Last updated: {new Date(overview.updated_at).toLocaleTimeString()}
      </p>
    </div>
  );
}

function StatCard({ label, value, color }: { label: string; value: number | string; color: string }) {
  return (
    <div style={{
      padding: 20,
      borderRadius: 'var(--radius-lg)',
      border: '1px solid var(--border-default)',
      backgroundColor: 'var(--bg-secondary)',
    }}>
      <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 12 }}>
        <div style={{ width: 8, height: 8, borderRadius: '50%', backgroundColor: color }} />
        <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.04em' }}>
          {label}
        </span>
      </div>
      <p style={{ fontSize: 'var(--text-2xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>
        {value}
      </p>
    </div>
  );
}

function StatusBadge({ enabled }: { enabled: boolean }) {
  return (
    <span style={{
      display: 'inline-flex', alignItems: 'center', gap: 6,
      padding: '4px 12px', borderRadius: 'var(--radius-full)',
      fontSize: 'var(--text-xs)', fontWeight: 'var(--font-semibold)',
      color: enabled ? '#16a34a' : 'var(--text-tertiary)',
      backgroundColor: enabled ? 'rgba(22,163,74,0.1)' : 'var(--bg-tertiary)',
      border: `1px solid ${enabled ? 'rgba(22,163,74,0.2)' : 'var(--border-default)'}`,
    }}>
      <span style={{ width: 6, height: 6, borderRadius: '50%', backgroundColor: enabled ? '#16a34a' : 'var(--text-tertiary)' }} />
      {enabled ? 'Realtime Enabled' : 'Realtime Disabled'}
    </span>
  );
}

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

function PageLoading() {
  return (
    <div style={{ padding: 32, display: 'flex', alignItems: 'center', gap: 10 }}>
      <Spinner />
      <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)' }}>Loading overview…</span>
    </div>
  );
}

function PageError({ message }: { message: string }) {
  return (
    <div style={{ padding: 32 }}>
      <p style={{ fontSize: 'var(--text-sm)', color: 'var(--error)' }}>{message}</p>
    </div>
  );
}

function Spinner() {
  return (
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="var(--text-tertiary)" strokeWidth="2"
      style={{ animation: 'spin 0.7s linear infinite' }}>
      <style>{`@keyframes spin{to{transform:rotate(360deg)}}`}</style>
      <path d="M12 2v4M12 18v4M4.93 4.93l2.83 2.83M16.24 16.24l2.83 2.83M2 12h4M18 12h4M4.93 19.07l2.83-2.83M16.24 7.76l2.83-2.83" />
    </svg>
  );
}
