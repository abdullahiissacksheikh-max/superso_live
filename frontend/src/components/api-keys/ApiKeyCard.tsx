import { useState, useRef, useEffect } from 'react';
import { apiKeyService } from '../../services/api-key.service';
import { copyToClipboard } from './clipboard';
import type { APIKey } from '../../types/api-key.types';
import { keyEnvironment, maskedKey } from '../../types/api-key.types';

interface ApiKeyCardProps {
  apiKey: APIKey;
  onEdit: (key: APIKey) => void;
  onRotate: (key: APIKey) => void;
  onSetStatus: (key: APIKey, isActive: boolean) => void;
  onDelete: (key: APIKey) => void;
}

function formatDate(iso: string | null | undefined): string {
  if (!iso) return '—';
  return new Date(iso).toLocaleDateString('en-US', { year: 'numeric', month: 'short', day: 'numeric' });
}

function formatRelative(iso: string | null | undefined): string {
  if (!iso) return 'Never';
  const diff = Date.now() - new Date(iso).getTime();
  const days = Math.floor(diff / 86_400_000);
  if (days === 0) return 'Today';
  if (days === 1) return 'Yesterday';
  if (days < 30) return `${days}d ago`;
  const months = Math.floor(days / 30);
  if (months < 12) return `${months}mo ago`;
  return `${Math.floor(months / 12)}y ago`;
}

export default function ApiKeyCard({ apiKey, onEdit, onRotate, onSetStatus, onDelete }: ApiKeyCardProps) {
  const env = keyEnvironment(apiKey.key_prefix);
  const masked = maskedKey(apiKey.key_prefix);

  const statusColors: Record<string, { color: string; bg: string }> = {
    active:   { color: '#16a34a', bg: 'rgba(22,163,74,0.1)' },
    disabled: { color: 'var(--text-tertiary)', bg: 'var(--bg-tertiary)' },
    expired:  { color: '#dc2626', bg: 'rgba(220,38,38,0.1)' },
  };
  const statusStyle = statusColors[apiKey.status] ?? statusColors.disabled;

  const envColors: Record<string, { color: string; bg: string }> = {
    production:  { color: '#7c3aed', bg: 'rgba(124,58,237,0.1)' },
    development: { color: 'var(--text-tertiary)', bg: 'var(--bg-tertiary)' },
  };
  const envStyle = envColors[env] ?? envColors.development;

  return (
    <div style={{
      backgroundColor: 'var(--bg-primary)',
      border: '1px solid var(--border-default)',
      borderRadius: 'var(--radius-lg)',
      overflow: 'hidden',
      transition: 'border-color var(--transition-fast), box-shadow var(--transition-fast)',
    }}
      onMouseEnter={(e) => { e.currentTarget.style.borderColor = 'var(--border-strong)'; e.currentTarget.style.boxShadow = 'var(--shadow-md)'; }}
      onMouseLeave={(e) => { e.currentTarget.style.borderColor = 'var(--border-default)'; e.currentTarget.style.boxShadow = 'none'; }}
    >
      {/* Status bar */}
      <div style={{ height: 3, backgroundColor: statusStyle.color }} />

      <div style={{ padding: '16px 16px 14px' }}>
        {/* Row 1: Name + badges + menu */}
        <div style={{ display: 'flex', alignItems: 'flex-start', gap: 10, marginBottom: 12 }}>
          <div style={{ flex: 1, minWidth: 0 }}>
            <p style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', letterSpacing: '-0.02em', whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis', marginBottom: 6 }}>
              {apiKey.name}
            </p>
            <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
              <Badge color={envStyle.color} bg={envStyle.bg}>
                {env === 'production' ? 'Production' : 'Development'}
              </Badge>
              <Badge color={statusStyle.color} bg={statusStyle.bg}>
                {apiKey.status.charAt(0).toUpperCase() + apiKey.status.slice(1)}
              </Badge>
            </div>
          </div>
          <CardMenu apiKey={apiKey} onEdit={onEdit} onRotate={onRotate} onSetStatus={onSetStatus} onDelete={onDelete} />
        </div>

        {/* Row 2: Masked key */}
        <div style={{
          fontFamily: 'var(--font-mono)', fontSize: '0.72rem',
          color: 'var(--text-tertiary)',
          backgroundColor: 'var(--bg-secondary)',
          padding: '5px 10px',
          borderRadius: 'var(--radius-sm)',
          border: '1px solid var(--border-default)',
          marginBottom: 12,
          whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis',
        }}>
          {masked}
        </div>

        {/* Row 3: Permissions */}
        {apiKey.permissions.length > 0 && (
          <div style={{ display: 'flex', gap: 4, flexWrap: 'wrap', marginBottom: 12 }}>
            {apiKey.permissions.map((p) => (
              <span key={p} style={{
                fontSize: '0.6rem', fontWeight: 'var(--font-semibold)',
                letterSpacing: '0.04em', textTransform: 'uppercase',
                color: 'var(--text-tertiary)', backgroundColor: 'var(--bg-tertiary)',
                padding: '1px 6px', borderRadius: 'var(--radius-full)',
                border: '1px solid var(--border-default)',
              }}>
                {p}
              </span>
            ))}
          </div>
        )}

        {/* Row 4: Meta */}
        <div style={{ display: 'flex', flexDirection: 'column', gap: 3 }}>
          <MetaRow label="Created by" value={apiKey.created_by_name || 'Unknown'} />
          <MetaRow label="Created" value={formatDate(apiKey.created_at)} />
          <MetaRow label="Last used" value={formatRelative(apiKey.last_used_at)} />
          <MetaRow label="Expires" value={apiKey.expires_at ? formatDate(apiKey.expires_at) : 'Never'} />
        </div>
      </div>
    </div>
  );
}

