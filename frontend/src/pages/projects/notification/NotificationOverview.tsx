import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { getOverview, type NotificationOverview } from '../../../services/notification.service';

const CHANNELS = ['inapp', 'push', 'email', 'sms'] as const;
const CHANNEL_LABELS: Record<string, string> = { inapp: 'In-App', push: 'Push', email: 'Email', sms: 'SMS' };
const STATUS_COLORS: Record<string, string> = {
  sent: 'var(--accent)',
  delivered: 'var(--success)',
  failed: 'var(--error)',
  queued: 'var(--text-tertiary)',
  sending: 'var(--warning)',
};

export default function NotificationOverview() {
  const { id: projectId } = useParams<{ id: string }>();
  const [overview, setOverview] = useState<NotificationOverview | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!projectId) return;
    getOverview(projectId)
      .then((r) => setOverview(r.data.data))
      .catch(() => setError('Failed to load notification overview'))
      .finally(() => setLoading(false));
  }, [projectId]);

  if (loading) return <div style={{ padding: 'clamp(16px, 3vw, 32px)', color: 'var(--text-secondary)' }}>Loading…</div>;
  if (error) return <div style={{ padding: 'clamp(16px, 3vw, 32px)', color: 'var(--status-danger-fg)' }}>{error}</div>;
  if (!overview) return null;

  const stats = [
    { label: 'Total Sent',      value: overview.total_sent.toLocaleString(),      sub: 'all time' },
    { label: 'Total Delivered', value: overview.total_delivered.toLocaleString(), sub: 'all time' },
    { label: 'Total Failed',    value: overview.total_failed.toLocaleString(),    sub: 'all time' },
    { label: 'Queued',          value: overview.total_queued.toLocaleString(),     sub: 'pending delivery' },
    { label: 'Templates',       value: overview.template_count.toLocaleString(),  sub: 'configured' },
    { label: 'Devices',         value: overview.device_count.toLocaleString(),    sub: 'active push' },
    { label: 'Schedules',       value: overview.schedule_count.toLocaleString(),  sub: 'active' },
  ];

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 32px)', maxWidth: 1360 }}>
      <div style={{ marginBottom: 28 }}>
        <h2 style={{ margin: 0, fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', letterSpacing: '-0.02em' }}>
          Notification Engine
        </h2>
        <p style={{ margin: '4px 0 0', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>
          Enterprise notification delivery — In-App, Push, Email, SMS
        </p>
      </div>

      {/* Stats */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(175px, 1fr))', gap: 14, marginBottom: 32 }}>
        {stats.map((s) => (
          <div key={s.label} className="ss-card" style={{
            padding: '18px 20px',
            borderRadius: 'var(--radius-lg)',
            border: '1px solid var(--border-subtle)',
            background: 'var(--bg-surface)',
          }}>
            <div style={{ fontSize: '0.72rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-muted)', textTransform: 'uppercase', letterSpacing: '0.05em', marginBottom: 6 }}>{s.label}</div>
            <div style={{ fontSize: '1.5rem', fontWeight: 'var(--font-bold)', color: 'var(--text-primary)', letterSpacing: '-0.02em' }}>{s.value}</div>
            <div style={{ fontSize: '0.72rem', color: 'var(--text-secondary)', marginTop: 4 }}>{s.sub}</div>
          </div>
        ))}
      </div>

      {/* Channel breakdown */}
      <div style={{ marginBottom: 32 }}>
        <h3 style={{ margin: '0 0 14px', fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
          Channel Breakdown
        </h3>
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(220px, 1fr))', gap: 14 }}>
          {CHANNELS.map((ch) => {
            const stats = overview.channel_breakdown?.[ch];
            return (
              <div key={ch} className="ss-card" style={{
                padding: '18px 20px',
                borderRadius: 'var(--radius-lg)',
                border: '1px solid var(--border-subtle)',
                background: 'var(--bg-surface)',
              }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 12 }}>
                  <span style={{ fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', fontSize: 'var(--text-sm)' }}>
                    {CHANNEL_LABELS[ch]}
                  </span>
                  <span style={{
                    fontSize: '0.65rem',
                    padding: '2px 8px',
                    borderRadius: 'var(--radius-full)',
                    background: stats?.enabled ? 'var(--success-subtle)' : 'var(--bg-tertiary)',
                    color: stats?.enabled ? 'var(--success)' : 'var(--text-tertiary)',
                  }}>
                    {stats?.enabled ? 'Enabled' : 'Disabled'}
                  </span>
                </div>
                <div style={{ display: 'flex', gap: 16, fontSize: 'var(--text-sm)' }}>
                  <div>
                    <div style={{ fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
                      {(stats?.sent ?? 0).toLocaleString()}
                    </div>
                    <div style={{ color: 'var(--text-tertiary)', fontSize: '0.7rem' }}>Sent</div>
                  </div>
                  <div>
                    <div style={{ fontWeight: 'var(--font-semibold)', color: 'var(--success)' }}>
                      {(stats?.delivered ?? 0).toLocaleString()}
                    </div>
                    <div style={{ color: 'var(--text-tertiary)', fontSize: '0.7rem' }}>Delivered</div>
                  </div>
                  <div>
                    <div style={{ fontWeight: 'var(--font-semibold)', color: 'var(--error)' }}>
                      {(stats?.failed ?? 0).toLocaleString()}
                    </div>
                    <div style={{ color: 'var(--text-tertiary)', fontSize: '0.7rem' }}>Failed</div>
                  </div>
                </div>
              </div>
            );
          })}
        </div>
      </div>

      {/* Recent logs */}
      {overview.recent_logs && overview.recent_logs.length > 0 && (
        <div>
          <h3 style={{ margin: '0 0 14px', fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
            Recent Deliveries
          </h3>
          <div style={{
            border: '1px solid var(--border-subtle)',
            borderRadius: 'var(--radius-lg)',
            background: 'var(--bg-surface)',
            overflowX: 'auto',
          }}>
            <table style={{ width: '100%', borderCollapse: 'collapse' }}>
              <thead>
                <tr style={{ background: 'var(--bg-secondary)', borderBottom: '1px solid var(--border-default)' }}>
                  {['Channel', 'Recipient', 'Subject', 'Status', 'Time'].map((h) => (
                    <th key={h} style={{ padding: '10px 16px', textAlign: 'left', fontSize: '0.7rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.05em' }}>
                      {h}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {overview.recent_logs.map((log, i) => (
                  <tr key={log.id} style={{
                    borderBottom: i < overview.recent_logs.length - 1 ? '1px solid var(--border-subtle)' : 'none',
                  }}>
                    <td style={{ padding: '10px 16px', fontSize: 'var(--text-sm)' }}>
                      <span style={{
                        padding: '2px 8px',
                        borderRadius: 'var(--radius-full)',
                        background: 'var(--bg-tertiary)',
                        fontSize: '0.7rem',
                        fontWeight: 'var(--font-medium)',
                        textTransform: 'uppercase',
                        letterSpacing: '0.04em',
                        color: 'var(--text-secondary)',
                      }}>
                        {CHANNEL_LABELS[log.channel] ?? log.channel}
                      </span>
                    </td>
                    <td style={{ padding: '10px 16px', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
                      {log.recipient_ref || log.recipient_id || '—'}
                    </td>
                    <td style={{ padding: '10px 16px', fontSize: 'var(--text-sm)', color: 'var(--text-primary)', maxWidth: 200, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                      {log.subject || log.body.substring(0, 40) || '—'}
                    </td>
                    <td style={{ padding: '10px 16px' }}>
                      <span style={{
                        padding: '2px 8px',
                        borderRadius: 'var(--radius-full)',
                        fontSize: '0.7rem',
                        fontWeight: 'var(--font-medium)',
                        color: STATUS_COLORS[log.status] ?? 'var(--text-secondary)',
                        background: 'var(--bg-tertiary)',
                      }}>
                        {log.status}
                      </span>
                    </td>
                    <td style={{ padding: '10px 16px', fontSize: '0.75rem', color: 'var(--text-tertiary)' }}>
                      {new Date(log.created_at).toLocaleString()}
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
