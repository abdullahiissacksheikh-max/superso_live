import { useState, useEffect, useCallback } from 'react';
import { useParams } from 'react-router-dom';
import { sdkEndpoint } from '../../../services/api';
import { databaseService } from '../../../services/database.service';
import { createQueryWorkbook, flattenDocumentsForExport } from './queryExport';
import type { Document, QueryOperator, WhereClause, OrderClause, QueryExplain, SavedQuery, QueryHistoryEntry } from '../../../types/database.types';

const OPERATORS: QueryOperator[] = [
  '==', '!=', '>', '>=', '<', '<=',
  'in', 'not_in', 'array_contains', 'array_contains_any',
  'starts_with', 'ends_with', 'contains', 'between',
  'exists', 'not_exists', 'is_null', 'is_not_null',
  'matches_regex', 'text_search', 'has_key', 'has_value', 'json_path',
];

// These four ignore `value` entirely on the backend (query_repository.go's
// buildFilter never reads f.Value for them) — hiding the input avoids
// implying it does something.
const NO_VALUE_OPERATORS = new Set<QueryOperator>(['exists', 'not_exists', 'is_null', 'is_not_null']);

const inputStyle: React.CSSProperties = {
  padding: '7px 10px',
  borderRadius: 'var(--radius-md)',
  border: '1px solid var(--border-default)',
  backgroundColor: 'var(--bg-primary)',
  color: 'var(--text-primary)',
  fontSize: 'var(--text-sm)',
  outline: 'none',
};

const btnStyle = (variant: 'primary' | 'ghost' | 'danger' = 'ghost'): React.CSSProperties => ({
  padding: '6px 14px',
  borderRadius: 'var(--radius-md)',
  border: variant === 'primary' ? 'none' : '1px solid var(--border-default)',
  backgroundColor: variant === 'primary' ? 'var(--accent-primary)' : 'transparent',
  color: variant === 'primary' ? 'var(--text-on-accent)' : variant === 'danger' ? 'var(--error)' : 'var(--text-secondary)',
  fontSize: 'var(--text-sm)',
  fontWeight: 'var(--font-medium)',
  cursor: 'pointer',
});

function parseValue(raw: string): unknown {
  const trimmed = raw.trim();
  if (trimmed === 'true') return true;
  if (trimmed === 'false') return false;
  if (trimmed === 'null') return null;
  if (trimmed.startsWith('[') || trimmed.startsWith('{')) {
    try { return JSON.parse(trimmed); } catch { /* fall through */ }
  }
  const num = Number(trimmed);
  if (!isNaN(num) && trimmed !== '') return num;
  return trimmed;
}

// ── Query/REST preview + SDK code generator ────────────────────────────────
// Dashboard-only: builds the exact request body the "Run Query" button would
// send, without executing anything, so it can be rendered as a JSON body, a
// cURL example, and an equivalent supersosdk fluent-builder snippet. The SDK
// snippet calls the real QueryBuilder methods (queries.ts) verbatim — no
// method here is invented or aspirational.

interface BuiltQuery {
  collection: string;
  where: WhereClause[];
  order_by: OrderClause[];
  limit: number;
  explain: boolean;
}

function buildQueryFromState(
  collection: string,
  filters: { field: string; op: QueryOperator; value: string; value2: string }[],
  sorts: { field: string; direction: 'asc' | 'desc' }[],
  limit: string,
  explainMode: boolean
): BuiltQuery {
  const where: WhereClause[] = filters
    .filter((f) => f.field.trim())
    .map((f) => ({
      field: f.field,
      op: f.op,
      value: parseValue(f.value),
      value2: f.value2 ? parseValue(f.value2) : undefined,
    }));
  const order_by: OrderClause[] = sorts
    .filter((s) => s.field.trim())
    .map((s) => ({ field: s.field.trim(), direction: s.direction }));
  return {
    collection: collection.trim(),
    where,
    order_by,
    limit: parseInt(limit) || 50,
    explain: explainMode,
  };
}

/** Builds the raw JSON request body — same shape `databaseService.query()` sends to `POST /database/query`. */
function buildRequestBody(q: BuiltQuery): Record<string, unknown> {
  const body: Record<string, unknown> = { collection: q.collection || '<collection>' };
  if (q.where.length) body.where = q.where;
  if (q.order_by.length) body.order_by = q.order_by;
  body.limit = q.limit;
  if (q.explain) body.explain = true;
  return body;
}

/**
 * cURL example against the external, API-key-authenticated SDK surface
 * (`/v1/database/query` — distinct from the dashboard's own JWT-protected
 * `/api/v1/projects/:id/database/query`), matching the style of every other
 * cURL example in docs/database.md.
 */
function generateCurl(body: Record<string, unknown>): string {
  return [
    `curl -X POST ${sdkEndpoint('database/query').href} \\`,
    `  -H "Content-Type: application/json" \\`,
    `  -H "x-api-key: YOUR_API_KEY" \\`,
    `  -d '${JSON.stringify(body)}'`,
  ].join('\n');
}

