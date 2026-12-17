import { useEffect, useState, useCallback, useRef } from 'react';
import { useParams } from 'react-router-dom';
import { downloadQueuePage } from './queueCsv';
import api from '../../../services/api';

// ── Types ────────────────────────────────────────────────────────────────────

type QueueStatus   = 'pending' | 'processing' | 'completed' | 'failed' | 'cancelled';
type QueueChannel  = 'push' | 'email' | 'sms' | 'inapp';
type QueueSource   = 'manual' | 'broadcast' | 'event' | 'schedule' | 'sdk' | 'api' | 'system';

interface QueueItem {
  id: string;
  project_id: string;
  log_id: string | null;
  channel: QueueChannel;
  provider: string;
  recipient_id: string;
  recipient_ref: string;
  subject: string;
  body: string;
  template_id: string | null;
  template_name: string;
  template_slug: string;
  event_id: string | null;
  event_key: string;
  schedule_id: string | null;
  broadcast_id: string | null;
  source: QueueSource;
  payload: Record<string, unknown>;
  status: QueueStatus;
  attempts: number;
  max_attempts: number;
  next_attempt_at: string;
  started_at: string | null;
  completed_at: string | null;
  worker_id: string;
  execution_time_ms: number;
  provider_response: string;
  last_error: string;
  scheduled_for: string | null;
  retry_delay_secs: number;
  created_at: string;
  updated_at: string;
}

interface QueueListResponse {
  items: QueueItem[];
  total: number;
  limit: number;
  offset: number;
}

interface QueueStatistics {
  pending: number;
  processing: number;
  completed: number;
  failed: number;
  cancelled: number;
  total: number;
  by_channel: Record<string, number>;
  by_source: Record<string, number>;
  by_provider: Record<string, number>;
}

interface WorkerStatus {
  running: boolean;
  worker_id: string;
  started_at: string;
  last_heartbeat: string;
  processed_total: number;
  processed_since_start: number;
  currently_processing: number;
}

// ── Constants ────────────────────────────────────────────────────────────────

const STATUS_COLORS: Record<string, string> = {
  pending:    'var(--warning)',
  processing: 'var(--accent)',
  completed:  'var(--success)',
  failed:     'var(--error)',
  cancelled:  'var(--text-tertiary)',
};

const STATUS_BG: Record<string, string> = {
  pending:    'rgba(234,179,8,0.12)',
  processing: 'rgba(59,130,246,0.12)',
  completed:  'rgba(34,197,94,0.12)',
  failed:     'rgba(239,68,68,0.12)',
  cancelled:  'rgba(148,163,184,0.10)',
};

const PROVIDER_COLORS: Record<string, string> = {
  fcm:            'var(--accent)',
  resend:         '#7c3aed',
  africastalking: '#ea580c',
  hormuud:        '#0d9488',
  inapp:          'var(--text-tertiary)',
};

const PROVIDER_LABELS: Record<string, string> = {
  fcm:            'FCM',
  resend:         'Resend',
  africastalking: "Africa's Talking",
  hormuud:        'Hormuud',
  inapp:          'In-App',
};

const SOURCE_COLORS: Record<string, string> = {
  manual:    'var(--text-tertiary)',
  event:     '#7c3aed',
  schedule:  'var(--accent)',
  broadcast: '#ea580c',
  sdk:       '#0d9488',
  api:       'var(--success)',
  system:    'var(--error)',
};

const SOURCE_BG: Record<string, string> = {
  manual:    'rgba(148,163,184,0.10)',
  event:     'rgba(124,58,237,0.12)',
  schedule:  'rgba(59,130,246,0.12)',
  broadcast: 'rgba(234,88,12,0.12)',
  sdk:       'rgba(13,148,136,0.12)',
  api:       'rgba(34,197,94,0.12)',
  system:    'rgba(239,68,68,0.12)',
};

const CHANNEL_LABELS: Record<string, string> = {
  inapp: 'In-App',
  push:  'Push',
  email: 'Email',
  sms:   'SMS',
};

const PAGE_SIZES = [25, 50, 100, 200];

const SORTABLE = new Set(['created_at', 'started_at', 'completed_at', 'status', 'attempts', 'channel']);

// ── Helpers ──────────────────────────────────────────────────────────────────

function formatDuration(startedAt: string | null, completedAt: string | null): string {
  if (!startedAt || !completedAt) return 'N/A';
  const ms = new Date(completedAt).getTime() - new Date(startedAt).getTime();
  if (ms < 0) return 'N/A';
  if (ms < 1000) return `${ms}ms`;
  if (ms < 60_000) return `${(ms / 1000).toFixed(1)}s`;
  return `${(ms / 60_000).toFixed(1)}m`;
}

function timeAgo(dateStr: string): string {
  const diff = (Date.now() - new Date(dateStr).getTime()) / 1000;
  if (diff < 60)    return `${Math.round(diff)}s ago`;
  if (diff < 3600)  return `${Math.round(diff / 60)}m ago`;
  if (diff < 86400) return `${Math.round(diff / 3600)}h ago`;
  return `${Math.round(diff / 86400)}d ago`;
}

function trunc(str: string, len: number): string {
  if (!str) return '';
  return str.length > len ? str.slice(0, len) + '…' : str;
}

function fmtTime(iso: string | null | undefined): string {
  if (!iso) return '—';
  return new Date(iso).toLocaleString();
}

// ── Sub-components ───────────────────────────────────────────────────────────

