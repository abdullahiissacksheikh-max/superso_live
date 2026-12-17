import { useEffect, useRef, useState } from 'react';
import { useParams } from 'react-router-dom';
import {
  listBuckets, createBucket, updateBucket, deleteBucket,
  type StorageBucket, type CreateBucketRequest,
} from '../../../services/storage.service';

const PROVIDERS = ['cloudinary', 's3', 'local'] as const;

const GB = 1073741824;

// Storage Limit presets shown in the New Bucket dialog. "unlimited" (the
// default) and "custom" are sentinels handled specially — every other entry
// maps directly to a byte count.
const QUOTA_PRESETS = [
  { label: 'Unlimited', value: 'unlimited' as const },
  { label: '5 GB', value: 5 * GB },
  { label: '10 GB', value: 10 * GB },
  { label: '50 GB', value: 50 * GB },
  { label: '100 GB', value: 100 * GB },
  { label: 'Custom…', value: 'custom' as const },
];

const emptyForm: CreateBucketRequest = {
  name: '',
  description: '',
  visibility: 'private',
  max_file_size: 104857600,
  allowed_types: [],
  quota_bytes: null, // Unlimited by default
  provider: 'cloudinary',
};

function formatBytes(bytes: number) {
  if (bytes < 1024) return `${bytes} B`;
  if (bytes < 1048576) return `${(bytes / 1024).toFixed(1)} KB`;
  if (bytes < 1073741824) return `${(bytes / 1048576).toFixed(1)} MB`;
  return `${(bytes / 1073741824).toFixed(1)} GB`;
}

export default function StorageBuckets() {
  const { id: projectId } = useParams<{ id: string }>();
  return projectId ? <BucketList key={projectId} projectId={projectId} /> : null;
}

