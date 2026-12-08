# realtime: types

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## DatabaseCollectionEventPayload

Root type-only export.

Evidence: `dist/src/realtime/types.d.ts:89`.

```ts
export interface DatabaseCollectionEventPayload  {
  path: string;
  name?: string;
  parent_path?: string | null;
  document_count?: number;
}
```

## DatabaseEventName

Root type-only export.

Evidence: `dist/src/realtime/types.d.ts:71`.

```ts
export type DatabaseEventName = 'database.document.created' | 'database.document.updated' | 'database.document.patched' | 'database.document.deleted' | 'database.document.restored' | 'database.collection.created' | 'database.collection.deleted';
```

## DatabaseEventPayload

Root type-only export.

Evidence: `dist/src/realtime/types.d.ts:73`.

```ts
export interface DatabaseEventPayload<T = Record<string, unknown>>  {
  doc_id: string;
  collection: string;
  data: T;
  version: number;
  created_at?: string;
  updated_at?: string;
}
```

## inferChannelType

Root runtime export.

Evidence: `dist/src/realtime/types.d.ts:44`.

```ts
export declare function inferChannelType(channel: string): RealtimeChannelType;
```

## PresenceStatus

Root type-only export.

Evidence: `dist/src/realtime/types.d.ts:45`.

```ts
export type PresenceStatus = 'online' | 'away' | 'busy' | 'invisible';
```

## RealtimeCatalogueEvent

Root type-only export.

Evidence: `dist/src/realtime/types.d.ts:96`.

```ts
export type RealtimeCatalogueEvent = 'connection.open' | 'connection.closed' | 'connection.timeout' | 'connection.reconnect' | 'channel.subscribed' | 'channel.unsubscribed' | 'presence.join' | 'presence.leave' | 'presence.sync' | 'broadcast.sent' | 'broadcast.received' | DatabaseEventName | 'authentication.success' | 'authentication.failed' | 'heartbeat.ping' | 'heartbeat.pong' | 'system.shutdown';
```

## RealtimeChannelType

Root type-only export.

Evidence: `dist/src/realtime/types.d.ts:38`.

```ts
export type RealtimeChannelType = 'database' | 'presence' | 'broadcast' | 'custom';
```

## RealtimeClientInfo

Root type-only export.

Evidence: `dist/src/realtime/types.d.ts:31`.

```ts
export interface RealtimeClientInfo  {
  client_id: string;
  project_id: string;
  authenticated: boolean;
  user_id?: string | null;
  settings: RealtimeSettings;
}
```

## RealtimeConnectionState

Root runtime export.

Evidence: `dist/src/realtime/types.d.ts:9`.

```ts
export declare enum RealtimeConnectionState {
    Idle = "idle",
    Connecting = "connecting",
    Open = "open",
    Reconnecting = "reconnecting",
    Closing = "closing",
    Closed = "closed"
}
```

## RealtimePresence

Root type-only export.

Evidence: `dist/src/realtime/types.d.ts:47`.

```ts
export interface RealtimePresence  {
  user_id: string;
  channel?: string;
  status: PresenceStatus;
  metadata?: Record<string, unknown>;
  updated_at?: string;
}
```

## RealtimePresenceListResult

Root type-only export.

Evidence: `dist/src/realtime/types.d.ts:55`.

```ts
export interface RealtimePresenceListResult  {
  channel: string;
  presence: RealtimePresence[];
  total: number;
}
```

## RealtimePublishRequest

Root type-only export.

Evidence: `dist/src/realtime/types.d.ts:61`.

```ts
export interface RealtimePublishRequest  {
  channel: string;
  event: string;
  data?: unknown;
}
```

## RealtimePublishResult

Root type-only export.

Evidence: `dist/src/realtime/types.d.ts:66`.

```ts
export interface RealtimePublishResult  {
  channel: string;
  event: string;
}
```

## RealtimeSettings

Root type-only export.

Evidence: `dist/src/realtime/types.d.ts:22`.

```ts
export interface RealtimeSettings  {
  heartbeat_interval_sec: number;
  reconnect_enabled: boolean;
  reconnect_interval_sec: number;
  reconnect_max_attempts: number;
  max_message_size_kb: number;
  offline_queue_enabled: boolean;
}
```
