// ── Integration types ─────────────────────────────────────────────────────────

export type IntegrationType = 'email' | 'sms' | 'oauth';
export type IntegrationProvider = 'resend' | 'africastalking' | 'hormuud' | 'google' | 'facebook';

export interface AuthIntegration {
  id: string;
  project_id: string;
  type: IntegrationType;
  provider: IntegrationProvider;
  config: Record<string, unknown>; // non-secret fields only; secrets never returned
  enabled: boolean;
  status: 'active' | 'inactive' | 'error';
  created_at: string;
  updated_at: string;
}

// Request payloads — secrets are sent to the server and never returned
export interface UpsertResendPayload {
  api_key: string;       // encrypted server-side; never returned
  from_email: string;
  reply_to?: string;
  enabled: boolean;
}

export interface UpsertAfricasTalkingPayload {
  api_key: string;       // encrypted server-side; never returned
  username: string;
  sender_id?: string;
  enabled: boolean;
}

export interface UpsertGoogleIntegrationPayload {
  client_id: string;
  client_secret: string; // encrypted server-side; never returned
  enabled: boolean;
}

export interface UpsertFacebookIntegrationPayload {
  app_id: string;
  app_secret: string;    // encrypted server-side; never returned
  enabled: boolean;
}

export type IntegrationVerification = 'verified' | 'authentication_failed' | 'gateway_unreachable' | 'unverifiable_basic_auth';

export interface UpsertHormuudPayload {
  username: string;
  password: string;          // encrypted server-side; never returned. Empty keeps the stored password.
  sender_id?: string;
  default_validity?: number; // TTL in seconds, default 3600
  auth_type: 'bearer_token' | 'basic_auth';
  enabled: boolean;
}

// ── Provider types ────────────────────────────────────────────────────────────

export type ProviderType = 'email' | 'google' | 'facebook' | 'phone';
export type ProviderState = 'not_configured' | 'configured' | 'active';

export interface AuthProvider {
  id: string;
  project_id: string;
  provider: ProviderType;
  is_enabled: boolean;
  config: Record<string, unknown>;
  integration_id: string | null;
  state: ProviderState;
  /** Server-issued OAuth callback to register with Google/Facebook; null/absent when OAuth is not configured on the server. */
  callback_url?: string | null;
  created_at: string;
  updated_at: string;
}

// Provider request payloads — behavior only, no credentials
export interface UpsertEmailProviderPayload {
  is_enabled: boolean;
  require_email_verification: boolean;
  allow_registration: boolean;
  allow_login: boolean;
  min_password_length: number;
  password_policy: 'standard' | 'strong';
  allow_password_reset: boolean;
  integration_id?: string | null;
  confirm_lockout?: boolean;
}

export interface UpsertGoogleProviderPayload {
  redirect_urls?: string[];
  allow_registration?: boolean;
  is_enabled: boolean;
  integration_id?: string | null;
  confirm_lockout?: boolean;
}

export interface UpsertFacebookProviderPayload {
  redirect_urls?: string[];
  allow_registration?: boolean;
  is_enabled: boolean;
  integration_id?: string | null;
  confirm_lockout?: boolean;
}

export interface UpsertPhoneProviderPayload {
  is_enabled: boolean;
  allow_registration?: boolean; // unknown-phone auto-registration; omitted preserves existing policy
  otp_length: number;
  otp_expiry: number; // seconds
  integration_id?: string | null;
  confirm_lockout?: boolean;
}

// ── User types ────────────────────────────────────────────────────────────────

export interface AuthUser {
  id: string;
  public_id: string;         // e.g. "usr_8dfh83h8f4a2b9c1"
  project_id: string;
  email: string | null;
  phone: string | null;
  provider: ProviderType;
  provider_uid: string | null;
  full_name: string;
  username: string | null;
  avatar_url: string | null;
  country: string | null;
  timezone: string | null;
  role?: string; // Owner-managed profile label; never an authorization grant.
  metadata?: Record<string, string | number | boolean>;
  verified: boolean;
  phone_verified: boolean;
  /** Owner API: the sign-in identity is verified (phone for phone accounts, email otherwise). */
  identity_verified?: boolean;
  /** Owner API lifecycle status; older servers omit it. */
  account_status?: 'active' | 'unverified' | 'disabled';
  disabled: boolean;
  last_login_at: string | null;
  last_ip: string | null;
  verification_sent_at: string | null;
  deleted_at: string | null;
  created_at: string;
  updated_at: string;
}

