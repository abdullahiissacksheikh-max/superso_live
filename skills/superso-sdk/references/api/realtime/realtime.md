# realtime: realtime

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## RealtimeModule

Root runtime export.

Evidence: `dist/src/realtime/realtime.d.ts:26`.

```ts
export declare class RealtimeModule implements SdkModule  {
  readonly client: HttpClient;
  readonly rest: RealtimeRestClient;
  readonly database: DatabaseChannels;
  constructor(client: HttpClient);
  connect(): Promise<void>;
  disconnect(): void;
  reconnect(): Promise<void>;
  isConnected(): boolean;
  connectionState(): RealtimeConnectionState;
  waitUntilConnected(timeoutMs?: number): Promise<void>;
  ping(timeoutMs?: number): Promise<void>;
  subscribe(channel: string): Promise<void>;
  unsubscribe(channel: string): Promise<void>;
  subscriptions(): string[];
  isSubscribed(channel: string): boolean;
  channelType(channel: string): RealtimeChannelType;
  publish(channel: string, event: string, data?: unknown): Promise<void>;
  broadcast(channel: string, event: string, data?: unknown): Promise<void>;
  send(channel: string, event: string, data?: unknown): Promise<void>;
  setPresence(channel: string, status: PresenceStatus, metadata?: Record<string, unknown>): Promise<void>;
  online(channel: string, metadata?: Record<string, unknown>): Promise<void>;
  away(channel: string, metadata?: Record<string, unknown>): Promise<void>;
  busy(channel: string, metadata?: Record<string, unknown>): Promise<void>;
  invisible(channel: string, metadata?: Record<string, unknown>): Promise<void>;
  getPresence(channel: string): Promise<ApiResponse<RealtimePresenceListResult>>;
  on<T = unknown>(event: string, handler: RealtimeEventHandler<T>): void;
  once<T = unknown>(event: string, handler: RealtimeEventHandler<T>): void;
  off<T = unknown>(event: string, handler: RealtimeEventHandler<T>): void;
}
```
