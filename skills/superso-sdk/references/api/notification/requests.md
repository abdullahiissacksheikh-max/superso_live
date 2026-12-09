# notification: requests

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## AnalyticsParams

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:303`.

```ts
export interface AnalyticsParams  {
  days?: number;
  channel?: NotificationChannel | 'all';
}
```

## BroadcastRequest

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:25`.

```ts
export interface BroadcastRequest  {
  target_mode?: BroadcastTargetMode;
  channel: NotificationChannel;
  recipient_ids?: string[];
  template_id?: string;
  subject?: string;
  body?: string;
  variables?: Record<string, unknown>;
  metadata?: Record<string, unknown>;
}
```

## DeviceListParams

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:237`.

```ts
export interface DeviceListParams  {
  user_id?: string;
  limit?: number;
  offset?: number;
}
```

## DeviceRegisterRequest

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:224`.

```ts
export interface DeviceRegisterRequest  {
  user_id?: string;
  device_token: string;
  platform: DevicePlatform;
  provider?: DeviceProviderName;
  app_version?: string;
  device_model?: string;
}
```

## DeviceUpdateRequest

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:243`.

```ts
export interface DeviceUpdateRequest  {
  device_token?: string;
  app_version?: string;
  device_model?: string;
}
```

## EventCreateRequest

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:162`.

```ts
export interface EventCreateRequest  {
  event_key: string;
  name: string;
  description?: string;
  category?: string;
  is_active?: boolean;
  templates?: EventTemplateMappingInput[];
}
```

## EventHistoryParams

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:196`.

```ts
export interface EventHistoryParams  {
  limit?: number;
  offset?: number;
}
```

## EventListParams

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:150`.

```ts
export interface EventListParams  {
  is_active?: boolean;
  category?: string;
  limit?: number;
  offset?: number;
}
```

## EventStatusUpdateRequest

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:179`.

```ts
export interface EventStatusUpdateRequest  {
  active: boolean;
}
```

## EventTemplateMappingInput

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:145`.

```ts
export interface EventTemplateMappingInput  {
  channel: NotificationChannel;
  template_slug: string;
}
```

## EventTestRequest

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:188`.

```ts
export interface EventTestRequest  {
  recipient_id: string;
  recipient_ref?: string;
  context?: Record<string, unknown>;
  channels?: NotificationChannel[];
  dry_run?: boolean;
}
```

## EventUpdateRequest

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:171`.

```ts
export interface EventUpdateRequest  {
  name?: string;
  description?: string;
  category?: string;
  is_active?: boolean;
  templates?: EventTemplateMappingInput[];
}
```

## InboxCategoriesParams

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:67`.

```ts
export interface InboxCategoriesParams  {
  user_id?: string;
}
```

## InboxCountParams

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:63`.

```ts
export interface InboxCountParams  {
  user_id?: string;
}
```

## InboxHistoryParams

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:71`.

```ts
export interface InboxHistoryParams  {
  user_id?: string;
  limit?: number;
  offset?: number;
}
```

## InboxListParams

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:49`.

```ts
export interface InboxListParams  {
  user_id?: string;
  limit?: number;
  offset?: number;
  unread?: boolean;
  archived?: boolean;
  starred?: boolean;
  category?: string;
  search?: string;
  sort?: InboxSort;
  created_after?: string;
  created_before?: string;
}
```

## InboxSearchParams

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:77`.

```ts
export interface InboxSearchParams  {
  user_id?: string;
  q: string;
  limit?: number;
  offset?: number;
}
```

## InboxUserScopedRequest

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:84`.

```ts
export interface InboxUserScopedRequest  {
  user_id?: string;
}
```

## NotificationSendRequest

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:8`.

```ts
export interface NotificationSendRequest  {
  channel: NotificationChannel;
  recipient_id: string;
  recipient_ref?: string;
  template_id?: string;
  subject?: string;
  body?: string;
  variables?: Record<string, unknown>;
  context?: Record<string, unknown>;
  action_url?: string;
  image_url?: string;
  icon?: string;
  category?: string;
  scheduled_for?: string;
  metadata?: Record<string, unknown>;
}
```

## PreferenceGetParams

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:264`.

