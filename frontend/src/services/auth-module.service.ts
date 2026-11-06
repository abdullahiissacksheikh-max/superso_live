import api from './api';
import type {
  AuthIntegration,
  AuthProvider,
  AuthUser,
  AuthUserListResponse,
  AuthTemplate,
  AuthSettings,
  AuthUsage,
  AuthUserFilters,
  CreateUserPayload,
  UpsertResendPayload,
  UpsertAfricasTalkingPayload,
  UpsertHormuudPayload,
  UpsertGoogleIntegrationPayload,
  UpsertFacebookIntegrationPayload,
  UpsertEmailProviderPayload,
  UpsertGoogleProviderPayload,
  UpsertFacebookProviderPayload,
  UpsertPhoneProviderPayload,
  UpsertTemplatePayload,
  UpdateSettingsPayload,
  TemplateType,
  IntegrationProvider,
  UserSession,
  UserDevice,
  UserActivityResponse,
  SecurityPolicy,
  UserSecurityOverride,
  UpsertUserSecurityOverridePayload,
} from '../types/auth-module.types';

// ── Helper ────────────────────────────────────────────────────────────────────

function base(projectId: string) {
  return `/projects/${projectId}/auth`;
}

// ── Integration service ───────────────────────────────────────────────────────

export const authIntegrationService = {
  list(projectId: string): Promise<AuthIntegration[]> {
    return api.get(`${base(projectId)}/integrations`).then((r) => r.data.data.integrations);
  },

  get(projectId: string, provider: IntegrationProvider): Promise<AuthIntegration> {
    return api.get(`${base(projectId)}/integrations/${provider}`).then((r) => r.data.data);
  },

  upsertResend(projectId: string, payload: UpsertResendPayload): Promise<AuthIntegration> {
    return api.put(`${base(projectId)}/integrations/resend`, payload).then((r) => r.data.data);
  },

  upsertAfricasTalking(projectId: string, payload: UpsertAfricasTalkingPayload): Promise<AuthIntegration> {
    return api.put(`${base(projectId)}/integrations/africastalking`, payload).then((r) => r.data.data);
  },

  upsertGoogle(projectId: string, payload: UpsertGoogleIntegrationPayload): Promise<AuthIntegration> {
    return api.put(`${base(projectId)}/integrations/google`, payload).then((r) => r.data.data);
  },

  upsertFacebook(projectId: string, payload: UpsertFacebookIntegrationPayload): Promise<AuthIntegration> {
    return api.put(`${base(projectId)}/integrations/facebook`, payload).then((r) => r.data.data);
  },

  upsertHormuud(projectId: string, payload: UpsertHormuudPayload): Promise<AuthIntegration> {
    return api.put(`${base(projectId)}/integrations/hormuud`, payload).then((r) => r.data.data);
  },

  delete(projectId: string, id: string): Promise<void> {
    return api.delete(`${base(projectId)}/integrations/${id}`);
  },
};

// ── Provider service ──────────────────────────────────────────────────────────

export const authProviderService = {
  list(projectId: string): Promise<AuthProvider[]> {
    return api.get(`${base(projectId)}/providers`).then((r) => r.data.data);
  },

  get(projectId: string, provider: string): Promise<AuthProvider> {
    return api.get(`${base(projectId)}/providers/${provider}`).then((r) => r.data.data);
  },

  upsertEmail(projectId: string, payload: UpsertEmailProviderPayload): Promise<AuthProvider> {
    return api.put(`${base(projectId)}/providers/email`, payload).then((r) => r.data.data);
  },

  upsertGoogle(projectId: string, payload: UpsertGoogleProviderPayload): Promise<AuthProvider> {
    return api.put(`${base(projectId)}/providers/google`, payload).then((r) => r.data.data);
  },

  upsertFacebook(projectId: string, payload: UpsertFacebookProviderPayload): Promise<AuthProvider> {
    return api.put(`${base(projectId)}/providers/facebook`, payload).then((r) => r.data.data);
  },

  upsertPhone(projectId: string, payload: UpsertPhoneProviderPayload): Promise<AuthProvider> {
    return api.put(`${base(projectId)}/providers/phone`, payload).then((r) => r.data.data);
  },
};

