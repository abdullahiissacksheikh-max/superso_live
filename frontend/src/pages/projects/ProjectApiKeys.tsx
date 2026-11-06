import { useRef, useState } from 'react';
import { useOutletContext } from 'react-router-dom';
import type { Project } from '../../types/project.types';
import type { APIKey, CreateAPIKeyResponse, RotateAPIKeyResponse } from '../../types/api-key.types';
import { useApiKeys } from '../../hooks/useApiKeys';
import ApiKeyCard from '../../components/api-keys/ApiKeyCard';
import CreateApiKeyModal from '../../components/api-keys/CreateApiKeyModal';
import ApiKeyRevealModal from '../../components/api-keys/ApiKeyRevealModal';
import EditApiKeyModal from '../../components/api-keys/EditApiKeyModal';
import RotateApiKeyModal from '../../components/api-keys/RotateApiKeyModal';
import DeleteApiKeyModal from '../../components/api-keys/DeleteApiKeyModal';
import type { CreateAPIKeyPayload, UpdateAPIKeyPayload } from '../../types/api-key.types';

interface OutletContext {
  project: Project;
  setProject: (p: Project) => void;
}

export default function ProjectApiKeys() {
  const { project } = useOutletContext<OutletContext>();
  const {
    apiKeys, isLoading, error,
    filters, setFilters, refresh,
    create, update, rotate, setStatus, remove,
  } = useApiKeys(project.id);

  // Modal state
  const [createOpen, setCreateOpen] = useState(false);
  const [revealKey, setRevealKey] = useState<string | null>(null);
  const [editTarget, setEditTarget] = useState<APIKey | null>(null);
  const [rotateTarget, setRotateTarget] = useState<APIKey | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<APIKey | null>(null);
  const [submitting, setSubmitting] = useState(false);

  // ── Handlers ────────────────────────────────────────────────────────────────

  const handleCreate = async (payload: CreateAPIKeyPayload) => {
    setSubmitting(true);
    try {
      const result: CreateAPIKeyResponse = await create(payload);
      setCreateOpen(false);
      setRevealKey(result.plain_key);
    } finally {
      setSubmitting(false);
    }
  };

  const handleUpdate = async (keyId: string, payload: UpdateAPIKeyPayload) => {
    setSubmitting(true);
    try {
      await update(keyId, payload);
      setEditTarget(null);
    } finally {
      setSubmitting(false);
    }
  };

  // Rotate and delete hold `submitting` so the confirm button cannot fire a
  // second request (a double rotation would discard the first new secret).
  const inFlight = useRef(false); // synchronous guard; state updates are async
  const handleRotate = async (keyId: string): Promise<string> => {
    if (inFlight.current) throw new Error('A request is already in progress');
    inFlight.current = true;
    setSubmitting(true);
    try {
      const result: RotateAPIKeyResponse = await rotate(keyId);
      return result.plain_key;
    } finally {
      inFlight.current = false;
      setSubmitting(false);
    }
  };

  const [actionError, setActionError] = useState<string | null>(null);

  const handleSetStatus = async (key: APIKey, isActive: boolean) => {
    setActionError(null);
    try {
      await setStatus(key.id, isActive);
    } catch (err) {
      setActionError(err instanceof Error ? err.message : 'The key status could not be changed.');
    }
  };

  const handleDelete = async (keyId: string) => {
    if (inFlight.current) return;
    inFlight.current = true;
    setSubmitting(true);
    try {
      await remove(keyId);
      setDeleteTarget(null);
    } finally {
      inFlight.current = false;
      setSubmitting(false);
    }
  };

  return (
    <div style={{ padding: '32px 32px 80px' }}>
      {/* ── Top bar ─────────────────────────────────────────────────────── */}
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 24, gap: 12, flexWrap: 'wrap' }}>
        <h1 style={{ fontSize: 'var(--text-lg)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', letterSpacing: '-0.03em' }}>
          API Keys
        </h1>

        <div style={{ display: 'flex', gap: 8, alignItems: 'center', flexWrap: 'wrap' }}>
          {/* Search */}
          <div style={{ position: 'relative' }}>
            <SearchIcon style={{ position: 'absolute', left: 10, top: '50%', transform: 'translateY(-50%)', color: 'var(--text-tertiary)', pointerEvents: 'none' }} />
            <input
              type="text"
              value={filters.search}
              onChange={(e) => setFilters({ search: e.target.value })}
              placeholder="Search keys…"
              style={{
                height: 34, paddingLeft: 32, paddingRight: 12,
                borderRadius: 'var(--radius-md)',
                border: '1px solid var(--border-default)',
                backgroundColor: 'var(--bg-secondary)',
                color: 'var(--text-primary)',
                fontSize: 'var(--text-sm)', outline: 'none', width: 200,
                transition: 'border-color var(--transition-fast)',
              }}
              onFocus={(e) => { e.currentTarget.style.borderColor = 'var(--border-strong)'; }}
              onBlur={(e) => { e.currentTarget.style.borderColor = 'var(--border-default)'; }}
            />
          </div>

          {/* Environment filter */}
          <FilterSelect
            value={filters.env}
            onChange={(v) => setFilters({ env: v as typeof filters.env })}
            options={[
              { value: '', label: 'All Environments' },
              { value: 'development', label: 'Development' },
              { value: 'production', label: 'Production' },
            ]}
          />

          {/* Status filter */}
          <FilterSelect
            value={filters.status}
            onChange={(v) => setFilters({ status: v as typeof filters.status })}
            options={[
              { value: '', label: 'All Statuses' },
              { value: 'active', label: 'Active' },
              { value: 'disabled', label: 'Disabled' },
              { value: 'expired', label: 'Expired' },
            ]}
          />

          {/* Sort */}
          <FilterSelect
            value={filters.sort}
            onChange={(v) => setFilters({ sort: v as typeof filters.sort })}
            options={[
              { value: 'newest', label: 'Newest First' },
              { value: 'oldest', label: 'Oldest First' },
              { value: 'recently_used', label: 'Recently Used' },
            ]}
          />

          {/* Create button */}
          <button
            onClick={() => setCreateOpen(true)}
            style={{
              height: 34, padding: '0 14px',
              borderRadius: 'var(--radius-md)', border: 'none',
              backgroundColor: 'var(--accent)', color: 'var(--text-inverse)',
              fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)',
              cursor: 'pointer',
              display: 'flex', alignItems: 'center', gap: 6,
              transition: 'opacity var(--transition-fast)',
              letterSpacing: '-0.01em',
            }}
            onMouseEnter={(e) => { e.currentTarget.style.opacity = '0.85'; }}
            onMouseLeave={(e) => { e.currentTarget.style.opacity = '1'; }}
          >
            <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round">
              <path d="M12 5v14M5 12h14" />
            </svg>
            New Key
          </button>
        </div>
      </div>

      {/* ── Loading ──────────────────────────────────────────────────────── */}
      {isLoading && (
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(300px, 1fr))', gap: 16 }}>
          {[1, 2, 3].map((i) => (
            <div key={i} style={{ border: '1px solid var(--border-default)', borderRadius: 'var(--radius-lg)', overflow: 'hidden', height: 200, backgroundColor: 'var(--bg-secondary)', animation: 'pulse 1.5s ease-in-out infinite' }}>
              <style>{`@keyframes pulse{0%,100%{opacity:1}50%{opacity:0.6}}`}</style>
            </div>
          ))}
        </div>
      )}

      {/* ── Error ────────────────────────────────────────────────────────── */}
      {actionError && (
        <div role="alert" style={{ padding: '10px 12px', marginBottom: 16, borderRadius: 'var(--radius-md)', border: '1px solid var(--error)', backgroundColor: 'var(--error-bg)', color: 'var(--error)', fontSize: 'var(--text-sm)' }}>
          {actionError}
        </div>
      )}

      {!isLoading && error && (
        <div style={{ textAlign: 'center', paddingTop: 60 }}>
          <p style={{ fontSize: 'var(--text-sm)', color: 'var(--error)', marginBottom: 12 }}>{error}</p>
          <button onClick={refresh} style={{ height: 34, padding: '0 16px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', backgroundColor: 'transparent', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', cursor: 'pointer' }}>
            Retry
          </button>
        </div>
      )}

      {/* ── Empty state ───────────────────────────────────────────────────── */}
      {!isLoading && !error && apiKeys.length === 0 && (
        <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', justifyContent: 'center', paddingTop: 80, textAlign: 'center' }}>
          <div style={{
            width: 48, height: 48,
            borderRadius: 'var(--radius-lg)',
            backgroundColor: 'var(--bg-secondary)',
            border: '1px solid var(--border-default)',
            display: 'flex', alignItems: 'center', justifyContent: 'center',
            marginBottom: 16,
          }}>
            <KeyIcon />
          </div>
          <p style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-secondary)', marginBottom: 6 }}>
            {filters.search || filters.env || filters.status
              ? 'No keys match your filters'
              : 'No API keys yet'}
          </p>
          <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', marginBottom: 20 }}>
            {filters.search || filters.env || filters.status
              ? 'Try adjusting your search or filters'
              : 'Create an API key to get started'}
          </p>
          {!filters.search && !filters.env && !filters.status && (
            <button
              onClick={() => setCreateOpen(true)}
              style={{ height: 36, padding: '0 20px', borderRadius: 'var(--radius-md)', border: 'none', backgroundColor: 'var(--accent)', color: 'var(--text-inverse)', fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', cursor: 'pointer' }}
            >
              Create API Key
            </button>
          )}
        </div>
      )}

      {/* ── Key grid ─────────────────────────────────────────────────────── */}
      {!isLoading && !error && apiKeys.length > 0 && (
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(300px, 1fr))', gap: 16 }}>
          {apiKeys.map((key) => (
            <ApiKeyCard
              key={key.id}
              apiKey={key}
              onEdit={setEditTarget}
              onRotate={setRotateTarget}
              onSetStatus={handleSetStatus}
              onDelete={setDeleteTarget}
            />
          ))}
        </div>
      )}

      {/* ── Modals ───────────────────────────────────────────────────────── */}
      <CreateApiKeyModal
        isOpen={createOpen}
        isSubmitting={submitting}
        onClose={() => setCreateOpen(false)}
        onCreate={handleCreate}
      />

      <ApiKeyRevealModal
        isOpen={revealKey !== null}
        plainKey={revealKey ?? ''}
        origin="created"
        onDone={() => setRevealKey(null)}
      />

      <EditApiKeyModal
        apiKey={editTarget}
        isOpen={editTarget !== null}
        isSubmitting={submitting}
        onClose={() => setEditTarget(null)}
        onUpdate={handleUpdate}
      />

      <RotateApiKeyModal
        apiKey={rotateTarget}
        isOpen={rotateTarget !== null}
        isSubmitting={submitting}
        onClose={() => setRotateTarget(null)}
        onRotate={handleRotate}
      />

      <DeleteApiKeyModal
        apiKey={deleteTarget}
        isOpen={deleteTarget !== null}
        isSubmitting={submitting}
        onClose={() => setDeleteTarget(null)}
        onDelete={handleDelete}
      />
    </div>
  );
}