function BucketList({projectId}: {projectId: string}) {
  const revision = useRef(0);
  const [loadFailed, setLoadFailed] = useState(false);
  const [buckets, setBuckets] = useState<StorageBucket[]>([]);
  const [loading, setLoading] = useState(true);
  const [showCreate, setShowCreate] = useState(false);
  const [form, setForm] = useState<CreateBucketRequest>(emptyForm);
  const [quotaSelection, setQuotaSelection] = useState<number | 'unlimited' | 'custom'>('unlimited');
  const [customQuotaGB, setCustomQuotaGB] = useState('');
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');

  // Only explicit Unlimited can remove the cap. Overflow would serialize as null.
  const gb = Number(customQuotaGB);
  const bytes = Math.round(gb * GB);
  const invalid = quotaSelection === 'custom' && (gb < 0.1 || !Number.isSafeInteger(bytes));
  const canCreate = !saving && !!form.name.trim() && !invalid;

  const load = () => {
    const request = ++revision.current;
    setLoading(true);
    setError('');
    setLoadFailed(false);
    listBuckets(projectId)
      .then((r) => {
        if (request === revision.current) setBuckets(r.data.data ?? []);
      })
      .catch(() => {
        if (request === revision.current) setLoadFailed(true);
      })
      .finally(() => {
        if (request === revision.current) setLoading(false);
      });
  };

  useEffect(load, [projectId]);

  const handleCreate = async () => {
    if (!canCreate) return;
    setError('');
    const quota_bytes = quotaSelection === 'custom' ? bytes : quotaSelection === 'unlimited' ? null : quotaSelection;
    setSaving(true);
    try {
      await createBucket(projectId, { ...form, quota_bytes });
      setShowCreate(false);
      setForm(emptyForm);
      setQuotaSelection('unlimited');
      setCustomQuotaGB('');
      load();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create bucket');
    } finally {
      setSaving(false);
    }
  };

  const handleToggleActive = async (b: StorageBucket) => {
    if (saving) return;
    setSaving(true);
    try {
      await updateBucket(projectId, b.id, { is_active: !b.is_active });
      load();
    } catch {
      setError('Failed to update bucket');
    } finally {
      setSaving(false);
    }
  };

  const handleDelete = async (b: StorageBucket) => {
    if (saving || !confirm(`Delete bucket "${b.name}"? This cannot be undone.`)) return;
    setSaving(true);
    try {
      await deleteBucket(projectId, b.id);
      load();
    } catch {
      setError('Failed to delete bucket');
    } finally {
      setSaving(false);
    }
  };

  if (loadFailed) return <div role="alert">Failed to load buckets <button onClick={load}>Retry</button></div>;
  if (loading) return <div style={{ padding: 32, color: 'var(--text-secondary)' }}>Loading…</div>;

  return (
    <div style={{ padding: 32 }}>
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 24 }}>
        <div>
          <h2 style={{ margin: 0, fontSize: '1.2rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
            Buckets
          </h2>
          <p style={{ margin: '4px 0 0', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>
            {buckets.length} bucket{buckets.length !== 1 ? 's' : ''}
          </p>
        </div>
        <button
          disabled={saving} onClick={() => {setError(''); setShowCreate(true);}}
          style={{
            padding: '8px 16px', borderRadius: 'var(--radius-md)', border: 'none',
            background: 'var(--accent)', color: 'var(--text-on-accent)', fontSize: 'var(--text-sm)',
            fontWeight: 'var(--font-medium)', cursor: 'pointer',
          }}
        >
          New Bucket
        </button>
      </div>

      {error && !showCreate && <div role="alert" style={{ marginBottom: 16, color: 'var(--error)', fontSize: 'var(--text-sm)' }}>{error}</div>}

      {/* Create modal */}
      {showCreate && (
        <div style={{
          position: 'fixed', inset: 0, background: 'rgba(0,0,0,0.5)', display: 'flex',
          alignItems: 'center', justifyContent: 'center', zIndex: 1000,
        }}>
          <fieldset disabled={saving} aria-label="New bucket" style={{
            margin: 0, minWidth: 0, maxHeight: '90vh', overflowY: 'auto',
            background: 'var(--bg-primary)', borderRadius: 'var(--radius-lg)', padding: 32,
            width: 480, maxWidth: '90vw', border: '1px solid var(--border-default)',
          }}>
            <h3 style={{ margin: '0 0 20px', color: 'var(--text-primary)' }}>New Bucket</h3>
            {error && <div role="alert">{error}</div>}
            {([
              { label: 'Name *', key: 'name', type: 'text' },
              { label: 'Description', key: 'description', type: 'text' },
            ] as const).map(({ label, key, type }) => (
              <div key={key} style={{ marginBottom: 16 }}>
                <label style={{ display: 'block', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginBottom: 6 }}>{label}</label>
                <input
                  type={type}
                  value={(form as unknown as Record<string, unknown>)[key] as string ?? ''}
                  onChange={(e) => setForm((f) => ({ ...f, [key]: e.target.value }))}
                  style={{
                    width: '100%', padding: '8px 12px', borderRadius: 'var(--radius-md)',
                    border: '1px solid var(--border-default)', background: 'var(--bg-secondary)',
                    color: 'var(--text-primary)', fontSize: 'var(--text-sm)', boxSizing: 'border-box',
                  }}
                />
              </div>
            ))}
            <div style={{ marginBottom: 16 }}>
              <label style={{ display: 'block', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginBottom: 6 }}>Provider</label>
              <select
                value={form.provider}
                onChange={(e) => setForm((f) => ({ ...f, provider: e.target.value as typeof f.provider }))}
                style={{
                  width: '100%', padding: '8px 12px', borderRadius: 'var(--radius-md)',
                  border: '1px solid var(--border-default)', background: 'var(--bg-secondary)',
                  color: 'var(--text-primary)', fontSize: 'var(--text-sm)',
                }}
              >
                {PROVIDERS.map((p) => <option key={p} value={p}>{p}</option>)}
              </select>
            </div>
            <div style={{ marginBottom: 16 }}>
              <label style={{ display: 'block', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginBottom: 6 }}>Visibility</label>
              <select
                value={form.visibility}
                onChange={(e) => setForm((f) => ({ ...f, visibility: e.target.value as 'public' | 'private' }))}
                style={{
                  width: '100%', padding: '8px 12px', borderRadius: 'var(--radius-md)',
                  border: '1px solid var(--border-default)', background: 'var(--bg-secondary)',
                  color: 'var(--text-primary)', fontSize: 'var(--text-sm)',
                }}
              >
                <option value="private">Private</option>
                <option value="public">Public</option>
              </select>
            </div>
            <div style={{ marginBottom: 16 }}>
              <label style={{ display: 'block', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginBottom: 6 }}>Storage Limit</label>
              <select
                aria-label="Storage Limit" value={quotaSelection}
                onChange={(e) => {
                  const v = e.target.value;
                  setQuotaSelection(v === 'unlimited' || v === 'custom' ? v : Number(v));
                }}
                style={{
                  width: '100%', padding: '8px 12px', borderRadius: 'var(--radius-md)',
                  border: '1px solid var(--border-default)', background: 'var(--bg-secondary)',
                  color: 'var(--text-primary)', fontSize: 'var(--text-sm)',
                }}
              >
                {QUOTA_PRESETS.map((p) => (
                  <option key={p.label} value={p.value}>{p.label}</option>
                ))}
              </select>
              {quotaSelection === 'custom' && (
                <input
                  type="number"
                  min={0.1}
                  step={0.1}
                  aria-label="Size in GB" aria-invalid={invalid} placeholder="Size in GB"
                  value={customQuotaGB}
                  onChange={(e) => setCustomQuotaGB(e.target.value)}
                  style={{
                    width: '100%', marginTop: 8, padding: '8px 12px', borderRadius: 'var(--radius-md)',
                    border: '1px solid var(--border-default)', background: 'var(--bg-secondary)',
                    color: 'var(--text-primary)', fontSize: 'var(--text-sm)', boxSizing: 'border-box',
                  }}
                />
              )}
              <div style={{ fontSize: '0.72rem', color: 'var(--text-tertiary, var(--text-secondary))', marginTop: 6, lineHeight: 1.5 }}>
                {invalid ? <span role="alert">Enter a valid size of at least 0.1 GB.</span> : 'Unlimited removes the bucket cap. Project limits still apply.'}
              </div>
            </div>
            <div style={{ display: 'flex', gap: 12, justifyContent: 'flex-end', marginTop: 24 }}>
              <button
                onClick={() => {
                  setError('');
                  setShowCreate(false);
                  setForm(emptyForm);
                  setQuotaSelection('unlimited');
                  setCustomQuotaGB('');
                }}
                style={{ padding: '8px 16px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'transparent', color: 'var(--text-secondary)', cursor: 'pointer', fontSize: 'var(--text-sm)' }}
              >Cancel</button>
              <button
                onClick={handleCreate}
                disabled={!canCreate}
                style={{ padding: '8px 16px', borderRadius: 'var(--radius-md)', border: 'none', background: 'var(--accent)', color: 'var(--text-on-accent)', cursor: 'pointer', fontSize: 'var(--text-sm)', opacity: !canCreate ? 0.6 : 1 }}
              >{saving ? 'Creating…' : 'Create'}</button>
            </div>
          </fieldset>
        </div>
      )}

      {/* Bucket list */}
      {buckets.length === 0 ? (
        <div style={{ textAlign: 'center', padding: '60px 0', color: 'var(--text-secondary)' }}>
          No buckets yet. Create your first bucket to start storing files.
        </div>
      ) : (
        <div style={{ display: 'grid', gap: 16 }}>
          {buckets.map((b) => (
            <div key={b.id} style={{
              padding: 20, borderRadius: 'var(--radius-lg)', border: '1px solid var(--border-default)',
              background: 'var(--bg-secondary)', display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start',
            }}>
              <div>
                <div style={{ display: 'flex', alignItems: 'center', gap: 10, marginBottom: 4 }}>
                  <span style={{ fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', fontSize: 'var(--text-base)' }}>{b.name}</span>
                  <span style={{
                    fontSize: '0.65rem', padding: '2px 8px', borderRadius: 4,
                    background: b.is_active ? 'rgba(34,197,94,0.12)' : 'rgba(239,68,68,0.12)',
                    color: b.is_active ? 'var(--success)' : 'var(--error)',
                  }}>
                    {b.is_active ? 'active' : 'inactive'}
                  </span>
                  <span style={{ fontSize: '0.65rem', padding: '2px 8px', borderRadius: 4, background: 'var(--bg-tertiary)', color: 'var(--text-tertiary)' }}>
                    {b.provider}
                  </span>
                  <span style={{ fontSize: '0.65rem', padding: '2px 8px', borderRadius: 4, background: 'var(--bg-tertiary)', color: 'var(--text-tertiary)' }}>
                    {b.visibility}
                  </span>
                </div>
                {b.description && <div style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginBottom: 8 }}>{b.description}</div>}
                <div style={{ display: 'flex', gap: 20, fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
                  <span>{b.file_count.toLocaleString()} files</span>
                  {b.is_unlimited ? (
                    <span>{formatBytes(b.used_bytes)} used • Unlimited</span>
                  ) : (
                    <>
                      <span>{formatBytes(b.used_bytes)} / {formatBytes(b.quota_bytes ?? 0)}</span>
                      <span style={{ color: b.used_percent > 90 ? 'var(--error)' : 'inherit' }}>{b.used_percent.toFixed(1)}% used</span>
                    </>
                  )}
                </div>
                {/* Quota bar — only meaningful (and only shown) for buckets with a real cap */}
                {!b.is_unlimited && (
                  <div style={{ marginTop: 8, height: 4, background: 'var(--bg-tertiary)', borderRadius: 2, width: 240, overflow: 'hidden' }}>
                    <div style={{
                      height: '100%', borderRadius: 2,
                      background: b.used_percent > 90 ? 'var(--error)' : b.used_percent > 70 ? 'var(--warning)' : 'var(--accent)',
                      width: `${Math.min(b.used_percent, 100)}%`,
                      transition: 'width 0.3s',
                    }} />
                  </div>
                )}
              </div>
              <div style={{ display: 'flex', gap: 8 }}>
                <button
                  disabled={saving} onClick={() => handleToggleActive(b)}
                  style={{
                    padding: '6px 12px', borderRadius: 'var(--radius-md)',
                    border: '1px solid var(--border-default)', background: 'transparent',
                    color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', cursor: 'pointer',
                  }}
                >
                  {b.is_active ? 'Disable' : 'Enable'}
                </button>
                <button
                  disabled={saving} onClick={() => handleDelete(b)}
                  style={{
                    padding: '6px 12px', borderRadius: 'var(--radius-md)',
                    border: '1px solid transparent', background: 'rgba(239,68,68,0.08)',
                    color: 'var(--error)', fontSize: 'var(--text-sm)', cursor: 'pointer',
                  }}
                >
                  Delete
                </button>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
