# Realtime and WebSocket

Use `superso.realtime` from `package:superso_flutter_sdk/superso_flutter_sdk.dart` on version 0.5.1. The façade exposes Dart broadcast streams, WebSocket channel operations, typed database event streams, and a REST client. See [Dart recipes](../examples/lib/realtime.dart), [loopback and mock tests](../examples/test/realtime_test.dart) and the [machine-readable protocol inventory](../inventories/realtime-events.json). Evidence paths refer to the extracted pub.dev archive. For media signaling and storage event consumers, use the respective domain references.

## Connect, authenticate and recover

| Public API on `RealtimeModule` | v0.5.1 behavior |
| --- | --- |
| `Future<void> connect()` | Opens the native/platform WebSocket. Completes on `WebSocketChannel.ready`, independently of the application-level `connected` frame. A second call while opening returns early. |
| `Future<void> waitUntilConnected({Duration timeout = const Duration(seconds: 10)})` | Returns immediately if connected. Otherwise calls and awaits `connect()`, then if still needed listens for `RealtimeConnectionState.connected` with the supplied timeout. This timeout covers the state wait after the connect call and does not impose a deadline on the transport upgrade. |
| `bool get isConnected`, `RealtimeConnectionState get connectionState`, `Stream<RealtimeConnectionState> get onConnectionStateChanged` | Observe transport readiness. The state stream is broadcast and has no initial-value replay. Read `connectionState` for the current snapshot. |
| `RealtimeClientInfo? get clientInfo` | Populated only when a decoded `connected` frame is processed. The value starts null and survives disconnect or reconnect until a newer frame arrives. To inspect the new connection's identity, listen for its `connected` frame before initiating the connection. |
| `Future<void> disconnect()` | Clears façade subscription bookkeeping, stops heartbeat, cancels reconnect and closes the socket normally. Keeps the streams open for later use. |
| `Future<void> reconnect()` | Awaits `disconnect()` then opens a new socket. Re-subscribe desired channels after reopening. |
| `Future<void> dispose()` | Cancels internal stream wiring, rejects pending requests with `ConnectionError`, closes the socket and the frame stream. Use `Superso.dispose()` when the entire SDK instance is finished. |

- Handshake URL is the configured API base with `/realtime` appended, changing a leading `http` to `ws` (thus `https` becomes `wss`). The base controls any version segment. The query carries nonempty `api_key` and optional `token` from the shared client, percent encoded with `Uri.encodeQueryComponent`. No custom auth header or HTTP interceptor participates in this handshake. Set the access token before connecting. A newly opened socket uses the latest configuration.
- **Protect SDK logs.** A configured logger receives the entire handshake URI at debug level, including query credentials. Omit the logger or redact query strings and credential-bearing errors before forwarding telemetry. Inspect `clientInfo.authenticated` after the relevant handshake frame to check accepted identity.
- Transport states are `disconnected` (initial and after a drop or explicit disconnect), `connecting`, `connected`, `reconnecting` and `closed` (terminal disposal). An unexpected close or connection failure schedules reconnect under the default policy: up to ten consecutive attempts, 500 ms initial delay, multiplier 2, capped at 30 seconds. Each successful upgrade resets the count. The module does not replay manual subscriptions or clear its local registry on automatic reconnect. Keep the desired channel set in the application and re-subscribe after each new transport connection. An explicit disconnect clears the registry.
- Default heartbeat sends `{"type":"ping"}` every 30 seconds without an ID or wait for a reply. It starts after transport readiness. The fields in the server's `RealtimeSettings` snapshot are decoded for inspection. They do not reconfigure the socket's heartbeat, reconnect policy, offline queue, or frame size enforcement.
- The façade's broadcast stream getters are passive. Explicitly call `connect()` when consuming them. The correlated methods below also initiate a connection when needed. The low-level `RealtimeSocket.messages` getter does initiate a lazy connection, unlike `RealtimeModule.frames`.

Evidence: `lib/src/realtime/realtime_module.dart:228–327,465–492`, `realtime_socket.dart:24–82,99–106,145–242,265–319,338–401`, `realtime_types.dart:67–158`.

## Channel writes and acknowledgments

Operations below wait for transport readiness and add a correlation ID before sending. The ID uses an operation prefix, current epoch milliseconds and a per-module counter. Expected acknowledgment types are listed in the table. The actual correlator matches the ID alone. Any matching non-error frame resolves, and a matching `error` frame rejects with a mapped error. A missing acknowledgment rejects with `RealtimeTimeoutError` after the default `RealtimeModule.requestTimeout` of ten seconds. `ping` can override the acknowledgment timeout. On disconnection, pending requests are rejected. There is no replay or offline queue for writes. Send JSON-compatible data and serialize connection management against active operations.

