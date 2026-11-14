import { useState, useEffect, useCallback } from 'react';
import { useParams } from 'react-router-dom';
import { databaseService } from '../../../services/database.service';
import type { AuditLog, AuditOperation, AuditResult } from '../../../types/database.types';

const OPERATIONS: AuditOperation[] = ['create', 'read', 'update', 'delete', 'list', 'query', 'restore'];

const RESULT_COLORS: Record<AuditResult, string> = {
  success: '#22c55e',
  error: 'var(--error)',
  denied: '#f59e0b',
};

function ResultBadge({ result }: { result: AuditResult }) {
  return (
    <span style={{
      display: 'inline-flex',
      alignItems: 'center',
      gap: 4,
      fontSize: '0.72rem',
      fontWeight: 'var(--font-medium)',
      color: RESULT_COLORS[result],
    }}>
      <span style={{ width: 6, height: 6, borderRadius: '50%', backgroundColor: RESULT_COLORS[result] }} />
      {result}
    </span>
  );
}

function LogDetailModal({ log, onClose }: { log: AuditLog; onClose: () => void }) {
  return (
    <div style={{
      position: 'fixed', inset: 0, zIndex: 1000,
      backgroundColor: 'rgba(0,0,0,0.5)',
      display: 'flex', alignItems: 'center', justifyContent: 'center',
    }}>
      <div style={{
        backgroundColor: 'var(--bg-secondary)',
        borderRadius: 'var(--radius-xl)',
        padding: 28,
        width: 560,
        maxHeight: '80vh',
        overflow: 'auto',
        border: '1px solid var(--border-default)',
      }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', marginBottom: 20 }}>
          <h3 style={{ margin: 0, fontSize: 'var(--text-base)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
            Audit Log Entry
          </h3>
          <button onClick={onClose} style={{ background: 'none', border: 'none', cursor: 'pointer', color: 'var(--text-tertiary)', fontSize: 18, padding: 0, lineHeight: 1 }}>✕</button>
        </div>

        <table style={{ width: '100%', fontSize: 'var(--text-sm)', borderCollapse: 'collapse' }}>
          <tbody>
            {[
              ['ID', log.id],
              ['Operation', log.operation],
              ['Collection', log.collection],
              ['Document ID', log.document_id ?? '—'],
              ['Actor ID', log.actor_id ?? '—'],
              ['Actor Type', log.actor_type],
              ['SDK', log.sdk_name ?? '—'],
              ['IP', log.ip_address ?? '—'],
              ['Result', log.result],
              ['Error Code', log.error_code ?? '—'],
              ['Execution', `${log.duration_ms}ms`],
              ['Docs Affected', String(log.docs_affected)],
              ['Bytes Read', String(log.read_bytes)],
              ['Bytes Written', String(log.write_bytes)],
              ['Time', new Date(log.created_at).toLocaleString()],
            ].map(([label, value]) => (
              <tr key={label} style={{ borderBottom: '1px solid var(--border-default)' }}>
                <td style={{ padding: '7px 0', color: 'var(--text-tertiary)', fontSize: 'var(--text-xs)', width: 120, verticalAlign: 'top' }}>
                  {label}
                </td>
                <td style={{ padding: '7px 0', color: 'var(--text-primary)', fontFamily: 'monospace', fontSize: '0.8rem', wordBreak: 'break-all' }}>
                  {value}
                </td>
              </tr>
            ))}
          </tbody>
        </table>

        {Object.keys(log.metadata).length > 0 && (
          <div style={{ marginTop: 16 }}>
            <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', marginBottom: 6 }}>Metadata</div>
            <pre style={{ margin: 0, padding: 12, backgroundColor: 'var(--bg-overlay)', borderRadius: 'var(--radius-md)', fontSize: '0.75rem', color: 'var(--text-primary)', overflow: 'auto' }}>
              {JSON.stringify(log.metadata, null, 2)}
            </pre>
          </div>
        )}
      </div>
    </div>
  );
}

export default function DatabaseLogs() {
  const { id: projectId } = useParams<{ id: string }>();

  const [logs, setLogs] = useState<AuditLog[]>([]);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [err, setErr] = useState<string | null>(null);
  const [page, setPage] = useState(0);
  const [filterOp, setFilterOp] = useState('');
  const [filterColl, setFilterColl] = useState('');
  const [filterDocId, setFilterDocId] = useState('');
  const [filterActorId, setFilterActorId] = useState('');
  const [filterFrom, setFilterFrom] = useState('');
  const [filterTo, setFilterTo] = useState('');
  const [dateErr, setDateErr] = useState<string | null>(null);
  const [selectedLog, setSelectedLog] = useState<AuditLog | null>(null);

  const PAGE_SIZE = 50;

  const fetchLogs = useCallback(() => {
    if (!projectId) return;
    if (filterFrom && filterTo && filterFrom > filterTo) {
      setDateErr('"From" date must be on or before "To" date.');
      setLogs([]);
      setTotal(0);
      return;
    }
    setDateErr(null);
    setLoading(true);
    databaseService.listAuditLogs(projectId, {
      operation: filterOp || undefined,
      collection: filterColl || undefined,
      document_id: filterDocId || undefined,
      actor_id: filterActorId || undefined,
      from: filterFrom || undefined,
      to: filterTo || undefined,
      limit: PAGE_SIZE,
      offset: page * PAGE_SIZE,
    })
      .then((res) => {
        setLogs(res.logs);
        setTotal(res.total);
      })
      .catch((e) => setErr(e instanceof Error ? e.message : 'Failed to load logs'))
      .finally(() => setLoading(false));
  }, [projectId, filterOp, filterColl, filterDocId, filterActorId, filterFrom, filterTo, page]);

  useEffect(() => { setPage(0); }, [filterOp, filterColl, filterDocId, filterActorId, filterFrom, filterTo]);
  useEffect(() => { fetchLogs(); }, [fetchLogs]);

  const totalPages = Math.ceil(total / PAGE_SIZE);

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
    <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)', maxWidth: 1100 }}>
      <div style={{ marginBottom: 24 }}>
        <h1 style={{ margin: 0, fontSize: 'var(--text-lg)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
          Audit Logs
        </h1>
        <p style={{ margin: '6px 0 0', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
          Immutable record of all database operations.
        </p>
      </div>

      {/* Filters */}
      <div style={{ display: 'flex', flexWrap: 'wrap', gap: 12, marginBottom: 20 }}>
        <select
          style={inputStyle}
          value={filterOp}
          onChange={(e) => setFilterOp(e.target.value)}
        >
          <option value="">All operations</option>
          {OPERATIONS.map((op) => <option key={op} value={op}>{op}</option>)}
        </select>
        <input
          style={{ ...inputStyle, width: 180 }}
          placeholder="Filter by collection…"
          value={filterColl}
          onChange={(e) => setFilterColl(e.target.value)}
        />
        <input
          style={{ ...inputStyle, width: 180 }}
          placeholder="Filter by document ID…"
          value={filterDocId}
          onChange={(e) => setFilterDocId(e.target.value)}
        />
        <input
          style={{ ...inputStyle, width: 180 }}
          placeholder="Filter by actor ID…"
          value={filterActorId}
          onChange={(e) => setFilterActorId(e.target.value)}
        />
        <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
          <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>From</span>
          <input
            type="date"
            style={inputStyle}
            value={filterFrom}
            onChange={(e) => setFilterFrom(e.target.value)}
          />
        </div>
        <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
          <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>To</span>
          <input
            type="date"
            style={inputStyle}
            value={filterTo}
            onChange={(e) => setFilterTo(e.target.value)}
          />
        </div>
        {(filterColl || filterOp || filterDocId || filterActorId || filterFrom || filterTo) && (
          <button
            onClick={() => { setFilterOp(''); setFilterColl(''); setFilterDocId(''); setFilterActorId(''); setFilterFrom(''); setFilterTo(''); }}
            style={{ padding: '7px 12px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'transparent', cursor: 'pointer', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}
          >
            Clear filters
          </button>
        )}
      </div>

      {dateErr && <p style={{ color: 'var(--error)', fontSize: 'var(--text-sm)', marginTop: -8, marginBottom: 16 }}>{dateErr}</p>}

      {loading && <div style={{ color: 'var(--text-tertiary)', fontSize: 'var(--text-sm)' }}>Loading…</div>}
      {err && <p style={{ color: 'var(--error)' }}>{err}</p>}

      {!loading && logs.length > 0 && (
        <>
          <div style={{
            border: '1px solid var(--border-default)',
            borderRadius: 'var(--radius-lg)',
            overflow: 'hidden',
            marginBottom: 16,
          }}>
            <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 'var(--text-sm)' }}>
              <thead>
                <tr style={{ backgroundColor: 'var(--bg-overlay)' }}>
                  {['Time', 'Operation', 'Collection', 'Document', 'Actor', 'Result', 'Ms', ''].map((h) => (
                    <th key={h} style={{ padding: '8px 12px', textAlign: 'left', fontWeight: 'var(--font-medium)', color: 'var(--text-secondary)', borderBottom: '1px solid var(--border-default)', whiteSpace: 'nowrap' }}>
                      {h}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {logs.map((log, i) => (
                  <tr
                    key={log.id}
                    style={{ borderBottom: i < logs.length - 1 ? '1px solid var(--border-default)' : 'none', cursor: 'pointer' }}
                    onClick={() => setSelectedLog(log)}
                  >
                    <td style={{ padding: '8px 12px', color: 'var(--text-tertiary)', fontSize: '0.75rem', whiteSpace: 'nowrap' }}>
                      {new Date(log.created_at).toLocaleString()}
                    </td>
                    <td style={{ padding: '8px 12px', color: 'var(--text-primary)', fontFamily: 'monospace', fontSize: '0.78rem' }}>
                      {log.operation}
                    </td>
                    <td style={{ padding: '8px 12px', color: 'var(--text-secondary)', fontFamily: 'monospace', fontSize: '0.75rem', maxWidth: 160, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                      {log.collection}
                    </td>
                    <td style={{ padding: '8px 12px', color: 'var(--text-tertiary)', fontFamily: 'monospace', fontSize: '0.75rem', maxWidth: 120, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                      {log.document_id ?? '—'}
                    </td>
                    <td style={{ padding: '8px 12px', color: 'var(--text-secondary)', fontSize: '0.75rem' }}>
                      {log.actor_type}
                    </td>
                    <td style={{ padding: '8px 12px' }}>
                      <ResultBadge result={log.result as AuditResult} />
                    </td>
                    <td style={{ padding: '8px 12px', color: 'var(--text-tertiary)', fontSize: '0.75rem' }}>
                      {log.duration_ms}
                    </td>
                    <td style={{ padding: '8px 12px' }}>
                      <button
                        onClick={(e) => { e.stopPropagation(); setSelectedLog(log); }}
                        style={{ background: 'none', border: 'none', cursor: 'pointer', color: 'var(--text-tertiary)', fontSize: '0.75rem', padding: 0 }}
                      >
                        View
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {/* Pagination */}
          {totalPages > 1 && (
            <div style={{ display: 'flex', alignItems: 'center', gap: 12, fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
              <button
                style={{ padding: '6px 12px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'transparent', cursor: 'pointer', color: 'var(--text-secondary)' }}
                onClick={() => setPage((p) => Math.max(0, p - 1))}
                disabled={page === 0}
              >
                ‹ Prev
              </button>
              <span>Page {page + 1} of {totalPages} · {total} total</span>
              <button
                style={{ padding: '6px 12px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'transparent', cursor: 'pointer', color: 'var(--text-secondary)' }}
                onClick={() => setPage((p) => p + 1)}
                disabled={page >= totalPages - 1}
              >
                Next ›
              </button>
            </div>
          )}
        </>
      )}

      {!loading && logs.length === 0 && (
        <div style={{ color: 'var(--text-tertiary)', fontSize: 'var(--text-sm)', textAlign: 'center', padding: '40px 0' }}>
          No audit log entries found.
        </div>
      )}

      {selectedLog && <LogDetailModal log={selectedLog} onClose={() => setSelectedLog(null)} />}
    </div>
  );
}
