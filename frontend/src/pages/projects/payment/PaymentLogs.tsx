import { useEffect, useState, useCallback } from 'react';
import { useParams } from 'react-router-dom';
import * as paymentSvc from '../../../services/payment.service';
import type { PaymentLog } from '../../../services/payment.service';

export default function PaymentLogs() {
  const { id: projectId } = useParams<{ id: string }>();

  const [logs, setLogs] = useState<PaymentLog[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [opFilter, setOpFilter] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [page, setPage] = useState(0);
  const [error, setError] = useState('');
  const limit = 20;

  const load = useCallback(() => {
    if (!projectId) return;
    setLoading(true);
    paymentSvc.listLogs(projectId, {
      operation: opFilter || undefined,
      status: (statusFilter as 'success' | 'error') || undefined,
      limit,
      offset: page * limit,
    }).then(res => {
      const d = res.data.data!;
      setLogs(d.logs ?? []);
      setTotal(d.total ?? 0);
    }).catch(() => setError('Failed to load logs'))
      .finally(() => setLoading(false));
  }, [projectId, opFilter, statusFilter, page]);

  useEffect(() => { load(); }, [load]);

  const selectStyle: React.CSSProperties = {
    height: 36,
    padding: '0 12px',
    borderRadius: 'var(--radius-md)',
    border: '1px solid var(--border-control)',
    background: 'var(--bg-input)',
    color: 'var(--text-primary)',
    fontSize: 'var(--text-sm)',
  };

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 32px)', maxWidth: 1360 }}>
      <div style={{ marginBottom: 20, display: 'flex', justifyContent: 'space-between', alignItems: 'flex-end', flexWrap: 'wrap', gap: 12 }}>
        <div>
          <h1 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0, letterSpacing: '-0.02em' }}>
            Audit Logs
          </h1>
          <p style={{ color: 'var(--text-secondary)', marginTop: 4, marginBottom: 0, fontSize: 'var(--text-sm)' }}>
            Outbound API request log — credentials are never recorded.
          </p>
        </div>
        <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap' }}>
          <select aria-label="Filter payment logs by operation" style={selectStyle} value={opFilter} onChange={e => { setOpFilter(e.target.value); setPage(0); }}>
            <option value="">All Operations</option>
            <option value="purchase">Purchase</option>
            <option value="reversal">Reversal</option>
            <option value="refund">Refund</option>
            <option value="preauthorize">Preauthorize</option>
            <option value="commit">Commit</option>
            <option value="cancel">Cancel</option>
            <option value="hpp_purchase">HPP Purchase</option>
            <option value="hpp_refund">HPP Refund</option>
            <option value="transaction_lookup">Lookup</option>
          </select>
          <select aria-label="Filter payment logs by status" style={selectStyle} value={statusFilter} onChange={e => { setStatusFilter(e.target.value); setPage(0); }}>
            <option value="">All Statuses</option>
            <option value="success">Success</option>
            <option value="error">Error</option>
          </select>
          <button type="button" onClick={load} style={{ ...selectStyle, background: 'var(--bg-surface)', borderColor: 'var(--border-subtle)', cursor: 'pointer' }}>Refresh</button>
        </div>
      </div>

      {error && (
        <div style={{ padding: '10px 16px', borderRadius: 'var(--radius-md)', background: 'var(--status-danger-bg)', color: 'var(--status-danger-fg)', marginBottom: 16, fontSize: 'var(--text-sm)' }}>
          {error}
        </div>
      )}

      <div style={{ border: '1px solid var(--border-subtle)', borderRadius: 'var(--radius-lg)', background: 'var(--bg-surface)', overflowX: 'auto' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 'var(--text-sm)' }}>
          <thead>
            <tr style={{ background: 'var(--bg-subtle)' }}>
              {['Operation', 'Status', 'Duration', 'Error', 'Time'].map(h => (
                <th key={h} style={{ padding: '10px 14px', textAlign: 'left', fontWeight: 'var(--font-semibold)', color: 'var(--text-muted)', fontSize: '0.72rem', textTransform: 'uppercase', letterSpacing: '0.05em', borderBottom: '1px solid var(--border-subtle)', whiteSpace: 'nowrap' }}>
                  {h}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {loading ? (
              <tr><td colSpan={5} style={{ padding: 32, textAlign: 'center', color: 'var(--text-secondary)' }}>Loading…</td></tr>
            ) : logs.length === 0 ? (
              <tr><td colSpan={5} style={{ padding: 32, textAlign: 'center', color: 'var(--text-tertiary)' }}>No logs yet.</td></tr>
            ) : logs.map((l, i) => (
              <tr key={l.id} style={{ borderBottom: i < logs.length - 1 ? '1px solid var(--border-subtle)' : 'none' }}>
                <td style={{ padding: '10px 14px', color: 'var(--text-primary)', textTransform: 'capitalize' }}>
                  {l.operation.replace(/_/g, ' ')}
                </td>
                <td style={{ padding: '10px 14px' }}>
                  <span style={{
                    padding: '2px 8px', borderRadius: 999, fontSize: '0.7rem', fontWeight: 'var(--font-medium)',
                    background: l.status === 'success' ? 'var(--success-bg)' : 'var(--error-bg)',
                    color: l.status === 'success' ? 'var(--success)' : 'var(--error)',
                  }}>
                    {l.status}
                  </span>
                </td>
                <td style={{ padding: '10px 14px', color: 'var(--text-secondary)' }}>
                  {l.duration_ms}ms
                </td>
                <td style={{ padding: '10px 14px', color: 'var(--error)', fontSize: 'var(--text-xs)', maxWidth: 260, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                  {l.error || '—'}
                </td>
                <td style={{ padding: '10px 14px', color: 'var(--text-tertiary)', whiteSpace: 'nowrap', fontSize: 'var(--text-xs)' }}>
                  {new Date(l.created_at).toLocaleString()}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {total > limit && (
        <div style={{ marginTop: 16, display: 'flex', gap: 8, justifyContent: 'center' }}>
          <button onClick={() => setPage(p => Math.max(0, p - 1))} disabled={page === 0}
            style={{ padding: '6px 14px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'var(--bg-card)', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', cursor: 'pointer', opacity: page === 0 ? 0.4 : 1 }}>
            Previous
          </button>
          <span style={{ padding: '6px 14px', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>
            Page {page + 1} of {Math.ceil(total / limit)}
          </span>
          <button onClick={() => setPage(p => p + 1)} disabled={(page + 1) * limit >= total}
            style={{ padding: '6px 14px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'var(--bg-card)', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', cursor: 'pointer', opacity: (page + 1) * limit >= total ? 0.4 : 1 }}>
            Next
          </button>
        </div>
      )}
    </div>
  );
}