// ── User service ──────────────────────────────────────────────────────────────

export const authUserService = {
  create(projectId: string, payload: CreateUserPayload): Promise<AuthUser> {
    return api.post(`${base(projectId)}/users`, payload).then((r) => r.data.data);
  },

  list(projectId: string, filters: Partial<AuthUserFilters>): Promise<AuthUserListResponse> {
    const params = new URLSearchParams();
    if (filters.search)   params.set('q', filters.search);
    if (filters.provider) params.set('provider', filters.provider);
    if (filters.status)   params.set('status', filters.status);
    if (filters.sort)     params.set('sort', filters.sort);
    if (filters.page)     params.set('page', String(filters.page));
    if (filters.limit)    params.set('limit', String(filters.limit));
    return api.get(`${base(projectId)}/users?${params}`).then((r) => r.data.data);
  },

  get(projectId: string, userId: string): Promise<AuthUser> {
    return api.get(`${base(projectId)}/users/${userId}`).then((r) => r.data.data);
  },

  disable(projectId: string, userId: string): Promise<AuthUser> {
    return api.post(`${base(projectId)}/users/${userId}/disable`).then((r) => r.data.data);
  },

  enable(projectId: string, userId: string): Promise<AuthUser> {
    return api.post(`${base(projectId)}/users/${userId}/enable`).then((r) => r.data.data);
  },

  resetPassword(projectId: string, userId: string, newPassword: string): Promise<void> {
    return api.post(`${base(projectId)}/users/${userId}/reset-password`, { new_password: newPassword });
  },

  delete(projectId: string, userId: string): Promise<void> {
    return api.delete(`${base(projectId)}/users/${userId}`);
  },

  getSessions(projectId: string, userId: string): Promise<UserSession[]> {
    return api.get(`${base(projectId)}/users/${userId}/sessions`).then((r) => r.data.data ?? []);
  },

  revokeSession(projectId: string, userId: string, sessionId: string): Promise<void> {
    return api.delete(`${base(projectId)}/users/${userId}/sessions/${sessionId}`);
  },

  getDevices(projectId: string, userId: string): Promise<UserDevice[]> {
    return api.get(`${base(projectId)}/users/${userId}/devices`).then((r) => r.data.data ?? []);
  },

  trustDevice(projectId: string, userId: string, deviceId: string): Promise<void> {
    return api.post(`${base(projectId)}/users/${userId}/devices/${deviceId}/trust`);
  },

  untrustDevice(projectId: string, userId: string, deviceId: string): Promise<void> {
    return api.delete(`${base(projectId)}/users/${userId}/devices/${deviceId}/trust`);
  },

  getActivity(projectId: string, userId: string, limit = 50, offset = 0): Promise<UserActivityResponse> {
    return api
      .get(`${base(projectId)}/users/${userId}/activity?limit=${limit}&offset=${offset}`)
      .then((r) => r.data.data);
  },
};

// ── Template service ──────────────────────────────────────────────────────────

export const authTemplateService = {
  list(projectId: string): Promise<AuthTemplate[]> {
    return api.get(`${base(projectId)}/templates`).then((r) => r.data.data);
  },

  get(projectId: string, type: TemplateType): Promise<AuthTemplate> {
    return api.get(`${base(projectId)}/templates/${type}`).then((r) => r.data.data);
  },

  upsert(projectId: string, type: TemplateType, payload: UpsertTemplatePayload): Promise<AuthTemplate> {
    return api.put(`${base(projectId)}/templates/${type}`, payload).then((r) => r.data.data);
  },
};

// ── Settings service ──────────────────────────────────────────────────────────

export const authSettingsService = {
  get(projectId: string): Promise<AuthSettings> {
    return api.get(`${base(projectId)}/settings`).then((r) => r.data.data);
  },

  update(projectId: string, payload: UpdateSettingsPayload): Promise<AuthSettings> {
    return api.put(`${base(projectId)}/settings`, payload).then((r) => r.data.data);
  },
};

// ── Usage service ─────────────────────────────────────────────────────────────

