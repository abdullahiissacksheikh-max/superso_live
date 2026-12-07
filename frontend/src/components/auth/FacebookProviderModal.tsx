import { useState } from 'react';
import AuthPanel from './AuthPanel';
import { parseOAuthRedirects } from './oauthRedirects';
import OAuthProviderOptions from './OAuthProviderOptions';
import type { AuthIntegration, AuthProvider, UpsertFacebookProviderPayload } from '../../types/auth-module.types';

interface Props {
  provider: AuthProvider | null;
  integrations: AuthIntegration[]; // facebook oauth integrations only
  onClose: () => void;
  onSave: (payload: UpsertFacebookProviderPayload) => Promise<void>;
}

export default function FacebookProviderModal({ provider, integrations, onClose, onSave }: Props) {
  const [isEnabled, setIsEnabled] = useState(provider?.is_enabled ?? false);
  const [integrationId, setIntegrationId] = useState(provider?.integration_id ?? '');
  const [redirectURLs, setRedirectURLs] = useState<string[]>((provider?.config['redirect_urls'] as string[] | undefined) ?? []);
  const [allowRegistration, setAllowRegistration] = useState((provider?.config['allow_registration'] as boolean | undefined) ?? true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function handleSave() {
    setSaving(true);
    setError(null);
    try {
      parseOAuthRedirects(redirectURLs.join('\n'));
      await onSave({
        redirect_urls: redirectURLs,
        allow_registration: allowRegistration,
        is_enabled: isEnabled,
        integration_id: integrationId || null,
      });
      onClose();
    } catch (e: unknown) {
      setError(e instanceof Error ? e.message : 'Failed to save');
    } finally {
      setSaving(false);
    }
  }

  const enabledIntegrations = integrations.filter((i) => i.enabled);

  return (
    <AuthPanel title="Facebook Login" onClose={onClose} maxWidth={520}>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>

        <Notice color="#2563eb" bg="rgba(59,130,246,0.08)" border="rgba(59,130,246,0.2)">
          Credentials are managed in Integrations → Facebook. Select the integration to link here.
        </Notice>

        {error && (
          <Notice role="alert" color="var(--error)" bg="rgba(220,38,38,0.08)" border="rgba(220,38,38,0.2)">
            {error}
          </Notice>
        )}

        {/* Integration dropdown */}
        <div>
          <label style={labelStyle}>Facebook Integration</label>
          {enabledIntegrations.length === 0 ? (
            <div style={{
              padding: '10px 12px', borderRadius: 'var(--radius-md)',
              border: '1px dashed var(--border-default)', backgroundColor: 'var(--bg-tertiary)',
              fontSize: 'var(--text-sm)', color: 'var(--text-tertiary)',
            }}>
              No enabled Facebook integrations. Configure one in the Integrations tab first.
            </div>
          ) : (
            <select
              value={integrationId}
              onChange={(e) => setIntegrationId(e.target.value)}
              style={inputStyle}
            >
              <option value="">— None —</option>
              {enabledIntegrations.map((i) => (
                <option key={i.id} value={i.id}>
                  Facebook ({(i.config as Record<string, string>)['app_id'] ?? i.id})
                </option>
              ))}
            </select>
          )}
        </div>

        <OAuthProviderOptions
          callbackURL={provider?.callback_url}
          providerLabel="Facebook"
          redirectURLs={redirectURLs}
          onRedirectURLsChange={setRedirectURLs}
          allowRegistration={allowRegistration}
          onAllowRegistrationChange={setAllowRegistration}
        />
        {/* Enable toggle */}
        <ToggleRow label="Enable Provider" checked={isEnabled} onChange={setIsEnabled} />

        {/* Actions */}
        <div style={{ display: 'flex', justifyContent: 'flex-end', gap: 8, paddingTop: 4 }}>
          <button onClick={onClose} style={cancelBtn}>Cancel</button>
          <button onClick={handleSave} disabled={saving} style={saveBtn}>
            {saving ? 'Saving…' : 'Save Changes'}
          </button>
        </div>
      </div>
    </AuthPanel>
  );
}

function Notice({ color, bg, border, role, children }: { color: string; bg: string; border: string; role?: 'alert'; children: React.ReactNode }) {
  return (
    <div role={role} style={{ padding: '10px 14px', borderRadius: 'var(--radius-md)', backgroundColor: bg, border: `1px solid ${border}`, fontSize: 'var(--text-xs)', color }}>
      {children}
    </div>
  );
}

function ToggleRow({ label, checked, onChange }: { label: string; checked: boolean; onChange: (v: boolean) => void }) {
  return (
    <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
      <span style={{ fontSize: 'var(--text-sm)', color: 'var(--text-primary)' }}>{label}</span>
      <button
        role="switch" aria-checked={checked}
        onClick={() => onChange(!checked)}
        style={{
          width: 40, height: 22, borderRadius: 'var(--radius-full)',
          backgroundColor: checked ? 'var(--accent)' : 'var(--bg-tertiary)',
          border: '1px solid var(--border-default)', cursor: 'pointer', padding: 2,
          transition: 'background-color var(--transition-fast)', display: 'flex', alignItems: 'center',
        }}
      >
        <div style={{
          width: 16, height: 16, borderRadius: '50%',
          backgroundColor: checked ? '#fff' : 'var(--text-tertiary)',
          transform: checked ? 'translateX(18px)' : 'translateX(0)',
          transition: 'transform var(--transition-fast)',
        }} />
      </button>
    </div>
  );
}

const labelStyle: React.CSSProperties = {
  display: 'block', fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)',
  color: 'var(--text-secondary)', marginBottom: 6,
  textTransform: 'uppercase', letterSpacing: '0.04em',
};

const inputStyle: React.CSSProperties = {
  width: '100%', height: 38, padding: '0 12px',
  borderRadius: 'var(--radius-md)', border: '1px solid var(--border-default)',
  backgroundColor: 'var(--bg-tertiary)', color: 'var(--text-primary)',
  fontSize: 'var(--text-sm)', outline: 'none', boxSizing: 'border-box',
};

const cancelBtn: React.CSSProperties = {
  height: 36, padding: '0 16px', borderRadius: 'var(--radius-md)',
  border: '1px solid var(--border-default)', backgroundColor: 'transparent',
  color: 'var(--text-secondary)', fontSize: 'var(--text-sm)', cursor: 'pointer',
};

const saveBtn: React.CSSProperties = {
  height: 36, padding: '0 16px', borderRadius: 'var(--radius-md)', border: 'none',
  backgroundColor: 'var(--accent)', color: 'var(--text-on-accent)',
  fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', cursor: 'pointer',
};
