import { useEffect, useState, useCallback } from 'react';
import { useParams } from 'react-router-dom';
import * as paymentSvc from '../../../services/payment.service';
import type {
  PaymentTransaction,
  TransactionOperation,
  TransactionStatus,
  StripePaymentIntent,
} from '../../../services/payment.service';

type GatewayFilter = 'waafipay' | 'stripe';

const WAAFI_STATUS_COLORS: Record<string, string> = {
  approved:  'var(--success)',
  declined:  'var(--error)',
  failed:    'var(--error)',
  pending:   'var(--warning)',
  cancelled: 'var(--text-tertiary)',
  expired:   'var(--text-tertiary)',
  timeout:   'var(--warning)',
  unknown:   'var(--text-tertiary)',
};

const STRIPE_STATUS_COLORS: Record<string, string> = {
  succeeded:               'var(--success)',
  requires_payment_method: 'var(--warning)',
  requires_confirmation:   'var(--warning)',
  requires_action:         'var(--warning)',
  processing:              'var(--warning)',
  requires_capture:        'var(--warning)',
  canceled:                'var(--text-tertiary)',
};

function formatAmount(minorAmount: number, currency: string): string {
  const major = minorAmount / 100;
  return `${major.toFixed(2)} ${currency.toUpperCase()}`;
}

