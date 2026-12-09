# notification: interfaces

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## IAnalyticsModule

Root type-only export.

Evidence: `dist/src/notification/interfaces.d.ts:107`.

```ts
export interface IAnalyticsModule  {
  get(params?: AnalyticsParams): Promise<ApiResponse<Analytics>>;
}
```

## IDevicesModule

Root type-only export.

Evidence: `dist/src/notification/interfaces.d.ts:80`.

```ts
export interface IDevicesModule  {
  register(request: DeviceRegisterRequest): Promise<ApiResponse<Device>>;
  list(params?: DeviceListParams): Promise<ApiResponse<NotificationPage<Device>>>;
  update(deviceId: string, request: DeviceUpdateRequest): Promise<ApiResponse<Device>>;
  unregister(deviceId: string): Promise<ApiResponse<NotificationActionResult>>;
}
```

## IInboxModule

Root type-only export.

Evidence: `dist/src/notification/interfaces.d.ts:27`.

```ts
export interface IInboxModule  {
  list(params?: InboxListParams): Promise<ApiResponse<InboxList>>;
  listAll(params?: Omit<InboxListParams, 'user_id'>): Promise<ApiResponse<InboxList>>;
  get(id: string): Promise<ApiResponse<InboxItem>>;
  read(id: string): Promise<ApiResponse<InboxActionResult>>;
  unread(id: string): Promise<ApiResponse<InboxActionResult>>;
  readAll(userId?: string): Promise<ApiResponse<InboxActionResult>>;
  archive(id: string): Promise<ApiResponse<InboxActionResult>>;
  restore(id: string): Promise<ApiResponse<InboxActionResult>>;
  archiveAll(userId?: string): Promise<ApiResponse<InboxActionResult>>;
  star(id: string): Promise<ApiResponse<InboxActionResult>>;
  unstar(id: string): Promise<ApiResponse<InboxActionResult>>;
  click(id: string): Promise<ApiResponse<InboxActionResult>>;
  count(params?: InboxCountParams): Promise<ApiResponse<InboxCountResult>>;
  categories(params?: InboxCategoriesParams): Promise<ApiResponse<string[]>>;
  history(params?: InboxHistoryParams): Promise<ApiResponse<InboxList>>;
  search(params: InboxSearchParams): Promise<ApiResponse<InboxList>>;
  delete(id: string): Promise<ApiResponse<InboxActionResult>>;
  deletePermanent(id: string): Promise<ApiResponse<InboxActionResult>>;
  deleteAll(userId?: string): Promise<ApiResponse<InboxActionResult>>;
}
```

## INotificationBroadcastModule

Root type-only export.

Evidence: `dist/src/notification/interfaces.d.ts:21`.

```ts
export interface INotificationBroadcastModule  {
  broadcast(request: BroadcastRequest): Promise<ApiResponse<BroadcastResult>>;
}
```

## INotificationChannelsModule

Root type-only export.

Evidence: `dist/src/notification/interfaces.d.ts:99`.

```ts
export interface INotificationChannelsModule  {
  list(): Promise<ApiResponse<ChannelDetail[]>>;
  get(channel: NotificationChannel): Promise<ApiResponse<ChannelDetail>>;
}
```

## INotificationEventsModule

Root type-only export.

Evidence: `dist/src/notification/interfaces.d.ts:63`.

```ts
export interface INotificationEventsModule  {
  list(params?: EventListParams): Promise<ApiResponse<NotificationPage<NotificationEvent>>>;
  get(id: string): Promise<ApiResponse<NotificationEvent>>;
  create(request: EventCreateRequest): Promise<ApiResponse<NotificationEvent>>;
  update(id: string, request: EventUpdateRequest): Promise<ApiResponse<NotificationEvent>>;
  delete(id: string): Promise<ApiResponse<NotificationActionResult>>;
  mapTemplates(id: string, templates: EventTemplateMappingInput[]): Promise<ApiResponse<EventTemplateMapping[]>>;
  updateStatus(id: string, request: EventStatusUpdateRequest): Promise<ApiResponse<NotificationEvent>>;
  getHistory(id: string, params?: EventHistoryParams): Promise<ApiResponse<EventHistoryResult>>;
  templates(id: string): Promise<ApiResponse<EventTemplatesResult>>;
  test(id: string, request: EventTestRequest): Promise<ApiResponse<TriggerResult>>;
}
```

