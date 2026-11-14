import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import * as paymentSvc from '../../../services/payment.service';
import type { PaymentAnalytics, StripePaymentIntent } from '../../../services/payment.service';

type GatewayTab = 'waafipay' | 'stripe';

interface StripeMetrics {
  total: number;
  succeeded: number;
  canceled: number;
  processing: number;
  requiresAction: number;
  revenueMinor: number;
  successRate: string;
  topCurrency: string;
}

function computeStripeMetrics(pis: StripePaymentIntent[]): StripeMetrics {
  const total = pis.length;
  const succeeded = pis.filter(p => p.status === 'succeeded').length;
  const canceled = pis.filter(p => p.status === 'canceled').length;
  const processing = pis.filter(p => p.status === 'processing').length;
  const requiresAction = pis.filter(p =>
    ['requires_payment_method', 'requires_confirmation', 'requires_action', 'requires_capture'].includes(p.status)
  ).length;

  const revenueMinor = pis
    .filter(p => p.status === 'succeeded')
    .reduce((sum, p) => sum + p.amount_minor, 0);

  const successRate = total > 0 ? ((succeeded / total) * 100).toFixed(1) : '0.0';

  // Find most-used currency
  const currencyCounts: Record<string, number> = {};
  pis.forEach(p => {
    currencyCounts[p.currency] = (currencyCounts[p.currency] ?? 0) + 1;
  });
  const topCurrency = Object.entries(currencyCounts)
    .sort((a, b) => b[1] - a[1])[0]?.[0]?.toUpperCase() ?? '—';

  return { total, succeeded, canceled, processing, requiresAction, revenueMinor, successRate, topCurrency };
}

