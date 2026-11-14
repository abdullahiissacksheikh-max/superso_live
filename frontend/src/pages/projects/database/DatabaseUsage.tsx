import { useState, useEffect, useCallback } from 'react';
import { useParams } from 'react-router-dom';
import { databaseService } from '../../../services/database.service';
import type { UsageDaily } from '../../../types/database.types';

function fmtBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
  if (bytes < 1024 * 1024 * 1024) return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
  return `${(bytes / (1024 * 1024 * 1024)).toFixed(2)} GB`;
}

function fmtNum(n: number): string {
  if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(1)}M`;
  if (n >= 1_000) return `${(n / 1_000).toFixed(1)}K`;
  return String(n);
}

function sum(rows: UsageDaily[], key: keyof UsageDaily): number {
  return rows.reduce((a, r) => a + (r[key] as number), 0);
}

function StatCard({ label, value }: { label: string; value: string }) {
  return (
    <div style={{
      padding: '16px 18px',
      borderRadius: 'var(--radius-lg)',
      border: '1px solid var(--border-default)',
      backgroundColor: 'var(--bg-secondary)',
    }}>
      <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', marginBottom: 6, textTransform: 'uppercase', letterSpacing: '0.05em', fontWeight: 'var(--font-medium)' }}>
        {label}
      </div>
      <div style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-bold)', color: 'var(--text-primary)' }}>
        {value}
      </div>
    </div>
  );
}

export default function DatabaseUsage() {
  const { id: projectId } = useParams<{ id: string }>();

  const [rows, setRows] = useState<UsageDaily[]>([]);
  const [loading, setLoading] = useState(true);
  const [err, setErr] = useState<string | null>(null);

  // Range state
  const now = new Date();
  const daysAgo30 = new Date(now);
  daysAgo30.setDate(now.getDate() - 29);
  const fmt = (d: Date) => d.toISOString().slice(0, 10);

  const [fromDate, setFromDate] = useState(fmt(daysAgo30));
  const [toDate, setToDate] = useState(fmt(now));

  const fetchUsage = useCallback(() => {
    if (!projectId) return;
    setLoading(true);
    databaseService.getUsage(projectId, fromDate, toDate)
      .then(setRows)
      .catch((e) => setErr(e instanceof Error ? e.message : 'Failed to load usage'))
      .finally(() => setLoading(false));
  }, [projectId, fromDate, toDate]);

  useEffect(() => { fetchUsage(); }, [fetchUsage]);

  const inputStyle: React.CSSProperties = {
    padding: '7px 10px',
    borderRadius: 'var(--radius-md)',
    border: '1px solid var(--border-default)',
    backgroundColor: 'var(--bg-primary)',
    color: 'var(--text-primary)',
    fontSize: 'var(--text-sm)',
    outline: 'none',
  };

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)', maxWidth: 1000 }}>
      <div style={{ marginBottom: 24 }}>
        <h1 style={{ margin: 0, fontSize: 'var(--text-lg)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
          Usage
        </h1>
        <p style={{ margin: '6px 0 0', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
          Daily database activity metrics.
        </p>
      </div>

      {/* Date range */}
      <div style={{ display: 'flex', gap: 12, alignItems: 'center', marginBottom: 24 }}>
        <input type="date" style={inputStyle} value={fromDate} onChange={(e) => setFromDate(e.target.value)} />
        <span style={{ color: 'var(--text-tertiary)', fontSize: 'var(--text-sm)' }}>to</span>
        <input type="date" style={inputStyle} value={toDate} onChange={(e) => setToDate(e.target.value)} />
        <button
          style={{ padding: '7px 16px', borderRadius: 'var(--radius-md)', border: 'none', backgroundColor: 'var(--accent-primary)', color: 'var(--text-on-accent)', fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', cursor: 'pointer' }}
          onClick={fetchUsage}
        >
          Apply
        </button>
      </div>

      {loading && <div style={{ color: 'var(--text-tertiary)', fontSize: 'var(--text-sm)' }}>Loading…</div>}
      {err && <p style={{ color: 'var(--error)' }}>{err}</p>}

      {!loading && rows.length > 0 && (
        <>
          {/* Aggregate stats */}
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(150px, 1fr))', gap: 12, marginBottom: 28 }}>
            <StatCard label="Reads" value={fmtNum(sum(rows, 'reads'))} />
            <StatCard label="Writes" value={fmtNum(sum(rows, 'writes'))} />
            <StatCard label="Deletes" value={fmtNum(sum(rows, 'deletes'))} />
            <StatCard label="Queries" value={fmtNum(sum(rows, 'queries'))} />
            <StatCard label="Requests" value={fmtNum(sum(rows, 'requests'))} />
            <StatCard label="Errors" value={fmtNum(sum(rows, 'errors'))} />
            <StatCard label="Bandwidth" value={fmtBytes(sum(rows, 'bandwidth_bytes'))} />
            <StatCard label="SDK Requests" value={fmtNum(sum(rows, 'sdk_requests'))} />
          </div>

          {/* Table */}
          <div style={{
            border: '1px solid var(--border-default)',
            borderRadius: 'var(--radius-lg)',
            overflow: 'auto',
          }}>
            <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 'var(--text-sm)' }}>
              <thead>
                <tr style={{ backgroundColor: 'var(--bg-overlay)' }}>
                  {['Date', 'Reads', 'Writes', 'Deletes', 'Queries', 'Requests', 'Errors', 'Bandwidth', 'SDK'].map((h) => (
                    <th key={h} style={{ padding: '8px 12px', textAlign: 'left', fontWeight: 'var(--font-medium)', color: 'var(--text-secondary)', borderBottom: '1px solid var(--border-default)', whiteSpace: 'nowrap' }}>
                      {h}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {[...rows].reverse().map((row, i) => (
                  <tr key={row.id} style={{ borderBottom: i < rows.length - 1 ? '1px solid var(--border-default)' : 'none' }}>
                    <td style={{ padding: '8px 12px', color: 'var(--text-primary)', fontFamily: 'monospace', fontSize: '0.8rem' }}>
                      {new Date(row.date).toLocaleDateString()}
                    </td>
                    <td style={{ padding: '8px 12px', color: 'var(--text-primary)' }}>{fmtNum(row.reads)}</td>
                    <td style={{ padding: '8px 12px', color: 'var(--text-primary)' }}>{fmtNum(row.writes)}</td>
                    <td style={{ padding: '8px 12px', color: 'var(--text-primary)' }}>{fmtNum(row.deletes)}</td>
                    <td style={{ padding: '8px 12px', color: 'var(--text-secondary)' }}>{fmtNum(row.queries)}</td>
                    <td style={{ padding: '8px 12px', color: 'var(--text-secondary)' }}>{fmtNum(row.requests)}</td>
                    <td style={{ padding: '8px 12px', color: row.errors > 0 ? 'var(--error)' : 'var(--text-tertiary)' }}>
                      {row.errors}
                    </td>
                    <td style={{ padding: '8px 12px', color: 'var(--text-secondary)' }}>{fmtBytes(row.bandwidth_bytes)}</td>
                    <td style={{ padding: '8px 12px', color: 'var(--text-secondary)' }}>{fmtNum(row.sdk_requests)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </>
      )}

      {!loading && rows.length === 0 && (
        <div style={{ color: 'var(--text-tertiary)', fontSize: 'var(--text-sm)', textAlign: 'center', padding: '40px 0' }}>
          No usage data for this range.
        </div>
      )}
    </div>
  );
}
