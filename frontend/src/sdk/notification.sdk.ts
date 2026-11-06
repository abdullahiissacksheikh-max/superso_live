/**
 * Superso Notification SDK
 *
 * External TypeScript/JavaScript client SDK for the Superso Notification Engine.
 * Designed for React, React Native, Next.js, Node.js, Electron, and any JS runtime.
 *
 * Usage:
 *   import { SupersoNotification } from '@/sdk/notification.sdk';
 *   const notification = new SupersoNotification({ apiKey: 'your-key', baseURL: 'https://api.superso.live' });
 *   await notification.send({ channel: 'email', recipientId: 'user-1', body: 'Hello!' });
 */

// ─── Types ────────────────────────────────────────────────────────────────────

export type NotificationChannel = 'inapp' | 'push' | 'email' | 'sms';
export type NotificationPriority = 'low' | 'normal' | 'high' | 'urgent';
export type NotificationStatus = 'pending' | 'sent' | 'delivered' | 'failed' | 'read' | 'clicked';

export interface SupersoNotificationConfig {
  /** Your project's SDK API key */
  apiKey: string;
  /** Base URL of your Superso backend (no trailing slash) */
  baseURL: string;
  /** Request timeout in milliseconds (default: 10000) */
  timeout?: number;
}

export interface SendOptions {
  /** Delivery channel */
  channel: NotificationChannel;
  /** Your internal user ID */
  recipientId: string;
  /** Channel-specific address: email, phone number, device token. Falls back to recipientId if omitted */
  recipientRef?: string;
  /** Template slug to use — overrides subject/body if provided */
  templateSlug?: string;
  /** Subject line (email) or push title */
  subject?: string;
  /** Notification body */
  body?: string;
  /** Template variable values */
  variables?: Record<string, string>;
  /** Deep-link URL (in-app, push) */
  actionUrl?: string;
  /** Delivery priority */
  priority?: NotificationPriority;
  /** Seconds until this notification expires (TTL) */
  ttl?: number;
  /** ISO 8601 datetime — schedule for future delivery */
  scheduleAt?: string;
}

export interface SendResult {
  logId: string;
  status: NotificationStatus | string;
  provider: string;
  message: string;
}

export interface BroadcastOptions {
  channel: NotificationChannel;
  /** Send to specific recipients. Omit for global broadcast */
  recipientIds?: string[];
  templateSlug?: string;
  subject?: string;
  body?: string;
  variables?: Record<string, string>;
  actionUrl?: string;
}

export interface BroadcastResult {
  batchId: string;
  total: number;
  status: string;
}

export interface ScheduleOptions {
  name: string;
  channel: NotificationChannel;
  templateSlug?: string;
  recipientId?: string;
  /** Standard 5-field cron expression for recurring schedules */
  cronExpression?: string;
  /** ISO 8601 datetime for one-time schedules */
  runAt?: string;
  variables?: Record<string, string>;
  maxRuns?: number;
}

export interface ScheduleResult {
  scheduleId: string;
  name: string;
  status: string;
  nextRunAt?: string;
}

export interface Notification {
  id: string;
  channel: NotificationChannel;
  subject: string;
  body: string;
  actionUrl?: string;
  status: NotificationStatus | string;
  isRead: boolean;
  sentAt: string;
  deliveredAt?: string;
  openedAt?: string;
}

