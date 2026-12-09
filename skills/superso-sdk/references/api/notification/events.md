# notification: events

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## NotificationEventsModule

Root runtime export.

Evidence: `dist/src/notification/events.d.ts:29`.

```ts
export declare class NotificationEventsModule implements INotificationEventsModule  {
  constructor(client: HttpClient);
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