export default function PaymentTransactions() {
  const { id: projectId } = useParams<{ id: string }>();

  const [gateway, setGateway] = useState<GatewayFilter>('waafipay');
  const [page, setPage] = useState(0);
  const limit = 20;

  // ── WaafiPay state ─────────────────────────────────────────────────────────
  const [waafiTransactions, setWaafiTransactions] = useState<PaymentTransaction[]>([]);
  const [waafiTotal, setWaafiTotal] = useState(0);
  const [waafiLoading, setWaafiLoading] = useState(false);
  const [waafiError, setWaafiError] = useState('');
  const [opFilter, setOpFilter] = useState<TransactionOperation | ''>('');
  const [statusFilter, setStatusFilter] = useState<TransactionStatus | ''>('');

  // ── Stripe state ───────────────────────────────────────────────────────────
  const [stripePaymentIntents, setStripePaymentIntents] = useState<StripePaymentIntent[]>([]);
  const [stripeLoading, setStripeLoading] = useState(false);
  const [stripeError, setStripeError] = useState('');

  // ── Load WaafiPay transactions ─────────────────────────────────────────────
  const loadWaafi = useCallback(() => {
    if (!projectId) return;
    setWaafiLoading(true);
    paymentSvc.listTransactions(projectId, {
      operation: opFilter || undefined,
      status: statusFilter || undefined,
      limit,
      offset: page * limit,
    }).then(res => {
      const d = res.data.data!;
      setWaafiTransactions(d.transactions ?? []);
      setWaafiTotal(d.total ?? 0);
    }).catch(() => setWaafiError('Failed to load WaafiPay transactions'))
      .finally(() => setWaafiLoading(false));
  }, [projectId, opFilter, statusFilter, page]);

  // ── Load Stripe payment intents ────────────────────────────────────────────
  const loadStripe = useCallback(() => {
    if (!projectId) return;
    setStripeLoading(true);
    paymentSvc.listStripePaymentIntents(projectId, { limit, offset: page * limit })
      .then(res => {
        setStripePaymentIntents(res.data.data ?? []);
      }).catch(() => setStripeError('Failed to load Stripe payment intents'))
      .finally(() => setStripeLoading(false));
  }, [projectId, page]);

  useEffect(() => {
    if (gateway === 'waafipay') loadWaafi();
    else loadStripe();
  }, [gateway, loadWaafi, loadStripe]);

  const selectStyle: React.CSSProperties = {
    padding: '6px 10px',
    borderRadius: 'var(--radius-md)',
    border: '1px solid var(--border-default)',
    background: 'var(--bg-input)',
    color: 'var(--text-primary)',
    fontSize: 'var(--text-sm)',
  };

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

  const switchGateway = (gw: GatewayFilter) => {
    setGateway(gw);
    setPage(0);
    setWaafiError('');
    setStripeError('');
  };

  const stripeStatusBg = (status: string) => {
    if (status === 'succeeded') return 'var(--success-bg)';
    if (status === 'canceled') return 'var(--bg-tertiary)';
    return 'var(--warning-bg, var(--bg-tertiary))';
  };

  const waafiStatusBg = (status: string) => {
    if (status === 'approved') return 'var(--success-bg)';
    if (status === 'declined' || status === 'failed') return 'var(--error-bg)';
    return 'var(--bg-tertiary)';
  };

  return (
    <div style={{ padding: 32 }}>
      <div style={{ marginBottom: 20 }}>
        <h1 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>
          Transactions
        </h1>
        <p style={{ color: 'var(--text-secondary)', marginTop: 4, marginBottom: 0, fontSize: 'var(--text-sm)' }}>
          Payment records across all gateways.
        </p>
      </div>

      {/* Gateway tabs + filters */}
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 12, marginBottom: 20 }}>
        <div style={{ display: 'flex', gap: 8 }}>
          <button style={tabBtnStyle(gateway === 'waafipay')} onClick={() => switchGateway('waafipay')}>
            WaafiPay
          </button>
          <button style={tabBtnStyle(gateway === 'stripe')} onClick={() => switchGateway('stripe')}>
            Stripe
          </button>
        </div>

        <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap' }}>
          {gateway === 'waafipay' && (
            <>
              <select style={selectStyle} value={opFilter} onChange={e => { setOpFilter(e.target.value as any); setPage(0); }}>
                <option value="">All Operations</option>
                <option value="purchase">Purchase</option>
                <option value="reversal">Reversal</option>
                <option value="refund">Refund</option>
                <option value="preauthorize">Preauthorize</option>
                <option value="commit">Commit</option>
                <option value="cancel">Cancel</option>
                <option value="hpp_purchase">HPP Purchase</option>
                <option value="hpp_refund">HPP Refund</option>
              </select>
              <select style={selectStyle} value={statusFilter} onChange={e => { setStatusFilter(e.target.value as any); setPage(0); }}>
                <option value="">All Statuses</option>
                <option value="approved">Approved</option>
                <option value="declined">Declined</option>
                <option value="failed">Failed</option>
                <option value="pending">Pending</option>
                <option value="cancelled">Cancelled</option>
                <option value="timeout">Timeout</option>
              </select>
            </>
          )}
          <button
            onClick={() => gateway === 'waafipay' ? loadWaafi() : loadStripe()}
            style={{ ...selectStyle, cursor: 'pointer' }}
          >
            Refresh
          </button>
        </div>
      </div>

      {/* ── WaafiPay table ── */}
      {gateway === 'waafipay' && (
        <>
          <div style={{ marginBottom: 12, fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
            {waafiTotal} records
          </div>
          {waafiError && (
            <div style={{ padding: '10px 16px', borderRadius: 'var(--radius-md)', background: 'var(--error-bg)', color: 'var(--error)', marginBottom: 16, fontSize: 'var(--text-sm)' }}>
              {waafiError}
            </div>
          )}
          <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', overflow: 'hidden' }}>
            <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 'var(--text-sm)' }}>
              <thead>
                <tr style={{ background: 'var(--bg-tertiary)' }}>
                  {['Reference', 'Operation', 'Amount', 'Phone', 'Status', 'Gateway Tx ID', 'Date'].map(h => (
                    <th key={h} style={{ padding: '10px 14px', textAlign: 'left', fontWeight: 'var(--font-medium)', color: 'var(--text-secondary)', fontSize: 'var(--text-xs)', borderBottom: '1px solid var(--border-default)', whiteSpace: 'nowrap' }}>
                      {h}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {waafiLoading ? (
                  <tr><td colSpan={7} style={{ padding: 32, textAlign: 'center', color: 'var(--text-secondary)' }}>Loading…</td></tr>
                ) : waafiTransactions.length === 0 ? (
                  <tr><td colSpan={7} style={{ padding: 32, textAlign: 'center', color: 'var(--text-tertiary)' }}>No WaafiPay transactions yet.</td></tr>
                ) : waafiTransactions.map((t, i) => (
                  <tr key={t.id} style={{ borderBottom: i < waafiTransactions.length - 1 ? '1px solid var(--border-subtle)' : 'none' }}>
                    <td style={{ padding: '10px 14px', color: 'var(--text-primary)', fontFamily: 'monospace', fontSize: '0.75rem' }}>
                      {t.reference_id || '—'}
                    </td>
                    <td style={{ padding: '10px 14px', color: 'var(--text-secondary)', textTransform: 'capitalize' }}>
                      {t.operation.replace(/_/g, ' ')}
                    </td>
                    <td style={{ padding: '10px 14px', color: 'var(--text-primary)' }}>
                      {t.amount != null ? `${t.amount.toFixed(2)} ${t.currency}` : '—'}
                    </td>
                    <td style={{ padding: '10px 14px', color: 'var(--text-secondary)', fontFamily: 'monospace', fontSize: '0.75rem' }}>
                      {t.phone || '—'}
                    </td>
                    <td style={{ padding: '10px 14px' }}>
                      <span style={{
                        padding: '2px 8px', borderRadius: 999, fontSize: '0.7rem', fontWeight: 'var(--font-medium)',
                        color: WAAFI_STATUS_COLORS[t.status] ?? 'var(--text-tertiary)',
                        background: waafiStatusBg(t.status),
                      }}>
                        {t.status}
                      </span>
                    </td>
                    <td style={{ padding: '10px 14px', color: 'var(--text-tertiary)', fontFamily: 'monospace', fontSize: '0.7rem' }}>
                      {t.transaction_id || '—'}
                    </td>
                    <td style={{ padding: '10px 14px', color: 'var(--text-tertiary)', whiteSpace: 'nowrap' }}>
                      {new Date(t.created_at).toLocaleString()}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {waafiTotal > limit && (
            <div style={{ marginTop: 16, display: 'flex', gap: 8, justifyContent: 'center' }}>
              <button onClick={() => setPage(p => Math.max(0, p - 1))} disabled={page === 0}
                style={{ padding: '6px 14px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'var(--bg-card)', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', cursor: 'pointer', opacity: page === 0 ? 0.4 : 1 }}>
                Previous
              </button>
              <span style={{ padding: '6px 14px', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>
                Page {page + 1} of {Math.ceil(waafiTotal / limit)}
              </span>
              <button onClick={() => setPage(p => p + 1)} disabled={(page + 1) * limit >= waafiTotal}
                style={{ padding: '6px 14px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'var(--bg-card)', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', cursor: 'pointer', opacity: (page + 1) * limit >= waafiTotal ? 0.4 : 1 }}>
                Next
              </button>
            </div>
          )}
        </>
      )}

      {/* ── Stripe table ── */}
      {gateway === 'stripe' && (
        <>
          <div style={{ marginBottom: 12, fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
            {stripePaymentIntents.length} payment intents
          </div>
          {stripeError && (
            <div style={{ padding: '10px 16px', borderRadius: 'var(--radius-md)', background: 'var(--error-bg)', color: 'var(--error)', marginBottom: 16, fontSize: 'var(--text-sm)' }}>
              {stripeError}
            </div>
          )}
          <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', overflow: 'hidden' }}>
            <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 'var(--text-sm)' }}>
              <thead>
                <tr style={{ background: 'var(--bg-tertiary)' }}>
                  {['Stripe PI ID', 'Order ID', 'Amount', 'Currency', 'Capture', 'Status', 'Date'].map(h => (
                    <th key={h} style={{ padding: '10px 14px', textAlign: 'left', fontWeight: 'var(--font-medium)', color: 'var(--text-secondary)', fontSize: 'var(--text-xs)', borderBottom: '1px solid var(--border-default)', whiteSpace: 'nowrap' }}>
                      {h}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {stripeLoading ? (
                  <tr><td colSpan={7} style={{ padding: 32, textAlign: 'center', color: 'var(--text-secondary)' }}>Loading…</td></tr>
                ) : stripePaymentIntents.length === 0 ? (
                  <tr><td colSpan={7} style={{ padding: 32, textAlign: 'center', color: 'var(--text-tertiary)' }}>No Stripe payment intents yet.</td></tr>
                ) : stripePaymentIntents.map((pi, i) => (
                  <tr key={pi.id} style={{ borderBottom: i < stripePaymentIntents.length - 1 ? '1px solid var(--border-subtle)' : 'none' }}>
                    <td style={{ padding: '10px 14px', color: 'var(--text-primary)', fontFamily: 'monospace', fontSize: '0.7rem' }}>
                      {pi.stripe_pi_id}
                    </td>
                    <td style={{ padding: '10px 14px', color: 'var(--text-secondary)', fontFamily: 'monospace', fontSize: '0.75rem' }}>
                      {pi.order_id || '—'}
                    </td>
                    <td style={{ padding: '10px 14px', color: 'var(--text-primary)' }}>
                      {formatAmount(pi.amount_minor, pi.currency)}
                    </td>
                    <td style={{ padding: '10px 14px', color: 'var(--text-secondary)', textTransform: 'uppercase', fontSize: 'var(--text-xs)' }}>
                      {pi.currency}
                    </td>
                    <td style={{ padding: '10px 14px', color: 'var(--text-tertiary)', textTransform: 'capitalize' }}>
                      {pi.capture_method}
                    </td>
                    <td style={{ padding: '10px 14px' }}>
                      <span style={{
                        padding: '2px 8px', borderRadius: 999, fontSize: '0.7rem', fontWeight: 'var(--font-medium)',
                        color: STRIPE_STATUS_COLORS[pi.status] ?? 'var(--text-tertiary)',
                        background: stripeStatusBg(pi.status),
                      }}>
                        {pi.status.replace(/_/g, ' ')}
                      </span>
                    </td>
                    <td style={{ padding: '10px 14px', color: 'var(--text-tertiary)', whiteSpace: 'nowrap' }}>
                      {new Date(pi.created_at).toLocaleString()}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {stripePaymentIntents.length === limit && (
            <div style={{ marginTop: 16, display: 'flex', gap: 8, justifyContent: 'center' }}>
              <button onClick={() => setPage(p => Math.max(0, p - 1))} disabled={page === 0}
                style={{ padding: '6px 14px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'var(--bg-card)', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', cursor: 'pointer', opacity: page === 0 ? 0.4 : 1 }}>
                Previous
              </button>
              <span style={{ padding: '6px 14px', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>
                Page {page + 1}
              </span>
              <button onClick={() => setPage(p => p + 1)}
                style={{ padding: '6px 14px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'var(--bg-card)', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', cursor: 'pointer' }}>
                Next
              </button>
            </div>
          )}
        </>
      )}
    </div>
  );
}