export interface InAppNotification {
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

export interface InboxResult {
  items: InAppNotification[];
  total: number;
  unread_count: number;
  limit: number;
  offset: number;
}

export interface InboxCount {
  total: number;
  unread: number;
}

export interface InboxListOptions {
  limit?: number;
  offset?: number;
  unread?: boolean;
  archived?: boolean;
  starred?: boolean;
  category?: string;
  search?: string;
}

export interface NotificationPreferences {
  inappEnabled: boolean;
  pushEnabled: boolean;
  emailEnabled: boolean;
  smsEnabled: boolean;
  quietHoursStart?: string;
  quietHoursEnd?: string;
  timezone?: string;
}

export interface Template {
  id: string;
  name: string;
  slug: string;
  channel: NotificationChannel;
  subject: string;
  body: string;
  variables: TemplateVariable[];
  isActive: boolean;
}

export interface TemplateVariable {
  name: string;
  required: boolean;
  default: string;
}

export interface RenderedTemplate {
  subject: string;
  body: string;
}

export interface Channel {
  channel: NotificationChannel;
  enabled: boolean;
  provider: string;
}

export interface NotificationList {
  items: Notification[];
  total: number;
}

// ─── HTTP client ──────────────────────────────────────────────────────────────

class SDKError extends Error {
  readonly statusCode: number;
  readonly code?: string;
  constructor(message: string, statusCode: number, code?: string) {
    super(message);
    this.statusCode = statusCode;
    this.code = code;
    this.name = 'SDKError';
  }
}

async function request<T>(
  baseURL: string,
  apiKey: string,
  method: string,
  path: string,
  body?: unknown,
  params?: Record<string, string | number | boolean | undefined>,
  timeout = 10000,
): Promise<T> {
  const url = new URL(`${baseURL}${path}`);
  if (params) {
    Object.entries(params).forEach(([k, v]) => {
      if (v !== undefined) url.searchParams.set(k, String(v));
    });
  }

  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), timeout);

  try {
    const res = await fetch(url.toString(), {
      method,
      headers: {
        'Content-Type': 'application/json',
        'X-API-Key': apiKey,
      },
      body: body ? JSON.stringify(body) : undefined,
      signal: controller.signal,
    });

    const json = await res.json() as { success: boolean; data?: T; message?: string; error?: { message?: string; code?: string } };

    if (!res.ok || !json.success) {
      throw new SDKError(
        json.error?.message ?? json.message ?? `Request failed: ${res.status}`,
        res.status,
        json.error?.code,
      );
    }

    return json.data as T;
  } finally {
    clearTimeout(timer);
  }
}

// ─── Templates sub-client ────────────────────────────────────────────────────

class TemplatesClient {
  private readonly base: string;
  private readonly key: string;
  private readonly timeout: number;
  constructor(base: string, key: string, timeout: number) {
    this.base = base;
    this.key = key;
    this.timeout = timeout;
  }

  private req<T>(method: string, path: string, body?: unknown, params?: Record<string, string | number | boolean | undefined>) {
    return request<T>(this.base, this.key, method, path, body, params, this.timeout);
  }

  /** List all active templates, optionally filtered by channel */
  list(channel?: NotificationChannel): Promise<Template[]> {
    return this.req<Template[]>('GET', '/v1/notifications/templates', undefined, { channel });
  }

  /** Render a template with variables without sending */
  render(slug: string, variables: Record<string, string>): Promise<RenderedTemplate> {
    return this.req<RenderedTemplate>('POST', `/v1/notifications/templates/${slug}/render`, { variables });
  }
}

// ─── Channels sub-client ─────────────────────────────────────────────────────

class ChannelsClient {
  private readonly base: string;
  private readonly key: string;
  private readonly timeout: number;
  constructor(base: string, key: string, timeout: number) {
    this.base = base;
    this.key = key;
    this.timeout = timeout;
  }

  /** List all channels and their enabled state for this project */
  list(): Promise<Channel[]> {
    return request<Channel[]>(this.base, this.key, 'GET', '/v1/notifications/channels', undefined, undefined, this.timeout);
  }
}

// ─── Settings sub-client ─────────────────────────────────────────────────────

class SettingsClient {
  private readonly base: string;
  private readonly key: string;
  private readonly timeout: number;
  constructor(base: string, key: string, timeout: number) {
    this.base = base;
    this.key = key;
    this.timeout = timeout;
  }

  /** Get notification settings for this project */
  get(): Promise<NotificationPreferences> {
    return request<NotificationPreferences>(this.base, this.key, 'GET', '/v1/notifications/settings', undefined, undefined, this.timeout);
  }
}

// ─── Helpers ─────────────────────────────────────────────────────────────────

/**
 * Converts an HTML datetime-local value ("YYYY-MM-DDTHH:MM") to RFC3339
 * ("YYYY-MM-DDTHH:MM:SSZ") as required by the Go backend.
 * Values that already carry a timezone offset or 'Z' suffix are returned as-is.
 * Returns undefined when the input is empty or falsy.
 */