/** Equivalent supersosdk fluent-builder call — every method here is real (see supersosdk/src/database/queries.ts's QueryBuilder). */
function generateSdkCode(q: BuiltQuery): string {
  const lines: string[] = [`superso.database.collection(${JSON.stringify(q.collection || '<collection>')})`];
  for (const w of q.where) {
    const args = [JSON.stringify(w.field), JSON.stringify(w.op)];
    if (!NO_VALUE_OPERATORS.has(w.op)) {
      args.push(JSON.stringify(w.value));
      if (w.value2 !== undefined) args.push(JSON.stringify(w.value2));
    }
    lines.push(`  .where(${args.join(', ')})`);
  }
  for (const o of q.order_by) {
    lines.push(`  .orderBy(${JSON.stringify(o.field)}, ${JSON.stringify(o.direction)})`);
  }
  lines.push(`  .limit(${q.limit})`);
  if (q.explain) lines.push('  .explain()');
  lines.push('  .get();');
  return lines.join('\n');
}

// ── Export results (JSON / CSV / Excel) ─────────────────────────────────────
// Dashboard-only: exports the page of documents already fetched into local
// state — no new backend endpoint, no re-fetching. Documents are schemaless
// JSON, so CSV/Excel flatten each document's top-level `data` fields into
// columns (nested objects/arrays are JSON-stringified into the cell rather
// than silently dropped or exploded into ambiguous sub-columns).

