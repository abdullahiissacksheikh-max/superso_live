import { toDatetimeLocal } from './apiKeyForm';
import { BROWSER_ONLY_DOMAIN_HINT, DOMAIN_HINT, IP_HINT, PERMISSION_HINT, errorMessage, localNowMin, localToIso, normalizeDomain, normalizeIp, trustedKeyErrors, trustedKeyServerError } from './apiKeyForm';
import TrustedServerField from './TrustedServerField';
import { useState, useEffect } from 'react';
import { offeredPermissions, PRIVILEGED_USER_PERMISSION, type UpdateExpiresInOption } from '../../types/api-key.types';
import type { APIKey, UpdateAPIKeyPayload } from '../../types/api-key.types';
import { useDialogAccessibility } from '../ui/useDialogAccessibility';

interface EditApiKeyModalProps {
  apiKey: APIKey | null;
  isOpen: boolean;
  isSubmitting: boolean;
  onClose: () => void;
  onUpdate: (keyId: string, payload: UpdateAPIKeyPayload) => Promise<void>;
}

interface FormState {
  name: string;
  description: string;
  permissions: string[];
  allowedDomains: string[];
  allowedIPs: string[];
  expiresIn: UpdateExpiresInOption;
  expiresAt: string;
  domainInput: string;
  ipInput: string;
  trustedServer: boolean;
}

function toExpiresIn(expiresAt: string | null): UpdateExpiresInOption {
  return expiresAt ? 'keep' : 'never';
}