export interface CreateUserPayload {
  full_name: string;
  username?: string;
  email?: string | null;
  phone?: string | null;
  password?: string | null;
  provider: ProviderType;
  verified: boolean;
  active: boolean;
  metadata?: Record<string, string | number | boolean>;
}

export interface IdentityField {
  key: string;
  type: 'string' | 'number' | 'boolean';
  required: boolean;
  default_value?: string | number | boolean;
  visible_to_user: boolean;
  writable_by_user: boolean;
  max_length: number;
}

export interface AuthUserListResponse {
  users: AuthUser[];
  total: number;
  page: number;
  limit: number;
  total_pages: number;
}

export interface AuthUserFilters {
  search: string;
  provider: '' | ProviderType;
  status: '' | 'active' | 'disabled' | 'unverified';
  sort: 'newest' | 'oldest' | 'last_login';
  page: number;
  limit: number;
}

// ── Template types ────────────────────────────────────────────────────────────

export type TemplateType =
  | 'email_verification'
  | 'password_reset'
  | 'email_change'
  | 'welcome'
  | 'login_alert'
  | 'otp_email'
  | 'otp_sms'
  | 'forgot_password_sms'
  | 'phone_change_sms'
  | 'welcome_sms'
  | 'login_alert_sms';

export type TemplateChannel = 'email' | 'sms';

export interface AuthTemplate {
  id: string;
  project_id: string;
  type: TemplateType;
  label: string;
  channel: TemplateChannel;
  subject: string | null;
  body: string;
  is_custom: boolean;
  enabled: boolean;
  integration_id: string | null;
  created_at: string;
  updated_at: string;
}

export interface UpsertTemplatePayload {
  subject?: string | null;
  body: string;
  enabled: boolean;
  integration_id?: string | null;
}

// ── Settings types ────────────────────────────────────────────────────────────

/**
 * Access-token expiry mode (auth_settings.access_token_expiry_mode).
 * - finite: tokens expire `jwt_expiration_minutes` after issuance.
 * - unlimited: tokens carry no expiry and stay valid only while their session
 *   is live (until logout, revocation, account disable, policy change, or the
 *   refresh-token lifetime or idle timeout elapses). `jwt_expiration_minutes` is 0.
 */
export type AccessTokenExpiryMode = 'finite' | 'unlimited';

export interface AuthSettings {
  id: string;
  project_id: string;
  access_token_expiry_mode: AccessTokenExpiryMode;
  jwt_expiration_minutes: number;
  refresh_token_days: number;
  require_email_verification: boolean;
  require_phone_verification: boolean;
  min_password_length: number;
  password_policy: 'standard' | 'strong';
  allow_password_reset: boolean;
  session_timeout_minutes: number;
  rate_limit_attempts: number;
  allowed_origins: string[];
  created_at: string;
  updated_at: string;
}

export interface UpdateSettingsPayload {
  access_token_expiry_mode: AccessTokenExpiryMode;
  jwt_expiration_minutes: number;
  refresh_token_days: number;
  require_email_verification: boolean;
  require_phone_verification: boolean;
  min_password_length: number;
  password_policy: 'standard' | 'strong';
  allow_password_reset: boolean;
  session_timeout_minutes: number;
  rate_limit_attempts: number;
  allowed_origins: string[];
}

// ── Tracking types ────────────────────────────────────────────────────────────

export interface UserSession {
  id: string;
  user_id: string;
  project_id: string;
  ip_address: string | null;
  user_agent: string | null;
  device_name: string | null;
  browser: string | null;
  os: string | null;
  country: string | null;
  last_seen_at: string;
  revoked_at: string | null;
  expires_at: string;
  created_at: string;
}

export interface UserDevice {
  id: string;
  user_id: string;
  project_id: string;
  // Core classification (always present)
  device_name: string;
  device_type: 'desktop' | 'mobile' | 'tablet' | 'unknown';
  browser: string;
  browser_version: string | null;
  os: string;
  os_version: string | null;
  user_agent: string;
  // Platform info
  platform: string | null;   // "web" | "flutter" | "android" | "api_client"
  app_version: string | null;
  sdk_version: string | null;
  // Network & geo
  last_ip: string | null;
  country: string | null;
  city: string | null;
  timezone: string | null;
  region: string | null;
  asn: string | null;
  isp: string | null;
  // Trust & security
  fingerprint: string | null;
  is_emulator: boolean;
  trusted: boolean;
  trusted_at: string | null;
  login_count: number;
  is_new_device: boolean;
  first_seen_at: string;
  last_seen_at: string;
  // Computed by server (end-user API only)
  is_current?: boolean;
}

