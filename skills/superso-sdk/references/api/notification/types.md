# notification: types

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## Analytics

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:411`.

```ts
export interface Analytics  {
  total_sent: number;
  total_delivered: number;
  total_failed: number;
  total_skipped: number;
  total_opened: number;
  total_clicked: number;
  delivery_rate: number;
  success_rate: number;
  average_delivery_time_ms: number;
  queue_size: number;
  active_channels: number;
  daily: AnalyticsDailyEntry[];
  by_channel: Partial<Record<NotificationChannel, AnalyticsChannelStats>>;
  queue: AnalyticsQueueStats;
  funnel: AnalyticsFunnel;
  failure_breakdown: AnalyticsFailureBreakdown;
  top_templates: AnalyticsTopTemplate[];
  top_events: AnalyticsTopEvent[];
  by_category: Record<string, AnalyticsCategoryStats>;
  performance: AnalyticsPerformance;
}
```

## AnalyticsCategoryStats

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:397`.

```ts
export interface AnalyticsCategoryStats  {
  sent: number;
  delivered: number;
  failed: number;
  delivery_rate: number;
}
```

## AnalyticsChannelStats

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:339`.

```ts
export interface AnalyticsChannelStats  {
  sent: number;
  delivered: number;
  failed: number;
  skipped: number;
  delivery_rate: number;
  average_delivery_time_ms: number;
}
```

## AnalyticsDailyEntry

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:347`.

```ts
export interface AnalyticsDailyEntry  {
  date: string;
  channel: NotificationChannel;
  sent: number;
  delivered: number;
  failed: number;
  skipped: number;
  delivery_rate: number;
  average_delivery_time: number;
}
```

## AnalyticsFailureBreakdown

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:372`.

```ts
export interface AnalyticsFailureBreakdown  {
  provider_error?: number;
  channel_disabled?: number;
  channel_not_configured?: number;
  template_not_found?: number;
  invalid_token?: number;
  no_device?: number;
  quiet_hours?: number;
  render_error?: number;
  user_preference_disabled?: number;
}
```

## AnalyticsFunnel

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:364`.

```ts
export interface AnalyticsFunnel  {
  triggered: number;
  queued: number;
  processing: number;
  delivered: number;
  failed: number;
  skipped: number;
}
```

## AnalyticsPerformance

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:403`.

```ts
export interface AnalyticsPerformance  {
  average_delivery_time_ms: number;
  fastest_channel: NotificationChannel;
  slowest_channel: NotificationChannel;
  peak_hour: number;
  highest_volume_day: string;
}
```

## AnalyticsQueueStats

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:357`.

```ts
export interface AnalyticsQueueStats  {
  pending: number;
  processing: number;
  completed: number;
  failed: number;
  retried: number;
}
```

## AnalyticsTopEvent

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:391`.

```ts
export interface AnalyticsTopEvent  {
  event_key: string;
  event_name: string;
  trigger_count: number;
  delivery_rate: number;
}
```

## AnalyticsTopTemplate

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:383`.

```ts
export interface AnalyticsTopTemplate  {
  template_id: string;
  template_name: string;
  slug: string;
  channel: NotificationChannel;
  total_sent: number;
  delivery_rate: number;
}
```

## BroadcastTargetMode

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:27`.

```ts
export type BroadcastTargetMode = 'device_users' | 'auth_users' | 'selected_users';
```

## ChannelDetail

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:319`.

```ts
export interface ChannelDetail  {
  channel: NotificationChannel;
  name: string;
  description: string;
  enabled: boolean;
}
```

## DeliveryFrequency

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:35`.

```ts
export type DeliveryFrequency = 'immediately' | 'hourly_digest' | 'daily_digest' | 'weekly_digest';
```

## DeliveryFrequencyOption

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:313`.

```ts
export interface DeliveryFrequencyOption  {
  value: DeliveryFrequency;
  label: string;
  description: string;
}
```

## Device

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:263`.

```ts
export interface Device  {
  id: string;
  user_id: string;
  device_token: string;
  platform: DevicePlatform;
  provider?: DeviceProviderName;
  app_version?: string;
  device_model?: string;
  is_active?: boolean;
  created_at: string;
  updated_at: string;
}
```

## DevicePlatform

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:39`.

