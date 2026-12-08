# media: subscribers

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## SubscribersModule

Root runtime export.

Evidence: `dist/src/media/subscribers.d.ts:11`.

```ts
export declare class SubscribersModule  {
  constructor(client: HttpClient, tokens: ParticipantTokenStore);
  join(sessionId: string, options?: Omit<MediaConnectOptions, 'role'>): Promise<WebSocketModule>;
  leave(): void;
}
```
