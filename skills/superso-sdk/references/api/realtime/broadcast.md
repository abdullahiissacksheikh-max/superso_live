# realtime: broadcast

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## BroadcastModule

Root runtime export.

Evidence: `dist/src/realtime/broadcast.d.ts:14`.

```ts
export declare class BroadcastModule implements IBroadcastModule  {
  constructor(connection: IRealtimeConnection);
  publish(channel: string, event: string, data?: unknown): Promise<void>;
  broadcast(channel: string, event: string, data?: unknown): Promise<void>;
  send(channel: string, event: string, data?: unknown): Promise<void>;
}
```