```ts
export type DevicePlatform = 'android' | 'ios' | 'web';
```

## DeviceProviderName

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:41`.

```ts
export type DeviceProviderName = 'fcm' | 'apns';
```

## EventTemplateMapping

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:130`.

```ts
export interface EventTemplateMapping  {
  channel: NotificationChannel;
  template_slug: string;
  template_id?: string;
  template_name?: string;
  is_template_active: boolean;
}
```

## InboxItem

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:67`.

```ts
export interface InboxItem  {
  id: string;
  project_id: string;
  user_id: string;
  log_id?: string | null;
  batch_id?: string | null;
  source?: NotificationSource;
  title: string;
  body: string;
  category?: string | null;
  priority: NotificationPriority;
  action_url?: string | null;
  icon?: string | null;
  icon_url?: string | null;
  image_url?: string | null;
  metadata?: Record<string, unknown> | null;
  is_read: boolean;
  is_archived: boolean;
  is_starred: boolean;
  is_deleted?: boolean;
  click_count?: number;
  clicked?: boolean;
  clicked_at?: string | null;
  read_at?: string | null;
  archived_at?: string | null;
  starred_at?: string | null;
  deleted_at?: string | null;
  expires_at?: string | null;
  created_at: string;
  updated_at: string;
}
```

## InboxList

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:99`.

```ts
export interface InboxList extends NotificationPage<InboxItem>  {
  unread_count: number;
}
```

## InboxSort

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:43`.

```ts
export type InboxSort = 'created_at_desc' | 'created_at_asc' | 'priority_desc' | 'priority_asc';
```

## LanguageOption

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:301`.

```ts
export interface LanguageOption  {
  value: string;
  label: string;
}
```

## NotificationChannel

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:17`.

```ts
export type NotificationChannel = 'inapp' | 'push' | 'email' | 'sms';
```

## NotificationEvent

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:149`.

```ts
export interface NotificationEvent  {
  id: string;
  project_id: string;
  name: string;
  event_key: string;
  description?: string;
  category?: string;
  is_active: boolean;
  active: boolean;
  mapped_channels: NotificationChannel[];
  templates: EventTemplateMapping[];
  metadata?: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}
```

## NotificationLog

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:231`.

```ts
export type NotificationLog = QueueItem;
```

## NotificationPage

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:53`.

```ts
export interface NotificationPage<T>  {
  items: T[];
  total: number;
  limit: number;
  offset: number;
}
```

## NotificationPreference

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:276`.

```ts
export interface NotificationPreference  {
  id?: string;
  user_id: string;
  project_id?: string;
  receive_notifications: boolean;
  inapp_enabled: boolean;
  email_enabled: boolean;
  sms_enabled: boolean;
  push_enabled: boolean;
  timezone: string;
  delivery_frequency: DeliveryFrequency;
  quiet_hours_enabled: boolean;
  quiet_hours_start: string | null;
  quiet_hours_end: string | null;
  sound_settings?: SoundSetting;
  badge_enabled?: boolean;
  created_at?: string;
  updated_at: string;
}
```

## NotificationPriority

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:19`.

```ts
export type NotificationPriority = 'low' | 'normal' | 'high' | 'urgent';
```

## NotificationProviderName

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:25`.

```ts
export type NotificationProviderName = 'fcm' | 'apns' | 'resend' | 'africastalking' | 'hormuud' | 'inapp';
```

## NotificationSource

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:21`.

```ts
export type NotificationSource = 'manual' | 'event' | 'schedule' | 'broadcast' | 'sdk' | 'api' | 'system';
```

## PreferenceCategory

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:306`.

```ts
export interface PreferenceCategory  {
  key: string;
  name: string;
  enabled: boolean;
}
```

## Provider

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:338`.

```ts
export type Provider = ProviderConfig;
```

## ProviderConfig

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:327`.

```ts
export interface ProviderConfig  {
  provider: string;
  configured: boolean;
}
```

## ProviderConfigMap

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:332`.

