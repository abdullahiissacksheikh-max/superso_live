# notification: schedules

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## SchedulesModule

Root runtime export.

Evidence: `dist/src/notification/schedules.d.ts:12`.

```ts
export declare class SchedulesModule implements ISchedulesModule  {
  constructor(client: HttpClient);
  list(params?: ScheduleListParams): Promise<ApiResponse<NotificationPage<Schedule>>>;
  get(id: string): Promise<ApiResponse<Schedule>>;
  create(request: ScheduleCreateRequest): Promise<ApiResponse<Schedule>>;
  update(id: string, request: ScheduleUpdateRequest): Promise<ApiResponse<Schedule>>;
  delete(id: string): Promise<ApiResponse<NotificationActionResult>>;
}
```
