import { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import * as paymentSvc from '../../../services/payment.service';
import type { PaymentGateway, PaymentAnalytics, StripeGateway } from '../../../services/payment.service';

export default function PaymentOverview() {
  const { id: projectId } = useParams<{ id: string }>();
  const navigate = useNavigate();

  const [waafiGateway, setWaafiGateway] = useState<PaymentGateway | null>(null);
  const [stripeGateway, setStripeGateway] = useState<StripeGateway | null>(null);
  const [stripeConfigured, setStripeConfigured] = useState(false);
  const [analytics, setAnalytics] = useState<PaymentAnalytics | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    if (!projectId) return;
    Promise.all([
      paymentSvc.getGateway(projectId).catch(() => null),
      paymentSvc.getStripeGateway(projectId).catch(() => null),
      paymentSvc.getAnalytics(projectId).catch(() => null),
    ]).then(([gwRes, stripeRes, aRes]) => {
      if (gwRes?.data?.data) setWaafiGateway(gwRes.data.data);
      if (stripeRes?.data?.data) {
        setStripeGateway(stripeRes.data.data);
        setStripeConfigured(true);
      }
      if (aRes?.data?.data) setAnalytics(aRes.data.data);
      setLoading(false);
    }).catch(() => {
      setError('Failed to load payment overview');
      setLoading(false);
    });
  }, [projectId]);

  const healthColor = (status: string) => {
    if (status === 'healthy') return 'var(--success)';
    if (status === 'unhealthy') return 'var(--error)';
    return 'var(--text-tertiary)';
  };


  const statusBg = (status: string) =>
    status === 'active' ? 'var(--success-bg)' : 'var(--bg-tertiary)';

  const statusColor = (status: string) =>
    status === 'active' ? 'var(--success)' : 'var(--text-tertiary)';

  if (loading) return (
    <div style={{ padding: 32, color: 'var(--text-secondary)' }}>Loading…</div>
  );

  return (
    <div style={{ padding: 32, maxWidth: 960 }}>
      <div style={{ marginBottom: 24 }}>
        <h1 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>
          Payment Gateways
        </h1>
        <p style={{ color: 'var(--text-secondary)', marginTop: 6, marginBottom: 0, fontSize: 'var(--text-sm)' }}>
          Manage your payment gateways. Configure WaafiPay and Stripe to accept payments.
        </p>
      </div>

      {error && (
        <div style={{ padding: '12px 16px', borderRadius: 'var(--radius-md)', background: 'var(--error-bg)', color: 'var(--error)', marginBottom: 24, fontSize: 'var(--text-sm)' }}>
          {error}
        </div>
      )}

      {/* Gateway cards — side by side */}
      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 16, marginBottom: 28 }}>

        {/* WaafiPay card */}
        <div style={{
          border: '1px solid var(--border-default)',
          borderRadius: 'var(--radius-lg)',
          padding: 22,
          background: 'var(--bg-card)',
        }}>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', marginBottom: 12 }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
              <div style={{
                width: 32, height: 32, borderRadius: 'var(--radius-md)',
                background: 'var(--bg-tertiary)',
                display: 'flex', alignItems: 'center', justifyContent: 'center',
                fontSize: '1rem',
              }}>
                W
              </div>
              <span style={{ fontSize: 'var(--text-base)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
                WaafiPay
              </span>
            </div>
            {waafiGateway ? (
              <span style={{
                fontSize: '0.7rem', fontWeight: 'var(--font-medium)',
                padding: '2px 8px', borderRadius: 999,
                background: statusBg(waafiGateway.status),
                color: statusColor(waafiGateway.status),
              }}>
                {waafiGateway.status === 'active' ? 'Active' : 'Inactive'}
              </span>
            ) : (
              <span style={{ fontSize: '0.7rem', padding: '2px 8px', borderRadius: 999, background: 'var(--bg-tertiary)', color: 'var(--text-tertiary)' }}>
                Not configured
              </span>
            )}
          </div>

          <p style={{ color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', margin: '0 0 10px' }}>
            {waafiGateway
              ? `Merchant UID: ${waafiGateway.merchant_uid}`
              : 'EVC Plus, ZAAD, eDahab, and Sahal. Not configured yet.'}
          </p>

          {waafiGateway && (
            <div style={{ display: 'flex', flexWrap: 'wrap', gap: 10, marginBottom: 12 }}>
              <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', textTransform: 'capitalize' }}>
                {waafiGateway.environment}
              </span>
              <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>·</span>
              <span style={{ fontSize: 'var(--text-xs)', color: healthColor(waafiGateway.health_status), display: 'flex', alignItems: 'center', gap: 4 }}>
                <span style={{ width: 6, height: 6, borderRadius: '50%', background: healthColor(waafiGateway.health_status), display: 'inline-block' }} />
                {waafiGateway.health_status === 'healthy' ? 'Connected' : waafiGateway.health_message || waafiGateway.health_status}
              </span>
            </div>
          )}

          <button
            onClick={() => navigate(`/dashboard/projects/${projectId}/payment/gateways`)}
            style={{
              padding: '7px 16px',
              borderRadius: 'var(--radius-md)',
              background: waafiGateway ? 'transparent' : 'var(--accent)',
              color: waafiGateway ? 'var(--text-secondary)' : 'var(--text-on-accent)',
              border: waafiGateway ? '1px solid var(--border-default)' : 'none',
              fontSize: 'var(--text-sm)',
              fontWeight: 'var(--font-medium)',
              cursor: 'pointer',
              width: '100%',
              marginTop: 4,
            }}
          >
            {waafiGateway ? 'Manage WaafiPay' : 'Set Up WaafiPay'}
          </button>
        </div>

        {/* Stripe card */}
        <div style={{
          border: stripeConfigured ? '1px solid var(--border-default)' : '1px dashed var(--border-default)',
          borderRadius: 'var(--radius-lg)',
          padding: 22,
          background: 'var(--bg-card)',
        }}>
          <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', marginBottom: 12 }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
              <div style={{
                width: 32, height: 32, borderRadius: 'var(--radius-md)',
                background: '#635BFF22',
                display: 'flex', alignItems: 'center', justifyContent: 'center',
                fontSize: '1rem', color: '#635BFF',
              }}>
                S
              </div>
              <span style={{ fontSize: 'var(--text-base)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
                Stripe
              </span>
            </div>
            {stripeGateway ? (
              <span style={{
                fontSize: '0.7rem', fontWeight: 'var(--font-medium)',
                padding: '2px 8px', borderRadius: 999,
                background: statusBg(stripeGateway.status),
                color: statusColor(stripeGateway.status),
              }}>
                {stripeGateway.status === 'active' ? 'Active' : 'Inactive'}
              </span>
            ) : (
              <span style={{ fontSize: '0.7rem', padding: '2px 8px', borderRadius: 999, background: 'var(--bg-tertiary)', color: 'var(--text-tertiary)' }}>
                Not configured
              </span>
            )}
          </div>

          <p style={{ color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', margin: '0 0 10px' }}>
            {stripeGateway
              ? `Publishable Key: ${stripeGateway.publishable_key.slice(0, 8)}…`
              : 'Stripe gateway is not configured.'}
          </p>

          {stripeGateway && (
            <div style={{ display: 'flex', flexWrap: 'wrap', gap: 10, marginBottom: 12 }}>
              <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', textTransform: 'capitalize' }}>
                {stripeGateway.environment}
              </span>
              {stripeGateway.has_restricted_key && (
                <>
                  <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>·</span>
                  <span style={{ fontSize: 'var(--text-xs)', color: 'var(--success)' }}>✓ Restricted Key</span>
                </>
              )}
              {stripeGateway.has_webhook_secret && (
                <>
                  <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>·</span>
                  <span style={{ fontSize: 'var(--text-xs)', color: 'var(--success)' }}>✓ Webhook Secret</span>
                </>
              )}
            </div>
          )}

          <button
            onClick={() => navigate(`/dashboard/projects/${projectId}/payment/gateways`, { state: { tab: 'stripe' } })}
            style={{
              padding: '7px 16px',
              borderRadius: 'var(--radius-md)',
              background: stripeConfigured ? 'transparent' : 'var(--accent)',
              color: stripeConfigured ? 'var(--text-secondary)' : 'var(--text-on-accent)',
              border: stripeConfigured ? '1px solid var(--border-default)' : 'none',
              fontSize: 'var(--text-sm)',
              fontWeight: 'var(--font-medium)',
              cursor: 'pointer',
              width: '100%',
              marginTop: 4,
            }}
          >
            {stripeConfigured ? 'Manage Stripe' : 'Set Up Stripe'}
          </button>
        </div>
      </div>

      {/* WaafiPay Analytics summary */}
      {analytics && (
        <div style={{ marginBottom: 24 }}>
          <div style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-secondary)', marginBottom: 12 }}>
            WaafiPay — Transaction Summary
          </div>
          <div style={{
            display: 'grid',
            gridTemplateColumns: 'repeat(auto-fit, minmax(140px, 1fr))',
            gap: 12,
          }}>
            {[
              { label: 'Total Transactions', value: analytics.total_transactions },
              { label: 'Revenue', value: `$${analytics.total_revenue.toFixed(2)}` },
              { label: 'Approved', value: analytics.approved },
              { label: 'Declined', value: analytics.declined },
              { label: 'Refunds', value: analytics.refunds },
              { label: 'Reversals', value: analytics.reversals },
            ].map(({ label, value }) => (
              <div key={label} style={{
                padding: '14px 18px',
                borderRadius: 'var(--radius-md)',
                border: '1px solid var(--border-default)',
                background: 'var(--bg-card)',
              }}>
                <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', marginBottom: 4 }}>{label}</div>
                <div style={{ fontSize: 'var(--text-lg)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>{value}</div>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* Quick links */}
      <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap' }}>
        {[
          { label: 'Transactions', path: 'transactions' },
          { label: 'Audit Logs',   path: 'logs' },
          { label: 'Analytics',    path: 'analytics' },
        ].map(({ label, path }) => (
          <button
            key={path}
            onClick={() => navigate(`/dashboard/projects/${projectId}/payment/${path}`)}
            style={{
              padding: '7px 16px',
              borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-default)',
              background: 'var(--bg-card)',
              color: 'var(--text-secondary)',
              fontSize: 'var(--text-sm)',
              cursor: 'pointer',
            }}
          >
            {label}
          </button>
        ))}
      </div>
    </div>
  );
}
