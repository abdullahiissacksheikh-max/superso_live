import { useState, useEffect, useCallback } from 'react';
import { useParams } from 'react-router-dom';
import { authUsageService } from '../../../services/auth-module.service';
import type { AuthUsage, HormuudCredits } from '../../../types/auth-module.types';
import { PROVIDER_LABELS } from '../../../types/auth-module.types';
import UsageMetricsPanel from '../../../components/auth/UsageMetricsPanel';

export default function AuthUsage() {
  const { id: projectId } = useParams<{ id: string }>();

  const [usage, setUsage] = useState<AuthUsage | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [credits, setCredits] = useState<HormuudCredits | null>(null);
  const [creditsError, setCreditsError] = useState(false);
  const [creditsLoading, setCreditsLoading] = useState(true);

  const fetchUsage = useCallback(() => {
    if (!projectId) return;
    setLoading(true);
    authUsageService.get(projectId)
      .then(setUsage)
      .catch((e) => setError(e instanceof Error ? e.message : 'Failed to load usage'))
      .finally(() => setLoading(false));
  }, [projectId]);

  useEffect(() => { fetchUsage(); }, [fetchUsage]);
  useEffect(() => {
    if (!projectId) return;
    let live = true;
    setCreditsLoading(true);
    authUsageService.getCredits(projectId)
      .then(data => { if (live) { setCredits(data); setCreditsError(false); } })
      .catch(() => { if (live) setCreditsError(true); })
      .finally(() => { if (live) setCreditsLoading(false); });
    return () => { live = false; };
  }, [projectId]);

  if (loading) return <PageShell><LoadingSkeleton /></PageShell>;
  if (error) return <PageShell><ErrorMsg message={error} /></PageShell>;
  if (!usage) return null;

  const providerEntries = Object.entries(usage.provider_breakdown);

  return (
    <PageShell>
      <div style={{ marginBottom: 24 }}>
        <h1 style={{ margin: 0, fontSize: 'var(--text-lg)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
          Usage
        </h1>
        <p style={{ margin: '6px 0 0', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
          Authentication metrics for this project.
        </p>
      </div>

      {/* Stats grid */}
      <div style={{
        display: 'grid',
        gridTemplateColumns: 'repeat(auto-fill, minmax(180px, 1fr))',
        gap: 12,
        marginBottom: 28,
      }}>
        <StatCard label="Total Users" value={usage.total_users} />
        <StatCard label="Active Users" value={usage.active_users} accent />
        <StatCard label="Verified" value={usage.verified_users} />
        <StatCard label="Disabled" value={usage.disabled_users} />
        <StatCard label="New (30d)" value={usage.recent_signups} />
        <StatCard label="Active Sessions" value={usage.total_sessions} />
      </div>

      {projectId && <UsageMetricsPanel projectId={projectId} />}

      <SectionHeader>Hormuud credit controls</SectionHeader>
      <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', padding: 18, backgroundColor: 'var(--bg-secondary)', marginBottom: 28 }}>
        {creditsLoading ? (
          <p style={{ margin: 0, color: 'var(--text-secondary)' }}>Loading credit ledger…</p>
        ) : creditsError || !credits ? (
          <p role="status" style={{ margin: 0, color: 'var(--text-secondary)' }}>Credit ledger unavailable. No balance or delivery status can be confirmed.</p>
        ) : !credits.configured ? (
          <p style={{ margin: 0, color: 'var(--text-secondary)' }}>No prepaid Hormuud account is configured for this project. Live delivery is unavailable.</p>
        ) : (
          <>
            <p style={{ margin: '0 0 12px', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>
              {credits.send_ready ? 'Credit policy allows dispatch; live provider delivery is not verified here.' : 'Live Hormuud delivery is unavailable.'} Credits below are project ledger values, not a provider-confirmed account balance.
            </p>
            <div style={{ display: 'grid', gap: 10 }}>
              {credits.accounts.map(account => (
                <div key={account.account_id} style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-md)', padding: 12 }}>
                  <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', marginBottom: 8 }}>
                    {account.shared_account ? 'Shared provider account · project allocation' : 'Project provider account'} · {account.enabled ? 'Enabled' : 'Disabled'} · {account.currency}
                  </div>
                  <div style={{ display: 'flex', flexWrap: 'wrap', gap: '8px 18px', fontSize: 'var(--text-sm)', color: 'var(--text-primary)' }}>
                    <span>Confirmed consumed: {account.project_confirmed_credits}</span>
                    <span>Reserved: {account.project_reserved_credits}</span>
                    <span>Uncertain: {account.project_uncertain_credits}</span>
                    <span>Released: {account.project_released_credits}</span>
                    {account.project_daily_cap != null && <span>Daily cap: {account.project_daily_used_credits} / {account.project_daily_cap}</span>}
                    {account.next_expiry && <span>Next package expiry: {new Date(account.next_expiry).toLocaleDateString()}</span>}
                  </div>
                </div>
              ))}
            </div>
          </>
        )}
      </div>

      {/* Provider breakdown */}
      {providerEntries.length > 0 && (
        <>
          <SectionHeader>Provider Breakdown</SectionHeader>
          <div style={{
            border: '1px solid var(--border-default)',
            borderRadius: 'var(--radius-lg)',
            overflow: 'hidden',
            maxWidth: 480,
          }}>
            {providerEntries.map(([provider, count], i) => (
              <div
                key={provider}
                style={{
                  display: 'flex', alignItems: 'center', justifyContent: 'space-between',
                  padding: '12px 16px',
                  borderBottom: i < providerEntries.length - 1 ? '1px solid var(--border-default)' : 'none',
                  backgroundColor: 'var(--bg-secondary)',
                }}
              >
                <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-primary)' }}>
                  {PROVIDER_LABELS[provider as keyof typeof PROVIDER_LABELS] ?? provider}
                </span>
                <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
                  {/* Bar */}
                  <div style={{
                    width: 100, height: 4, borderRadius: 'var(--radius-full)',
                    backgroundColor: 'var(--bg-tertiary)',
                    overflow: 'hidden',
                  }}>
                    <div style={{
                      height: '100%',
                      width: usage.total_users > 0 ? `${(count / usage.total_users) * 100}%` : '0%',
                      backgroundColor: 'var(--accent)',
                      borderRadius: 'var(--radius-full)',
                    }} />
                  </div>
                  <span style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', minWidth: 24, textAlign: 'right' as const }}>
                    {count}
                  </span>
                </div>
              </div>
            ))}
          </div>
        </>
      )}

      {providerEntries.length === 0 && usage.total_users === 0 && (
        <div style={{
          border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)',
          padding: '60px 24px', textAlign: 'center',
        }}>
          <div style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)' }}>
            No usage data yet. Users will appear here once they register.
          </div>
        </div>
      )}
    </PageShell>
  );
}

// ── Sub-components ────────────────────────────────────────────────────────────

function StatCard({ label, value, accent }: { label: string; value: number; accent?: boolean }) {
  return (
    <div style={{
      padding: '18px 20px',
      border: '1px solid var(--border-default)',
      borderRadius: 'var(--radius-lg)',
      backgroundColor: 'var(--bg-secondary)',
    }}>
      <div style={{
        fontSize: '1.5rem', fontWeight: 'var(--font-bold)',
        color: accent ? 'var(--accent)' : 'var(--text-primary)',
        marginBottom: 4,
        letterSpacing: '-0.02em',
      }}>
        {value.toLocaleString()}
      </div>
      <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', textTransform: 'uppercase' as const, letterSpacing: '0.05em', fontWeight: 'var(--font-medium)' }}>
        {label}
      </div>
    </div>
  );
}

function SectionHeader({ children }: { children: React.ReactNode }) {
  return (
    <div style={{
      fontSize: '0.65rem', fontWeight: 'var(--font-semibold)',
      letterSpacing: '0.06em', textTransform: 'uppercase' as const,
      color: 'var(--text-tertiary)', marginBottom: 10,
    }}>
      {children}
    </div>
  );
}

function PageShell({ children }: { children: React.ReactNode }) {
  return <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)', maxWidth: 900 }}>{children}</div>;
}

function LoadingSkeleton() {
  return (
    <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(200px, 1fr))', gap: 12 }}>
      {[1, 2, 3, 4, 5, 6].map((i) => (
        <div key={i} style={{ height: 80, borderRadius: 'var(--radius-lg)', backgroundColor: 'var(--bg-secondary)', border: '1px solid var(--border-default)', animation: 'pulse 1.5s ease-in-out infinite' }} />
      ))}
      <style>{`@keyframes pulse{0%,100%{opacity:1}50%{opacity:.5}}`}</style>
    </div>
  );
}

function ErrorMsg({ message }: { message: string }) {
  return (
    <div style={{ padding: '12px 16px', borderRadius: 'var(--radius-md)', backgroundColor: 'rgba(220,38,38,0.08)', border: '1px solid rgba(220,38,38,0.2)', fontSize: 'var(--text-sm)', color: 'var(--error)' }}>
      {message}
    </div>
  );
}
