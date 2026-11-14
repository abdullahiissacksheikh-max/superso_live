import { useState, useEffect, useCallback } from 'react';
import { useParams } from 'react-router-dom';
import { databaseService } from '../../../services/database.service';
import type { DatabaseSettings, IDType } from '../../../types/database.types';

const ID_TYPE_OPTIONS: { value: IDType; label: string; description: string }[] = [
  { value: 'uuid', label: 'UUID', description: 'RFC 4122 universally unique identifier (default)' },
  { value: 'nanoid', label: 'NanoID', description: '20-character URL-safe random ID' },
  { value: 'slug', label: 'Slug', description: 'Human-readable hyphenated string' },
  { value: 'sequential', label: 'Sequential', description: 'Auto-incrementing integer' },
  { value: 'custom', label: 'Custom', description: 'Caller must always provide the ID' },
];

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

function Section({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <div style={{
      border: '1px solid var(--border-default)',
      borderRadius: 'var(--radius-lg)',
      backgroundColor: 'var(--bg-secondary)',
      marginBottom: 20,
      overflow: 'hidden',
    }}>
      <div style={{
        padding: '14px 18px',
        borderBottom: '1px solid var(--border-default)',
        fontSize: 'var(--text-sm)',
        fontWeight: 'var(--font-semibold)',
        color: 'var(--text-primary)',
      }}>
        {title}
      </div>
      <div style={{ padding: '18px 20px' }}>{children}</div>
    </div>
  );
}

function FieldRow({ label, description, children }: { label: string; description?: string; children: React.ReactNode }) {
  return (
    <div style={{
      display: 'flex',
      alignItems: 'center',
      justifyContent: 'space-between',
      gap: 20,
      paddingBottom: 16,
      marginBottom: 16,
      borderBottom: '1px solid var(--border-default)',
    }}>
      <div style={{ flex: 1 }}>
        <div style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)', marginBottom: 2 }}>
          {label}
        </div>
        {description && (
          <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>{description}</div>
        )}
      </div>
      <div style={{ width: 240, flexShrink: 0 }}>{children}</div>
    </div>
  );
}

function Toggle({
  checked,
  onChange,
}: {
  checked: boolean;
  onChange: (v: boolean) => void;
}) {
  return (
    <button
      onClick={() => onChange(!checked)}
      style={{
        width: 44,
        height: 24,
        borderRadius: 12,
        border: 'none',
        backgroundColor: checked ? 'var(--accent-primary)' : 'var(--bg-overlay)',
        cursor: 'pointer',
        position: 'relative',
        transition: 'background-color 0.2s',
      }}
    >
      <span style={{
        position: 'absolute',
        top: 2,
        left: checked ? 22 : 2,
        width: 20,
        height: 20,
        borderRadius: '50%',
        backgroundColor: '#fff',
        transition: 'left 0.2s',
        boxShadow: '0 1px 3px rgba(0,0,0,0.3)',
      }} />
    </button>
  );
}

