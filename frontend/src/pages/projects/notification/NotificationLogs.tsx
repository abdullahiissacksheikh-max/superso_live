import { Fragment, useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { listLogs, type NotificationLog, type NotificationChannel } from '../../../services/notification.service';

const CHANNEL_OPTIONS: (NotificationChannel | '')[] = ['', 'inapp', 'push', 'email', 'sms'];
const STATUS_OPTIONS = ['', 'pending', 'sent', 'delivered', 'failed', 'bounced', 'opened', 'clicked'];
const CHANNEL_LABELS: Record<string, string> = { inapp: 'In-App', push: 'Push', email: 'Email', sms: 'SMS' };
const STATUS_COLORS: Record<string, string> = {
  pending: 'var(--warning)',
  sent: 'var(--accent)',
  delivered: 'var(--success)',
  failed: 'var(--error)',
  bounced: 'var(--error)',
  opened: 'var(--success)',
  clicked: 'var(--success)',
};
const LIMIT = 30;

export default function NotificationLogs() {
  const { id: projectId } = useParams<{ id: string }>();
  const [logs, setLogs] = useState<NotificationLog[]>([]);
  const [total, setTotal] = useState(0);
  const [offset, setOffset] = useState(0);
  const [channelFilter, setChannelFilter] = useState<NotificationChannel | ''>('');
  const [statusFilter, setStatusFilter] = useState('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [expandedId, setExpandedId] = useState<string | null>(null);

  const load = () => {
    if (!projectId) return;
    setLoading(true);
    listLogs(projectId, {
      channel: channelFilter || undefined,
      status: statusFilter || undefined,
      limit: LIMIT,
      offset,
    })
      .then((r) => {
        setLogs(r.data.data?.items ?? []);
        setTotal(r.data.data?.total ?? 0);
      })
      .catch(() => setError('Failed to load logs'))
      .finally(() => setLoading(false));
  };

  useEffect(load, [projectId, channelFilter, statusFilter, offset]);

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 32px)', maxWidth: 1360 }}>
      <div style={{ marginBottom: 24 }}>
        <h2 style={{ margin: 0, fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', letterSpacing: '-0.02em' }}>Delivery Logs</h2>
        <p style={{ margin: '4px 0 0', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>
          Audit trail for every notification dispatched from this project.
        </p>
      </div>

      {/* Filters */}
      <div style={{ display: 'flex', gap: 12, marginBottom: 20, flexWrap: 'wrap' }}>
        <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
          {CHANNEL_OPTIONS.map((ch) => (
            <button key={ch} type="button" onClick={() => { setChannelFilter(ch); setOffset(0); }} style={{
              padding: '5px 12px', borderRadius: 'var(--radius-full)',
              border: `1px solid ${channelFilter === ch ? 'var(--accent-primary)' : 'var(--border-subtle)'}`,
              background: channelFilter === ch ? 'var(--accent-surface)' : 'var(--bg-surface)',
              color: channelFilter === ch ? 'var(--accent-primary)' : 'var(--text-secondary)',
              fontSize: '0.75rem', fontWeight: channelFilter === ch ? 'var(--font-semibold)' : 'var(--font-medium)', cursor: 'pointer',
            }}>{ch === '' ? 'All Channels' : CHANNEL_LABELS[ch]}</button>
          ))}
        </div>
        <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
          {STATUS_OPTIONS.map((s) => (
            <button key={s} type="button" onClick={() => { setStatusFilter(s); setOffset(0); }} style={{
              padding: '5px 12px', borderRadius: 'var(--radius-full)',
              border: `1px solid ${statusFilter === s ? 'var(--accent-primary)' : 'var(--border-subtle)'}`,
              background: statusFilter === s ? 'var(--accent-surface)' : 'var(--bg-surface)',
              color: statusFilter === s ? 'var(--accent-primary)' : 'var(--text-secondary)',
              fontSize: '0.75rem', fontWeight: statusFilter === s ? 'var(--font-semibold)' : 'var(--font-medium)', cursor: 'pointer',
            }}>{s === '' ? 'All Status' : s}</button>
          ))}
        </div>
      </div>

      {error && <div style={{ marginBottom: 16, padding: '10px 14px', borderRadius: 'var(--radius-md)', background: 'var(--status-danger-bg)', color: 'var(--status-danger-fg)', fontSize: 'var(--text-sm)' }}>{error}</div>}

      {loading ? (
        <div style={{ color: 'var(--text-secondary)' }}>Loading…</div>
      ) : logs.length === 0 ? (
        <div style={{ padding: '48px 24px', textAlign: 'center', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', border: '1px dashed var(--border-default)', borderRadius: 'var(--radius-lg)', background: 'var(--bg-surface)' }}>No logs found.</div>
      ) : (
        <div style={{ border: '1px solid var(--border-subtle)', borderRadius: 'var(--radius-lg)', background: 'var(--bg-surface)', overflowX: 'auto' }}>
          <table style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead>
              <tr style={{ background: 'var(--bg-subtle)', borderBottom: '1px solid var(--border-subtle)' }}>
                {['Channel', 'Recipient', 'Subject', 'Status', 'Provider', 'Sent At', ''].map((h) => (
                  <th key={h} style={{ padding: '10px 16px', textAlign: 'left', fontSize: '0.7rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-muted)', textTransform: 'uppercase', letterSpacing: '0.05em', whiteSpace: 'nowrap' }}>{h}</th>
                ))}
              </tr>
            </thead>
            <tbody>
              {logs.map((log, i) => (
                <Fragment key={log.id}>
                  <tr
                    style={{ borderBottom: i < logs.length - 1 && expandedId !== log.id ? '1px solid var(--border-subtle)' : 'none', cursor: 'pointer' }}
                    onClick={() => setExpandedId(expandedId === log.id ? null : log.id)}
                  >
                    <td style={{ padding: '10px 16px' }}>
                      <span style={{ fontSize: '0.7rem', padding: '2px 8px', borderRadius: 'var(--radius-full)', background: 'var(--bg-tertiary)', color: 'var(--text-secondary)' }}>
                        {CHANNEL_LABELS[log.channel] ?? log.channel}
                      </span>
                    </td>
                    <td style={{ padding: '10px 16px', fontSize: '0.75rem', color: 'var(--text-secondary)', maxWidth: 140, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                      {log.recipient_ref}
                    </td>
                    <td style={{ padding: '10px 16px', fontSize: '0.75rem', color: 'var(--text-secondary)', maxWidth: 180, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                      {log.subject || '—'}
                    </td>
                    <td style={{ padding: '10px 16px' }}>
                      <span style={{ fontSize: '0.7rem', fontWeight: 'var(--font-medium)', color: STATUS_COLORS[log.status] ?? 'var(--text-tertiary)' }}>
                        {log.status}
                      </span>
                    </td>
                    <td style={{ padding: '10px 16px', fontSize: '0.7rem', color: 'var(--text-tertiary)', fontFamily: 'monospace' }}>
                      {log.provider || '—'}
                    </td>
                    <td style={{ padding: '10px 16px', fontSize: '0.7rem', color: 'var(--text-tertiary)' }}>
                      {new Date(log.sent_at).toLocaleString()}
                    </td>
                    <td style={{ padding: '10px 16px', fontSize: '0.75rem', color: 'var(--text-tertiary)' }}>
                      {expandedId === log.id ? '▲' : '▼'}
                    </td>
                  </tr>
                  {expandedId === log.id && (
                    <tr key={`${log.id}-expanded`} style={{ borderBottom: i < logs.length - 1 ? '1px solid var(--border-subtle)' : 'none' }}>
                      <td colSpan={7} style={{ padding: '0 16px 16px', background: 'var(--bg-secondary)' }}>
                        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 16, paddingTop: 12 }}>
                          <div>
                            <div style={{ fontSize: '0.7rem', color: 'var(--text-tertiary)', marginBottom: 4, textTransform: 'uppercase', letterSpacing: '0.05em' }}>Log ID</div>
                            <code style={{ fontSize: '0.72rem', color: 'var(--text-secondary)', wordBreak: 'break-all' }}>{log.id}</code>
                          </div>
                          {log.template_id && (
                            <div>
                              <div style={{ fontSize: '0.7rem', color: 'var(--text-tertiary)', marginBottom: 4, textTransform: 'uppercase', letterSpacing: '0.05em' }}>Template ID</div>
                              <code style={{ fontSize: '0.72rem', color: 'var(--text-secondary)' }}>{log.template_id}</code>
                            </div>
                          )}
                          {log.provider_message_id && (
                            <div>
                              <div style={{ fontSize: '0.7rem', color: 'var(--text-tertiary)', marginBottom: 4, textTransform: 'uppercase', letterSpacing: '0.05em' }}>Provider Message ID</div>
                              <code style={{ fontSize: '0.72rem', color: 'var(--text-secondary)' }}>{log.provider_message_id}</code>
                            </div>
                          )}
                          {log.error_message && (
                            <div style={{ gridColumn: '1 / -1' }}>
                              <div style={{ fontSize: '0.7rem', color: 'var(--error)', marginBottom: 4, textTransform: 'uppercase', letterSpacing: '0.05em' }}>Error</div>
                              <div style={{ fontSize: '0.75rem', color: 'var(--error)', background: 'var(--error-subtle)', padding: '8px 12px', borderRadius: 'var(--radius-md)' }}>{log.error_message}</div>
                            </div>
                          )}
                          {log.delivered_at && (
                            <div>
                              <div style={{ fontSize: '0.7rem', color: 'var(--text-tertiary)', marginBottom: 4, textTransform: 'uppercase', letterSpacing: '0.05em' }}>Delivered At</div>
                              <div style={{ fontSize: '0.72rem', color: 'var(--text-secondary)' }}>{new Date(log.delivered_at).toLocaleString()}</div>
                            </div>
                          )}
                          {log.opened_at && (
                            <div>
                              <div style={{ fontSize: '0.7rem', color: 'var(--text-tertiary)', marginBottom: 4, textTransform: 'uppercase', letterSpacing: '0.05em' }}>Opened At</div>
                              <div style={{ fontSize: '0.72rem', color: 'var(--text-secondary)' }}>{new Date(log.opened_at).toLocaleString()}</div>
                            </div>
                          )}
                        </div>
                      </td>
                    </tr>
                  )}
                </Fragment>
              ))}
            </tbody>
          </table>
          {total > LIMIT && (
            <div style={{ padding: '10px 16px', borderTop: '1px solid var(--border-default)', display: 'flex', gap: 10, justifyContent: 'flex-end', background: 'var(--bg-secondary)' }}>
              <button onClick={() => setOffset(Math.max(0, offset - LIMIT))} disabled={offset === 0} style={{ padding: '4px 12px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'transparent', color: 'var(--text-secondary)', fontSize: '0.75rem', cursor: 'pointer', opacity: offset === 0 ? 0.4 : 1 }}>← Prev</button>
              <span style={{ fontSize: '0.75rem', color: 'var(--text-tertiary)', lineHeight: '28px' }}>{offset + 1}–{Math.min(offset + LIMIT, total)} of {total}</span>
              <button onClick={() => setOffset(offset + LIMIT)} disabled={offset + LIMIT >= total} style={{ padding: '4px 12px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'transparent', color: 'var(--text-secondary)', fontSize: '0.75rem', cursor: 'pointer', opacity: offset + LIMIT >= total ? 0.4 : 1 }}>Next →</button>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