function StatCard({
  label, value, color, active, onClick,
}: {
  label: string; value: number; color: string; active: boolean; onClick: () => void;
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      style={{
        flex: '1 1 110px',
        padding: '16px 18px',
        borderRadius: 'var(--radius-lg)',
        border: `1px solid ${active ? color : 'var(--border-subtle)'}`,
        background: active ? 'var(--bg-raised)' : 'var(--bg-surface)',
        cursor: 'pointer',
        textAlign: 'left',
        transition: 'border-color 0.15s, background 0.15s',
      }}
    >
      <div style={{ fontSize: '1.55rem', fontWeight: 'var(--font-bold)', color, lineHeight: 1 }}>
        {value.toLocaleString()}
      </div>
      <div style={{ fontSize: '0.7rem', color: 'var(--text-muted)', marginTop: 6, textTransform: 'uppercase', letterSpacing: '0.05em', fontWeight: 'var(--font-semibold)' }}>
        {label}
      </div>
    </button>
  );
}

function ProviderBadge({ provider }: { provider: string }) {
  const color = PROVIDER_COLORS[provider] ?? 'var(--text-secondary)';
  return (
    <span style={{
      fontSize: '0.68rem', fontWeight: 'var(--font-semibold)',
      padding: '2px 7px', borderRadius: 'var(--radius-full)',
      background: 'var(--bg-raised)', color,
      border: '1px solid var(--border-subtle)',
      whiteSpace: 'nowrap',
    }}>
      {PROVIDER_LABELS[provider] ?? provider}
    </span>
  );
}

function SourceBadge({ source }: { source: string }) {
  const color = SOURCE_COLORS[source] ?? 'var(--text-tertiary)';
  const bg    = SOURCE_BG[source]    ?? 'rgba(148,163,184,0.10)';
  return (
    <span style={{
      fontSize: '0.68rem', fontWeight: 'var(--font-semibold)',
      padding: '2px 7px', borderRadius: 'var(--radius-full)',
      background: bg, color, whiteSpace: 'nowrap',
    }}>
      {source}
    </span>
  );
}

function StatusPill({ status }: { status: string }) {
  const color = STATUS_COLORS[status] ?? 'var(--text-secondary)';
  const bg    = STATUS_BG[status]    ?? 'rgba(148,163,184,0.10)';
  return (
    <span style={{
      fontSize: '0.68rem', fontWeight: 'var(--font-semibold)',
      padding: '2px 8px', borderRadius: 'var(--radius-full)',
      background: bg, color, whiteSpace: 'nowrap',
    }}>
      {status}
    </span>
  );
}

function AttemptBadge({ attempts, maxAttempts }: { attempts: number; maxAttempts: number }) {
  const color =
    attempts === 0          ? 'var(--success)' :
    attempts >= maxAttempts ? 'var(--error)'   : 'var(--warning)';
  return (
    <span style={{ fontSize: '0.75rem', color, fontFamily: 'monospace', fontWeight: 'var(--font-semibold)' }}>
      {attempts} / {maxAttempts}
    </span>
  );
}

function WorkerBadge({ worker }: { worker: WorkerStatus | null }) {
  if (!worker) return (
    <div style={{ display: 'flex', alignItems: 'center', gap: 6, padding: '8px 12px', borderRadius: 'var(--radius-lg)', border: '1px solid var(--border-default)', background: 'var(--bg-secondary)' }}>
      <span style={{ width: 8, height: 8, borderRadius: '50%', background: 'var(--text-tertiary)', display: 'inline-block' }} />
      <span style={{ fontSize: '0.72rem', color: 'var(--text-tertiary)' }}>Worker Unknown</span>
    </div>
  );
  const isRunning = worker.running;
  const statusColor = isRunning ? 'var(--status-success-fg)' : 'var(--status-danger-fg)';
  return (
    <div style={{
      padding: '8px 14px', borderRadius: 'var(--radius-lg)',
      border: `1px solid ${isRunning ? 'var(--status-success-border)' : 'var(--status-danger-border)'}`,
      background: isRunning ? 'var(--status-success-bg)' : 'var(--status-danger-bg)',
      display: 'flex', flexDirection: 'column', gap: 3,
    }}>
      <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
        <span style={{
          width: 8, height: 8, borderRadius: '50%',
          background: statusColor, display: 'inline-block',
          ...(isRunning ? { animation: 'qPulse 2s infinite' } : {}),
        }} />
        <span style={{ fontSize: '0.72rem', fontWeight: 'var(--font-semibold)', color: statusColor }}>
          {isRunning ? 'Worker Running' : 'Worker Offline'}
        </span>
      </div>
      {isRunning && worker.last_heartbeat && (
        <div style={{ fontSize: '0.66rem', color: 'var(--text-tertiary)' }}>
          Last heartbeat: {timeAgo(worker.last_heartbeat)}
        </div>
      )}
      {isRunning && (
        <div style={{ fontSize: '0.66rem', color: 'var(--text-tertiary)' }}>
          Processing: {worker.currently_processing} · Since start: {worker.processed_since_start.toLocaleString()}
        </div>
      )}
    </div>
  );
}

function SkeletonRow({ cols }: { cols: number }) {
  return (
    <tr>
      {Array.from({ length: cols }).map((_, i) => (
        <td key={i} style={{ padding: '12px 14px' }}>
          <div style={{
            height: 13, borderRadius: 'var(--radius-sm)',
            background: 'var(--bg-tertiary)',
            width: i === 0 ? '55%' : i % 3 === 0 ? '80%' : '65%',
            animation: 'qShimmer 1.5s infinite',
          }} />
        </td>
      ))}
    </tr>
  );
}

// ── Drawer ───────────────────────────────────────────────────────────────────

