# realtime API index

[All package-root APIs](../index.md). Select the declaration file containing the symbol.

- [broadcast](broadcast.md) — `BroadcastModule`
- [channels](channels.md) — `ChannelsModule`, `createDatabaseChannels`, `DatabaseChannelHandle`, `DatabaseChannels`
- [client](client.md) — `RealtimeRestClient`
- [connection](connection.md) — `RealtimeConnection`
- [errors](errors.md) — `ConnectionError`, `mapRealtimeErrorFrame`, `mapRealtimeRestError`, `ProtocolError`, `RealtimeError`, `SubscriptionError`, `TimeoutError`, `withRealtimeRestErrors`
- [events](events.md) — `REALTIME_EVENTS`, `RealtimeEventEmitter`, `RealtimeEventName`
- [heartbeat](heartbeat.md) — `HeartbeatManager`
- [interfaces](interfaces.md) — `IBroadcastModule`, `IChannelsModule`, `IPresenceModule`, `IRealtimeConnection`, `IRealtimeEventEmitter`, `IRealtimeRestClient`, `PresenceEntry`, `RealtimeEventHandler`
- [messages](messages.md) — `generateRequestId`, `MessageCorrelator`, `RAW_FRAME_EVENT`
- [presence](presence.md) — `PresenceModule`
- [protocol](protocol.md) — `ConnectedFrame`, `CorrelatedFrame`, `decodeMessage`, `encodeMessage`, `ErrorFrame`, `EventFrame`, `InboundMessage`, `OutboundMessage`, `PingMessage`, `PongFrame`, `PresenceFrame`, `PresenceMessage`, `PresenceSetFrame`, `PublishedFrame`, `PublishMessage`, `SubscribedFrame`, `SubscribeMessage`, `UnsubscribedFrame`, `UnsubscribeMessage`
- [realtime](realtime.md) — `RealtimeModule`
- [reconnect](reconnect.md) — `ReconnectManager`, `ReconnectPolicy`
- [subscriptions](subscriptions.md) — `SubscriptionRegistry`
- [types](types.md) — `DatabaseCollectionEventPayload`, `DatabaseEventName`, `DatabaseEventPayload`, `inferChannelType`, `PresenceStatus`, `RealtimeCatalogueEvent`, `RealtimeChannelType`, `RealtimeClientInfo`, `RealtimeConnectionState`, `RealtimePresence`, `RealtimePresenceListResult`, `RealtimePublishRequest`, `RealtimePublishResult`, `RealtimeSettings`
- [websocket](websocket.md) — `createWebSocket`, `WEBSOCKET_READY_STATE`, `WebSocketLike`
