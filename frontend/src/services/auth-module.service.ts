import api from './api';
import type {
  AuthIntegration,
  AuthProvider,
  AuthUser,
  IdentityField,
  AuthUserListResponse,
  AuthTemplate,
  AuthSettings,
  AuthUsage,
  HormuudCredits,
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
  UsageMetrics,
  UsageMetricsPeriod,
  SmsLimits,
  SmsLimitsPayload,
  SmsCreditAccountList,
  SmsCreditAccountDetail,
  SmsCreditAccount,
  CreateSmsCreditAccountPayload,
  UpdateSmsCreditAccountPayload,
  CreateSmsCreditPackagePayload,
  SmsCreditTariff,
  CreateSmsCreditReconciliationPayload, UpdateUserProfilePayload } from '../types/auth-module.types';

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

  /** Re-checks stored Hormuud credentials against the token endpoint. Sends no SMS. */
  verifyHormuud(projectId: string): Promise<AuthIntegration> {
    return api.post(`${base(projectId)}/integrations/hormuud/verify`).then((r) => r.data.data);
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

  setRole(projectId: string, userId: string, role: string): Promise<AuthUser> {
    return api.patch(`${base(projectId)}/users/${userId}/role`, { role }).then((r) => r.data.data);
  },

  /** Owner profile edit: only changed fields are sent; "" clears an optional field. */
  updateProfile(projectId: string, userId: string, payload: UpdateUserProfilePayload): Promise<AuthUser> {
    return api.patch(`${base(projectId)}/users/${userId}/profile`, payload).then((r) => r.data.data);
  },

  updateMetadata(projectId: string, userId: string, metadata: Record<string, string | number | boolean>): Promise<AuthUser> {
    return api.patch(`${base(projectId)}/users/${userId}/metadata`, { metadata }).then((r) => r.data.data);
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

export const authIdentityFieldService = {
  list(projectId: string): Promise<IdentityField[]> {
    return api.get(`${base(projectId)}/identity/fields`).then((r) => r.data.data);
  },
  replace(projectId: string, fields: IdentityField[]): Promise<IdentityField[]> {
    return api.put(`${base(projectId)}/identity/fields`, { fields }).then((r) => r.data.data);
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
  getCredits(projectId: string): Promise<HormuudCredits> {
    return api.get(`${base(projectId)}/usage/credits`).then((r) => r.data.data);
  },
  getMetrics(projectId: string, period: UsageMetricsPeriod): Promise<UsageMetrics> {
    return api.get(`${base(projectId)}/usage/metrics`, { params: { period } }).then((r) => r.data.data);
  },
};

// ── SMS limits and Hormuud credit ledger (owner-only) ─────────────────────────

export const authSmsService = {
  getLimits(projectId: string): Promise<SmsLimits> {
    return api.get(`${base(projectId)}/sms/limits`).then((r) => r.data.data);
  },
  updateLimits(projectId: string, payload: SmsLimitsPayload): Promise<SmsLimits> {
    return api.put(`${base(projectId)}/sms/limits`, payload).then((r) => r.data.data);
  },
  listCreditAccounts(projectId: string): Promise<SmsCreditAccountList> {
    return api.get(`${base(projectId)}/sms/credit/accounts`).then((r) => r.data.data);
  },
  createCreditAccount(projectId: string, payload: CreateSmsCreditAccountPayload): Promise<SmsCreditAccount> {
    return api.post(`${base(projectId)}/sms/credit/accounts`, payload).then((r) => r.data.data);
  },
  getCreditAccount(projectId: string, accountId: string): Promise<SmsCreditAccountDetail> {
    return api.get(`${base(projectId)}/sms/credit/accounts/${encodeURIComponent(accountId)}`).then((r) => r.data.data);
  },
  updateCreditAccount(projectId: string, accountId: string, payload: UpdateSmsCreditAccountPayload): Promise<SmsCreditAccountDetail> {
    return api.put(`${base(projectId)}/sms/credit/accounts/${encodeURIComponent(accountId)}`, payload).then((r) => r.data.data);
  },
  addPackage(projectId: string, accountId: string, payload: CreateSmsCreditPackagePayload): Promise<SmsCreditAccountDetail> {
    return api.post(`${base(projectId)}/sms/credit/accounts/${encodeURIComponent(accountId)}/packages`, payload).then((r) => r.data.data);
  },
  upsertTariff(projectId: string, accountId: string, payload: SmsCreditTariff): Promise<SmsCreditAccountDetail> {
    return api.put(`${base(projectId)}/sms/credit/accounts/${encodeURIComponent(accountId)}/tariffs`, payload).then((r) => r.data.data);
  },
  addReconciliation(projectId: string, accountId: string, payload: CreateSmsCreditReconciliationPayload): Promise<SmsCreditAccountDetail> {
    return api.post(`${base(projectId)}/sms/credit/accounts/${encodeURIComponent(accountId)}/reconciliations`, payload).then((r) => r.data.data);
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