export default function EditApiKeyModal({ apiKey, isOpen, isSubmitting, onClose, onUpdate }: EditApiKeyModalProps) {
  const [form, setForm] = useState<FormState>({
    name: '',
    description: '',
    permissions: [],
    allowedDomains: [],
    allowedIPs: [],
    expiresIn: 'never',
    expiresAt: '',
    domainInput: '',
    ipInput: '',
    trustedServer: false,
  });
  const [errors, setErrors] = useState<Record<string, string>>({});

  useEffect(() => {
    if (apiKey) {
      setForm({
        name: apiKey.name,
        description: apiKey.description,
        permissions: [...apiKey.permissions],
        allowedDomains: [...apiKey.allowed_domains],
        allowedIPs: [...apiKey.allowed_ips],
        expiresIn: toExpiresIn(apiKey.expires_at),
        expiresAt: toDatetimeLocal(apiKey.expires_at),
        domainInput: '',
        ipInput: '',
        trustedServer: apiKey.trusted_server === true,
      });
      setErrors({});
    }
  }, [apiKey]);

  const handleClose = () => {
    if (isSubmitting) return;
    onClose();
  };

  const dialogRef = useDialogAccessibility<HTMLDivElement>({
    isOpen: Boolean(isOpen && apiKey),
    onClose: handleClose,
    isDismissDisabled: isSubmitting,
  });

  if (!isOpen || !apiKey) return null;

  const set = (field: keyof FormState, value: FormState[keyof FormState]) =>
    setForm((p) => ({ ...p, [field]: value }));

  const togglePermission = (perm: string) => {
    setForm((p) => ({
      ...p,
      permissions: p.permissions.includes(perm)
        ? p.permissions.filter((x) => x !== perm)
        : [...p.permissions, perm],
    }));
  };

  const addDomain = () => {
    if (!form.domainInput.trim()) return;
    const r = normalizeDomain(form.domainInput);
    if ('error' in r) {
      setErrors((p) => ({ ...p, domain: r.error }));
      return;
    }
    setErrors((p) => {
      const n = { ...p };
      delete n.domain;
      return n;
    });
    if (form.allowedDomains.includes(r.value)) {
      set('domainInput', '');
      return;
    }
    setForm((p) => ({ ...p, allowedDomains: [...p.allowedDomains, r.value], domainInput: '' }));
  };

  const removeDomain = (d: string) =>
    setForm((p) => ({ ...p, allowedDomains: p.allowedDomains.filter((x) => x !== d) }));

  const addIP = () => {
    if (!form.ipInput.trim()) return;
    const r = normalizeIp(form.ipInput);
    if ('error' in r) {
      setErrors((p) => ({ ...p, ip: r.error }));
      return;
    }
    setErrors((p) => {
      const n = { ...p };
      delete n.ip;
      return n;
    });
    if (form.allowedIPs.includes(r.value)) {
      set('ipInput', '');
      return;
    }
    setForm((p) => ({ ...p, allowedIPs: [...p.allowedIPs, r.value], ipInput: '' }));
  };

  const removeIP = (ip: string) =>
    setForm((p) => ({ ...p, allowedIPs: p.allowedIPs.filter((x) => x !== ip) }));

  const validate = (): boolean => {
    const errs: Record<string, string> = {};
    if (!form.name.trim()) errs.name = 'Name is required';
    else if (form.name.length > 100) errs.name = 'Max 100 characters';
    if (!form.permissions.some(p => p === 'read' || p === 'write' || p === 'delete')) errs.permissions = 'Select Read, Write or Delete';
    if (form.expiresIn === 'custom') {
      const iso = localToIso(form.expiresAt);
      if (!iso) errs.expiresAt = 'Date is required';
      else if (new Date(iso).getTime() <= Date.now()) errs.expiresAt = 'Expiry must be in the future';
    }
    if (form.domainInput.trim()) errs.domain = 'Press Add to include this domain, or clear the field';
    if (form.ipInput.trim()) errs.ip = 'Press Add to include this IP, or clear the field';
    Object.assign(errs, { ...trustedKeyErrors(form.trustedServer, form.allowedDomains, form.allowedIPs), ...errs });
    setErrors(errs);
    return Object.keys(errs).length === 0;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!validate()) return;
    const payload: UpdateAPIKeyPayload = {
      name: form.name.trim(),
      description: form.description.trim(),
      permissions: form.permissions,
      allowed_domains: form.allowedDomains,
      allowed_ips: form.allowedIPs,
      expires_in: form.expiresIn,
      expires_at: form.expiresIn === 'custom' ? localToIso(form.expiresAt) : null,
      trusted_server: form.trustedServer,
    };
    try {
      await onUpdate(apiKey.id, payload);
    } catch (err) {
      const trusted = trustedKeyServerError(err);
      setErrors(trusted ? { [trusted.field]: trusted.message } : { form: errorMessage(err, 'The API key could not be saved.') });
    }
  };

  return (
    <div
      ref={dialogRef}
      role="dialog"
      aria-modal="true"
      aria-labelledby="edit-api-key-title"
      tabIndex={-1}
      style={{
        position: 'fixed',
        inset: 0,
        zIndex: 'var(--z-modal)',
        backgroundColor: 'var(--bg-backdrop)',
        backdropFilter: 'blur(4px)',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        padding: '16px',
        overflowY: 'auto',
        outline: 'none',
      }}
      onClick={(e) => {
        if (e.target === e.currentTarget) handleClose();
      }}
    >
      <div
        style={{
          width: '100%',
          maxWidth: 560,
          backgroundColor: 'var(--bg-surface)',
          border: '1px solid var(--border-subtle)',
          borderRadius: 'var(--radius-xl)',
          boxShadow: 'var(--shadow-xl)',
          padding: '24px 28px',
          margin: 'auto',
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 20 }}>
          <div>
            <h2 id="edit-api-key-title" style={{ fontSize: 'var(--text-base)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', letterSpacing: '-0.02em' }}>
              Edit API Key
            </h2>
            <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', marginTop: 2 }}>
              The key value cannot be changed. Use Rotate to generate a new key.
            </p>
          </div>
          <button type="button" aria-label="Close dialog" onClick={handleClose} disabled={isSubmitting} style={closeBtn}>
            ✕
          </button>
        </div>

        <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: 18 }}>
          <FieldGroup label="Key Name *" error={errors.name}>
            <input type="text" value={form.name} onChange={(e) => set('name', e.target.value)} placeholder="Key name" style={inputStyle(!!errors.name)} />
          </FieldGroup>

          <FieldGroup label="Description">
            <textarea
              value={form.description}
              onChange={(e) => set('description', e.target.value)}
              placeholder="Description (optional)"
              rows={2}
              style={{ ...inputStyle(false), resize: 'vertical', minHeight: 60, paddingTop: 8, paddingBottom: 8 }}
            />
          </FieldGroup>

          <FieldGroup label="Permissions *" hint={PERMISSION_HINT} error={errors.permissions}>
            <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8, marginTop: 4 }}>
              {offeredPermissions(apiKey?.permissions).map((perm) => {
                const selected = form.permissions.includes(perm);
                return (
                  <button
                    key={perm}
                    type="button"
                    onClick={() => togglePermission(perm)}
                    style={{
                      padding: '4px 12px',
                      borderRadius: 'var(--radius-full)',
                      border: `1px solid ${selected ? 'var(--accent-primary)' : 'var(--border-subtle)'}`,
                      backgroundColor: selected ? 'var(--accent-surface)' : 'var(--bg-raised)',
                      color: selected ? 'var(--accent-primary)' : 'var(--text-secondary)',
                      fontSize: 'var(--text-xs)',
                      fontWeight: 'var(--font-medium)',
                      cursor: 'pointer',
                      textTransform: 'capitalize',
                      transition: 'all var(--transition-fast)',
                    }}
                  >
                    {perm}
                  </button>
                );
              })}
            </div>
            {form.permissions.includes(PRIVILEGED_USER_PERMISSION) && (
              <p role="note" style={{ margin: '8px 0 0', color: 'var(--text-tertiary)', fontSize: 'var(--text-xs)' }}>
                Legacy user administration: this key also has server-only user administration access (/v1/users only). It is never converted and stays as is; for new server integrations, create a new trusted server key instead.
              </p>
            )}
          </FieldGroup>

          <TrustedServerField
            checked={form.trustedServer}
            onChange={(v) => set('trustedServer', v)}
            error={errors.trusted}
            disabled={isSubmitting}
          />

          <FieldGroup
            label="Allowed Domains"
            hint={form.trustedServer ? 'Disabled for trusted server keys. Remove any existing domains.' : `${BROWSER_ONLY_DOMAIN_HINT} ${DOMAIN_HINT}`}
            error={errors.domain}
          >
            <div style={{ display: 'flex', gap: 8, marginBottom: form.allowedDomains.length > 0 ? 8 : 0 }}>
              <input
                type="text"
                value={form.domainInput}
                onChange={(e) => set('domainInput', e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') {
                    e.preventDefault();
                    addDomain();
                  }
                }}
                placeholder="example.com"
                aria-label="Allowed domain"
                disabled={form.trustedServer}
                style={{ ...inputStyle(false), flex: 1, opacity: form.trustedServer ? 0.6 : 1 }}
              />
              <button type="button" onClick={addDomain} disabled={form.trustedServer} style={addBtnStyle}>
                Add
              </button>
            </div>
            <TagList items={form.allowedDomains} onRemove={removeDomain} />
          </FieldGroup>

          <FieldGroup label={form.trustedServer ? 'Allowed IPs *' : 'Allowed IPs'} hint={form.trustedServer ? `Required for trusted server keys: public IPs only. ${IP_HINT}` : IP_HINT} error={errors.ip}>
            <div style={{ display: 'flex', gap: 8, marginBottom: form.allowedIPs.length > 0 ? 8 : 0 }}>
              <input
                type="text"
                value={form.ipInput}
                onChange={(e) => set('ipInput', e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter') {
                    e.preventDefault();
                    addIP();
                  }
                }}
                placeholder="192.168.1.0/24"
                aria-label="Allowed IP or CIDR range"
                style={{ ...inputStyle(false), flex: 1 }}
              />
              <button type="button" onClick={addIP} style={addBtnStyle}>
                Add
              </button>
            </div>
            <TagList items={form.allowedIPs} onRemove={removeIP} />
          </FieldGroup>

          <FieldGroup label="Expiration" error={errors.expiresAt}>
            <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap', marginTop: 4 }}>
              {((apiKey.expires_at ? ['keep', 'never', '30d', '90d', 'custom'] : ['never', '30d', '90d', 'custom']) as UpdateExpiresInOption[]).map((opt) => {
                const labels: Record<UpdateExpiresInOption, string> = {
                  keep: `Keep current (${new Date(apiKey.expires_at ?? '').toLocaleString()}${apiKey.is_expired ? ' — expired' : ''})`,
                  never: 'Never',
                  '30d': '30 Days',
                  '90d': '90 Days',
                  custom: 'Custom',
                };
                const active = form.expiresIn === opt;
                return (
                  <button
                    key={opt}
                    type="button"
                    onClick={() => set('expiresIn', opt)}
                    style={{
                      padding: '5px 14px',
                      borderRadius: 'var(--radius-md)',
                      border: `1px solid ${active ? 'var(--accent-primary)' : 'var(--border-subtle)'}`,
                      backgroundColor: active ? 'var(--accent-surface)' : 'var(--bg-raised)',
                      color: active ? 'var(--accent-primary)' : 'var(--text-secondary)',
                      fontSize: 'var(--text-sm)',
                      fontWeight: active ? 'var(--font-semibold)' : 'var(--font-medium)',
                      cursor: 'pointer',
                      transition: 'all var(--transition-fast)',
                    }}
                  >
                    {labels[opt]}
                  </button>
                );
              })}
            </div>
            {form.expiresIn === 'custom' && (
              <input
                type="datetime-local"
                value={form.expiresAt}
                onChange={(e) => set('expiresAt', e.target.value)}
                min={localNowMin()}
                style={{ ...inputStyle(!!errors.expiresAt), marginTop: 8 }}
              />
            )}
          </FieldGroup>

          {errors.form && (
            <div
              role="alert"
              style={{
                padding: '10px 12px',
                borderRadius: 'var(--radius-md)',
                border: '1px solid var(--status-danger-border)',
                backgroundColor: 'var(--status-danger-bg)',
                color: 'var(--status-danger-fg)',
                fontSize: 'var(--text-sm)',
              }}
            >
              {errors.form}
            </div>
          )}

          <div style={{ display: 'flex', gap: 10, justifyContent: 'flex-end', paddingTop: 4, flexWrap: 'wrap' }}>
            <button type="button" onClick={handleClose} disabled={isSubmitting} style={secondaryBtn}>
              Cancel
            </button>
            <button type="submit" disabled={isSubmitting} style={primaryBtn}>
              {isSubmitting ? 'Saving…' : 'Save Changes'}
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}

