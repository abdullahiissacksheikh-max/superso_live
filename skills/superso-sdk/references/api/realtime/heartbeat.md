# realtime: heartbeat

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## HeartbeatManager

Root runtime export.

Evidence: `dist/src/realtime/heartbeat.d.ts:14`.

```ts
export declare class HeartbeatManager  {
  constructor(connection: IRealtimeConnection);
  start(intervalSec?: number): void;
  stop(): void;
  ping(timeoutMs?: number): Promise<void>;
}
```
