import { useEffect, useState, useCallback } from 'react';
import { useParams } from 'react-router-dom';
import {
  getAnalytics,
  type AnalyticsSummary,
  type ChannelSummary,
  type DailyAnalytics,
} from '../../../services/notification.service';

// ── Constants ─────────────────────────────────────────────────────────────────

const DAYS_OPTIONS = [
  { label: 'Today',      value: 1 },
  { label: '7 Days',     value: 7 },
  { label: '30 Days',    value: 30 },
  { label: '90 Days',    value: 90 },
  { label: '1 Year',     value: 365 },
];

const CHANNEL_OPTIONS = [
  { label: 'All Channels', value: '' },
  { label: 'Email',        value: 'email' },
  { label: 'Push',         value: 'push' },
  { label: 'SMS',          value: 'sms' },
  { label: 'In-App',       value: 'inapp' },
];

const CHANNEL_COLORS: Record<string, string> = {
  email: '#f59e0b',
  push:  '#3b82f6',
  sms:   '#10b981',
  inapp: '#8b5cf6',
};

const CHANNEL_LABELS: Record<string, string> = {
  email: 'Email',
  push:  'Push',
  sms:   'SMS',
  inapp: 'In-App',
};

const CATEGORY_LABELS: Record<string, string> = {
  marketing:      'Marketing',
  security:       'Security',
  authentication: 'Authentication',
  payments:       'Payments',
  orders:         'Orders',
  bookings:       'Bookings',
  transactional:  'Transactional',
  account:        'Account',
  reminders:      'Reminders',
  system:         'System',
  other:          'Other',
};

const FAILURE_LABELS: Record<string, string> = {
  provider_error:           'Provider Error',
  channel_disabled:         'Channel Disabled',
  channel_not_configured:   'Channel Not Configured',
  template_not_found:       'Template Not Found',
  invalid_token:            'Invalid Token',
  no_device:                'No Device',
  quiet_hours:              'Quiet Hours',
  render_error:             'Render Error',
  user_preference_disabled: 'User Preference',
};

// ── Helpers ───────────────────────────────────────────────────────────────────

function fmt(n: number | undefined): string {
  if (n === undefined || n === null) return '—';
  return n.toLocaleString();
}

function pct(n: number | undefined): string {
  if (n === undefined || n === null) return '—';
  const v = n > 1 ? n : n * 100;
  return v.toFixed(1) + '%';
}

function ms(n: number | undefined): string {
  if (!n) return '—';
  if (n < 1000) return `${Math.round(n)}ms`;
  return `${(n / 1000).toFixed(2)}s`;
}

function rateColor(r: number): string {
  const v = r > 1 ? r : r * 100;
  if (v >= 90) return '#10b981';
  if (v >= 70) return '#f59e0b';
  return '#ef4444';
}

function normalizeRate(r: number | undefined): number {
  if (r === undefined || r === null) return 0;
  return r > 1 ? r : r * 100;
}

function funnelPct(value: number, total: number): number {
  if (!total) return 0;
  return Math.round((value / total) * 100);
}

// ── Export helpers ────────────────────────────────────────────────────────────