// ── Sub-components ─────────────────────────────────────────────────────────────

function FilterSelect({ value, onChange, options }: {
  value: string;
  onChange: (v: string) => void;
  options: { value: string; label: string }[];
}) {
  return (
    <select
      value={value}
      onChange={(e) => onChange(e.target.value)}
      style={{
        height: 34, padding: '0 10px',
        borderRadius: 'var(--radius-md)',
        border: '1px solid var(--border-default)',
        backgroundColor: 'var(--bg-secondary)',
        color: 'var(--text-secondary)',
        fontSize: 'var(--text-sm)', cursor: 'pointer', outline: 'none',
      }}
    >
      {options.map((o) => (
        <option key={o.value} value={o.value}>{o.label}</option>
      ))}
    </select>
  );
}

function SearchIcon({ style }: { style?: React.CSSProperties }) {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" style={style}>
      <circle cx="11" cy="11" r="8" /><path d="m21 21-4.35-4.35" />
    </svg>
  );
}

function KeyIcon() {
  return (
    <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="var(--text-tertiary)" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round">
      <path d="M21 2l-2 2m-7.61 7.61a5.5 5.5 0 1 1-7.778 7.778 5.5 5.5 0 0 1 7.777-7.777zm0 0L15.5 7.5m0 0l3 3L22 7l-3-3m-3.5 3.5L19 4" />
    </svg>
  );
}
