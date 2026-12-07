import { useState, useEffect, useCallback } from 'react';
import { useParams } from 'react-router-dom';
import ProviderCard from '../../../components/auth/ProviderCard';
import EmailProviderModal from '../../../components/auth/EmailProviderModal';
import GoogleProviderModal from '../../../components/auth/GoogleProviderModal';
import FacebookProviderModal from '../../../components/auth/FacebookProviderModal';
import PhoneProviderModal from '../../../components/auth/PhoneProviderModal';
import { authProviderService, authIntegrationService, authTemplateService } from '../../../services/auth-module.service';
import type {
  AuthIntegration,
  AuthProvider,
  AuthTemplate,
  ProviderType,
  UpsertEmailProviderPayload,
  UpsertGoogleProviderPayload,
  UpsertFacebookProviderPayload,
  UpsertPhoneProviderPayload,
} from '../../../types/auth-module.types';
import { PROVIDER_ORDER } from '../../../types/auth-module.types';
import { providerReadiness, wouldDisableLastMethod } from './providerReadiness';

export default function AuthProviders() {
  const { id: projectId } = useParams<{ id: string }>();

  const [providers, setProviders] = useState<AuthProvider[]>([]);
  const [integrations, setIntegrations] = useState<AuthIntegration[]>([]);
  const [otpTemplate, setOtpTemplate] = useState<AuthTemplate | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [activeModal, setActiveModal] = useState<ProviderType | null>(null);

  // Initial data load — shows a full-page skeleton while in flight.
  const fetchAll = useCallback(() => {
    if (!projectId) return;
    setLoading(true);
    Promise.all([
      authProviderService.list(projectId),
      authIntegrationService.list(projectId),
      // Templates only refine the phone status; their failure must not hide the page.
      authTemplateService.list(projectId).catch(() => [] as AuthTemplate[]),
    ])
      .then(([p, i, t]) => { setProviders(p); setIntegrations(i); setOtpTemplate(t.find((x) => x.type === 'otp_sms') ?? null); })
      .catch((e) => setError(e instanceof Error ? e.message : 'Failed to load'))
      .finally(() => setLoading(false));
  }, [projectId]);

  useEffect(() => { fetchAll(); }, [fetchAll]);

  // refreshAll is used after a save. It does NOT touch the loading flag so the
  // page stays visible. Must be awaited by callers to prevent modal from closing
  // before updated data is in state (avoids race-condition stale-data on re-open).
  async function refreshAll(): Promise<void> {
    if (!projectId) return;
    const [p, i, t] = await Promise.all([
      authProviderService.list(projectId!),
      authIntegrationService.list(projectId!),
      authTemplateService.list(projectId!).catch(() => [] as AuthTemplate[]),
    ]);
    setProviders(p);
    setIntegrations(i);
    setOtpTemplate(t.find((x) => x.type === 'otp_sms') ?? null);
  }

  function getProvider(type: ProviderType): AuthProvider | null {
    return providers.find((p) => p.provider === type) ?? null;
  }

  function getIntegrationsByProvider(...providers: Array<'resend' | 'africastalking' | 'hormuud' | 'google' | 'facebook'>): AuthIntegration[] {
    const set = new Set(providers);
    return integrations.filter((i) => set.has(i.provider));
  }

  function confirmLastMethod(type: ProviderType, isEnabled: boolean, allowEmailLogin = true): boolean {
    if (!wouldDisableLastMethod(type, isEnabled, providers, allowEmailLogin)) return true;
    return window.confirm('This is the last enabled login method for this project. New users may be unable to sign in. Existing sessions remain active. Continue?');
  }

  async function handleUpsertEmail(payload: UpsertEmailProviderPayload) {
    const lockout = wouldDisableLastMethod('email', payload.is_enabled, providers, payload.allow_login);
    if (lockout && !confirmLastMethod('email', payload.is_enabled, payload.allow_login)) throw new Error('No changes saved.');
    await authProviderService.upsertEmail(projectId!, { ...payload, confirm_lockout: lockout });
    await refreshAll();
  }

  async function handleUpsertGoogle(payload: UpsertGoogleProviderPayload) {
    const lockout = wouldDisableLastMethod('google', payload.is_enabled, providers);
    if (lockout && !confirmLastMethod('google', payload.is_enabled)) throw new Error('No changes saved.');
    await authProviderService.upsertGoogle(projectId!, { ...payload, confirm_lockout: lockout });
    await refreshAll();
  }

  async function handleUpsertFacebook(payload: UpsertFacebookProviderPayload) {
    const lockout = wouldDisableLastMethod('facebook', payload.is_enabled, providers);
    if (lockout && !confirmLastMethod('facebook', payload.is_enabled)) throw new Error('No changes saved.');
    await authProviderService.upsertFacebook(projectId!, { ...payload, confirm_lockout: lockout });
    await refreshAll();
  }

  async function handleUpsertPhone(payload: UpsertPhoneProviderPayload) {
    const lockout = wouldDisableLastMethod('phone', payload.is_enabled, providers);
    if (lockout && !confirmLastMethod('phone', payload.is_enabled)) throw new Error('No changes saved.');
    await authProviderService.upsertPhone(projectId!, { ...payload, confirm_lockout: lockout });
    await refreshAll();
  }

  if (loading) return <PageShell><LoadingSkeleton /></PageShell>;
  if (error) return <PageShell><ErrorMsg message={error} /></PageShell>;

  return (
    <PageShell>
      {/* Header */}
      <div style={{ marginBottom: 24 }}>
        <h1 style={{ margin: 0, fontSize: 'var(--text-lg)', fontWeight: 'var(--font-semibold)', color: 'var(--text-primary)' }}>
          Providers
        </h1>
        <p style={{ margin: '6px 0 0', fontSize: 'var(--text-sm)', color: 'var(--text-secondary)' }}>
          Configure authentication methods. Existing sessions are not revoked when a method is disabled.
        </p>
      </div>

      {/* Provider cards */}
      <div style={{ display: 'flex', flexDirection: 'column', gap: 12, maxWidth: 640 }}>
        {PROVIDER_ORDER.map((type) => (
          <ProviderCard
            key={type}
            provider={type}
            data={getProvider(type)}
            readiness={providerReadiness(type, getProvider(type), integrations, otpTemplate)}
            onManage={() => setActiveModal(type)}
          />
        ))}
      </div>

      {/* Modals */}
      {activeModal === 'email' && (
        <EmailProviderModal
          provider={getProvider('email')}
          integrations={getIntegrationsByProvider('resend')}
          onClose={() => setActiveModal(null)}
          onSave={handleUpsertEmail}
        />
      )}
      {activeModal === 'google' && (
        <GoogleProviderModal
          provider={getProvider('google')}
          integrations={getIntegrationsByProvider('google')}
          onClose={() => setActiveModal(null)}
          onSave={handleUpsertGoogle}
        />
      )}
      {activeModal === 'facebook' && (
        <FacebookProviderModal
          provider={getProvider('facebook')}
          integrations={getIntegrationsByProvider('facebook')}
          onClose={() => setActiveModal(null)}
          onSave={handleUpsertFacebook}
        />
      )}
      {activeModal === 'phone' && (
        <PhoneProviderModal
          provider={getProvider('phone')}
          integrations={getIntegrationsByProvider('africastalking', 'hormuud')}
          onClose={() => setActiveModal(null)}
          onSave={handleUpsertPhone}
        />
      )}
    </PageShell>
  );
}

function PageShell({ children }: { children: React.ReactNode }) {
  return (
    <div style={{ padding: 'clamp(16px, 3vw, 28px) clamp(16px, 3.5vw, 32px)', maxWidth: 900 }}>
      {children}
    </div>
  );
}

function LoadingSkeleton() {
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
      {[1, 2, 3, 4].map((i) => (
        <div key={i} style={{
          height: 76, borderRadius: 'var(--radius-lg)',
          backgroundColor: 'var(--bg-secondary)',
          border: '1px solid var(--border-default)',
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