export default function PaymentAnalyticsPage() {
  const { id: projectId } = useParams<{ id: string }>();
  const [activeTab, setActiveTab] = useState<GatewayTab>('waafipay');

  // ── WaafiPay analytics ─────────────────────────────────────────────────────
  const [analytics, setAnalytics] = useState<PaymentAnalytics | null>(null);
  const [waafiLoading, setWaafiLoading] = useState(true);
  const [waafiError, setWaafiError] = useState('');

  // ── Stripe analytics ───────────────────────────────────────────────────────
  const [stripeMetrics, setStripeMetrics] = useState<StripeMetrics | null>(null);
  const [stripeLoading, setStripeLoading] = useState(false);
  const [stripeError, setStripeError] = useState('');
  const [stripeLoaded, setStripeLoaded] = useState(false);

  useEffect(() => {
    if (!projectId) return;
    paymentSvc.getAnalytics(projectId)
      .then(res => setAnalytics(res.data.data ?? null))
      .catch(() => setWaafiError('Failed to load WaafiPay analytics'))
      .finally(() => setWaafiLoading(false));
  }, [projectId]);

  // Load Stripe metrics lazily when tab is switched
  useEffect(() => {
    if (activeTab !== 'stripe' || stripeLoaded || !projectId) return;
    setStripeLoading(true);
    // Fetch up to 200 payment intents to compute metrics
    paymentSvc.listStripePaymentIntents(projectId, { limit: 200, offset: 0 })
      .then(res => {
        const pis = res.data.data ?? [];
        setStripeMetrics(computeStripeMetrics(pis));
        setStripeLoaded(true);
      })
      .catch(() => setStripeError('Failed to load Stripe metrics'))
      .finally(() => setStripeLoading(false));
  }, [activeTab, stripeLoaded, projectId]);

  const tabBtnStyle = (active: boolean): React.CSSProperties => ({
    padding: '7px 18px',
    borderRadius: 'var(--radius-md)',
    border: active ? '1px solid var(--accent)' : '1px solid var(--border-default)',
    background: active ? 'var(--accent)' : 'transparent',
    color: active ? 'var(--text-on-accent)' : 'var(--text-secondary)',
    fontSize: 'var(--text-sm)',
    fontWeight: active ? 'var(--font-medium)' : undefined,
    cursor: 'pointer',
  });

  const cardStyle: React.CSSProperties = {
    padding: '20px 24px',
    borderRadius: 'var(--radius-md)',
    border: '1px solid var(--border-default)',
    background: 'var(--bg-card)',
  };

  // ── WaafiPay data ──────────────────────────────────────────────────────────
  const waafiTotal = analytics?.total_transactions ?? 0;
  const waafiApproved = analytics?.approved ?? 0;
  const waafiSuccessRate = waafiTotal > 0 ? ((waafiApproved / waafiTotal) * 100).toFixed(1) : '0.0';

  const waafiCards = analytics ? [
    { label: 'Total Transactions',  value: analytics.total_transactions,             accent: false },
    { label: 'Total Revenue (USD)', value: `$${analytics.total_revenue.toFixed(2)}`, accent: true  },
    { label: 'Success Rate',        value: `${waafiSuccessRate}%`,                   accent: true  },
    { label: 'Approved',            value: analytics.approved,                        accent: false },
    { label: 'Declined',            value: analytics.declined,                        accent: false },
    { label: 'Failed',              value: analytics.failed,                          accent: false },
    { label: 'Pending',             value: analytics.pending,                         accent: false },
    { label: 'Cancelled',           value: analytics.cancelled,                       accent: false },
    { label: 'Timed Out',           value: analytics.timeout,                         accent: false },
    { label: 'Refunds',             value: analytics.refunds,                         accent: false },
    { label: 'Reversals',           value: analytics.reversals,                       accent: false },
  ] : [];

  return (
    <div style={{ padding: 32, maxWidth: 960 }}>
      <div style={{ marginBottom: 24 }}>
        <h1 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>
          Analytics
        </h1>
        <p style={{ color: 'var(--text-secondary)', marginTop: 6, marginBottom: 0, fontSize: 'var(--text-sm)' }}>
          Aggregated payment metrics per gateway.
        </p>
      </div>

      {/* Gateway tabs */}
      <div style={{ display: 'flex', gap: 8, marginBottom: 28 }}>
        <button style={tabBtnStyle(activeTab === 'waafipay')} onClick={() => setActiveTab('waafipay')}>
          WaafiPay
        </button>
        <button style={tabBtnStyle(activeTab === 'stripe')} onClick={() => setActiveTab('stripe')}>
          Stripe
        </button>
      </div>

      {/* ── WaafiPay analytics ── */}
      {activeTab === 'waafipay' && (
        <>
          {waafiLoading && <div style={{ color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>Loading…</div>}
          {waafiError && (
            <div style={{ padding: '10px 16px', borderRadius: 'var(--radius-md)', background: 'var(--error-bg)', color: 'var(--error)', marginBottom: 24, fontSize: 'var(--text-sm)' }}>
              {waafiError}
            </div>
          )}
          {!waafiLoading && (
            <>
              <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(160px, 1fr))', gap: 14 }}>
                {waafiCards.map(({ label, value, accent }) => (
                  <div key={label} style={cardStyle}>
                    <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', marginBottom: 6 }}>{label}</div>
                    <div style={{ fontSize: 'var(--text-2xl)', fontWeight: 'var(--font-semibold)', color: accent ? 'var(--accent)' : 'var(--text-primary)' }}>
                      {value}
                    </div>
                  </div>
                ))}
              </div>

              {analytics && waafiTotal > 0 && (
                <div style={{ marginTop: 32 }}>
                  <div style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)', marginBottom: 12 }}>
                    Transaction Outcomes
                  </div>
                  <div style={{ display: 'flex', height: 20, borderRadius: 'var(--radius-md)', overflow: 'hidden', gap: 1 }}>
                    {[
                      { key: 'approved', color: 'var(--success)',       pct: (waafiApproved / waafiTotal) * 100 },
                      { key: 'declined', color: 'var(--error)',         pct: (analytics.declined / waafiTotal) * 100 },
                      { key: 'failed',   color: '#f97316',              pct: (analytics.failed / waafiTotal) * 100 },
                      { key: 'pending',  color: 'var(--warning)',       pct: (analytics.pending / waafiTotal) * 100 },
                      { key: 'other',    color: 'var(--text-tertiary)', pct: ((analytics.cancelled + analytics.timeout + analytics.expired) / waafiTotal) * 100 },
                    ].filter(s => s.pct > 0).map(s => (
                      <div key={s.key} title={`${s.key}: ${s.pct.toFixed(1)}%`}
                        style={{ background: s.color, width: `${s.pct}%`, minWidth: 2 }} />
                    ))}
                  </div>
                  <div style={{ display: 'flex', gap: 16, marginTop: 10, flexWrap: 'wrap' }}>
                    {[
                      { label: 'Approved', color: 'var(--success)' },
                      { label: 'Declined', color: 'var(--error)' },
                      { label: 'Failed',   color: '#f97316' },
                      { label: 'Pending',  color: 'var(--warning)' },
                      { label: 'Other',    color: 'var(--text-tertiary)' },
                    ].map(({ label, color }) => (
                      <div key={label} style={{ display: 'flex', alignItems: 'center', gap: 6, fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>
                        <span style={{ width: 10, height: 10, borderRadius: '50%', background: color, display: 'inline-block' }} />
                        {label}
                      </div>
                    ))}
                  </div>
                </div>
              )}
            </>
          )}
        </>
      )}

      {/* ── Stripe analytics ── */}
      {activeTab === 'stripe' && (
        <>
          {stripeLoading && <div style={{ color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>Loading Stripe metrics…</div>}
          {stripeError && (
            <div style={{ padding: '10px 16px', borderRadius: 'var(--radius-md)', background: 'var(--error-bg)', color: 'var(--error)', marginBottom: 24, fontSize: 'var(--text-sm)' }}>
              {stripeError}
            </div>
          )}
          {!stripeLoading && stripeMetrics && (
            <>
              <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(160px, 1fr))', gap: 14 }}>
                {[
                  { label: 'Payment Intents',   value: stripeMetrics.total,                                               accent: false },
                  { label: 'Revenue',           value: `${(stripeMetrics.revenueMinor / 100).toFixed(2)} ${stripeMetrics.topCurrency}`, accent: true },
                  { label: 'Success Rate',      value: `${stripeMetrics.successRate}%`,                                   accent: true  },
                  { label: 'Succeeded',         value: stripeMetrics.succeeded,                                           accent: false },
                  { label: 'Processing',        value: stripeMetrics.processing,                                          accent: false },
                  { label: 'Requires Action',   value: stripeMetrics.requiresAction,                                      accent: false },
                  { label: 'Canceled',          value: stripeMetrics.canceled,                                            accent: false },
                ].map(({ label, value, accent }) => (
                  <div key={label} style={cardStyle}>
                    <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', marginBottom: 6 }}>{label}</div>
                    <div style={{ fontSize: 'var(--text-2xl)', fontWeight: 'var(--font-semibold)', color: accent ? 'var(--accent)' : 'var(--text-primary)' }}>
                      {value}
                    </div>
                  </div>
                ))}
              </div>

              {stripeMetrics.total > 0 && (
                <div style={{ marginTop: 32 }}>
                  <div style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)', marginBottom: 12 }}>
                    Payment Intent Outcomes
                  </div>
                  <div style={{ display: 'flex', height: 20, borderRadius: 'var(--radius-md)', overflow: 'hidden', gap: 1 }}>
                    {[
                      { key: 'succeeded',       color: 'var(--success)',       pct: (stripeMetrics.succeeded / stripeMetrics.total) * 100 },
                      { key: 'canceled',        color: 'var(--error)',         pct: (stripeMetrics.canceled / stripeMetrics.total) * 100 },
                      { key: 'processing',      color: 'var(--warning)',       pct: (stripeMetrics.processing / stripeMetrics.total) * 100 },
                      { key: 'requires_action', color: 'var(--text-tertiary)', pct: (stripeMetrics.requiresAction / stripeMetrics.total) * 100 },
                    ].filter(s => s.pct > 0).map(s => (
                      <div key={s.key} title={`${s.key}: ${s.pct.toFixed(1)}%`}
                        style={{ background: s.color, width: `${s.pct}%`, minWidth: 2 }} />
                    ))}
                  </div>
                  <div style={{ display: 'flex', gap: 16, marginTop: 10, flexWrap: 'wrap' }}>
                    {[
                      { label: 'Succeeded',       color: 'var(--success)' },
                      { label: 'Canceled',        color: 'var(--error)' },
                      { label: 'Processing',      color: 'var(--warning)' },
                      { label: 'Requires Action', color: 'var(--text-tertiary)' },
                    ].map(({ label, color }) => (
                      <div key={label} style={{ display: 'flex', alignItems: 'center', gap: 6, fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>
                        <span style={{ width: 10, height: 10, borderRadius: '50%', background: color, display: 'inline-block' }} />
                        {label}
                      </div>
                    ))}
                  </div>
                </div>
              )}

              <div style={{ marginTop: 24, padding: '12px 16px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'var(--bg-card)', fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
                Metrics computed from the most recent 200 payment intents.
              </div>
            </>
          )}

          {!stripeLoading && !stripeMetrics && !stripeError && (
            <div style={{ padding: '40px', textAlign: 'center', color: 'var(--text-tertiary)', border: '1px dashed var(--border-default)', borderRadius: 'var(--radius-lg)', fontSize: 'var(--text-sm)' }}>
              No Stripe payment intents yet. Configure Stripe and start accepting payments.
            </div>
          )}
        </>
      )}
    </div>
  );
}