export interface UserActivity {
  id: string;
  user_id: string;
  project_id: string;
  event_type: string;
  ip_address: string;
  user_agent: string;
  metadata: Record<string, string> | null;
  created_at: string;
}

export interface UserActivityResponse {
  activity: UserActivity[];
  total: number;
  limit: number;
  offset: number;
}

// ── Security Policy types ─────────────────────────────────────────────────────

export type SessionMode = 'unlimited' | 'single' | 'max_2' | 'max_3' | 'custom';
export type SessionLimitBehavior = 'reject' | 'logout_oldest' | 'ask_user';
export type TrustedDeviceLifetime = '30_days' | '60_days' | '90_days' | 'forever';

export interface SecurityPolicy {
  id: string;
  project_id: string;

  // Session Policy
  session_mode: SessionMode;
  session_max_devices: number | null;
  session_limit_behavior: SessionLimitBehavior;
  session_limit_message: string;

  // Password Change Policy
  pwd_change_logout_others: boolean;
  pwd_change_logout_all: boolean;
  pwd_change_revoke_tokens: boolean;
  pwd_change_remove_trusted: boolean;
  pwd_change_require_login: boolean;
  pwd_change_send_email: boolean;
  pwd_change_send_sms: boolean;
  pwd_change_log_event: boolean;

  // Trusted Device Policy
  trusted_devices_enabled: boolean;
  trusted_devices_max: number | null;
  trusted_device_lifetime: TrustedDeviceLifetime;
  trusted_device_require_otp_new: boolean;
  trusted_device_skip_otp_trusted: boolean;
  trusted_device_require_password: boolean;
  trusted_device_allow_remove: boolean;
  trusted_device_allow_rename: boolean;
  trusted_device_admin_revoke: boolean;

  // Device Fingerprint Policy
  fingerprint_enabled: boolean;
  fingerprint_store_ip: boolean;
  fingerprint_store_location: boolean;
  fingerprint_store_sdk: boolean;
  fingerprint_survives_refresh: boolean;

  // New Device Login
  new_device_send_email: boolean;
  new_device_send_sms: boolean;
  new_device_log_event: boolean;
  new_device_mark_untrusted: boolean;

  // Impossible Travel Detection
  impossible_travel_enabled: boolean;
  impossible_travel_window_minutes: number;
  impossible_travel_send_email: boolean;
  impossible_travel_send_sms: boolean;
  impossible_travel_require_otp: boolean;
  impossible_travel_require_reauth: boolean;

  // Risk Engine
  risk_engine_enabled: boolean;
  risk_high_require_otp: boolean;
  risk_high_notify_user: boolean;
  risk_high_log_event: boolean;

  // Login Alerts
  login_alert_email: boolean;
  login_alert_sms: boolean;
  login_alert_trusted_only: boolean;

  // Refresh Token Policy
  refresh_token_rotation: boolean;
  refresh_token_reuse_interval_seconds: number;

  created_at: string;
  updated_at: string;
}

export interface UserSecurityOverride {
  id: string;
  user_id: string;
  project_id: string;
  session_mode: SessionMode | null;
  session_max_devices: number | null;
  trusted_devices_enabled: boolean | null;
  trusted_devices_max: number | null;
  access_token_minutes: number | null;
  refresh_token_days: number | null;
  session_timeout_minutes: number | null;
  allow_bypass_otp: boolean;
  allow_multiple_sessions: boolean;
  expires_at: string | null;
  expired: boolean;
  created_at: string;
  updated_at: string;
}

export interface UpsertUserSecurityOverridePayload {
  session_mode?: SessionMode | null;
  session_max_devices?: number | null;
  trusted_devices_enabled?: boolean | null;
  trusted_devices_max?: number | null;
  access_token_minutes?: number | null;
  refresh_token_days?: number | null;
  session_timeout_minutes?: number | null;
  allow_bypass_otp: boolean;
  allow_multiple_sessions: boolean;
  expires_at?: string | null;
}

// ── Usage types ───────────────────────────────────────────────────────────────

export interface AuthUsage {
  total_users: number;
  active_users: number;
  verified_users: number;
  disabled_users: number;
  provider_breakdown: Record<string, number>;
  recent_signups: number;
  total_sessions: number;
}

export interface HormuudCredits {
  configured: boolean;
  provider: 'hormuud';
  send_ready: boolean;
  accounts: Array<{
    account_id: string;
    currency: string;
    enabled: boolean;
    shared_account: boolean;
    project_confirmed_credits: number;
    project_reserved_credits: number;
    project_uncertain_credits: number;
    project_released_credits: number;
    project_daily_cap?: number | null;
    project_daily_used_credits: number;
    next_expiry?: string | null;
  }>;
}

