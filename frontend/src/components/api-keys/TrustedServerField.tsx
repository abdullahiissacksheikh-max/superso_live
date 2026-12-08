import { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { securityService } from '../../services/security.service';
import { TRUSTED_KEY_HINT, TRUSTED_KEY_WARNING } from './apiKeyForm';

/**
 * "Trusted server key" toggle shared by the Create and Edit API key modals
 * (plan 05). Off by default; the warning is always visible, and is announced
 * as an alert when the toggle is on.
 */
export default function TrustedServerField({
  checked,
  onChange,
  error,
  disabled,
}: {
  checked: boolean;
  onChange: (next: boolean) => void;
  error?: string;
  disabled?: boolean;
}) {
  // Trusted keys need verified client IPs: without TRUSTED_PROXIES on the
  // server the backend refuses them (422 TRUSTED_PROXIES_NOT_CONFIGURED), so
  // the toggle is disabled up front. Unknown capability keeps it enabled.
  const { id: projectId } = useParams<{ id: string }>();
  const [proxiesConfigured, setProxiesConfigured] = useState<boolean | null>(null);
  useEffect(() => {
    if (!projectId) return;
    let live = true;
    securityService
      .capabilities(projectId)
      .then((c) => live && setProxiesConfigured(c.trusted_proxies_configured))
      .catch(() => live && setProxiesConfigured(null));
    return () => {
      live = false;
    };
  }, [projectId]);
  const unavailable = proxiesConfigured === false && !checked;
  disabled = disabled || unavailable;
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
      <label
        htmlFor="api-key-trusted-server"
        style={{ display: 'flex', alignItems: 'center', gap: 10, cursor: disabled ? 'default' : 'pointer' }}
      >
        <input
          id="api-key-trusted-server"
          type="checkbox"
          role="switch"
          aria-checked={checked}
          aria-describedby="api-key-trusted-server-hint api-key-trusted-server-warning"
          checked={checked}
          disabled={disabled}
          onChange={(e) => onChange(e.target.checked)}
          style={{ width: 16, height: 16, accentColor: 'var(--accent-primary)' }}
        />
        <span style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)' }}>
          Trusted server key
        </span>
        <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-muted)' }}>{checked ? 'On' : 'Off'}</span>
      </label>
      <p id="api-key-trusted-server-hint" style={{ fontSize: 'var(--text-xs)', color: 'var(--text-muted)', margin: 0 }}>
        {TRUSTED_KEY_HINT}
      </p>
      <p
        id="api-key-trusted-server-warning"
        role={checked ? 'alert' : undefined}
        style={{
          margin: 0,
          padding: '8px 10px',
          borderRadius: 'var(--radius-md)',
          border: '1px solid var(--status-warning-border)',
          backgroundColor: 'var(--status-warning-bg)',
          color: 'var(--status-warning-fg)',
          fontSize: 'var(--text-xs)',
          fontWeight: 'var(--font-medium)',
        }}
      >
        Warning: {TRUSTED_KEY_WARNING}
      </p>
      {unavailable && (
        <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-muted)', margin: 0 }}>
          Unavailable: the Superso API has no trusted proxy configured, so client IPs cannot be verified.
        </p>
      )}
      {error && <p role="alert" style={{ fontSize: 'var(--text-xs)', color: 'var(--status-danger-fg)', margin: 0 }}>{error}</p>}
    </div>
  );
}
