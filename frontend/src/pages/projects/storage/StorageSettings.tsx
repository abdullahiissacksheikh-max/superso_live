import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import {
  listWebhooks, createWebhook, deleteWebhook, updateWebhook,
  type StorageWebhook, type CreateWebhookRequest,
} from '../../../services/storage.service';
import PolicySettings from '../../../components/security/PolicySettings';

const WEBHOOK_EVENTS = [
  'file.uploaded',
  'file.deleted',
  'file.updated',
  'bucket.created',
  'bucket.deleted',
];

export default function StorageSettings() {
  const { id: projectId } = useParams<{ id: string }>();
  const [webhooks, setWebhooks] = useState<StorageWebhook[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const [showForm, setShowForm] = useState(false);
  const [form, setForm] = useState<CreateWebhookRequest>({ name: '', url: '', events: [] });
  const [saving, setSaving] = useState(false);

  const load = () => {
    if (!projectId) return;
    setLoading(true);
    listWebhooks(projectId)
      .then((r) => setWebhooks(r.data.data))
      .catch(() => setError('Failed to load webhooks'))
      .finally(() => setLoading(false));
  };

  useEffect(load, [projectId]);

  const handleCreate = async () => {
    if (!projectId || !form.url) return;
    setSaving(true);
    try {
      await createWebhook(projectId, form);
      setShowForm(false);
      setForm({ name: '', url: '', events: [] });
      load();
    } catch {
      setError('Failed to create webhook');
    } finally {
      setSaving(false);
    }
  };

  const handleToggle = async (w: StorageWebhook) => {
    if (!projectId) return;
    try {
      await updateWebhook(projectId, w.id, { is_active: !w.is_active });
      load();
    } catch {
      setError('Failed to update webhook');
    }
  };

  const handleDelete = async (id: string) => {
    if (!projectId || !confirm('Delete this webhook?')) return;
    try {
      await deleteWebhook(projectId, id);
      setWebhooks((prev) => prev.filter((x) => x.id !== id));
    } catch {
      setError('Failed to delete webhook');
    }
  };

  const inputStyle = {
    width: '100%', padding: '8px 12px', borderRadius: 'var(--radius-md)',
    border: '1px solid var(--border-default)', background: 'var(--bg-secondary)',
    color: 'var(--text-primary)', fontSize: 'var(--text-sm)', boxSizing: 'border-box' as const,
  };
  const labelStyle = { display: 'block' as const, fontSize: '0.75rem', color: 'var(--text-secondary)', marginBottom: 4, fontWeight: 500 };

  if (loading) return <div style={{ padding: 32, color: 'var(--text-secondary)' }}>Loading…</div>;

  return (
    <div style={{ padding: 32 }}>
      <div style={{ marginBottom: 28 }}>
        <h2 style={{ margin: 0, fontSize: '1.2rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>Settings</h2>
        <p style={{ margin: '4px 0 0', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>Webhook configuration for storage events</p>
      </div>

      {error && <div style={{ marginBottom: 16, padding: '10px 14px', borderRadius: 'var(--radius-md)', background: 'rgba(239,68,68,0.1)', color: 'var(--error)', fontSize: 'var(--text-sm)' }}>{error}</div>}

      {/* Access policies (ARCH-08) */}
      {projectId && (
        <div style={{ marginBottom: 28, maxWidth: 760 }}>
          <PolicySettings
            projectId={projectId}
            title="Access"
            description="Who may upload and delete files, and who may create, update and delete buckets, with a user token. Trusted server keys are always allowed."
            rows={[
              { name: 'storage.write', label: 'Upload and delete files' },
              { name: 'storage.manage', label: 'Manage buckets (create, update, delete)' },
            ]}
            service="storage"
          />
        </div>
      )}

      {/* Webhooks */}
      <section>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
          <div>
            <h3 style={{ margin: 0, fontSize: '0.95rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>Webhooks</h3>
            <p style={{ margin: '3px 0 0', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
              Receive HTTP POST callbacks when storage events occur.
            </p>
          </div>
          <button
            onClick={() => setShowForm(true)}
            style={{ padding: '7px 14px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'transparent', color: 'var(--text-primary)', fontSize: 'var(--text-sm)', cursor: 'pointer' }}
          >+ Add Webhook</button>
        </div>

        {showForm && (
          <div style={{ padding: 20, borderRadius: 'var(--radius-lg)', border: '1px solid var(--border-default)', background: 'var(--bg-secondary)', marginBottom: 20 }}>
            <h4 style={{ margin: '0 0 16px', color: 'var(--text-primary)', fontSize: 'var(--text-sm)' }}>New Webhook</h4>
            <div style={{ marginBottom: 12 }}>
              <label style={labelStyle}>Name</label>
              <input
                type="text"
                placeholder="e.g. My Webhook"
                value={form.name}
                onChange={(e) => setForm((f) => ({ ...f, name: e.target.value }))}
                style={inputStyle}
              />
            </div>
            <div style={{ marginBottom: 12 }}>
              <label style={labelStyle}>Endpoint URL</label>
              <input
                type="url"
                placeholder="https://example.com/webhooks/storage"
                value={form.url}
                onChange={(e) => setForm((f) => ({ ...f, url: e.target.value }))}
                style={inputStyle}
              />
            </div>
            <div style={{ marginBottom: 16 }}>
              <label style={labelStyle}>Events</label>
              <div style={{ display: 'flex', gap: 12, flexWrap: 'wrap', marginTop: 6 }}>
                {WEBHOOK_EVENTS.map((ev) => (
                  <label key={ev} style={{ display: 'flex', alignItems: 'center', gap: 6, fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', cursor: 'pointer' }}>
                    <input
                      type="checkbox"
                      checked={form.events.includes(ev)}
                      onChange={(e) =>
                        setForm((f) => ({
                          ...f,
                          events: e.target.checked ? [...f.events, ev] : f.events.filter((x) => x !== ev),
                        }))
                      }
                    />
                    {ev}
                  </label>
                ))}
              </div>
            </div>
            <div style={{ display: 'flex', gap: 8 }}>
              <button
                onClick={() => { setShowForm(false); setForm({ name: '', url: '', events: [] }); }}
                style={{ padding: '7px 14px', borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)', background: 'transparent', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', cursor: 'pointer' }}
              >Cancel</button>
              <button
                onClick={handleCreate}
                disabled={saving || !form.url || !form.name}
                style={{ padding: '7px 14px', borderRadius: 'var(--radius-md)', border: 'none', background: 'var(--accent)', color: 'var(--text-on-accent)', fontSize: 'var(--text-sm)', cursor: 'pointer', opacity: (saving || !form.url || !form.name) ? 0.6 : 1 }}
              >{saving ? 'Saving…' : 'Create Webhook'}</button>
            </div>
          </div>
        )}

        {webhooks.length === 0 ? (
          <div style={{ padding: '32px 20px', borderRadius: 'var(--radius-lg)', border: '1px dashed var(--border-default)', textAlign: 'center', color: 'var(--text-tertiary)', fontSize: 'var(--text-sm)' }}>
            No webhooks configured. Add one to start receiving storage event callbacks.
          </div>
        ) : (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
            {webhooks.map((w) => (
              <div key={w.id} style={{
                padding: '14px 16px', borderRadius: 'var(--radius-md)',
                border: '1px solid var(--border-default)', background: 'var(--bg-secondary)',
                display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start',
              }}>
                <div>
                  <div style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)', marginBottom: 2 }}>{w.name || w.url}</div>
                  {w.name && <div style={{ fontSize: '0.72rem', color: 'var(--text-secondary)', marginBottom: 4, fontFamily: 'monospace' }}>{w.url}</div>}
                  <div style={{ fontSize: '0.7rem', color: 'var(--text-tertiary)' }}>
                    {w.events.length > 0 ? w.events.join(' · ') : 'no events subscribed'}
                  </div>
                  {w.last_fired_at && (
                    <div style={{ fontSize: '0.7rem', color: 'var(--text-tertiary)', marginTop: 4 }}>
                      Last fired: {new Date(w.last_fired_at).toLocaleString()} · {w.failure_count} failure{w.failure_count !== 1 ? 's' : ''}
                    </div>
                  )}
                </div>
                <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexShrink: 0 }}>
                  <button
                    onClick={() => handleToggle(w)}
                    style={{
                      padding: '4px 10px', borderRadius: 'var(--radius-sm)',
                      border: '1px solid var(--border-default)', background: 'transparent',
                      color: w.is_active ? 'var(--success)' : 'var(--text-tertiary)',
                      fontSize: '0.7rem', cursor: 'pointer',
                    }}
                  >{w.is_active ? 'active' : 'inactive'}</button>
                  <button
                    onClick={() => handleDelete(w.id)}
                    style={{ padding: '4px 10px', borderRadius: 'var(--radius-sm)', border: 'none', background: 'rgba(239,68,68,0.1)', color: 'var(--error)', fontSize: 'var(--text-sm)', cursor: 'pointer' }}
                  >Delete</button>
                </div>
              </div>
            ))}
          </div>
        )}
      </section>

      {/* Info: access tokens */}
      <section style={{ marginTop: 40 }}>
        <h3 style={{ margin: '0 0 8px', fontSize: '0.95rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>Access Tokens</h3>
        <div style={{ padding: '16px 20px', borderRadius: 'var(--radius-lg)', border: '1px solid var(--border-default)', background: 'var(--bg-secondary)', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
          Access tokens are scoped to individual files. To create or revoke a signed-URL token for a file, navigate to <strong style={{ color: 'var(--text-primary)' }}>Files</strong>, select the file, and manage its tokens from the file detail panel.
        </div>
      </section>
    </div>
  );
}