// ── CardMenu ──────────────────────────────────────────────────────────────────

interface CardMenuProps {
  apiKey: APIKey;
  onEdit: (k: APIKey) => void;
  onRotate: (k: APIKey) => void;
  onSetStatus: (k: APIKey, isActive: boolean) => void;
  onDelete: (k: APIKey) => void;
}

function CardMenu({ apiKey, onEdit, onRotate, onSetStatus, onDelete }: CardMenuProps) {
  const [open, setOpen] = useState(false);
  const [copying, setCopying] = useState(false);
  const [copyToast, setCopyToast] = useState<{ ok: boolean; message: string } | null>(null);
  const ref = useRef<HTMLDivElement>(null);
  const inFlight = useRef(false);
  const mounted = useRef(true);

  useEffect(() => {
    mounted.current = true;
    return () => { mounted.current = false; };
  }, []);

  useEffect(() => {
    if (!copyToast) return;
    const timer = setTimeout(() => setCopyToast(null), 10000);
    return () => clearTimeout(timer);
  }, [copyToast]);

  useEffect(() => {
    if (!open) return;
    const handler = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node)) setOpen(false);
    };
    document.addEventListener('mousedown', handler);
    return () => document.removeEventListener('mousedown', handler);
  }, [open]);

  const close = () => setOpen(false);

  // Retrieve only on a deliberate click. The secret stays in this operation's
  // local variable, never React state, metadata, logs or browser storage.
  const handleCopyApiKey = async () => {
    if (inFlight.current) return;
    inFlight.current = true;
    setCopying(true);
    setCopyToast(null);
    close();
    let secret = '';
    try {
      secret = await apiKeyService.copySecret(apiKey.project_id, apiKey.id);
      if (!mounted.current) return;
      if (!secret.startsWith(apiKey.key_prefix) || !/^[A-Za-z0-9_-]{48}$/.test(secret.slice(apiKey.key_prefix.length))) {
        throw new Error('The API key could not be retrieved for copying.');
      }
      const result = await copyToClipboard(secret);
      if (mounted.current) setCopyToast(result.ok
        ? { ok: true, message: 'API key copied to the clipboard.' }
        : { ok: false, message: 'Copying was blocked by your browser. Try Copy API Key again or check clipboard permissions.' });
    } catch (error) {
      if (mounted.current) setCopyToast({ ok: false, message: error instanceof Error ? error.message : 'The API key could not be retrieved for copying.' });
    } finally {
      secret = '';
      inFlight.current = false;
      if (mounted.current) setCopying(false);
    }
  };

  return (
    <div ref={ref} style={{ position: 'relative', flexShrink: 0 }}>
      <button
        onClick={(e) => { e.stopPropagation(); setOpen((p) => !p); }}
        aria-label="API key options"
        style={{
          width: 28, height: 28, borderRadius: 'var(--radius-md)',
          border: 'none', backgroundColor: open ? 'var(--bg-tertiary)' : 'transparent',
          color: 'var(--text-tertiary)', cursor: 'pointer',
          display: 'flex', alignItems: 'center', justifyContent: 'center',
          transition: 'background-color var(--transition-fast)',
        }}
        onMouseEnter={(e) => { e.currentTarget.style.backgroundColor = 'var(--bg-tertiary)'; }}
        onMouseLeave={(e) => { if (!open) e.currentTarget.style.backgroundColor = 'transparent'; }}
      >
        <DotsIcon />
      </button>

      {open && (
        <div style={{
          position: 'absolute', top: 'calc(100% + 4px)', right: 0,
          minWidth: 168, backgroundColor: 'var(--bg-primary)',
          border: '1px solid var(--border-default)', borderRadius: 'var(--radius-md)',
          boxShadow: 'var(--shadow-lg)', padding: '4px', zIndex: 50,
        }}>
          <DropItem label={`Prefix: ${apiKey.key_prefix}…`} onClick={() => close()} mono />
          <DropItem
            label={copying ? 'Copying API Key…' : 'Copy API Key'}
            onClick={handleCopyApiKey}
            disabled={copying}
          />
          <div style={{ height: 1, backgroundColor: 'var(--border-default)', margin: '4px 0' }} />
          <DropItem label="Edit" onClick={() => { close(); onEdit(apiKey); }} />
          <DropItem label="Rotate Key" onClick={() => { close(); onRotate(apiKey); }} />
          {apiKey.is_expired
            // An expired key keeps failing authentication even when enabled
            // (and rotating keeps its expiry); set a new expiry in Edit.
            ? <DropItem label="Expired — set a new expiry" onClick={() => { close(); onEdit(apiKey); }} />
            : apiKey.is_active
              ? <DropItem label="Disable" onClick={() => { close(); onSetStatus(apiKey, false); }} />
              : <DropItem label="Enable" onClick={() => { close(); onSetStatus(apiKey, true); }} />
          }
          <div style={{ height: 1, backgroundColor: 'var(--border-default)', margin: '4px 0' }} />
          <DropItem label="Delete" onClick={() => { close(); onDelete(apiKey); }} danger />
        </div>
      )}
      {copyToast && (
        <div role={copyToast.ok ? 'status' : 'alert'} style={{
          position: 'fixed', right: 24, bottom: 24, zIndex: 1000,
          maxWidth: 420, padding: '14px 16px', borderRadius: 'var(--radius-md)',
          backgroundColor: 'var(--bg-primary)', border: `1px solid ${copyToast.ok ? 'var(--success, #16a34a)' : 'var(--error)'}`,
          boxShadow: 'var(--shadow-lg)', color: 'var(--text-primary)',
          fontSize: 'var(--text-sm)', lineHeight: 1.5,
        }}>
          {copyToast.message}
          <button type="button" onClick={() => setCopyToast(null)} style={{
            display: 'block', marginTop: 8, border: 'none', background: 'transparent',
            color: 'var(--text-secondary)', cursor: 'pointer', padding: 0,
          }}>Dismiss</button>
        </div>
      )}
    </div>
  );
}