| API on `RealtimeModule` | Outbound fields, besides `id` | Expected ack |
| --- | --- | --- |
| `Future<void> subscribe(String channel)` | `{type: "subscribe", channel}` | `subscribed` |
| `Future<void> unsubscribe(String channel)` | `{type: "unsubscribe", channel}` | `unsubscribed` |
| `Future<void> publish({required String channel, required String event, Object? data})` | `{type: "publish", channel, event, data?}` | `published` |
| `Future<void> broadcast({required String channel, required String event, Object? data})` | Alias of WebSocket `publish`. | `published` |
| `Future<void> setPresence(String channel, PresenceStatus status, {Map<String, dynamic>? metadata})` | `{type: "presence", channel, status: status.wireValue, data?: metadata}` | `presence_set` |
| `Future<void> online(String channel, {Map<String, dynamic>? metadata})`, `away(...)`, `busy(...)`, `invisible(...)` | Same presence operation with its matching enum value. | `presence_set` |
| `Future<void> ping({Duration timeout = requestTimeout})` | `{type: "ping"}` | `pong` |

Null optional data and metadata are omitted. `subscriptions` is an unmodifiable `Set<String>` snapshot of acknowledged subscribe/unsubscribe operations. `isSubscribed(String channel)` reads this local set. `channelType(String channel)` and top-level `inferChannelType(String channel)` map the exact prefixes `database:`, `presence/` and `broadcast/` to their corresponding enum values and other names to `RealtimeChannelType.custom`. `PresenceStatus` wire values are `online`, `away`, `busy`, and `invisible`. Its `fromWire` decoder defaults to `online` for unknown or absent values.

Evidence: `lib/src/realtime/realtime_module.dart:24–68,321–328,351–444,467–477`, `realtime_types.dart:12–62`.

## Receive and release streams

| Public stream or method | Delivery |
| --- | --- |
| `Stream<RealtimeFrame> get frames` | Every successfully decoded frame, including handshake, acknowledgments, pushes and raw server error frames. |
| `Stream<RealtimeFrame> get events` | Frames whose `type == 'event'`. Inspect `event` for application or database event name. |
| `Stream<RealtimeFrame> get presenceEvents` | Frames whose `type == 'presence'`. Inspect `event` and `data`. |
| `Stream<RealtimeFrame> channel(String channel)` | Filter of `events` by exact channel name. It neither sends a subscribe frame nor includes presence push frames. |
| `Stream<SupersoError> get errors` | Mapped server `error` frames where `id == null`, emitted as stream data. Correlated errors reject the corresponding operation's future and still appear as raw frames on `frames`. Unknown non-null IDs are excluded from `errors`. |
| `Stream<RealtimeConnectionState> get onConnectionStateChanged` | Local state transitions. |

The `RealtimeFrame` fields are required `String type` and `Map<String, dynamic> raw` with nullable `channel`, `event`, `id`, `code`, `message` (strings), `data` (`Object?`), and `timestamp` (`int?`, milliseconds). `dataAsMap` returns the decoded map or an empty map. Supported frame shapes and classifications are in the [inventory](../inventories/realtime-events.json). Unknown string types can pass through `frames`. The socket discards non-text, malformed JSON and non-object values. Its parser does not turn malformed text into a typed protocol error event. A JSON object with incorrectly typed known fields can still fail in the model conversion. The façade does not expose a named broadcast handler or normalize push event payloads beyond this model.

Use `StreamSubscription.cancel()` or Flutter's `StreamBuilder` lifecycle to remove listeners. Stream cancellation is separate from `unsubscribe(channel)`, which changes server subscription state. Disconnect and dispose when the owning app or feature is finished.

Evidence: `lib/src/realtime/realtime_module.dart:332–380,479–492`, `realtime_types.dart:367–441`, `realtime_socket.dart:321–340`.

## Database bridge

`databaseCollection(String name)` makes a `DatabaseChannelHandle` for `database:<name>`. `databaseDocument(String collection, String docId)` uses `database:<collection>/<docId>`. A handle exposes `channel`, `Future<void> subscribe()`, `Future<void> unsubscribe()` and the following filtered broadcast streams. Register your listener before subscribing if you must receive the first push.

| Stream getter | Wire `event` on `type: "event"` | Payload |
| --- | --- | --- |
| `onDocumentCreated` | `database.document.created` | `DatabaseEventPayload` |
| `onDocumentUpdated` | `database.document.updated` | `DatabaseEventPayload` |
| `onDocumentPatched` | `database.document.patched` | `DatabaseEventPayload` |
| `onDocumentDeleted` | `database.document.deleted` | `DatabaseEventPayload` |
| `onDocumentRestored` | `database.document.restored` | `DatabaseEventPayload` |
| `onCollectionCreated` | `database.collection.created` | `DatabaseCollectionEventPayload` |
| `onCollectionDeleted` | `database.collection.deleted` | `DatabaseCollectionEventPayload` |

