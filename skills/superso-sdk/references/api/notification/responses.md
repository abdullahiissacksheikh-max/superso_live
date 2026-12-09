# notification: responses

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## BroadcastResult

Root type-only export.

Evidence: `dist/src/notification/responses.d.ts:19`.

```ts
export interface BroadcastResult  {
  batch_id: string;
  status: string;
  total_count: number;
  sent_count: number;
}
```

## EventHistoryResult

Root type-only export.

Evidence: `dist/src/notification/responses.d.ts:75`.

```ts
export interface EventHistoryResult  {
  event: NotificationEvent;
  items: QueueItem[];
  total: number;
  limit: number;
  offset: number;
}
```

## EventTemplatesResult

Root type-only export.

Evidence: `dist/src/notification/responses.d.ts:83`.

```ts
export interface EventTemplatesResult  {
  items: EventTemplateMapping[];
  total: number;
}
```

## InboxActionResult

Root type-only export.

Evidence: `dist/src/notification/responses.d.ts:93`.

```ts
export interface InboxActionResult  {
  success: boolean;
  message?: string;
}
```

## InboxCountResult

Root type-only export.

Evidence: `dist/src/notification/responses.d.ts:88`.

```ts
export interface InboxCountResult  {
  total: number;
  unread: number;
}
```

## NotificationActionResult

Root type-only export.

Evidence: `dist/src/notification/responses.d.ts:98`.

```ts
export interface NotificationActionResult  {
  success: boolean;
  message?: string;
}
```

## NotificationSendResult

Root type-only export.

Evidence: `dist/src/notification/responses.d.ts:10`.

```ts
export interface NotificationSendResult  {
  log_id: string;
  queue_id: string;
  status: string;
  provider: NotificationProviderName;
  provider_response?: string;
  execution_time_ms: number;
}
```

## PreferencePreviewResult

Root type-only export.

Evidence: `dist/src/notification/responses.d.ts:109`.

```ts
export interface PreferencePreviewResult  {
  will_receive: boolean;
  blocked_by?: string;
  channels: Record<string, boolean>;
  notes: string[];
}
```

## PreferenceResetResult

Root type-only export.

Evidence: `dist/src/notification/responses.d.ts:103`.

```ts
export type PreferenceResetResult = Record<string, unknown>;
```

## SkippedChannel

Root type-only export.

Evidence: `dist/src/notification/responses.d.ts:48`.

```ts
export interface SkippedChannel  {
  channel: NotificationChannel;
  reason: string;
}
```

## TriggerDelivery

Root type-only export.

Evidence: `dist/src/notification/responses.d.ts:26`.

```ts
export interface TriggerDelivery  {
  channel: NotificationChannel;
  template_slug: string;
  log_id: string;
  status: string;
  provider: NotificationProviderName;
}
```

## TriggerDryRunDelivery

Root type-only export.

Evidence: `dist/src/notification/responses.d.ts:34`.

```ts
export interface TriggerDryRunDelivery  {
  channel: NotificationChannel;
  template_slug: string;
  rendered_subject?: string;
  rendered_body?: string;
  status: string;
  warnings?: string[];
}
```

## TriggerResult

Root type-only export.

Evidence: `dist/src/notification/responses.d.ts:53`.

```ts
export interface TriggerResult  {
  event_id: string;
  event_key: string;
  recipient_id?: string;
  is_dry_run?: boolean;
  channels_triggered?: NotificationChannel[];
  channels_skipped?: SkippedChannel[];
  deliveries: (TriggerDelivery | TriggerDryRunDelivery)[];
  execution_time_ms?: number;
}
```
