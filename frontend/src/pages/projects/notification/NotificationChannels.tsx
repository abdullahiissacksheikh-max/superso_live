import { useEffect, useRef, useState } from 'react';
import { useParams } from 'react-router-dom';
import {
  getSettings,
  updateSettings,
  getAvailableProviders,
  getPushConfig,
  configurePush,
  deletePushConfig,
  type NotificationSettings,
  type AvailableProviders,
  type ProviderEntry,
  type PushProviderConfig,
} from '../../../services/notification.service';

// ── Types ─────────────────────────────────────────────────────────────────────

type ToggleField = 'inapp_enabled' | 'push_enabled' | 'email_enabled' | 'sms_enabled';

interface FCMAccount {
  project_id: string;
  client_email: string;
  private_key: string;
  token_uri: string;
  [key: string]: unknown;
}

// ── FCM Configure Modal ───────────────────────────────────────────────────────

function FCMModal({
  onClose,
  onSaved,
  projectId,
}: {
  onClose: () => void;
  onSaved: (cfg: PushProviderConfig) => void;
  projectId: string;
}) {
  const [tab, setTab] = useState<'file' | 'paste'>('file');
  const [jsonText, setJsonText] = useState('');
  const [fileName, setFileName] = useState('');
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');
  const fileRef = useRef<HTMLInputElement>(null);

  const handleFile = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0];
    if (!file) return;
    setFileName(file.name);
    const reader = new FileReader();
    reader.onload = (ev) => {
      setJsonText((ev.target?.result as string) ?? '');
      setError('');
    };
    reader.onerror = () => setError('Failed to read file');
    reader.readAsText(file);
  };

  const validate = (text: string): FCMAccount | null => {
    try {
      const parsed = JSON.parse(text) as Record<string, unknown>;
      const required: (keyof FCMAccount)[] = ['project_id', 'client_email', 'private_key', 'token_uri'];
      for (const field of required) {
        if (!parsed[field] || typeof parsed[field] !== 'string' || !(parsed[field] as string).trim()) {
          setError(`Missing required field: ${field}`);
          return null;
        }
      }
      return parsed as unknown as FCMAccount;
    } catch {
      setError('Invalid JSON — paste or upload a valid Firebase service account JSON file');
      return null;
    }
  };

  const handleSave = async () => {
    setError('');
    const account = validate(jsonText);
    if (!account) return;

    setSaving(true);
    try {
      const res = await configurePush(projectId, {
        provider: 'fcm',
        service_account_json: jsonText,
      });
      onSaved(res.data.data);
    } catch (err: unknown) {
      const msg =
        (err as { response?: { data?: { message?: string } } })?.response?.data?.message ??
        'Failed to save push configuration';
      setError(msg);
    } finally {
      setSaving(false);
    }
  };

  const tabStyle = (active: boolean): React.CSSProperties => ({
    padding: '8px 16px',
    background: active ? 'var(--bg-primary)' : 'transparent',
    border: 'none',
    borderBottom: active ? '2px solid var(--accent)' : '2px solid transparent',
    color: active ? 'var(--accent)' : 'var(--text-secondary)',
    fontWeight: active ? 'var(--font-semibold)' : 'var(--font-normal)',
    fontSize: 'var(--text-sm)',
    cursor: 'pointer',
    transition: 'all 0.15s',
  });

  return (
    // Backdrop
    <div
      onClick={onClose}
      style={{
        position: 'fixed', inset: 0,
        background: 'rgba(0,0,0,0.45)',
        display: 'flex', alignItems: 'center', justifyContent: 'center',
        zIndex: 1000,
      }}
    >
      {/* Modal */}
      <div
        onClick={(e) => e.stopPropagation()}
        style={{
          background: 'var(--bg-primary)',
          borderRadius: 'var(--radius-xl)',
          border: '1px solid var(--border-default)',
          width: '100%',
          maxWidth: 520,
          boxShadow: '0 16px 48px rgba(0,0,0,0.24)',
          overflow: 'hidden',
        }}
      >
        {/* Header */}
        <div style={{
          padding: '20px 24px 16px',
          borderBottom: '1px solid var(--border-subtle)',
          display: 'flex', alignItems: 'center', justifyContent: 'space-between',
        }}>
          <div>
            <h3 style={{ margin: 0, fontSize: '1rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
              Configure Firebase Cloud Messaging
            </h3>
            <p style={{ margin: '4px 0 0', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
              Upload or paste your Firebase service account JSON to enable push notifications.
            </p>
          </div>
          <button
            onClick={onClose}
            style={{
              background: 'none', border: 'none', cursor: 'pointer',
              fontSize: 18, color: 'var(--text-tertiary)', padding: 4, lineHeight: 1,
            }}
          >
            ✕
          </button>
        </div>

        {/* Security note */}
        <div style={{
          margin: '16px 24px 0',
          padding: '10px 14px',
          borderRadius: 'var(--radius-md)',
          background: 'var(--accent-subtle)',
          border: '1px solid var(--accent-border, var(--accent-subtle))',
          fontSize: 'var(--text-xs)',
          color: 'var(--text-secondary)',
        }}>
          🔒 The private key is encrypted at rest and <strong>never returned by the API</strong>. It is only used at send-time to generate a short-lived OAuth2 token.
        </div>

        {/* Tabs */}
        <div style={{
          display: 'flex',
          borderBottom: '1px solid var(--border-subtle)',
          margin: '16px 0 0',
          padding: '0 24px',
        }}>
          <button style={tabStyle(tab === 'file')} onClick={() => setTab('file')}>Upload JSON file</button>
          <button style={tabStyle(tab === 'paste')} onClick={() => setTab('paste')}>Paste JSON</button>
        </div>

        {/* Tab content */}
        <div style={{ padding: '20px 24px' }}>
          {tab === 'file' ? (
            <div
              onClick={() => fileRef.current?.click()}
              style={{
                border: '2px dashed var(--border-default)',
                borderRadius: 'var(--radius-lg)',
                padding: '32px 20px',
                textAlign: 'center',
                cursor: 'pointer',
                background: 'var(--bg-secondary)',
                transition: 'border-color 0.15s',
              }}
            >
              <div style={{ fontSize: 28, marginBottom: 8 }}>📄</div>
              {fileName ? (
                <div style={{ fontSize: 'var(--text-sm)', color: 'var(--success)', fontWeight: 'var(--font-medium)' }}>
                  {fileName}
                </div>
              ) : (
                <>
                  <div style={{ fontSize: 'var(--text-sm)', color: 'var(--text-primary)', fontWeight: 'var(--font-medium)' }}>
                    Click to select a JSON file
                  </div>
                  <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', marginTop: 4 }}>
                    Firebase service account JSON (from Google Cloud Console)
                  </div>
                </>
              )}
              <input
                ref={fileRef}
                type="file"
                accept=".json,application/json"
                onChange={handleFile}
                style={{ display: 'none' }}
              />
            </div>
          ) : (
            <textarea
              value={jsonText}
              onChange={(e) => { setJsonText(e.target.value); setError(''); }}
              placeholder={`{\n  "type": "service_account",\n  "project_id": "...",\n  "client_email": "...",\n  "private_key": "-----BEGIN RSA PRIVATE KEY-----\\n...",\n  "token_uri": "https://oauth2.googleapis.com/token"\n}`}
              rows={10}
              style={{
                width: '100%',
                resize: 'vertical',
                fontFamily: 'var(--font-mono, monospace)',
                fontSize: '0.72rem',
                padding: '10px 12px',
                borderRadius: 'var(--radius-md)',
                border: '1px solid var(--border-default)',
                background: 'var(--bg-secondary)',
                color: 'var(--text-primary)',
                outline: 'none',
                boxSizing: 'border-box',
                lineHeight: 1.5,
              }}
            />
          )}

          {error && (
            <div style={{
              marginTop: 12,
              padding: '8px 12px',
              borderRadius: 'var(--radius-md)',
              background: 'var(--error-subtle, rgba(239,68,68,0.1))',
              color: 'var(--error)',
              fontSize: 'var(--text-sm)',
            }}>
              {error}
            </div>
          )}

          {/* Required fields hint */}
          <div style={{ marginTop: 12, fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
            Required fields: <code>project_id</code>, <code>client_email</code>, <code>private_key</code>, <code>token_uri</code>
          </div>
        </div>

        {/* Footer */}
        <div style={{
          padding: '16px 24px',
          borderTop: '1px solid var(--border-subtle)',
          display: 'flex', justifyContent: 'flex-end', gap: 10,
        }}>
          <button
            onClick={onClose}
            style={{
              padding: '8px 18px',
              borderRadius: 'var(--radius-md)',
              border: '1px solid var(--border-default)',
              background: 'transparent',
              color: 'var(--text-primary)',
              fontSize: 'var(--text-sm)',
              cursor: 'pointer',
            }}
          >
            Cancel
          </button>
          <button
            onClick={handleSave}
            disabled={saving || !jsonText.trim()}
            style={{
              padding: '8px 20px',
              borderRadius: 'var(--radius-md)',
              border: 'none',
              background: 'var(--accent)', color: 'var(--text-on-accent)',
              fontSize: 'var(--text-sm)',
              fontWeight: 'var(--font-semibold)',
              cursor: saving || !jsonText.trim() ? 'not-allowed' : 'pointer',
              opacity: saving || !jsonText.trim() ? 0.6 : 1,
            }}
          >
            {saving ? 'Saving…' : 'Save configuration'}
          </button>
        </div>
      </div>
    </div>
  );
}

// ── Provider selector (Email / SMS) ──────────────────────────────────────────

function ProviderSelector({
  channel,
  options,
  value,
  onChange,
  disabled,
}: {
  channel: string;
  options: ProviderEntry[];
  value: string;
  onChange: (v: string) => void;
  disabled: boolean;
}) {
  if (options.length === 0) return null;

  return (
    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
      <label style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)', whiteSpace: 'nowrap' }}>
        Active provider
      </label>
      <select
        value={value}
        onChange={(e) => onChange(e.target.value)}
        disabled={disabled}
        style={{
          fontSize: 'var(--text-sm)',
          padding: '4px 8px',
          borderRadius: 'var(--radius-sm)',
          border: '1px solid var(--border-default)',
          background: 'var(--bg-primary)',
          color: 'var(--text-primary)',
          cursor: disabled ? 'not-allowed' : 'pointer',
          minWidth: 160,
        }}
        aria-label={`${channel} provider`}
      >
        {options.map((p) => (
          <option key={p.provider} value={p.provider} disabled={!p.enabled}>
            {p.name ?? p.provider}{!p.enabled ? ' (not connected)' : ''}
          </option>
        ))}
      </select>
    </div>
  );
}

// ── Main component ────────────────────────────────────────────────────────────

export default function NotificationChannels() {
  const { id: projectId } = useParams<{ id: string }>();

  const [settings, setSettings]         = useState<NotificationSettings | null>(null);
  const [providers, setProviders]       = useState<AvailableProviders | null>(null);
  const [pushConfig, setPushConfig]     = useState<PushProviderConfig | null>(null);
  const [loading, setLoading]           = useState(true);
  const [saving, setSaving]             = useState<string | null>(null);
  const [error, setError]               = useState('');
  const [showFCMModal, setShowFCMModal] = useState(false);
  const [removingPush, setRemovingPush] = useState(false);

  useEffect(() => {
    if (!projectId) return;
    setLoading(true);
    Promise.all([
      getSettings(projectId),
      getAvailableProviders(projectId),
      getPushConfig(projectId).catch(() => null), // 404 = not configured yet
    ])
      .then(([sRes, pRes, cfgRes]) => {
        setSettings(sRes.data.data);
        setProviders(pRes.data.data);
        setPushConfig(cfgRes ? cfgRes.data.data : null);
      })
      .catch(() => setError('Failed to load channel configuration'))
      .finally(() => setLoading(false));
  }, [projectId]);

  // Toggle channel enable/disable
  const toggle = async (field: ToggleField, value: boolean) => {
    if (!projectId || !settings) return;
    setSaving(field);
    try {
      const r = await updateSettings(projectId, { [field]: value });
      setSettings(r.data.data);
    } catch {
      setError('Failed to update channel');
    } finally {
      setSaving(null);
    }
  };

  // Update active provider for email/sms
  const setActiveProvider = async (field: 'email_provider' | 'sms_provider', value: string) => {
    if (!projectId || !settings) return;
    setSaving(field);
    try {
      const r = await updateSettings(projectId, { [field]: value });
      setSettings(r.data.data);
    } catch {
      setError('Failed to update provider selection');
    } finally {
      setSaving(null);
    }
  };

  // Remove FCM config
  const handleRemovePush = async () => {
    if (!projectId || !window.confirm('Remove the Firebase Cloud Messaging configuration? Push notifications will stop working.')) return;
    setRemovingPush(true);
    try {
      await deletePushConfig(projectId);
      setPushConfig(null);
    } catch {
      setError('Failed to remove push configuration');
    } finally {
      setRemovingPush(false);
    }
  };

  if (loading) return <div style={{ padding: 32, color: 'var(--text-secondary)' }}>Loading…</div>;
  if (error && !settings) return <div style={{ padding: 32, color: 'var(--error)' }}>{error}</div>;
  if (!settings) return null;

  const pushProviders = providers?.push ?? [];
  const emailProviders = providers?.email ?? [];
  const smsProviders = providers?.sms ?? [];

  return (
    <div style={{ padding: 32 }}>
      {/* Page header */}
      <div style={{ marginBottom: 28 }}>
        <h2 style={{ margin: 0, fontSize: '1.2rem', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
          Channels
        </h2>
        <p style={{ margin: '4px 0 0', color: 'var(--text-secondary)', fontSize: 'var(--text-sm)' }}>
          Enable or disable notification delivery channels and configure their providers.
        </p>
      </div>

      {error && (
        <div style={{
          marginBottom: 16, padding: '10px 14px',
          borderRadius: 'var(--radius-md)',
          background: 'var(--error-subtle, rgba(239,68,68,0.1))',
          color: 'var(--error)', fontSize: 'var(--text-sm)',
        }}>
          {error}
        </div>
      )}

      <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>

        {/* ── In-App ── */}
        <ChannelCard
          label="In-App"
          description="Persistent notification inbox delivered to users inside your application."
          enabled={settings.inapp_enabled}
          onToggle={(v) => toggle('inapp_enabled', v)}
          saving={saving === 'inapp_enabled'}
        >
          <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
            No external provider required — delivered via WebSocket / polling.
          </span>
        </ChannelCard>

        {/* ── Email ── */}
        <ChannelCard
          label="Email"
          description="Email delivery via Resend. Credentials are managed in Authentication → Integrations."
          enabled={settings.email_enabled}
          onToggle={(v) => toggle('email_enabled', v)}
          saving={saving === 'email_enabled'}
        >
          {emailProviders.length > 0 ? (
            <ProviderSelector
              channel="email"
              options={emailProviders}
              value={settings.email_provider ?? emailProviders[0]?.provider ?? ''}
              onChange={(v) => setActiveProvider('email_provider', v)}
              disabled={saving === 'email_provider'}
            />
          ) : (
            <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
              No email integration found — connect Resend in Authentication → Integrations.
            </span>
          )}
        </ChannelCard>

        {/* ── SMS ── */}
        <ChannelCard
          label="SMS"
          description="SMS delivery via Africa's Talking or Hormuud. Credentials are managed in Authentication → Integrations."
          enabled={settings.sms_enabled}
          onToggle={(v) => toggle('sms_enabled', v)}
          saving={saving === 'sms_enabled'}
        >
          {smsProviders.length > 0 ? (
            <ProviderSelector
              channel="sms"
              options={smsProviders}
              value={settings.sms_provider ?? smsProviders[0]?.provider ?? ''}
              onChange={(v) => setActiveProvider('sms_provider', v)}
              disabled={saving === 'sms_provider'}
            />
          ) : (
            <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
              No SMS integration found — connect Africa's Talking or Hormuud in Authentication → Integrations.
            </span>
          )}
        </ChannelCard>

        {/* ── Push ── */}
        <ChannelCard
          label="Push"
          description="Push notifications via Firebase Cloud Messaging (FCM). Configured here — independent of Authentication."
          enabled={settings.push_enabled}
          onToggle={(v) => toggle('push_enabled', v)}
          saving={saving === 'push_enabled'}
        >
          <PushProviderSection
            pushConfig={pushConfig}
            pushProviders={pushProviders}
            onConfigure={() => setShowFCMModal(true)}
            onRemove={handleRemovePush}
            removing={removingPush}
          />
        </ChannelCard>

      </div>

      {/* FCM Modal */}
      {showFCMModal && projectId && (
        <FCMModal
          projectId={projectId}
          onClose={() => setShowFCMModal(false)}
          onSaved={(cfg) => {
            setPushConfig(cfg);
            setShowFCMModal(false);
          }}
        />
      )}
    </div>
  );
}

// ── Channel card wrapper ──────────────────────────────────────────────────────

function ChannelCard({
  label,
  description,
  enabled,
  onToggle,
  saving,
  children,
}: {
  label: string;
  description: string;
  enabled: boolean;
  onToggle: (v: boolean) => void;
  saving: boolean;
  children?: React.ReactNode;
}) {
  return (
    <div style={{
      padding: '20px 24px',
      borderRadius: 'var(--radius-lg)',
      border: `1px solid ${enabled ? 'var(--accent-subtle)' : 'var(--border-default)'}`,
      background: 'var(--bg-secondary)',
    }}>
      <div style={{ display: 'flex', alignItems: 'flex-start', gap: 20 }}>
        <div style={{ flex: 1 }}>
          <div style={{ fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', marginBottom: 4 }}>
            {label}
          </div>
          <div style={{ fontSize: 'var(--text-sm)', color: 'var(--text-secondary)', marginBottom: children ? 12 : 0 }}>
            {description}
          </div>
          {children}
        </div>
        <button
          onClick={() => onToggle(!enabled)}
          disabled={saving}
          style={{
            flexShrink: 0,
            padding: '8px 20px',
            borderRadius: 'var(--radius-md)',
            border: `1px solid ${enabled ? 'var(--error)' : 'var(--accent)'}`,
            background: 'transparent',
            color: enabled ? 'var(--error)' : 'var(--accent)',
            fontSize: 'var(--text-sm)',
            fontWeight: 'var(--font-medium)',
            cursor: 'pointer',
            opacity: saving ? 0.6 : 1,
            minWidth: 90,
          }}
        >
          {saving ? '…' : enabled ? 'Disable' : 'Enable'}
        </button>
      </div>
    </div>
  );
}

// ── Push provider section ─────────────────────────────────────────────────────

function PushProviderSection({
  pushConfig,
  onConfigure,
  onRemove,
  removing,
}: {
  pushConfig: PushProviderConfig | null;
  pushProviders: ProviderEntry[];
  onConfigure: () => void;
  onRemove: () => void;
  removing: boolean;
}) {
  // If the /providers endpoint already contains a push entry (from GetAvailableProviders)
  // and pushConfig is also populated, both confirm connected state.
  const isConnected = pushConfig !== null && pushConfig.is_active;

  if (isConnected && pushConfig) {
    return (
      <div style={{ display: 'flex', alignItems: 'center', gap: 12, flexWrap: 'wrap' }}>
        {/* Connected badge */}
        <div style={{
          display: 'inline-flex', alignItems: 'center', gap: 6,
          padding: '5px 12px',
          borderRadius: 'var(--radius-full)',
          background: 'var(--success-subtle)',
          border: '1px solid var(--success-border, var(--success-subtle))',
          fontSize: 'var(--text-sm)',
          fontWeight: 'var(--font-medium)',
          color: 'var(--success)',
        }}>
          <span style={{ width: 7, height: 7, borderRadius: '50%', background: 'var(--success)', display: 'inline-block' }} />
          Firebase Cloud Messaging
        </div>

        {/* Project and email info */}
        <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
          {pushConfig.fcm_project_id}
        </span>
        <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-tertiary)' }}>
          {pushConfig.client_email}
        </span>

        {/* Actions */}
        <button
          onClick={onConfigure}
          style={{
            padding: '4px 12px',
            borderRadius: 'var(--radius-md)',
            border: '1px solid var(--border-default)',
            background: 'transparent',
            color: 'var(--text-secondary)',
            fontSize: 'var(--text-xs)',
            cursor: 'pointer',
          }}
        >
          Reconfigure
        </button>
        <button
          onClick={onRemove}
          disabled={removing}
          style={{
            padding: '4px 12px',
            borderRadius: 'var(--radius-md)',
            border: '1px solid var(--error)',
            background: 'transparent',
            color: 'var(--error)',
            fontSize: 'var(--text-xs)',
            cursor: removing ? 'not-allowed' : 'pointer',
            opacity: removing ? 0.6 : 1,
          }}
        >
          {removing ? '…' : 'Remove'}
        </button>
      </div>
    );
  }

  // Not configured
  return (
    <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
      <div style={{
        display: 'inline-flex', alignItems: 'center', gap: 6,
        padding: '5px 12px',
        borderRadius: 'var(--radius-full)',
        background: 'var(--bg-tertiary)',
        border: '1px solid var(--border-default)',
        fontSize: 'var(--text-sm)',
        color: 'var(--text-tertiary)',
      }}>
        <span style={{ width: 7, height: 7, borderRadius: '50%', background: 'var(--text-tertiary)', display: 'inline-block', opacity: 0.5 }} />
        Firebase Cloud Messaging — not configured
      </div>
      <button
        onClick={onConfigure}
        style={{
          padding: '5px 14px',
          borderRadius: 'var(--radius-md)',
          border: '1px solid var(--accent)',
          background: 'transparent',
          color: 'var(--accent)',
          fontSize: 'var(--text-sm)',
          fontWeight: 'var(--font-medium)',
          cursor: 'pointer',
        }}
      >
        Configure FCM
      </button>
    </div>
  );
}