// ── Display helpers ───────────────────────────────────────────────────────────

export const PROVIDER_LABELS: Record<ProviderType, string> = {
  email: 'Email & Password',
  google: 'Google Login',
  facebook: 'Facebook Login',
  phone: 'Phone Number (OTP)',
};

export const PROVIDER_ORDER: ProviderType[] = ['email', 'google', 'facebook', 'phone'];

export const INTEGRATION_LABELS: Record<IntegrationProvider, string> = {
  resend: 'Resend',
  africastalking: "Africa's Talking",
  hormuud: 'Hormuud SMS',
  google: 'Google',
  facebook: 'Facebook',
};

export function providerStateLabel(state: ProviderState): string {
  switch (state) {
    case 'active':          return 'ACTIVE';
    case 'configured':      return 'CONFIGURED';
    case 'not_configured':  return 'NOT CONFIGURED';
  }
}

export function providerStateColor(state: ProviderState): string {
  switch (state) {
    case 'active':          return '#16a34a';
    case 'configured':      return '#d97706';
    case 'not_configured':  return 'var(--text-tertiary)';
  }
}

// ── OTP Policy types ──────────────────────────────────────────────────────────

export type OTPFormat = 'numeric' | 'alphanumeric' | 'alpha';

export interface EmailOTPPolicy {
  project_hour_cap?: number;
  project_day_cap?: number;
  project_month_cap?: number;
  expiry_minutes: number;
  max_verification_attempts: number;
  lock_duration_minutes: number;
  min_resend_interval_seconds: number;
  max_per_minute: number;
  max_per_hour: number;
  max_per_day: number;
  max_per_ip_per_hour: number;
  max_per_email_per_hour: number;
  max_per_device_per_hour: number;
}

export interface OTPPolicy {
  id?: string;
  project_id?: string;
  email_policy?: EmailOTPPolicy | null;
  otp_length: number;
  otp_format: OTPFormat;
  otp_expiry_minutes: number;
  max_verification_attempts: number;
  lock_duration_minutes: number;
  permanent_lock_threshold: number;
  min_resend_interval_seconds: number;
  max_per_minute: number;
  max_per_hour: number;
  max_per_day: number;
  max_per_ip_per_hour: number;
  max_per_email_per_hour: number;
  max_per_phone_per_hour: number;
  max_per_device_per_hour: number;
  rate_limit_message: string;
  cooldown_message: string;
  lock_message: string;
  created_at?: string;
  updated_at?: string;
}

// ── Notification Policy types ─────────────────────────────────────────────────

export interface NotificationPolicy {
  id?: string;
  project_id?: string;
  event_type: string;
  send_email: boolean;
  send_sms: boolean;
  send_push: boolean;
  send_webhook: boolean;
  created_at?: string;
  updated_at?: string;
}

export const NOTIFICATION_EVENT_LABELS: Record<string, string> = {
  'user.login':             'User Login',
  'user.register':          'User Registration',
  'user.logout':            'User Logout',
  'user.email_verified':    'Email Verified',
  'user.phone_verified':    'Phone Verified',
  'user.password_changed':  'Password Changed',
  'user.password_reset':    'Password Reset',
  'user.otp_sent':          'OTP Sent',
  'user.otp_failed':        'OTP Failed',
  'user.new_device':        'New Device Login',
  'user.device_trusted':    'Device Trusted',
  'user.device_removed':    'Device Removed',
  'user.session_revoked':   'Session Revoked',
  'user.session_created':   'Session Created',
  'user.security.high_risk':'High Risk Login',
  'user.impossible_travel': 'Impossible Travel',
  'user.account_locked':    'Account Locked',
  'user.account_disabled':  'Account Disabled',
};

// ── Webhook types ─────────────────────────────────────────────────────────────

export type WebhookDeliveryStatus = 'pending' | 'delivered' | 'failed';

export interface AuthWebhook {
  id: string;
  project_id: string;
  url: string;
  events: string[];
  enabled: boolean;
  description: string;
  created_at: string;
  updated_at: string;
}

export interface WebhookDelivery {
  id: string;
  webhook_id: string;
  event_type: string;
  payload: Record<string, unknown>;
  status: WebhookDeliveryStatus;
  response_status?: number;
  response_body?: string;
  attempt_count: number;
  delivered_at?: string;
  created_at: string;
}

export interface CreateWebhookPayload {
  url: string;
  secret: string;
  description?: string;
  events: string[];
}

