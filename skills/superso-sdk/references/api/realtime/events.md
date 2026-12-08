# realtime: events

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## REALTIME_EVENTS

Root runtime export.

Evidence: `dist/src/realtime/events.d.ts:8`.

```ts
const REALTIME_EVENTS: readonly ["connected", "disconnected", "event", "presence", "broadcast", "error", "reconnect", "subscribed", "unsubscribed"]
```

## RealtimeEventEmitter

Root runtime export.

Evidence: `dist/src/realtime/events.d.ts:18`.

```ts
export declare class RealtimeEventEmitter implements IRealtimeEventEmitter  {
  on<T = unknown>(event: string, handler: RealtimeEventHandler<T>): void;
  once<T = unknown>(event: string, handler: RealtimeEventHandler<T>): void;
  off<T = unknown>(event: string, handler: RealtimeEventHandler<T>): void;
  emit<T = unknown>(event: string, payload: T): void;
  removeAllListeners(): void;
}
```

## RealtimeEventName

Root type-only export.

Evidence: `dist/src/realtime/events.d.ts:9`.

```ts
export type RealtimeEventName = (typeof REALTIME_EVENTS)[number];
```
