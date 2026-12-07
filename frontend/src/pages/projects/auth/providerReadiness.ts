import type { AuthIntegration, AuthProvider, AuthTemplate, ProviderType } from '../../../types/auth-module.types';

const NIL_UUID = '00000000-0000-0000-0000-000000000000';

export interface ProviderReadiness {
  label: string;
  detail: string;
  color: string;
}

export const SMS_PROVIDER_LABEL: Record<string, string> = {
  hormuud: 'Hormuud SMS',
  africastalking: "Africa's Talking",
};

export type OtpSmsRoute =
  | { kind: 'integration'; integration: AuthIntegration; pinned: boolean }
  | { kind: 'template_off' }
  | { kind: 'pinned_unavailable' }
  | { kind: 'none' };

/**
 * Mirrors the server's routing (pkg/event resolveIntegration): an OTP SMS is
 * sent through the integration selected in the OTP SMS template. A selected
 * integration that is disabled or deleted refuses delivery (no fallback).
 * With "Use provider default", the most recently updated enabled SMS
 * integration of the project is used.
 */
export function otpSmsRoute(template: AuthTemplate | null | undefined, integrations: AuthIntegration[]): OtpSmsRoute {
  if (!template || template.id === NIL_UUID || !template.enabled) return { kind: 'template_off' };
  const sms = integrations.filter(i => i.type === 'sms');
  if (template.integration_id) {
    const pinned = sms.find(i => i.id === template.integration_id);
    return pinned && pinned.enabled ? { kind: 'integration', integration: pinned, pinned: true } : { kind: 'pinned_unavailable' };
  }
  const fallback = sms.filter(i => i.enabled).sort((a, b) => Date.parse(b.updated_at) - Date.parse(a.updated_at))[0];
  return fallback ? { kind: 'integration', integration: fallback, pinned: false } : { kind: 'none' };
}

// Configuration status only: "Enabled"/"Configured" never claims a delivered
// message or a completed OAuth sign-in. Genuine configuration gaps stay visible.
export function providerReadiness(
  type: ProviderType,
  provider: AuthProvider | null,
  integrations: AuthIntegration[],
  otpTemplate?: AuthTemplate | null,
): ProviderReadiness {
  const ok = '#16a34a';
  const warn = '#d97706';
  if (!provider || provider.id === NIL_UUID) {
    // Mirrors the server: with no saved policy, email and phone keep the
    // pre-control default (allowed); Google and Facebook are refused.
    return type === 'email' || type === 'phone'
      ? { label: 'Not configured', detail: 'No policy saved yet, so apps can still use this method (default for existing projects). Save it here to control it.', color: 'var(--text-tertiary)' }
      : { label: 'Not configured', detail: 'Sign-in is off until this provider is enabled and configured.', color: 'var(--text-tertiary)' };
  }
  if (!provider.is_enabled) {
    return { label: 'Disabled', detail: 'New sign-ins through this method are disabled.', color: warn };
  }
  if (type === 'email') {
    if (provider.config['allow_login'] === false) {
      return { label: 'Login disabled', detail: 'Email sign-in is off in this provider policy.', color: warn };
    }
    const delivery = integrations.find(i => i.id === provider.integration_id && i.provider === 'resend' && i.enabled);
    return delivery
      ? { label: 'Enabled', detail: 'Email sign-in is enabled. Verification and recovery emails use your Resend integration.', color: ok }
      : { label: 'Needs email integration', detail: 'Password sign-in is enabled; verification and recovery email need an enabled Resend integration.', color: warn };
  }
  if (type === 'google' || type === 'facebook') {
    const oauth = integrations.find(i => i.provider === type && i.enabled && i.status === 'active');
    if (!oauth) {
      return { label: 'Needs integration', detail: 'Sign-in needs an enabled integration with client credentials.', color: warn };
    }
    const urls = provider.config['redirect_urls'];
    if (!Array.isArray(urls) || urls.length === 0) {
      return { label: 'Needs return URL', detail: 'Add at least one allowed return URL in the provider settings.', color: warn };
    }
    return { label: 'Configured', detail: 'Sign-in is configured with your client credentials and allowed return URLs.', color: ok };
  }
  const route = otpSmsRoute(otpTemplate, integrations);
  switch (route.kind) {
    case 'template_off':
      return { label: 'OTP template disabled', detail: 'Enable and save the OTP SMS template in Templates so codes can be sent.', color: warn };
    case 'pinned_unavailable':
      return { label: 'SMS integration unavailable', detail: 'The OTP SMS template uses an integration that is disabled or deleted. Select another one in Templates.', color: warn };
    case 'none':
      return { label: 'Needs SMS integration', detail: 'Phone OTP needs an enabled SMS integration (Hormuud SMS or Africa\'s Talking).', color: warn };
  }
  const name = SMS_PROVIDER_LABEL[route.integration.provider] ?? route.integration.provider;
  const extra = route.integration.provider === 'hormuud' ? ' Prepaid credit and SMS limits apply.' : '';
  return { label: 'Enabled', detail: `Codes are sent with ${name}${route.pinned ? '' : ' (provider default)'}.${extra}`, color: ok };
}

export function wouldDisableLastMethod(
  type: ProviderType,
  nextEnabled: boolean,
  providers: AuthProvider[],
  allowEmailLogin = true,
): boolean {
  const current = providers.find(p => p.provider === type);
  const currentAllowsLogin = current?.is_enabled && (type !== 'email' || current.config['allow_login'] !== false);
  if (!currentAllowsLogin || (nextEnabled && (type !== 'email' || allowEmailLogin))) return false;
  return !providers.some(p => p.provider !== type && p.is_enabled && (p.provider !== 'email' || p.config['allow_login'] !== false));
}
