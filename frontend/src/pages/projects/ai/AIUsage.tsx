import { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import * as aiService from '../../../services/ai.service';
import type { AIUsageSummary } from '../../../services/ai.service';

export default function AIUsage() {
  const { id: projectId } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [summary, setSummary] = useState<AIUsageSummary | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!projectId) return;
    aiService.getUsageSummary(projectId)
      .then(r => setSummary(r.data?.data ?? null))
      .catch(() => {})
      .finally(() => setLoading(false));
  }, [projectId]);

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)', maxWidth: 900 }}>
      <div style={{ marginBottom: 28 }}>
        <h1 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>Usage</h1>
        <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)', margin: '4px 0 0' }}>
          Token and request consumption vs. configured limits.{' '}
          <button onClick={() => navigate(`/dashboard/projects/${projectId}/ai/limits`)} style={{ background: 'none', border: 'none', color: 'var(--text-tertiary)', textDecoration: 'underline', cursor: 'pointer', fontSize: 'var(--text-sm)', padding: 0 }}>
            Edit limits →
          </button>
        </p>
      </div>

      {loading ? (
        <LoadingSkeleton />
      ) : summary ? (
        <div style={{ display: 'flex', flexDirection: 'column', gap: 24 }}>
          <PeriodCard label="Today" period={summary.daily} accent="#6366f1" />
          <PeriodCard label="This Week" period={summary.weekly} accent="#8b5cf6" />
          <PeriodCard label="This Month" period={summary.monthly} accent="#ec4899" />
        </div>
      ) : (
        <EmptyState />
      )}
    </div>
  );
}

function PeriodCard({ label, period, accent }: {
  label: string;
  period: { tokens: number; token_limit: number; requests: number; request_limit: number };
  accent: string;
}) {
  return (
    <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', padding: '22px 24px' }}>
      <p style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: '0 0 18px' }}>{label}</p>
      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 20 }}>
        <UsageBar label="Tokens" used={period.tokens} limit={period.token_limit} accent={accent} fmt={fmtTokens} />
        <UsageBar label="Requests" used={period.requests} limit={period.request_limit} accent={accent} fmt={fmt} />
      </div>
    </div>
  );
}

function UsageBar({ label, used, limit, accent, fmt: fmtFn }: {
  label: string;
  used: number;
  limit: number;
  accent: string;
  fmt: (n: number) => string;
}) {
  const unlimited = limit === 0;
  const pct = unlimited ? 0 : Math.min(100, (used / limit) * 100);
  const isWarning = pct >= 80;
  const isDanger = pct >= 95;
  const barColor = isDanger ? '#dc2626' : isWarning ? '#f59e0b' : accent;

  return (
    <div>
      <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 8 }}>
        <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>{label}</span>
        <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-primary)', fontWeight: 'var(--font-medium)' }}>
          {fmtFn(used)}{unlimited ? '' : ` / ${fmtFn(limit)}`}
        </span>
      </div>

      {unlimited ? (
        <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>Unlimited</div>
      ) : (
        <>
          <div style={{ height: 8, borderRadius: 4, backgroundColor: 'var(--bg-tertiary)', overflow: 'hidden' }}>
            <div style={{ height: '100%', width: `${pct}%`, backgroundColor: barColor, borderRadius: 4, transition: 'width 0.3s ease' }} />
          </div>
          <div style={{ display: 'flex', justifyContent: 'space-between', marginTop: 5 }}>
            <span style={{ fontSize: 'var(--text-xs)', color: isDanger ? '#dc2626' : isWarning ? '#f59e0b' : 'var(--text-tertiary)' }}>
              {pct.toFixed(1)}% used
            </span>
            <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
              {fmtFn(limit - used)} remaining
            </span>
          </div>
        </>
      )}
    </div>
  );
}

function LoadingSkeleton() {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 24 }}>
      {[1,2,3].map(i => (
        <div key={i} style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', padding: '22px 24px', height: 130 }}>
          <div style={{ height: 12, width: 80, backgroundColor: 'var(--bg-tertiary)', borderRadius: 4, marginBottom: 18 }} />
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 20 }}>
            <div style={{ height: 40, backgroundColor: 'var(--bg-tertiary)', borderRadius: 4 }} />
            <div style={{ height: 40, backgroundColor: 'var(--bg-tertiary)', borderRadius: 4 }} />
          </div>
        </div>
      ))}
    </div>
  );
}

function EmptyState() {
  return (
    <div style={{ padding: '48px', textAlign: 'center', border: '1px dashed var(--border-default)', borderRadius: 'var(--radius-lg)' }}>
      <p style={{ color: 'var(--text-tertiary)', fontSize: 'var(--text-sm)', margin: 0 }}>No usage data yet. Send AI requests to see consumption here.</p>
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
