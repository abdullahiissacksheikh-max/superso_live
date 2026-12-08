# Raw WebRTC signaling

`MediaSignalingConnection` owns a socket and broadcast streams. The Flutter app supplies its own WebRTC plugin, capture and peer resources. Use the SDK's `media.publishers.connection` and `media.subscribers.connection` or construct `MediaSignalingConnection(media.client, tokens: media.tokens)`. The two role-specific `join` helpers call `connect` with the matching `SignalingRole.publisher` or `SignalingRole.subscriber` and return the same connection. `media.websocket` is a separate, role-selectable connection. Set listeners before opening so you cannot miss the first ready or offer. Awaiting `connect` means the WebSocket is ready to send. Wait for `onReady` before configuring ICE or starting the publisher offer.

`connect(String sessionId, SignalingRole role, {String? participantToken, String? breakoutRoomId, String? displayName, String? platform, String? sdkVersion, String? appVersion, String? networkType})` returns `Future<void>`. The URL is `client.resolveUrl('/media/signal')` converted from HTTP(S) to WS(S), with required `session_id` and `role`, plus nonempty `api_key`, `token`, `participant_token`, `breakout_room_id`, `display_name`, `platform`, `sdk_version`, `app_version`, and `network_type`. The project key and access token are read on every open. The participant proof comes from the explicit parameter or `media.tokens.forSession`, then updates when a ready frame supplies one. When both end-user and participant tokens are missing, `onAuthMissing` emits and the socket still tries to connect. For a breakout participant pass the join response's breakout room ID on the initial open.

## Frame contract

| Direction | Type | Shape and use |
|---|---|---|
| Client | `offer`, `answer` | `{type, sdp: String}`. Send via `sendOffer(sdp)` or `sendAnswer(sdp)` |
| Client | `ice_candidate` | `{type, candidate: {candidate: String, sdpMid?: String, sdpMLineIndex?: int}}` via `sendIceCandidate(IceCandidatePayload)` |
| Client | `track_info` | `{type, track_id: String, source: "camera" or "microphone" or "screen"}` via `sendTrackInfo(trackId, MediaTrackSource)` |
| Client | `ping` | `{type: "ping"}` automatically every 15 seconds |
| Server | `ready` | Optional `role`, `session_id`, `participant_id`, `participant_token`, `breakout_room_id`, `ice_servers`, `media_constraints`. Token and ID update the local connection/store when available. Absent ICE servers decode to an empty list |
| Server | `offer`, `answer` | Use top-level nonempty `sdp`, then `data.sdp`, then the empty string |
| Server | `ice_candidate` | Decode top-level `candidate` object or `data` object, in that order. Candidate has `candidate`, optional `sdpMid`, optional numeric `sdpMLineIndex` |
| Server | `disconnect` | `{type, code?, reason?}`. Missing code becomes an empty string. `MEDIA_SESSION_ENDED` also emits the full frame on `onSessionEnded` |
| Server | `error` | `{type, code?, error?}`. Defaults to `SIGNALING_ERROR` and a generic message |
| Server | `pong` | Heartbeat acknowledgment consumed internally |

Incoming text frames are decoded by `RealtimeSocket`, then recognized by `type`. Unknown string frame types have no signaling dispatch. Sends require a connected socket and otherwise throw `SupersoError` with `SOCKET_NOT_CONNECTED`. `IceServerConfig` exposes URLs, optional username and optional credential. `MediaConstraints` has nullable video/audio bitrate, resolution and FPS, booleans for noise suppression and echo cancellation, and a raw map. Apply them as capture/encoding hints. The bundled contract specifies one encoding layer and no simulcast.

1. Publisher. Configure a peer with ICE servers on ready. Add local camera, microphone and screen tracks on the same publisher. Call `sendTrackInfo` before the offer that adds each track. Set the local offer, send its SDP and apply `onAnswer` as the remote description.
2. Subscriber. Apply the server's `onOffer` to the remote description, then create/set/send an answer. Use `parseRemoteStreamId` to map received stream IDs to a lowercased participant UUID and `RemoteStreamKind.main` or `screen`. An unrecognized ID returns null. The screen suffix is `mediaScreenStreamSuffix` (`-screen`).
3. Both roles. Send local candidates and hold remote candidates until your peer has a remote description. Reapply or rebuild peer state when a reconnect delivers ready. Use only one active signaling connection per participant per role. A replacement can supersede the previous connection.

## Public streams and reconnect

`onReady` emits `MediaSignalingReady`. `onOffer` and `onAnswer` emit `SessionDescriptionPayload`. `onIceCandidate` emits `IceCandidatePayload`. `onDisconnect` emits `MediaSignalingDisconnect`, `onSessionEnded` the raw nullable map, `onError` a `MediaSignalingError`, and `onAuthMissing` a void event. `connectionState` emits `RealtimeConnectionState` with disconnected, connecting, connected, reconnecting, and closed. These streams do not replay. Socket-level errors are logged by the shared transport, while signaling server error frames appear on `onError`. Inspect `state`, `isConnected`, `participantToken`, `breakoutRoomId`, `lastDisconnect` and `info()` for snapshots.

The signaling reconnect logic is separate from the room socket's. It runs after an already connected socket drops. The initial connection failure rejects the caller. A reconnect starts with the latest known participant token and resets attempt count on ready. Default backoff is 100 ms, 2× growth, capped at 30 s, and up to ten attempts. `ReconnectPolicy` can tune ordinary retries on standalone connections. The immediate breakout branch bypasses ordinary policy checks.

- `MEDIA_KICKED`, `MEDIA_BANNED`, `MEDIA_SESSION_ENDED`, `MEDIA_LEFT`, and `MEDIA_SUPERSEDED` stop retries.
- `MEDIA_PUBLISH_REVOKED` stops publisher retries while allowing subscriber retry.
- `MEDIA_BREAKOUT_MOVED` with a nonempty frame reason retries immediately in that room. Without the room ID it backs off on the current route. `MEDIA_BREAKOUT_CLOSED` retries immediately in the main room.
- `MEDIA_CONNECTION_TIMEOUT`, an unknown code or an uncoded drop uses ordinary backoff.

The policy reads the last parsed `disconnect` frame. The implementation does not use WebSocket close reason as a fallback when that frame is absent. Explicit `disconnect()` stops retries and leaves streams usable for a later connect. `dispose()` permanently closes streams. `restartIce()` opens a fresh socket on the same route or rejects if connect has never been called. Your app still owns the ICE-restart offer or peer reconstruction.

Evidence: `lib/src/media/media_signaling.dart:36–157,235–429,486–911`, `media_module.dart:1699–1784`, `media_types.dart:249–265,1110–1186`, `lib/src/realtime/realtime_socket.dart:200–244,291–394`. See the [machine-readable inventory](../inventories/media-contracts.json) and [Dart signaling workflow](../examples/lib/media.dart).
