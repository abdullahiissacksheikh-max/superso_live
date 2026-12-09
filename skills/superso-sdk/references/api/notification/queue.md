# notification: queue

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## QueueModule

Root runtime export.

Evidence: `dist/src/notification/queue.d.ts:17`.

```ts
export declare class QueueModule implements IQueueModule  {
  constructor(client: HttpClient);
  list(params?: QueueListParams): Promise<ApiResponse<NotificationPage<QueueItem>>>;
  retry(id: string): Promise<ApiResponse<null>>;
  cancel(id: string): Promise<ApiResponse<NotificationActionResult>>;
}
```