function DropItem({ label, onClick, danger, mono, disabled }: { label: string; onClick: () => void; danger?: boolean; mono?: boolean; disabled?: boolean }) {
  const [hovered, setHovered] = useState(false);
  return (
    <button
      onClick={onClick}
      disabled={disabled}
      onMouseEnter={() => setHovered(true)}
      onMouseLeave={() => setHovered(false)}
      style={{
        display: 'block', width: '100%', textAlign: 'left',
        padding: '6px 10px', borderRadius: 'var(--radius-sm)',
        border: 'none',
        backgroundColor: hovered ? (danger ? 'var(--error-bg)' : 'var(--bg-overlay)') : 'transparent',
        color: danger ? 'var(--error)' : hovered ? 'var(--text-primary)' : 'var(--text-secondary)',
        fontSize: 'var(--text-xs)',
        fontFamily: mono ? 'var(--font-mono)' : 'var(--font-sans)',
        cursor: 'pointer',
        transition: 'background-color var(--transition-fast), color var(--transition-fast)',
        whiteSpace: 'nowrap', overflow: 'hidden', textOverflow: 'ellipsis',
        maxWidth: 200,
      }}
    >
      {label}
    </button>
  );
}

// ── Sub-components ─────────────────────────────────────────────────────────────

function Badge({ color, bg, children }: { color: string; bg: string; children: React.ReactNode }) {
  return (
    <span style={{
      display: 'inline-flex', alignItems: 'center',
      padding: '2px 8px', borderRadius: 'var(--radius-full)',
      fontSize: '0.62rem', fontWeight: 'var(--font-semibold)',
      letterSpacing: '0.03em', textTransform: 'uppercase',
      color, backgroundColor: bg,
    }}>
      {children}
    </span>
  );
}

function MetaRow({ label, value }: { label: string; value: string }) {
  return (
    <div style={{ display: 'flex', gap: 6, alignItems: 'baseline' }}>
      <span style={{ fontSize: '0.67rem', color: 'var(--text-tertiary)', minWidth: 64, flexShrink: 0 }}>{label}</span>
      <span style={{ fontSize: 'var(--text-xs)', color: 'var(--text-secondary)' }}>{value}</span>
    </div>
  );
}

// ── Icons ─────────────────────────────────────────────────────────────────────
function DotsIcon() {
  return <svg width="14" height="14" viewBox="0 0 24 24" fill="currentColor"><circle cx="12" cy="5" r="1.5" /><circle cx="12" cy="12" r="1.5" /><circle cx="12" cy="19" r="1.5" /></svg>;
}
