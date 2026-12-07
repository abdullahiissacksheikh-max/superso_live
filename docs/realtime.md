# Superso Realtime — Realtime Engine API Reference

> **Version:** 1.0
> **WebSocket URL (Development):** `ws://localhost:8080/v1/realtime`
> **REST URL (Development):** `http://localhost:8080/v1/realtime`
> **WebSocket URL (Production):** `wss://api.superso.live/v1/realtime`
> **Admin REST (Development):** `http://localhost:8080/api/v1/projects/:projectId/realtime`

Superso Realtime is a production-grade WebSocket engine that delivers live events to connected SDK clients. It distributes database changes, presence state, and custom broadcast events in real time — without polling. Every connection is authenticated by an API key, optionally enriched by a user JWT, and isolated per project.

Realtime **never writes to the database**. It is a pure distribution layer. The database is always the source of truth. Realtime carries database changes outward to subscribers — not inward from clients.

---

## Architecture Principles

These principles govern the Hub/Client/Dispatcher engine (`backend/internal/modules/realtime/engine/`) and are verified against the actual implementation, not aspirational. Every SDK integration should be built assuming these hold.

**1. The Hub is the single source of truth for subscription state.** `Hub.channels map[string]map[*Client]struct{}` is mutated only inside the Hub's single-threaded event loop (`hub.go`'s `run()`). Every `subscribe`/`unsubscribe`/`register`/`unregister` is a message fed into this loop, never a direct map write from another goroutine. This is what makes `GET /channels` and `GET /connections` return consistent snapshots under concurrent load — there is no lock contention because there is no concurrent mutation to contend over.

**2. Every `subscribe` request MUST receive an ACK.** `Dispatcher.onSubscribe` (`dispatcher.go`) sends a response frame — `subscribed` on success, `error` with `CHANNEL_REQUIRED`/`AUTH_REQUIRED` on failure — synchronously, in the same code path that processes the inbound message. There is no branch that drops a subscribe request without a response. The response always echoes the client's `id` so the SDK's request/response correlator can resolve the matching promise.

**3. Every request MUST resolve or fail cleanly — never hang.** The SDK's `MessageCorrelator` (`supersosdk/src/realtime/messages.ts`) registers a promise per outbound `id` and guarantees it settles one of three ways: a matching success frame resolves it, a matching `error` frame rejects it, or — if neither arrives — a `TimeoutError` rejects it after `DEFAULT_REQUEST_TIMEOUT_MS` (10s). No code path leaves a registered request unresolved indefinitely.

**4. Every connection MUST maintain heartbeat.** `Client.writePump()` (`client.go`) sends a WebSocket-level ping frame every `pingInterval` (30s) independent of application traffic. `readPump()` resets its read deadline (120s) on every inbound frame, including pong responses. A connection that stops responding is evicted by the read-deadline timeout rather than lingering as a phantom subscriber.

**5. Channel subscriber/publisher counts MUST reflect real state.** `GET /channels`'s `subscribers` count is `len(h.channels[key])` read from the same map subscriptions mutate — not a separately maintained counter that can drift. `publishers` and message counters come from `Hub.stats`, updated in the same event-loop goroutine as the subscription map, so both numbers are always consistent with each other at the moment of any given API read.

**6. No pending request may remain unresolved after disconnect.** When a client disconnects, `Hub.run()`'s unregister case removes it from every channel's subscriber set in one pass. On the SDK side, `RealtimeConnection` treats a closed socket as terminal for all requests still awaiting a frame on that socket — a dead connection cannot leave the correlator holding a promise that will never settle, because `subscribe()`/`sendAndAwait()` only ever begin a new registration after checking the current socket's `readyState`.

**Known limitation, called out explicitly rather than glossed over:** heartbeat and ACK round-trips are not currently timed. The engine detects dead connections (principle 4) and always resolves requests (principle 3), but it does not record *how long* an ACK or ping took — there is no latency metric, and `realtime_usage_day.total_reconnects` is a schema column with no code path that increments it yet. Anything describing ACK latency, heartbeat latency, or reconnect counts as a live dashboard metric would need that instrumentation added first; it does not exist today.

---

## Table of Contents

