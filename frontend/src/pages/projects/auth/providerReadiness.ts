import type { AuthIntegration, AuthProvider, ProviderType } from '../../../types/auth-module.types';

const NIL_UUID = '00000000-0000-0000-0000-000000000000';

export interface ProviderReadiness {
  label: string;
  detail: string;
  color: string;
}

// Provider and integration `active` flags are configuration state, not proof of
// a successful delivery or OAuth flow. Keep those distinctions visible.
export function providerReadiness(
  type: ProviderType,
  provider: AuthProvider | null,
  integrations: AuthIntegration[],
): ProviderReadiness {
  if (!provider || provider.id === NIL_UUID) {
    return { label: 'Not configured', detail: 'No provider policy has been saved.', color: 'var(--text-tertiary)' };
  }
  if (!provider.is_enabled) {
    return { label: 'Disabled', detail: 'New sign-ins through this method are disabled.', color: '#d97706' };
  }
  if (type === 'email') {
    if (provider.config['allow_login'] === false) {
      return { label: 'Login disabled', detail: 'Email sign-in is off in this provider policy.', color: '#d97706' };
    }
    const delivery = integrations.find(i => i.id === provider.integration_id && i.provider === 'resend' && i.enabled);
    return delivery
      ? { label: 'Enabled', detail: 'Email sign-in is enabled. Delivery is configured but has not been health checked here.', color: '#16a34a' }
      : { label: 'Enabled · no delivery', detail: 'Password sign-in is enabled; verification and recovery email need an enabled Resend integration.', color: '#d97706' };
  }
  if (type === 'google' || type === 'facebook') {
    const oauth = integrations.find(i => i.provider === type && i.enabled && i.status === 'active');
    if (!oauth) {
      return { label: 'Needs integration', detail: 'Sign-in needs an enabled integration with client credentials.', color: '#d97706' };
    }
    const urls = provider.config['redirect_urls'];
    if (!Array.isArray(urls) || urls.length === 0) {
      return { label: 'Needs return URL', detail: 'Add at least one allowed return URL in the provider settings.', color: '#d97706' };
    }
    return { label: 'Configured · untested', detail: 'Sign-in is configured here. The server also needs OAUTH_CALLBACK_BASE_URL, and it has not been tested against the real provider.', color: '#16a34a' };
  }
  const sms = integrations.find(i => i.id === provider.integration_id && i.enabled);
  if (!sms) {
    return { label: 'Needs integration', detail: 'Phone OTP needs an enabled SMS integration selected in provider settings.', color: '#d97706' };
  }
  if (sms.provider === 'hormuud') {
    return { label: 'Enabled · delivery unverified', detail: 'Hormuud sends also need a credit account, an active package and a tariff in SMS controls. Delivery has not been verified here.', color: '#16a34a' };
  }
  if (sms.provider !== 'africastalking') {
    return { label: 'Needs integration', detail: 'The selected integration is not an SMS transport.', color: '#d97706' };
  }
  return { label: 'Enabled', detail: "Africa's Talking is configured. This screen does not verify live SMS delivery.", color: '#16a34a' };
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