function exportCSV(summary: AnalyticsSummary, days: number, channel: string) {
  const rows: string[][] = [
    ['Notification Engine Analytics Export'],
    [`Period: Last ${days} day${days !== 1 ? 's' : ''}`, channel ? `Channel: ${channel}` : 'All Channels'],
    [],
    ['OVERVIEW'],
    ['Metric', 'Value'],
    ['Total Sent',      String(summary.total_sent)],
    ['Total Delivered', String(summary.total_delivered)],
    ['Total Failed',    String(summary.total_failed)],
    ['Total Skipped',   String(summary.total_skipped ?? 0)],
    ['Delivery Rate',   pct(summary.delivery_rate)],
    ['Success Rate',    pct(summary.success_rate ?? summary.delivery_rate)],
    ['Avg Delivery',    ms(summary.average_delivery_time_ms)],
  ];

  if (summary.daily?.length) {
    rows.push([], ['DAILY'], ['Date', 'Channel', 'Sent', 'Delivered', 'Failed', 'Skipped', 'Delivery Rate']);
    summary.daily.forEach(d =>
      rows.push([d.date, d.channel, String(d.sent), String(d.delivered), String(d.failed), String(d.skipped ?? 0), pct(d.delivery_rate)])
    );
  }

  const csv = rows.map(r => r.map(c => `"${String(c).replace(/"/g, '""')}"`).join(',')).join('\n');
  const blob = new Blob([csv], { type: 'text/csv' });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = `analytics-${days}d-${Date.now()}.csv`;
  a.click();
  URL.revokeObjectURL(url);
}

// ── Sub-components ────────────────────────────────────────────────────────────

