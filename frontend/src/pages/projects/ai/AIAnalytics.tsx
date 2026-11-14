import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import * as aiService from '../../../services/ai.service';
import type { AIAnalytics, AIProviderName } from '../../../services/ai.service';

type Period = '24h' | '7d' | '30d' | '90d';
const PERIODS: { label: string; value: Period }[] = [
  { label: '24h', value: '24h' },
  { label: '7 days', value: '7d' },
  { label: '30 days', value: '30d' },
  { label: '90 days', value: '90d' },
];

export default function AIAnalytics() {
  const { id: projectId } = useParams<{ id: string }>();
  const [period, setPeriod] = useState<Period>('30d');
  const [analytics, setAnalytics] = useState<AIAnalytics | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!projectId) return;
    setLoading(true);
    aiService.getAnalytics(projectId, period)
      .then(r => setAnalytics(r.data?.data ?? null))
      .catch(() => {})
      .finally(() => setLoading(false));
  }, [projectId, period]);

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)', maxWidth: 1100 }}>
      {/* Header */}
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 28 }}>
        <div>
          <h1 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>Analytics</h1>
          <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)', margin: '4px 0 0' }}>Aggregate usage across all providers.</p>
        </div>
        <PeriodSelector value={period} onChange={setPeriod} />
      </div>

      {loading ? (
        <LoadingSkeleton />
      ) : !analytics || analytics.total_requests === 0 ? (
        <EmptyState />
      ) : (
        <>
          {/* Summary row */}
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(160px, 1fr))', gap: 14, marginBottom: 28 }}>
            <StatCard label="Total Requests"   value={fmt(analytics.total_requests)} />
            <StatCard label="Success"          value={fmt(analytics.success_requests)} color="#16a34a" />
            <StatCard label="Failed"           value={fmt(analytics.failed_requests)}  color={analytics.failed_requests > 0 ? '#dc2626' : 'var(--text-primary)'} />
            <StatCard label="Total Tokens"     value={fmtTokens(analytics.total_tokens)} />
            <StatCard label="Avg Latency"      value={`${analytics.avg_latency_ms.toFixed(0)}ms`} />
          </div>

          {/* Cost + Success rate */}
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 16, marginBottom: 28 }}>
            <MetricBox label="Total Cost (USD)" value={`$${analytics.total_cost_usd.toFixed(4)}`} />
            <MetricBox label="Success Rate" value={`${analytics.success_rate.toFixed(2)}%`} valueColor={analytics.success_rate >= 99 ? '#16a34a' : analytics.success_rate >= 95 ? '#f59e0b' : '#dc2626'} />
          </div>

          {/* By Provider table */}
          {analytics.by_provider.length > 0 && (
            <>
              <SectionTitle>By Provider</SectionTitle>
              <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', overflow: 'hidden', marginBottom: 28 }}>
                <table style={{ width: '100%', borderCollapse: 'collapse' }}>
                  <thead>
                    <tr style={{ backgroundColor: 'var(--bg-secondary)' }}>
                      {['Provider', 'Requests', 'Tokens In', 'Tokens Out', 'Cost (USD)', 'Avg Latency'].map(h => (
                        <Th key={h}>{h}</Th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {analytics.by_provider.map((ps, i) => {
                      const color = aiService.PROVIDER_COLORS[ps.provider as AIProviderName] ?? '#6b7280';
                      const label = aiService.PROVIDER_LABELS[ps.provider as AIProviderName] ?? ps.provider;
                      return (
                        <tr key={ps.provider} style={{ borderBottom: i < analytics.by_provider.length - 1 ? '1px solid var(--border-default)' : 'none' }}>
                          <Td>
                            <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                              <span style={{ width: 8, height: 8, borderRadius: '50%', backgroundColor: color, display: 'inline-block' }} />
                              {label}
                            </div>
                          </Td>
                          <Td>{fmt(Number(ps.requests))}</Td>
                          <Td>—</Td>
                          <Td>—</Td>
                          <Td>${Number(ps.cost_usd).toFixed(4)}</Td>
                          <Td>{Number(ps.avg_latency_ms).toFixed(0)}ms</Td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>
            </>
          )}

          {/* Token breakdown */}
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 16, marginBottom: 28 }}>
            <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', padding: '18px 20px' }}>
              <p style={{ fontSize: 'var(--text-xs)', fontWeight: 'var(--font-semibold)', color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.04em', margin: '0 0 14px' }}>Token Split</p>
              <TokenBar label="Input" tokens={analytics.total_tokens_in} total={analytics.total_tokens} color="#6366f1" />
              <TokenBar label="Output" tokens={analytics.total_tokens_out} total={analytics.total_tokens} color="#8b5cf6" />
            </div>

            {/* Top models */}
            {analytics.by_model.length > 0 && (
              <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', padding: '18px 20px' }}>
                <p style={{ fontSize: 'var(--text-xs)', fontWeight: 'var(--font-semibold)', color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.04em', margin: '0 0 14px' }}>Top Models</p>
                <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
                  {analytics.by_model.slice(0, 5).map(m => (
                    <div key={`${m.provider}:${m.model}`} style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                      <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', fontFamily: 'monospace' }}>{m.model}</span>
                      <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>{fmt(Number(m.requests))} reqs</span>
                    </div>
                  ))}
                </div>
              </div>
            )}
          </div>
        </>
      )}
    </div>
  );
}

// ── Sub-components ─────────────────────────────────────────────────────────────

function PeriodSelector({ value, onChange }: { value: Period; onChange: (p: Period) => void }) {
  return (
    <div style={{ display: 'flex', gap: 2, backgroundColor: 'var(--bg-secondary)', borderRadius: 'var(--radius-md)', padding: 3 }}>
      {PERIODS.map(p => (
        <button key={p.value} onClick={() => onChange(p.value)} style={{
          padding: '5px 12px', borderRadius: 'var(--radius-sm)',
          backgroundColor: value === p.value ? 'var(--bg-primary)' : 'transparent',
          color: value === p.value ? 'var(--text-primary)' : 'var(--text-tertiary)',
          border: value === p.value ? '1px solid var(--border-default)' : '1px solid transparent',
          fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)', cursor: 'pointer',
        }}>
          {p.label}
        </button>
      ))}
    </div>
  );
}

function StatCard({ label, value, color = 'var(--text-primary)' }: { label: string; value: string; color?: string }) {
  return (
    <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', padding: '16px 18px' }}>
      <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', fontWeight: 'var(--font-medium)', textTransform: 'uppercase', letterSpacing: '0.04em', margin: '0 0 6px' }}>{label}</p>
      <p style={{ fontSize: '1.4rem', fontWeight: 'var(--font-semibold)', color, margin: 0 }}>{value}</p>
    </div>
  );
}

function MetricBox({ label, value, valueColor = 'var(--text-primary)' }: { label: string; value: string; valueColor?: string }) {
  return (
    <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', padding: '18px 20px', display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
      <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>{label}</span>
      <span style={{ fontSize: '1.2rem', fontWeight: 'var(--font-semibold)', color: valueColor }}>{value}</span>
    </div>
  );
}

function TokenBar({ label, tokens, total, color }: { label: string; tokens: number; total: number; color: string }) {
  const pct = total > 0 ? (tokens / total) * 100 : 0;
  return (
    <div style={{ marginBottom: 12 }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 5 }}>
        <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>{label}</span>
        <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>{fmtTokens(tokens)} ({pct.toFixed(1)}%)</span>
      </div>
      <div style={{ height: 6, borderRadius: 3, backgroundColor: 'var(--bg-tertiary)', overflow: 'hidden' }}>
        <div style={{ height: '100%', width: `${pct}%`, backgroundColor: color, borderRadius: 3 }} />
      </div>
    </div>
  );
}

function SectionTitle({ children }: { children: React.ReactNode }) {
  return <p style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: '0 0 12px' }}>{children}</p>;
}

const thStyle: React.CSSProperties = { padding: '10px 16px', textAlign: 'left', fontSize: 'var(--text-xs)', fontWeight: 'var(--font-semibold)', color: 'var(--text-tertiary)', letterSpacing: '0.04em', textTransform: 'uppercase', borderBottom: '1px solid var(--border-default)' };
const tdStyle: React.CSSProperties = { padding: '12px 16px', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' };

function Th({ children }: { children: React.ReactNode }) {
  return <th style={thStyle}>{children}</th>;
}
function Td({ children }: { children: React.ReactNode }) {
  return <td style={tdStyle}>{children}</td>;
}

function LoadingSkeleton() {
  return (
    <div>
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(160px, 1fr))', gap: 14, marginBottom: 28 }}>
        {[1,2,3,4,5].map(i => <div key={i} style={{ height: 80, backgroundColor: 'var(--bg-tertiary)', borderRadius: 'var(--radius-lg)' }} />)}
      </div>
      <div style={{ height: 200, backgroundColor: 'var(--bg-tertiary)', borderRadius: 'var(--radius-lg)' }} />
    </div>
  );
}

function EmptyState() {
  return (
    <div style={{ padding: '48px', textAlign: 'center', border: '1px dashed var(--border-default)', borderRadius: 'var(--radius-lg)' }}>
      <p style={{ color: 'var(--text-tertiary)', fontSize: 'var(--text-sm)', margin: 0 }}>No requests in this period.</p>
    </div>
  );
}

function fmt(n: number): string {
  if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(1)}M`;
  if (n >= 1_000) return `${(n / 1_000).toFixed(1)}K`;
  return String(n);
}
function fmtTokens(n: number): string {
  if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(2)}M`;
  if (n >= 1_000) return `${(n / 1_000).toFixed(1)}K`;
  return String(n);
}