## IPreferencesModule

Root type-only export.

Evidence: `dist/src/notification/interfaces.d.ts:86`.

```ts
export interface IPreferencesModule  {
  listAll(params?: PreferenceListParams): Promise<ApiResponse<NotificationPage<NotificationPreference>>>;
  list(params?: PreferenceListParams): Promise<ApiResponse<NotificationPage<NotificationPreference>>>;
  get(params?: PreferenceGetParams): Promise<ApiResponse<NotificationPreference>>;
  update(request?: PreferenceUpdateRequest): Promise<ApiResponse<NotificationPreference>>;
  reset(request?: PreferenceResetRequest): Promise<ApiResponse<PreferenceResetResult>>;
  defaults(): Promise<ApiResponse<NotificationPreference>>;
  timezones(): Promise<ApiResponse<TimezoneOption[]>>;
  frequencies(): Promise<ApiResponse<DeliveryFrequencyOption[]>>;
  categories(userId?: string): Promise<ApiResponse<PreferenceCategory[]>>;
  languages(): Promise<ApiResponse<LanguageOption[]>>;
  preview(request?: PreferencePreviewRequest): Promise<ApiResponse<PreferencePreviewResult>>;
}
```

## IProvidersModule

Root type-only export.

Evidence: `dist/src/notification/interfaces.d.ts:103`.

```ts
export interface IProvidersModule  {
  list(): Promise<ApiResponse<ProviderConfigMap>>;
  status(): Promise<ApiResponse<ProviderStatusMap>>;
}
```

## IQueueModule

Root type-only export.

Evidence: `dist/src/notification/interfaces.d.ts:75`.

```ts
export interface IQueueModule  {
  list(params?: QueueListParams): Promise<ApiResponse<NotificationPage<QueueItem>>>;
  retry(id: string): Promise<ApiResponse<null>>;
  cancel(id: string): Promise<ApiResponse<NotificationActionResult>>;
}
```

## ISchedulesModule

Root type-only export.

Evidence: `dist/src/notification/interfaces.d.ts:56`.

```ts
export interface ISchedulesModule  {
  list(params?: ScheduleListParams): Promise<ApiResponse<NotificationPage<Schedule>>>;
  get(id: string): Promise<ApiResponse<Schedule>>;
  create(request: ScheduleCreateRequest): Promise<ApiResponse<Schedule>>;
  update(id: string, request: ScheduleUpdateRequest): Promise<ApiResponse<Schedule>>;
  delete(id: string): Promise<ApiResponse<NotificationActionResult>>;
}
```

## ISendModule

Root type-only export.

Evidence: `dist/src/notification/interfaces.d.ts:12`.

```ts
export interface ISendModule  {
  send(request: NotificationSendRequest): Promise<ApiResponse<NotificationSendResult>>;
}
```

## ITemplatesModule

Root type-only export.

Evidence: `dist/src/notification/interfaces.d.ts:48`.

```ts
export interface ITemplatesModule  {
  list(params?: TemplateListParams): Promise<ApiResponse<NotificationPage<Template>>>;
  get(id: string): Promise<ApiResponse<Template>>;
  create(request: TemplateCreateRequest): Promise<ApiResponse<Template>>;
  update(id: string, request: TemplateUpdateRequest): Promise<ApiResponse<Template>>;
  delete(id: string): Promise<ApiResponse<NotificationActionResult>>;
  preview(templateId: string, recipientId: string, context?: Record<string, unknown>): Promise<ApiResponse<NotificationSendResult>>;
}
```

## ITriggerModule

Root type-only export.

Evidence: `dist/src/notification/interfaces.d.ts:24`.

```ts
export interface ITriggerModule  {
  trigger(request: TriggerRequest): Promise<ApiResponse<TriggerResult>>;
}
```