function toRFC3339(value: string | undefined): string | undefined {
  if (!value) return undefined;
  if (value.includes('Z') || value.includes('+') || value.includes('-', 11)) {
    // Already has timezone info (offset or Z) — pass through unchanged.
    // The `11` offset skips the date portion ("2026-07-15") so we only
    // check for '-' in the time portion (e.g. "+05:30" is a positive offset
    // and "-05:00" is a negative offset that starts after position 10).
    return value;
  }
  // Append seconds + UTC marker: "2026-07-15T08:24" → "2026-07-15T08:24:00Z"
  return `${value}:00Z`;
}

// ─── Main SDK class ───────────────────────────────────────────────────────────

export class SupersoNotification {
  private readonly base: string;
  private readonly key: string;
  private readonly timeout: number;

  /** Template management sub-client */
  readonly templates: TemplatesClient;
  /** Channel info sub-client */
  readonly channels: ChannelsClient;
  /** Project settings sub-client */
  readonly settings: SettingsClient;

  constructor(config: SupersoNotificationConfig) {
    this.base = config.baseURL.replace(/\/$/, '');
    this.key = config.apiKey;
    this.timeout = config.timeout ?? 10_000;
    this.templates = new TemplatesClient(this.base, this.key, this.timeout);
    this.channels = new ChannelsClient(this.base, this.key, this.timeout);
    this.settings = new SettingsClient(this.base, this.key, this.timeout);
  }

  private req<T>(method: string, path: string, body?: unknown, params?: Record<string, string | number | boolean | undefined>) {
    return request<T>(this.base, this.key, method, path, body, params, this.timeout);
  }

  // ── Core send ─────────────────────────────────────────────────────────────

  /**
   * Send a single notification to one recipient.
   *
   * @example
   * await notification.send({
   *   channel: 'email',
   *   recipientId: 'user-123',
   *   recipientRef: 'user@example.com',
   *   templateSlug: 'welcome-email',
   *   variables: { firstName: 'Alice' },
   * });
   */
  async send(options: SendOptions): Promise<SendResult> {
    const raw = await this.req<{
      log_id: string; status: string; provider: string; message: string;
    }>('POST', '/v1/notifications/send', {
      channel: options.channel,
      recipient_id: options.recipientId,
      recipient_ref: options.recipientRef,
      template_slug: options.templateSlug,
      subject: options.subject,
      body: options.body,
      variables: options.variables,
      action_url: options.actionUrl,
      priority: options.priority,
      ttl: options.ttl,
      schedule_at: toRFC3339(options.scheduleAt),
    });
    return { logId: raw.log_id, status: raw.status as NotificationStatus, provider: raw.provider, message: raw.message };
  }

  /**
   * Send the same notification to many recipients at once (async batch).
   *
   * @example
   * await notification.sendBulk({
   *   channel: 'push',
   *   recipientIds: ['user-1', 'user-2'],
   *   subject: 'New update',
   *   body: 'Version 2.0 is here!',
   * });
   */
  async sendBulk(options: BroadcastOptions): Promise<BroadcastResult> {
    const raw = await this.req<{ batch_id: string; total: number; status: string }>(
      'POST', '/v1/notifications/broadcast', {
        channel: options.channel,
        recipient_ids: options.recipientIds ?? [],
        template_slug: options.templateSlug,
        subject: options.subject,
        body: options.body,
        variables: options.variables,
        action_url: options.actionUrl,
      },
    );
    return { batchId: raw.batch_id, total: raw.total, status: raw.status };
  }

  /**
   * Schedule a notification for future or recurring delivery.
   *
   * @example
   * // One-time
   * await notification.schedule({ name: 'Reminder', channel: 'email', recipientId: 'user-1', runAt: '2026-08-01T09:00:00Z' });
   *
   * // Recurring every Monday at 9am
   * await notification.schedule({ name: 'Weekly digest', channel: 'email', cronExpression: '0 9 * * 1' });
   */
  async schedule(options: ScheduleOptions): Promise<ScheduleResult> {
    const raw = await this.req<{ id: string; name: string; status: string; next_run_at?: string }>(
      'POST', '/v1/notifications/schedules', {
        name: options.name,
        channel: options.channel,
        template_slug: options.templateSlug,
        recipient_ref: options.recipientId,
        cron_expression: options.cronExpression,
        run_at: options.runAt,
        schedule_type: options.cronExpression ? 'recurring' : 'once',
        variables: options.variables,
        max_runs: options.maxRuns,
      },
    );
    return { scheduleId: raw.id, name: raw.name, status: raw.status, nextRunAt: raw.next_run_at };
  }

