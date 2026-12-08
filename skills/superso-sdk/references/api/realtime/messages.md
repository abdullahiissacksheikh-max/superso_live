# realtime: messages

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## generateRequestId

Root runtime export.

Evidence: `dist/src/realtime/messages.d.ts:4`.

```ts
export declare function generateRequestId(prefix?: string): string;
```

## MessageCorrelator

Root runtime export.

Evidence: `dist/src/realtime/messages.d.ts:7`.

```ts
export declare class MessageCorrelator  {
  constructor(emitter: IRealtimeEventEmitter);
  register<T extends OutboundMessage>(id: string, timeoutMs: number): Promise<T>;
  rejectAll(reason: Error): void;
}
```

## RAW_FRAME_EVENT

Root runtime export.

Evidence: `dist/src/realtime/messages.d.ts:6`.

```ts
const RAW_FRAME_EVENT = "__frame__"
```