export interface UpdateWebhookPayload {
  url: string;
  secret?: string;
  description?: string;
  events: string[];
  enabled: boolean;
}

export const ALL_WEBHOOK_EVENTS: string[] = [
  'user.login',
  'user.register',
  'user.logout',
  'user.email_verified',
  'user.phone_verified',
  'user.password_changed',
  'user.password_reset',
  'user.otp_sent',
  'user.otp_failed',
  'user.new_device',
  'user.device_trusted',
  'user.device_removed',
  'user.session_revoked',
  'user.session_created',
  'user.security.high_risk',
  'user.impossible_travel',
  'user.account_locked',
  'user.account_disabled',
];

// ── Usage metrics (owner-only, aggregated) ────────────────────────────────────

export type UsageMetricsPeriod = '24h' | '7d' | '30d';

export interface UsageSendMetric {
  channel: string;
  provider: string;
  accepted: number;
  blocked: number;
  failed: number;
  uncertain: number;
}

export interface UsageOTPMetric {
  channel: string;
  issued: number;
  verified: number;
  superseded: number;
  expired_unverified: number;
  pending: number;
  failed_attempts: number;
}

export interface UsageMetrics {
  period: UsageMetricsPeriod;
  from: string;
  to: string;
  sends: UsageSendMetric[] | null;
  otp: UsageOTPMetric[] | null;
}

// ── SMS limits ────────────────────────────────────────────────────────────────

export interface SmsLimitsPayload {
  hour_cap: number | null;
  day_cap: number | null;
  month_cap: number | null;
  hard_stop: boolean;
  allowed_prefixes: string[];
}

export interface SmsLimits extends SmsLimitsPayload {
  configured: boolean;
  used_hour: number;
  used_day: number;
  used_month: number;
  updated_at?: string | null;
}

// ── Hormuud prepaid credit ledger ─────────────────────────────────────────────

export interface SmsCreditAccount {
  id: string;
  provider: string;
  account_ref: string;
  currency: string;
  enabled: boolean;
  hard_stop: boolean;
  hour_cap: number | null;
  day_cap: number | null;
  month_cap: number | null;
  created_at: string;
  updated_at: string;
}

export interface SmsCreditAccountList {
  accounts: SmsCreditAccount[] | null;
  send_ready: boolean;
  /** Why the ledger cannot fund a send now (credit/manage.go readiness codes). */
  blocked_reason?: string;
}

export interface CreateSmsCreditAccountPayload {
  account_ref: string;
  currency: string;
  enabled: boolean;
  hour_cap: number | null;
  day_cap: number | null;
  month_cap: number | null;
}

export interface UpdateSmsCreditAccountPayload {
  enabled: boolean;
  hour_cap: number | null;
  day_cap: number | null;
  month_cap: number | null;
}

export interface SmsCreditBalance {
  purchased_credits: number;
  confirmed_credits: number;
  reserved_credits: number;
  uncertain_credits: number;
  released_credits: number;
  estimated_available_credits: number;
  next_expiry?: string | null;
  provider_confirmed_balance?: number | null;
  reconciled_at?: string | null;
}

export interface SmsCreditPackage {
  id?: string;
  purchased_credits: number;
  purchase_minor_units: number;
  currency: string;
  purchased_at: string;
  expires_at: string;
  source_note: string;
}

export interface SmsCreditTariff {
  destination_prefix: string;
  network_tag: string;
  tariff_version: string;
  credits_per_segment: number;
  enabled: boolean;
}

export interface SmsCreditReconciliation {
  provider_confirmed_balance: number;
  observed_at: string;
  source_note: string;
}

export interface SmsCreditAccountDetail {
  account: SmsCreditAccount;
  balance: SmsCreditBalance;
  packages: SmsCreditPackage[] | null;
  tariffs: SmsCreditTariff[] | null;
  reconciliations: SmsCreditReconciliation[] | null;
  send_ready: boolean;
  blocked_reason?: string;
}

export interface CreateSmsCreditPackagePayload {
  purchased_credits: number;
  purchase_minor_units: number;
  currency: string;
  purchased_at: string;
  expires_at: string;
  source_note: string;
}

export type CreateSmsCreditReconciliationPayload = SmsCreditReconciliation;

/** Owner profile edit (PATCH …/auth/users/:id/profile). Omitted = unchanged; "" clears. */
export interface UpdateUserProfilePayload {
  full_name?: string;
  username?: string;
  email?: string;
  phone?: string;
  country?: string;
  timezone?: string;
}