function FieldGroup({
  label,
  error,
  hint,
  children,
}: {
  label: string;
  error?: string;
  hint?: string;
  children: React.ReactNode;
}) {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
      <label style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-medium)', color: 'var(--text-primary)' }}>
        {label}
      </label>
      {hint && <p style={{ fontSize: 'var(--text-xs)', color: 'var(--text-muted)', marginTop: -2, marginBottom: 2 }}>{hint}</p>}
      {children}
      {error && <p role="alert" style={{ fontSize: 'var(--text-xs)', color: 'var(--status-danger-fg)', marginTop: 2 }}>{error}</p>}
    </div>
  );
}

function TagList({ items, onRemove }: { items: string[]; onRemove: (v: string) => void }) {
  if (items.length === 0) return null;
  return (
    <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
      {items.map((item) => (
        <span
          key={item}
          style={{
            display: 'inline-flex',
            alignItems: 'center',
            gap: 6,
            padding: '3px 10px',
            borderRadius: 'var(--radius-full)',
            backgroundColor: 'var(--bg-raised)',
            border: '1px solid var(--border-subtle)',
            fontSize: 'var(--text-xs)',
            color: 'var(--text-secondary)',
            fontFamily: 'var(--font-mono)',
          }}
        >
          {item}
          <button
            type="button"
            onClick={() => onRemove(item)}
            style={{ background: 'none', border: 'none', color: 'var(--text-muted)', cursor: 'pointer', padding: 0, lineHeight: 1, fontSize: 12 }}
          >
            ✕
          </button>
        </span>
      ))}
    </div>
  );
}

