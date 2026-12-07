import type { AuthIntegration, IntegrationProvider, IntegrationVerification } from '../../types/auth-module.types';

// The backend returns a placeholder with the nil UUID for unconfigured integrations.
export const NIL_UUID = '00000000-0000-0000-0000-000000000000';

export type IntegrationStatusTone = 'neutral' | 'warning' | 'success' | 'danger';

export function integrationVerification(integration: AuthIntegration | null): { state: IntegrationVerification | null; at: Date | null } {
  const cfg = (integration?.config ?? {}) as Record<string, unknown>;
  const raw = cfg['verification'];
  const state = raw === 'verified' || raw === 'authentication_failed' || raw === 'gateway_unreachable' || raw === 'unverifiable_basic_auth' ? raw : null;
  const at = typeof cfg['verified_at'] === 'string' ? new Date(cfg['verified_at']) : null;
  return { state, at: at && !Number.isNaN(at.getTime()) ? at : null };
}

export const VERIFICATION_TEXT: Record<IntegrationVerification, string> = {
  verified: 'Credentials verified with Hormuud. No SMS was sent.',
  authentication_failed: 'Hormuud rejected these credentials.',
  gateway_unreachable: 'The Hormuud gateway could not be reached, so the credentials could not be checked.',
  unverifiable_basic_auth: 'Basic auth credentials cannot be checked without sending an SMS. Use Bearer token to verify them.',
};

/**
 * Card status. Credential checks are reported separately from delivery:
 * nothing here ever claims that messages are delivered.
 */
export function integrationStatus(provider: IntegrationProvider, integration: AuthIntegration | null): { text: string; tone: IntegrationStatusTone } {
  if (!integration || integration.id === NIL_UUID) return { text: 'Not configured', tone: 'neutral' };
  const { state } = integrationVerification(integration);
  if (state === 'authentication_failed' || state === 'gateway_unreachable') return { text: 'Credentials failed', tone: 'danger' };
  if (!integration.enabled) {
    return state === 'verified' ? { text: 'Saved (disabled) · credentials verified', tone: 'warning' } : { text: 'Saved (disabled)', tone: 'warning' };
  }
  if (state === 'verified') return { text: 'Credentials verified · delivery unverified', tone: 'success' };
  if (state === 'unverifiable_basic_auth') return { text: 'Enabled · credentials unverified', tone: 'warning' };
  if (provider === 'google' || provider === 'facebook') return { text: 'Enabled · sign-in unverified', tone: 'success' };
  return { text: 'Enabled · delivery unverified', tone: 'success' };
}
