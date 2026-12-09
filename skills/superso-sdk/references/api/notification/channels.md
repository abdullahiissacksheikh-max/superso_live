# notification: channels

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## NotificationChannelsModule

Root runtime export.

Evidence: `dist/src/notification/channels.d.ts:12`.

```ts
export declare class NotificationChannelsModule implements INotificationChannelsModule  {
  constructor(client: HttpClient);
  list(): Promise<ApiResponse<ChannelDetail[]>>;
  get(channel: NotificationChannel): Promise<ApiResponse<ChannelDetail>>;
}
```