function DrawerField({ label, children }: { label: string; children: string | React.ReactElement | null | undefined }) {
  return (
    <div style={{ marginBottom: 14 }}>
      <div style={{ fontSize: '0.66rem', color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.05em', marginBottom: 4 }}>
        {label}
      </div>
      <div style={{ fontSize: '0.8rem', color: 'var(--text-primary)', wordBreak: 'break-all' }}>
        {children ?? '—'}
      </div>
    </div>
  );
}

function DrawerSection({ title }: { title: string }) {
  return (
    <div style={{ fontSize: '0.8rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', marginBottom: 12, marginTop: 4, paddingTop: 16, borderTop: '1px solid var(--border-subtle)' }}>
      {title}
    </div>
  );
}

function QueueDrawer({
  item,
  onClose,
  onCancel,
}: {
  item: QueueItem;
  onClose: () => void;
  onCancel: (id: string) => Promise<void>;
}) {
  const [cancelling, setCancelling] = useState(false);

  useEffect(() => {
    const handler = (e: KeyboardEvent) => { if (e.key === 'Escape') onClose(); };
    window.addEventListener('keydown', handler);
    return () => window.removeEventListener('keydown', handler);
  }, [onClose]);

  const handleCancel = async () => {
    setCancelling(true);
    try { await onCancel(item.id); onClose(); }
    finally { setCancelling(false); }
  };

  const currentStepIdx =
    item.status === 'pending'    ? 0 :
    item.status === 'processing' ? 1 : 2;

  const isDone    = item.status === 'completed';
  const isFailed  = item.status === 'failed';
  const isCancelled = item.status === 'cancelled';
  const doneLabel = isFailed ? 'Failed' : isCancelled ? 'Cancelled' : 'Completed';
  const doneColor =
    isDone     ? 'var(--success)' :
    isFailed   ? 'var(--error)'   : 'var(--text-tertiary)';

  const steps = [
    { label: 'Queued',     time: item.created_at,   color: 'var(--success)' },
    { label: 'Processing', time: item.started_at,   color: 'var(--success)' },
    { label: doneLabel,    time: item.completed_at, color: doneColor },
  ];

  const hasPayload = item.payload && Object.keys(item.payload).length > 0;

  return (
    <>
      <div
        onClick={onClose}
        style={{ position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.45)', zIndex: 100 }}
      />
      <div style={{
        position: 'fixed', top: 0, right: 0, bottom: 0,
        width: 'min(560px, 100vw)',
        background: 'var(--bg-surface)',
        borderLeft: '1px solid var(--border-subtle)',
        zIndex: 101, overflow: 'auto',
        padding: '24px clamp(16px, 3vw, 28px) 40px',
        boxShadow: 'var(--shadow-xl)',
        animation: 'qSlideIn 0.2s ease',
      }}>
        {/* Header */}
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', marginBottom: 16 }}>
          <div>
            <div style={{ fontSize: '0.95rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', marginBottom: 4 }}>
              Queue Item Detail
            </div>
            <code style={{ fontSize: '0.7rem', color: 'var(--text-tertiary)' }}>{item.id}</code>
          </div>
          <button onClick={onClose} style={{
            background: 'transparent', border: 'none', cursor: 'pointer',
            fontSize: '1.1rem', color: 'var(--text-tertiary)',
            padding: '4px 8px', borderRadius: 'var(--radius-md)',
          }}>✕</button>
        </div>

        {/* Badges row */}
        <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap', marginBottom: 20 }}>
          <StatusPill status={item.status} />
          <SourceBadge source={item.source} />
          <ProviderBadge provider={item.provider} />
          <span style={{ fontSize: '0.68rem', padding: '2px 8px', borderRadius: 'var(--radius-full)', background: 'var(--bg-tertiary)', color: 'var(--text-secondary)' }}>
            {CHANNEL_LABELS[item.channel] ?? item.channel}
          </span>
        </div>

        {/* Status Timeline */}
        <div style={{ marginBottom: 20, padding: '16px', borderRadius: 'var(--radius-lg)', background: 'var(--bg-secondary)', border: '1px solid var(--border-default)' }}>
          <div style={{ fontSize: '0.68rem', color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.05em', marginBottom: 14 }}>
            Status Timeline
          </div>
          <div style={{ display: 'flex', alignItems: 'flex-start' }}>
            {steps.map((step, idx) => (
              <div key={idx} style={{ display: 'flex', alignItems: 'center', flex: idx < steps.length - 1 ? 1 : 'none' }}>
                <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 6 }}>
                  <div style={{
                    width: 28, height: 28, borderRadius: '50%',
                    display: 'flex', alignItems: 'center', justifyContent: 'center',
                    background: idx <= currentStepIdx ? (idx === 2 ? step.color : 'var(--success)') : 'var(--bg-tertiary)',
                    border: `2px solid ${idx <= currentStepIdx ? (idx === 2 ? step.color : 'var(--success)') : 'var(--border-default)'}`,
                    fontSize: '0.65rem', color: idx <= currentStepIdx ? 'white' : 'var(--text-tertiary)',
                    fontWeight: 'var(--font-bold)',
                  }}>
                    {idx + 1}
                  </div>
                  <div style={{ fontSize: '0.62rem', fontWeight: 'var(--font-medium)', color: idx <= currentStepIdx ? 'var(--text-primary)' : 'var(--text-tertiary)', whiteSpace: 'nowrap' }}>
                    {step.label}
                  </div>
                  <div style={{ fontSize: '0.6rem', color: 'var(--text-tertiary)', whiteSpace: 'nowrap', textAlign: 'center' }}>
                    {step.time ? new Date(step.time).toLocaleTimeString() : '—'}
                  </div>
                </div>
                {idx < steps.length - 1 && (
                  <div style={{ flex: 1, height: 2, background: idx < currentStepIdx ? 'var(--success)' : 'var(--border-default)', margin: '0 6px', marginBottom: 36 }} />
                )}
              </div>
            ))}
          </div>
        </div>

        {/* Attempts */}
        <div style={{ marginBottom: 20, padding: '12px 16px', borderRadius: 'var(--radius-lg)', background: 'var(--bg-secondary)', border: '1px solid var(--border-default)' }}>
          <div style={{ fontSize: '0.68rem', color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.05em', marginBottom: 8 }}>Attempts</div>
          <div style={{ display: 'flex', alignItems: 'center', gap: 10, marginBottom: item.last_error ? 10 : 0 }}>
            <AttemptBadge attempts={item.attempts} maxAttempts={item.max_attempts} />
            <span style={{ fontSize: '0.72rem', color: 'var(--text-tertiary)' }}>attempts used</span>
          </div>
          {item.last_error && (
            <div style={{ fontSize: '0.74rem', color: 'var(--error)', background: 'var(--error-subtle)', padding: '8px 10px', borderRadius: 'var(--radius-md)' }}>
              <strong>Last error:</strong> {item.last_error}
            </div>
          )}
        </div>

        {/* Recipient */}
        <DrawerSection title="Recipient" />
        <DrawerField label="Recipient ID">{item.recipient_id}</DrawerField>
        <DrawerField label="Recipient Ref">{item.recipient_ref}</DrawerField>

        {/* Content */}
        <DrawerSection title="Content" />
        <DrawerField label="Subject">{item.subject || null}</DrawerField>
        <div style={{ marginBottom: 14 }}>
          <div style={{ fontSize: '0.66rem', color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.05em', marginBottom: 4 }}>Body</div>
          <div style={{ fontSize: '0.78rem', color: 'var(--text-primary)', whiteSpace: 'pre-wrap', background: 'var(--bg-secondary)', padding: '10px 12px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', maxHeight: 160, overflow: 'auto' }}>
            {item.body || '—'}
          </div>
        </div>

        {/* Template */}
        {(item.template_name || item.template_id) && (
          <>
            <DrawerSection title="Template" />
            <DrawerField label="Template Name">{item.template_name || null}</DrawerField>
            {item.template_slug && (
              <DrawerField label="Template Slug"><code>{item.template_slug}</code></DrawerField>
            )}
            {item.template_id && (
              <DrawerField label="Template ID"><code style={{ fontSize: '0.7rem' }}>{item.template_id}</code></DrawerField>
            )}
          </>
        )}

        {/* Source */}
        <DrawerSection title="Source" />
        <DrawerField label="Source"><SourceBadge source={item.source} /></DrawerField>
        {item.event_key && <DrawerField label="Event Key"><code>{item.event_key}</code></DrawerField>}
        {item.event_id && <DrawerField label="Event ID"><code style={{ fontSize: '0.7rem' }}>{item.event_id}</code></DrawerField>}
        {item.schedule_id && <DrawerField label="Schedule ID"><code style={{ fontSize: '0.7rem' }}>{item.schedule_id}</code></DrawerField>}
        {item.broadcast_id && <DrawerField label="Broadcast ID"><code style={{ fontSize: '0.7rem' }}>{item.broadcast_id}</code></DrawerField>}

        {/* Provider */}
        <DrawerSection title="Provider" />
        <DrawerField label="Provider"><ProviderBadge provider={item.provider} /></DrawerField>
        {item.provider_response && (
          <DrawerField label="Provider Response">
            <code style={{ fontSize: '0.7rem', wordBreak: 'break-all' }}>{item.provider_response}</code>
          </DrawerField>
        )}
        {item.worker_id && (
          <DrawerField label="Worker ID"><code style={{ fontSize: '0.7rem' }}>{item.worker_id}</code></DrawerField>
        )}
        {item.execution_time_ms > 0 && (
          <DrawerField label="Execution Time">{`${item.execution_time_ms}ms`}</DrawerField>
        )}

        {/* Timing */}
        <DrawerSection title="Timing" />
        <DrawerField label="Created At">{fmtTime(item.created_at)}</DrawerField>
        <DrawerField label="Started At">{fmtTime(item.started_at)}</DrawerField>
        <DrawerField label="Completed At">{fmtTime(item.completed_at)}</DrawerField>
        <DrawerField label="Duration">{formatDuration(item.started_at, item.completed_at)}</DrawerField>
        {item.scheduled_for && <DrawerField label="Scheduled For">{fmtTime(item.scheduled_for)}</DrawerField>}
        <DrawerField label="Next Attempt At">{fmtTime(item.next_attempt_at)}</DrawerField>
        {item.retry_delay_secs > 0 && (
          <DrawerField label="Retry Delay">{`${item.retry_delay_secs}s`}</DrawerField>
        )}

        {/* Payload */}
        {hasPayload && (
          <>
            <DrawerSection title="Payload" />
            <pre style={{
              fontSize: '0.72rem', color: 'var(--text-secondary)',
              background: 'var(--bg-secondary)', border: '1px solid var(--border-default)',
              borderRadius: 'var(--radius-md)', padding: '12px',
              overflow: 'auto', maxHeight: 220, fontFamily: 'monospace',
              whiteSpace: 'pre', marginBottom: 16,
            }}>
              {JSON.stringify(item.payload, null, 2)}
            </pre>
          </>
        )}

        {/* Actions */}
        {(item.status === 'pending' || item.status === 'processing') && (
          <div style={{ paddingTop: 20, borderTop: '1px solid var(--border-subtle)' }}>
            <button
              onClick={handleCancel}
              disabled={cancelling}
              style={{
                width: '100%', padding: '10px',
                borderRadius: 'var(--radius-md)',
                border: '1px solid var(--error)', background: 'var(--error-subtle)',
                color: 'var(--error)', fontSize: '0.82rem',
                cursor: cancelling ? 'wait' : 'pointer',
                fontWeight: 'var(--font-semibold)', opacity: cancelling ? 0.6 : 1,
              }}
            >
              {cancelling ? 'Cancelling…' : 'Cancel Queue Item'}
            </button>
          </div>
        )}
        {item.status === 'failed' && (
          <div style={{ paddingTop: 20, borderTop: '1px solid var(--border-subtle)' }}>
            <div style={{ fontSize: '0.75rem', color: 'var(--text-tertiary)', textAlign: 'center', padding: '12px', background: 'var(--bg-secondary)', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)' }}>
              To retry this item, re-trigger the source event or contact your system administrator.
            </div>
          </div>
        )}
      </div>
    </>
  );
}

// ── Main Component ───────────────────────────────────────────────────────────

export default function NotificationQueue() {
  const { id: projectId } = useParams<{ id: string }>();
  const base = `/projects/${projectId}/notifications`;

  // ── data state
  const [items,  setItems]  = useState<QueueItem[]>([]);
  const [total,  setTotal]  = useState(0);
  const [stats,  setStats]  = useState<QueueStatistics | null>(null);
  const [worker, setWorker] = useState<WorkerStatus | null>(null);

  // ── filter state
  const [statusFilter,  setStatusFilter]  = useState('');
  const [channelFilter, setChannelFilter] = useState('');
  const [sourceFilter,  setSourceFilter]  = useState('');
  const [searchInput,   setSearchInput]   = useState('');
  const [search,        setSearch]        = useState('');
  const [dateFrom,      setDateFrom]      = useState('');
  const [dateTo,        setDateTo]        = useState('');
  const [sortBy,        setSortBy]        = useState('created_at');
  const [sortDir,       setSortDir]       = useState<'asc' | 'desc'>('desc');
  const [limit,         setLimit]         = useState(25);
  const [offset,        setOffset]        = useState(0);

  // ── ui state
  const [loading,      setLoading]      = useState(true);
  const [error,        setError]        = useState('');
  const [autoRefresh,  setAutoRefresh]  = useState(false);
  const [selectedItem, setSelectedItem] = useState<QueueItem | null>(null);
  const [toast,        setToast]        = useState('');

  const searchTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const intervalRef = useRef<ReturnType<typeof setInterval> | null>(null);

  // ── toast
  const showToast = useCallback((msg: string) => {
    setToast(msg);
    setTimeout(() => setToast(''), 3200);
  }, []);

  // ── loaders
  const loadItems = useCallback(() => {
    if (!projectId) return;
    setLoading(true);
    const params: Record<string, string | number> = { limit, offset, sort_by: sortBy, sort_dir: sortDir };
    if (statusFilter)  params.status   = statusFilter;
    if (channelFilter) params.channel  = channelFilter;
    if (sourceFilter)  params.source   = sourceFilter;
    if (search)        params.search   = search;
    if (dateFrom)      params.date_from = dateFrom;
    if (dateTo)        params.date_to   = dateTo;

    api.get<{ success: boolean; data: QueueListResponse }>(`${base}/queue`, { params })
      .then((r) => {
        const d = r.data.data;
        setItems(d?.items ?? []);
        setTotal(d?.total ?? 0);
        setError('');
      })
      .catch(() => setError('Failed to load queue items'))
      .finally(() => setLoading(false));
  }, [projectId, base, statusFilter, channelFilter, sourceFilter, search, dateFrom, dateTo, sortBy, sortDir, limit, offset]);

  const loadStats = useCallback(() => {
    if (!projectId) return;
    api.get<{ success: boolean; data: QueueStatistics }>(`${base}/queue/statistics`)
      .then((r) => setStats(r.data.data))
      .catch(() => {/* non-critical */});
  }, [projectId, base]);

  const loadWorker = useCallback(() => {
    if (!projectId) return;
    api.get<{ success: boolean; data: WorkerStatus }>(`${base}/queue/worker`)
      .then((r) => setWorker(r.data.data))
      .catch(() => {/* non-critical */});
  }, [projectId, base]);

  const refreshAll = useCallback(() => {
    loadItems();
    loadStats();
    loadWorker();
  }, [loadItems, loadStats, loadWorker]);

  // ── initial load
  useEffect(() => { refreshAll(); }, [refreshAll]);

  // ── auto-refresh (paused while drawer is open)
  useEffect(() => {
    if (intervalRef.current) clearInterval(intervalRef.current);
    if (autoRefresh && !selectedItem) {
      intervalRef.current = setInterval(refreshAll, 5000);
    }
    return () => { if (intervalRef.current) clearInterval(intervalRef.current); };
  }, [autoRefresh, selectedItem, refreshAll]);

  // ── search debounce
  useEffect(() => {
    if (searchTimer.current) clearTimeout(searchTimer.current);
    searchTimer.current = setTimeout(() => { setSearch(searchInput); setOffset(0); }, 300);
    return () => { if (searchTimer.current) clearTimeout(searchTimer.current); };
  }, [searchInput]);

  // ── cancel
  const handleCancel = useCallback(async (id: string) => {
    await api.delete(`${base}/queue/${id}`);
    showToast('Queue item cancelled');
    refreshAll();
  }, [base, showToast, refreshAll]);

  // ── sort
  const handleSort = (col: string) => {
    if (!SORTABLE.has(col)) return;
    if (sortBy === col) setSortDir(d => d === 'asc' ? 'desc' : 'asc');
    else { setSortBy(col); setSortDir('desc'); }
    setOffset(0);
  };

  const sortIcon = (col: string) => sortBy === col ? (sortDir === 'asc' ? ' ▲' : ' ▼') : '';

  // ── stat card click (toggle filter)
  const handleStatClick = (key: string) => {
    setStatusFilter(prev => prev === key ? '' : key);
    setOffset(0);
  };

  const totalPages  = Math.max(1, Math.ceil(total / limit));
  const currentPage = Math.floor(offset / limit) + 1;

  const statCards = stats ? ([
    { key: 'pending',    label: 'Pending',    value: stats.pending,    color: 'var(--warning)' },
    { key: 'processing', label: 'Processing', value: stats.processing, color: 'var(--accent)' },
    { key: 'completed',  label: 'Completed',  value: stats.completed,  color: 'var(--success)' },
    { key: 'failed',     label: 'Failed',     value: stats.failed,     color: 'var(--error)' },
    { key: 'cancelled',  label: 'Cancelled',  value: stats.cancelled,  color: 'var(--text-tertiary)' },
  ] as const) : [];

  const columns = [
    { key: 'channel',      label: 'Channel' },
    { key: 'recipient',    label: 'Recipient' },
    { key: 'status',       label: 'Status' },
    { key: 'provider',     label: 'Provider' },
    { key: 'source',       label: 'Source' },
    { key: 'template',     label: 'Template' },
    { key: 'attempts',     label: 'Attempts' },
    { key: 'created_at',   label: 'Created At' },
    { key: 'started_at',   label: 'Started' },
    { key: 'completed_at', label: 'Completed' },
    { key: 'duration',     label: 'Duration' },
    { key: 'last_error',   label: 'Last Error' },
  ];

  // ── render
  return (
    <div style={{ padding: 'clamp(16px, 3vw, 32px)', paddingBottom: 64, maxWidth: 1360 }}>

      {/* keyframes */}
      <style>{`
        @keyframes qShimmer { 0%,100%{opacity:.35} 50%{opacity:.85} }
        @keyframes qPulse   { 0%,100%{opacity:1}  50%{opacity:.35} }
        @keyframes qSlideIn { from{transform:translateX(100%)} to{transform:translateX(0)} }
        .qrow:hover { background: var(--bg-secondary) !important; }
      `}</style>

      {/* Toast */}
      {toast && (
        <div style={{
          position: 'fixed', bottom: 24, right: 24, zIndex: 200,
          padding: '12px 20px', borderRadius: 'var(--radius-lg)',
          background: 'var(--bg-secondary)', border: '1px solid var(--border-default)',
          color: 'var(--text-primary)', fontSize: '0.82rem',
          boxShadow: '0 4px 24px rgba(0,0,0,0.22)',
        }}>
          {toast}
        </div>
      )}

      {/* Header */}
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', marginBottom: 24, gap: 16, flexWrap: 'wrap' }}>
        <div>
          <h2 style={{ margin: 0, fontSize: '1.2rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
            Notification Queue
          </h2>
          <p style={{ margin: '4px 0 0', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>
            Async delivery queue with retry tracking. Failed items are retried automatically.
          </p>
        </div>
        <div style={{ display: 'flex', gap: 8, alignItems: 'flex-start', flexWrap: 'wrap' }}>
          <WorkerBadge worker={worker} />
          <button
            onClick={() => setAutoRefresh(prev => !prev)}
            style={{
              padding: '7px 13px', borderRadius: 'var(--radius-md)',
              border: `1px solid ${autoRefresh ? 'var(--success)' : 'var(--border-default)'}`,
              background: autoRefresh ? 'rgba(34,197,94,0.10)' : 'transparent',
              color: autoRefresh ? 'var(--success)' : 'var(--text-secondary)',
              fontSize: '0.75rem', cursor: 'pointer', fontWeight: 'var(--font-medium)',
              whiteSpace: 'nowrap',
            }}
          >
            Auto Refresh: {autoRefresh ? 'ON' : 'OFF'}
          </button>
          <button
            disabled={loading || !!error || !items.length}
            onClick={() => downloadQueuePage(items)}
            style={{
              padding: '7px 13px', borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-default)',
              background: 'transparent', color: 'var(--text-secondary)',
              fontSize: '0.75rem', cursor: 'pointer',
            }}
          >
            Export page CSV
          </button>
          <button
            onClick={refreshAll}
            style={{
              padding: '7px 13px', borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-default)',
              background: 'transparent', color: 'var(--text-secondary)',
              fontSize: '0.75rem', cursor: 'pointer',
            }}
          >
            ↻ Refresh
          </button>
        </div>
      </div>

      {/* Stats bar */}
      {stats && (
        <div style={{ display: 'flex', gap: 10, marginBottom: 24, flexWrap: 'wrap' }}>
          {statCards.map(s => (
            <StatCard
              key={s.key}
              label={s.label}
              value={s.value}
              color={s.color}
              active={statusFilter === s.key}
              onClick={() => handleStatClick(s.key)}
            />
          ))}
        </div>
      )}

      {/* Filters */}
      <div style={{ display: 'flex', gap: 10, marginBottom: 14, flexWrap: 'wrap', alignItems: 'center' }}>
        <input
          type="text"
          placeholder="Search subject, body, recipient…"
          value={searchInput}
          onChange={e => setSearchInput(e.target.value)}
          style={{
            flex: '1 1 180px', minWidth: 160, maxWidth: 280,
            padding: '7px 12px', borderRadius: 'var(--radius-md)',
            border: '1px solid var(--border-default)',
            background: 'var(--bg-secondary)', color: 'var(--text-primary)',
            fontSize: '0.8rem', outline: 'none',
          }}
        />
        <select
          value={statusFilter}
          onChange={e => { setStatusFilter(e.target.value); setOffset(0); }}
          style={{ padding: '7px 10px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'var(--bg-secondary)', color: 'var(--text-primary)', fontSize: '0.8rem', cursor: 'pointer' }}
        >
          <option value="">All Status</option>
          {['pending','processing','completed','failed','cancelled'].map(s => (
            <option key={s} value={s}>{s}</option>
          ))}
        </select>
        <select
          value={sourceFilter}
          onChange={e => { setSourceFilter(e.target.value); setOffset(0); }}
          style={{ padding: '7px 10px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'var(--bg-secondary)', color: 'var(--text-primary)', fontSize: '0.8rem', cursor: 'pointer' }}
        >
          <option value="">All Sources</option>
          {['manual','broadcast','event','schedule','sdk','api','system'].map(s => (
            <option key={s} value={s}>{s}</option>
          ))}
        </select>
        <input
          type="date" value={dateFrom}
          onChange={e => { setDateFrom(e.target.value); setOffset(0); }}
          style={{ padding: '7px 10px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'var(--bg-secondary)', color: 'var(--text-primary)', fontSize: '0.78rem', cursor: 'pointer' }}
        />
        <span style={{ fontSize: '0.75rem', color: 'var(--text-tertiary)' }}>to</span>
        <input
          type="date" value={dateTo}
          onChange={e => { setDateTo(e.target.value); setOffset(0); }}
          style={{ padding: '7px 10px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'var(--bg-secondary)', color: 'var(--text-primary)', fontSize: '0.78rem', cursor: 'pointer' }}
        />
      </div>

      {/* Channel pills */}
      <div style={{ display: 'flex', gap: 6, marginBottom: 16, flexWrap: 'wrap' }}>
        {(['', 'push', 'email', 'sms', 'inapp'] as const).map(ch => (
          <button
            key={ch}
            onClick={() => { setChannelFilter(ch); setOffset(0); }}
            style={{
              padding: '5px 12px', borderRadius: 'var(--radius-full)',
              border: `1px solid ${channelFilter === ch ? 'var(--accent)' : 'var(--border-default)'}`,
              background: channelFilter === ch ? 'var(--accent-subtle)' : 'transparent',
              color: channelFilter === ch ? 'var(--accent)' : 'var(--text-secondary)',
              fontSize: '0.75rem', cursor: 'pointer',
            }}
          >
            {ch === '' ? 'All Channels' : CHANNEL_LABELS[ch]}
          </button>
        ))}
      </div>

      {error && (
        <div style={{ marginBottom: 16, padding: '10px 14px', borderRadius: 'var(--radius-md)', background: 'var(--error-subtle)', color: 'var(--error)', fontSize: 'var(--text-sm)' }}>
          {error}
        </div>
      )}

      {/* Table */}
      <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', overflow: 'hidden' }}>
        <div style={{ overflowX: 'auto' }}>
          <table style={{ width: '100%', borderCollapse: 'collapse', minWidth: 1060 }}>
            <thead>
              <tr style={{ background: 'var(--bg-secondary)', borderBottom: '1px solid var(--border-default)' }}>
                {columns.map(col => (
                  <th
                    key={col.key}
                    onClick={() => handleSort(col.key)}
                    style={{
                      padding: '10px 14px', textAlign: 'left',
                      fontSize: '0.67rem', fontWeight: 'var(--font-semibold)',
                      color: sortBy === col.key ? 'var(--accent)' : 'var(--text-tertiary)',
                      textTransform: 'uppercase', letterSpacing: '0.05em',
                      whiteSpace: 'nowrap',
                      cursor: SORTABLE.has(col.key) ? 'pointer' : 'default',
                      userSelect: 'none',
                    }}
                  >
                    {col.label}{sortIcon(col.key)}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {loading ? (
                Array.from({ length: 8 }).map((_, i) => <SkeletonRow key={i} cols={columns.length} />)
              ) : items.length === 0 ? (
                <tr>
                  <td colSpan={columns.length} style={{ padding: '52px 0', textAlign: 'center', color: 'var(--text-tertiary)', fontSize: 'var(--text-sm)' }}>
                    No queue items match your filters.
                  </td>
                </tr>
              ) : (
                items.map((item, i) => (
                  <tr
                    key={item.id}
                    className="qrow"
                    onClick={() => setSelectedItem(item)}
                    style={{
                      borderBottom: i < items.length - 1 ? '1px solid var(--border-subtle)' : 'none',
                      cursor: 'pointer',
                      transition: 'background 0.1s',
                    }}
                  >
                    {/* Channel */}
                    <td style={{ padding: '10px 14px', whiteSpace: 'nowrap' }}>
                      <span style={{ fontSize: '0.7rem', padding: '2px 8px', borderRadius: 'var(--radius-full)', background: 'var(--bg-tertiary)', color: 'var(--text-secondary)' }}>
                        {CHANNEL_LABELS[item.channel] ?? item.channel}
                      </span>
                    </td>

                    {/* Recipient */}
                    <td style={{ padding: '10px 14px', maxWidth: 130 }}>
                      <div style={{ fontSize: '0.75rem', color: 'var(--text-secondary)', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}
                        title={item.recipient_ref || item.recipient_id}>
                        {trunc(item.recipient_ref || item.recipient_id, 22)}
                      </div>
                    </td>

                    {/* Status */}
                    <td style={{ padding: '10px 14px', whiteSpace: 'nowrap' }}>
                      <StatusPill status={item.status} />
                    </td>

                    {/* Provider */}
                    <td style={{ padding: '10px 14px', whiteSpace: 'nowrap' }}>
                      <ProviderBadge provider={item.provider} />
                    </td>

                    {/* Source */}
                    <td style={{ padding: '10px 14px', whiteSpace: 'nowrap' }}>
                      <SourceBadge source={item.source} />
                    </td>

                    {/* Template */}
                    <td style={{ padding: '10px 14px', maxWidth: 140 }}>
                      {item.template_name ? (
                        <div>
                          <div style={{ fontSize: '0.75rem', color: 'var(--text-primary)', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}
                            title={item.template_name}>
                            {trunc(item.template_name, 20)}
                          </div>
                          {item.template_slug && (
                            <div style={{ fontSize: '0.64rem', color: 'var(--text-tertiary)', fontFamily: 'monospace', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}
                              title={item.template_slug}>
                              {trunc(item.template_slug, 22)}
                            </div>
                          )}
                        </div>
                      ) : (
                        <span style={{ fontSize: '0.75rem', color: 'var(--text-tertiary)', opacity: 0.5 }}>—</span>
                      )}
                    </td>

                    {/* Attempts */}
                    <td style={{ padding: '10px 14px', whiteSpace: 'nowrap' }}>
                      <AttemptBadge attempts={item.attempts} maxAttempts={item.max_attempts} />
                    </td>

                    {/* Created At */}
                    <td style={{ padding: '10px 14px', fontSize: '0.7rem', color: 'var(--text-tertiary)', whiteSpace: 'nowrap' }}>
                      {fmtTime(item.created_at)}
                    </td>

                    {/* Started At */}
                    <td style={{ padding: '10px 14px', fontSize: '0.7rem', color: 'var(--text-tertiary)', whiteSpace: 'nowrap' }}>
                      {item.started_at ? fmtTime(item.started_at) : <span style={{ opacity: 0.4 }}>—</span>}
                    </td>

                    {/* Completed At */}
                    <td style={{ padding: '10px 14px', fontSize: '0.7rem', color: 'var(--text-tertiary)', whiteSpace: 'nowrap' }}>
                      {item.completed_at ? fmtTime(item.completed_at) : <span style={{ opacity: 0.4 }}>—</span>}
                    </td>

                    {/* Duration */}
                    <td style={{ padding: '10px 14px', fontSize: '0.74rem', color: 'var(--text-secondary)', whiteSpace: 'nowrap', fontFamily: 'monospace' }}>
                      {formatDuration(item.started_at, item.completed_at)}
                    </td>

                    {/* Last Error */}
                    <td style={{ padding: '10px 14px', maxWidth: 180 }}>
                      {item.last_error ? (
                        <div style={{ fontSize: '0.7rem', color: 'var(--error)', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}
                          title={item.last_error}>
                          {trunc(item.last_error, 60)}
                        </div>
                      ) : (
                        <span style={{ fontSize: '0.7rem', color: 'var(--text-tertiary)', opacity: 0.4 }}>—</span>
                      )}
                    </td>
                  </tr>
                ))
              )}
            </tbody>
          </table>
        </div>

        {/* Pagination */}
        <div style={{
          padding: '10px 16px',
          borderTop: '1px solid var(--border-default)',
          display: 'flex', gap: 10, justifyContent: 'space-between', alignItems: 'center',
          background: 'var(--bg-secondary)', flexWrap: 'wrap',
        }}>
          <div style={{ display: 'flex', gap: 6, alignItems: 'center' }}>
            <span style={{ fontSize: '0.72rem', color: 'var(--text-tertiary)' }}>Rows:</span>
            {PAGE_SIZES.map(size => (
              <button
                key={size}
                onClick={() => { setLimit(size); setOffset(0); }}
                style={{
                  padding: '3px 8px', borderRadius: 'var(--radius-md)',
                  border: `1px solid ${limit === size ? 'var(--accent)' : 'var(--border-default)'}`,
                  background: limit === size ? 'var(--accent-subtle)' : 'transparent',
                  color: limit === size ? 'var(--accent)' : 'var(--text-secondary)',
                  fontSize: '0.72rem', cursor: 'pointer',
                }}
              >
                {size}
              </button>
            ))}
          </div>
          <div style={{ display: 'flex', gap: 10, alignItems: 'center' }}>
            <span style={{ fontSize: '0.75rem', color: 'var(--text-tertiary)' }}>
              Page {currentPage} of {totalPages} ({total.toLocaleString()} items)
            </span>
            <button
              onClick={() => setOffset(Math.max(0, offset - limit))}
              disabled={offset === 0}
              style={{
                padding: '4px 12px', borderRadius: 'var(--radius-md)',
                border: '1px solid var(--border-default)',
                background: 'transparent', color: 'var(--text-secondary)',
                fontSize: '0.75rem', cursor: 'pointer', opacity: offset === 0 ? 0.35 : 1,
              }}
            >
              ← Prev
            </button>
            <button
              onClick={() => setOffset(offset + limit)}
              disabled={offset + limit >= total}
              style={{
                padding: '4px 12px', borderRadius: 'var(--radius-md)',
                border: '1px solid var(--border-default)',
                background: 'transparent', color: 'var(--text-secondary)',
                fontSize: '0.75rem', cursor: 'pointer', opacity: offset + limit >= total ? 0.35 : 1,
              }}
            >
              Next →
            </button>
          </div>
        </div>
      </div>

      {/* Detail Drawer */}
      {selectedItem && (
        <QueueDrawer
          item={selectedItem}
          onClose={() => setSelectedItem(null)}
          onCancel={handleCancel}
        />
      )}
    </div>
  );
}
