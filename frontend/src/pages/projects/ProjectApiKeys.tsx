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
    apiKeys,
    isLoading,
    error,
    filters,
    setFilters,
    refresh,
    create,
    update,
    rotate,
    setStatus,
    remove,
  } = useApiKeys(project.id);

  const [createOpen, setCreateOpen] = useState(false);
  const [revealKey, setRevealKey] = useState<string | null>(null);
  const [editTarget, setEditTarget] = useState<APIKey | null>(null);
  const [rotateTarget, setRotateTarget] = useState<APIKey | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<APIKey | null>(null);
  const [submitting, setSubmitting] = useState(false);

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

  const inFlight = useRef(false);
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
    <div className="ss-page">
      {/* ── Page Header ─────────────────────────────────────────────────── */}
      <div className="ss-page-header">
        <div>
          <h1 className="ss-page-title">API Keys</h1>
          <p className="ss-page-subtitle">
            Issue, scope, rotate, and revoke authentication credentials for client and server applications.
          </p>
          <p style={{ margin: '8px 0 0', fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', maxWidth: 700 }}>
            Keys with Users:admin can manage project user accounts. Keep them on trusted servers only; never place them in browser or mobile code.
          </p>
        </div>

        <button
          type="button"
          onClick={() => setCreateOpen(true)}
          style={{
            height: 38,
            padding: '0 16px',
            borderRadius: 'var(--radius-md)',
            border: '1px solid transparent',
            backgroundColor: 'var(--accent-primary)',
            color: 'var(--text-on-accent)',
            fontSize: 'var(--text-sm)',
            fontWeight: 'var(--font-medium)',
            cursor: 'pointer',
            display: 'inline-flex',
            alignItems: 'center',
            gap: 8,
            boxShadow: 'var(--shadow-xs)',
            letterSpacing: '-0.01em',
          }}
        >
          <svg width="13" height="13" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2.5" strokeLinecap="round">
            <path d="M12 5v14M5 12h14" />
          </svg>
          New Key
        </button>
      </div>

      {/* ── Filter & Search Toolbar ─────────────────────────────────────── */}
      <div className="ss-toolbar">
        <div className="ss-search-box">
          <SearchIcon
            style={{
              position: 'absolute',
              left: 11,
              top: '50%',
              transform: 'translateY(-50%)',
              color: 'var(--text-muted)',
              pointerEvents: 'none',
            }}
          />
          <input
            type="text"
            value={filters.search}
            onChange={(e) => setFilters({ search: e.target.value })}
            placeholder="Search keys…"
            aria-label="Search keys"
            style={{
              height: 36,
              width: '100%',
              paddingLeft: 34,
              paddingRight: 12,
              borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-control)',
              backgroundColor: 'var(--bg-surface)',
              color: 'var(--text-primary)',
              fontSize: 'var(--text-sm)',
              outline: 'none',
              transition: 'border-color var(--transition-fast), box-shadow var(--transition-fast)',
            }}
            onFocus={(e) => {
              e.currentTarget.style.borderColor = 'var(--border-focus)';
              e.currentTarget.style.boxShadow = '0 0 0 3px var(--accent-subtle)';
            }}
            onBlur={(e) => {
              e.currentTarget.style.borderColor = 'var(--border-control)';
              e.currentTarget.style.boxShadow = 'none';
            }}
          />
        </div>

        <div style={{ display: 'flex', gap: 8, alignItems: 'center', flexWrap: 'wrap' }}>
          <FilterSelect
            value={filters.env}
            onChange={(v) => setFilters({ env: v as typeof filters.env })}
            options={[
              { value: '', label: 'All Environments' },
              { value: 'development', label: 'Development' },
              { value: 'production', label: 'Production' },
            ]}
          />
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
          <FilterSelect
            value={filters.sort}
            onChange={(v) => setFilters({ sort: v as typeof filters.sort })}
            options={[
              { value: 'newest', label: 'Newest First' },
              { value: 'oldest', label: 'Oldest First' },
              { value: 'recently_used', label: 'Recently Used' },
            ]}
          />
        </div>
      </div>

      {/* ── Loading ──────────────────────────────────────────────────────── */}
      {isLoading && (
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(min(100%, 300px), 1fr))', gap: 16 }}>
          {[1, 2, 3].map((i) => (
            <div
              key={i}
              className="ss-card"
              style={{
                overflow: 'hidden',
                height: 200,
                backgroundColor: 'var(--bg-surface)',
                animation: 'ss-pulse 1.5s ease-in-out infinite',
              }}
            />
          ))}
        </div>
      )}

      {/* ── Error ────────────────────────────────────────────────────────── */}
      {actionError && (
        <div
          role="alert"
          style={{
            padding: '10px 14px',
            marginBottom: 16,
            borderRadius: 'var(--radius-md)',
            border: '1px solid var(--status-danger-border)',
            backgroundColor: 'var(--status-danger-bg)',
            color: 'var(--status-danger-fg)',
            fontSize: 'var(--text-sm)',
          }}
        >
          {actionError}
        </div>
      )}

      {!isLoading && error && (
        <div className="ss-card" style={{ textAlign: 'center', padding: '48px 24px' }}>
          <p style={{ fontSize: 'var(--text-sm)', color: 'var(--status-danger-fg)', marginBottom: 14 }}>{error}</p>
          <button
            type="button"
            onClick={refresh}
            style={{
              height: 36,
              padding: '0 16px',
              borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-subtle)',
              backgroundColor: 'var(--bg-surface)',
              color: 'var(--text-primary)',
              fontSize: 'var(--text-sm)',
              fontWeight: 'var(--font-medium)',
              cursor: 'pointer',
            }}
          >
            Retry
          </button>
        </div>
      )}

      {/* ── Empty state ───────────────────────────────────────────────────── */}
      {!isLoading && !error && apiKeys.length === 0 && (
        <div
          className="ss-card"
          style={{
            display: 'flex',
            flexDirection: 'column',
            alignItems: 'center',
            justifyContent: 'center',
            padding: '56px 24px',
            textAlign: 'center',
          }}
        >
          <div
            style={{
              width: 48,
              height: 48,
              borderRadius: 'var(--radius-lg)',
              backgroundColor: 'var(--accent-surface)',
              border: '1px solid var(--accent-border)',
              color: 'var(--accent-primary)',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              marginBottom: 16,
            }}
          >
            <KeyIcon />
          </div>
          <p style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', marginBottom: 6 }}>
            {filters.search || filters.env || filters.status ? 'No keys match your filters' : 'No API keys yet'}
          </p>
          <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', marginBottom: 20 }}>
            {filters.search || filters.env || filters.status
              ? 'Try adjusting your search or filters'
              : 'Create an API key to get started'}
          </p>
          {!filters.search && !filters.env && !filters.status && (
            <button
              type="button"
              onClick={() => setCreateOpen(true)}
              style={{
                height: 36,
                padding: '0 20px',
                borderRadius: 'var(--radius-md)',
                border: 'none',
                backgroundColor: 'var(--accent-primary)',
                color: 'var(--text-on-accent)',
                fontSize: 'var(--text-sm)',
                fontWeight: 'var(--font-medium)',
                cursor: 'pointer',
              }}
            >
              Create API Key
            </button>
          )}
        </div>
      )}

      {/* ── Key grid ─────────────────────────────────────────────────────── */}
      {!isLoading && !error && apiKeys.length > 0 && (
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(min(100%, 300px), 1fr))', gap: 16 }}>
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

function FilterSelect({
  value,
  onChange,
  options,
}: {
  value: string;
  onChange: (v: string) => void;
  options: { value: string; label: string }[];
}) {
  return (
    <select
      value={value}
      onChange={(e) => onChange(e.target.value)}
      style={{
        height: 36,
        padding: '0 12px',
        borderRadius: 'var(--radius-md)',
        border: '1px solid var(--border-control)',
        backgroundColor: 'var(--bg-surface)',
        color: 'var(--text-primary)',
        fontSize: 'var(--text-xs)',
        fontWeight: 'var(--font-medium)',
        cursor: 'pointer',
        outline: 'none',
      }}
    >
      {options.map((o) => (
        <option key={o.value} value={o.value}>
          {o.label}
        </option>
      ))}
    </select>
  );
}

function SearchIcon({ style }: { style?: React.CSSProperties }) {
  return (
    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" style={style}>
      <circle cx="11" cy="11" r="8" />
      <path d="m21 21-4.35-4.35" />
    </svg>
  );
}

function KeyIcon() {
  return (
    <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round">
      <path d="M21 2l-2 2m-7.61 7.61a5.5 5.5 0 1 1-7.778 7.778 5.5 5.5 0 0 1 7.777-7.777zm0 0L15.5 7.5m0 0l3 3L22 7l-3-3m-3.5 3.5L19 4" />
    </svg>
  );
}
