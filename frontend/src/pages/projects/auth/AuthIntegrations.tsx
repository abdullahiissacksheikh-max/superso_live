import { useState, useEffect, useCallback } from 'react';
import { useParams } from 'react-router-dom';
import { authIntegrationService } from '../../../services/auth-module.service';
import type {
  AuthIntegration,
  IntegrationProvider,
  UpsertResendPayload,
  UpsertAfricasTalkingPayload,
  UpsertHormuudPayload,
  UpsertGoogleIntegrationPayload,
  UpsertFacebookIntegrationPayload,
} from '../../../types/auth-module.types';
import ResendIntegrationModal from '../../../components/auth/ResendIntegrationModal';
import AfricasTalkingIntegrationModal from '../../../components/auth/AfricasTalkingIntegrationModal';
import HormuudIntegrationModal from '../../../components/auth/HormuudIntegrationModal';
import GoogleIntegrationModal from '../../../components/auth/GoogleIntegrationModal';
import FacebookIntegrationModal from '../../../components/auth/FacebookIntegrationModal';

type ActiveModal = IntegrationProvider | null;

export default function AuthIntegrations() {
  const { id: projectId } = useParams<{ id: string }>();

  const [integrations, setIntegrations] = useState<AuthIntegration[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [activeModal, setActiveModal] = useState<ActiveModal>(null);

  // Initial data load — shows a full-page skeleton while in flight.
  const fetchIntegrations = useCallback(() => {
    if (!projectId) return;
    setLoading(true);
    authIntegrationService.list(projectId)
      .then(setIntegrations)
      .catch((e) => setError(e instanceof Error ? e.message : 'Failed to load integrations'))
      .finally(() => setLoading(false));
  }, [projectId]);

  useEffect(() => { fetchIntegrations(); }, [fetchIntegrations]);

  // refreshIntegrations is used after a save. It does NOT touch the loading flag so
  // the page stays visible while the data refreshes. Callers must await it — this
  // prevents the modal from closing before the updated list is in state, which would
  // otherwise cause a race where a fast re-open shows stale placeholder data.
  async function refreshIntegrations(): Promise<void> {
    if (!projectId) return;
    const updated = await authIntegrationService.list(projectId!);
    setIntegrations(updated);
  }

  function getIntegration(provider: IntegrationProvider): AuthIntegration | null {
    return integrations.find((i) => i.provider === provider) ?? null;
  }

  async function handleUpsertResend(payload: UpsertResendPayload) {
    await authIntegrationService.upsertResend(projectId!, payload);
    await refreshIntegrations();
  }

  async function handleUpsertAfricasTalking(payload: UpsertAfricasTalkingPayload) {
    await authIntegrationService.upsertAfricasTalking(projectId!, payload);
    await refreshIntegrations();
  }

  async function handleUpsertHormuud(payload: UpsertHormuudPayload) {
    await authIntegrationService.upsertHormuud(projectId!, payload);
    await refreshIntegrations();
  }

  async function handleUpsertGoogle(payload: UpsertGoogleIntegrationPayload) {
    await authIntegrationService.upsertGoogle(projectId!, payload);
    await refreshIntegrations();
  }

  async function handleUpsertFacebook(payload: UpsertFacebookIntegrationPayload) {
    await authIntegrationService.upsertFacebook(projectId!, payload);
    await refreshIntegrations();
  }

  if (loading) return <PageShell><LoadingSkeleton /></PageShell>;
  if (error) return <PageShell><ErrorMsg message={error} /></PageShell>;

  return (
    <PageShell>
      {/* Header */}
      <div style={{ marginBottom: 32 }}>
        <h1 style={{ margin: 0, fontSize: 'var(--text-lg)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
          Integrations
        </h1>
        <p style={{ margin: '6px 0 0', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
          Configure third-party services. Credentials are encrypted at rest and never exposed to clients.
        </p>
      </div>

      {/* Email Services */}
      <Section label="Email Services">
        <IntegrationCard
          label="Resend"
          description="Transactional email delivery for verification, password reset, and OTP emails."
          integration={getIntegration('resend')}
          icon={<ResendIcon />}
          onConfigure={() => setActiveModal('resend')}
        />
      </Section>

      {/* SMS Services */}
      <Section label="SMS Services">
        <IntegrationCard
          label="Africa's Talking"
          description="SMS delivery for OTP and phone verification across Africa."
          integration={getIntegration('africastalking')}
          icon={<SmsIcon />}
          onConfigure={() => setActiveModal('africastalking')}
        />
        <IntegrationCard
          label="Hormuud SMS"
          description="Somali telecom SMS gateway for OTP, payment alerts, security alerts, and general notifications."
          integration={getIntegration('hormuud')}
          icon={<SmsIcon />}
          onConfigure={() => setActiveModal('hormuud')}
        />
      </Section>

      {/* OAuth Providers */}
      <Section label="OAuth Providers">
        <IntegrationCard
          label="Google"
          description="OAuth 2.0 integration for Google Sign-In."
          integration={getIntegration('google')}
          icon={<GoogleIcon />}
          onConfigure={() => setActiveModal('google')}
        />
        <IntegrationCard
          label="Facebook"
          description="OAuth integration for Facebook Login."
          integration={getIntegration('facebook')}
          icon={<FacebookIcon />}
          onConfigure={() => setActiveModal('facebook')}
        />
      </Section>

      {/* Modals */}
      {activeModal === 'resend' && (
        <ResendIntegrationModal
          integration={getIntegration('resend')}
          onClose={() => setActiveModal(null)}
          onSave={handleUpsertResend}
        />
      )}
      {activeModal === 'africastalking' && (
        <AfricasTalkingIntegrationModal
          integration={getIntegration('africastalking')}
          onClose={() => setActiveModal(null)}
          onSave={handleUpsertAfricasTalking}
        />
      )}
      {activeModal === 'hormuud' && (
        <HormuudIntegrationModal
          integration={getIntegration('hormuud')}
          onClose={() => setActiveModal(null)}
          onSave={handleUpsertHormuud}
        />
      )}
      {activeModal === 'google' && (
        <GoogleIntegrationModal
          integration={getIntegration('google')}
          onClose={() => setActiveModal(null)}
          onSave={handleUpsertGoogle}
        />
      )}
      {activeModal === 'facebook' && (
        <FacebookIntegrationModal
          integration={getIntegration('facebook')}
          onClose={() => setActiveModal(null)}
          onSave={handleUpsertFacebook}
        />
      )}
    </PageShell>
  );
}

// ── Sub-components ────────────────────────────────────────────────────────────

function Section({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div style={{ marginBottom: 36 }}>
      <div style={{
        fontSize: '0.65rem', fontWeight: 'var(--font-semibold)',
        letterSpacing: '0.06em', textTransform: 'uppercase' as const,
        color: 'var(--text-tertiary)', marginBottom: 12,
      }}>
        {label}
      </div>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 10, maxWidth: 680 }}>
        {children}
      </div>
    </div>
  );
}

// The backend always returns a placeholder for unconfigured integrations with
// id = uuid.Nil ("00000000-0000-0000-0000-000000000000"). We must check the id,
// not null, to correctly detect whether an integration has been saved.
const NIL_UUID = '00000000-0000-0000-0000-000000000000';

function IntegrationCard({ label, description, integration, icon, onConfigure }: {
  label: string;
  description: string;
  integration: AuthIntegration | null;
  icon: React.ReactNode;
  onConfigure: () => void;
}) {
  const isConfigured = integration !== null && integration.id !== NIL_UUID;
  const isEnabled = integration?.enabled ?? false;

  function statusLabel() {
    if (!isConfigured) return { text: 'Not Configured', color: 'var(--text-tertiary)' };
    if (!isEnabled)    return { text: 'Disabled', color: '#d97706' };
    return                    { text: 'Active', color: '#16a34a' };
  }

  const status = statusLabel();

  return (
    <div
      style={{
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
      {/* Left: icon + info */}
      <div style={{ display: 'flex', alignItems: 'center', gap: 14 }}>
        <div style={{
          width: 44, height: 44, borderRadius: 'var(--radius-md)',
          backgroundColor: 'var(--bg-tertiary)', border: '1px solid var(--border-default)',
          display: 'flex', alignItems: 'center', justifyContent: 'center',
          flexShrink: 0, color: 'var(--text-secondary)',
        }}>
          {icon}
        </div>
        <div>
          <div style={{ fontSize: 'var(--text-sm)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)', marginBottom: 2 }}>
            {label}
          </div>
          <div style={{ fontSize: 'var(--text-xs)', color: 'var(--text-secondary)', marginBottom: 4 }}>
            {description}
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
            <div style={{ width: 6, height: 6, borderRadius: '50%', backgroundColor: status.color }} />
            <span style={{ fontSize: '0.65rem', fontWeight: 'var(--font-semibold)', letterSpacing: '0.04em', textTransform: 'uppercase' as const, color: status.color }}>
              {status.text}
            </span>
          </div>
        </div>
      </div>

      {/* Right: actions */}
      <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexShrink: 0 }}>
        <button
          onClick={onConfigure}
          style={{
            height: 32, padding: '0 14px', borderRadius: 'var(--radius-md)',
            border: isConfigured ? '1px solid var(--border-default)' : 'none',
            backgroundColor: isConfigured ? 'transparent' : 'var(--accent)',
            color: isConfigured ? 'var(--text-secondary)' : 'var(--text-on-accent)',
            fontSize: 'var(--text-xs)', fontWeight: 'var(--font-medium)', cursor: 'pointer',
          }}
        >
          {isConfigured ? 'Configure' : 'Set Up'}
        </button>
      </div>
    </div>
  );
}

// ── Icons ─────────────────────────────────────────────────────────────────────

function ResendIcon() {
  return (
    <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <rect x="2" y="4" width="20" height="16" rx="2" />
      <path d="m22 7-8.97 5.7a1.94 1.94 0 0 1-2.06 0L2 7" />
    </svg>
  );
}

function SmsIcon() {
  return (
    <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round">
      <path d="M22 16.92v3a2 2 0 0 1-2.18 2 19.79 19.79 0 0 1-8.63-3.07A19.5 19.5 0 0 1 4.36 12a19.79 19.79 0 0 1-3.07-8.67A2 2 0 0 1 3.11 1h3a2 2 0 0 1 2 1.72 12.84 12.84 0 0 0 .7 2.81 2 2 0 0 1-.45 2.11L7.91 8.4a16 16 0 0 0 5.79 5.79l1.76-1.35a2 2 0 0 1 2.11-.45 12.84 12.84 0 0 0 2.81.7A2 2 0 0 1 22 14.92z" />
    </svg>
  );
}

function GoogleIcon() {
  return (
    <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor">
      <path d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92c-.26 1.37-1.04 2.53-2.21 3.31v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.09z" fill="#4285F4"/>
      <path d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z" fill="#34A853"/>
      <path d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z" fill="#FBBC05"/>
      <path d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z" fill="#EA4335"/>
    </svg>
  );
}

function FacebookIcon() {
  return (
    <svg width="20" height="20" viewBox="0 0 24 24" fill="#1877F2">
      <path d="M24 12.073c0-6.627-5.373-12-12-12s-12 5.373-12 12c0 5.99 4.388 10.954 10.125 11.854v-8.385H7.078v-3.47h3.047V9.43c0-3.007 1.792-4.669 4.533-4.669 1.312 0 2.686.235 2.686.235v2.953H15.83c-1.491 0-1.956.925-1.956 1.874v2.25h3.328l-.532 3.47h-2.796v8.385C19.612 23.027 24 18.062 24 12.073z"/>
    </svg>
  );
}

// ── Utilities ─────────────────────────────────────────────────────────────────

function PageShell({ children }: { children: React.ReactNode }) {
  return <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)', maxWidth: 900 }}>{children}</div>;
}

function LoadingSkeleton() {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
      {[1, 2, 3, 4].map((i) => (
        <div key={i} style={{
          height: 80, borderRadius: 'var(--radius-lg)',
          backgroundColor: 'var(--bg-secondary)', border: '1px solid var(--border-default)',
          animation: 'pulse 1.5s ease-in-out infinite',
        }} />
      ))}
      <style>{`@keyframes pulse{0%,100%{opacity:1}50%{opacity:.5}}`}</style>
    </div>
  );
}

function ErrorMsg({ message }: { message: string }) {
  return (
    <div style={{ padding: '12px 16px', borderRadius: 'var(--radius-md)', backgroundColor: 'rgba(220,38,38,0.08)', border: '1px solid rgba(220,38,38,0.2)', fontSize: 'var(--text-sm)', color: 'var(--error)' }}>
      {message}
    </div>
  );
}