```ts
export interface PreferenceGetParams  {
  user_id?: string;
}
```

## PreferenceListParams

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:252`.

```ts
export interface PreferenceListParams  {
  search?: string;
  channel?: NotificationChannel;
  enabled?: boolean;
  limit?: number;
  offset?: number;
}
```

## PreferencePreviewRequest

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:293`.

```ts
export interface PreferencePreviewRequest  {
  user_id?: string;
  channel?: NotificationChannel;
  category?: string;
}
```

## PreferenceResetRequest

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:299`.

```ts
export interface PreferenceResetRequest  {
  user_id?: string;
}
```

## PreferenceUpdateRequest

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:272`.

```ts
export interface PreferenceUpdateRequest  {
  user_id?: string;
  receive_notifications?: boolean;
  inapp_enabled?: boolean;
  push_enabled?: boolean;
  email_enabled?: boolean;
  sms_enabled?: boolean;
  quiet_hours_enabled?: boolean;
  quiet_hours_start?: string;
  quiet_hours_end?: string;
  timezone?: string;
  delivery_frequency?: DeliveryFrequency;
  sound_settings?: SoundSetting;
  badge_enabled?: boolean;
}
```

## QueueListParams

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:204`.

```ts
export interface QueueListParams  {
  status?: QueueStatus;
  channel?: NotificationChannel;
  source?: NotificationSource;
  provider?: NotificationProviderName;
  template_id?: string;
  search?: string;
  date_from?: string;
  date_to?: string;
  sort_by?: QueueSortBy;
  sort_dir?: SortDirection;
  limit?: number;
  offset?: number;
}
```

## ScheduleCreateRequest

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:120`.

```ts
export interface ScheduleCreateRequest  {
  name: string;
  channel: NotificationChannel;
  template_id?: string;
  recipient_type: ScheduleRecipientType;
  recipient_ref?: string;
  schedule_type: ScheduleType;
  cron_expression?: string;
  run_at?: string;
  timezone?: string;
  max_runs?: number;
  variables?: Record<string, unknown>;
  context?: Record<string, unknown>;
}
```

## ScheduleListParams

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:114`.

```ts
export interface ScheduleListParams  {
  status?: ScheduleStatus;
  limit?: number;
  offset?: number;
}
```

## ScheduleStatusUpdate

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:143`.

```ts
export type ScheduleStatusUpdate = 'active' | 'paused' | 'cancelled';
```

## ScheduleUpdateRequest

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:135`.

```ts
export interface ScheduleUpdateRequest  {
  name?: string;
  cron_expression?: string;
  status?: ScheduleStatusUpdate;
  max_runs?: number;
  variables?: Record<string, unknown>;
}
```

## TemplateCreateRequest

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:94`.

```ts
export interface TemplateCreateRequest  {
  name: string;
  slug: string;
  channel: NotificationChannel;
  subject?: string;
  body: string;
  variables?: TemplateVariable[];
  is_active?: boolean;
}
```

## TemplateListParams

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:88`.

```ts
export interface TemplateListParams  {
  channel?: NotificationChannel;
  limit?: number;
  offset?: number;
}
```

## TemplateUpdateRequest

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:104`.

```ts
export interface TemplateUpdateRequest  {
  name?: string;
  slug?: string;
  channel?: NotificationChannel;
  subject?: string;
  body?: string;
  variables?: TemplateVariable[];
  is_active?: boolean;
}
```

## TriggerRequest

Root type-only export.

Evidence: `dist/src/notification/requests.d.ts:36`.

```ts
export interface TriggerRequest  {
  event_key: string;
  recipient_id: string;
  recipient_ref?: string;
  context?: Record<string, unknown>;
  dry_run?: boolean;
  channels?: NotificationChannel[];
}
```
