# Realtime and WebSocket — supersosdk@0.7.0

Use `new Superso(options).realtime`. `RealtimeModule`, its helper classes, runtime constants and types are re-exported from the package root. `realtime.rest` is a `RealtimeRestClient` and `realtime.database` is a `DatabaseChannels` helper. `realtime.broadcast` is a function. The façade has no separate public `channels`, `presence` or raw connection property. This reference describes the shipped declarations and JavaScript. See [typed recipes](../examples/realtime.ts), [wire and event inventory](../inventories/realtime-events.json), and [mock verification](../scripts/mock-realtime.mjs). Evidence paths below are relative to the unpacked npm artifact.

## Connection and authentication

- `connect(): Promise<void>` opens one socket and waits for a JSON `connected` frame. The native socket opening alone is insufficient. A simultaneous call while connecting and a later call while open return the same promise. The default connect deadline is 15 seconds.
- The URL is `client.resolveUrl('/realtime').replace(/^http/, 'ws')` plus `URLSearchParams` for `api_key` and optional `token` from the SDK's current API key and access token. The configured base URL owns any version prefix such as `/v1`. Undefined or null query values are omitted. The SDK supplies no WebSocket request headers. Treat the URL as sensitive. Set the desired token before opening a socket. Changing it affects future handshakes. Server-side feature and channel authorization are not evaluated in the SDK.
- `connectionState(): RealtimeConnectionState` returns `Idle = "idle"`, `Connecting = "connecting"`, `Open = "open"`, `Reconnecting = "reconnecting"`, `Closing = "closing"`, or `Closed = "closed"`. `isConnected(): boolean` checks the SDK state for `Open`. `waitUntilConnected(timeoutMs = 15000): Promise<void>` observes a connection. Call `connect()` to initiate one.
- `disconnect(): void` clears local subscription bookkeeping, stops heartbeat, cancels the scheduled reconnect, and calls native `close(1000, "client disconnect")` when a socket exists. Close processing rejects in-flight operations and emits `disconnected`. Registered application handlers remain. `reconnect(): Promise<void>` resets the local registry and calls disconnect then connect. The old socket's close callback still uses shared state, so when controlling replacement explicitly, waiting for the old socket's `disconnected` before a new `connect()` avoids the overlap.
- On unexpected close after opening, `disconnected` is emitted while state is `Closed` before state changes to `Reconnecting`. If policy allows, the SDK retries the handshake with delays `min(max(1, intervalSec) * 1000 * 2**attemptIndex, 30000)`, where the first index is zero. Defaults are enabled, one second, ten attempts. `reconnect_max_attempts: 0` means unlimited. Success resets attempts. The implementation emits `reconnect` before an attempt and provides no dedicated exhaustion event. Automatic reconnect neither restores subscriptions nor clears the façade registry, so re-subscribe to the application's desired channels after each subsequent `connected`, even when `isSubscribed(channel)` still reports true.
- `ping(timeoutMs = 10000): Promise<void>` sends an application JSON ping with a request ID. Heartbeat starts when `connected.data.settings` exists. It uses `heartbeat_interval_sec` (default 30 if undefined, minimum one second), waits up to ten seconds per ping, and ignores rejected pings without closing the socket itself. The runtime uses the heartbeat and reconnect fields from `RealtimeSettings`. The declared `max_message_size_kb` and `offline_queue_enabled` fields do not add local size enforcement or offline queuing.
- A global WHATWG-style `WebSocket` implementation is required for this transport. REST methods use global `fetch` via the shared HTTP client.

Evidence: `dist/src/realtime/connection.js:9–10,20–192`, `realtime.js:26–59`, `reconnect.js:1–48`, `heartbeat.js:1–40`, `websocket.js:11–24`, `types.d.ts:9–37`, `dist/src/utils/url.js:6–15`.

## Channels, publish and presence

Every send below except the REST presence read needs an open socket. Outbound JSON omits optional undefined fields. For every request, the SDK supplies an ID and waits for an incoming frame with that ID. The listed acknowledgment types are the intended protocol. The shipped correlator matches on ID and resolves on any non-error frame, without checking its type. A matching error rejects with a mapped error and also reaches the public `error` event. A missing reply rejects with `TimeoutError` after 10 seconds unless a caller-accessible timeout was supplied. When sending throws before returning the pending promise, v0.5.4 (unchanged since 0.5.2) leaves the internal registered entry until timeout or close. Always await `connect()` before invoking send operations.

