# realtime: reconnect

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## ReconnectManager

Root runtime export.

Evidence: `dist/src/realtime/reconnect.d.ts:20`.

```ts
export declare class ReconnectManager  {
  constructor(emitter: IRealtimeEventEmitter, reconnectFn: () => Promise<void>);
  updatePolicy(policy: Partial<ReconnectPolicy>): void;
  reset(): void;
  cancel(): void;
  scheduleReconnect(): void;
}
```

## ReconnectPolicy

Root type-only export.

Evidence: `dist/src/realtime/reconnect.d.ts:13`.

```ts
export interface ReconnectPolicy  {
  enabled: boolean;
  intervalSec: number;
  maxAttempts: number;
}
```