function toCsv(rows: Record<string, unknown>[]): string {
  if (rows.length === 0) return '';
  const headers = Array.from(
    rows.reduce((set, r) => { Object.keys(r).forEach((k) => set.add(k)); return set; }, new Set<string>())
  );
  const escape = (v: unknown) => {
    const s = v === null || v === undefined ? '' : String(v);
    return /[",\n]/.test(s) ? `"${s.replace(/"/g, '""')}"` : s;
  };
  const lines = [headers.join(',')];
  for (const r of rows) lines.push(headers.map((h) => escape(r[h])).join(','));
  return lines.join('\n');
}

function downloadBlob(content: BlobPart, filename: string, mime: string) {
  const blob = new Blob([content], { type: mime });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = filename;
  document.body.appendChild(a);
  a.click();
  a.remove();
  URL.revokeObjectURL(url);
}

function exportJson(docs: Document[]) {
  downloadBlob(JSON.stringify(docs.map((d) => d.data), null, 2), `query-results-${Date.now()}.json`, 'application/json');
}

function exportCsv(docs: Document[]) {
  downloadBlob(toCsv(flattenDocumentsForExport(docs)), `query-results-${Date.now()}.csv`, 'text/csv');
}

// ── Saved Queries ────────────────────────────────────────────────────────────
// Inverse of parseValue() — converts an already-parsed filter value (as
// stored server-side, e.g. from a saved query) back into the text-input
// representation the builder's WHERE/value fields expect, so loading a
// saved query round-trips through the same parseValue() a manually-typed
// value would.
function valueToInputString(v: unknown): string {
  if (v === null) return 'null';
  if (v === undefined) return '';
  if (typeof v === 'boolean') return v ? 'true' : 'false';
  if (typeof v === 'number') return String(v);
  if (typeof v === 'object') return JSON.stringify(v);
  return String(v);
}

export default function DatabaseQuery() {
  const { id: projectId } = useParams<{ id: string }>();

  const [collection, setCollection] = useState('');
  const [filters, setFilters] = useState<{ field: string; op: QueryOperator; value: string; value2: string }[]>([
    { field: '', op: '==', value: '', value2: '' },
  ]);
  const [sorts, setSorts] = useState<{ field: string; direction: 'asc' | 'desc' }[]>([
    { field: '', direction: 'asc' },
  ]);
  const [limit, setLimit] = useState('50');
  const [explainMode, setExplainMode] = useState(false);
  const [results, setResults] = useState<Document[]>([]);
  const [execMs, setExecMs] = useState<number | null>(null);
  const [total, setTotal] = useState<number | null>(null);
  const [hasMore, setHasMore] = useState(false);
  const [nextCursor, setNextCursor] = useState<string | undefined>(undefined);
  const [explain, setExplain] = useState<QueryExplain | null>(null);
  const [running, setRunning] = useState(false);
  const [err, setErr] = useState<string | null>(null);
  const [selectedDoc, setSelectedDoc] = useState<Document | null>(null);
  const [showPreview, setShowPreview] = useState(false);
  const [previewTab, setPreviewTab] = useState<'json' | 'curl' | 'sdk'>('json');
  const [copied, setCopied] = useState(false);

  const [exportingExcel, setExportingExcel] = useState(false);
  const [exportError, setExportError] = useState<string | null>(null);
  const exportXlsx = async () => {
    setExportingExcel(true);
    setExportError(null);
    try {
      const filename = `query-results-${Date.now()}.xlsx`;
      const workbook = await createQueryWorkbook(results);
      await workbook.toFile(filename);
    } catch {
      setExportError('Could not export the results to Excel.');
    } finally {
      setExportingExcel(false);
    }
  };

  // Saved queries — admin-dashboard-only feature (backend has no SDK surface for it).
  const [savedQueries, setSavedQueries] = useState<SavedQuery[]>([]);
  const [showSaved, setShowSaved] = useState(false);

  const fetchSavedQueries = useCallback(() => {
    if (!projectId) return;
    databaseService.listSavedQueries(projectId).then(setSavedQueries).catch(() => { /* non-fatal */ });
  }, [projectId]);

  useEffect(() => { fetchSavedQueries(); }, [fetchSavedQueries]);

  const saveCurrentQuery = async () => {
    if (!projectId || !collection.trim()) { alert('Collection is required to save a query'); return; }
    const name = window.prompt('Name this query:');
    if (!name) return;
    const built = buildQueryFromState(collection, filters, sorts, limit, false);
    try {
      await databaseService.createSavedQuery(projectId, {
        name,
        collection: built.collection,
        where: built.where.length ? built.where : undefined,
        order_by: built.order_by.length ? built.order_by : undefined,
        limit: built.limit,
      });
      fetchSavedQueries();
    } catch (e) {
      alert(e instanceof Error ? e.message : 'Failed to save query');
    }
  };

  const loadSavedQuery = (sq: SavedQuery) => {
    setCollection(sq.collection);
    setFilters(
      sq.where && sq.where.length
        ? sq.where.map((w) => ({
            field: w.field,
            op: w.op as QueryOperator,
            value: valueToInputString(w.value),
            value2: w.value2 !== undefined ? valueToInputString(w.value2) : '',
          }))
        : [{ field: '', op: '==', value: '', value2: '' }]
    );
    setSorts(
      sq.order_by && sq.order_by.length
        ? sq.order_by.map((o) => ({ field: o.field, direction: o.direction }))
        : [{ field: '', direction: 'asc' }]
    );
    setLimit(sq.limit ? String(sq.limit) : '50');
    setShowSaved(false);
  };

  const toggleSavedFavorite = async (sq: SavedQuery) => {
    if (!projectId) return;
    try {
      await databaseService.setSavedQueryFavorite(projectId, sq.id, !sq.is_favorite);
      fetchSavedQueries();
    } catch (e) {
      alert(e instanceof Error ? e.message : 'Failed to update saved query');
    }
  };

  const renameSavedQuery = async (sq: SavedQuery) => {
    if (!projectId) return;
    const name = window.prompt('Rename saved query:', sq.name);
    if (!name || name === sq.name) return;
    try {
      await databaseService.renameSavedQuery(projectId, sq.id, name);
      fetchSavedQueries();
    } catch (e) {
      alert(e instanceof Error ? e.message : 'Failed to rename saved query');
    }
  };

  const duplicateSavedQuery = async (sq: SavedQuery) => {
    if (!projectId) return;
    const name = window.prompt('Name for the duplicate:', `${sq.name} (copy)`);
    if (!name) return;
    try {
      await databaseService.duplicateSavedQuery(projectId, sq.id, name);
      fetchSavedQueries();
    } catch (e) {
      alert(e instanceof Error ? e.message : 'Failed to duplicate saved query');
    }
  };

  const deleteSavedQuery = async (sq: SavedQuery) => {
    if (!projectId || !confirm(`Delete saved query "${sq.name}"?`)) return;
    try {
      await databaseService.deleteSavedQuery(projectId, sq.id);
      fetchSavedQueries();
    } catch (e) {
      alert(e instanceof Error ? e.message : 'Failed to delete saved query');
    }
  };

  // Query History — dashboard-only, auto-recorded server-side on every
  // successful run() below; read-only here plus a "Rerun" action.
  const [historyEntries, setHistoryEntries] = useState<QueryHistoryEntry[]>([]);
  const [showHistory, setShowHistory] = useState(false);
  const [rerunToken, setRerunToken] = useState(0);

  const fetchQueryHistory = useCallback(() => {
    if (!projectId) return;
    databaseService.listQueryHistory(projectId).then(setHistoryEntries).catch(() => { /* non-fatal */ });
  }, [projectId]);

  useEffect(() => { fetchQueryHistory(); }, [fetchQueryHistory]);

  // Rerun re-executes a past query exactly as recorded. Setting builder
  // state here doesn't take effect until the next render, so the actual
  // execute() call is deferred to the rerunToken effect below rather than
  // called inline (which would still read the pre-update closure values).
  const rerunHistoryEntry = (entry: QueryHistoryEntry) => {
    setCollection(entry.collection);
    setFilters(
      entry.where && entry.where.length
        ? entry.where.map((w) => ({
            field: w.field,
            op: w.op as QueryOperator,
            value: valueToInputString(w.value),
            value2: w.value2 !== undefined ? valueToInputString(w.value2) : '',
          }))
        : [{ field: '', op: '==', value: '', value2: '' }]
    );
    setSorts(
      entry.order_by && entry.order_by.length
        ? entry.order_by.map((o) => ({ field: o.field, direction: o.direction }))
        : [{ field: '', direction: 'asc' }]
    );
    setLimit(entry.limit ? String(entry.limit) : '50');
    setShowHistory(false);
    setRerunToken((t) => t + 1);
  };

  // Cursor pagination — the backend/SDK only support a forward cursor
  // (`start_after` in, `next_cursor` out; there is no `prev_cursor` anywhere
  // in the stack). "Previous page" here is client-side bookkeeping: we keep
  // every cursor we've already used in order, so going back just re-runs the
  // query with an earlier cursor from that list rather than the server ever
  // computing a backward cursor itself.
  const [cursorStack, setCursorStack] = useState<(string | undefined)[]>([undefined]);
  const [pageIndex, setPageIndex] = useState(0);

  const addFilter = () =>
    setFilters((f) => [...f, { field: '', op: '==', value: '', value2: '' }]);

  const removeFilter = (i: number) =>
    setFilters((f) => f.filter((_, idx) => idx !== i));

  const updateFilter = (i: number, key: string, val: string) =>
    setFilters((f) => f.map((item, idx) => idx === i ? { ...item, [key]: val } : item));

  const addSort = () =>
    setSorts((s) => [...s, { field: '', direction: 'asc' }]);

  const removeSort = (i: number) =>
    setSorts((s) => s.filter((_, idx) => idx !== i));

  const updateSort = (i: number, key: 'field' | 'direction', val: string) =>
    setSorts((s) => s.map((item, idx) => idx === i ? { ...item, [key]: val } : item));

  const execute = async (cursor?: string) => {
    if (!projectId || !collection.trim()) {
      setErr('Collection is required');
      return;
    }
    setRunning(true);
    setErr(null);
    setExportError(null);
    setResults([]);
    setSelectedDoc(null);
    setExecMs(null);
    setTotal(null);
    setHasMore(false);
    setNextCursor(undefined);
    setExplain(null);

    const built = buildQueryFromState(collection, filters, sorts, limit, explainMode);

    try {
      const res = await databaseService.query(projectId, {
        collection: built.collection,
        where: built.where.length ? built.where : undefined,
        order_by: built.order_by.length ? built.order_by : undefined,
        limit: built.limit,
        start_after: cursor,
        explain: built.explain || undefined,
      });
      setResults(res.documents);
      setExecMs(res.execution_ms);
      setTotal(res.total);
      setHasMore(res.has_more);
      setNextCursor(res.next_cursor ?? undefined);
      setExplain(res.explain ?? null);
      // The backend records this execution to Query History asynchronously
      // (fire-and-forget, so the query response itself isn't slowed down) —
      // a short delay here gives that write a chance to land before refetching.
      setTimeout(fetchQueryHistory, 800);
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Query failed');
    } finally {
      setRunning(false);
    }
  };

  // "Run Query" always starts a fresh page 1, discarding any pagination
  // history from a previous search.
  const run = () => {
    setCursorStack([undefined]);
    setPageIndex(0);
    void execute(undefined);
  };

  // Rerun (Query History) re-executes a past query exactly as recorded.
  // rerunHistoryEntry() above only sets builder state, which doesn't take
  // effect until the next render — so the actual execute() call lives here,
  // deferred to this effect, rather than being called inline right after
  // the setState calls (which would still read the pre-update closure values).
  useEffect(() => {
    if (rerunToken === 0) return;
    run();
    // Intentionally only depends on rerunToken — run()/execute() read the
    // builder state set synchronously in rerunHistoryEntry() via the closure
    // captured at render time, once rerunToken's change triggers this effect
    // post-render.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [rerunToken]);

  const goNext = () => {
    if (!hasMore || !nextCursor) return;
    const cursor = nextCursor;
    const newStack = [...cursorStack.slice(0, pageIndex + 1), cursor];
    setCursorStack(newStack);
    setPageIndex(pageIndex + 1);
    void execute(cursor);
  };

  const goPrev = () => {
    if (pageIndex === 0) return;
    const newIndex = pageIndex - 1;
    setPageIndex(newIndex);
    void execute(cursorStack[newIndex]);
  };

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)', maxWidth: 1180 }}>
      <div style={{ marginBottom: 24 }}>
        <h1 style={{ margin: 0, fontSize: 'var(--text-xl)', fontWeight: 700, letterSpacing: '-0.02em', color: 'var(--text-primary)' }}>
          Query Engine
        </h1>
        <p style={{ margin: '6px 0 0', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
          Filter, sort, and explore documents with 23 operators.
        </p>
      </div>

      {/* Query builder */}
      <div style={{
        border: '1px solid var(--border-default)',
        borderRadius: 'var(--radius-lg)',
        backgroundColor: 'var(--bg-secondary)',
        padding: '20px 24px',
        marginBottom: 20,
      }}>
        {/* Collection */}
        <div style={{ marginBottom: 16 }}>
          <label style={{ display: 'block', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', marginBottom: 4 }}>
            Collection
          </label>
          <input
            style={{ ...inputStyle, width: '100%', maxWidth: 280 }}
            placeholder="e.g. users"
            value={collection}
            onChange={(e) => setCollection(e.target.value)}
          />
        </div>

        {/* Filters */}
        <div style={{ marginBottom: 16 }}>
          <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', marginBottom: 8, fontWeight: 'var(--font-medium)' }}>
            WHERE
          </div>
          {filters.map((f, i) => (
            <div key={i} style={{ display: 'flex', gap: 8, alignItems: 'center', marginBottom: 8, flexWrap: 'wrap' }}>
              <input
                style={{ ...inputStyle, width: 160 }}
                placeholder="field"
                value={f.field}
                onChange={(e) => updateFilter(i, 'field', e.target.value)}
              />
              <select
                style={{ ...inputStyle, minWidth: 140 }}
                value={f.op}
                onChange={(e) => updateFilter(i, 'op', e.target.value)}
              >
                {OPERATORS.map((op) => <option key={op} value={op}>{op}</option>)}
              </select>
              {!NO_VALUE_OPERATORS.has(f.op) && (
                <input
                  style={{ ...inputStyle, width: 160 }}
                  placeholder={f.op === 'json_path' ? 'e.g. $.items[*].price' : f.op === 'has_key' ? 'key name' : 'value'}
                  value={f.value}
                  onChange={(e) => updateFilter(i, 'value', e.target.value)}
                />
              )}
              {f.op === 'between' && (
                <input
                  style={{ ...inputStyle, width: 120 }}
                  placeholder="value2"
                  value={f.value2}
                  onChange={(e) => updateFilter(i, 'value2', e.target.value)}
                />
              )}
              {filters.length > 1 && (
                <button style={btnStyle('danger')} onClick={() => removeFilter(i)}>✕</button>
              )}
            </div>
          ))}
          <button style={{ ...btnStyle('ghost'), fontSize: '0.75rem', padding: '4px 10px', marginTop: 4 }} onClick={addFilter}>
            + Add filter
          </button>
        </div>

        {/* Sort */}
        <div style={{ marginBottom: 16 }}>
          <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', marginBottom: 8, fontWeight: 'var(--font-medium)' }}>
            ORDER BY <span style={{ fontWeight: 'var(--font-normal)', textTransform: 'none' }}>(priority order — first row sorts first)</span>
          </div>
          {sorts.map((s, i) => (
            <div key={i} style={{ display: 'flex', gap: 8, alignItems: 'center', marginBottom: 8, flexWrap: 'wrap' }}>
              <input
                style={{ ...inputStyle, width: 180 }}
                placeholder="e.g. created_at"
                value={s.field}
                onChange={(e) => updateSort(i, 'field', e.target.value)}
              />
              <select
                style={inputStyle}
                value={s.direction}
                onChange={(e) => updateSort(i, 'direction', e.target.value)}
              >
                <option value="asc">ASC</option>
                <option value="desc">DESC</option>
              </select>
              {sorts.length > 1 && (
                <button style={btnStyle('danger')} onClick={() => removeSort(i)}>✕</button>
              )}
            </div>
          ))}
          <button style={{ ...btnStyle('ghost'), fontSize: '0.75rem', padding: '4px 10px', marginTop: 4 }} onClick={addSort}>
            + Add sort field
          </button>
        </div>

        {/* Limit + Run */}
        <div style={{ display: 'flex', gap: 16, alignItems: 'flex-end', marginBottom: 20, flexWrap: 'wrap' }}>
          <div>
            <label style={{ display: 'block', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', marginBottom: 4 }}>
              Limit
            </label>
            <input
              style={{ ...inputStyle, width: 80 }}
              type="number"
              min={1}
              max={1000}
              value={limit}
              onChange={(e) => setLimit(e.target.value)}
            />
          </div>
          <label style={{
            display: 'flex',
            alignItems: 'center',
            gap: 6,
            fontSize: 'var(--text-sm)',
            color: 'var(--text-secondary)',
            cursor: 'pointer',
            paddingBottom: 7,
          }}>
            <input
              type="checkbox"
              checked={explainMode}
              onChange={(e) => setExplainMode(e.target.checked)}
            />
            Explain
          </label>
          <button style={btnStyle('primary')} onClick={run} disabled={running}>
            {running ? 'Running…' : '▶ Run Query'}
          </button>
          <button style={btnStyle('ghost')} onClick={() => setShowPreview((v) => !v)}>
            {showPreview ? 'Hide Preview' : '{ } Preview'}
          </button>
          <button style={btnStyle('ghost')} onClick={() => setShowSaved((v) => !v)}>
            {showSaved ? 'Hide Saved' : `★ Saved Queries${savedQueries.length ? ` (${savedQueries.length})` : ''}`}
          </button>
          <button style={btnStyle('ghost')} onClick={saveCurrentQuery} disabled={!collection.trim()}>
            + Save Query
          </button>
          <button style={btnStyle('ghost')} onClick={() => setShowHistory((v) => !v)}>
            {showHistory ? 'Hide History' : `History${historyEntries.length ? ` (${historyEntries.length})` : ''}`}
          </button>
        </div>

        {exportError && <p role="alert" style={{ color: 'var(--error)', fontSize: 'var(--text-sm)', margin: 0 }}>{exportError}</p>}
        {err && <p style={{ color: 'var(--error)', fontSize: 'var(--text-sm)', margin: 0 }}>{err}</p>}
      </div>

      {/* Query History — dashboard-only, auto-recorded, read-only + rerun */}
      {showHistory && (
        <div style={{
          border: '1px solid var(--border-default)',
          borderRadius: 'var(--radius-lg)',
          backgroundColor: 'var(--bg-secondary)',
          padding: '16px 20px',
          marginBottom: 20,
        }}>
          <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', marginBottom: 12, fontWeight: 'var(--font-medium)' }}>
            QUERY HISTORY
          </div>
          {historyEntries.length === 0 && (
            <div style={{ color: 'var(--text-tertiary)', fontSize: 'var(--text-sm)' }}>
              No queries recorded yet — every query run from this screen is recorded here automatically.
            </div>
          )}
          <div style={{ maxHeight: 360, overflow: 'auto' }}>
            {historyEntries.map((entry) => (
              <div
                key={entry.id}
                style={{
                  display: 'flex',
                  alignItems: 'center',
                  gap: 10,
                  padding: '8px 0',
                  borderBottom: '1px solid var(--border-default)',
                  fontSize: 'var(--text-sm)',
                }}
              >
                <div style={{ flex: 1, minWidth: 0 }}>
                  <div style={{ color: 'var(--text-primary)', fontFamily: 'monospace' }}>
                    {entry.collection} · {(entry.where?.length ?? 0)} filter{(entry.where?.length ?? 0) !== 1 ? 's' : ''}
                  </div>
                  <div style={{ color: 'var(--text-tertiary)', fontSize: 'var(--text-xs)' }}>
                    {entry.result_count} result{entry.result_count !== 1 ? 's' : ''} · {entry.execution_ms}ms · {new Date(entry.created_at).toLocaleString()}
                  </div>
                </div>
                <button style={{ ...btnStyle('primary'), padding: '3px 10px', fontSize: '0.72rem' }} onClick={() => rerunHistoryEntry(entry)}>
                  Rerun
                </button>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* Saved Queries — dashboard-only, no SDK/external-app surface */}
      {showSaved && (
        <div style={{
          border: '1px solid var(--border-default)',
          borderRadius: 'var(--radius-lg)',
          backgroundColor: 'var(--bg-secondary)',
          padding: '16px 20px',
          marginBottom: 20,
        }}>
          <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', marginBottom: 12, fontWeight: 'var(--font-medium)' }}>
            SAVED QUERIES
          </div>
          {savedQueries.length === 0 && (
            <div style={{ color: 'var(--text-tertiary)', fontSize: 'var(--text-sm)' }}>
              No saved queries yet. Build a query above and click "+ Save Query".
            </div>
          )}
          {savedQueries.map((sq) => (
            <div
              key={sq.id}
              style={{
                display: 'flex',
                alignItems: 'center',
                gap: 10,
                padding: '8px 0',
                borderBottom: '1px solid var(--border-default)',
                fontSize: 'var(--text-sm)',
              }}
            >
              <button
                title={sq.is_favorite ? 'Unfavorite' : 'Favorite'}
                onClick={() => toggleSavedFavorite(sq)}
                style={{ background: 'none', border: 'none', cursor: 'pointer', fontSize: '1rem', color: sq.is_favorite ? '#f59e0b' : 'var(--text-tertiary)' }}
              >
                {sq.is_favorite ? '★' : '☆'}
              </button>
              <div style={{ flex: 1, minWidth: 0 }}>
                <div style={{ color: 'var(--text-primary)', fontWeight: 'var(--font-medium)' }}>{sq.name}</div>
                <div style={{ color: 'var(--text-tertiary)', fontSize: 'var(--text-xs)', fontFamily: 'monospace' }}>
                  {sq.collection} · {(sq.where?.length ?? 0)} filter{(sq.where?.length ?? 0) !== 1 ? 's' : ''}
                </div>
              </div>
              <div style={{ display: 'flex', gap: 6 }}>
                <button style={{ ...btnStyle('primary'), padding: '3px 10px', fontSize: '0.72rem' }} onClick={() => loadSavedQuery(sq)}>
                  Load
                </button>
                <button style={{ ...btnStyle('ghost'), padding: '3px 10px', fontSize: '0.72rem' }} onClick={() => renameSavedQuery(sq)}>
                  Rename
                </button>
                <button style={{ ...btnStyle('ghost'), padding: '3px 10px', fontSize: '0.72rem' }} onClick={() => duplicateSavedQuery(sq)}>
                  Duplicate
                </button>
                <button style={{ ...btnStyle('danger'), padding: '3px 10px', fontSize: '0.72rem' }} onClick={() => deleteSavedQuery(sq)}>
                  Delete
                </button>
              </div>
            </div>
          ))}
        </div>
      )}

      {/* Query/REST preview + SDK code generator — dashboard-only, never executes anything */}
      {showPreview && (() => {
        const built = buildQueryFromState(collection, filters, sorts, limit, explainMode);
        const body = buildRequestBody(built);
        const content =
          previewTab === 'json' ? JSON.stringify(body, null, 2)
          : previewTab === 'curl' ? generateCurl(body)
          : generateSdkCode(built);
        const copy = () => {
          void navigator.clipboard.writeText(content).then(() => {
            setCopied(true);
            setTimeout(() => setCopied(false), 1500);
          });
        };
        return (
          <div style={{
            border: '1px solid var(--border-default)',
            borderRadius: 'var(--radius-lg)',
            backgroundColor: 'var(--bg-secondary)',
            padding: '16px 20px',
            marginBottom: 20,
          }}>
            <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 12 }}>
              <div style={{ display: 'flex', gap: 4 }}>
                {(['json', 'curl', 'sdk'] as const).map((tab) => (
                  <button
                    key={tab}
                    onClick={() => setPreviewTab(tab)}
                    style={{
                      ...btnStyle(previewTab === tab ? 'primary' : 'ghost'),
                      padding: '4px 12px',
                      fontSize: '0.75rem',
                    }}
                  >
                    {tab === 'json' ? 'JSON Body' : tab === 'curl' ? 'cURL' : 'SDK (TypeScript)'}
                  </button>
                ))}
              </div>
              <button style={{ ...btnStyle('ghost'), padding: '4px 12px', fontSize: '0.75rem' }} onClick={copy}>
                {copied ? '✓ Copied' : 'Copy'}
              </button>
            </div>
            <pre style={{
              margin: 0,
              padding: '12px 14px',
              borderRadius: 'var(--radius-md)',
              backgroundColor: 'var(--bg-tertiary)',
              fontSize: '0.78rem',
              lineHeight: 1.6,
              overflow: 'auto',
              maxHeight: 320,
              whiteSpace: 'pre-wrap',
              wordBreak: 'break-word',
            }}>
              {content}
            </pre>
          </div>
        );
      })()}

      {/* Query Explain */}
      {explain && (
        <div style={{
          border: '1px solid var(--border-default)',
          borderRadius: 'var(--radius-lg)',
          backgroundColor: 'var(--bg-secondary)',
          padding: '16px 20px',
          marginBottom: 20,
        }}>
          <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', marginBottom: 12, fontWeight: 'var(--font-medium)' }}>
            QUERY EXPLAIN
          </div>
          <div style={{ display: 'flex', gap: 24, flexWrap: 'wrap', marginBottom: 12, fontSize: 'var(--text-sm)' }}>
            <div>
              <div style={{ color: 'var(--text-tertiary)', fontSize: 'var(--text-xs)' }}>Scan Type</div>
              <div style={{ color: 'var(--text-primary)', fontFamily: 'monospace' }}>{explain.scan_type}</div>
            </div>
            <div>
              <div style={{ color: 'var(--text-tertiary)', fontSize: 'var(--text-xs)' }}>Index Used</div>
              <div style={{ color: 'var(--text-primary)', fontFamily: 'monospace' }}>{explain.index_used ?? '—'}</div>
            </div>
            <div>
              <div style={{ color: 'var(--text-tertiary)', fontSize: 'var(--text-xs)' }}>Estimated Cost</div>
              <div style={{ color: 'var(--text-primary)', fontFamily: 'monospace' }}>{explain.estimated_cost.toFixed(2)}</div>
            </div>
            <div>
              <div style={{ color: 'var(--text-tertiary)', fontSize: 'var(--text-xs)' }}>Docs Scanned / Returned</div>
              <div style={{ color: 'var(--text-primary)', fontFamily: 'monospace' }}>{explain.documents_scanned} / {explain.documents_returned}</div>
            </div>
            <div>
              <div style={{ color: 'var(--text-tertiary)', fontSize: 'var(--text-xs)' }}>Planning / Execution</div>
              <div style={{ color: 'var(--text-primary)', fontFamily: 'monospace' }}>{explain.planning_ms.toFixed(2)}ms / {explain.execution_ms.toFixed(2)}ms</div>
            </div>
          </div>

          {explain.warnings && explain.warnings.length > 0 && (
            <div style={{ marginBottom: 12 }}>
              {explain.warnings.map((w, i) => (
                <div key={i} style={{
                  fontSize: 'var(--text-sm)',
                  color: 'var(--warning, #b8860b)',
                  backgroundColor: 'var(--bg-tertiary)',
                  borderRadius: 'var(--radius-md)',
                  padding: '8px 12px',
                  marginBottom: 6,
                }}>
                  ⚠ {w}
                </div>
              ))}
            </div>
          )}

          {explain.recommended_index && (
            <div style={{ marginBottom: 12 }}>
              <div style={{ color: 'var(--text-tertiary)', fontSize: 'var(--text-xs)', marginBottom: 4 }}>Recommended Index</div>
              <pre style={{
                margin: 0,
                padding: '10px 12px',
                borderRadius: 'var(--radius-md)',
                backgroundColor: 'var(--bg-tertiary)',
                fontSize: '0.78rem',
                overflow: 'auto',
              }}>{JSON.stringify(JSON.parse(explain.recommended_index), null, 2)}</pre>
            </div>
          )}

          <details>
            <summary style={{ cursor: 'pointer', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>
              Raw plan
            </summary>
            <pre style={{
              margin: '8px 0 0',
              padding: '10px 12px',
              borderRadius: 'var(--radius-md)',
              backgroundColor: 'var(--bg-tertiary)',
              fontSize: '0.72rem',
              maxHeight: 320,
              overflow: 'auto',
            }}>{JSON.stringify(JSON.parse(explain.raw_plan), null, 2)}</pre>
          </details>
        </div>
      )}

      {/* Results */}
      {(results.length > 0 || total !== null) && (
        <div className="ss-db-query-split" style={{ display: 'flex', gap: 20, flexWrap: 'wrap' }}>
          {/* Result list */}
          <div style={{
            width: 300,
            maxWidth: '100%',
            flexShrink: 0,
            border: '1px solid var(--border-default)',
            borderRadius: 'var(--radius-lg)',
            overflow: 'hidden',
          }}>
            <div style={{
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'space-between',
              padding: '10px 14px',
              borderBottom: '1px solid var(--border-default)',
              backgroundColor: 'var(--bg-overlay)',
              fontSize: 'var(--text-xs)',
              color: 'var(--text-secondary)',
            }}>
              <span>{total} result{total !== 1 ? 's' : ''} · {execMs}ms</span>
              {results.length > 0 && (
                <div style={{ display: 'flex', gap: 4 }}>
                  <button
                    title="Export this page as JSON"
                    style={{ ...btnStyle('ghost'), padding: '2px 8px', fontSize: '0.7rem' }}
                    onClick={() => exportJson(results)}
                  >
                    JSON
                  </button>
                  <button
                    title="Export this page as CSV"
                    style={{ ...btnStyle('ghost'), padding: '2px 8px', fontSize: '0.7rem' }}
                    onClick={() => exportCsv(results)}
                  >
                    CSV
                  </button>
                  <button
                    title="Export this page as an Excel workbook"
                    style={{ ...btnStyle('ghost'), padding: '2px 8px', fontSize: '0.7rem' }}
                    disabled={exportingExcel}
                    onClick={exportXlsx}
                  >
                    {exportingExcel ? 'Exporting…' : 'Excel'}
                  </button>
                </div>
              )}
            </div>
            {(pageIndex > 0 || hasMore) && (
              <div style={{
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'space-between',
                padding: '6px 14px',
                borderBottom: '1px solid var(--border-default)',
                fontSize: 'var(--text-xs)',
              }}>
                <button
                  style={{ ...btnStyle('ghost'), padding: '3px 10px', fontSize: '0.75rem' }}
                  onClick={goPrev}
                  disabled={pageIndex === 0 || running}
                >
                  ← Prev
                </button>
                <span style={{ color: 'var(--text-tertiary)' }}>Page {pageIndex + 1}</span>
                <button
                  style={{ ...btnStyle('ghost'), padding: '3px 10px', fontSize: '0.75rem' }}
                  onClick={goNext}
                  disabled={!hasMore || running}
                >
                  Next →
                </button>
              </div>
            )}
            <div style={{ maxHeight: 500, overflow: 'auto' }}>
              {results.map((doc) => (
                <button
                  key={doc.id}
                  onClick={() => setSelectedDoc(doc)}
                  style={{
                    width: '100%',
                    textAlign: 'left',
                    padding: '9px 14px',
                    border: 'none',
                    borderBottom: '1px solid var(--border-default)',
                    backgroundColor: selectedDoc?.id === doc.id ? 'var(--bg-tertiary)' : 'transparent',
                    color: 'var(--text-primary)',
                    fontSize: 'var(--text-sm)',
                    cursor: 'pointer',
                    fontFamily: 'monospace',
                  }}
                >
                  {doc.doc_id}
                </button>
              ))}
            </div>
          </div>

          {/* Document preview */}
          {selectedDoc && (
            <div style={{ flex: 1 }}>
              <div style={{
                backgroundColor: 'var(--bg-secondary)',
                borderRadius: 'var(--radius-lg)',
                border: '1px solid var(--border-default)',
                padding: '16px 20px',
                fontFamily: 'monospace',
                fontSize: '0.78rem',
                lineHeight: 1.7,
                whiteSpace: 'pre-wrap',
                wordBreak: 'break-all',
                maxHeight: 500,
                overflow: 'auto',
              }}>
                {JSON.stringify(selectedDoc.data, null, 2)}
              </div>
            </div>
          )}
        </div>
      )}

      {total === 0 && (
        <div style={{ color: 'var(--text-tertiary)', fontSize: 'var(--text-sm)', marginTop: 8 }}>
          No documents matched your query.
        </div>
      )}
    </div>
  );
}
