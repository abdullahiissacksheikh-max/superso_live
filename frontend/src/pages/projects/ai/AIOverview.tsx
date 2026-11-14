import { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import * as aiService from '../../../services/ai.service';
import type { AIProvider, AIUsageSummary, AIAnalytics } from '../../../services/ai.service';

export default function AIOverview() {
  const { id: projectId } = useParams<{ id: string }>();
  const navigate = useNavigate();

  const [providers, setProviders] = useState<AIProvider[]>([]);
  const [summary, setSummary] = useState<AIUsageSummary | null>(null);
  const [analytics, setAnalytics] = useState<AIAnalytics | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!projectId) return;
    Promise.all([
      aiService.listProviders(projectId),
      aiService.getUsageSummary(projectId),
      aiService.getAnalytics(projectId, '30d'),
    ]).then(([pRes, sRes, aRes]) => {
      setProviders(pRes.data?.data ?? []);
      setSummary(sRes.data?.data ?? null);
      setAnalytics(aRes.data?.data ?? null);
    }).catch(() => {}).finally(() => setLoading(false));
  }, [projectId]);

  const enabledProviders = providers.filter(p => p.enabled);

  if (loading) return <LoadingState />;

  const base = `/dashboard/projects/${projectId}/ai`;

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)', maxWidth: 1100 }}>
      {/* Header */}
      <div style={{ marginBottom: 32 }}>
        <h1 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>
          AI Gateway
        </h1>
        <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)', marginTop: 4, marginBottom: 0 }}>
          Enterprise AI gateway — all providers, zero credential exposure.
        </p>
      </div>

      {/* Status banner when no providers */}
      {providers.length === 0 && (
        <div style={{
          padding: '20px 24px', borderRadius: 'var(--radius-lg)',
          border: '1px dashed var(--border-default)', backgroundColor: 'var(--bg-secondary)',
          marginBottom: 28, display: 'flex', alignItems: 'center', justifyContent: 'space-between',
        }}>
          <div>
            <p style={{ fontWeight: 'var(--font-medium)', color: 'var(--text-primary)', margin: 0, fontSize: 'var(--text-sm)' }}>No AI providers configured</p>
            <p style={{ color: 'var(--text-tertiary)', margin: '2px 0 0', fontSize: 'var(--text-xs)' }}>Add a provider to start routing AI requests through Superso.</p>
          </div>
          <button onClick={() => navigate(`${base}/providers`)} style={primaryBtn}>
            Add Provider
          </button>
        </div>
      )}

      {/* Stats row */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))', gap: 16, marginBottom: 28 }}>
        <StatCard label="Active Providers" value={String(enabledProviders.length)} sub={`of ${providers.length} configured`} color="#6366f1" />
        <StatCard label="Requests Today"   value={fmt(summary?.daily.requests ?? 0)}   sub={limitSub(summary?.daily.requests ?? 0, summary?.daily.request_limit ?? 0)} />
        <StatCard label="Tokens This Month" value={fmtTokens(summary?.monthly.tokens ?? 0)} sub={limitSub(summary?.monthly.tokens ?? 0, summary?.monthly.token_limit ?? 0)} />
        <StatCard label="Success Rate"      value={analytics ? `${analytics.success_rate.toFixed(1)}%` : '—'} sub="last 30 days" />
      </div>

      {/* Providers grid */}
      {providers.length > 0 && (
        <>
          <SectionHeader title="Providers" action={{ label: 'Manage', onClick: () => navigate(`${base}/providers`) }} />
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(280px, 1fr))', gap: 16, marginBottom: 28 }}>
            {providers.map(p => (
              <ProviderCard key={p.id} provider={p} onClick={() => navigate(`${base}/providers`)} />
            ))}
          </div>
        </>
      )}

      {/* Analytics summary */}
      {analytics && analytics.total_requests > 0 && (
        <>
          <SectionHeader title="Usage — Last 30 Days" action={{ label: 'Full Analytics', onClick: () => navigate(`${base}/analytics`) }} />
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))', gap: 16, marginBottom: 28 }}>
            <MetricCard label="Total Requests" value={fmt(analytics.total_requests)} />
            <MetricCard label="Total Tokens"   value={fmtTokens(analytics.total_tokens)} />
            <MetricCard label="Avg Latency"    value={`${analytics.avg_latency_ms.toFixed(0)}ms`} />
          </div>

          {analytics.by_provider.length > 0 && (
            <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', overflow: 'hidden', marginBottom: 28 }}>
              <table style={{ width: '100%', borderCollapse: 'collapse' }}>
                <thead>
                  <tr style={{ backgroundColor: 'var(--bg-secondary)' }}>
                    {['Provider', 'Requests', 'Tokens', 'Cost (USD)', 'Avg Latency'].map(h => (
                      <th key={h} style={{ padding: '10px 16px', textAlign: 'left', fontSize: 'var(--text-xs)', fontWeight: 'var(--font-semibold)', color: 'var(--text-tertiary)', letterSpacing: '0.04em', textTransform: 'uppercase', borderBottom: '1px solid var(--border-default)' }}>{h}</th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {analytics.by_provider.map((ps, i) => (
                    <tr key={ps.provider} style={{ borderBottom: i < analytics.by_provider.length - 1 ? '1px solid var(--border-default)' : 'none' }}>
                      <td style={tdStyle}><ProviderBadge name={ps.provider} /></td>
                      <td style={tdStyle}>{fmt(Number(ps.requests))}</td>
                      <td style={tdStyle}>{fmtTokens(Number(ps.total_tokens))}</td>
                      <td style={tdStyle}>${Number(ps.cost_usd).toFixed(4)}</td>
                      <td style={tdStyle}>{Number(ps.avg_latency_ms).toFixed(0)}ms</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </>
      )}
    </div>
  );
}

// ── Sub-components ─────────────────────────────────────────────────────────────

function StatCard({ label, value, sub, color = 'var(--text-primary)' }: { label: string; value: string; sub: string; color?: string }) {
  return (
    <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', padding: '20px 20px 18px' }}>
      <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', fontWeight: 'var(--font-medium)', letterSpacing: '0.04em', textTransform: 'uppercase', margin: '0 0 8px' }}>{label}</p>
      <p style={{ fontSize: '1.6rem', fontWeight: 'var(--font-semibold)', color, margin: '0 0 4px' }}>{value}</p>
      <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', margin: 0 }}>{sub}</p>
    </div>
  );
}

function MetricCard({ label, value }: { label: string; value: string }) {
  return (
    <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', padding: '16px 20px' }}>
      <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', fontWeight: 'var(--font-medium)', margin: '0 0 6px' }}>{label}</p>
      <p style={{ fontSize: '1.3rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>{value}</p>
    </div>
  );
}

function ProviderCard({ provider, onClick }: { provider: AIProvider; onClick: () => void }) {
  const color = aiService.PROVIDER_COLORS[provider.provider_name as aiService.AIProviderName] ?? '#6b7280';
  const label = aiService.PROVIDER_LABELS[provider.provider_name as aiService.AIProviderName] ?? provider.provider_name;
  const healthColor = provider.health_status === 'healthy' ? '#16a34a' : provider.health_status === 'unhealthy' ? '#dc2626' : 'var(--text-tertiary)';

  return (
    <div onClick={onClick} style={{
      border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', padding: '16px 20px',
      cursor: 'pointer', transition: 'border-color var(--transition-fast)',
    }}
      onMouseEnter={(e) => { (e.currentTarget as HTMLDivElement).style.borderColor = 'var(--border-strong)'; }}
      onMouseLeave={(e) => { (e.currentTarget as HTMLDivElement).style.borderColor = 'var(--border-default)'; }}
    >
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 10 }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
          <div style={{ width: 32, height: 32, borderRadius: 'var(--radius-md)', backgroundColor: color + '22', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
            <span style={{ fontSize: '0.8rem', fontWeight: 'var(--font-bold)', color }}>{label[0]}</span>
          </div>
          <div>
            <p style={{ margin: 0, fontWeight: 'var(--font-medium)', fontSize: 'var(--text-sm)', color: 'var(--text-primary)' }}>{label}</p>
            <p style={{ margin: 0, fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>{provider.default_model || 'No default model'}</p>
          </div>
        </div>
        <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
          <span style={{
            width: 6, height: 6, borderRadius: '50%',
            backgroundColor: provider.enabled ? '#16a34a' : 'var(--text-tertiary)',
            display: 'inline-block',
          }} />
          <span style={{ fontSize: 'var(--text-xs)', color: provider.enabled ? '#16a34a' : 'var(--text-tertiary)' }}>
            {provider.enabled ? 'Enabled' : 'Disabled'}
          </span>
        </div>
      </div>
      <div style={{ display: 'flex', justifyContent: 'space-between', paddingTop: 10, borderTop: '1px solid var(--border-default)' }}>
        <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
          Health: <span style={{ color: healthColor }}>{provider.health_status}</span>
        </span>
        <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
          {provider.has_api_key ? '🔑 Key set' : '⚠ No key'}
        </span>
      </div>
    </div>
  );
}

function ProviderBadge({ name }: { name: string }) {
  const color = aiService.PROVIDER_COLORS[name as aiService.AIProviderName] ?? '#6b7280';
  const label = aiService.PROVIDER_LABELS[name as aiService.AIProviderName] ?? name;
  return (
    <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6 }}>
      <span style={{ width: 8, height: 8, borderRadius: '50%', backgroundColor: color, display: 'inline-block' }} />
      <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-primary)' }}>{label}</span>
    </span>
  );
}

function SectionHeader({ title, action }: { title: string; action?: { label: string; onClick: () => void } }) {
  return (
    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 12 }}>
      <h2 style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>{title}</h2>
      {action && (
        <button onClick={action.onClick} style={{ background: 'none', border: 'none', color: 'var(--text-tertiary)', fontSize: 'var(--text-xs)', cursor: 'pointer', textDecoration: 'underline' }}>
          {action.label}
        </button>
      )}
    </div>
  );
}

function LoadingState() {
  return (
    <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)' }}>
      {[200, 140, 300].map((w, i) => (
        <div key={i} style={{ height: 16, width: w, borderRadius: 4, backgroundColor: 'var(--bg-tertiary)', marginBottom: 12 }} />
      ))}
    </div>
  );
}

// ── Utilities ─────────────────────────────────────────────────────────────────

const tdStyle: React.CSSProperties = { padding: '12px 16px', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' };

const primaryBtn: React.CSSProperties = {
  height: 34, padding: '0 16px',
  backgroundColor: 'var(--text-primary)', color: 'var(--bg-primary)',
  border: 'none', borderRadius: 'var(--radius-md)',
  fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', cursor: 'pointer',
};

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

function limitSub(used: number, limit: number): string {
  if (limit === 0) return 'unlimited';
  const pct = Math.min(100, Math.round((used / limit) * 100));
  return `${pct}% of ${fmtTokens(limit)} limit`;
}
