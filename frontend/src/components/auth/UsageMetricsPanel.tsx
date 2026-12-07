import { useEffect, useState } from 'react';
import { authUsageService } from '../../services/auth-module.service';
import type { UsageMetrics, UsageMetricsPeriod } from '../../types/auth-module.types';
import Button from '../ui/Button';

const PERIODS: { value: UsageMetricsPeriod; label: string }[] = [
  { value: '24h', label: 'Last 24 hours' },
  { value: '7d', label: 'Last 7 days' },
  { value: '30d', label: 'Last 30 days' },
];

// Delivery and OTP outcome counts recorded by this project. These are server
// aggregates of attempts, not provider delivery receipts.
export default function UsageMetricsPanel({ projectId }: { projectId: string }) {
  const [period, setPeriod] = useState<UsageMetricsPeriod>('7d');
  const [metrics, setMetrics] = useState<UsageMetrics | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [reload, setReload] = useState(0);

  useEffect(() => {
    let live = true;
    setLoading(true);
    setError(null);
    authUsageService.getMetrics(projectId, period)
      .then(data => { if (live) setMetrics(data); })
      .catch(e => { if (live) { setMetrics(null); setError(e instanceof Error ? e.message : 'Failed to load metrics'); } })
      .finally(() => { if (live) setLoading(false); });
    return () => { live = false; };
  }, [projectId, period, reload]);

  const sends = metrics?.sends ?? [];
  const otp = metrics?.otp ?? [];
  const empty = !loading && !error && metrics && sends.length === 0 && otp.length === 0;

  return (
    <section aria-labelledby="usage-metrics-heading" style={{ marginBottom: 28 }}>
      <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', justifyContent: 'space-between', gap: 12, marginBottom: 12 }}>
        <div>
          <h2 id="usage-metrics-heading" style={headingStyle}>Message and OTP activity</h2>
          <p style={{ margin: '4px 0 0', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>
            Outcomes recorded by Superso. Accepted means the provider accepted the request, not that it was delivered.
          </p>
        </div>
        <div role="group" aria-label="Metrics period" style={{ display: 'inline-flex', border: '1px solid var(--border-default)', borderRadius: 'var(--radius-md)', overflow: 'hidden' }}>
          {PERIODS.map(p => (
            <button key={p.value} type="button" aria-pressed={period === p.value} aria-label={p.label}
              onClick={() => setPeriod(p.value)}
              style={{
                height: 32, padding: '0 12px', border: 'none', cursor: 'pointer',
                fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)',
                backgroundColor: period === p.value ? 'var(--accent-subtle)' : 'transparent',
                color: period === p.value ? 'var(--text-primary)' : 'var(--text-secondary)',
              }}>
              {p.value}
            </button>
          ))}
        </div>
      </div>

      {metrics && !loading && (
        <p style={{ margin: '0 0 10px', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
          {formatDate(metrics.from)} – {formatDate(metrics.to)}
        </p>
      )}

      {loading ? (
        <p role="status" style={mutedText}>Loading activity…</p>
      ) : error ? (
        <div role="alert" style={errorBox}>
          <span>{error}</span>
          <Button size="sm" variant="secondary" onClick={() => setReload(n => n + 1)}>Retry</Button>
        </div>
      ) : empty ? (
        <div style={emptyBox}>No messages or OTP codes were recorded in this period.</div>
      ) : metrics ? (
        <div style={{ display: 'grid', gap: 16 }}>
          <MetricsTable caption="Messages sent" textCols={2} columns={['Channel', 'Provider', 'Accepted', 'Blocked', 'Failed', 'Uncertain']}
            rows={sends.map(s => [s.channel, s.provider, s.accepted, s.blocked, s.failed, s.uncertain])}
            emptyText="No send attempts in this period." />
          <MetricsTable caption="OTP codes" textCols={1} columns={['Channel', 'Issued', 'Verified', 'Superseded', 'Expired unverified', 'Pending', 'Failed attempts']}
            rows={otp.map(o => [o.channel, o.issued, o.verified, o.superseded, o.expired_unverified, o.pending, o.failed_attempts])}
            emptyText="No OTP codes issued in this period." />
        </div>
      ) : null}
    </section>
  );
}

function MetricsTable({ caption, columns, textCols, rows, emptyText }: { caption: string; columns: string[]; textCols: number; rows: (string | number)[][]; emptyText: string }) {
  return (
    <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', backgroundColor: 'var(--bg-secondary)', overflowX: 'auto' }}>
      <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 'var(--text-sm)', minWidth: 520 }}>
        <caption style={{ textAlign: 'left', padding: '12px 14px 6px', fontSize: 'var(--text-xs)', fontWeight: 'var(--font-semibold)', color: 'var(--text-secondary)' }}>{caption}</caption>
        <thead>
          <tr>
            {columns.map((c, i) => (
              <th key={c} scope="col" style={{ ...cell, textAlign: i < textCols ? 'left' : 'right', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', fontWeight: 'var(--font-medium)' }}>{c}</th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.length === 0 ? (
            <tr><td colSpan={columns.length} style={{ ...cell, color: 'var(--text-tertiary)' }}>{emptyText}</td></tr>
          ) : rows.map((r, ri) => (
            <tr key={ri}>
              {r.map((v, i) => (
                <td key={i} style={{ ...cell, textAlign: typeof v === 'number' ? 'right' : 'left', color: 'var(--text-primary)', fontVariantNumeric: 'tabular-nums' }}>
                  {typeof v === 'number' ? v.toLocaleString() : v}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}

function formatDate(value: string) {
  const d = new Date(value);
  return Number.isNaN(d.getTime()) ? value : d.toLocaleString();
}

const headingStyle: React.CSSProperties = { margin: 0, fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' };
const mutedText: React.CSSProperties = { margin: 0, fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' };
const cell: React.CSSProperties = { padding: '8px 14px', borderTop: '1px solid var(--border-default)', whiteSpace: 'nowrap' };
const errorBox: React.CSSProperties = {
  display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 12, flexWrap: 'wrap',
  padding: '10px 14px', borderRadius: 'var(--radius-md)', backgroundColor: 'var(--status-danger-bg)',
  border: '1px solid var(--status-danger-border)', color: 'var(--status-danger-fg)', fontSize: 'var(--text-sm)',
};
const emptyBox: React.CSSProperties = {
  border: '1px dashed var(--border-default)', borderRadius: 'var(--radius-lg)', padding: '32px 16px',
  textAlign: 'center', fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)',
};