> See [Architecture Principles](#architecture-principles) above for the engine's core invariants (subscription source of truth, ACK guarantees, heartbeat, channel state accuracy).

1. [Overview](#1-overview)
2. [Architecture](#2-architecture)
3. [Base URLs](#3-base-urls)
4. [API Keys](#4-api-keys)
5. [Engine Components](#5-engine-components)
6. [Connection Lifecycle](#6-connection-lifecycle)
7. [Authentication Flow](#7-authentication-flow)
8. [Channel System](#8-channel-system)
9. [Presence Engine](#9-presence-engine)
10. [Broadcast Engine](#10-broadcast-engine)
11. [Database Integration](#11-database-integration)
12. [WebSocket Protocol](#12-websocket-protocol)
13. [REST API Reference — SDK](#13-rest-api-reference--sdk)
14. [REST API Reference — Admin Dashboard](#14-rest-api-reference--admin-dashboard)
15. [Event Payloads](#15-event-payloads)
16. [Error Codes](#16-error-codes)
17. [Dashboard Reference](#17-dashboard-reference)
18. [Settings Reference](#18-settings-reference)
19. [SDK Examples](#19-sdk-examples)
20. [Best Practices](#20-best-practices)
21. [Troubleshooting](#21-troubleshooting)
22. [Migration Guide](#22-migration-guide)

---

## 1. Overview

Superso Realtime provides sub-100ms event delivery to any number of concurrently connected SDK clients. It is built on native Go WebSockets (via `gofiber/websocket/v2`) with an in-memory Hub that processes all state mutations on a single event-loop goroutine — eliminating lock contention while guaranteeing message order per channel.

### What Superso Realtime Provides

| Feature | Details |
|---|---|
| WebSocket Engine | Persistent bidirectional connections over a single TCP socket |
| Channel Subscriptions | Named pub/sub channels scoped per project |
| Presence Engine | Track user online/away/busy/invisible status per channel |
| Broadcast | Push custom events to any channel from the dashboard or SDK |
| Database Event Bridge | Automatically distribute document create/update/delete events |
| Heartbeat | Configurable ping/pong to detect and evict dead connections |
| Auto Reconnect | Client-side reconnect with configurable backoff |
| Offline Queue | Buffer missed events for reconnecting clients (configurable TTL) |
| Per-Project Isolation | All state, channels, and presence are fully scoped to the project |
| JWT Integration | Optional user identity layered on top of API key authentication |
| Usage Metering | Per-project counters for connections, messages, bandwidth, and errors |
| Audit Logging | Full event log: connect, subscribe, broadcast, auth failures |
| Admin Dashboard | Live connection monitor, channel inspector, presence viewer, usage charts |

### What Your Application Does

| Concern | Managed by Your App |
|---|---|
| Sending `api_key` query param on WebSocket connect | ✅ |
| Sending `token` query param for authenticated channels | ✅ |
| Choosing which channels to subscribe to | ✅ |
| Sending `publish` messages for custom broadcast events | ✅ |
| Sending `presence` messages to update user status | ✅ |
| Responding to `ping` messages with `pong` (handled by SDK) | ✅ |

Everything else — authentication, authorization, presence tracking, heartbeat eviction, audit logging, usage metering, offline queue buffering, and database event distribution — is handled by the engine on every connection.

---

## 2. Architecture

```
External SDK Client
        │
        │  ws://host/v1/realtime?api_key=superso_dev_xxxx&token=<jwt>
        ▼
┌──────────────────────┐
│  API Key Middleware  │  Validates key hash, resolves project, checks permission
│  (CheckUpgrade)      │  Stores project_id in connection Locals
└──────────┬───────────┘
           │
           ▼
┌──────────────────────┐
│  WebSocket Upgrade   │  HTTP → WS protocol upgrade (RFC 6455)
│  Handler             │  Validates Upgrade headers; rejects non-WS requests
└──────────┬───────────┘
           │
           ▼
┌──────────────────────────────────────────────────────────────────┐
│                      Realtime Engine                              │
│                                                                   │
│  ┌─────────────┐   ┌──────────────┐   ┌───────────────────────┐  │
│  │   Client    │   │     Hub      │   │     Dispatcher        │  │
│  │  (per conn) │──▶│  (singleton) │──▶│   (message router)   │  │
│  └─────────────┘   └──────────────┘   └───────────────────────┘  │
│         │                │                        │               │
│   ReadPump          ChannelManager          PresenceManager       │
│   WritePump         ConnectionManager       BroadcastManager      │
│   Heartbeat         SubscriptionManager     DatabaseBridge        │
│   Reconnect         PresenceStore           AuditLogger           │
│                     UsageMeter              OfflineQueue          │
│                                                                   │
└──────────────────────────────────────────────────────────────────┘
           │
           ▼
┌──────────────────────┐
│   Service Layer      │  GetSettings, GetUsage, WriteAudit, TrackConnection
│   (RealtimeServices) │  TrackMessage, TrackBroadcast, GetPresence
└──────────┬───────────┘
           │
           ▼
┌──────────────────────┐
│   PostgreSQL (Neon)  │  realtime_settings, realtime_usage_daily, realtime_audit
└──────────────────────┘
```

### Request Pipeline — WebSocket Connection

Every WebSocket connection travels this pipeline in order. No step is skipped.

```
Client connects: GET /v1/realtime?api_key=superso_dev_xxxx
        │
        ▼
  API Key Present? ──── No ──▶ 400 API_KEY_MISSING
        │
        Yes
        ▼
  API Key Valid? ──────── No ──▶ 401 API_KEY_INVALID
        │
        Yes
        ▼
  Project Enabled? ────── No ──▶ 403 REALTIME_DISABLED
        │
        Yes
        ▼
  WebSocket Upgrade ──── Fail ──▶ 426 Upgrade Required
        │
        OK
        ▼
  Client Registered in Hub
        │
        ▼
  JWT Extracted from ?token= or Authorization: Bearer
        │
        ├── Present + Valid   → UserID set on Client
        └── Absent or Invalid → Anonymous (UserID = nil)
        │
        ▼
  "connected" frame sent to client
        │
        ▼
  ReadPump / WritePump goroutines started
        │
        ▼
  [Client sends subscribe / publish / presence / ping messages]
        │
        ▼
  Connection closes (client disconnect or server eviction)
        │
        ▼
  Client unregistered from Hub
  Presence entries removed
  Connection tracked in UsageMeter
  Audit entry written (async)
```

### Event Delivery Pipeline

```
Source of Event
        │
        ├── Database write (document created/updated/deleted)
        ├── Admin dashboard broadcast POST
        └── SDK client publish message
        │
        ▼
  Hub.Broadcast(BroadcastRequest{ProjectID, Channel, Event, Data})
        │
        ▼
  Hub resolves channel key: "<projectID>:<channel>"
        │
        ▼
  Iterates over all subscribers of that channel
        │
        ├── For each Client: enqueue OutboundMessage into send channel
        │
        ▼
  WritePump per Client reads from send channel
        │
        ▼
  WebSocket frame written to TCP socket
        │
        ▼
  SDK client receives "event" frame
```

---

## 3. Base URLs

### Development

```
WebSocket:  ws://localhost:8080/v1/realtime
REST SDK:   http://localhost:8080/v1/realtime
Admin REST: http://localhost:8080/api/v1/projects/:projectId/realtime
```

### Production

```
WebSocket:  wss://api.superso.live/v1/realtime
REST SDK:   https://api.superso.live/v1/realtime
Admin REST: https://api.superso.live/api/v1/projects/:projectId/realtime
```

For self-hosted deployments, substitute your configured API origin.

### URL Structure

```
wss://api.superso.live  /v1       /realtime
└── host ─────────────┘ └─ ver ─┘ └─ module ─┘

https://api.superso.live  /api/v1       /projects/:id  /realtime  /connections
└── host + port ──────┘ └─ api ver ─┘ └─ scope ────┘ └─ mod ──┘ └─ resource ─┘
```

All SDK WebSocket and REST endpoints are versioned under `/v1`. Admin dashboard endpoints are under `/api/v1`. Future breaking changes would introduce `/v2` while `/v1` remains active.

---

## 4. API Keys

Every connection to Superso Realtime requires a valid API key. The key identifies the project, controls which operations are permitted, and is the first gate in the authentication pipeline.

### Key Format

```
superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c
└─ prefix ─┘└──────────── 32 hex characters ──────────────┘
```

- `superso_dev_` — development key
- `superso_live_` — production key

### Creating API Keys

API keys are created in the Superso dashboard under **Project → API Keys**.

### Permission Hierarchy

| Permission | Realtime Access |
|---|---|
| `read` | Connect via WebSocket, subscribe to channels, read presence |
| `write` | `read` + publish events, broadcast to channels |
| `delete` | `write` + admin disconnect operations |

### Sending the API Key — WebSocket

```
wss://api.superso.live/v1/realtime?api_key=superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c
```

Alternatively via the `X-Api-Key` request header during the HTTP upgrade handshake:

```http
GET /v1/realtime HTTP/1.1
Host: api.superso.live
Upgrade: websocket
Connection: Upgrade
X-Api-Key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c
```

### Sending the API Key — REST

```http
POST /v1/realtime/publish
x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c
Content-Type: application/json
```

### Security Note

API keys are hashed with SHA-256 before being stored in the database. The plaintext key never appears in logs, audit trails, or error messages. If a key is compromised, revoke it immediately in the dashboard — all active WebSocket connections using that key will be terminated on their next heartbeat cycle.

---

## 5. Engine Components

The Realtime Engine is a collection of in-memory services coordinated by a central Hub. None of these components persist state directly — all persistence flows through the service layer to PostgreSQL.

### Hub

The Hub is the single shared singleton for the entire server process. All state mutations — registering clients, subscribing to channels, routing broadcasts, managing presence — are serialized through a single internal goroutine. This design eliminates lock contention on client and channel maps while guaranteeing message ordering per channel.

```
Hub state:
  clients    map[*Client]struct{}               — all active connections
  channels   map["<projectID>:<channel>"]       — channel → subscriber set
  presence   map["<projectID>:<channel>:<uid>"] — presence entries (RWMutex)
  register   chan *Client                        — new connection queue
  unregister chan *Client                        — disconnection queue
  inbound    chan clientMsg                      — inbound messages from clients
  broadcast  chan BroadcastRequest               — outbound broadcast queue
```

Buffer sizes: `register` and `unregister` hold 64 entries; `inbound` holds 2048; `broadcast` holds 2048. If any buffer fills, the sender is blocked until space is available — protecting the engine from unbounded memory growth under load.

### Client

One `Client` instance is created per WebSocket connection and destroyed when the connection closes. Each Client holds:

- **Identity**: unique client UUID, project UUID, optional user UUID, IP address, user agent, connect timestamp
- **ReadPump**: a goroutine that reads frames from the TCP socket and forwards them to the Hub's inbound channel
- **WritePump**: a goroutine that reads from the Client's outbound `send` channel and writes frames to the socket
- **send channel**: buffered at 256 messages; if full, the client is considered lagging and is forcibly disconnected

### Dispatcher

The Dispatcher routes inbound client messages to the correct Hub action based on the `type` field. It runs inside the Hub's single-threaded event loop and therefore requires no additional synchronization.

| Message Type | Dispatcher Action |
|---|---|
| `ping` | Sends `pong` immediately |
| `subscribe` | Registers client in the channel subscriber set; sends `subscribed` |
| `unsubscribe` | Removes client from channel subscriber set; sends `unsubscribed` |
| `publish` | Broadcasts event to all subscribers in the channel; sends `published` |
| `presence` | Updates presence entry for this client's user in the channel; sends `presence_set` |
| Unknown | Sends `error` with code `UNKNOWN_TYPE` |

### ConnectionManager

Tracks the set of all live `*Client` instances per project. Provides `ListConnections(projectID)` which enumerates active clients with their metadata for the admin dashboard. Also provides `DisconnectClient(projectID, clientID)` which finds and closes a specific connection.

### ChannelManager

Maintains the `channels` map: `"<projectID>:<channel>" → set of *Client`. On subscribe, the channel key is created if it does not exist. On unsubscribe or disconnect, the client is removed from all channel sets. Empty channel sets are garbage-collected automatically.

### SubscriptionManager

Per-Client set of subscribed channel names (stored as `map[string]struct{}` on the Client). Used on disconnect to bulk-unsubscribe the client from all channels it joined.

### PresenceManager

Maintains the `presence` map: `"<projectID>:<channel>:<userID>" → PresenceEntry`. Protected by a `sync.RWMutex` because presence reads are frequent and should not block writes. Anonymous connections (no user JWT) cannot join presence channels — a `presence` message from an anonymous client returns `error` with code `AUTH_REQUIRED`.

On disconnect, all presence entries belonging to the disconnected user across all channels for that project are removed, and `presence.leave` events are broadcast to all affected channels.

### BroadcastManager

Accepts `BroadcastRequest{ProjectID, Channel, Event, Data, ExcludeID}` via the Hub's `broadcast` channel. Resolves the subscriber set and enqueues an `OutboundMessage` into each subscriber's `send` channel. `ExcludeID` allows the originating sender to be excluded from their own broadcast (for echo suppression).

### HeartbeatManager

Each Client's WritePump sends a WebSocket `ping` control frame every `heartbeat_interval_sec` seconds (default: 30). If the client does not respond with a `pong` within `connection_timeout_sec` seconds (default: 300), the WritePump sets a write deadline and closes the connection.

At the application level, clients should also respond to the JSON `{"type":"ping"}` message with `{"type":"pong"}` to confirm application-level liveness.

### ReconnectManager

Reconnect logic lives entirely on the SDK side. The server provides two settings — `reconnect_enabled` and `reconnect_interval_sec` — that SDKs read from the `connected` frame on initial connection. When the socket closes unexpectedly, the SDK waits `reconnect_interval_sec` seconds (with exponential backoff up to a maximum cap) and re-initiates the WebSocket handshake. The server treats a reconnected client as a completely new connection.

### OfflineQueue

When `offline_queue_enabled` is `true`, the server buffers events for channels that a previously-connected client was subscribed to for up to `offline_queue_ttl_sec` seconds after disconnect. On reconnect and re-subscribe, the server drains the queue and delivers missed events in order before live events resume.

> **Current implementation note:** The offline queue is designed as a configuration-driven feature. The buffer is held in memory on the same Hub instance. For multi-node deployments, a shared queue backend (Redis Pub/Sub or a message broker) is required.

### DatabaseEventBridge

The `PublishDatabaseEvent(projectID, collection, event, docID, data)` method on `RealtimeServices` is called by the database module after every successful document write, and after every collection create/delete. For document events (`docID` non-empty) it constructs a channel name of the form `database:<collection>` and `database:<collection>/<docID>` and invokes `Hub.Broadcast` for both. SDK clients that subscribe to `database:users` receive all user document changes; those that subscribe to `database:users/alice` receive only Alice's changes. For collection lifecycle events (`docID` empty — see §11), only `database:<collection>` is broadcast.

### UsageMeter

After every connection, message, and broadcast event, the service layer asynchronously increments the per-project `realtime_usage_daily` row in PostgreSQL. Increments run in a background goroutine and never block the event loop.

### AuditLogger

After every connection, disconnection, subscribe, auth failure, and rate limit event, the service layer asynchronously writes a `realtime_audit` row. Audit writes are fire-and-forget goroutines; they never affect connection or message latency.

---

## 6. Connection Lifecycle

The complete lifecycle from TCP connection to final cleanup.

```
1. TCP Connection Established
        │
2. HTTP Upgrade Request Received
   GET /v1/realtime?api_key=superso_dev_xxxx&token=<jwt>
        │
3. CheckUpgrade Middleware
   ├── Validates api_key (SHA-256 hash lookup)
   ├── Resolves project_id
   ├── Confirms realtime is enabled for project
   └── Stores project_id + client_ip in Locals
        │
4. WebSocket Handshake Completed (101 Switching Protocols)
        │
5. Client{} Created
   ├── ID = uuid.NewString()
   ├── ProjectID = from Locals
   ├── UserID = from ?token= JWT "sub" claim (nil if absent)
   ├── IPAddress = from Locals (captured pre-upgrade)
   └── ConnectedAt = time.Now().UTC()
        │
6. Client Registered in Hub
   hub.register <- client
        │
7. "connected" Frame Sent
   {
     "type": "connected",
     "data": {
       "client_id": "<uuid>",
       "project_id": "<uuid>",
       "authenticated": true|false,
       "settings": {
         "heartbeat_interval_sec": 30,
         "reconnect_enabled": true,
         "reconnect_interval_sec": 1,
         "reconnect_max_attempts": 10,
         "max_message_size_kb": 256,
         "offline_queue_enabled": false
       }
     },
     "timestamp": 1718449845000
   }
        │
8. ReadPump goroutine started  ────── reads frames from socket
   WritePump goroutine started ────── writes frames to socket
        │
9. Client subscribes, publishes, updates presence...
        │
10. Connection Closed (any reason):
    ├── Client sent close frame
    ├── Network error / timeout
    ├── Heartbeat timeout
    ├── Server forced disconnect (admin dashboard)
    └── Server shutdown
        │
11. ReadPump/WritePump detect closure → call Client.close()
        │
12. Client Unregistered from Hub
    hub.unregister <- client
        │
13. Cleanup:
    ├── Remove from all channel subscriber sets
    ├── Remove all presence entries → broadcast presence.leave per channel
    └── Close send channel
        │
14. Async Cleanup (goroutines, never block step 12):
    ├── TrackConnection(projectID) — update usage_daily
    └── WriteAudit(disconnect event)
```

---

## 7. Authentication Flow

Realtime uses a two-layer authentication model: **API key** (required) and **user JWT** (optional).

### Layer 1 — API Key

The API key identifies the project and grants a permission level (`read`, `write`, or `delete`). It is validated before the WebSocket handshake completes. Without a valid API key, the upgrade is rejected with HTTP 401.

```
Client → api_key query param (or X-Api-Key header)
             │
             ▼
  SHA-256 hash of plaintext key
             │
             ▼
  Lookup in apikeys table WHERE key_hash = $1 AND is_active = true
             │
      Found? ─── No ──▶ 401 API_KEY_INVALID
             │
      Yes
             │
             ▼
  project_id resolved → stored in connection Locals
```

### Layer 2 — User JWT (Optional)

The user JWT enriches the connection with a verified user identity. It is passed as either:

- Query parameter: `?token=eyJhbGci...`
- HTTP header during upgrade: `Authorization: Bearer eyJhbGci...`

If the JWT is absent, the connection is anonymous. Anonymous connections can subscribe to public channels, receive broadcast events, and read presence — but cannot set presence (identity is unknown) and cannot access private channels that require authentication.

```
token present? ─── No ──▶ UserID = nil (anonymous)
      │
      Yes
      │
      ▼
  jwt.Parse(token, HMAC-SHA256 secret)
      │
  Valid? ─── No ──▶ UserID = nil (token silently ignored — anonymous)
      │
      Yes
      │
      ▼
  sub claim extracted → UserID = &sub
      │
      ▼
  All subsequent messages include userID for audit + presence
```

> **Security note:** An invalid JWT does not reject the connection — it falls back to anonymous mode. This allows SDKs to connect before the user logs in and upgrade to authenticated mode by reconnecting with a valid token. If your application requires authentication to connect at all, validate the JWT on the SDK side before initiating the WebSocket.

### JWT Payload

The JWT must be issued by SuperAuth and contain at minimum:

```json
{
  "sub": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
  "project_id": "018e8f2a-aaaa-7d4e-9f0a-2b5c8d3e6f1a",
  "exp": 1718453445,
  "iat": 1718449845
}
```

| Claim | Required | Description |
|---|---|---|
| `sub` | ✅ | User UUID — becomes the `user_id` on the connection |
| `exp` | ✅ | Expiry timestamp — expired tokens are treated as absent |
| `iat` | ✅ | Issued-at timestamp |
| `project_id` | ❌ | Optional; not currently enforced by the Realtime Engine |

---

## 8. Channel System

Channels are named pub/sub topics. A client subscribes to a channel and receives all events broadcast to that channel while subscribed. Channels are created on demand when the first subscriber joins and destroyed automatically when the last subscriber leaves.

### Channel Naming

Channel names are arbitrary strings subject to these rules:

- Maximum length: 256 characters
- No whitespace allowed
- Recommended separators: `/` for hierarchy, `:` for type prefix
- Case-sensitive: `users/alice` ≠ `Users/alice`

### Channel Types

| Type | Naming Convention | Example | Description |
|---|---|---|---|
| `database` | `database:<collection>` | `database:users` | Receives document CRUD events for a collection |
| `database` | `database:<collection>/<docId>` | `database:users/alice` | Receives events for a single document |
| `presence` | `presence/<room>` | `presence/lobby` | Tracks online users in a room |
| `broadcast` | `broadcast/<topic>` | `broadcast/notifications` | Custom broadcast events |
| `custom` | Any other pattern | `chat/general` | User-defined channel |

The channel `type` field returned by the admin API is inferred from the channel name prefix:
- Starts with `database:` → `database`
- Starts with `presence/` → `presence`
- Starts with `broadcast/` → `broadcast`
- Anything else → `custom`

### Channel Isolation

All channels are isolated per project. Two projects can have a channel named `chat/general` with no interaction. The Hub internally keys channels as `"<projectID>:<channel>"`. This key is never exposed to SDK clients.

### Subscribing

Send a `subscribe` message after the `connected` frame:

```json
{
  "type": "subscribe",
  "channel": "database:users",
  "id": "req-001"
}
```

The server responds:

```json
{
  "type": "subscribed",
  "channel": "database:users",
  "id": "req-001",
  "timestamp": 1718449845000
}
```

### Unsubscribing

```json
{
  "type": "unsubscribe",
  "channel": "database:users",
  "id": "req-002"
}
```

Response:

```json
{
  "type": "unsubscribed",
  "channel": "database:users",
  "id": "req-002",
  "timestamp": 1718449845000
}
```

### Channel Limits

The `max_channels` and `max_subscribers_per_channel` settings (configured per project in Settings) control how many channels can be active simultaneously and how many clients can subscribe to a single channel. Attempts to exceed these limits return an `error` frame with code `CHANNEL_LIMIT_EXCEEDED` or `SUBSCRIBER_LIMIT_EXCEEDED`.

---

## 9. Presence Engine

The Presence Engine tracks the online status of authenticated users across named presence channels. It is suitable for implementing online indicators, typing status, active user lists, and room occupancy counts.

### Presence Requirements

- The connection must be authenticated (user JWT must be present and valid)
- The channel must use the `presence/` prefix (convention, not enforced)
- `presence_enabled` must be `true` in project settings

### Presence Entry

```json
{
  "user_id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
  "channel": "presence/lobby",
  "status": "online",
  "metadata": {
    "display_name": "Alice",
    "avatar_url": "https://cdn.example.com/alice.jpg"
  },
  "updated_at": "2024-06-15T10:30:45Z"
}
```

| Field | Type | Description |
|---|---|---|
| `user_id` | `string` | User UUID from JWT `sub` claim |
| `channel` | `string` | Presence channel name |
| `status` | `string` | `online`, `away`, `busy`, or `invisible` |
| `metadata` | `object` | Arbitrary developer-defined data (display name, avatar, etc.) |
| `updated_at` | `string (ISO 8601)` | Last update timestamp |

### Setting Presence

```json
{
  "type": "presence",
  "channel": "presence/lobby",
  "status": "online",
  "data": {
    "display_name": "Alice",
    "avatar_url": "https://cdn.example.com/alice.jpg"
  },
  "id": "req-003"
}
```

Server response to the sender:

```json
{
  "type": "presence_set",
  "channel": "presence/lobby",
  "id": "req-003",
  "timestamp": 1718449845000
}
```

Event broadcast to all other subscribers of `presence/lobby`:

```json
{
  "type": "presence",
  "event": "presence.join",
  "channel": "presence/lobby",
  "data": {
    "user_id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
    "status": "online",
    "metadata": { "display_name": "Alice" }
  },
  "timestamp": 1718449845000
}
```

### Presence Status Values

| Status | Meaning |
|---|---|
| `online` | User is actively connected and visible |
| `away` | User is connected but inactive |
| `busy` | User is connected but should not be disturbed |
| `invisible` | User is connected but appears offline to others |

### Presence on Disconnect

When a client disconnects (normally or due to timeout), the engine automatically removes all presence entries for that connection's user across all channels and broadcasts `presence.leave` events to all affected channel subscribers.

```json
{
  "type": "presence",
  "event": "presence.leave",
  "channel": "presence/lobby",
  "data": {
    "user_id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a"
  },
  "timestamp": 1718449900000
}
```

### Reading Presence via REST

```http
GET /v1/realtime/presence/presence%2Flobby
x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c
```

---

## 10. Broadcast Engine

The Broadcast Engine delivers custom events to all subscribers of a channel. Broadcasts can be initiated from three sources:

1. **SDK client** — via WebSocket `publish` message
2. **Admin dashboard** — via `POST /api/v1/projects/:projectId/realtime/broadcast`
3. **Server-side code** — via `RealtimeServices.Broadcast()`

### Publish via WebSocket

```json
{
  "type": "publish",
  "channel": "broadcast/notifications",
  "event": "new_order",
  "data": {
    "order_id": "ord_9f0a2b5c",
    "amount": 42.00,
    "currency": "USD"
  },
  "id": "req-004"
}
```

Server response to the sender:

```json
{
  "type": "published",
  "channel": "broadcast/notifications",
  "event": "new_order",
  "id": "req-004",
  "timestamp": 1718449845000
}
```

Event received by all other subscribers:

```json
{
  "type": "event",
  "channel": "broadcast/notifications",
  "event": "new_order",
  "data": {
    "order_id": "ord_9f0a2b5c",
    "amount": 42.00,
    "currency": "USD"
  },
  "timestamp": 1718449845000
}
```

> **Note:** The sender does **not** receive their own published event. The Hub excludes the originating client via `ExcludeID`.

### Broadcast Rate Limiting

If `rate_limit_per_sec` is configured (non-zero), the engine tracks the message rate per connection per second. Connections that exceed this rate receive an `error` frame with code `RATE_LIMIT_EXCEEDED` and the offending message is dropped. The connection is not closed.

### Message Size Limit

If `max_message_size_kb` is configured, the engine rejects any message whose serialized JSON body exceeds this limit. The connection receives `error` with code `MESSAGE_TOO_LARGE`.

---

## 11. Database Integration

The Database module integrates with the Realtime engine through the `DatabaseEventBridge`. After every successful document write, the database service layer calls `RealtimeServices.PublishDatabaseEvent()`. Realtime **never** initiates database writes.

### Integration Flow

```
SDK / Dashboard
       │
       ▼
POST /v1/database/collections/users/documents
       │
       ▼
  Database Engine (writes, validates, audits)
       │
       ▼
  Document written to PostgreSQL
       │
       ▼
  RealtimeServices.PublishDatabaseEvent(
    projectID: uuid,
    collection: "users",
    event: "database.document.created",
    docID: "alice",
    data: { ... }
  )
       │
       ▼
  Hub.Broadcast to "database:users"         (collection-level)
  Hub.Broadcast to "database:users/alice"   (document-level)
       │
       ▼
  All subscribed SDK clients receive:
  {
    "type": "event",
    "event": "database.document.created",
    "channel": "database:users",
    "data": {
      "doc_id": "alice",
      "collection": "users",
      "data": { "name": "Alice", "email": "alice@example.com" },
      "version": 1,
      "created_at": "2024-06-15T10:30:45Z"
    },
    "timestamp": 1718449845000
  }
```

### Database Event Types

| Event | Trigger |
|---|---|
| `database.document.created` | A new document was inserted into a collection |
| `database.document.updated` | A document was replaced via PUT |
| `database.document.patched` | A document was partially updated via PATCH |
| `database.document.deleted` | A document was soft-deleted |
| `database.document.restored` | A soft-deleted document was restored |
| `database.collection.created` | A new collection was created |
| `database.collection.deleted` | A collection was deleted |

### Channel Subscription Patterns

| Pattern | Receives |
|---|---|
| `database:users` | All document events in the `users` collection, plus that collection's own `database.collection.created`/`database.collection.deleted` lifecycle events |
| `database:users/alice` | Events for document `alice` in `users` only |
| `database:posts` | All document events in `posts`, plus `posts`' own lifecycle events |
| `database:posts/<docId>` | Events for a specific post |

`database.collection.created`/`.deleted` publish ONLY to the collection-level channel (`database:<path>`) — there is no per-document channel for a collection lifecycle event, since no single document is involved. A client must already be subscribed to `database:<path>` to receive `database.collection.created` for that path; subscribing to a collection's channel before it exists is valid (channel names aren't validated against existing collections) and is how a client would learn the moment a given collection first gets created.

The event's `data` payload shape differs from document events — there is no `doc_id`/`data`/`version` describing document content, only the collection's own metadata:

```json
{
  "event": "database.collection.created",
  "channel": "database:reports",
  "data": {
    "path": "reports",
    "name": "reports",
    "parent_path": null,
    "document_count": 0
  },
  "timestamp": 1718449845000
}
```

`database.collection.deleted`'s `data` carries only `{ "path": "..." }` — the collection's other metadata no longer exists to describe once it's been removed.

### Realtime Never Writes

This is a fundamental constraint of the architecture:

- Realtime only **reads** project settings and **writes** usage/audit rows
- Realtime **never** inserts, updates, or deletes documents
- The Database module is the sole authority on document state
- The Realtime engine is a **read-only event distribution system** over the top of the database

---

## 12. WebSocket Protocol

All communication over the WebSocket connection uses JSON frames. Both directions follow the same envelope structure.

### Inbound Message Schema (Client → Server)

```json
{
  "type": "string",
  "channel": "string (optional)",
  "event": "string (optional)",
  "data": "any (optional)",
  "status": "string (optional, for presence)",
  "id": "string (optional, echoed in response)"
}
```

| Field | Type | Required | Description |
|---|---|---|---|
| `type` | `string` | ✅ | Message type: `subscribe`, `unsubscribe`, `publish`, `presence`, `ping` |
| `channel` | `string` | Conditional | Required for subscribe, unsubscribe, publish, presence |
| `event` | `string` | Conditional | Required for publish — the event name delivered to subscribers |
| `data` | `any` | ❌ | Payload for publish or presence metadata |
| `status` | `string` | Conditional | Required for presence: `online`, `away`, `busy`, `invisible` |
| `id` | `string` | ❌ | Client request ID — echoed in server response for correlation |

### Outbound Message Schema (Server → Client)

```json
{
  "type": "string",
  "channel": "string (optional)",
  "event": "string (optional)",
  "data": "any (optional)",
  "id": "string (optional)",
  "code": "string (optional, error only)",
  "message": "string (optional, error only)",
  "timestamp": 1718449845000
}
```

| Field | Type | Description |
|---|---|---|
| `type` | `string` | Frame type: `connected`, `subscribed`, `unsubscribed`, `event`, `published`, `presence`, `presence_set`, `pong`, `error` |
| `channel` | `string` | The channel this frame relates to (when applicable) |
| `event` | `string` | The event name (for `event` and `published` frames) |
| `data` | `any` | Event payload |
| `id` | `string` | Echoed client request `id` (when provided) |
| `code` | `string` | Machine-readable error code (error frames only) |
| `message` | `string` | Human-readable description (error frames only) |
| `timestamp` | `integer` | Unix milliseconds (always present) |

### Message Reference

#### `ping` / `pong`

**Client → Server:**
```json
{ "type": "ping", "id": "hb-001" }
```

**Server → Client:**
```json
{ "type": "pong", "id": "hb-001", "timestamp": 1718449845000 }
```

**Direction:** Bidirectional. The server also sends WebSocket-level ping control frames on the heartbeat interval.

---

#### `subscribe`

**Client → Server:**
```json
{
  "type": "subscribe",
  "channel": "database:posts",
  "id": "sub-001"
}
```

**Server → Client (success):**
```json
{
  "type": "subscribed",
  "channel": "database:posts",
  "id": "sub-001",
  "timestamp": 1718449845000
}
```

**Server → Client (error — channel required):**
```json
{
  "type": "error",
  "code": "CHANNEL_REQUIRED",
  "message": "channel is required",
  "id": "sub-001",
  "timestamp": 1718449845000
}
```

---

#### `unsubscribe`

**Client → Server:**
```json
{
  "type": "unsubscribe",
  "channel": "database:posts",
  "id": "unsub-001"
}
```

**Server → Client:**
```json
{
  "type": "unsubscribed",
  "channel": "database:posts",
  "id": "unsub-001",
  "timestamp": 1718449845000
}
```

---

#### `publish`

**Client → Server:**
```json
{
  "type": "publish",
  "channel": "broadcast/chat",
  "event": "message.sent",
  "data": {
    "text": "Hello world!",
    "sender": "alice"
  },
  "id": "pub-001"
}
```

**Server → Client (sender — acknowledgement):**
```json
{
  "type": "published",
  "channel": "broadcast/chat",
  "event": "message.sent",
  "id": "pub-001",
  "timestamp": 1718449845000
}
```

**Server → Client (all other subscribers — event delivery):**
```json
{
  "type": "event",
  "channel": "broadcast/chat",
  "event": "message.sent",
  "data": {
    "text": "Hello world!",
    "sender": "alice"
  },
  "timestamp": 1718449845000
}
```

---

#### `presence`

**Client → Server:**
```json
{
  "type": "presence",
  "channel": "presence/room-1",
  "status": "online",
  "data": {
    "display_name": "Alice",
    "avatar_url": "https://cdn.example.com/alice.jpg"
  },
  "id": "pres-001"
}
```

**Server → Client (sender — acknowledgement):**
```json
{
  "type": "presence_set",
  "channel": "presence/room-1",
  "id": "pres-001",
  "timestamp": 1718449845000
}
```

**Server → all other subscribers (join event):**
```json
{
  "type": "presence",
  "event": "presence.join",
  "channel": "presence/room-1",
  "data": {
    "user_id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
    "status": "online",
    "metadata": {
      "display_name": "Alice",
      "avatar_url": "https://cdn.example.com/alice.jpg"
    }
  },
  "timestamp": 1718449845000
}
```

---

#### `connected` (Server-initiated on connect)

```json
{
  "type": "connected",
  "data": {
    "client_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "project_id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
    "authenticated": true,
    "user_id": "018e8f2a-aaaa-7d4e-9f0a-2b5c8d3e6f1a",
    "settings": {
      "heartbeat_interval_sec": 30,
      "reconnect_enabled": true,
      "reconnect_interval_sec": 1,
      "reconnect_max_attempts": 10,
      "max_message_size_kb": 256,
      "offline_queue_enabled": false
    }
  },
  "timestamp": 1718449845000
}
```

---

#### `event` (Server-initiated — database or broadcast delivery)

```json
{
  "type": "event",
  "channel": "database:users",
  "event": "database.document.created",
  "data": {
    "doc_id": "alice",
    "collection": "users",
    "data": {
      "name": "Alice",
      "email": "alice@example.com"
    },
    "version": 1,
    "created_at": "2024-06-15T10:30:45Z"
  },
  "timestamp": 1718449845000
}
```

---

#### `error` (Server-initiated)

```json
{
  "type": "error",
  "code": "CHANNEL_REQUIRED",
  "message": "channel is required",
  "id": "sub-001",
  "timestamp": 1718449845000
}
```

---

## 13. REST API Reference — SDK

These endpoints are available to SDK clients using an API key. They are an alternative to WebSocket for clients that cannot maintain a persistent connection.

---

### `POST /v1/realtime/publish`

Broadcasts an event to a channel. Requires a `write` API key.

**Request Headers**

| Header | Required | Value |
|---|---|---|
| `x-api-key` | ✅ | Your project API key |
| `Content-Type` | ✅ | `application/json` |
| `Authorization` | ❌ | `Bearer <user_jwt>` — optional user identity |

**Request Body**

```json
{
  "channel": "broadcast/notifications",
  "event": "new_order",
  "data": {
    "order_id": "ord_9f0a2b5c",
    "amount": 42.00
  }
}
```

| Field | Type | Required | Description |
|---|---|---|---|
| `channel` | `string` | ✅ | Target channel name |
| `event` | `string` | ✅ | Event name delivered to subscribers |
| `data` | `any` | ❌ | Arbitrary event payload |

**Success Response `200`**

```json
{
  "success": true,
  "message": "published",
  "data": {
    "channel": "broadcast/notifications",
    "event": "new_order"
  }
}
```

**Error Responses**

| Status | Code | Cause |
|---|---|---|
| `400` | `INVALID_REQUEST` | Missing `channel` or `event` |
| `401` | `API_KEY_MISSING` | No API key provided |
| `401` | `API_KEY_INVALID` | Key not found or revoked |
| `403` | `FORBIDDEN` | Insufficient permission (read-only key) |

**cURL**

```bash
curl -X POST https://api.superso.live/v1/realtime/publish \
  -H "Content-Type: application/json" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c" \
  -d '{
    "channel": "broadcast/notifications",
    "event": "new_order",
    "data": { "order_id": "ord_9f0a2b5c" }
  }'
```

---

### `POST /v1/realtime/broadcast`

Alias for `/publish`. Identical behavior. Included for SDK ergonomics.

---

### `GET /v1/realtime/presence/:channel`

Returns the current presence state for a channel. Requires a `read` API key.

**Request Headers**

| Header | Required | Value |
|---|---|---|
| `x-api-key` | ✅ | Your project API key |

**URL Parameters**

| Parameter | Description |
|---|---|
| `:channel` | URL-encoded channel name (e.g., `presence%2Flobby` for `presence/lobby`) |

**Success Response `200`**

```json
{
  "success": true,
  "message": "presence loaded",
  "data": {
    "channel": "presence/lobby",
    "presence": [
      {
        "user_id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
        "status": "online",
        "metadata": { "display_name": "Alice" },
        "updated_at": "2024-06-15T10:30:45Z"
      },
      {
        "user_id": "018e8f2a-bbbb-7d4e-9f0a-2b5c8d3e6f1a",
        "status": "away",
        "metadata": { "display_name": "Bob" },
        "updated_at": "2024-06-15T10:28:12Z"
      }
    ],
    "total": 2
  }
}
```

**cURL**

```bash
curl "https://api.superso.live/v1/realtime/presence/presence%2Flobby" \
  -H "x-api-key: superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c"
```

---

## 14. REST API Reference — Admin Dashboard

All admin endpoints are protected by a valid user JWT (project owner or admin). They are used exclusively by the Superso dashboard.

**Common Headers**

```http
Authorization: Bearer <dashboard_jwt>
Content-Type: application/json
```

**Base Path**

```
/api/v1/projects/:projectId/realtime
```

---

### `GET /overview`

Returns live connection counts and today's usage metrics.

**Success Response `200`**

```json
{
  "success": true,
  "message": "realtime overview",
  "data": {
    "active_connections": 142,
    "active_channels": 38,
    "active_subscribers": 491,
    "today_messages": 28450,
    "today_broadcasts": 1203,
    "today_connections": 876,
    "today_bandwidth_bytes": 10485760,
    "realtime_enabled": true,
    "updated_at": "2024-06-15T10:31:00Z"
  }
}
```

| Field | Description |
|---|---|
| `active_connections` | WebSocket connections open right now (in-memory count) |
| `active_channels` | Unique channels with at least one subscriber right now |
| `active_subscribers` | Total subscription slots across all active channels |
| `today_messages` | Total messages processed since midnight UTC |
| `today_broadcasts` | Total broadcast events dispatched since midnight UTC |
| `today_connections` | Total connection events since midnight UTC |
| `today_bandwidth_bytes` | Total bytes of outbound event payloads since midnight UTC |
| `realtime_enabled` | Whether the realtime module is active for this project |

**cURL**

```bash
curl "https://api.superso.live/api/v1/projects/018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a/realtime/overview" \
  -H "Authorization: Bearer <dashboard_jwt>"
```

---

### `GET /connections`

Lists all active WebSocket connections for this project.

**Success Response `200`**

```json
{
  "success": true,
  "message": "connections loaded",
  "data": {
    "connections": [
      {
        "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
        "user_id": "018e8f2a-aaaa-7d4e-9f0a-2b5c8d3e6f1a",
        "ip_address": "196.201.45.12",
        "user_agent": "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7)...",
        "channels": ["database:users", "presence/lobby"],
        "connected_at": "2024-06-15T10:15:00Z",
        "duration_sec": 960
      }
    ],
    "total": 1
  }
}
```

| Field | Description |
|---|---|
| `id` | Unique client UUID assigned at connection time |
| `user_id` | Authenticated user UUID, or `null` for anonymous connections |
| `ip_address` | Client IP (X-Forwarded-For preferred when behind proxy) |
| `user_agent` | HTTP User-Agent string |
| `channels` | List of channel names this client is currently subscribed to |
| `connected_at` | ISO 8601 connection timestamp |
| `duration_sec` | Seconds elapsed since connection |

---

### `DELETE /connections/:connId`

Forcibly closes a specific WebSocket connection.

**URL Parameters**

| Parameter | Description |
|---|---|
| `:connId` | Client UUID from the connections list |

**Success Response `200`**

```json
{
  "success": true,
  "message": "connection closed",
  "data": null
}
```

**Error Responses**

| Status | Code | Cause |
|---|---|---|
| `404` | `NOT_FOUND` | Connection ID not found (client may have already disconnected) |
| `400` | `BAD_REQUEST` | Missing connection ID |

**cURL**

```bash
curl -X DELETE \
  "https://api.superso.live/api/v1/projects/018e8f2a.../realtime/connections/a1b2c3d4-e5f6-7890-abcd-ef1234567890" \
  -H "Authorization: Bearer <dashboard_jwt>"
```

---

### `GET /channels`

Lists all active channels with subscriber counts.

**Success Response `200`**

```json
{
  "success": true,
  "message": "channels loaded",
  "data": {
    "channels": [
      {
        "name": "database:users",
        "type": "database",
        "subscribers": 42
      },
      {
        "name": "presence/lobby",
        "type": "presence",
        "subscribers": 18
      },
      {
        "name": "broadcast/notifications",
        "type": "broadcast",
        "subscribers": 97
      }
    ],
    "total": 3
  }
}
```

---

### `GET /presence`

Returns presence state for a channel.

**Query Parameters**

| Parameter | Type | Default | Description |
|---|---|---|---|
| `channel` | `string` | `presence/default` | Channel to query |

**Success Response `200`**

```json
{
  "success": true,
  "message": "presence loaded",
  "data": {
    "channel": "presence/lobby",
    "presence": [
      {
        "user_id": "018e8f2a-aaaa-7d4e-9f0a-2b5c8d3e6f1a",
        "status": "online",
        "metadata": { "display_name": "Alice" },
        "updated_at": "2024-06-15T10:30:45Z"
      }
    ],
    "total": 1
  }
}
```

**cURL**

```bash
curl "https://api.superso.live/api/v1/projects/018e8f2a.../realtime/presence?channel=presence%2Flobby" \
  -H "Authorization: Bearer <dashboard_jwt>"
```

---

### `POST /broadcast`

Sends an event to a channel from the admin dashboard.

**Request Body**

```json
{
  "channel": "broadcast/announcements",
  "event": "system.maintenance",
  "data": {
    "message": "Scheduled maintenance in 5 minutes.",
    "duration_min": 15
  }
}
```

| Field | Type | Required | Description |
|---|---|---|---|
| `channel` | `string` | ✅ | Target channel |
| `event` | `string` | ✅ | Event name |
| `data` | `any` | ❌ | Event payload |

**Success Response `200`**

```json
{
  "success": true,
  "message": "broadcast sent",
  "data": {
    "channel": "broadcast/announcements",
    "event": "system.maintenance"
  }
}
```

---

### `GET /usage`

Returns daily usage metrics.

**Query Parameters**

| Parameter | Type | Default | Max | Description |
|---|---|---|---|---|
| `days` | `integer` | `30` | `90` | Number of days to return |

**Success Response `200`**

```json
{
  "success": true,
  "message": "usage loaded",
  "data": {
    "usage": [
      {
        "id": "018e8f2a-1234-7d4e-9f0a-2b5c8d3e6f1a",
        "project_id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
        "date": "2024-06-15",
        "total_connections": 876,
        "peak_connections": 142,
        "total_messages": 28450,
        "total_broadcasts": 1203,
        "total_subscriptions": 3241,
        "total_bandwidth_bytes": 10485760,
        "total_reconnects": 34,
        "total_errors": 12,
        "updated_at": "2024-06-15T23:59:59Z"
      }
    ],
    "days": 30
  }
}
```

| Field | Description |
|---|---|
| `total_connections` | Total WebSocket connect events for the day |
| `peak_connections` | Highest simultaneous connection count recorded during the day |
| `total_messages` | Total inbound messages processed (subscribe + publish + presence + ping) |
| `total_broadcasts` | Total broadcast events dispatched to subscribers |
| `total_subscriptions` | Total subscribe events |
| `total_bandwidth_bytes` | Total bytes of outbound event payloads |
| `total_reconnects` | Number of reconnect events (client reconnected after disconnect) |
| `total_errors` | Total error frames sent |

---

### `GET /audit`

Returns paginated realtime audit logs.

**Query Parameters**

| Parameter | Type | Default | Description |
|---|---|---|---|
| `limit` | `integer` | `50` | Records per page (max 100) |
| `offset` | `integer` | `0` | Pagination offset |

**Success Response `200`**

```json
{
  "success": true,
  "message": "audit logs loaded",
  "data": {
    "entries": [
      {
        "id": "018e8f2a-5678-7d4e-9f0a-2b5c8d3e6f1a",
        "project_id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
        "event_type": "connect",
        "actor_id": "018e8f2a-aaaa-7d4e-9f0a-2b5c8d3e6f1a",
        "actor_type": "user",
        "channel": null,
        "ip_address": "196.201.45.12",
        "user_agent": "Mozilla/5.0...",
        "result": "success",
        "message": null,
        "metadata": {},
        "created_at": "2024-06-15T10:15:00Z"
      },
      {
        "id": "018e8f2a-9999-7d4e-9f0a-2b5c8d3e6f1a",
        "project_id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
        "event_type": "auth_failed",
        "actor_id": null,
        "actor_type": "anonymous",
        "channel": null,
        "ip_address": "10.0.0.5",
        "user_agent": "python-requests/2.31.0",
        "result": "failure",
        "message": "invalid or revoked API key",
        "metadata": {},
        "created_at": "2024-06-15T10:16:22Z"
      }
    ],
    "total": 2847,
    "has_more": true
  }
}
```

**Audit Event Types**

| `event_type` | `actor_type` | Description |
|---|---|---|
| `connect` | `user` / `anonymous` | Client successfully connected |
| `disconnect` | `user` / `anonymous` | Client disconnected |
| `subscribe` | `user` / `anonymous` | Client subscribed to a channel |
| `unsubscribe` | `user` / `anonymous` | Client unsubscribed from a channel |
| `broadcast` | `user` / `system` | Event broadcast to a channel |
| `publish` | `user` / `anonymous` | Client published an event |
| `auth_failed` | `anonymous` | API key or JWT validation failed |
| `rate_limited` | `user` / `anonymous` | Message rate limit exceeded |

---

### `GET /settings`

Returns the project's realtime configuration.

**Success Response `200`**

```json
{
  "success": true,
  "message": "settings loaded",
  "data": {
    "id": "018e8f2a-1111-7d4e-9f0a-2b5c8d3e6f1a",
    "project_id": "018e8f2a-1b3c-7d4e-9f0a-2b5c8d3e6f1a",
    "enabled": true,
    "max_connections": 0,
    "max_channels": 0,
    "max_subscribers_per_channel": 0,
    "heartbeat_interval_sec": 30,
    "connection_timeout_sec": 300,
    "presence_enabled": true,
    "broadcast_enabled": true,
    "offline_queue_enabled": false,
    "offline_queue_ttl_sec": 300,
    "max_message_size_kb": 256,
    "rate_limit_per_sec": 0,
    "reconnect_enabled": true,
    "reconnect_max_attempts": 10,
    "reconnect_interval_sec": 1,
    "audit_enabled": true,
    "created_at": "2024-06-01T08:00:00Z",
    "updated_at": "2024-06-15T10:00:00Z"
  }
}
```

---

### `PUT /settings`

Updates the project's realtime configuration. All fields are optional; only provided fields are updated.

**Request Body**

```json
{
  "enabled": true,
  "max_connections": 1000,
  "heartbeat_interval_sec": 45,
  "audit_enabled": true
}
```

**Success Response `200`**

Returns the full updated settings object (same schema as `GET /settings`).

**Error Responses**

| Status | Code | Cause |
|---|---|---|
| `400` | `BAD_REQUEST` | Invalid field types in body |
| `500` | `INTERNAL_ERROR` | Database write failed |

---

## 15. Event Payloads

### Full Event Catalogue

| Event | Source | Description |
|---|---|---|
| `connection.open` | Server | Client connected |
| `connection.closed` | Server | Client disconnected cleanly |
| `connection.timeout` | Server | Client evicted due to heartbeat timeout |
| `connection.reconnect` | Client | Client re-initiated connection after disconnect |
| `channel.subscribed` | Server | Client joined a channel |
| `channel.unsubscribed` | Server | Client left a channel |
| `presence.join` | Server | Authenticated user joined a presence channel |
| `presence.leave` | Server | User left (or disconnected from) a presence channel |
| `presence.sync` | Server | Full presence state sync for a channel |
| `broadcast.sent` | Server | Dashboard or server broadcast dispatched |
| `broadcast.received` | Client | Client received a broadcast event |
| `database.document.created` | Database bridge | Document created |
| `database.document.updated` | Database bridge | Document replaced |
| `database.document.patched` | Database bridge | Document partially updated |
| `database.document.deleted` | Database bridge | Document soft-deleted |
| `database.document.restored` | Database bridge | Soft-deleted document restored |
| `database.collection.created` | Database bridge | New collection created |
| `database.collection.deleted` | Database bridge | Collection deleted |
| `authentication.success` | Server | JWT validated successfully |
| `authentication.failed` | Server | JWT invalid — fell back to anonymous |
| `heartbeat.ping` | Server | WebSocket-level ping sent |
| `heartbeat.pong` | Client | WebSocket-level pong received |
| `system.shutdown` | Server | Server shutting down gracefully |

### Database Event Payload

```json
{
  "type": "event",
  "channel": "database:posts",
  "event": "database.document.updated",
  "data": {
    "doc_id": "KdX7mNpQ9vRw2sTu",
    "collection": "posts",
    "data": {
      "title": "Hello World — Updated",
      "published": true,
      "updated_at": "2024-06-15T10:30:45Z"
    },
    "version": 4,
    "updated_at": "2024-06-15T10:30:45Z"
  },
  "timestamp": 1718449845000
}
```

### Presence Join Payload

```json
{
  "type": "presence",
  "event": "presence.join",
  "channel": "presence/room-1",
  "data": {
    "user_id": "018e8f2a-aaaa-7d4e-9f0a-2b5c8d3e6f1a",
    "status": "online",
    "metadata": {
      "display_name": "Alice",
      "avatar_url": "https://cdn.example.com/alice.jpg",
      "role": "admin"
    }
  },
  "timestamp": 1718449845000
}
```

### Presence Leave Payload

```json
{
  "type": "presence",
  "event": "presence.leave",
  "channel": "presence/room-1",
  "data": {
    "user_id": "018e8f2a-aaaa-7d4e-9f0a-2b5c8d3e6f1a"
  },
  "timestamp": 1718449900000
}
```

### Custom Broadcast Payload

```json
{
  "type": "event",
  "channel": "broadcast/orders",
  "event": "order.status_changed",
  "data": {
    "order_id": "ord_9f0a2b5c",
    "previous_status": "pending",
    "new_status": "confirmed",
    "updated_at": "2024-06-15T10:31:00Z"
  },
  "timestamp": 1718449860000
}
```

---

## 16. Error Codes

All error frames follow this structure:

```json
{
  "type": "error",
  "code": "CHANNEL_REQUIRED",
  "message": "channel is required",
  "id": "req-001",
  "timestamp": 1718449845000
}
```

### WebSocket Error Codes

| Code | HTTP Equivalent | Description |
|---|---|---|
| `API_KEY_MISSING` | 400 | No `api_key` in query params or `X-Api-Key` header |
| `API_KEY_INVALID` | 401 | Key not found in database or has been revoked |
| `REALTIME_DISABLED` | 403 | The realtime module is disabled for this project |
| `AUTH_REQUIRED` | 403 | Operation requires an authenticated user (e.g., set presence) |
| `CHANNEL_REQUIRED` | 400 | A message was received without a `channel` field |
| `CHANNEL_LIMIT_EXCEEDED` | 429 | Project has reached `max_channels` |
| `SUBSCRIBER_LIMIT_EXCEEDED` | 429 | Channel has reached `max_subscribers_per_channel` |
| `MESSAGE_TOO_LARGE` | 413 | Message payload exceeds `max_message_size_kb` |
| `RATE_LIMIT_EXCEEDED` | 429 | Message rate exceeds `rate_limit_per_sec` |
| `UNKNOWN_TYPE` | 400 | Unrecognized `type` field in inbound message |
| `PRESENCE_DISABLED` | 403 | `presence_enabled` is `false` in project settings |
| `BROADCAST_DISABLED` | 403 | `broadcast_enabled` is `false` in project settings |
| `SERVER_ERROR` | 500 | Internal engine error |

### REST Error Codes

| Code | HTTP Status | Description |
|---|---|---|
| `API_KEY_MISSING` | 401 | No API key provided |
| `API_KEY_INVALID` | 401 | Invalid or revoked API key |
| `FORBIDDEN` | 403 | Insufficient key permission level |
| `INVALID_REQUEST` | 400 | Missing required fields in request body |
| `NOT_FOUND` | 404 | Resource not found (e.g., connection ID) |
| `INTERNAL_ERROR` | 500 | Server-side failure |

### Standard Response Envelope

All REST endpoints return a consistent envelope:

**Success:**
```json
{
  "success": true,
  "message": "human-readable description",
  "data": { ... }
}
```

**Error:**
```json
{
  "success": false,
  "error": {
    "code": "API_KEY_INVALID",
    "message": "invalid or revoked API key"
  }
}
```

---

## 17. Dashboard Reference

The Superso dashboard provides a full visual interface for monitoring and managing the Realtime module. Access it under **Project → Realtime**.

### Overview Page

Displays real-time metrics refreshed on demand.

| Metric | Source | Description |
|---|---|---|
| Active Connections | In-memory Hub | WebSocket connections open right now |
| Active Channels | In-memory Hub | Unique channels with at least one subscriber |
| Active Subscribers | In-memory Hub | Total subscription slots across all channels |
| Messages Today | Usage daily row | Total messages since midnight UTC |
| Broadcasts Today | Usage daily row | Total broadcast events since midnight UTC |
| Connections Today | Usage daily row | Total connect events since midnight UTC |
| Bandwidth Today | Usage daily row | Outbound payload bytes since midnight UTC |
| Realtime Enabled | Settings | Badge showing module enabled/disabled state |

### Connections Page

Lists all currently connected WebSocket clients with:
- Client UUID (truncated for readability)
- User ID badge (Authenticated vs anonymous)
- IP address
- Connection duration
- Connected-at timestamp
- Channel memberships
- **Disconnect** button — forces the connection closed

Use this page to identify stuck or misbehaving clients and forcibly terminate their connections.

### Channels Page

Lists all active channels with:
- Channel name (monospace font for readability)
- Channel type badge (database / presence / broadcast / custom)
- Subscriber count

Includes a filter field for quick lookup by channel name prefix.

### Presence Page

Displays the live presence state of users in any channel.

Enter a channel name (e.g., `presence/lobby`) and click **Load** to retrieve the current presence list. Each entry shows:
- User initial avatar with colored status dot (green = online, amber = away, red = busy, gray = offline/invisible)
- User ID
- Status label
- Last updated timestamp

### Usage Page

Displays a daily breakdown of realtime usage with configurable range (7, 14, 30, 60, or 90 days).

**Summary Cards:**
- Total Connections
- Peak Connections
- Total Messages
- Total Broadcasts
- Total Bandwidth
- Total Errors (shown in red when non-zero)

**Daily Table Columns:**
- Date
- Connections
- Peak (simultaneous)
- Messages
- Broadcasts
- Bandwidth
- Errors

### Audit Logs Page

Paginated table of all realtime audit events (50 per page). Columns:
- Event type with icon (→ connect, ← disconnect, + subscribe, − unsubscribe, ⊕ broadcast, ↑ publish, ✕ auth_failed, ⚠ rate_limited)
- Actor ID (truncated) and actor type
- Channel (monospace)
- Result badge (success / failure / denied)
- Timestamp

### Settings Page

Full configuration interface divided into five sections. All changes apply immediately on save — no restart required.

See Section 18 for complete settings documentation.

---

## 18. Settings Reference

Settings are stored in `realtime_settings` per project and loaded on each connection. A settings change takes effect for new connections; existing connections continue with the settings active at connect time until they reconnect.

### General

| Setting | Type | Default | Description |
|---|---|---|---|
| `enabled` | `boolean` | `true` | Master switch. When `false`, all new WebSocket connections are rejected with `403 REALTIME_DISABLED`. Existing connections are not terminated immediately but will not reconnect. |
| `presence_enabled` | `boolean` | `true` | When `false`, `presence` messages return `error` with code `PRESENCE_DISABLED`. Existing presence entries are not cleared. |
| `broadcast_enabled` | `boolean` | `true` | When `false`, `publish` messages and REST broadcast calls return `BROADCAST_DISABLED`. Database events are still distributed. |
| `audit_enabled` | `boolean` | `true` | When `false`, no audit rows are written. Reduces database write load at the cost of auditability. |

### Limits

| Setting | Type | Default | Description |
|---|---|---|---|
| `max_connections` | `integer` | `0` | Maximum simultaneous WebSocket connections. `0` = unlimited. When reached, new connections are rejected with `429`. |
| `max_channels` | `integer` | `0` | Maximum active channels per project. `0` = unlimited. When reached, subscribe to new channels fails with `CHANNEL_LIMIT_EXCEEDED`. |
| `max_subscribers_per_channel` | `integer` | `0` | Maximum subscribers per channel. `0` = unlimited. When reached, subscribe returns `SUBSCRIBER_LIMIT_EXCEEDED`. |
| `max_message_size_kb` | `integer` | `256` | Maximum inbound message payload in kilobytes. Messages exceeding this size return `MESSAGE_TOO_LARGE` and are dropped. |
| `rate_limit_per_sec` | `integer` | `0` | Maximum inbound messages per second per connection. `0` = unlimited. Excess messages return `RATE_LIMIT_EXCEEDED` and are dropped. |

### Connection

| Setting | Type | Default | Description |
|---|---|---|---|
| `heartbeat_interval_sec` | `integer` | `30` | How often the server sends a WebSocket-level ping control frame. Clients must respond with a pong within `connection_timeout_sec`. |
| `connection_timeout_sec` | `integer` | `300` | Idle connection timeout. A connection with no message activity (including heartbeat pongs) for this many seconds is forcibly closed. |

### Reconnect

| Setting | Type | Default | Description |
|---|---|---|---|
| `reconnect_enabled` | `boolean` | `true` | Communicated to SDKs via the `connected` frame. When `false`, SDKs should not attempt automatic reconnect. |
| `reconnect_max_attempts` | `integer` | `10` | Communicated to SDKs. Maximum number of reconnect attempts before giving up. `0` = unlimited. |
| `reconnect_interval_sec` | `integer` | `1` | Communicated to SDKs. Base reconnect interval in seconds. SDKs implement exponential backoff starting from this value. |

### Offline Queue

| Setting | Type | Default | Description |
|---|---|---|---|
| `offline_queue_enabled` | `boolean` | `false` | When `true`, events delivered to a channel while a subscriber is temporarily disconnected are buffered. On reconnect and re-subscribe, the buffer is drained before live events resume. |
| `offline_queue_ttl_sec` | `integer` | `300` | How long to retain buffered events for a disconnected client. Events older than this TTL are discarded. |

---

## 19. SDK Examples

The WebSocket URL and API key are the only configuration values SDKs require. All examples below use the development URL.

### JavaScript / TypeScript

```typescript
// realtime.ts
const API_KEY = 'superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c';
const USER_TOKEN = 'eyJhbGci...'; // from SuperAuth login

class SupersoRealtime {
  private ws: WebSocket | null = null;
  private listeners = new Map<string, Set<Function>>();
  private reconnectAttempts = 0;
  private maxReconnectAttempts = 10;
  private reconnectInterval = 1000;
  private settings: Record<string, unknown> = {};

  connect(): Promise<void> {
    return new Promise((resolve, reject) => {
      const url = `ws://localhost:8080/v1/realtime?api_key=${API_KEY}&token=${USER_TOKEN}`;
      this.ws = new WebSocket(url);

      this.ws.onopen = () => {
        this.reconnectAttempts = 0;
      };

      this.ws.onmessage = (event) => {
        const msg = JSON.parse(event.data);
        if (msg.type === 'connected') {
          this.settings = msg.data.settings;
          resolve();
          this.startHeartbeat();
        }
        this.dispatch(msg);
      };

      this.ws.onclose = () => {
        this.scheduleReconnect();
      };

      this.ws.onerror = (err) => {
        reject(err);
      };
    });
  }

  subscribe(channel: string): Promise<void> {
    return new Promise((resolve) => {
      const id = `sub-${Date.now()}`;
      const handler = (msg: any) => {
        if (msg.type === 'subscribed' && msg.channel === channel && msg.id === id) {
          this.off('*', handler);
          resolve();
        }
      };
      this.on('*', handler);
      this.send({ type: 'subscribe', channel, id });
    });
  }

  unsubscribe(channel: string): void {
    this.send({ type: 'unsubscribe', channel });
  }

  publish(channel: string, event: string, data?: unknown): void {
    this.send({ type: 'publish', channel, event, data });
  }

  presence(channel: string, status: string, metadata?: unknown): void {
    this.send({ type: 'presence', channel, status, data: metadata });
  }

  on(event: string, handler: Function): void {
    if (!this.listeners.has(event)) this.listeners.set(event, new Set());
    this.listeners.get(event)!.add(handler);
  }

  once(event: string, handler: Function): void {
    const wrapper = (...args: unknown[]) => {
      handler(...args);
      this.off(event, wrapper);
    };
    this.on(event, wrapper);
  }

  off(event: string, handler: Function): void {
    this.listeners.get(event)?.delete(handler);
  }

  listen(channel: string, event: string, handler: Function): void {
    this.on('event', (msg: any) => {
      if (msg.channel === channel && msg.event === event) {
        handler(msg.data, msg);
      }
    });
  }

  disconnect(): void {
    this.ws?.close();
    this.ws = null;
  }

  private send(msg: unknown): void {
    if (this.ws?.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify(msg));
    }
  }

  private dispatch(msg: any): void {
    const handlers = this.listeners.get(msg.type) ?? new Set();
    const wildcards = this.listeners.get('*') ?? new Set();
    [...handlers, ...wildcards].forEach((h) => h(msg));
  }

  private startHeartbeat(): void {
    const intervalSec = (this.settings.heartbeat_interval_sec as number) ?? 30;
    setInterval(() => {
      this.send({ type: 'ping', id: `hb-${Date.now()}` });
    }, intervalSec * 1000);
  }

  private scheduleReconnect(): void {
    if (this.reconnectAttempts >= this.maxReconnectAttempts) return;
    const delay = this.reconnectInterval * Math.pow(2, this.reconnectAttempts);
    setTimeout(() => {
      this.reconnectAttempts++;
      this.connect().catch(() => {});
    }, delay);
  }
}

// Usage
const realtime = new SupersoRealtime();
await realtime.connect();

await realtime.subscribe('database:users');
await realtime.subscribe('presence/lobby');

realtime.listen('database:users', 'database.document.created', (data) => {
  console.log('New user:', data);
});

realtime.presence('presence/lobby', 'online', { display_name: 'Alice' });
```

### React Hook

```tsx
// useRealtime.ts
import { useEffect, useRef, useCallback } from 'react';

export function useRealtimeChannel(
  channel: string,
  event: string,
  handler: (data: unknown) => void,
  deps: unknown[] = []
) {
  const wsRef = useRef<WebSocket | null>(null);

  useEffect(() => {
    const apiKey = import.meta.env.VITE_REALTIME_API_KEY;
    const token = localStorage.getItem('access_token') ?? '';
    const url = `${import.meta.env.VITE_REALTIME_WS_URL}?api_key=${apiKey}&token=${token}`;

    const ws = new WebSocket(url);
    wsRef.current = ws;
    let subscribed = false;

    ws.onmessage = (e) => {
      const msg = JSON.parse(e.data);

      if (msg.type === 'connected' && !subscribed) {
        ws.send(JSON.stringify({ type: 'subscribe', channel }));
        subscribed = true;
      }

      if (msg.type === 'event' && msg.channel === channel && msg.event === event) {
        handler(msg.data);
      }
    };

    return () => {
      ws.close();
    };
  // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [channel, event, ...deps]);
}

// Component usage
function UserList() {
  const [users, setUsers] = useState<User[]>([]);

  useRealtimeChannel('database:users', 'database.document.created', (data: any) => {
    setUsers((prev) => [...prev, data.data]);
  });

  useRealtimeChannel('database:users', 'database.document.deleted', (data: any) => {
    setUsers((prev) => prev.filter((u) => u.id !== data.doc_id));
  });

  return <ul>{users.map((u) => <li key={u.id}>{u.name}</li>)}</ul>;
}
```

### Vue 3 Composable

```typescript
// useRealtime.ts
import { onMounted, onUnmounted, ref } from 'vue';

export function useRealtimeChannel(channel: string, event: string) {
  const data = ref<unknown>(null);
  let ws: WebSocket | null = null;

  onMounted(() => {
    ws = new WebSocket(
      `ws://localhost:8080/v1/realtime?api_key=${import.meta.env.VITE_API_KEY}`
    );

    ws.onmessage = (e) => {
      const msg = JSON.parse(e.data);
      if (msg.type === 'connected') {
        ws!.send(JSON.stringify({ type: 'subscribe', channel }));
      }
      if (msg.type === 'event' && msg.channel === channel && msg.event === event) {
        data.value = msg.data;
      }
    };
  });

  onUnmounted(() => ws?.close());

  return { data };
}

// Component
<script setup lang="ts">
const { data: newUser } = useRealtimeChannel('database:users', 'database.document.created');
</script>
```

### Python

```python
import asyncio
import json
import websockets

API_KEY = "superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c"
USER_TOKEN = "eyJhbGci..."

async def realtime_client():
    url = f"ws://localhost:8080/v1/realtime?api_key={API_KEY}&token={USER_TOKEN}"

    async with websockets.connect(url) as ws:
        # Wait for connected frame
        msg = json.loads(await ws.recv())
        assert msg["type"] == "connected", f"Unexpected frame: {msg}"
        print(f"Connected as client {msg['data']['client_id']}")

        # Subscribe to a channel
        await ws.send(json.dumps({
            "type": "subscribe",
            "channel": "database:users",
            "id": "sub-001"
        }))

        ack = json.loads(await ws.recv())
        assert ack["type"] == "subscribed"
        print(f"Subscribed to {ack['channel']}")

        # Listen for events
        async for raw in ws:
            frame = json.loads(raw)
            if frame["type"] == "event":
                print(f"[{frame['event']}] {frame['channel']}: {frame['data']}")
            elif frame["type"] == "error":
                print(f"Error [{frame['code']}]: {frame['message']}")

asyncio.run(realtime_client())
```

### Go

```go
package main

import (
    "encoding/json"
    "fmt"
    "log"
    "net/url"
    "github.com/gorilla/websocket"
)

const (
    apiKey    = "superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c"
    userToken = "eyJhbGci..."
)

type Message struct {
    Type    string          `json:"type"`
    Channel string          `json:"channel,omitempty"`
    Event   string          `json:"event,omitempty"`
    Data    json.RawMessage `json:"data,omitempty"`
    ID      string          `json:"id,omitempty"`
    Code    string          `json:"code,omitempty"`
    Message string          `json:"message,omitempty"`
}

func main() {
    u := url.URL{
        Scheme:   "ws",
        Host:     "localhost:8080",
        Path:     "/v1/realtime",
        RawQuery: fmt.Sprintf("api_key=%s&token=%s", apiKey, userToken),
    }

    conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
    if err != nil {
        log.Fatal("dial:", err)
    }
    defer conn.Close()

    // Read connected frame
    var connected Message
    conn.ReadJSON(&connected)
    fmt.Printf("Connected: %+v\n", connected)

    // Subscribe
    conn.WriteJSON(Message{Type: "subscribe", Channel: "database:users", ID: "sub-001"})

    // Event loop
    for {
        var msg Message
        if err := conn.ReadJSON(&msg); err != nil {
            log.Println("read:", err)
            break
        }
        switch msg.Type {
        case "subscribed":
            fmt.Printf("Subscribed to %s\n", msg.Channel)
        case "event":
            fmt.Printf("[%s] %s: %s\n", msg.Event, msg.Channel, msg.Data)
        case "error":
            fmt.Printf("Error [%s]: %s\n", msg.Code, msg.Message)
        }
    }
}
```

### Node.js

```javascript
// realtime.js
const WebSocket = require('ws');

const API_KEY = 'superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c';
const TOKEN = 'eyJhbGci...';

const ws = new WebSocket(
  `ws://localhost:8080/v1/realtime?api_key=${API_KEY}&token=${TOKEN}`
);

ws.on('open', () => console.log('WebSocket open'));

ws.on('message', (raw) => {
  const msg = JSON.parse(raw);

  if (msg.type === 'connected') {
    console.log('Connected:', msg.data.client_id);
    // Subscribe after connected
    ws.send(JSON.stringify({ type: 'subscribe', channel: 'database:users' }));
    ws.send(JSON.stringify({ type: 'subscribe', channel: 'presence/lobby' }));
  }

  if (msg.type === 'event') {
    console.log(`[${msg.event}] ${msg.channel}:`, msg.data);
  }

  if (msg.type === 'error') {
    console.error(`Error [${msg.code}]: ${msg.message}`);
  }
});

// Heartbeat
setInterval(() => {
  if (ws.readyState === WebSocket.OPEN) {
    ws.send(JSON.stringify({ type: 'ping', id: `hb-${Date.now()}` }));
  }
}, 30_000);

ws.on('close', () => console.log('Disconnected'));
ws.on('error', console.error);
```

### Flutter / Dart

```dart
// realtime_service.dart
import 'dart:convert';
import 'package:web_socket_channel/web_socket_channel.dart';

class SupersoRealtime {
  static const _apiKey = 'superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c';
  static const _baseUrl = 'ws://localhost:8080/v1/realtime';

  late WebSocketChannel _channel;
  final _handlers = <String, List<Function>>{};

  void connect({String? token}) {
    final uri = Uri.parse(
      '$_baseUrl?api_key=$_apiKey${token != null ? '&token=$token' : ''}'
    );
    _channel = WebSocketChannel.connect(uri);

    _channel.stream.listen((raw) {
      final msg = jsonDecode(raw as String) as Map<String, dynamic>;
      _dispatch(msg);
    });
  }

  void subscribe(String channelName) {
    _send({'type': 'subscribe', 'channel': channelName});
  }

  void unsubscribe(String channelName) {
    _send({'type': 'unsubscribe', 'channel': channelName});
  }

  void publish(String channelName, String event, [dynamic data]) {
    _send({'type': 'publish', 'channel': channelName, 'event': event, 'data': data});
  }

  void setPresence(String channelName, String status, [Map<String, dynamic>? metadata]) {
    _send({'type': 'presence', 'channel': channelName, 'status': status, 'data': metadata});
  }

  void on(String type, Function handler) {
    _handlers.putIfAbsent(type, () => []).add(handler);
  }

  void listen(String channelName, String eventName, Function(dynamic) handler) {
    on('event', (msg) {
      if (msg['channel'] == channelName && msg['event'] == eventName) {
        handler(msg['data']);
      }
    });
  }

  void disconnect() => _channel.sink.close();

  void _send(Map<String, dynamic> msg) {
    _channel.sink.add(jsonEncode(msg));
  }

  void _dispatch(Map<String, dynamic> msg) {
    final type = msg['type'] as String;
    for (final h in (_handlers[type] ?? [])) {
      h(msg);
    }
  }
}

// Usage in a widget
final rt = SupersoRealtime();
rt.connect(token: authService.accessToken);
rt.subscribe('database:products');
rt.listen('database:products', 'database.document.created', (data) {
  setState(() => products.add(Product.fromJson(data['data'])));
});
```

### Swift (iOS / macOS)

```swift
// SupersoRealtime.swift
import Foundation

class SupersoRealtime: NSObject, URLSessionWebSocketDelegate {
    private var webSocketTask: URLSessionWebSocketTask?
    private var handlers: [String: [(Any) -> Void]] = [:]
    private let apiKey: String
    private let baseURL: String

    init(apiKey: String, baseURL: String = "ws://localhost:8080/v1/realtime") {
        self.apiKey = apiKey
        self.baseURL = baseURL
    }

    func connect(token: String? = nil) {
        var urlString = "\(baseURL)?api_key=\(apiKey)"
        if let token = token { urlString += "&token=\(token)" }
        guard let url = URL(string: urlString) else { return }

        let session = URLSession(configuration: .default, delegate: self, delegateQueue: nil)
        webSocketTask = session.webSocketTask(with: url)
        webSocketTask?.resume()
        receive()
    }

    func subscribe(to channel: String) {
        send(["type": "subscribe", "channel": channel])
    }

    func publish(channel: String, event: String, data: [String: Any]? = nil) {
        var msg: [String: Any] = ["type": "publish", "channel": channel, "event": event]
        if let data = data { msg["data"] = data }
        send(msg)
    }

    func setPresence(channel: String, status: String, metadata: [String: Any]? = nil) {
        var msg: [String: Any] = ["type": "presence", "channel": channel, "status": status]
        if let metadata = metadata { msg["data"] = metadata }
        send(msg)
    }

    func on(_ type: String, handler: @escaping (Any) -> Void) {
        handlers[type, default: []].append(handler)
    }

    func disconnect() {
        webSocketTask?.cancel(with: .normalClosure, reason: nil)
    }

    private func receive() {
        webSocketTask?.receive { [weak self] result in
            switch result {
            case .success(let message):
                if case .string(let text) = message,
                   let data = text.data(using: .utf8),
                   let json = try? JSONSerialization.jsonObject(with: data) as? [String: Any] {
                    self?.dispatch(json)
                }
                self?.receive()
            case .failure(let error):
                print("WebSocket error: \(error)")
            }
        }
    }

    private func send(_ msg: [String: Any]) {
        guard let data = try? JSONSerialization.data(withJSONObject: msg),
              let text = String(data: data, encoding: .utf8) else { return }
        webSocketTask?.send(.string(text)) { error in
            if let error = error { print("Send error: \(error)") }
        }
    }

    private func dispatch(_ msg: [String: Any]) {
        guard let type = msg["type"] as? String else { return }
        handlers[type]?.forEach { $0(msg) }
    }
}

// Usage
let rt = SupersoRealtime(apiKey: "superso_dev_4f8a2b1c9d3e7f6a0b5c8d2e1f4a7b3c")
rt.connect(token: authService.accessToken)
rt.subscribe(to: "database:orders")
rt.on("event") { msg in
    guard let m = msg as? [String: Any],
          m["event"] as? String == "database.document.created" else { return }
    print("New order:", m["data"] ?? "")
}
```

### Kotlin (Android)

```kotlin
// SupersoRealtime.kt
import okhttp3.*
import org.json.JSONObject

class SupersoRealtime(
    private val apiKey: String,
    private val baseUrl: String = "ws://localhost:8080/v1/realtime"
) {
    private val client = OkHttpClient()
    private var webSocket: WebSocket? = null
    private val handlers = mutableMapOf<String, MutableList<(JSONObject) -> Unit>>()

    fun connect(token: String? = null) {
        val url = "$baseUrl?api_key=$apiKey${token?.let { "&token=$it" } ?: ""}"
        val request = Request.Builder().url(url).build()

        webSocket = client.newWebSocket(request, object : WebSocketListener() {
            override fun onMessage(webSocket: WebSocket, text: String) {
                val msg = JSONObject(text)
                dispatch(msg)
            }

            override fun onFailure(webSocket: WebSocket, t: Throwable, response: Response?) {
                println("WebSocket error: ${t.message}")
                scheduleReconnect()
            }
        })
    }

    fun subscribe(channel: String) {
        send(JSONObject().put("type", "subscribe").put("channel", channel))
    }

    fun publish(channel: String, event: String, data: JSONObject? = null) {
        send(JSONObject()
            .put("type", "publish")
            .put("channel", channel)
            .put("event", event)
            .apply { data?.let { put("data", it) } })
    }

    fun setPresence(channel: String, status: String, metadata: JSONObject? = null) {
        send(JSONObject()
            .put("type", "presence")
            .put("channel", channel)
            .put("status", status)
            .apply { metadata?.let { put("data", it) } })
    }

    fun on(type: String, handler: (JSONObject) -> Unit) {
        handlers.getOrPut(type) { mutableListOf() }.add(handler)
    }

    fun listen(channel: String, event: String, handler: (JSONObject) -> Unit) {
        on("event") { msg ->
            if (msg.optString("channel") == channel && msg.optString("event") == event) {
                handler(msg)
            }
        }
    }

    fun disconnect() = webSocket?.close(1000, "Goodbye")

    private fun send(msg: JSONObject) {
        webSocket?.send(msg.toString())
    }

    private fun dispatch(msg: JSONObject) {
        handlers[msg.optString("type")]?.forEach { it(msg) }
    }

    private fun scheduleReconnect() {
        Thread.sleep(1000)
        connect()
    }
}
```

### Angular Service

```typescript
// realtime.service.ts
import { Injectable, OnDestroy } from '@angular/core';
import { Subject, Observable } from 'rxjs';
import { filter } from 'rxjs/operators';
import { environment } from '../environments/environment';

interface RealtimeMessage {
  type: string;
  channel?: string;
  event?: string;
  data?: unknown;
  code?: string;
  message?: string;
  timestamp: number;
}

@Injectable({ providedIn: 'root' })
export class RealtimeService implements OnDestroy {
  private ws: WebSocket | null = null;
  private messages$ = new Subject<RealtimeMessage>();

  connect(token?: string): void {
    const url = `${environment.wsUrl}?api_key=${environment.apiKey}${token ? `&token=${token}` : ''}`;
    this.ws = new WebSocket(url);

    this.ws.onmessage = (e) => {
      this.messages$.next(JSON.parse(e.data));
    };

    this.ws.onmessage = ({ data }) => this.messages$.next(JSON.parse(data));
    this.ws.onopen = () => this.send({ type: 'ping' });
  }

  on(type: string): Observable<RealtimeMessage> {
    return this.messages$.pipe(filter((m) => m.type === type));
  }

  channel(channelName: string, event: string): Observable<unknown> {
    return this.messages$.pipe(
      filter((m) => m.type === 'event' && m.channel === channelName && m.event === event),
      filter((m) => !!m.data)
    ) as Observable<unknown>;
  }

  subscribe(channel: string): void {
    this.send({ type: 'subscribe', channel });
  }

  publish(channel: string, event: string, data?: unknown): void {
    this.send({ type: 'publish', channel, event, data });
  }

  presence(channel: string, status: string, metadata?: unknown): void {
    this.send({ type: 'presence', channel, status, data: metadata });
  }

  disconnect(): void {
    this.ws?.close();
    this.ws = null;
  }

  ngOnDestroy(): void {
    this.disconnect();
  }

  private send(msg: unknown): void {
    if (this.ws?.readyState === WebSocket.OPEN) {
      this.ws.send(JSON.stringify(msg));
    }
  }
}
```

---

## 20. Best Practices

### Architecture

**Single connection per client.** Open one WebSocket per browser tab or mobile app instance. Do not open multiple connections for different features — subscribe to multiple channels on the same connection.

**Subscribe after `connected`.** Always wait for the `connected` frame before sending subscribe messages. The Hub will ignore messages received before registration completes.

**Use channel prefixes consistently.** Adopt the naming conventions: `database:<collection>` for database events, `presence/<room>` for online tracking, `broadcast/<topic>` for custom events. This makes channel types immediately readable and allows the dashboard to categorize them correctly.

**Scope channels to resources.** Subscribe to `database:orders/<orderId>` for a detail view and `database:orders` for a list view. Unsubscribe from `database:orders` when the list is not visible to reduce server load.

### Security

**Never expose production API keys in client-side code.** Use environment variables and build-time injection. For web apps, treat the API key as semi-public but rotate it if compromised. For mobile, consider using a proxy endpoint that generates short-lived tokens.

**Use `superso_dev_` keys for development only.** Production deployments must use `superso_live_` keys. `superso_dev_` keys have weaker rate limiting and should never be used in production builds.

**Validate JWT expiry before connecting.** The engine silently ignores expired JWTs and falls back to anonymous mode. If your application requires authentication, check JWT expiry on the SDK side before initiating the WebSocket and refresh the token if needed.

**Set `max_connections` in production.** An unlimited connection count allows a single project to exhaust server resources under DDoS or runaway client conditions. Set a reasonable limit based on your expected user count and connection concurrency.

### Performance

**Keep payloads small.** The `max_message_size_kb` default is 256 KB, but realtime events work best when payloads are well under 4 KB. Send identifiers in events and fetch full data via REST if the payload is large.

**Use document-level subscriptions for high-frequency updates.** If a collection receives thousands of updates per second, subscribe to `database:collection/<docId>` for the specific documents the user is viewing rather than the entire collection.

**Batch subscriptions on connect.** Send multiple subscribe messages in rapid succession immediately after receiving the `connected` frame. The server processes them sequentially but there is no need to wait for `subscribed` acknowledgement before sending the next one.

**Unsubscribe when views are hidden.** In single-page apps and mobile apps, unsubscribe from channels when the user navigates away from the view. This reduces server-side subscriber counts and avoids processing events for invisible views.

### Scaling

**Sticky sessions are required for horizontal scaling.** The Hub is in-memory. All connections for a given project must be routed to the same Hub instance. Use IP hash or cookie-based load balancing to ensure stickiness.

**Use Redis for multi-node deployments.** For deployments with more than one server instance, replace the in-memory Hub with a Redis Pub/Sub backend. All instances subscribe to the Redis channels for their projects and forward events to their local connected clients. This is the standard architecture for horizontally scaled WebSocket services.

**Monitor the `send` buffer.** If a client's outbound `send` channel fills (buffer size: 256 messages), the server force-closes that connection. This indicates either a very slow client or an excessively high event rate. Enable `rate_limit_per_sec` to protect against high-frequency publishers.

**Tune heartbeat for your network.** The default heartbeat of 30 seconds is appropriate for most networks. Mobile applications behind carrier NAT may require a shorter interval (15–20 seconds) to keep the connection alive through network idle timeouts.

### Offline Queue

**Enable the offline queue for critical events only.** The offline queue buffers events in memory. Large TTLs or high event rates for disconnected clients increase memory pressure. Set `offline_queue_ttl_sec` to the minimum acceptable window for your use case.

**Design events to be idempotent.** Even with an offline queue, duplicate delivery is possible during network instability. Design event handlers to be safe to apply more than once (e.g., by checking a `version` field from the database event payload).

---

## 21. Troubleshooting

### Cannot Connect

**Symptom:** WebSocket upgrade returns HTTP 400 or 401.

**Causes and fixes:**

| Cause | Fix |
|---|---|
| Missing `api_key` | Add `?api_key=superso_dev_xxxx` to the WebSocket URL |
| Invalid or revoked API key | Generate a new key in the dashboard under Project → API Keys |
| Realtime disabled for project | Enable it in Project → Realtime → Settings → Enable Realtime |
| Wrong URL | Verify the WebSocket URL matches `ws://host:port/v1/realtime` |
| TLS mismatch in production | Use `wss://` not `ws://` when the server uses HTTPS |
| Firewall blocking port 8080 | Open port 8080 (development) or 443 (production) |

---

### Authentication Failed / Falling Back to Anonymous

**Symptom:** `connected` frame shows `"authenticated": false` despite passing a token.

**Causes and fixes:**

| Cause | Fix |
|---|---|
| Token expired | Refresh the access token before connecting |
| Wrong JWT secret on server | Verify `JWT_SECRET` environment variable matches the issuer |
| Token passed incorrectly | Use `?token=<jwt>` query param or `Authorization: Bearer <jwt>` header |
| Token has no `sub` claim | Ensure the JWT includes a `sub` claim (user UUID) |

---

### No Events Received

**Symptom:** Connection succeeds and subscribe is acknowledged, but no `event` frames arrive.

**Causes and fixes:**

| Cause | Fix |
|---|---|
| Wrong channel name | Verify the channel name matches exactly (case-sensitive) |
| No writes happening | Trigger a database write or send a broadcast to confirm the channel works |
| Database bridge not called | Confirm the database write goes through SuperDatabase — not a direct SQL query |
| Subscribed after the event | Events are only delivered to subscribers active at the time of broadcast |
| `broadcast_enabled = false` | Enable broadcast in Settings if using custom publish events |

---

### Presence Not Appearing

**Symptom:** Users send presence messages but presence list is empty.

**Causes and fixes:**

| Cause | Fix |
|---|---|
| Anonymous connection | Presence requires a valid user JWT — confirm `connected.authenticated = true` |
| `presence_enabled = false` | Enable presence in Settings |
| Wrong channel | Verify the presence channel name matches exactly on both sender and reader |
| Not subscribed to the channel | Subscribe to the presence channel before sending a presence message |

---

### Broadcasts Not Delivered

**Symptom:** POST to `/broadcast` returns 200 but subscribers receive nothing.

**Causes and fixes:**

| Cause | Fix |
|---|---|
| No subscribers on channel | Confirm at least one client is subscribed in the dashboard → Channels page |
| Wrong project API key | The broadcast uses a key from a different project than the subscriber |
| `broadcast_enabled = false` | Enable broadcast in Settings |
| Channel name mismatch | Publisher uses `broadcast/orders`, subscriber uses `orders` — they must match |

---

### Heartbeat Timeout

**Symptom:** Connections close after `connection_timeout_sec` seconds with no explicit client disconnect.

**Causes and fixes:**

| Cause | Fix |
|---|---|
| SDK not responding to pings | Implement pong response in SDK for both WebSocket-level and JSON-level pings |
| Network idle timeout shorter than heartbeat | Reduce `heartbeat_interval_sec` below the network idle timeout (carrier NAT / proxy) |
| Client suspended (mobile backgrounded) | Implement reconnect on app foreground events |

---

### Reconnect Loop

**Symptom:** Client connects, immediately disconnects, and keeps retrying.

**Causes and fixes:**

| Cause | Fix |
|---|---|
| API key revoked | Generate a new API key — the old one will always be rejected |
| JWT expired and required | Refresh the JWT before each reconnect attempt |
| Realtime disabled | Re-enable in Settings; the server rejects all new connections |
| Max connections reached | Check the dashboard → Connections page; increase `max_connections` or close stale connections |

---

### Rate Limit Exceeded

**Symptom:** Error frame with code `RATE_LIMIT_EXCEEDED` on high-frequency publishers.

**Fix:** Batch multiple logical updates into a single publish event. If the limit is too low for your use case, increase `rate_limit_per_sec` in Settings or set it to `0` to disable per-connection rate limiting.

---

### Database Events Not Firing

**Symptom:** Subscribed to `database:users` but no events appear when documents change.

**Causes and fixes:**

| Cause | Fix |
|---|---|
| Changes made via direct SQL | The database bridge only fires for changes through SuperDatabase APIs — direct SQL bypasses it |
| Channel name wrong | Database channels must use the format `database:<collection>` (colon, not slash) |
| Client not subscribed at event time | Events are not buffered (unless offline queue enabled); subscribe before triggering writes |
| Realtime disabled for project | Enable in Settings |

---

## 22. Migration Guide

### From Firebase Realtime Database

| Firebase | Superso Realtime |
|---|---|
| `database().ref('users').on('value', cb)` | Subscribe to `database:users` and listen for all database events |
| `database().ref('users/alice').on('value', cb)` | Subscribe to `database:users/alice` |
| `database().ref('users').push({...})` | `POST /v1/database/collections/users/documents` |
| `database().ref('.info/connected').on(...)` | Listen for `connection.open` / `connection.closed` events |
| Firebase Rules | SuperDatabase Security Rules (per-collection read/write rules) |
| `onDisconnect().set(...)` | Not directly supported — handle via presence disconnect detection |

### From Pusher

| Pusher | Superso Realtime |
|---|---|
| `pusher.subscribe('my-channel')` | `ws.send({ type: 'subscribe', channel: 'my-channel' })` |
| `channel.bind('my-event', cb)` | Listen for `event` frames where `channel = 'my-channel'` and `event = 'my-event'` |
| `pusher.trigger('channel', 'event', data)` | `POST /v1/realtime/broadcast` or WebSocket `publish` |
| Presence channel `presence-*` | Use channel prefix `presence/` |
| `channel.members.each(cb)` | `GET /v1/realtime/presence?channel=presence/room` |
| Pusher Beams | Not part of Realtime — use SuperAuth notifications |
| App key + secret | Superso API key (single credential) |

### From Supabase Realtime

| Supabase | Superso Realtime |
|---|---|
| `supabase.channel('room').subscribe()` | `ws.send({ type: 'subscribe', channel: 'room' })` |
| `.on('postgres_changes', { event: '*', schema: 'public', table: 'users' }, cb)` | Subscribe to `database:users`; listen for `database.document.*` events |
| `.track({ online_at: new Date().toISOString() })` | Send `{ type: 'presence', channel: 'presence/room', status: 'online', data: {...} }` |
| `.send({ type: 'broadcast', event: 'msg', payload: data })` | Send `{ type: 'publish', channel: 'channel', event: 'msg', data: data }` |
| `supabase.removeChannel(channel)` | Send `{ type: 'unsubscribe', channel: 'channel' }` |
| Postgres Row Level Security | SuperDatabase Security Rules |

### From Socket.IO

| Socket.IO | Superso Realtime |
|---|---|
| `io.connect(url)` | `new WebSocket(url + '?api_key=...')` |
| `socket.emit('event', data)` | Send `{ type: 'publish', channel: '...', event: 'event', data: data }` |
| `socket.on('event', cb)` | Listen for `event` frames with matching `event` field |
| `socket.join('room')` | `{ type: 'subscribe', channel: 'room' }` |
| `socket.leave('room')` | `{ type: 'unsubscribe', channel: 'room' }` |
| `io.to('room').emit(...)` | `POST /api/v1/projects/:id/realtime/broadcast` |
| `socket.rooms` | Track subscribed channels client-side |
| Namespaces | Use channel name prefixes (e.g., `admin/`, `user/`) |
| Middleware | API key + JWT middleware on connect |

### Migrating from Long Polling

If your application currently polls a REST endpoint for updates (e.g., `GET /api/notifications` every 5 seconds):

1. **Connect** to `ws://host/v1/realtime?api_key=...` on app load
2. **Subscribe** to the relevant channel (e.g., `broadcast/notifications`)
3. **Remove** the polling interval — events arrive as they happen
4. **Handle** the `event` frame in place of your polling callback
5. **Fallback** — if WebSocket is unavailable, fall back to a longer poll interval (60s) and show a "live updates unavailable" indicator

The REST endpoints remain available for server-to-server use cases where a persistent WebSocket is not appropriate.

---

*Superso Realtime — Official Developer Reference*
*Superso Core v1.0*
