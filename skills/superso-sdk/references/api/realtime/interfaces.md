# realtime: interfaces

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## IBroadcastModule

Root type-only export.

Evidence: `dist/src/realtime/interfaces.d.ts:51`.

```ts
export interface IBroadcastModule  {
  publish(channel: string, event: string, data?: unknown): Promise<void>;
  broadcast(channel: string, event: string, data?: unknown): Promise<void>;
  send(channel: string, event: string, data?: unknown): Promise<void>;
}
```

## IChannelsModule

Root type-only export.

Evidence: `dist/src/realtime/interfaces.d.ts:34`.

```ts
export interface IChannelsModule  {
  subscribe(channel: string): Promise<void>;
  unsubscribe(channel: string): Promise<void>;
  subscriptions(): string[];
  isSubscribed(channel: string): boolean;
  channelType(channel: string): RealtimeChannelType;
}
```

## IPresenceModule

Root type-only export.

Evidence: `dist/src/realtime/interfaces.d.ts:42`.

```ts
export interface IPresenceModule  {
  setPresence(channel: string, status: string, metadata?: Record<string, unknown>): Promise<void>;
  online(channel: string, metadata?: Record<string, unknown>): Promise<void>;
  away(channel: string, metadata?: Record<string, unknown>): Promise<void>;
  busy(channel: string, metadata?: Record<string, unknown>): Promise<void>;
  invisible(channel: string, metadata?: Record<string, unknown>): Promise<void>;
  getPresence(channel: string): Promise<ApiResponse<RealtimePresenceListResult>>;
}
```

## IRealtimeConnection

Root type-only export.

Evidence: `dist/src/realtime/interfaces.d.ts:23`.

```ts
export interface IRealtimeConnection  {
  connect(): Promise<void>;
  disconnect(): void;
  reconnect(): Promise<void>;
  isConnected(): boolean;
  connectionState(): RealtimeConnectionState;
  waitUntilConnected(timeoutMs?: number): Promise<void>;
  send(frame: unknown): void;
  sendAndAwait<T extends OutboundMessage>(frame: Record<string, unknown>, timeoutMs?: number): Promise<T>;
}
```

## IRealtimeEventEmitter

Root type-only export.

Evidence: `dist/src/realtime/interfaces.d.ts:16`.

```ts
export interface IRealtimeEventEmitter  {
  on<T = unknown>(event: string, handler: RealtimeEventHandler<T>): void;
  once<T = unknown>(event: string, handler: RealtimeEventHandler<T>): void;
  off<T = unknown>(event: string, handler: RealtimeEventHandler<T>): void;
  emit<T = unknown>(event: string, payload: T): void;
}
```

## IRealtimeRestClient

Root type-only export.

Evidence: `dist/src/realtime/interfaces.d.ts:57`.

```ts
export interface IRealtimeRestClient  {
  publish(body: RealtimePublishRequest): Promise<ApiResponse<RealtimePublishResult>>;
  broadcast(body: RealtimePublishRequest): Promise<ApiResponse<RealtimePublishResult>>;
  presence(channel: string): Promise<ApiResponse<RealtimePresenceListResult>>;
}
```

## PresenceEntry

Root type-only export.

Evidence: `dist/src/realtime/interfaces.d.ts:63`.

```ts
export type PresenceEntry = RealtimePresence;
```

## RealtimeEventHandler

Root type-only export.

Evidence: `dist/src/realtime/interfaces.d.ts:10`.

```ts
export type RealtimeEventHandler<T = unknown> = (payload: T) => void;
```