  /**
   * Cancel a scheduled notification by its schedule ID.
   */
  cancel(scheduleId: string): Promise<void> {
    return this.req<void>('DELETE', `/v1/notifications/schedules/${scheduleId}`);
  }

  // ── Inbox ────────────────────────────────────────────────────────────────

  /**
   * List in-app notifications for a user with filtering support.
   */
  list(userId: string, options?: InboxListOptions): Promise<InboxResult> {
    return this.req<InboxResult>('GET', '/v1/notifications/inbox', undefined, {
      user_id: userId,
      limit: options?.limit,
      offset: options?.offset,
      unread: options?.unread,
      archived: options?.archived,
      starred: options?.starred,
      category: options?.category,
      search: options?.search,
    });
  }

  /**
   * Get a single in-app notification by ID.
   */
  get(notificationId: string): Promise<InAppNotification> {
    return this.req<InAppNotification>('GET', `/v1/notifications/inbox/${notificationId}`);
  }

  /**
   * Get total and unread counts for a user's inbox.
   */
  count(userId: string): Promise<InboxCount> {
    return this.req<InboxCount>('GET', '/v1/notifications/inbox/count', undefined, { user_id: userId });
  }

  /**
   * Get distinct category values in the user's inbox.
   */
  async categories(userId: string): Promise<string[]> {
    const r = await this.req<{ categories: string[] }>('GET', '/v1/notifications/inbox/categories', undefined, { user_id: userId });
    return r.categories ?? [];
  }

  /**
   * Full-text search over notification title and body.
   */
  search(userId: string, q: string, options?: { limit?: number; offset?: number }): Promise<InboxResult> {
    return this.req<InboxResult>('GET', '/v1/notifications/inbox/search', undefined, {
      user_id: userId, q, limit: options?.limit, offset: options?.offset,
    });
  }

  /**
   * Retrieve complete history including archived and deleted items (audit trail).
   */
  history(userId: string, options?: { limit?: number; offset?: number }): Promise<InboxResult> {
    return this.req<InboxResult>('GET', '/v1/notifications/inbox/history', undefined, {
      user_id: userId, limit: options?.limit, offset: options?.offset,
    });
  }

  /**
   * Mark a single notification as read.
   */
  markRead(notificationId: string): Promise<InAppNotification> {
    return this.req<InAppNotification>('PATCH', `/v1/notifications/inbox/${notificationId}/read`);
  }

  /**
   * Mark a single notification as unread.
   */
  markUnread(notificationId: string): Promise<void> {
    return this.req<void>('PATCH', `/v1/notifications/inbox/${notificationId}/unread`);
  }

  /**
   * Mark all in-app notifications as read for a user.
   */
  markAllRead(userId: string): Promise<void> {
    return this.req<void>('PATCH', '/v1/notifications/inbox/read-all', { user_id: userId });
  }

  /**
   * Star a notification (pin to top of starred view).
   */
  star(notificationId: string): Promise<void> {
    return this.req<void>('PATCH', `/v1/notifications/inbox/${notificationId}/star`);
  }

  /**
   * Unstar a notification.
   */
  unstar(notificationId: string): Promise<void> {
    return this.req<void>('PATCH', `/v1/notifications/inbox/${notificationId}/unstar`);
  }

  /**
   * Archive a notification (moves it to the archived view).
   */
  archive(notificationId: string): Promise<void> {
    return this.req<void>('PATCH', `/v1/notifications/inbox/${notificationId}/archive`);
  }

  /**
   * Archive all active inbox items for a user.
   */
  archiveAll(userId: string): Promise<void> {
    return this.req<void>('PATCH', '/v1/notifications/inbox/archive-all', { user_id: userId });
  }

