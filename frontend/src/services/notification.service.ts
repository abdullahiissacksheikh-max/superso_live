import api from './api';
import type { ApiResponse } from './api';

const base = (projectId: string) => `/projects/${projectId}/notifications`;

// ── Types ─────────────────────────────────────────────────────────────────────

export type NotificationChannel = 'inapp' | 'push' | 'email' | 'sms';
export type LogStatus = 'queued' | 'sending' | 'sent' | 'delivered' | 'failed' | 'bounced' | 'unsubscribed';
export type QueueStatus = 'pending' | 'processing' | 'completed' | 'failed' | 'cancelled';
export type ScheduleType = 'once' | 'recurring';
export type ScheduleStatus = 'active' | 'paused' | 'completed' | 'cancelled';
export type ScheduleRecipientType = 'user' | 'device_users' | 'auth_users';
export type BatchStatus = 'draft' | 'queued' | 'processing' | 'completed' | 'failed' | 'cancelled';

export interface NotificationSettings {
  id: string;
  project_id: string;
  inapp_enabled: boolean;
  push_enabled: boolean;
  email_enabled: boolean;
  sms_enabled: boolean;
  email_provider: string;
  sms_provider: string;
  push_provider: string;
  // sender identity
  from_name?: string;
  from_email?: string;
  from_phone?: string;
  // email delivery settings
  reply_to?: string;
  subject_prefix?: string;
  // rate limits
  max_notifications_per_hour?: number;
  max_notifications_per_day?: number;
  // retry
  max_retries?: number;
  retry_delay_seconds?: number;
  // misc
  default_timezone?: string;
  queue_enabled?: boolean;
  created_at: string;
  updated_at: string;
}

export interface ChannelStats {
  sent: number;
  delivered: number;
  failed: number;
  enabled: boolean;
}

export interface NotificationOverview {
  project_id: string;
  settings: NotificationSettings | null;
  total_sent: number;
  total_delivered: number;
  total_failed: number;
  total_queued: number;
  template_count: number;
  device_count: number;
  schedule_count: number;
  channel_breakdown: Record<NotificationChannel, ChannelStats>;
  recent_logs: NotificationLog[];
}

