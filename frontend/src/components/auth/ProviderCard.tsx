import type { AuthProvider, ProviderType } from '../../types/auth-module.types';
import { PROVIDER_LABELS } from '../../types/auth-module.types';
import type { ProviderReadiness } from '../../pages/projects/auth/providerReadiness';

interface Props {
  provider: ProviderType;
  data: AuthProvider | null; // null = not configured yet
  readiness: ProviderReadiness;
  onManage: () => void;
}

function ProviderIcon({ provider }: { provider: ProviderType }) {
  switch (provider) {
    case 'email':
      return (
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <rect x="2" y="4" width="20" height="16" rx="2" />
          <path d="m22 7-8.97 5.7a1.94 1.94 0 0 1-2.06 0L2 7" />
        </svg>
      );
    case 'google':
      return (
        <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
          <path d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z" fill="#4285F4"/>
          <path d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z" fill="#34A853"/>
          <path d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z" fill="#FBBC05"/>
          <path d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z" fill="#EA4335"/>
        </svg>
      );
    case 'facebook':
      return (
        <svg width="20" height="20" viewBox="0 0 24 24" fill="#1877F2">
          <path d="M24 12.073c0-6.627-5.373-12-12-12s-12 5.373-12 12c0 5.99 4.388 10.954 10.125 11.854v-8.385H7.078v-3.47h3.047V9.43c0-3.007 1.792-4.669 4.533-4.669 1.312 0 2.686.235 2.686.235v2.953H15.83c-1.491 0-1.956.925-1.956 1.874v2.25h3.328l-.532 3.47h-2.796v8.385C19.612 23.027 24 18.062 24 12.073z"/>
        </svg>
      );
    case 'phone':
      return (
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
          <path d="M22 16.92v3a2 2 0 0 1-2.18 2 19.79 19.79 0 0 1-8.63-3.07A19.5 19.5 0 0 1 4.36 12a19.79 19.79 0 0 1-3.07-8.67A2 2 0 0 1 3.11 1h3a2 2 0 0 1 2 1.72 12.84 12.84 0 0 0 .7 2.81 2 2 0 0 1-.45 2.11L7.91 8.4a16 16 0 0 0 5.79 5.79l1.76-1.35a2 2 0 0 1 2.11-.45 12.84 12.84 0 0 0 2.81.7A2 2 0 0 1 22 14.92z" />
        </svg>
      );
  }
}

export default function ProviderCard({ provider, data, readiness, onManage }: Props) {
  const isConfigured = Boolean(data && data.id !== '00000000-0000-0000-0000-000000000000');
  const stateColor = readiness.color;
  const label = readiness.label;

  return (
    <div style={{
      backgroundColor: 'var(--bg-secondary)',
      border: '1px solid var(--border-default)',
      borderRadius: 'var(--radius-lg)',
      padding: '20px',
      display: 'flex',
      alignItems: 'center',
      justifyContent: 'space-between',
      gap: 16,
      transition: 'border-color var(--transition-fast)',
    }}
    onMouseEnter={(e) => { e.currentTarget.style.borderColor = 'var(--border-strong)'; }}
    onMouseLeave={(e) => { e.currentTarget.style.borderColor = 'var(--border-default)'; }}
    >
      {/* Left: icon + name + status */}
      <div style={{ display: 'flex', alignItems: 'center', gap: 14 }}>
        {/* Icon */}
        <div style={{
          width: 40, height: 40,
          borderRadius: 'var(--radius-md)',
          backgroundColor: 'var(--bg-tertiary)',
          border: '1px solid var(--border-default)',
          display: 'flex', alignItems: 'center', justifyContent: 'center',
          color: 'var(--text-secondary)',
          flexShrink: 0,
        }}>
          <ProviderIcon provider={provider} />
        </div>

        {/* Name + status */}
        <div>
          <div style={{
            fontSize: 'var(--text-sm)',
            fontWeight: 'var(--font-semibold)',
            color: 'var(--text-primary)',
            marginBottom: 4,
          }}>
            {PROVIDER_LABELS[provider]}
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
            {/* Status dot */}
            <div style={{
              width: 6, height: 6, borderRadius: '50%',
              backgroundColor: stateColor,
              flexShrink: 0,
            }} />
            <span style={{
              fontSize: '0.7rem',
              fontWeight: 'var(--font-semibold)',
              letterSpacing: '0.04em',
              textTransform: 'uppercase' as const,
              color: stateColor,
            }}>
              {label}
            </span>
          </div>
          <p style={{ margin: '5px 0 0', maxWidth: 420, fontSize: 'var(--text-xs)', lineHeight: 1.4, color: 'var(--text-secondary)' }}>
            {readiness.detail}
          </p>
        </div>
      </div>

      {/* Right: action button */}
      <button
        onClick={onManage}
        style={{
          height: 32,
          padding: '0 14px',
          borderRadius: 'var(--radius-md)',
          border: isConfigured ? '1px solid var(--border-default)' : 'none',
          backgroundColor: isConfigured ? 'transparent' : 'var(--accent)',
          color: isConfigured ? 'var(--text-secondary)' : 'var(--text-on-accent)',
          fontSize: 'var(--text-xs)',
          fontWeight: 'var(--font-medium)',
          cursor: 'pointer',
          transition: 'all var(--transition-fast)',
          whiteSpace: 'nowrap' as const,
          flexShrink: 0,
        }}
        onMouseEnter={(e) => {
          if (isConfigured) {
            e.currentTarget.style.backgroundColor = 'var(--bg-overlay)';
            e.currentTarget.style.color = 'var(--text-primary)';
          } else {
            e.currentTarget.style.filter = 'brightness(1.1)';
          }
        }}
        onMouseLeave={(e) => {
          if (isConfigured) {
            e.currentTarget.style.backgroundColor = 'transparent';
            e.currentTarget.style.color = 'var(--text-secondary)';
          } else {
            e.currentTarget.style.filter = 'none';
          }
        }}
      >
        {isConfigured ? 'Manage' : 'Setup'}
      </button>
    </div>
  );
}