function SectionTitle({ title, subtitle }: { title: string; subtitle?: string }) {
  return (
    <div style={{ marginBottom: 14 }}>
      <div style={{ fontSize: '0.92rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>{title}</div>
      {subtitle && <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', marginTop: 2 }}>{subtitle}</div>}
    </div>
  );
}

function Card({ children, style }: { children: React.ReactNode; style?: React.CSSProperties }) {
  return (
    <div className="ss-card" style={{
      background: 'var(--bg-surface)',
      border: '1px solid var(--border-subtle)',
      borderRadius: 'var(--radius-lg)',
      padding: '18px 20px',
      ...style,
    }}>
      {children}
    </div>
  );
}

function KpiCard({ label, value, sub, color }: { label: string; value: string; sub?: string; color?: string }) {
  return (
    <Card>
      <div style={{ fontSize: '1.6rem', fontWeight: 'var(--font-bold)', color: color ?? 'var(--text-primary)', lineHeight: 1.1 }}>{value}</div>
      <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', marginTop: 6 }}>{label}</div>
      {sub && <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', marginTop: 2 }}>{sub}</div>}
    </Card>
  );
}

function ProgressBar({ value, color, max = 100 }: { value: number; color?: string; max?: number }) {
  const pctVal = max > 0 ? Math.min(100, (value / max) * 100) : 0;
  return (
    <div style={{ height: 6, background: 'var(--bg-tertiary)', borderRadius: 3, overflow: 'hidden' }}>
      <div style={{ height: '100%', width: `${pctVal}%`, background: color ?? 'var(--accent-primary)', borderRadius: 3, transition: 'width 0.4s ease' }} />
    </div>
  );
}

function ChannelCard({ channel, cs }: { channel: string; cs: ChannelSummary }) {
  const color = CHANNEL_COLORS[channel] ?? 'var(--accent-primary)';
  const drRaw = cs.delivery_rate ?? cs.rate;
  const dr = normalizeRate(drRaw);
  return (
    <Card>
      <div style={{ display: 'flex', alignItems: 'center', gap: 10, marginBottom: 14 }}>
        <span style={{ width: 10, height: 10, borderRadius: '50%', background: color, flexShrink: 0 }} />
        <span style={{ fontSize: '0.88rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
          {CHANNEL_LABELS[channel] ?? channel}
        </span>
        <span style={{
          marginLeft: 'auto', padding: '2px 10px', borderRadius: 99, fontSize: '0.7rem',
          fontWeight: 'var(--font-semibold)',
          background: `${color}20`, color,
        }}>
          {dr.toFixed(1)}%
        </span>
      </div>
      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 8, marginBottom: 12 }}>
        {[
          { l: 'Sent',      v: fmt(cs.sent),      c: 'var(--text-primary)' },
          { l: 'Delivered', v: fmt(cs.delivered),  c: '#10b981' },
          { l: 'Failed',    v: fmt(cs.failed),     c: '#ef4444' },
          { l: 'Skipped',   v: fmt(cs.skipped),    c: 'var(--text-tertiary)' },
        ].map(({ l, v, c }) => (
          <div key={l}>
            <div style={{ fontSize: '1rem', fontWeight: 'var(--font-semibold)', color: c }}>{v}</div>
            <div style={{ fontSize: '0.65rem', color: 'var(--text-tertiary)', marginTop: 1 }}>{l}</div>
          </div>
        ))}
      </div>
      <ProgressBar value={dr} color={color} />
      {cs.average_delivery_time_ms !== undefined && (
        <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', marginTop: 8 }}>
          Avg delivery: {ms(cs.average_delivery_time_ms)}
        </div>
      )}
    </Card>
  );
}

function MiniBarChart({ data, valueKey, dateKey, color, height = 80 }: {
  data: DailyAnalytics[];
  valueKey: keyof DailyAnalytics;
  dateKey?: keyof DailyAnalytics;
  color?: string;
  height?: number;
}) {
  const values = data.map(d => Number(d[valueKey] ?? 0));
  const maxVal = Math.max(...values, 1);
  return (
    <div style={{ display: 'flex', alignItems: 'flex-end', gap: 2, height, overflow: 'hidden' }}>
      {data.map((d, i) => {
        const v = Number(d[valueKey] ?? 0);
        const barH = Math.max(2, (v / maxVal) * height);
        return (
          <div
            key={i}
            title={`${(dateKey ? d[dateKey] : d.date) ?? d.date}: ${v}`}
            style={{
              flex: 1,
              height: barH,
              background: color ?? 'var(--accent-primary)',
              borderRadius: '2px 2px 0 0',
              opacity: 0.85,
            }}
          />
        );
      })}
    </div>
  );
}

// ── Main Component ────────────────────────────────────────────────────────────

export default function NotificationAnalytics() {
  const { id: projectId } = useParams<{ id: string }>();

  const [summary, setSummary]   = useState<AnalyticsSummary | null>(null);
  const [days, setDays]         = useState(30);
  const [channel, setChannel]   = useState('');
  const [loading, setLoading]   = useState(true);
  const [error, setError]       = useState('');

  const load = useCallback(() => {
    if (!projectId) return;
    setLoading(true);
    setError('');
    getAnalytics(projectId, { days, channel: channel || undefined })
      .then(r => setSummary(r.data.data ?? null))
      .catch(() => setError('Failed to load analytics. Please try again.'))
      .finally(() => setLoading(false));
  }, [projectId, days, channel]);

  useEffect(() => { load(); }, [load]);

  // Derived: aggregate daily data across channels for combined charts
  const dailyAgg = (() => {
    if (!summary?.daily?.length) return [];
    const map = new Map<string, { sent: number; delivered: number; failed: number; skipped: number }>();
    summary.daily.forEach(d => {
      const prev = map.get(d.date) ?? { sent: 0, delivered: 0, failed: 0, skipped: 0 };
      map.set(d.date, {
        sent:      prev.sent      + (d.sent      ?? 0),
        delivered: prev.delivered + (d.delivered ?? 0),
        failed:    prev.failed    + (d.failed    ?? 0),
        skipped:   prev.skipped   + (d.skipped   ?? 0),
      });
    });
    return Array.from(map.entries())
      .sort(([a], [b]) => a.localeCompare(b))
      .map(([date, vals]) => ({ date, channel: 'all', ...vals, opened: 0, delivery_rate: vals.sent ? (vals.delivered / vals.sent) * 100 : 0 }));
  })();

  // ── Render ──────────────────────────────────────────────────────────────────

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 32px)', paddingBottom: 80, maxWidth: 1360 }}>

      {/* Header */}
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', marginBottom: 24, flexWrap: 'wrap', gap: 14 }}>
        <div>
          <h2 style={{ margin: 0, fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', letterSpacing: '-0.02em' }}>
            Notification Analytics
          </h2>
          <p style={{ margin: '4px 0 0', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>
            Engine-wide delivery performance — single source of truth.
          </p>
        </div>

        {/* Export */}
        {summary && (
          <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
            <button
              type="button"
              onClick={() => exportCSV(summary, days, channel)}
              style={{
                padding: '6px 14px', borderRadius: 'var(--radius-md)',
                border: '1px solid var(--border-subtle)', background: 'var(--bg-surface)',
                color: 'var(--text-secondary)', fontSize: '0.75rem', cursor: 'pointer',
              }}
            >
              ↓ CSV
            </button>
            <button
              type="button"
              onClick={() => window.print()}
              style={{
                padding: '6px 14px', borderRadius: 'var(--radius-md)',
                border: '1px solid var(--border-subtle)', background: 'var(--bg-surface)',
                color: 'var(--text-secondary)', fontSize: '0.75rem', cursor: 'pointer',
              }}
            >
              ⎙ Print
            </button>
          </div>
        )}
      </div>

      {/* Filters */}
      <div style={{ display: 'flex', gap: 12, marginBottom: 28, flexWrap: 'wrap', alignItems: 'center' }}>
        {/* Days */}
        <div style={{ display: 'flex', gap: 4, flexWrap: 'wrap' }}>
          {DAYS_OPTIONS.map(opt => (
            <button
              key={opt.value}
              type="button"
              onClick={() => setDays(opt.value)}
              style={{
                padding: '5px 12px', borderRadius: 'var(--radius-full)',
                border: `1px solid ${days === opt.value ? 'var(--accent-primary)' : 'var(--border-subtle)'}`,
                background: days === opt.value ? 'var(--accent-surface)' : 'var(--bg-surface)',
                color: days === opt.value ? 'var(--accent-primary)' : 'var(--text-secondary)',
                fontSize: '0.75rem', fontWeight: days === opt.value ? 'var(--font-semibold)' : 'var(--font-medium)',
                cursor: 'pointer',
              }}
            >
              {opt.label}
            </button>
          ))}
        </div>
        {/* Channel */}
        <select
          aria-label="Filter notification analytics by channel"
          value={channel}
          onChange={e => setChannel(e.target.value)}
          style={{
            height: 32, padding: '0 10px', borderRadius: 'var(--radius-md)',
            border: '1px solid var(--border-control)',
            background: 'var(--bg-input)', color: 'var(--text-primary)',
            fontSize: '0.75rem', cursor: 'pointer',
          }}
        >
          {CHANNEL_OPTIONS.map(o => <option key={o.value} value={o.value}>{o.label}</option>)}
        </select>
      </div>

      {loading && (
        <div style={{ padding: '48px 0', textAlign: 'center', color: 'var(--text-tertiary)', fontSize: 'var(--text-sm)' }}>
          Loading analytics…
        </div>
      )}
      {error && (
        <div style={{
          padding: '14px 18px', borderRadius: 'var(--radius-md)',
          background: 'rgba(239,68,68,0.08)', border: '1px solid rgba(239,68,68,0.25)',
          color: 'var(--text-danger)', fontSize: 'var(--text-sm)', marginBottom: 20,
        }}>
          {error}
          <button onClick={load} style={{ marginLeft: 16, color: 'var(--accent-primary)', background: 'none', border: 'none', cursor: 'pointer', fontSize: 'var(--text-sm)' }}>
            Retry
          </button>
        </div>
      )}

      {summary && !loading && (
        <>

          {/* ── KPI Cards ─────────────────────────────────────────────────── */}
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(150px, 1fr))', gap: 12, marginBottom: 32 }}>
            <KpiCard label="Total Sent"          value={fmt(summary.total_sent)} />
            <KpiCard label="Delivered"           value={fmt(summary.total_delivered)}  color="#10b981" />
            <KpiCard label="Failed"              value={fmt(summary.total_failed)}     color="#ef4444" />
            <KpiCard label="Skipped"             value={fmt(summary.total_skipped ?? 0)} color="var(--text-tertiary)" />
            <KpiCard label="Delivery Rate"       value={pct(summary.delivery_rate)}    color={rateColor(summary.delivery_rate)} />
            <KpiCard label="Success Rate"        value={pct(summary.success_rate ?? summary.delivery_rate)} color={rateColor(summary.success_rate ?? summary.delivery_rate)} />
            <KpiCard label="Avg Delivery Time"   value={ms(summary.average_delivery_time_ms)} />
            <KpiCard label="Queue Size"          value={summary.queue_size !== undefined ? fmt(summary.queue_size) : '—'} />
            <KpiCard label="Active Channels"     value={summary.active_channels !== undefined ? String(summary.active_channels) : String(Object.keys(summary.by_channel ?? {}).length)} />
          </div>

          {/* ── Daily Charts ──────────────────────────────────────────────── */}
          {dailyAgg.length > 0 && (
            <div style={{ marginBottom: 32 }}>
              <SectionTitle title="Daily Trends" subtitle={`${dailyAgg.length} day${dailyAgg.length !== 1 ? 's' : ''} of data`} />
              <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(280px, 1fr))', gap: 14 }}>
                {[
                  { label: 'Daily Sent',          key: 'sent'      as const, color: 'var(--accent-primary)' },
                  { label: 'Daily Delivered',      key: 'delivered' as const, color: '#10b981' },
                  { label: 'Daily Failed',         key: 'failed'    as const, color: '#ef4444' },
                  { label: 'Delivery Rate Trend',  key: 'delivery_rate' as const, color: '#f59e0b' },
                ].map(({ label, key, color }) => (
                  <Card key={label}>
                    <div style={{ fontSize: '0.78rem', fontWeight: 'var(--font-medium)', color: 'var(--text-secondary)', marginBottom: 12 }}>
                      {label}
                    </div>
                    <MiniBarChart data={dailyAgg} valueKey={key} color={color} />
                    <div style={{ display: 'flex', justifyContent: 'space-between', marginTop: 8 }}>
                      <span style={{ fontSize: '0.6rem', color: 'var(--text-tertiary)' }}>{dailyAgg[0]?.date?.slice(5) ?? ''}</span>
                      <span style={{ fontSize: '0.6rem', color: 'var(--text-tertiary)' }}>{dailyAgg[dailyAgg.length - 1]?.date?.slice(5) ?? ''}</span>
                    </div>
                  </Card>
                ))}
              </div>
            </div>
          )}

          {/* ── Channel Analytics ─────────────────────────────────────────── */}
          {Object.keys(summary.by_channel ?? {}).length > 0 && (
            <div style={{ marginBottom: 32 }}>
              <SectionTitle title="Channel Analytics" subtitle="Per-channel delivery breakdown" />
              <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(220px, 1fr))', gap: 14 }}>
                {Object.entries(summary.by_channel).map(([ch, cs]) => (
                  <ChannelCard key={ch} channel={ch} cs={cs} />
                ))}
              </div>
            </div>
          )}

          {/* ── Queue Analytics ───────────────────────────────────────────── */}
          {summary.queue && (
            <div style={{ marginBottom: 32 }}>
              <SectionTitle title="Queue Analytics" />
              <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(130px, 1fr))', gap: 12 }}>
                {[
                  { l: 'Pending',    v: summary.queue.pending,    c: '#f59e0b' },
                  { l: 'Processing', v: summary.queue.processing, c: '#3b82f6' },
                  { l: 'Completed',  v: summary.queue.completed,  c: '#10b981' },
                  { l: 'Failed',     v: summary.queue.failed,     c: '#ef4444' },
                  { l: 'Retried',    v: summary.queue.retried,    c: 'var(--text-secondary)' },
                ].map(({ l, v, c }) => (
                  <Card key={l}>
                    <div style={{ fontSize: '1.4rem', fontWeight: 'var(--font-bold)', color: c }}>{fmt(v)}</div>
                    <div style={{ fontSize: '0.68rem', color: 'var(--text-tertiary)', marginTop: 4 }}>{l}</div>
                  </Card>
                ))}
              </div>
            </div>
          )}

          {/* ── Delivery Funnel ───────────────────────────────────────────── */}
          {summary.funnel && (
            <div style={{ marginBottom: 32 }}>
              <SectionTitle title="Delivery Funnel" />
              <Card>
                <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
                  {[
                    { l: 'Triggered',  v: summary.funnel.triggered,  c: 'var(--accent-primary)' },
                    { l: 'Queued',     v: summary.funnel.queued,     c: '#6366f1' },
                    { l: 'Processing', v: summary.funnel.processing, c: '#3b82f6' },
                    { l: 'Delivered',  v: summary.funnel.delivered,  c: '#10b981' },
                    { l: 'Skipped',    v: summary.funnel.skipped,    c: '#f59e0b' },
                    { l: 'Failed',     v: summary.funnel.failed,     c: '#ef4444' },
                  ].map(({ l, v, c }) => (
                    <div key={l}>
                      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 4 }}>
                        <span style={{ fontSize: '0.78rem', color: 'var(--text-primary)' }}>{l}</span>
                        <span style={{ fontSize: '0.78rem', fontWeight: 'var(--font-medium)', color: c }}>
                          {fmt(v)} <span style={{ color: 'var(--text-tertiary)', fontWeight: 'normal', fontSize: '0.65rem' }}>({funnelPct(v, summary.funnel!.triggered)}%)</span>
                        </span>
                      </div>
                      <ProgressBar value={v} max={summary.funnel!.triggered} color={c} />
                    </div>
                  ))}
                </div>
              </Card>
            </div>
          )}

          {/* ── Failure Breakdown ─────────────────────────────────────────── */}
          {summary.failure_breakdown && (() => {
            const fb = summary.failure_breakdown!;
            const total = Object.values(fb).reduce((a, b) => a + b, 0);
            if (!total) return null;
            const entries = Object.entries(fb).filter(([, v]) => v > 0).sort(([, a], [, b]) => b - a);
            return (
              <div style={{ marginBottom: 32 }}>
                <SectionTitle title="Failure Breakdown" subtitle={`${fmt(total)} total failures`} />
                <Card>
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
                    {entries.map(([key, count]) => (
                      <div key={key}>
                        <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 4 }}>
                          <span style={{ fontSize: '0.78rem', color: 'var(--text-primary)' }}>
                            {FAILURE_LABELS[key] ?? key}
                          </span>
                          <span style={{ fontSize: '0.78rem', fontWeight: 'var(--font-medium)', color: '#ef4444' }}>
                            {fmt(count)}
                          </span>
                        </div>
                        <ProgressBar value={count} max={total} color="#ef4444" />
                      </div>
                    ))}
                  </div>
                </Card>
              </div>
            );
          })()}

          {/* ── Top Templates ─────────────────────────────────────────────── */}
          {summary.top_templates?.length ? (
            <div style={{ marginBottom: 32 }}>
              <SectionTitle title="Top Templates" />
              <Card style={{ padding: 0, overflowX: 'auto' }}>
                <table style={{ width: '100%', borderCollapse: 'collapse' }}>
                  <thead>
                    <tr style={{ background: 'var(--bg-tertiary)', borderBottom: '1px solid var(--border-default)' }}>
                      {['Template', 'Channel', 'Sent', 'Delivery Rate'].map(h => (
                        <th key={h} style={{ padding: '10px 16px', textAlign: 'left', fontSize: '0.67rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.05em' }}>{h}</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {summary.top_templates.map((t, i) => (
                      <tr key={t.template_id} style={{ borderBottom: i < summary.top_templates!.length - 1 ? '1px solid var(--border-default)' : 'none' }}>
                        <td style={{ padding: '10px 16px' }}>
                          <div style={{ fontSize: '0.82rem', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)' }}>{t.template_name}</div>
                          <div style={{ fontSize: '0.65rem', color: 'var(--text-tertiary)' }}>{t.slug}</div>
                        </td>
                        <td style={{ padding: '10px 16px' }}>
                          <span style={{
                            padding: '2px 8px', borderRadius: 99, fontSize: '0.65rem',
                            background: `${CHANNEL_COLORS[t.channel] ?? '#6366f1'}20`,
                            color: CHANNEL_COLORS[t.channel] ?? '#6366f1',
                          }}>
                            {CHANNEL_LABELS[t.channel] ?? t.channel}
                          </span>
                        </td>
                        <td style={{ padding: '10px 16px', fontSize: '0.82rem', color: 'var(--text-primary)' }}>{fmt(t.total_sent)}</td>
                        <td style={{ padding: '10px 16px', fontSize: '0.82rem', color: rateColor(t.delivery_rate), fontWeight: 'var(--font-medium)' }}>
                          {pct(t.delivery_rate)}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </Card>
            </div>
          ) : null}

          {/* ── Top Events ────────────────────────────────────────────────── */}
          {summary.top_events?.length ? (
            <div style={{ marginBottom: 32 }}>
              <SectionTitle title="Top Events" />
              <Card style={{ padding: 0, overflowX: 'auto' }}>
                <table style={{ width: '100%', borderCollapse: 'collapse' }}>
                  <thead>
                    <tr style={{ background: 'var(--bg-tertiary)', borderBottom: '1px solid var(--border-default)' }}>
                      {['Event', 'Trigger Count', 'Delivery Rate'].map(h => (
                        <th key={h} style={{ padding: '10px 16px', textAlign: 'left', fontSize: '0.67rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.05em' }}>{h}</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {summary.top_events.map((e, i) => (
                      <tr key={e.event_key} style={{ borderBottom: i < summary.top_events!.length - 1 ? '1px solid var(--border-default)' : 'none' }}>
                        <td style={{ padding: '10px 16px' }}>
                          <div style={{ fontSize: '0.82rem', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)' }}>{e.event_name}</div>
                          <div style={{ fontSize: '0.65rem', color: 'var(--text-tertiary)', fontFamily: 'monospace' }}>{e.event_key}</div>
                        </td>
                        <td style={{ padding: '10px 16px', fontSize: '0.82rem', color: 'var(--text-primary)' }}>{fmt(e.trigger_count)}</td>
                        <td style={{ padding: '10px 16px', fontSize: '0.82rem', color: rateColor(e.delivery_rate), fontWeight: 'var(--font-medium)' }}>
                          {pct(e.delivery_rate)}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </Card>
            </div>
          ) : null}

          {/* ── Categories ────────────────────────────────────────────────── */}
          {summary.by_category && Object.keys(summary.by_category).length > 0 && (
            <div style={{ marginBottom: 32 }}>
              <SectionTitle title="Categories" />
              <Card style={{ padding: 0, overflowX: 'auto' }}>
                <table style={{ width: '100%', borderCollapse: 'collapse' }}>
                  <thead>
                    <tr style={{ background: 'var(--bg-tertiary)', borderBottom: '1px solid var(--border-default)' }}>
                      {['Category', 'Sent', 'Delivered', 'Failed', 'Delivery Rate'].map(h => (
                        <th key={h} style={{ padding: '10px 16px', textAlign: 'left', fontSize: '0.67rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.05em' }}>{h}</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {Object.entries(summary.by_category).map(([key, cat], i, arr) => (
                      <tr key={key} style={{ borderBottom: i < arr.length - 1 ? '1px solid var(--border-default)' : 'none' }}>
                        <td style={{ padding: '10px 16px', fontSize: '0.82rem', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)' }}>
                          {CATEGORY_LABELS[key] ?? key}
                        </td>
                        <td style={{ padding: '10px 16px', fontSize: '0.82rem', color: 'var(--text-primary)' }}>{fmt(cat.sent)}</td>
                        <td style={{ padding: '10px 16px', fontSize: '0.82rem', color: '#10b981' }}>{fmt(cat.delivered)}</td>
                        <td style={{ padding: '10px 16px', fontSize: '0.82rem', color: '#ef4444' }}>{fmt(cat.failed)}</td>
                        <td style={{ padding: '10px 16px', fontSize: '0.82rem', color: rateColor(cat.delivery_rate), fontWeight: 'var(--font-medium)' }}>
                          {pct(cat.delivery_rate)}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </Card>
            </div>
          )}

          {/* ── Performance ───────────────────────────────────────────────── */}
          {summary.performance && (
            <div style={{ marginBottom: 32 }}>
              <SectionTitle title="Performance" />
              <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(180px, 1fr))', gap: 12 }}>
                {[
                  { l: 'Avg Delivery Time',  v: ms(summary.performance.average_delivery_time_ms) },
                  { l: 'Fastest Channel',    v: CHANNEL_LABELS[summary.performance.fastest_channel] ?? summary.performance.fastest_channel ?? '—' },
                  { l: 'Slowest Channel',    v: CHANNEL_LABELS[summary.performance.slowest_channel] ?? summary.performance.slowest_channel ?? '—' },
                  { l: 'Peak Hour',          v: summary.performance.peak_hour !== undefined ? `${summary.performance.peak_hour}:00` : '—' },
                  { l: 'Highest Volume Day', v: summary.performance.highest_volume_day ?? '—' },
                ].map(({ l, v }) => (
                  <Card key={l}>
                    <div style={{ fontSize: '1.1rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>{v}</div>
                    <div style={{ fontSize: '0.68rem', color: 'var(--text-tertiary)', marginTop: 4 }}>{l}</div>
                  </Card>
                ))}
              </div>
            </div>
          )}

          {/* ── Raw daily table (fallback if no chart-friendly data) ───────── */}
          {!dailyAgg.length && summary.daily?.length > 0 && (
            <div style={{ marginBottom: 32 }}>
              <SectionTitle title="Daily Volume" />
              <Card style={{ padding: 0, overflowX: 'auto' }}>
                <table style={{ width: '100%', borderCollapse: 'collapse', minWidth: 500 }}>
                  <thead>
                    <tr style={{ background: 'var(--bg-tertiary)', borderBottom: '1px solid var(--border-default)' }}>
                      {['Date', 'Channel', 'Sent', 'Delivered', 'Failed'].map(h => (
                        <th key={h} style={{ padding: '9px 14px', textAlign: 'left', fontSize: '0.67rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.05em' }}>{h}</th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {summary.daily.slice(0, 50).map((d, i) => (
                      <tr key={i} style={{ borderBottom: '1px solid var(--border-default)' }}>
                        <td style={{ padding: '8px 14px', fontSize: '0.78rem', color: 'var(--text-primary)' }}>{d.date}</td>
                        <td style={{ padding: '8px 14px', fontSize: '0.78rem', color: 'var(--text-secondary)' }}>{CHANNEL_LABELS[d.channel] ?? d.channel}</td>
                        <td style={{ padding: '8px 14px', fontSize: '0.78rem', color: 'var(--text-primary)' }}>{fmt(d.sent)}</td>
                        <td style={{ padding: '8px 14px', fontSize: '0.78rem', color: '#10b981' }}>{fmt(d.delivered)}</td>
                        <td style={{ padding: '8px 14px', fontSize: '0.78rem', color: '#ef4444' }}>{fmt(d.failed)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </Card>
            </div>
          )}

        </>
      )}
    </div>
  );
}