  /**
   * Restore an archived notification back to the active inbox.
   */
  restore(notificationId: string): Promise<void> {
    return this.req<void>('PATCH', `/v1/notifications/inbox/${notificationId}/restore`);
  }

  /**
   * Soft-delete a notification (hidden from inbox, preserved in history).
   */
  delete(notificationId: string): Promise<void> {
    return this.req<void>('DELETE', `/v1/notifications/inbox/${notificationId}`);
  }

  /**
   * Permanently delete a notification (irreversible, removes from database).
   */
  permanentDelete(notificationId: string): Promise<void> {
    return this.req<void>('DELETE', `/v1/notifications/inbox/${notificationId}/permanent`);
  }

  /**
   * Soft-delete all inbox items for a user.
   */
  deleteAll(userId: string): Promise<void> {
    return this.req<void>('DELETE', '/v1/notifications/inbox/delete-all', { user_id: userId });
  }

  /**
   * Track a CTA click on a notification (idempotent — only records the first click).
   */
  click(notificationId: string): Promise<void> {
    return this.req<void>('POST', `/v1/notifications/inbox/${notificationId}/click`);
  }

  // ── Device registration ────────────────────────────────────────────────

  /**
   * Register a push device token for a user.
   *
   * @example
   * await notification.registerDevice({
   *   userId: 'user-123',
   *   token: 'fcm-device-token',
   *   platform: 'android',
   * });
   */
  registerDevice(opts: { userId: string; token: string; platform: 'android' | 'ios' | 'web'; appVersion?: string }): Promise<{ deviceId: string }> {
    return this.req<{ deviceId: string }>('POST', '/v1/notifications/devices', {
      user_id: opts.userId,
      token: opts.token,
      platform: opts.platform,
      app_version: opts.appVersion,
    });
  }

  /**
   * Deactivate a push device token (e.g. on logout).
   */
  deregisterDevice(deviceId: string): Promise<void> {
    return this.req<void>('DELETE', `/v1/notifications/devices/${deviceId}`);
  }

  // ── User preferences ──────────────────────────────────────────────────

  /**
   * Get notification preferences for a user.
   */
  async getPreferences(userId: string): Promise<NotificationPreferences> {
    const raw = await this.req<{
      inapp_enabled: boolean; push_enabled: boolean; email_enabled: boolean; sms_enabled: boolean;
      quiet_hours_start?: string; quiet_hours_end?: string; timezone?: string;
    }>('GET', '/v1/notifications/preferences', undefined, { user_id: userId });
    return {
      inappEnabled: raw.inapp_enabled,
      pushEnabled: raw.push_enabled,
      emailEnabled: raw.email_enabled,
      smsEnabled: raw.sms_enabled,
      quietHoursStart: raw.quiet_hours_start,
      quietHoursEnd: raw.quiet_hours_end,
      timezone: raw.timezone,
    };
  }

  /**
   * Update notification preferences for a user.
   *
   * @example
   * await notification.updatePreferences('user-123', {
   *   smsEnabled: false,
   *   quietHoursStart: '22:00',
   *   quietHoursEnd: '08:00',
   * });
   */
  updatePreferences(userId: string, prefs: Partial<NotificationPreferences>): Promise<void> {
    return this.req<void>('PATCH', '/v1/notifications/preferences', {
      user_id: userId,
      inapp_enabled: prefs.inappEnabled,
      push_enabled: prefs.pushEnabled,
      email_enabled: prefs.emailEnabled,
      sms_enabled: prefs.smsEnabled,
      quiet_hours_start: prefs.quietHoursStart,
      quiet_hours_end: prefs.quietHoursEnd,
      timezone: prefs.timezone,
    });
  }
}

// ─── Factory shorthand ────────────────────────────────────────────────────────

/**
 * Create a new Superso Notification client.
 *
 * @example
 * import { createNotificationClient } from '@/sdk/notification.sdk';
 *
 * export const notification = createNotificationClient({
 *   apiKey: process.env.SUPERSO_API_KEY!,
 *   baseURL: 'https://api.superso.live',
 * });
 */
export function createNotificationClient(config: SupersoNotificationConfig): SupersoNotification {
  return new SupersoNotification(config);
}

export { SDKError };
export default SupersoNotification;