export const authUsageService = {
  get(projectId: string): Promise<AuthUsage> {
    return api.get(`${base(projectId)}/usage`).then((r) => r.data.data);
  },
};

// ── Security Policy service ───────────────────────────────────────────────────

export const authSecurityPolicyService = {
  get(projectId: string): Promise<SecurityPolicy> {
    return api.get(`${base(projectId)}/settings/security`).then((r) => r.data.data);
  },

  update(projectId: string, payload: Partial<SecurityPolicy>): Promise<SecurityPolicy> {
    return api.put(`${base(projectId)}/settings/security`, payload).then((r) => r.data.data);
  },
};

// ── User Security Override service ────────────────────────────────────────────

export const authUserSecurityService = {
  get(projectId: string, userId: string): Promise<UserSecurityOverride | null> {
    return api.get(`${base(projectId)}/users/${userId}/security`).then((r) => r.data.data ?? null);
  },

  upsert(projectId: string, userId: string, payload: UpsertUserSecurityOverridePayload): Promise<UserSecurityOverride> {
    return api.put(`${base(projectId)}/users/${userId}/security`, payload).then((r) => r.data.data);
  },

  remove(projectId: string, userId: string): Promise<void> {
    return api.delete(`${base(projectId)}/users/${userId}/security`);
  },
};

// ── OTP Policy service ────────────────────────────────────────────────────────

export const authOTPPolicyService = {
  get(projectId: string): Promise<import('../types/auth-module.types').OTPPolicy> {
    return api.get(`${base(projectId)}/settings/otp`).then((r) => r.data.data);
  },

  update(projectId: string, payload: Partial<import('../types/auth-module.types').OTPPolicy>): Promise<import('../types/auth-module.types').OTPPolicy> {
    return api.put(`${base(projectId)}/settings/otp`, payload).then((r) => r.data.data);
  },
};

// ── Notification Policy service ───────────────────────────────────────────────

export const authNotificationPolicyService = {
  listAll(projectId: string): Promise<import('../types/auth-module.types').NotificationPolicy[]> {
    return api.get(`${base(projectId)}/settings/notifications`).then((r) => r.data.data);
  },

  getByEvent(projectId: string, eventType: string): Promise<import('../types/auth-module.types').NotificationPolicy> {
    return api.get(`${base(projectId)}/settings/notifications/${encodeURIComponent(eventType)}`).then((r) => r.data.data);
  },

  update(projectId: string, eventType: string, payload: Partial<import('../types/auth-module.types').NotificationPolicy>): Promise<import('../types/auth-module.types').NotificationPolicy> {
    return api.put(`${base(projectId)}/settings/notifications/${encodeURIComponent(eventType)}`, payload).then((r) => r.data.data);
  },
};

// ── Webhook Admin service ─────────────────────────────────────────────────────

export const authWebhookService = {
  list(projectId: string): Promise<import('../types/auth-module.types').AuthWebhook[]> {
    return api.get(`${base(projectId)}/webhooks`).then((r) => r.data.data);
  },

  get(projectId: string, webhookId: string): Promise<import('../types/auth-module.types').AuthWebhook> {
    return api.get(`${base(projectId)}/webhooks/${webhookId}`).then((r) => r.data.data);
  },

  create(projectId: string, payload: import('../types/auth-module.types').CreateWebhookPayload): Promise<import('../types/auth-module.types').AuthWebhook> {
    return api.post(`${base(projectId)}/webhooks`, payload).then((r) => r.data.data);
  },

  update(projectId: string, webhookId: string, payload: import('../types/auth-module.types').UpdateWebhookPayload): Promise<import('../types/auth-module.types').AuthWebhook> {
    return api.put(`${base(projectId)}/webhooks/${webhookId}`, payload).then((r) => r.data.data);
  },

  remove(projectId: string, webhookId: string): Promise<void> {
    return api.delete(`${base(projectId)}/webhooks/${webhookId}`);
  },

  listDeliveries(projectId: string, webhookId: string, limit = 50): Promise<import('../types/auth-module.types').WebhookDelivery[]> {
    return api.get(`${base(projectId)}/webhooks/${webhookId}/deliveries?limit=${limit}`).then((r) => r.data.data);
  },
};