The filters require exact channel and event equality. Use the collection handle for collection lifecycle events. `DatabaseEventPayload` maps `doc_id`, `collection`, `data`, `version`, `created_at?`, `updated_at?` to `docId`, `collection`, `data`, `version`, `createdAt?`, `updatedAt?`. `DatabaseCollectionEventPayload` maps `path`, `name?`, `parent_path?`, `document_count?` to `path`, `name?`, `parentPath?`, `documentCount?`.

Evidence: `lib/src/realtime/realtime_module.dart:137–198,453–463`, `realtime_types.dart:255–365`.

## REST fallback

| Public signature | Request | Response payload |
| --- | --- | --- |
| `realtime.rest.publish({required String channel, required String event, Object? data})` | `POST /realtime/publish`; JSON `{channel, event, data?}`. | `Future<ApiResponse<RealtimePublishResult>>` with data fields `channel` and `event`. |
| `realtime.rest.broadcast({required String channel, required String event, Object? data})` | `POST /realtime/broadcast`; same body and result shape. | `Future<ApiResponse<RealtimePublishResult>>`. |
| `realtime.rest.presence(String channel)` or `realtime.getPresence(String channel)` | `GET /realtime/presence/${encodeSegment(channel)}`; no body or query. | `Future<ApiResponse<RealtimePresenceListResult>>`; data has `channel`, `presence` and `total`. |

The typed presence entries expose `userId`, `status` and optional `channel`, `metadata`, `updatedAt`. The shared client appends the paths to the configured base and attaches configured nonempty `x-api-key` and Bearer token headers, JSON content type, default headers and configured interceptors. The shared timeout is 30 seconds by default around the HTTP send until headers are returned. Under the default HTTP policy, GET can retry transport or configured status failures up to three attempts. POST does not retry by default. The wrapper maps a response detail code of `API_KEY_MISSING` or `API_KEY_INVALID` to `AuthenticationError`, otherwise preserving a `SupersoError` or wrapping a non-SDK exception in `RealtimeError`. These HTTP methods do not open WebSockets.

Evidence: `lib/src/realtime/realtime_module.dart:74–135,446–451`, `realtime_types.dart:160–253`, `realtime_errors.dart:109–149`, `lib/src/client/superso_http_client.dart:185–224,239–320,337–361`, `lib/src/config/superso_config.dart:111–124`.

## Error mapping and advanced transport

Server WebSocket `error` code mapping:

| Codes | Result |
| --- | --- |
| `API_KEY_MISSING`, `API_KEY_INVALID`, `AUTH_REQUIRED` | `AuthenticationError` |
| `REALTIME_DISABLED` | `ConnectionError` |
| `CHANNEL_LIMIT_EXCEEDED`, `SUBSCRIBER_LIMIT_EXCEEDED` | `SubscriptionError` (429) |
| `CHANNEL_REQUIRED`, `UNKNOWN_TYPE`, `MESSAGE_TOO_LARGE` | `ProtocolError` (400) |
| `RATE_LIMIT_EXCEEDED` | `RateLimitError` |
| `PRESENCE_DISABLED`, `BROADCAST_DISABLED` | `RealtimeError` (403) |
| `SERVER_ERROR` | `ServerError` (500) |
| Other or missing | `RealtimeError` |

The low-level `RealtimeSocket` and `ReconnectPolicy` are root exports. The constructor accepts a `SupersoHttpClient` and optional `channel`, `path` (default `/realtime`), `reconnectPolicy`, `heartbeatInterval` (default 30 seconds, zero disables) and `queryParameters` (extra values override defaults). A configured channel gets an uncorrelated `subscribe` on every upgrade. It exposes `messages` (lazy), `rawMessages` (passive), `connectionState` stream, `state` snapshot, `isConnected`, `reconnectAttempts`, `connect`, `send(Map<String, dynamic> frame)`, `disconnect` and `dispose`. Opening may propagate a transport error. Sending without transport readiness throws `SupersoError` code `SOCKET_NOT_CONNECTED`. Reopening after disposal throws code `SOCKET_DISPOSED`. Set `ReconnectPolicy.none` for a caller-controlled retry lifecycle. The façade creates its own socket with defaults. `mapRealtimeErrorFrame`, `mapRealtimeRestError` and `withRealtimeRestErrors` are root exports.

Evidence: `lib/src/realtime/realtime.dart`, `realtime_errors.dart:13–149`, `realtime_socket.dart:42–82,94–287,291–319,342–389`.
