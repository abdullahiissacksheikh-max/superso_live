# WebSocket contracts

The SDK has separate socket lifecycles. Configure a WHATWG-compatible global WebSocket and clean up each transport you open. URL construction uses the configured base path and changes its leading HTTP scheme to WS.

| Transport | Relative upgrade | What it dispatches | Where to look |
|---|---|---|---|
| General realtime | `/realtime` | Named connection/protocol events, filtered database payloads, arbitrary broadcast names within the `event` frame | [Guide](realtime.md), [machine catalog](../inventories/realtime-events.json) |
| Media room events | `/realtime` | Subscriptions to `media.<sessionId>`, typed payload names and raw frames | [Media event catalog](media-events.md), [machine catalog](../inventories/media-events.json) |
| Media signaling | `/media/signal` | Socket lifecycle, SDP, ICE, ready, reconnect and disconnect state | [Signaling](media-signaling.md), [machine catalog](../inventories/media-events.json) |
| Storage events | `/realtime` | `file.uploaded` and `file.deleted` | [Storage guide](storage.md), [machine catalog](../inventories/storage-events.json) |

The general realtime `on("event", handler)` callback receives the protocol event envelope; the application's message name is a separate field. Some names in constants are not emitted as named listeners. Media signaling events are distinct from media room events even when they concern the same participant. Notification event definitions use REST; see [notifications](notifications.md).

The inventories distinguish callbacks, filtered payloads, frame types, acknowledgment-only messages, and internal hooks. They preserve SDK-visible payload types and implementation evidence. [Combined machine index](../inventories/websocket-events.json).