export default function DatabaseSettings() {
  const { id: projectId } = useParams<{ id: string }>();

  const [settings, setSettings] = useState<DatabaseSettings | null>(null);
  const [draft, setDraft] = useState<DatabaseSettings | null>(null);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [err, setErr] = useState<string | null>(null);
  const [saved, setSaved] = useState(false);

  // Tracks the last non-zero KB value so switching Unlimited → Custom restores it.
  const [customSizeKb, setCustomSizeKb] = useState(1024);

  const fetchSettings = useCallback(() => {
    if (!projectId) return;
    setLoading(true);
    databaseService.getSettings(projectId)
      .then((s) => { setSettings(s); setDraft(s); })
      .catch((e) => setErr(e instanceof Error ? e.message : 'Failed to load settings'))
      .finally(() => setLoading(false));
  }, [projectId]);

  useEffect(() => { fetchSettings(); }, [fetchSettings]);

  // Initialise customSizeKb from the persisted setting on first load.
  useEffect(() => {
    if (settings && settings.max_document_size_kb > 0) {
      setCustomSizeKb(settings.max_document_size_kb);
    }
  }, [settings]);

  const set = <K extends keyof DatabaseSettings>(key: K, value: DatabaseSettings[K]) =>
    setDraft((d) => d ? { ...d, [key]: value } : d);

  const save = async () => {
    if (!projectId || !draft) return;
    setSaving(true);
    setErr(null);
    setSaved(false);
    try {
      const updated = await databaseService.updateSettings(projectId, {
        default_id_type: draft.default_id_type,
        max_document_size_kb: draft.max_document_size_kb,
        max_collection_size: draft.max_collection_size,
        audit_enabled: draft.audit_enabled,
        history_enabled: draft.history_enabled,
        history_max_versions: draft.history_max_versions,
        realtime_enabled: draft.realtime_enabled,
        offline_enabled: draft.offline_enabled,
      });
      setSettings(updated);
      setDraft(updated);
      setSaved(true);
      setTimeout(() => setSaved(false), 3000);
    } catch (e) {
      setErr(e instanceof Error ? e.message : 'Failed to save settings');
    } finally {
      setSaving(false);
    }
  };

  if (loading) return <div style={{ padding: 32, color: 'var(--text-tertiary)', fontSize: 'var(--text-sm)' }}>Loading settings…</div>;
  if (!draft || !settings) return null;

  const isDirty = JSON.stringify(draft) !== JSON.stringify(settings);

  return (
    <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)', maxWidth: 800 }}>
      <div style={{ display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between', marginBottom: 24 }}>
        <div>
          <h1 style={{ margin: 0, fontSize: 'var(--text-lg)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
            Database Settings
          </h1>
          <p style={{ margin: '6px 0 0', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
            Configure your document database for this project.
          </p>
        </div>
        <button
          onClick={save}
          disabled={!isDirty || saving}
          style={{
            padding: '7px 18px',
            borderRadius: 'var(--radius-md)',
            border: 'none',
            backgroundColor: isDirty ? 'var(--accent-primary)' : 'var(--bg-overlay)',
            color: isDirty ? 'var(--text-on-accent)' : 'var(--text-tertiary)',
            fontSize: 'var(--text-sm)',
            fontWeight: 'var(--font-medium)',
            cursor: isDirty ? 'pointer' : 'default',
            transition: 'all 0.2s',
          }}
        >
          {saving ? 'Saving…' : saved ? '✓ Saved' : 'Save Changes'}
        </button>
      </div>

      {err && <p style={{ color: 'var(--error)', fontSize: 'var(--text-sm)', marginBottom: 16 }}>{err}</p>}

      <Section title="Document IDs">
        <FieldRow
          label="Default ID Type"
          description="How new document IDs are auto-generated when no ID is provided."
        >
          <select style={inputStyle} value={draft.default_id_type} onChange={(e) => set('default_id_type', e.target.value as IDType)}>
            {ID_TYPE_OPTIONS.map((o) => (
              <option key={o.value} value={o.value}>{o.label} — {o.description}</option>
            ))}
          </select>
        </FieldRow>
      </Section>

      <Section title="Document Limits">
        {/* ── Max Document Size: Unlimited / Custom ─────────────────────── */}
        <div style={{
          display: 'flex',
          alignItems: 'flex-start',
          justifyContent: 'space-between',
          gap: 20,
          paddingBottom: 16,
          marginBottom: 16,
          borderBottom: '1px solid var(--border-default)',
        }}>
          <div style={{ flex: 1, paddingTop: 2 }}>
            <div style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)', marginBottom: 2 }}>
              Max Document Size
            </div>
            <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
              Maximum allowed size per document. Applies to SDK and REST API writes.
            </div>
          </div>

          <div style={{ width: 300, flexShrink: 0 }}>
            {/* Unlimited option */}
            <label style={{
              display: 'flex', alignItems: 'center', gap: 10,
              cursor: 'pointer', marginBottom: 10,
              padding: '9px 12px',
              borderRadius: 'var(--radius-md)',
              border: `1px solid ${draft.max_document_size_kb === 0 ? 'var(--accent-primary)' : 'var(--border-default)'}`,
              backgroundColor: draft.max_document_size_kb === 0
                ? 'color-mix(in srgb, var(--accent-primary) 7%, var(--bg-primary))'
                : 'var(--bg-primary)',
              transition: 'border-color 0.15s, background-color 0.15s',
            }}>
              <input
                type="radio"
                name="docSizeMode"
                checked={draft.max_document_size_kb === 0}
                onChange={() => set('max_document_size_kb', 0)}
                style={{ accentColor: 'var(--accent-primary)', width: 15, height: 15, flexShrink: 0 }}
              />
              <div>
                <div style={{ fontSize: 'var(--text-sm)', fontWeight: 600, color: 'var(--text-primary)', lineHeight: 1.2 }}>
                  Unlimited
                </div>
                <div style={{ fontSize: '0.68rem', color: 'var(--text-tertiary)', marginTop: 1 }}>
                  No size restriction on documents
                </div>
              </div>
            </label>

            {/* Custom option */}
            <div style={{
              display: 'flex', alignItems: 'center', gap: 10,
              padding: '9px 12px',
              borderRadius: 'var(--radius-md)',
              border: `1px solid ${draft.max_document_size_kb > 0 ? 'var(--accent-primary)' : 'var(--border-default)'}`,
              backgroundColor: draft.max_document_size_kb > 0
                ? 'color-mix(in srgb, var(--accent-primary) 7%, var(--bg-primary))'
                : 'var(--bg-primary)',
              cursor: 'pointer',
              transition: 'border-color 0.15s, background-color 0.15s',
            }}
              onClick={() => {
                if (draft.max_document_size_kb === 0) set('max_document_size_kb', customSizeKb);
              }}
            >
              <input
                type="radio"
                name="docSizeMode"
                checked={draft.max_document_size_kb > 0}
                onChange={() => set('max_document_size_kb', customSizeKb)}
                onClick={(e) => e.stopPropagation()}
                style={{ accentColor: 'var(--accent-primary)', width: 15, height: 15, flexShrink: 0 }}
              />
              <div style={{ flex: 1 }}>
                <div style={{ fontSize: 'var(--text-sm)', fontWeight: 600, color: 'var(--text-primary)', lineHeight: 1.2 }}>
                  Custom
                </div>
                <div style={{ fontSize: '0.68rem', color: 'var(--text-tertiary)', marginTop: 1 }}>
                  Specify an exact limit in KB
                </div>
              </div>
              <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}
                onClick={(e) => e.stopPropagation()}
              >
                <input
                  type="number"
                  disabled={draft.max_document_size_kb === 0}
                  style={{
                    width: 72,
                    padding: '4px 8px',
                    borderRadius: 'var(--radius-sm)',
                    border: '1px solid var(--border-default)',
                    backgroundColor: 'var(--bg-secondary)',
                    color: 'var(--text-primary)',
                    fontSize: 'var(--text-sm)',
                    outline: 'none',
                    textAlign: 'right',
                    opacity: draft.max_document_size_kb === 0 ? 0.35 : 1,
                    cursor: draft.max_document_size_kb === 0 ? 'not-allowed' : 'text',
                  }}
                  min={1}
                  max={10240}
                  value={draft.max_document_size_kb === 0 ? '' : draft.max_document_size_kb}
                  placeholder="1024"
                  onChange={(e) => {
                    const val = parseInt(e.target.value);
                    if (!isNaN(val) && val > 0) {
                      setCustomSizeKb(val);
                      set('max_document_size_kb', val);
                    }
                  }}
                />
                <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', whiteSpace: 'nowrap' }}>KB</span>
              </div>
            </div>
          </div>
        </div>
        <FieldRow
          label="Max Collection Size"
          description="Maximum number of documents per collection (0 = unlimited)."
        >
          <input
            type="number"
            style={inputStyle}
            min={0}
            value={draft.max_collection_size}
            onChange={(e) => set('max_collection_size', parseInt(e.target.value) || 0)}
          />
        </FieldRow>
      </Section>

      <Section title="History & Audit">
        <FieldRow label="Audit Logging" description="Record all read/write operations to the audit log.">
          <Toggle checked={draft.audit_enabled} onChange={(v) => set('audit_enabled', v)} />
        </FieldRow>
        <FieldRow label="Document History" description="Snapshot document state before every mutation.">
          <Toggle checked={draft.history_enabled} onChange={(v) => set('history_enabled', v)} />
        </FieldRow>
        {draft.history_enabled && (
          <FieldRow label="Max History Versions" description="Maximum versions to retain per document.">
            <input
              type="number"
              style={inputStyle}
              min={1}
              max={1000}
              value={draft.history_max_versions}
              onChange={(e) => set('history_max_versions', parseInt(e.target.value) || 50)}
            />
          </FieldRow>
        )}
      </Section>

      <Section title="Real-time & Offline">
        <FieldRow label="Realtime Engine" description="Enable WebSocket-based document listeners.">
          <Toggle checked={draft.realtime_enabled} onChange={(v) => set('realtime_enabled', v)} />
        </FieldRow>
        <FieldRow label="Offline Queue" description="Queue writes when the client is offline and sync on reconnect.">
          <Toggle checked={draft.offline_enabled} onChange={(v) => set('offline_enabled', v)} />
        </FieldRow>
      </Section>

      <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
        Last updated: {new Date(settings.updated_at).toLocaleString()}
      </div>
    </div>
  );
}