export interface NotificationTemplate {
  id: string;
  project_id: string;
  name: string;
  slug: string;
  channel: NotificationChannel;
  subject: string;
  body: string;
  variables: TemplateVariable[];
  metadata: Record<string, unknown>;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export type VariableType =
  | 'string' | 'number' | 'boolean'
  | 'date' | 'datetime'
  | 'url' | 'email'
  | 'object' | 'array';

export interface TemplateVariable {
  name: string;          // dot-notation key, e.g. "user.full_name"
  description?: string;
  type?: VariableType;
  required?: boolean;
  default?: string;
  example?: string;
  notes?: string;        // developer-only notes about this variable
}

export interface NotificationLog {
  id: string;
  project_id: string;
  template_id?: string;
  batch_id?: string;
  channel: NotificationChannel;
  provider: string;
  recipient_id: string;
  recipient_ref: string;
  subject: string;
  body: string;
  status: LogStatus;
  error_message?: string;
  provider_id?: string;
  provider_message_id?: string;
  metadata: Record<string, unknown>;
  sent_at: string;
  delivered_at?: string;
  failed_at?: string;
  opened_at?: string;
  clicked_at?: string;
  created_at: string;
}

export interface NotificationQueue {
  id: string;
  project_id: string;
  log_id?: string;
  channel: NotificationChannel;
  provider: string;
  recipient_ref: string;
  subject: string;
  body: string;
  metadata: Record<string, unknown>;
  status: QueueStatus;
  attempts: number;
  max_attempts: number;
  next_attempt_at: string;
  last_error?: string;
  scheduled_for?: string;
  created_at: string;
  updated_at: string;
}

export interface ChannelSummary {
  sent: number;
  delivered: number;
  failed: number;
  skipped?: number;
  opened: number;
  /** Legacy: delivery rate as 0-100 percentage */
  rate: number;
  /** Delivery rate as 0-100 percentage (preferred) */
  delivery_rate?: number;
  average_delivery_time_ms?: number;
}

export interface DailyAnalytics {
  date: string;
  channel: string;
  sent: number;
  delivered: number;
  failed: number;
  skipped?: number;
  opened: number;
  delivery_rate?: number;
  average_delivery_time?: number;
}

export interface QueueAnalytics {
  pending: number;
  processing: number;
  completed: number;
  failed: number;
  retried: number;
}

export interface DeliveryFunnel {
  triggered: number;
  queued: number;
  processing: number;
  delivered: number;
  failed: number;
  skipped: number;
}

export interface FailureBreakdown {
  provider_error: number;
  channel_disabled: number;
  channel_not_configured: number;
  template_not_found: number;
  invalid_token: number;
  no_device: number;
  quiet_hours: number;
  render_error: number;
  user_preference_disabled: number;
}

export interface TopTemplate {
  template_id: string;
  template_name: string;
  slug: string;
  channel: string;
  total_sent: number;
  delivery_rate: number;
}

export interface TopEvent {
  event_key: string;
  event_name: string;
  trigger_count: number;
  delivery_rate: number;
}

export interface CategoryAnalytics {
  sent: number;
  delivered: number;
  failed: number;
  delivery_rate: number;
}

export interface PerformanceAnalytics {
  average_delivery_time_ms: number;
  fastest_channel: string;
  slowest_channel: string;
  peak_hour: number;
  highest_volume_day: string;
}

export interface AnalyticsSummary {
  // Overview
  total_sent: number;
  total_delivered: number;
  total_failed: number;
  total_skipped?: number;
  total_opened: number;
  total_clicked: number;
  delivery_rate: number;
  success_rate?: number;
  open_rate: number;
  click_rate: number;
  average_delivery_time_ms?: number;
  queue_size?: number;
  active_channels?: number;
  // Daily breakdown
  daily: DailyAnalytics[];
  // Channel breakdown
  by_channel: Record<string, ChannelSummary>;
  // Extended enterprise fields (optional — degrade gracefully when absent)
  queue?: QueueAnalytics;
  funnel?: DeliveryFunnel;
  failure_breakdown?: FailureBreakdown;
  top_templates?: TopTemplate[];
  top_events?: TopEvent[];
  by_category?: Record<string, CategoryAnalytics>;
  performance?: PerformanceAnalytics;
}

export interface NotificationDevice {
  id: string;
  project_id: string;
  user_id: string;
  device_token: string;
  platform: 'android' | 'ios' | 'web';
  provider: string;
  app_version?: string;
  device_model?: string;
  is_active: boolean;
  last_seen_at?: string;
  created_at: string;
  updated_at: string;
}

export interface NotificationSchedule {
  id: string;
  project_id: string;
  template_id?: string;
  name: string;
  channel: NotificationChannel;
  recipient_type: ScheduleRecipientType;
  recipient_ref?: string;
  variables: Record<string, string>;
  schedule_type: ScheduleType;
  cron_expression?: string;
  next_run_at?: string;
  last_run_at?: string;
  run_count: number;
  max_runs?: number;
  status: ScheduleStatus;
  metadata: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}

export interface NotificationBatch {
  id: string;
  project_id: string;
  template_id?: string;
  name: string;
  channel: NotificationChannel;
  status: BatchStatus;
  total_count: number;
  sent_count: number;
  failed_count: number;
  metadata: Record<string, unknown>;
  started_at?: string;
  completed_at?: string;
  created_at: string;
  updated_at: string;
}

export interface NotificationEvent {
  id: string;
  project_id: string;
  template_id?: string;
  name: string;
  event_key: string;
  channel: NotificationChannel;
  is_active: boolean;
  variables_map: Record<string, string>;
  metadata: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}

// Multi-channel event model
export interface EventTemplateMapping {
  channel: NotificationChannel;
  template_slug: string;
  template_id?: string;
  template_name?: string;
  template_subject?: string;
  is_template_active?: boolean;
}

export interface NotificationEventV2 {
  id: string;
  project_id: string;
  event_key: string;
  name: string;
  description?: string;
  category?: string;
  is_active: boolean;
  /** Alias of is_active — added by the backend so consumers don't need to
   *  choose which name to read; both always carry the same value. */
  active: boolean;
  /** Derived server-side from templates[].channel — use this instead of
   *  mapping over `templates` yourself; the backend already did it. */
  mapped_channels: NotificationChannel[];
  templates: EventTemplateMapping[];
  created_at: string;
  updated_at: string;
}

/** One entry of GET .../events/:id/history — a single channel delivery
 *  attempt produced by a trigger call (same notification_queue row Trigger
 *  itself writes). */
export interface EventHistoryItem {
  id: string;
  project_id: string;
  log_id?: string;
  channel: NotificationChannel;
  provider?: string;
  recipient_id: string;
  recipient_ref: string;
  subject?: string;
  body?: string;
  template_id?: string;
  template_name?: string;
  template_slug?: string;
  event_id?: string;
  event_key?: string;
  status: string;
  attempts: number;
  created_at: string;
  started_at?: string;
  completed_at?: string;
}

/** `data` payload of GET .../events/:id/history. */
export interface EventHistoryResponse {
  event: NotificationEventV2;
  items: EventHistoryItem[];
  total: number;
  limit: number;
  offset: number;
}

export interface CreateEventRequest {
  event_key: string;
  name: string;
  description?: string;
  category?: string;
  is_active?: boolean;
  templates?: Array<{ channel: NotificationChannel; template_slug: string }>;
}

export interface UpdateEventRequest {
  name?: string;
  description?: string;
  category?: string;
  is_active?: boolean;
  templates?: Array<{ channel: NotificationChannel; template_slug: string }>;
}

export interface TestEventRequest {
  recipient_id: string;
  recipient_ref?: string;
  context: Record<string, unknown>;
  channels?: NotificationChannel[];
  dry_run?: boolean;
}

export interface AvailableProviders {
  email: ProviderEntry[];
  sms: ProviderEntry[];
  push: ProviderEntry[];
  inapp: ProviderEntry[];
}

export interface ProviderEntry {
  provider: string;
  enabled: boolean;
  status?: string;
  name?: string;
}

export interface PaginatedResult<T> {
  items: T[] | null;
  total: number;
  limit: number;
  offset: number;
}

// ── Requests ──────────────────────────────────────────────────────────────────

export interface SendNotificationRequest {
  channel: NotificationChannel;
  template_id?: string;
  recipient_id: string;
  recipient_ref?: string;
  subject?: string;
  body?: string;
  variables?: Record<string, string>;
  metadata?: Record<string, unknown>;
  action_url?: string;
  image_url?: string;
  icon?: string;
  category?: string;
  priority?: 'low' | 'normal' | 'high' | 'urgent';
  ttl?: number;
  schedule_at?: string;
}

export type BroadcastTargetMode = 'device_users' | 'auth_users' | 'selected_users';

export interface BroadcastRequest {
  target_mode?: BroadcastTargetMode; // default: device_users
  channel: NotificationChannel;
  template_id?: string;
  subject?: string;
  body?: string;
  variables?: Record<string, string>;
  action_url?: string;
  recipient_ids?: string[];         // required when target_mode=selected_users
}

export interface CreateTemplateRequest {
  name: string;
  slug: string;
  channel: NotificationChannel;
  subject?: string;
  body: string;
  variables?: TemplateVariable[];
  is_active: boolean;
  metadata?: Record<string, unknown>;
}

export interface UpdateTemplateRequest {
  name?: string;
  subject?: string;
  body?: string;
  variables?: TemplateVariable[];
  is_active?: boolean;
  metadata?: Record<string, unknown>;
}

export interface UpdateSettingsRequest {
  inapp_enabled?: boolean;
  push_enabled?: boolean;
  email_enabled?: boolean;
  sms_enabled?: boolean;
  email_provider?: string;
  sms_provider?: string;
  push_provider?: string;
  from_name?: string;
  from_email?: string;
  from_phone?: string;
  // Email delivery settings
  reply_to?: string;
  subject_prefix?: string;
  max_notifications_per_hour?: number;
  max_notifications_per_day?: number;
  max_retries?: number;
  retry_delay_seconds?: number;
  default_timezone?: string;
  queue_enabled?: boolean;
}

export interface CreateScheduleRequest {
  template_id?: string;
  name: string;
  channel: NotificationChannel;
  recipient_type: ScheduleRecipientType;
  recipient_ref?: string;
  variables?: Record<string, string>;
  /** Flat dot-notation or nested runtime context (e.g. urls.verify, order.id) */
  context?: Record<string, unknown>;
  schedule_type: ScheduleType;
  cron_expression?: string;
  run_at?: string;
  /** IANA timezone name (e.g. "Africa/Nairobi"). Defaults to UTC. */
  timezone?: string;
  max_runs?: number;
}

// ── API functions ─────────────────────────────────────────────────────────────

// Overview
export const getOverview = (projectId: string) =>
  api.get<ApiResponse<NotificationOverview>>(`${base(projectId)}/overview`);

// Send
export const sendNotification = (projectId: string, req: SendNotificationRequest) =>
  api.post<ApiResponse<{ log_id: string; queue_id?: string; status: string; message: string }>>(
    `${base(projectId)}/send`, req
  );

export const broadcastNotification = (projectId: string, req: BroadcastRequest) =>
  api.post<ApiResponse<NotificationBatch>>(`${base(projectId)}/broadcast`, req);

export const triggerEvent = (projectId: string, eventKey: string, recipientId: string, payload?: Record<string, unknown>) =>
  api.post<ApiResponse<null>>(`${base(projectId)}/trigger`, { event_key: eventKey, recipient_id: recipientId, payload });

// Providers (from auth integrations — read only)
export const getAvailableProviders = (projectId: string) =>
  api.get<ApiResponse<AvailableProviders>>(`${base(projectId)}/providers`);

// Templates
export const listTemplates = (projectId: string, params?: { channel?: string; limit?: number; offset?: number }) =>
  api.get<ApiResponse<PaginatedResult<NotificationTemplate>>>(`${base(projectId)}/templates`, { params });

export const createTemplate = (projectId: string, req: CreateTemplateRequest) =>
  api.post<ApiResponse<NotificationTemplate>>(`${base(projectId)}/templates`, req);

export const getTemplate = (projectId: string, templateId: string) =>
  api.get<ApiResponse<NotificationTemplate>>(`${base(projectId)}/templates/${templateId}`);

export const updateTemplate = (projectId: string, templateId: string, req: UpdateTemplateRequest) =>
  api.patch<ApiResponse<NotificationTemplate>>(`${base(projectId)}/templates/${templateId}`, req);

export const deleteTemplate = (projectId: string, templateId: string) =>
  api.delete<ApiResponse<null>>(`${base(projectId)}/templates/${templateId}`);

// Logs
export const listLogs = (projectId: string, params?: { channel?: string; status?: string; limit?: number; offset?: number }) =>
  api.get<ApiResponse<PaginatedResult<NotificationLog>>>(`${base(projectId)}/logs`, { params });

// Queue
export const listQueue = (projectId: string, params?: { status?: string; limit?: number; offset?: number }) =>
  api.get<ApiResponse<PaginatedResult<NotificationQueue>>>(`${base(projectId)}/queue`, { params });

export const cancelQueueItem = (projectId: string, itemId: string) =>
  api.delete<ApiResponse<null>>(`${base(projectId)}/queue/${itemId}`);

// Analytics
export const getAnalytics = (projectId: string, params?: { channel?: string; days?: number }) =>
  api.get<ApiResponse<AnalyticsSummary>>(`${base(projectId)}/analytics`, { params });

// Settings
export const getSettings = (projectId: string) =>
  api.get<ApiResponse<NotificationSettings>>(`${base(projectId)}/settings`);

export const updateSettings = (projectId: string, req: UpdateSettingsRequest) =>
  api.patch<ApiResponse<NotificationSettings>>(`${base(projectId)}/settings`, req);

export const verifyEmailDomain = (projectId: string, email: string) =>
  api.get<ApiResponse<{ verified: boolean; domain: string; message: string }>>(
    `${base(projectId)}/settings/verify-email-domain`,
    { params: { email } },
  );

// Devices
export const listDevices = (projectId: string, params?: { user_id?: string; limit?: number; offset?: number }) =>
  api.get<ApiResponse<PaginatedResult<NotificationDevice>>>(`${base(projectId)}/devices`, { params });

export const deactivateDevice = (projectId: string, deviceId: string) =>
  api.delete<ApiResponse<null>>(`${base(projectId)}/devices/${deviceId}`);

// Schedules
export const listSchedules = (projectId: string, params?: { status?: string; limit?: number; offset?: number }) =>
  api.get<ApiResponse<PaginatedResult<NotificationSchedule>>>(`${base(projectId)}/schedules`, { params });

export const createSchedule = (projectId: string, req: CreateScheduleRequest) =>
  api.post<ApiResponse<NotificationSchedule>>(`${base(projectId)}/schedules`, req);

export const getSchedule = (projectId: string, scheduleId: string) =>
  api.get<ApiResponse<NotificationSchedule>>(`${base(projectId)}/schedules/${scheduleId}`);

export const updateSchedule = (projectId: string, scheduleId: string, req: Partial<CreateScheduleRequest & { status: ScheduleStatus }>) =>
  api.patch<ApiResponse<NotificationSchedule>>(`${base(projectId)}/schedules/${scheduleId}`, req);

export const deleteSchedule = (projectId: string, scheduleId: string) =>
  api.delete<ApiResponse<null>>(`${base(projectId)}/schedules/${scheduleId}`);

// Events (legacy — single channel model)
export const listEvents = (projectId: string) =>
  api.get<ApiResponse<NotificationEvent[]>>(`${base(projectId)}/events`);

export const createEvent = (projectId: string, ev: Partial<NotificationEvent>) =>
  api.post<ApiResponse<NotificationEvent>>(`${base(projectId)}/events`, ev);

export const updateEvent = (projectId: string, eventId: string, ev: Partial<NotificationEvent>) =>
  api.patch<ApiResponse<NotificationEvent>>(`${base(projectId)}/events/${eventId}`, ev);

export const deleteEvent = (projectId: string, eventId: string) =>
  api.delete<ApiResponse<null>>(`${base(projectId)}/events/${eventId}`);

// Events V2 — multi-channel, template_slug model
export const listEventsV2 = (
  projectId: string,
  params?: { is_active?: boolean; category?: string; limit?: number; offset?: number },
) =>
  api.get<ApiResponse<PaginatedResult<NotificationEventV2>>>(`${base(projectId)}/events`, { params });

export const getEventById = (projectId: string, eventId: string) =>
  api.get<ApiResponse<NotificationEventV2>>(`${base(projectId)}/events/${eventId}`);

export const createEventV2 = (projectId: string, req: CreateEventRequest) =>
  api.post<ApiResponse<NotificationEventV2>>(`${base(projectId)}/events`, req);

export const updateEventV2 = (projectId: string, eventId: string, req: UpdateEventRequest) =>
  api.patch<ApiResponse<NotificationEventV2>>(`${base(projectId)}/events/${eventId}`, req);

export const testEventById = (projectId: string, eventId: string, req: TestEventRequest) =>
  api.post<ApiResponse<unknown>>(`${base(projectId)}/events/${eventId}/test`, req);

// ── Push provider config (Notification-owned, not Authentication) ─────────────

/**
 * The push provider config returned by the API.
 * private_key is NEVER included — the backend never returns it.
 */
export interface PushProviderConfig {
  provider: string;        // e.g. "fcm"
  fcm_project_id: string;  // decrypted Firebase project_id
  client_email: string;    // decrypted service account client_email
  token_uri: string;       // decrypted OAuth2 token URI
  // private_key intentionally omitted
  is_connected: boolean;
  is_active: boolean;
  last_validated_at?: string;
  created_at: string;
  updated_at: string;
}

/**
 * Payload for saving/updating a push provider.
 * The backend accepts the full Firebase service account JSON as a string.
 */
export interface ConfigurePushRequest {
  provider: string;           // "fcm"
  service_account_json: string; // raw JSON string from file upload or paste
}

/** GET /push/config — returns current push config or 404 if not configured */
export const getPushConfig = (projectId: string) =>
  api.get<ApiResponse<PushProviderConfig>>(`${base(projectId)}/push/config`);

/** POST /push/config — save (create or replace) push provider config */
export const configurePush = (projectId: string, req: ConfigurePushRequest) =>
  api.post<ApiResponse<PushProviderConfig>>(`${base(projectId)}/push/config`, req);

/** DELETE /push/config — remove push provider config */
export const deletePushConfig = (projectId: string) =>
  api.delete<ApiResponse<null>>(`${base(projectId)}/push/config`);

// ── Preferences ───────────────────────────────────────────────────────────────

export interface NotificationPreferences {
  id?: string;
  project_id?: string;
  user_id: string;
  receive_notifications: boolean;
  inapp_enabled: boolean;
  push_enabled: boolean;
  email_enabled: boolean;
  sms_enabled: boolean;
  categories: Record<string, boolean>;
  quiet_hours_enabled: boolean;
  quiet_hours_start: string;
  quiet_hours_end: string;
  timezone: string;
  delivery_frequency: string;
  preferred_language: string;
  email_preferences: Record<string, boolean>;
  sms_preferences: Record<string, boolean>;
  push_preferences: Record<string, boolean>;
  sound_settings: string;
  badge_enabled: boolean;
  device_overrides: Record<string, boolean>;
  updated_by?: string;
  created_at?: string;
  updated_at?: string;
}

export interface CategoryItem {
  key: string;
  name: string;
  enabled: boolean;
}

export interface PreviewPreferencesResponse {
  will_receive: boolean;
  blocked_by?: string;
  channels: Record<string, boolean>;
  notes: string[];
}

export type UpdatePreferencesRequest = Partial<Omit<NotificationPreferences, 'id' | 'project_id' | 'created_at' | 'updated_at'>>;

// Project-wide preferences listing
export interface PreferencesListParams {
  search?: string;
  channel?: 'inapp' | 'email' | 'sms' | 'push';
  enabled?: boolean;
  limit?: number;
  offset?: number;
}

export interface PreferencesListResult {
  items: NotificationPreferences[];
  total: number;
  limit: number;
  offset: number;
}

// GET /preferences?user_id= — single user
export const getPreferences = (projectId: string, userId: string) =>
  api.get<ApiResponse<NotificationPreferences>>(`${base(projectId)}/preferences`, { params: { user_id: userId } });

// GET /preferences — project-wide (no user_id) with optional filters
export const listAllPreferences = (projectId: string, params?: PreferencesListParams) =>
  api.get<ApiResponse<PreferencesListResult>>(`${base(projectId)}/preferences`, { params });

// GET /preferences/users/:userId — user via URL param
export const getPreferencesByUser = (projectId: string, userId: string) =>
  api.get<ApiResponse<NotificationPreferences>>(`${base(projectId)}/preferences/users/${encodeURIComponent(userId)}`);

export const updatePreferences = (projectId: string, userId: string, req: UpdatePreferencesRequest) =>
  api.patch<ApiResponse<NotificationPreferences>>(`${base(projectId)}/preferences`, { user_id: userId, ...req });

export const resetPreferences = (projectId: string, userId: string, updatedBy?: string) =>
  api.post<ApiResponse<NotificationPreferences>>(`${base(projectId)}/preferences/reset`, { user_id: userId, updated_by: updatedBy });

export const getPreferenceCategories = (projectId: string, userId: string) =>
  api.get<ApiResponse<CategoryItem[]>>(`${base(projectId)}/preferences/categories`, { params: { user_id: userId } });

export const getPreferenceTimezones = (projectId: string) =>
  api.get<ApiResponse<{ value: string; label: string }[]>>(`${base(projectId)}/preferences/timezones`);

export const previewPreferences = (projectId: string, req: { user_id: string; channel?: string; category?: string }) =>
  api.post<ApiResponse<PreviewPreferencesResponse>>(`${base(projectId)}/preferences/preview`, req);

// ── Inbox (admin dashboard view) ─────────────────────────────────────────────

export interface InboxItem {
  id: string;
  project_id: string;
  user_id: string;
  log_id?: string;
  batch_id?: string;
  title: string;
  body: string;
  action_url?: string;
  image_url?: string;
  icon?: string;
  category?: string;
  priority: 'low' | 'normal' | 'high' | 'urgent';
  is_read: boolean;
  read_at?: string;
  is_archived: boolean;
  archived_at?: string;
  is_starred: boolean;
  starred_at?: string;
  clicked: boolean;
  clicked_at?: string;
  deleted_at?: string;
  metadata?: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}

export interface InboxListResult {
  items: InboxItem[];
  total: number;
  unread_count: number;
  limit: number;
  offset: number;
}

export interface InboxCountResult {
  total: number;
  unread: number;
}

export interface InboxListParams {
  user_id?: string;            // omit for project-wide listing
  unread?: boolean;
  archived?: boolean;
  starred?: boolean;
  category?: string;
  search?: string;
  sort?: 'created_at_desc' | 'created_at_asc' | 'priority_desc' | 'priority_asc';
  created_after?: string;      // ISO 8601
  created_before?: string;     // ISO 8601
  limit?: number;
  offset?: number;
}

// Admin inbox routes proxy through /projects/:id/notifications/inbox/*
// user_id is optional — omitting returns project-wide items.
export const listInbox = (projectId: string, params?: InboxListParams) =>
  api.get<ApiResponse<InboxListResult>>(`${base(projectId)}/inbox`, { params });

// GET /inbox/users/:userId — user-scoped via URL param
export const listInboxByUser = (projectId: string, userId: string, params?: Omit<InboxListParams, 'user_id'>) =>
  api.get<ApiResponse<InboxListResult>>(`${base(projectId)}/inbox/users/${encodeURIComponent(userId)}`, { params });

export const getInboxItem = (projectId: string, id: string) =>
  api.get<ApiResponse<InboxItem>>(`${base(projectId)}/inbox/${id}`);

export const markInboxRead = (projectId: string, id: string) =>
  api.patch<ApiResponse<InboxItem>>(`${base(projectId)}/inbox/${id}/read`);

export const markInboxUnread = (projectId: string, id: string) =>
  api.patch<ApiResponse<void>>(`${base(projectId)}/inbox/${id}/unread`);

export const markAllInboxRead = (projectId: string, userId: string) =>
  api.patch<ApiResponse<void>>(`${base(projectId)}/inbox/read-all`, { user_id: userId });

export const archiveInboxItem = (projectId: string, id: string) =>
  api.patch<ApiResponse<void>>(`${base(projectId)}/inbox/${id}/archive`);

export const archiveAllInbox = (projectId: string, userId: string) =>
  api.patch<ApiResponse<void>>(`${base(projectId)}/inbox/archive-all`, { user_id: userId });

export const restoreInboxItem = (projectId: string, id: string) =>
  api.patch<ApiResponse<void>>(`${base(projectId)}/inbox/${id}/restore`);

export const starInboxItem = (projectId: string, id: string) =>
  api.patch<ApiResponse<void>>(`${base(projectId)}/inbox/${id}/star`);

export const unstarInboxItem = (projectId: string, id: string) =>
  api.patch<ApiResponse<void>>(`${base(projectId)}/inbox/${id}/unstar`);

export const deleteInboxItem = (projectId: string, id: string) =>
  api.delete<ApiResponse<void>>(`${base(projectId)}/inbox/${id}`);

export const permanentDeleteInboxItem = (projectId: string, id: string) =>
  api.delete<ApiResponse<void>>(`${base(projectId)}/inbox/${id}/permanent`);

export const deleteAllInbox = (projectId: string, userId: string) =>
  api.delete<ApiResponse<void>>(`${base(projectId)}/inbox/delete-all`, { data: { user_id: userId } });

export const getInboxCount = (projectId: string, userId?: string) =>
  api.get<ApiResponse<InboxCountResult>>(`${base(projectId)}/inbox/count`, { params: userId ? { user_id: userId } : undefined });

export const getInboxCategories = (projectId: string, userId?: string) =>
  api.get<ApiResponse<{ categories: string[] }>>(`${base(projectId)}/inbox/categories`, { params: userId ? { user_id: userId } : undefined });

export const getInboxHistory = (projectId: string, userId: string, params?: { limit?: number; offset?: number }) =>
  api.get<ApiResponse<InboxListResult>>(`${base(projectId)}/inbox/history`, { params: { user_id: userId, ...params } });

export const searchInbox = (projectId: string, userId: string, q: string, params?: { limit?: number; offset?: number }) =>
  api.get<ApiResponse<InboxListResult>>(`${base(projectId)}/inbox/search`, { params: { user_id: userId, q, ...params } });

export const trackInboxClick = (projectId: string, id: string) =>
  api.post<ApiResponse<void>>(`${base(projectId)}/inbox/${id}/click`);
