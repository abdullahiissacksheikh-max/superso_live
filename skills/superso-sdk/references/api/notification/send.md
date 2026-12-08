# notification: send

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## SendModule

Root runtime export.

Evidence: `dist/src/notification/send.d.ts:13`.

```ts
export declare class SendModule implements ISendModule  {
  constructor(client: HttpClient);
  send(request: NotificationSendRequest): Promise<ApiResponse<NotificationSendResult>>;
}
```