| Signature on `realtime` | Frame sent, expected acknowledgment and behavior |
| --- | --- |
| `subscribe(channel: string): Promise<void>` | `{type:"subscribe", channel, id}` → `subscribed`. Adds to local registry after await. |
| `unsubscribe(channel: string): Promise<void>` | `{type:"unsubscribe", channel, id}` → `unsubscribed`. Removes from local registry after await. |
| `subscriptions(): string[]`, `isSubscribed(channel: string): boolean` | Read local bookkeeping. The server has no round trip for these calls. |
| `channelType(channel: string): RealtimeChannelType` | `database:` → `database`, `presence/` → `presence`, `broadcast/` → `broadcast`, anything else → `custom`. |
| `publish(channel: string, event: string, data?: unknown): Promise<void>` | `{type:"publish", channel, event, data?, id}` → `published`. |
| `broadcast(channel: string, event: string, data?: unknown): Promise<void>`, `send(channel: string, event: string, data?: unknown): Promise<void>` | Both delegate to WebSocket `publish`. |
| `setPresence(channel: string, status: PresenceStatus, metadata?: Record<string, unknown>): Promise<void>` | `{type:"presence", channel, status, data?: metadata, id}` → `presence_set`. |
| `online(channel: string, metadata?: Record<string, unknown>): Promise<void>`, `away(...): Promise<void>`, `busy(...): Promise<void>`, `invisible(...): Promise<void>` | Same presence write with corresponding `PresenceStatus` literal. |
| `ping(timeoutMs?: number): Promise<void>` | `{type:"ping", id}` → `pong`. |
| `getPresence(channel: string): Promise<ApiResponse<RealtimePresenceListResult>>` | Delegates to `rest.presence`. |

Channel subscription events dispatch synchronously before the corresponding promise continuation updates the local registry. Prefer awaiting `subscribe` or `unsubscribe` before reading the updated registry. The SDK forwards presence status values as passed. Use the four declared literals.

Evidence: `dist/src/realtime/realtime.d.ts:27–63`, `realtime.js:57–105`, `channels.js:12–41`, `broadcast.js:13–26`, `presence.js:11–36`, `connection.js:108–122`, `messages.js:15–71`.

## Events and database bridge

`on<T = unknown>(event: string, handler: (payload: T) => void): void` and `once<T>(...): void` register synchronously. `off<T>(event, handler): void` removes the same function reference registered via `on`. `once` registers a private wrapper and removes that wrapper before delivery. The original handler cannot cancel that registration via `off`. User callbacks run synchronously without exception isolation. Keep them nonthrowing so they do not interrupt lifecycle processing. Use `on` and `off` when a component needs cancellable listeners.

| Public listener | Argument |
| --- | --- |
| `connected` | `ConnectedFrame.data`, declared `unknown` in the wire frame. `RealtimeClientInfo` describes `{client_id, project_id, authenticated, user_id?, settings}` for typical server data. |
| `disconnected` | `undefined`, with no native close metadata. |
| `event` | `EventFrame` with `type: "event"`, `channel`, `event`, `data: unknown` and `timestamp: number`. Filter on channel and event, then narrow payload as needed. |
| `presence` | `PresenceFrame` with the same fields and `type: "presence"`. A declared presence join entry uses `RealtimePresence`. Other presence event payloads remain `unknown`. |
| `subscribed`, `unsubscribed` | `SubscribedFrame` or `UnsubscribedFrame` with `type`, `channel`, optional `id` and numeric `timestamp`. |
| `error` | Mapped `SupersoError` subclass from an error frame, or `ProtocolError` when parsing fails. |
| `reconnect` | `{attempt: number}` before a scheduled attempt. |

`REALTIME_EVENTS` includes a ninth name, `broadcast`, with no named dispatch in v0.6.0. Listen on `event` for broadcast deliveries. `published`, `presence_set` and `pong` are acknowledgment-only. Every decoded frame passes through the internal `__frame__` hook (`RAW_FRAME_EVENT`) for correlation. The root barrel happens to export that constant. SDK code marks the hook internal.

`RealtimeCatalogueEvent` describes possible protocol event-name literals, including `presence.join`, `presence.leave`, `presence.sync`, the seven database bridge names and other catalogue names in the inventory. The SDK does not emit those literals as listener keys. Payload validation is shallow. The decoder checks JSON and a string `type`; it does not validate the full shape. Unknown string types have no named dispatch.

