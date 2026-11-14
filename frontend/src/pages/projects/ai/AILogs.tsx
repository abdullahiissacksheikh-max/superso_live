import { useEffect, useState, useCallback } from 'react';
import { useParams } from 'react-router-dom';
import * as aiService from '../../../services/ai.service';
import type { AIUsageLog, AIProviderName } from '../../../services/ai.service';

const PAGE_SIZE = 50;

export default function AILogs() {
  const { id: projectId } = useParams<{ id: string }>();

  const [logs, setLogs] = useState<AIUsageLog[]>([]);
  const [total, setTotal] = useState(0);
  const [offset, setOffset] = useState(0);
  const [loading, setLoading] = useState(true);
  const [filter, setFilter] = useState<{ provider: string; success: string }>({ provider: '', success: '' });

  const load = useCallback((off: number) => {
    if (!projectId) return;
    setLoading(true);
    const f: aiService.LogFilter = { limit: PAGE_SIZE, offset: off };
    if (filter.provider) f.provider = filter.provider;
    if (filter.success === 'true') f.success = true;
    if (filter.success === 'false') f.success = false;

    aiService.listLogs(projectId, f)
      .then(r => {
        const d = r.data?.data;
        setLogs(d?.logs ?? []);
        setTotal(d?.total ?? 0);
      })
      .catch(() => {})
      .finally(() => setLoading(false));
  }, [projectId, filter]);

  useEffect(() => { setOffset(0); load(0); }, [filter]); // eslint-disable-line
  useEffect(() => { load(offset); }, [offset]); // eslint-disable-line

  const pages = Math.ceil(total / PAGE_SIZE);
  const page = Math.floor(offset / PAGE_SIZE) + 1;

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)', maxWidth: 1200 }}>
      <div style={{ marginBottom: 24 }}>
        <h1 style={{ fontSize: 'var(--text-xl)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', margin: 0 }}>Logs</h1>
        <p style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)', margin: '4px 0 0' }}>Every AI request — success and failure. No credentials stored.</p>
      </div>

      {/* Filters */}
      <div style={{ display: 'flex', gap: 10, marginBottom: 20 }}>
        <select value={filter.provider} onChange={e => setFilter(prev => ({ ...prev, provider: e.target.value }))} style={selectStyle}>
          <option value="">All Providers</option>
          {(Object.keys(aiService.PROVIDER_LABELS) as AIProviderName[]).map(p => (
            <option key={p} value={p}>{aiService.PROVIDER_LABELS[p]}</option>
          ))}
        </select>
        <select value={filter.success} onChange={e => setFilter(prev => ({ ...prev, success: e.target.value }))} style={selectStyle}>
          <option value="">All Status</option>
          <option value="true">Success</option>
          <option value="false">Failed</option>
        </select>
        <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)', marginLeft: 'auto', alignSelf: 'center' }}>
          {total.toLocaleString()} total logs
        </span>
      </div>

      {/* Table */}
      {loading ? (
        <TableSkeleton />
      ) : logs.length === 0 ? (
        <EmptyState />
      ) : (
        <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', overflow: 'hidden' }}>
          <div style={{ overflowX: 'auto' }}>
            <table style={{ width: '100%', borderCollapse: 'collapse', minWidth: 900 }}>
              <thead>
                <tr style={{ backgroundColor: 'var(--bg-secondary)' }}>
                  {['Time', 'Provider', 'Model', 'Tokens In', 'Tokens Out', 'Cost', 'Latency', 'Status', 'Error'].map(h => (
                    <th key={h} style={{ padding: '10px 14px', textAlign: 'left', fontSize: 'var(--text-xs)', fontWeight: 'var(--font-semibold)', color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.04em', borderBottom: '1px solid var(--border-default)', whiteSpace: 'nowrap' }}>{h}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {logs.map((log, i) => {
                  const color = aiService.PROVIDER_COLORS[log.provider as AIProviderName] ?? '#6b7280';
                  const label = aiService.PROVIDER_LABELS[log.provider as AIProviderName] ?? log.provider;
                  return (
                    <tr key={log.id} style={{ borderBottom: i < logs.length - 1 ? '1px solid var(--border-default)' : 'none' }}>
                      <td style={tdStyle}><span style={{ fontFamily: 'monospace', fontSize: '0.75rem' }}>{fmtDate(log.created_at)}</span></td>
                      <td style={tdStyle}>
                        <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                          <span style={{ width: 6, height: 6, borderRadius: '50%', backgroundColor: color, display: 'inline-block' }} />
                          {label}
                        </div>
                      </td>
                      <td style={tdStyle}><span style={{ fontFamily: 'monospace', fontSize: '0.75rem' }}>{log.model}</span></td>
                      <td style={tdStyle}>{log.tokens_in.toLocaleString()}</td>
                      <td style={tdStyle}>{log.tokens_out.toLocaleString()}</td>
                      <td style={tdStyle}>${Number(log.cost_usd).toFixed(5)}</td>
                      <td style={tdStyle}>{log.latency_ms}ms</td>
                      <td style={tdStyle}>
                        <span style={{
                          display: 'inline-block', padding: '2px 8px', borderRadius: 'var(--radius-full)',
                          fontSize: '0.7rem', fontWeight: 'var(--font-medium)',
                          backgroundColor: log.success ? '#16a34a22' : '#dc262622',
                          color: log.success ? '#16a34a' : '#dc2626',
                        }}>
                          {log.success ? 'ok' : 'fail'}
                        </span>
                      </td>
                      <td style={{ ...tdStyle, maxWidth: 200 }}>
                        {log.error_message ? (
                          <span style={{ fontSize: '0.7rem', color: '#dc2626', fontFamily: 'monospace' }} title={log.error_message}>
                            {log.error_message.slice(0, 60)}{log.error_message.length > 60 ? '…' : ''}
                          </span>
                        ) : '—'}
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {/* Pagination */}
      {pages > 1 && (
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginTop: 16 }}>
          <button
            disabled={page <= 1}
            onClick={() => setOffset(offset - PAGE_SIZE)}
            style={{ ...pageBtn, opacity: page <= 1 ? 0.4 : 1 }}
          >
            ← Previous
          </button>
          <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)' }}>Page {page} of {pages}</span>
          <button
            disabled={page >= pages}
            onClick={() => setOffset(offset + PAGE_SIZE)}
            style={{ ...pageBtn, opacity: page >= pages ? 0.4 : 1 }}
          >
            Next →
          </button>
        </div>
      )}
    </div>
  );
}

function TableSkeleton() {
  return (
    <div style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', overflow: 'hidden' }}>
      {Array.from({ length: 8 }).map((_, i) => (
        <div key={i} style={{ padding: '12px 16px', borderBottom: i < 7 ? '1px solid var(--border-default)' : 'none', display: 'flex', gap: 16 }}>
          {[120, 80, 100, 50, 50, 60, 60, 40].map((w, j) => (
            <div key={j} style={{ height: 12, width: w, backgroundColor: 'var(--bg-tertiary)', borderRadius: 4 }} />
          ))}
        </div>
      ))}
    </div>
  );
}

function EmptyState() {
  return (
    <div style={{ padding: '48px', textAlign: 'center', border: '1px dashed var(--border-default)', borderRadius: 'var(--radius-lg)' }}>
      <p style={{ color: 'var(--text-tertiary)', fontSize: 'var(--text-sm)', margin: 0 }}>No log entries found.</p>
    </div>
  );
}

function fmtDate(s: string): string {
  const d = new Date(s);
  return `${d.toLocaleDateString()} ${d.toLocaleTimeString()}`;
}

const tdStyle: React.CSSProperties = { padding: '10px 14px', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', whiteSpace: 'nowrap' };
const selectStyle: React.CSSProperties = {
  height: 34, padding: '0 10px', border: '1px solid var(--border-default)',
  borderRadius: 'var(--radius-md)', backgroundColor: 'var(--bg-primary)',
  color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', cursor: 'pointer',
};
const pageBtn: React.CSSProperties = {
  height: 34, padding: '0 14px',
  backgroundColor: 'transparent', color: 'var(--text-secondary)',
  border: '1px solid var(--border-default)', borderRadius: 'var(--radius-md)',
  fontSize: 'var(--text-sm)', cursor: 'pointer',
};
