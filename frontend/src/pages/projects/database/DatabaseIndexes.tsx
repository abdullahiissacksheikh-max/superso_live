import { useState, useEffect, useCallback, useMemo } from 'react';
import { useParams } from 'react-router-dom';
import { databaseService } from '../../../services/database.service';
import type { Index, IndexType, IndexField } from '../../../types/database.types';

const INDEX_TYPES: IndexType[] = ['single_field', 'composite', 'unique', 'text', 'ttl'];
const INDEX_STATUSES: Index['status'][] = ['ready', 'building', 'disabled', 'error'];
const FIELD_TYPES = ['string', 'number', 'boolean', 'timestamp'] as const;

type SortKey = 'name' | 'collection' | 'index_type' | 'status' | 'query_count';

const inputStyle: React.CSSProperties = {
  width: '100%',
  padding: '8px 12px',
  borderRadius: 'var(--radius-md)',
  border: '1px solid var(--border-default)',
  backgroundColor: 'var(--bg-primary)',
  color: 'var(--text-primary)',
  fontSize: 'var(--text-sm)',
  outline: 'none',
  boxSizing: 'border-box',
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

function StatusBadge({ status }: { status: Index['status'] }) {
  const colors: Record<string, string> = {
    ready: '#22c55e',
    building: '#f59e0b',
    disabled: 'var(--text-tertiary)',
    error: 'var(--error)',
  };
  return (
    <span style={{
      display: 'inline-flex',
      alignItems: 'center',
      gap: 5,
      fontSize: '0.72rem',
      fontWeight: 'var(--font-medium)',
      color: colors[status] ?? 'var(--text-secondary)',
    }}>
      <span style={{ width: 7, height: 7, borderRadius: '50%', backgroundColor: colors[status] ?? 'var(--border-default)' }} />
      {status}
    </span>
  );
}

function CreateIndexModal({
  projectId,
  onCreated,
  onClose,
}: {
  projectId: string;
  onCreated: () => void;
  onClose: () => void;
}) {
  const [name, setName] = useState('');
  const [collection, setCollection] = useState('');
  const [indexType, setIndexType] = useState<IndexType>('single_field');
  const [fields, setFields] = useState<IndexField[]>([{ field: '', order: 'asc', type: 'string' }]);
  const [saving, setSaving] = useState(false);
  const [err, setErr] = useState<string | null>(null);

  const addField = () => setFields((f) => [...f, { field: '', order: 'asc', type: 'string' }]);
  const removeField = (i: number) => setFields((f) => f.filter((_, idx) => idx !== i));
  const updateField = (i: number, key: keyof IndexField, val: string) =>
    setFields((f) => f.map((item, idx) => idx === i ? { ...item, [key]: val } : item));

  const submit = async () => {
    if (!name.trim() || !collection.trim()) { setErr('Name and collection are required'); return; }
    if (fields.some((f) => !f.field.trim())) { setErr('All field names are required'); return; }
    setSaving(true);
    setErr(null);
    try {
      await databaseService.createIndex(projectId, {
        name: name.trim(),
        collection: collection.trim(),
        index_type: indexType,
        fields,
      });
      onCreated();
      onClose();
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Failed to create index');
    } finally {
      setSaving(false);
    }
  };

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
        width: 500,
        maxHeight: '80vh',
        overflow: 'auto',
        border: '1px solid var(--border-default)',
      }}>
        <h3 style={{ margin: '0 0 20px', fontSize: 'var(--text-base)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
          Create Index
        </h3>

        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12, marginBottom: 16 }}>
          <div>
            <label style={{ display: 'block', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', marginBottom: 4 }}>Name</label>
            <input style={inputStyle} placeholder="idx_users_email" value={name} onChange={(e) => setName(e.target.value)} />
          </div>
          <div>
            <label style={{ display: 'block', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', marginBottom: 4 }}>Collection</label>
            <input style={inputStyle} placeholder="users" value={collection} onChange={(e) => setCollection(e.target.value)} />
          </div>
        </div>

        <div style={{ marginBottom: 16 }}>
          <label style={{ display: 'block', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', marginBottom: 4 }}>Index Type</label>
          <select style={{ ...inputStyle }} value={indexType} onChange={(e) => setIndexType(e.target.value as IndexType)}>
            {INDEX_TYPES.map((t) => <option key={t} value={t}>{t}</option>)}
          </select>
        </div>

        <div style={{ marginBottom: 16 }}>
          <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', marginBottom: 8, fontWeight: 'var(--font-medium)' }}>Fields</div>
          {fields.map((f, i) => (
            <div key={i} style={{ display: 'flex', gap: 8, marginBottom: 8, alignItems: 'center' }}>
              <input style={{ ...inputStyle, flex: 2 }} placeholder="field path" value={f.field} onChange={(e) => updateField(i, 'field', e.target.value)} />
              <select style={{ ...inputStyle, flex: 1 }} value={f.order} onChange={(e) => updateField(i, 'order', e.target.value)}>
                <option value="asc">ASC</option>
                <option value="desc">DESC</option>
              </select>
              <select style={{ ...inputStyle, flex: 1 }} value={f.type} onChange={(e) => updateField(i, 'type', e.target.value)}>
                {FIELD_TYPES.map((t) => <option key={t} value={t}>{t}</option>)}
              </select>
              {fields.length > 1 && (
                <button style={{ ...btnStyle('danger'), padding: '6px 8px' }} onClick={() => removeField(i)}>✕</button>
              )}
            </div>
          ))}
          <button style={{ ...btnStyle('ghost'), fontSize: '0.75rem', padding: '4px 10px', marginTop: 4 }} onClick={addField}>
            + Add field
          </button>
        </div>

        {err && <p style={{ color: 'var(--error)', fontSize: 'var(--text-xs)', marginBottom: 12 }}>{err}</p>}

        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8 }}>
          <button style={btnStyle('ghost')} onClick={onClose}>Cancel</button>
          <button style={btnStyle('primary')} onClick={submit} disabled={saving}>
            {saving ? 'Creating…' : 'Create Index'}
          </button>
        </div>
      </div>
    </div>
  );
}

export default function DatabaseIndexes() {
  const { id: projectId } = useParams<{ id: string }>();

  const [indexes, setIndexes] = useState<Index[]>([]);
  const [loading, setLoading] = useState(true);
  const [err, setErr] = useState<string | null>(null);
  const [showCreate, setShowCreate] = useState(false);
  const [actingId, setActingId] = useState<string | null>(null);

  // Search/filter/sort — client-side over the already-fetched index list
  // (no new backend endpoint; dashboard polish only).
  const [search, setSearch] = useState('');
  const [statusFilter, setStatusFilter] = useState<'all' | Index['status']>('all');
  const [typeFilter, setTypeFilter] = useState<'all' | IndexType>('all');
  const [sortKey, setSortKey] = useState<SortKey>('name');
  const [sortDir, setSortDir] = useState<'asc' | 'desc'>('asc');

  const toggleSort = (key: SortKey) => {
    if (sortKey === key) {
      setSortDir((d) => (d === 'asc' ? 'desc' : 'asc'));
    } else {
      setSortKey(key);
      setSortDir('asc');
    }
  };

  const visibleIndexes = useMemo(() => {
    const q = search.trim().toLowerCase();
    let list = indexes.filter((idx) => {
      if (statusFilter !== 'all' && idx.status !== statusFilter) return false;
      if (typeFilter !== 'all' && idx.index_type !== typeFilter) return false;
      if (!q) return true;
      return (
        idx.name.toLowerCase().includes(q) ||
        idx.collection.toLowerCase().includes(q) ||
        idx.fields.some((f) => f.field.toLowerCase().includes(q))
      );
    });
    list = [...list].sort((a, b) => {
      let cmp: number;
      if (sortKey === 'query_count') {
        cmp = a.query_count - b.query_count;
      } else {
        cmp = String(a[sortKey]).localeCompare(String(b[sortKey]));
      }
      return sortDir === 'asc' ? cmp : -cmp;
    });
    return list;
  }, [indexes, search, statusFilter, typeFilter, sortKey, sortDir]);

  const sortIndicator = (key: SortKey) => (sortKey === key ? (sortDir === 'asc' ? ' ▲' : ' ▼') : '');

  const fetchIndexes = useCallback(() => {
    if (!projectId) return;
    setLoading(true);
    databaseService.listIndexes(projectId)
      .then(setIndexes)
      .catch((e) => setErr(e instanceof Error ? e.message : 'Failed to load indexes'))
      .finally(() => setLoading(false));
  }, [projectId]);

  useEffect(() => { fetchIndexes(); }, [fetchIndexes]);

  const toggle = async (index: Index) => {
    if (!projectId) return;
    setActingId(index.id);
    try {
      if (index.status === 'ready') {
        await databaseService.disableIndex(projectId, index.id);
      } else {
        await databaseService.enableIndex(projectId, index.id);
      }
      fetchIndexes();
    } catch (e) {
      alert(e instanceof Error ? e.message : 'Failed to toggle index');
    } finally {
      setActingId(null);
    }
  };

  const handleDelete = async (indexId: string) => {
    if (!projectId || !confirm('Delete this index?')) return;
    setActingId(indexId);
    try {
      await databaseService.deleteIndex(projectId, indexId);
      fetchIndexes();
    } catch (e) {
      alert(e instanceof Error ? e.message : 'Failed to delete index');
    } finally {
      setActingId(null);
    }
  };

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)', maxWidth: 1000 }}>
      <div style={{ display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between', marginBottom: 24 }}>
        <div>
          <h1 style={{ margin: 0, fontSize: 'var(--text-lg)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
            Indexes
          </h1>
          <p style={{ margin: '6px 0 0', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
            Manage indexes to speed up document queries.
          </p>
        </div>
        <button style={btnStyle('primary')} onClick={() => setShowCreate(true)}>
          + Create Index
        </button>
      </div>

      {loading && (
        <div style={{ color: 'var(--text-tertiary)', fontSize: 'var(--text-sm)' }}>Loading indexes…</div>
      )}
      {err && <p style={{ color: 'var(--error)' }}>{err}</p>}

      {!loading && indexes.length > 0 && (
        <div style={{ display: 'flex', gap: 10, marginBottom: 16, flexWrap: 'wrap' }}>
          <input
            style={{ ...inputStyle, width: 240 }}
            placeholder="Search name, collection, or field…"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
          />
          <select
            style={{ ...inputStyle, width: 150 }}
            value={statusFilter}
            onChange={(e) => setStatusFilter(e.target.value as 'all' | Index['status'])}
          >
            <option value="all">All statuses</option>
            {INDEX_STATUSES.map((s) => <option key={s} value={s}>{s}</option>)}
          </select>
          <select
            style={{ ...inputStyle, width: 150 }}
            value={typeFilter}
            onChange={(e) => setTypeFilter(e.target.value as 'all' | IndexType)}
          >
            <option value="all">All types</option>
            {INDEX_TYPES.map((t) => <option key={t} value={t}>{t}</option>)}
          </select>
          {(search || statusFilter !== 'all' || typeFilter !== 'all') && (
            <button
              style={{ ...btnStyle('ghost'), padding: '4px 10px', fontSize: '0.75rem' }}
              onClick={() => { setSearch(''); setStatusFilter('all'); setTypeFilter('all'); }}
            >
              Clear filters
            </button>
          )}
        </div>
      )}

      {!loading && indexes.length === 0 && (
        <div style={{
          textAlign: 'center',
          padding: '60px 20px',
          border: '1px dashed var(--border-default)',
          borderRadius: 'var(--radius-lg)',
          color: 'var(--text-tertiary)',
          fontSize: 'var(--text-sm)',
        }}>
          No indexes yet. Create one to accelerate your queries.
        </div>
      )}

      {!loading && indexes.length > 0 && visibleIndexes.length === 0 && (
        <div style={{
          textAlign: 'center',
          padding: '40px 20px',
          border: '1px dashed var(--border-default)',
          borderRadius: 'var(--radius-lg)',
          color: 'var(--text-tertiary)',
          fontSize: 'var(--text-sm)',
        }}>
          No indexes match your search/filters.
        </div>
      )}

      {visibleIndexes.length > 0 && (
        <div style={{
          border: '1px solid var(--border-default)',
          borderRadius: 'var(--radius-lg)',
          overflow: 'hidden',
        }}>
          <table style={{ width: '100%', borderCollapse: 'collapse', fontSize: 'var(--text-sm)' }}>
            <thead>
              <tr style={{ backgroundColor: 'var(--bg-overlay)' }}>
                {([
                  ['Name', 'name'],
                  ['Collection', 'collection'],
                  ['Type', 'index_type'],
                  ['Fields', null],
                  ['Status', 'status'],
                  ['Queries', 'query_count'],
                  ['', null],
                ] as [string, SortKey | null][]).map(([label, key]) => (
                  <th
                    key={label || 'actions'}
                    onClick={key ? () => toggleSort(key) : undefined}
                    style={{
                      padding: '9px 14px',
                      textAlign: 'left',
                      fontWeight: 'var(--font-medium)',
                      color: 'var(--text-secondary)',
                      borderBottom: '1px solid var(--border-default)',
                      cursor: key ? 'pointer' : 'default',
                      userSelect: 'none',
                    }}
                  >
                    {label}{key ? sortIndicator(key) : ''}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {visibleIndexes.map((idx, i) => (
                <tr key={idx.id} style={{ borderBottom: i < visibleIndexes.length - 1 ? '1px solid var(--border-default)' : 'none' }}>
                  <td style={{ padding: '10px 14px', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)', fontFamily: 'monospace', fontSize: '0.8rem' }}>
                    {idx.name}
                  </td>
                  <td style={{ padding: '10px 14px', color: 'var(--text-secondary)', fontFamily: 'monospace', fontSize: '0.8rem' }}>
                    {idx.collection}
                  </td>
                  <td style={{ padding: '10px 14px', color: 'var(--text-secondary)' }}>{idx.index_type}</td>
                  <td style={{ padding: '10px 14px', color: 'var(--text-secondary)', fontFamily: 'monospace', fontSize: '0.75rem' }}>
                    {idx.fields.map((f) => f.field).join(', ')}
                  </td>
                  <td style={{ padding: '10px 14px' }}>
                    <StatusBadge status={idx.status} />
                  </td>
                  <td style={{ padding: '10px 14px', color: 'var(--text-secondary)' }}>{idx.query_count}</td>
                  <td style={{ padding: '10px 14px' }}>
                    <div style={{ display: 'flex', gap: 6 }}>
                      <button
                        style={{ ...btnStyle('ghost'), padding: '4px 10px', fontSize: '0.75rem' }}
                        onClick={() => toggle(idx)}
                        disabled={actingId === idx.id || idx.status === 'building' || idx.status === 'error'}
                      >
                        {idx.status === 'ready' ? 'Disable' : 'Enable'}
                      </button>
                      <button
                        style={{ ...btnStyle('danger'), padding: '4px 10px', fontSize: '0.75rem', border: 'none' }}
                        onClick={() => handleDelete(idx.id)}
                        disabled={actingId === idx.id}
                      >
                        Delete
                      </button>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {showCreate && projectId && (
        <CreateIndexModal
          projectId={projectId}
          onCreated={fetchIndexes}
          onClose={() => setShowCreate(false)}
        />
      )}
    </div>
  );
}