```ts
export type ProviderConfigMap = Record<NotificationChannel, ProviderConfig>;
```

## ProviderStatusMap

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:334`.

```ts
export type ProviderStatusMap = Record<NotificationChannel, {
    configured: boolean;
}>;
```

## QueueItem

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:191`.

```ts
export interface QueueItem  {
  id: string;
  project_id: string;
  log_id: string | null;
  channel: NotificationChannel;
  provider: NotificationProviderName;
  recipient_id: string;
  recipient_ref: string;
  subject: string;
  body: string;
  template_id: string | null;
  template_name?: string;
  template_slug?: string;
  event_id: string | null;
  event_key?: string;
  schedule_id: string | null;
  broadcast_id: string | null;
  source: NotificationSource;
  payload?: Record<string, unknown>;
  status: QueueStatus;
  attempts: number;
  max_attempts: number;
  next_attempt_at?: string | null;
  started_at: string | null;
  completed_at: string | null;
  worker_id?: string;
  execution_time_ms?: number;
  provider_response?: string;
  last_error?: string;
  scheduled_for?: string | null;
  retry_delay_secs?: number;
  created_at: string;
  updated_at: string;
}
```

## QueueSortBy

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:45`.

```ts
export type QueueSortBy = 'created_at' | 'started_at' | 'completed_at' | 'status' | 'attempts' | 'channel';
```

## QueueStatistics

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:233`.

```ts
export interface QueueStatistics  {
  pending: number;
  processing: number;
  completed: number;
  failed: number;
  cancelled: number;
  total: number;
  by_channel: Partial<Record<NotificationChannel, number>>;
  by_source: Partial<Record<NotificationSource, number>>;
  by_provider: Partial<Record<NotificationProviderName, number>>;
}
```

## QueueStatus

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:23`.

```ts
export type QueueStatus = 'pending' | 'processing' | 'completed' | 'failed' | 'cancelled';
```

## QueueWorkerStatus

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:245`.

```ts
export interface QueueWorkerStatus  {
  running: boolean;
  worker_id: string;
  started_at: string;
  last_heartbeat: string;
  processed_total: number;
  processed_since_start: number;
  currently_processing: number;
}
```

## Schedule

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:167`.

```ts
export interface Schedule  {
  id: string;
  name: string;
  channel: NotificationChannel;
  template_id?: string | null;
  recipient_type: ScheduleRecipientType;
  recipient_ref?: string | null;
  schedule_type: ScheduleType;
  cron_expression?: string | null;
  run_at?: string | null;
  timezone?: string;
  max_runs?: number | null;
  status: ScheduleStatus;
  run_count: number;
  next_run_at?: string | null;
  last_run_at?: string | null;
  completed_at?: string | null;
  failed_at?: string | null;
  variables?: Record<string, unknown>;
  context?: Record<string, unknown>;
  created_at: string;
  updated_at: string;
}
```

## ScheduleRecipientType

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:29`.

```ts
export type ScheduleRecipientType = 'user' | 'device_users' | 'auth_users';
```

## ScheduleStatus

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:33`.

```ts
export type ScheduleStatus = 'active' | 'paused' | 'completed' | 'cancelled';
```

## ScheduleType

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:31`.

```ts
export type ScheduleType = 'once' | 'recurring';
```

## SortDirection

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:47`.

```ts
export type SortDirection = 'asc' | 'desc';
```

## SoundSetting

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:37`.

```ts
export type SoundSetting = 'default' | 'silent' | 'custom';
```

## Template

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:114`.

```ts
export interface Template  {
  id: string;
  name: string;
  slug: string;
  channel: NotificationChannel;
  subject?: string | null;
  body: string;
  variables?: TemplateVariable[];
  is_active: boolean;
  created_at: string;
  updated_at: string;
}
```

## TemplateVariable

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:107`.

```ts
export interface TemplateVariable  {
  key: string;
  description?: string;
  required?: boolean;
  default?: string;
}
```

## TimezoneOption

Root type-only export.

Evidence: `dist/src/notification/types.d.ts:296`.

```ts
export interface TimezoneOption  {
  value: string;
  label: string;
}
```
