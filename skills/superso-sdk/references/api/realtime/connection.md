# realtime: connection

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## RealtimeConnection

Root runtime export.

Evidence: `dist/src/realtime/connection.d.ts:13`.

```ts
export declare class RealtimeConnection implements IRealtimeConnection  {
  constructor(client: HttpClient, emitter: IRealtimeEventEmitter);
  connectionState(): RealtimeConnectionState;
  isConnected(): boolean;
  connect(): Promise<void>;
  disconnect(): void;
  reconnect(): Promise<void>;
  waitUntilConnected(timeoutMs?: number): Promise<void>;
  send(frame: InboundMessage): void;
  sendAndAwait<T extends OutboundMessage>(frame: Record<string, unknown>, timeoutMs?: number): Promise<T>;
}
```
