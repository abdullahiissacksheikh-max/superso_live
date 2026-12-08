# realtime: client

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## RealtimeRestClient

Root runtime export.

Evidence: `dist/src/realtime/client.d.ts:12`.

```ts
export declare class RealtimeRestClient implements IRealtimeRestClient  {
  constructor(client: HttpClient);
  publish(body: RealtimePublishRequest): Promise<ApiResponse<RealtimePublishResult>>;
  broadcast(body: RealtimePublishRequest): Promise<ApiResponse<RealtimePublishResult>>;
  presence(channel: string): Promise<ApiResponse<RealtimePresenceListResult>>;
}
```
