# realtime: presence

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## PresenceModule

Root runtime export.

Evidence: `dist/src/realtime/presence.d.ts:14`.

```ts
export declare class PresenceModule implements IPresenceModule  {
  constructor(connection: IRealtimeConnection, restClient: IRealtimeRestClient);
  setPresence(channel: string, status: PresenceStatus, metadata?: Record<string, unknown>): Promise<void>;
  online(channel: string, metadata?: Record<string, unknown>): Promise<void>;
  away(channel: string, metadata?: Record<string, unknown>): Promise<void>;
  busy(channel: string, metadata?: Record<string, unknown>): Promise<void>;
  invisible(channel: string, metadata?: Record<string, unknown>): Promise<void>;
  getPresence(channel: string): Promise<ApiResponse<RealtimePresenceListResult>>;
}
```