`realtime.database.collection(name: string): DatabaseChannelHandle` yields `database:${name}`. `realtime.database.document(collection: string, docId: string): DatabaseChannelHandle` yields `database:${collection}/${docId}`. Both handles expose `channel: string`, `subscribe(): Promise<void>` and `unsubscribe(): Promise<void>`. The helper filters generic `event` frames by exact channel and event, then calls the handler with `frame.data`:

- `handle.document.created(handler)`, `.updated(handler)`, `.patched(handler)`, `.deleted(handler)`, `.restored(handler)` all return `void` and correspond to `database.document.<operation>`. `DatabaseEventPayload<T = Record<string, unknown>>` has `doc_id`, `collection`, `data: T`, `version: number` and optional `created_at`, `updated_at`.
- `handle.collection.created(handler)` and `.deleted(handler)` return `void` and correspond to `database.collection.<operation>`. `DatabaseCollectionEventPayload` has `path`, optional `name`, optional `parent_path: string | null` and optional `document_count: number`. Use the collection-scoped handle for collection lifecycle events.
- Database helper registration returns no remover. `handle.unsubscribe()` removes the wire subscription but leaves the local wrapper. Use an explicit `realtime.on<EventFrame>("event", handler)` filter and `off` for temporary listeners.

Evidence: `dist/src/realtime/connection.js:123–181`, `events.js:7–17,26–57`, `messages.js:21–28`, `reconnect.js:39–47`, `protocol.d.ts:37–95`, `protocol.js:11–24`, `types.d.ts:70–96`, `channels.d.ts:24–65`, `channels.js:43–73`.

## HTTP endpoints

These three requests resolve under the configured base URL. For example, `baseUrl = "https://project.example/v1"` makes the publish URL `https://project.example/v1/realtime/publish`. All use the shared HTTP client. It attaches `Content-Type: application/json`, configured default headers, configured `x-api-key` and a Bearer access token when present. There are no extra endpoint headers, query parameters, automatic REST retries, or per-method timeouts. The shared abort timeout defaults to 30 seconds while awaiting `fetch`. On success the client parses the JSON response as an `ApiResponse<T>`; these methods return the envelope and do not unwrap `data`. Non-2xx status, transport errors and thrown errors follow the error rules below.

| Signature | Method and relative path | Body and result |
| --- | --- | --- |
| `rest.publish(body: RealtimePublishRequest): Promise<ApiResponse<RealtimePublishResult>>` | `POST /realtime/publish` | JSON `{channel: string, event: string, data?: unknown}` → `data: {channel: string, event: string}`. |
| `rest.broadcast(body: RealtimePublishRequest): Promise<ApiResponse<RealtimePublishResult>>` | `POST /realtime/broadcast` | Same body and result contract, separate path. |
| `rest.presence(channel: string): Promise<ApiResponse<RealtimePresenceListResult>>`, also `realtime.getPresence(channel)` | `GET /realtime/presence/${encodeURIComponent(channel)}` | No request body. `data: {channel: string, presence: RealtimePresence[], total: number}`. Entries require `user_id: string` and `status: PresenceStatus`, with optional `channel`, `metadata: Record<string, unknown>` and `updated_at`. |

Evidence: `dist/src/realtime/client.js:9–25`, `client.d.ts:12–20`, `presence.js:32–35`, `types.d.ts:45–69`, `dist/src/client/HttpClient.js:100–147`, `dist/src/config/SupersoConfig.js:7–17,56–64`. See the [REST recipe](../examples/realtime.ts) for all three endpoints.

## Error mapping

- Connection construction, connection failure or close before `connected`, the connect timeout, and closing with pending operations yield `ConnectionError`. Missing a correlated acknowledgment yields `TimeoutError` with code `TIMEOUT`. Malformed inbound JSON or a missing string `type` emits `ProtocolError`. An `error` frame during connection establishment does not directly settle the connect promise. Observe `error` for the mapped handshake diagnostic.
- WebSocket `API_KEY_MISSING`, `API_KEY_INVALID`, `AUTH_REQUIRED` → `AuthenticationError`. `REALTIME_DISABLED` → `ConnectionError`. `CHANNEL_LIMIT_EXCEEDED`, `SUBSCRIBER_LIMIT_EXCEEDED` → `SubscriptionError` (429). `CHANNEL_REQUIRED`, `UNKNOWN_TYPE`, `MESSAGE_TOO_LARGE` → `ProtocolError` (400). `RATE_LIMIT_EXCEEDED` → `RateLimitError`. `PRESENCE_DISABLED`, `BROADCAST_DISABLED` → `RealtimeError` (403). `SERVER_ERROR` → `ServerError` (500). Other codes → `RealtimeError`.
- REST `mapRealtimeRestError` preserves the shared `SupersoError` unless nested response `error.code` is `API_KEY_MISSING` or `API_KEY_INVALID`, which maps to `AuthenticationError`. A thrown non-SDK error is wrapped as `RealtimeError`.

