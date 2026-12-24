# Socket routes and event contracts

Four SDK surfaces use the shared WebSocket transport. They have separate ownership and subscription semantics. Resolve the relative path with the configured API base and change the leading HTTP scheme to WS. Use the per-surface contract for upgrade credentials, heartbeat, state, reconnect and disposal behavior.

| Surface | Upgrade path | Dispatch |
|---|---|---|
| General realtime | `/realtime` | Protocol frames, channel events, presence and seven database events. [Lifecycle and protocol](realtime.md) |
| Media room events | `/realtime` | Per-session `media.<sessionId>` subscriptions and 105 named media events. [Room events](media-events.md) |
| Media signaling | `/media/signal` | Ready, SDP, ICE, track source, disconnect and control messages. [Signaling](media-signaling.md) |
| Storage | `/realtime` | `file.uploaded` and `file.deleted` on the storage channel. [Storage subscriptions](storage.md#realtime-file-events) |

Notification event definitions, triggers, and push device registration use REST. See [notification events](../inventories/notification-events.json). The [combined socket inventory](../inventories/websocket-events.json) retains separate protocol, media, storage and notification boundary records.

Reconnecting a transport and restoring the application's subscription state are distinct. Consult the appropriate guide before relying on replay. Register stream listeners at the right lifecycle point and cancel each subscription that the application owns.