const inputStyle = (hasError: boolean): React.CSSProperties => ({
  width: '100%',
  height: 36,
  padding: '0 12px',
  borderRadius: 'var(--radius-md)',
  border: `1px solid ${hasError ? 'var(--status-danger-fg)' : 'var(--border-control)'}`,
  backgroundColor: 'var(--bg-input)',
  color: 'var(--text-primary)',
  fontSize: 'var(--text-sm)',
  outline: 'none',
  boxSizing: 'border-box',
});
const closeBtn: React.CSSProperties = {
  width: 28,
  height: 28,
  borderRadius: 'var(--radius-md)',
  border: '1px solid var(--border-subtle)',
  backgroundColor: 'transparent',
  color: 'var(--text-secondary)',
  cursor: 'pointer',
  fontSize: 14,
  display: 'flex',
  alignItems: 'center',
  justifyContent: 'center',
};
const addBtnStyle: React.CSSProperties = {
  height: 36,
  padding: '0 14px',
  borderRadius: 'var(--radius-md)',
  border: '1px solid var(--border-subtle)',
  backgroundColor: 'var(--bg-raised)',
  color: 'var(--text-primary)',
  fontSize: 'var(--text-sm)',
  fontWeight: 'var(--font-medium)',
  cursor: 'pointer',
  flexShrink: 0,
};
const secondaryBtn: React.CSSProperties = {
  height: 36,
  padding: '0 16px',
  borderRadius: 'var(--radius-md)',
  border: '1px solid var(--border-subtle)',
  backgroundColor: 'var(--bg-surface)',
  color: 'var(--text-secondary)',
  fontSize: 'var(--text-sm)',
  fontWeight: 'var(--font-medium)',
  cursor: 'pointer',
};
const primaryBtn: React.CSSProperties = {
  height: 36,
  padding: '0 20px',
  borderRadius: 'var(--radius-md)',
  border: 'none',
  backgroundColor: 'var(--accent-primary)',
  color: 'var(--text-on-accent)',
  fontSize: 'var(--text-sm)',
  fontWeight: 'var(--font-medium)',
  cursor: 'pointer',
};