Evidence: `dist/src/realtime/errors.js:14–113`, `connection.js:44–74,93–112,123–181`, `messages.js:35–69`.

## Advanced root exports

Use the façade for app integration. Helper signatures and field types are in the public symbol inventory. The helpers are root exports despite some having internal roles:

- `RealtimeConnection(client, emitter)` owns the socket, lifecycle and send/correlate layer. `send(frame: InboundMessage): void` is uncorrelated and `sendAndAwait<T extends OutboundMessage>(frame: Record<string, unknown>, timeoutMs?: number): Promise<T>` adds correlation.
- `ChannelsModule(connection)` provides channel operations and `reset(): void`. `SubscriptionRegistry` maintains a local set with `add`, `remove`, `has`, `list`, and `clear`. `createDatabaseChannels(channels, emitter)` builds the database helpers.
- `PresenceModule(connection, restClient)`, `BroadcastModule(connection)` and `RealtimeRestClient(client)` implement the façade operations. The façade exposes its shared client as a readonly property.
- `RealtimeEventEmitter` provides `on`, `once`, `off`, `emit`, and `removeAllListeners`. `MessageCorrelator(emitter)` provides `register<T>(id, timeoutMs): Promise<T>` and `rejectAll(reason: Error): void`. `generateRequestId(prefix = "req"): string` uses prefix, timestamp and a process counter.
- `HeartbeatManager(connection)` provides `start(intervalSec?)`, `stop()` and `ping(timeoutMs?)`. `ReconnectManager(emitter, reconnectFn)` provides `updatePolicy(Partial<ReconnectPolicy>)`, `reset()`, `cancel()`, and `scheduleReconnect()`.
- `encodeMessage(message: InboundMessage): string` and `decodeMessage(raw: string): OutboundMessage` implement JSON framing. `createWebSocket(url: string): WebSocketLike` uses the global socket constructor. `WEBSOCKET_READY_STATE` exposes `CONNECTING: 0`, `OPEN: 1`, `CLOSING: 2`, `CLOSED: 3`. `inferChannelType(channel: string): RealtimeChannelType` is a standalone prefix helper.
- Error exports include `RealtimeError`, `ConnectionError`, `SubscriptionError`, `TimeoutError`, `ProtocolError`, `mapRealtimeErrorFrame(frame): SupersoError`, `mapRealtimeRestError(err): SupersoError` and `withRealtimeRestErrors<T>(operation): Promise<T>`.

Evidence: `dist/index.d.ts:64–69`, `dist/src/realtime/index.d.ts:8–23` and the corresponding declarations under `dist/src/realtime/`. The independently owned storage and media WebSocket transports use separate socket instances. Consult the storage and media references for their event lifecycles.

## Owner-ruled collections (backend behaviour, Production `b101644`)

A signed-in user can subscribe to a collection whose rules are owner-based (`owner` / `owner_field`) and receives only events for documents they own; anonymous subscriptions to such collections are refused. This is server behaviour: the SDK realtime surface is unchanged in 0.7.0 and local filters still prove nothing. Re-subscribe after refreshing tokens.

## Private notes and ownership boundary

A client-side owner field, query filter, channel name, `role` label or `metadata` does not make notes private. For a private-notes application, first verify that your backend enforces authenticated per-user document ownership for create/read/list/query/update/delete and authorizes realtime subscriptions/delivery for the same owner. The SDK only constructs requests; its declarations and mocks do not establish this server policy. If the deployed policy is absent or unverified, do not offer private notes yet: stop that part, file a gap report (see [mandatory integration policy](../MANDATORY_INTEGRATION_POLICY.md)) and request owner approval before any workaround; never ship an admin key to clients.

Acceptance in an authorized isolated backend fixture must use two separate users A/B: B cannot read/list/query A's notes, update/delete A's document ID, overwrite the owner field, or subscribe to/receive A's document and collection events (including broad collection subscriptions and reconnect). Anonymous access must fail as specified by the app. Confirm A's own CRUD/events still work. These are required application security checks, not results asserted by this skill's SDK transport mocks; a mock 403 proves error propagation only.
