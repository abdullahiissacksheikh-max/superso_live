# notification: notification

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## NotificationModule

Root runtime export.

Evidence: `dist/src/notification/notification.d.ts:45`.

```ts
export declare class NotificationModule implements SdkModule  {
  readonly client: HttpClient;
  readonly templates: TemplatesModule;
  readonly inbox: InboxModule;
  readonly schedules: SchedulesModule;
  readonly queue: QueueModule;
  readonly devices: DevicesModule;
  readonly preferences: PreferencesModule;
  readonly providers: ProvidersModule;
  readonly channels: NotificationChannelsModule;
  constructor(client: HttpClient);
  send(request: NotificationSendRequest): Promise<ApiResponse<NotificationSendResult>>;
  broadcast(request: BroadcastRequest): Promise<ApiResponse<BroadcastResult>>;
  trigger(request: TriggerRequest): Promise<ApiResponse<TriggerResult>>;
  triggerEvent(request: TriggerRequest): Promise<ApiResponse<TriggerResult>>;
  listEvents(params?: EventListParams): Promise<ApiResponse<NotificationPage<NotificationEvent>>>;
  getEvent(id: string): Promise<ApiResponse<NotificationEvent>>;
  createEvent(request: EventCreateRequest): Promise<ApiResponse<NotificationEvent>>;
  updateEvent(id: string, request: EventUpdateRequest): Promise<ApiResponse<NotificationEvent>>;
  deleteEvent(id: string): Promise<ApiResponse<NotificationActionResult>>;
  mapTemplates(id: string, templates: EventTemplateMappingInput[]): Promise<ApiResponse<EventTemplateMapping[]>>;
  updateStatus(id: string, request: EventStatusUpdateRequest): Promise<ApiResponse<NotificationEvent>>;
  getEventHistory(id: string, params?: EventHistoryParams): Promise<ApiResponse<EventHistoryResult>>;
  getEventTemplates(id: string): Promise<ApiResponse<EventTemplatesResult>>;
  testEvent(id: string, request: EventTestRequest): Promise<ApiResponse<TriggerResult>>;
  analytics(params?: AnalyticsParams): Promise<ApiResponse<Analytics>>;
}
```
