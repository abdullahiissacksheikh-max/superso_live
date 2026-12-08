# notification: broadcast

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## NotificationBroadcastModule

Root runtime export.

Evidence: `dist/src/notification/broadcast.d.ts:19`.

```ts
export declare class NotificationBroadcastModule implements INotificationBroadcastModule  {
  constructor(client: HttpClient);
  broadcast(request: BroadcastRequest): Promise<ApiResponse<BroadcastResult>>;
}
```
