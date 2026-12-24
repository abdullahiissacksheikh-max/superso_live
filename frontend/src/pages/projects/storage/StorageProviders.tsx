import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import {
  listProviderConfigs, upsertProviderConfig,
  type ProviderConfig, type UpsertProviderConfigRequest,
} from '../../../services/storage.service';

const PROVIDERS = ['cloudinary', 's3', 'local'] as const;
type ProviderName = typeof PROVIDERS[number];

// ── Config shapes ─────────────────────────────────────────────────────────────

interface CloudinaryConfig {
  cloud_name: string;
  upload_preset: string;
}

interface S3Config {
  bucket: string;
  region: string;
  access_key_id: string;
  secret_access_key: string;
  endpoint: string;
  use_path_style: boolean;
}

const defaultCloudinary: CloudinaryConfig = { cloud_name: '', upload_preset: '' };
const defaultS3: S3Config = { bucket: '', region: 'us-east-1', access_key_id: '', secret_access_key: '', endpoint: '', use_path_style: false };

// ── Toast ─────────────────────────────────────────────────────────────────────

interface Toast { kind: 'success' | 'error'; message: string }

// ── Styles ────────────────────────────────────────────────────────────────────

const s = {
  page: { padding: 32 } as React.CSSProperties,
  header: { marginBottom: 28 } as React.CSSProperties,
  h2: { margin: 0, fontSize: '1.2rem', fontWeight: 600, color: 'var(--text-primary)' } as React.CSSProperties,
  sub: { margin: '4px 0 0', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' } as React.CSSProperties,

  tabs: { display: 'flex', gap: 2, marginBottom: 28, borderBottom: '1px solid var(--border-default)' } as React.CSSProperties,
  tab: (active: boolean): React.CSSProperties => ({
    padding: '8px 20px', border: 'none', background: 'transparent', cursor: 'pointer',
    fontSize: 'var(--text-sm)', fontWeight: active ? 600 : 400,
    color: active ? 'var(--text-primary)' : 'var(--text-secondary)',
    borderBottom: active ? '2px solid var(--accent)' : '2px solid transparent',
    display: 'flex', alignItems: 'center', gap: 6, transition: 'color 0.15s',
  }),
  dot: { width: 6, height: 6, borderRadius: '50%', background: 'var(--success)', display: 'inline-block' } as React.CSSProperties,

  form: { maxWidth: 520 } as React.CSSProperties,
  card: {
    padding: '20px 24px', borderRadius: 'var(--radius-lg)',
    border: '1px solid var(--border-default)', background: 'var(--bg-secondary)',
    marginBottom: 20,
  } as React.CSSProperties,
  infoIcon: {
    display: 'inline-flex', alignItems: 'center', justifyContent: 'center',
    width: 18, height: 18, borderRadius: '50%',
    background: 'rgba(99,102,241,0.15)', color: 'var(--accent)',
    fontSize: '0.65rem', fontWeight: 700, flexShrink: 0, marginTop: 1,
  } as React.CSSProperties,
  fieldRow: { marginBottom: 18 } as React.CSSProperties,
  label: {
    display: 'flex', alignItems: 'flex-start', gap: 6,
    fontSize: '0.75rem', fontWeight: 600, color: 'var(--text-secondary)',
    marginBottom: 6, textTransform: 'uppercase' as const, letterSpacing: '0.04em',
  } as React.CSSProperties,
  labelText: { paddingTop: 1 } as React.CSSProperties,
  hint: { fontSize: '0.72rem', color: 'var(--text-tertiary, var(--text-secondary))', marginTop: 4, lineHeight: 1.5 } as React.CSSProperties,
  input: (hasError: boolean): React.CSSProperties => ({
    width: '100%', padding: '9px 12px', borderRadius: 'var(--radius-md)',
    border: `1px solid ${hasError ? 'var(--error)' : 'var(--border-default)'}`,
    background: 'var(--bg-primary)', color: 'var(--text-primary)',
    fontSize: 'var(--text-sm)', boxSizing: 'border-box',
    outline: 'none', transition: 'border-color 0.15s',
  }),
  actions: { display: 'flex', gap: 10, marginTop: 4 } as React.CSSProperties,
  btnPrimary: (disabled: boolean): React.CSSProperties => ({
    padding: '9px 22px', borderRadius: 'var(--radius-md)', border: 'none',
    background: 'var(--accent)', color: 'var(--text-on-accent)', fontSize: 'var(--text-sm)',
    fontWeight: 500, cursor: disabled ? 'not-allowed' : 'pointer',
    opacity: disabled ? 0.55 : 1, transition: 'opacity 0.15s',
  }),
  btnSecondary: (disabled: boolean): React.CSSProperties => ({
    padding: '9px 22px', borderRadius: 'var(--radius-md)',
    border: '1px solid var(--border-default)', background: 'transparent',
    color: 'var(--text-primary)', fontSize: 'var(--text-sm)',
    fontWeight: 500, cursor: disabled ? 'not-allowed' : 'pointer',
    opacity: disabled ? 0.55 : 1, transition: 'opacity 0.15s',
  }),
  toast: (kind: 'success' | 'error'): React.CSSProperties => ({
    display: 'flex', alignItems: 'center', gap: 10,
    padding: '11px 16px', borderRadius: 'var(--radius-md)', marginBottom: 20,
    background: kind === 'success' ? 'rgba(34,197,94,0.1)' : 'rgba(239,68,68,0.1)',
    color: kind === 'success' ? 'var(--success)' : 'var(--error)',
    fontSize: 'var(--text-sm)', border: `1px solid ${kind === 'success' ? 'rgba(34,197,94,0.25)' : 'rgba(239,68,68,0.25)'}`,
  }),
  infoBox: {
    display: 'flex', gap: 10, padding: '12px 14px',
    borderRadius: 'var(--radius-md)', background: 'rgba(99,102,241,0.06)',
    border: '1px solid rgba(99,102,241,0.2)', marginBottom: 20,
  } as React.CSSProperties,
  infoText: { fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', lineHeight: 1.55 } as React.CSSProperties,
  devBox: {
    padding: '20px 24px', borderRadius: 'var(--radius-lg)',
    border: '1px solid var(--border-default)', background: 'var(--bg-secondary)',
  } as React.CSSProperties,
};

// ── Component ─────────────────────────────────────────────────────────────────

export default function StorageProviders() {
  const { id: projectId } = useParams<{ id: string }>();

  const [configs, setConfigs] = useState<ProviderConfig[]>([]);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState('');
  const [testing, setTesting] = useState('');
  const [toast, setToast] = useState<Toast | null>(null);
  const [touched, setTouched] = useState<Record<string, boolean>>({});

  const [selectedProvider, setSelectedProvider] = useState<ProviderName>('cloudinary');
  const [cloudinaryForm, setCloudinaryForm] = useState<CloudinaryConfig>(defaultCloudinary);
  const [s3Form, setS3Form] = useState<S3Config>(defaultS3);

  // Enabled / Default are per-provider activation flags, editable independently
  // of the credential fields. They map directly to is_enabled / is_default on
  // storage_provider_configs.
  const [cloudinaryEnabled, setCloudinaryEnabled] = useState(true);
  const [cloudinaryDefault, setCloudinaryDefault] = useState(false);
  const [healthStatus, setHealthStatus] = useState<'unverified' | 'healthy' | 'unhealthy'>('unverified');
  const [lastSaveResult, setLastSaveResult] = useState<'success' | 'failed' | null>(null);

  const showToast = (t: Toast) => {
    setToast(t);
    setTimeout(() => setToast(null), 5000);
  };

  const load = () => {
    if (!projectId) return;
    setLoading(true);
    listProviderConfigs(projectId)
      .then((r) => {
        const list: ProviderConfig[] = r.data.data;
        setConfigs(list);
        const existing = list.find((c) => c.provider === 'cloudinary');
        if (existing?.config) setCloudinaryForm({ ...defaultCloudinary, ...(existing.config as unknown as CloudinaryConfig) });
        setCloudinaryEnabled(existing?.is_enabled ?? true);
        setCloudinaryDefault(existing?.is_default ?? false);
        const existingS3 = list.find((c) => c.provider === 's3');
        if (existingS3?.config) setS3Form({ ...defaultS3, ...(existingS3.config as unknown as S3Config) });
      })
      .catch(() => showToast({ kind: 'error', message: 'Failed to load provider configurations.' }))
      .finally(() => setLoading(false));
  };

  useEffect(load, [projectId]);

  // ── Validation ───────────────────────────────────────────────────────────────

  const cloudinaryErrors = {
    cloud_name: !cloudinaryForm.cloud_name.trim() ? 'Cloud Name is required' : '',
    upload_preset: !cloudinaryForm.upload_preset.trim() ? 'Upload Preset is required' : '',
  };
  const cloudinaryValid = !cloudinaryErrors.cloud_name && !cloudinaryErrors.upload_preset;

  // ── Save ─────────────────────────────────────────────────────────────────────

  const handleSave = async (provider: ProviderName) => {
    if (!projectId) return;
    if (provider === 'cloudinary') {
      setTouched({ cloud_name: true, upload_preset: true });
      if (!cloudinaryValid) return;
    }

    setSaving(provider);
    const config = provider === 'cloudinary' ? cloudinaryForm : provider === 's3' ? s3Form : {};
    const existing = configs.find((c) => c.provider === provider);
    const req: UpsertProviderConfigRequest = {
      provider,
      config,
      is_enabled: provider === 'cloudinary' ? cloudinaryEnabled : existing?.is_enabled ?? true,
      is_default: provider === 'cloudinary' ? cloudinaryDefault : existing?.is_default ?? false,
    };
    try {
      await upsertProviderConfig(projectId, req);
      if (provider === 'cloudinary') setLastSaveResult('success');
      showToast({ kind: 'success', message: `${provider} configuration saved successfully.` });
      load();
    } catch (err) {
      if (provider === 'cloudinary') setLastSaveResult('failed');
      const msg = err instanceof Error ? err.message : `Failed to save ${provider} configuration. Please try again.`;
      showToast({ kind: 'error', message: msg });
    } finally {
      setSaving('');
    }
  };

  // ── Test Connection (Cloudinary) ──────────────────────────────────────────────
  // Verifies the cloud name exists via Cloudinary's public ping endpoint.
  // The upload preset can only be validated during an actual upload.

  const handleTestCloudinary = async () => {
    setTouched({ cloud_name: true, upload_preset: true });
    if (!cloudinaryValid) return;
    setTesting('cloudinary');
    try {
      // Cloudinary's public ping — no auth required, validates cloud name exists.
      const res = await fetch(
        `https://api.cloudinary.com/v1_1/${cloudinaryForm.cloud_name.trim()}/ping`,
        { method: 'GET' }
      );
      if (res.ok) {
        setHealthStatus('healthy');
        showToast({ kind: 'success', message: `Cloud "${cloudinaryForm.cloud_name}" verified. Upload preset will be validated on first upload.` });
      } else if (res.status === 404) {
        setHealthStatus('unhealthy');
        showToast({ kind: 'error', message: `Cloud name "${cloudinaryForm.cloud_name}" not found. Check your Cloudinary Dashboard.` });
      } else {
        setHealthStatus('unhealthy');
        showToast({ kind: 'error', message: `Cloudinary returned status ${res.status}. Verify your Cloud Name.` });
      }
    } catch {
      setHealthStatus('unhealthy');
      showToast({ kind: 'error', message: 'Could not reach Cloudinary. Check your network connection.' });
    } finally {
      setTesting('');
    }
  };

  // ── Field helpers ─────────────────────────────────────────────────────────────

  const fieldError = (key: string, msg: string) =>
    touched[key] && msg ? (
      <div style={{ color: 'var(--error)', fontSize: '0.72rem', marginTop: 4 }}>{msg}</div>
    ) : null;

  const touch = (key: string) => setTouched((t) => ({ ...t, [key]: true }));

  // ── Render ────────────────────────────────────────────────────────────────────

  if (loading) {
    return (
      <div style={{ ...s.page, color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>
        Loading provider configurations…
      </div>
    );
  }

  return (
    <div style={s.page}>
      {/* Header */}
      <div style={s.header}>
        <h2 style={s.h2}>Providers</h2>
        <p style={s.sub}>Configure storage provider credentials for this project.</p>
      </div>

      {/* Toast */}
      {toast && (
        <div style={s.toast(toast.kind)}>
          <span>{toast.kind === 'success' ? '✓' : '✕'}</span>
          {toast.message}
        </div>
      )}

      {/* Provider tabs */}
      <div style={s.tabs}>
        {PROVIDERS.map((p) => {
          const configured = configs.some((c) => c.provider === p && c.is_enabled);
          return (
            <button key={p} onClick={() => setSelectedProvider(p)} style={s.tab(selectedProvider === p)}>
              {p}
              {configured && <span style={s.dot} />}
            </button>
          );
        })}
      </div>

      {/* ── Cloudinary ── */}
      {selectedProvider === 'cloudinary' && (
        <div style={s.form}>
          {/* Info box */}
          <div style={s.infoBox}>
            <span style={{ fontSize: '1rem', marginTop: 1 }}>☁</span>
            <div style={s.infoText}>
              Cloudinary uses <strong>unsigned uploads</strong> — your application uploads files directly
              from the client using a <strong>Cloud Name</strong> and an <strong>Upload Preset</strong>.
              No API key or secret is stored or transmitted through your app.
            </div>
          </div>

          {/* Provider status */}
          {(() => {
            const existing = configs.find((c) => c.provider === 'cloudinary');
            return (
              <div style={{ ...s.card, display: 'flex', gap: 24, flexWrap: 'wrap' }}>
                <StatusField label="Configured" value={existing ? 'Yes' : 'No'} good={!!existing} />
                <StatusField label="Enabled" value={cloudinaryEnabled ? 'Enabled' : 'Disabled'} good={cloudinaryEnabled} />
                <StatusField label="Default provider" value={cloudinaryDefault ? 'Yes' : 'No'} good={cloudinaryDefault} neutral={!cloudinaryDefault} />
                <StatusField
                  label="Connection test"
                  value={healthStatus === 'healthy' ? 'Healthy' : healthStatus === 'unhealthy' ? 'Unhealthy' : 'Not tested'}
                  good={healthStatus === 'healthy'}
                  neutral={healthStatus === 'unverified'}
                />
                <StatusField label="Cloud Name" value={cloudinaryForm.cloud_name || '—'} neutral={!cloudinaryForm.cloud_name} />
                <StatusField label="Upload Preset" value={cloudinaryForm.upload_preset || '—'} neutral={!cloudinaryForm.upload_preset} />
                {lastSaveResult && (
                  <StatusField
                    label="Last save"
                    value={lastSaveResult === 'success' ? 'Save Success' : 'Save Failed'}
                    good={lastSaveResult === 'success'}
                  />
                )}
                {existing?.updated_at && (
                  <StatusField label="Last saved at" value={new Date(existing.updated_at).toLocaleString()} neutral />
                )}
              </div>
            );
          })()}

          {/* Cloud Name */}
          <div style={s.fieldRow}>
            <label style={s.label}>
              <span style={s.infoIcon}>i</span>
              <span style={s.labelText}>Cloud Name</span>
            </label>
            <input
              type="text"
              placeholder="my-cloud-name"
              value={cloudinaryForm.cloud_name}
              onChange={(e) => setCloudinaryForm((f) => ({ ...f, cloud_name: e.target.value }))}
              onBlur={() => touch('cloud_name')}
              style={s.input(!!(touched.cloud_name && cloudinaryErrors.cloud_name))}
              autoComplete="off"
            />
            {fieldError('cloud_name', cloudinaryErrors.cloud_name)}
            <div style={s.hint}>
              The unique identifier for your Cloudinary account. Found at the top of your
              Cloudinary Dashboard (e.g. <code>my-company</code>).
            </div>
          </div>

          {/* Upload Preset */}
          <div style={s.fieldRow}>
            <label style={s.label}>
              <span style={s.infoIcon}>i</span>
              <span style={s.labelText}>Upload Preset</span>
            </label>
            <input
              type="text"
              placeholder="superso_unsigned"
              value={cloudinaryForm.upload_preset}
              onChange={(e) => setCloudinaryForm((f) => ({ ...f, upload_preset: e.target.value }))}
              onBlur={() => touch('upload_preset')}
              style={s.input(!!(touched.upload_preset && cloudinaryErrors.upload_preset))}
              autoComplete="off"
            />
            {fieldError('upload_preset', cloudinaryErrors.upload_preset)}
            <div style={s.hint}>
              An <strong>unsigned</strong> upload preset created in your Cloudinary Dashboard under
              Settings → Upload → Upload presets. Mode must be set to <em>Unsigned</em>.
            </div>
          </div>

          {/* Enabled / Default toggles */}
          <div style={s.fieldRow}>
            <label style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 'var(--text-sm)', color: 'var(--text-primary)', cursor: 'pointer', marginBottom: 10 }}>
              <input
                type="checkbox"
                checked={cloudinaryEnabled}
                onChange={(e) => setCloudinaryEnabled(e.target.checked)}
              />
              Enabled — allow uploads to use this provider
            </label>
            <label style={{ display: 'flex', alignItems: 'center', gap: 8, fontSize: 'var(--text-sm)', color: 'var(--text-primary)', cursor: 'pointer' }}>
              <input
                type="checkbox"
                checked={cloudinaryDefault}
                onChange={(e) => setCloudinaryDefault(e.target.checked)}
              />
              Set as default provider for this project
            </label>
          </div>

          {/* How to create preset */}
          <div style={{ ...s.card, marginBottom: 24 }}>
            <div style={{ fontSize: '0.75rem', fontWeight: 600, color: 'var(--text-secondary)', marginBottom: 10, textTransform: 'uppercase', letterSpacing: '0.04em' }}>
              How to create an Upload Preset
            </div>
            <ol style={{ margin: 0, paddingLeft: 18, fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', lineHeight: 1.7 }}>
              <li>Log in to <strong>cloudinary.com</strong> and open your Dashboard.</li>
              <li>Go to <strong>Settings → Upload</strong> and scroll to <em>Upload presets</em>.</li>
              <li>Click <strong>Add upload preset</strong>.</li>
              <li>Set <strong>Signing Mode</strong> to <em>Unsigned</em>.</li>
              <li>Configure allowed formats, transformations, or folder (optional).</li>
              <li>Save — copy the preset name and paste it above.</li>
            </ol>
          </div>

          {/* Actions */}
          <div style={s.actions}>
            <button
              onClick={() => handleSave('cloudinary')}
              disabled={saving === 'cloudinary' || testing === 'cloudinary'}
              style={s.btnPrimary(saving === 'cloudinary' || testing === 'cloudinary')}
            >
              {saving === 'cloudinary' ? 'Saving…' : 'Save Configuration'}
            </button>
            <button
              onClick={handleTestCloudinary}
              disabled={saving === 'cloudinary' || testing === 'cloudinary'}
              style={s.btnSecondary(saving === 'cloudinary' || testing === 'cloudinary')}
            >
              {testing === 'cloudinary' ? 'Testing…' : 'Test Connection'}
            </button>
          </div>
        </div>
      )}

      {/* ── S3 ── */}
      {selectedProvider === 's3' && (
        <div style={s.form}>
          <div style={s.infoBox}>
            <span style={{ fontSize: '1rem', marginTop: 1 }}>🪣</span>
            <div style={s.infoText}>
              S3-compatible storage — AWS S3, Backblaze B2, MinIO. S3 support is currently in preview.
            </div>
          </div>

          {(['bucket', 'region', 'endpoint', 'access_key_id', 'secret_access_key'] as const).map((key) => (
            <div key={key} style={s.fieldRow}>
              <label style={s.label}>
                <span style={s.labelText}>{key.replace(/_/g, ' ').replace(/\b\w/g, (c) => c.toUpperCase())}</span>
              </label>
              <input
                type={key === 'secret_access_key' ? 'password' : 'text'}
                placeholder={key === 'bucket' ? 'my-bucket' : key === 'region' ? 'us-east-1' : key === 'endpoint' ? 'https://s3.example.com (optional, for S3-compatible providers)' : key === 'access_key_id' ? 'AKIAIOSFODNN7EXAMPLE' : configs.some((c) => c.provider === 's3') ? 'Saved (leave blank to keep it; re-enter if endpoint or key ID changes)' : '••••••••••••••••'}
                value={s3Form[key]}
                onChange={(e) => setS3Form((f) => ({ ...f, [key]: e.target.value }))}
                style={s.input(false)}
                autoComplete="off"
              />
            </div>
          ))}

          <div style={s.fieldRow}>
            <label style={s.label}>
              <input
                type="checkbox"
                checked={s3Form.use_path_style}
                onChange={(e) => setS3Form((f) => ({ ...f, use_path_style: e.target.checked }))}
              />
              <span style={s.labelText}> Use path-style addressing (required by MinIO, Garage and most S3-compatible providers)</span>
            </label>
          </div>

          <div style={s.actions}>
            <button
              onClick={() => handleSave('s3')}
              disabled={saving === 's3'}
              style={s.btnPrimary(saving === 's3')}
            >
              {saving === 's3' ? 'Saving…' : 'Save Configuration'}
            </button>
          </div>
        </div>
      )}

      {/* ── Local ── */}
      {selectedProvider === 'local' && (
        <div style={{ maxWidth: 520 }}>
          <div style={s.devBox}>
            <div style={{ fontSize: '0.75rem', fontWeight: 600, color: 'var(--text-secondary)', marginBottom: 8, textTransform: 'uppercase', letterSpacing: '0.04em' }}>
              Development only
            </div>
            <p style={{ margin: 0, fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', lineHeight: 1.6 }}>
              Local filesystem storage requires no configuration. Files are stored on the server running
              the Superso backend. <strong>Not suitable for production</strong> — data will be lost on
              redeploy. Use Cloudinary or S3 for production workloads.
            </p>
          </div>
        </div>
      )}
    </div>
  );
}

// ── Status field ────────────────────────────────────────────────────────────
// Small label/value pair used in the Provider Status panel.

function StatusField({
  label, value, good, neutral,
}: { label: string; value: string; good?: boolean; neutral?: boolean }) {
  const color = neutral ? 'var(--text-secondary)' : good ? 'var(--success)' : 'var(--error)';
  return (
    <div>
      <div style={{ fontSize: '0.65rem', fontWeight: 600, color: 'var(--text-tertiary)', textTransform: 'uppercase', letterSpacing: '0.04em', marginBottom: 3 }}>
        {label}
      </div>
      <div style={{ fontSize: 'var(--text-sm)', fontWeight: 500, color }}>{value}</div>
    </div>
  );
}
