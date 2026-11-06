# Superso Media Engine — Current State

**Canonical location:** `src/media/MEDIA_ENGINE_CURRENT_STATE.md` (this file). `docs/MEDIA_ENGINE_CURRENT_STATE.md` is a pointer to it, and `docs/MEDIA_ENGINE_CURRENT_STATE.pdf` is rendered from it.

Authoritative description of the Media Engine as implemented. Every statement below is backed by source or by a test that was executed (see §35). Contract details live in `docs/internal/MEDIA_CANONICAL_CONTRACT.md`; the per-endpoint reference is `docs/media.md`; machine-checked matrices are `docs/internal/media-api-matrix.md` and `docs/internal/media-event-matrix.md`; the feature/status table is `docs/MEDIA_FEATURE_MATRIX.md`.

Versions in source: `supersosdk` 0.5.0, `superso_flutter_sdk` 0.5.0 — **not published**; consumers of the registries still get 0.4.0 until the owner publishes. Backend module: `backend/internal/modules/media`.

## 1. Architecture

Clean-architecture module: `model` → `repository` (PostgreSQL) → `service` (domain rules, events, audit) → `api` (Fiber handlers, middleware, signaling WebSocket) with an `engine` package (Pion WebRTC SFU) beneath the service layer. One `register()` in `api/routes.go` mounts the same handlers on two routers: **Admin** (`/api/v1/projects/:projectId/media/...`, dashboard JWT + project ownership) and **SDK** (`/v1/media/...`, API key + optional end-user Bearer). 216 routes total (106 SDK + 110 Admin), enforced byte-for-byte by `TestRouteInventory` against `docs/internal/media-routes.txt`.

## 2. Components

`api` (handlers, `middleware.go`, `signaling.go`, SSE `stream.go`), `service` (`sessions`, `participants`, `permissions`, `moderation`, `rooms` [breakout, waiting room, speaker queue], `voice`, `settings`, `policy`, `identity`, `audit`, `events`, `sfu_hooks`, `token`), `repository` (`store.go` with `Tx`, `sessions`, `participants`, `collaboration`, `observability`), `engine` (`sfu.go`, `room.go`, `signaling.go`, `keyframe.go`), `errors`, `dto`, `model`, `migrations` (media_001…media_014).

## 3. Domain boundaries

A `live_sessions` row is the Room/Live Session (one occurrence); `voice_room=true` selects the voice-room profile of the same entity; the SFU `Room` (keyed by session id plus optional breakout id) is the media execution layer. Behaviour differences (conference, webinar, classroom-style, voice room) are configuration (`session_mode`, `room_type`, permissions, limits), not separate implementations.

## 4. Auth integration

Media never owns identity. SDK routes use the platform API-key middleware (`extauth`) and an optional end-user JWT verified with the Auth module's `JWTService` (project-scoped key). Admin routes use the dashboard JWT plus `projects.FindByID(projectId, adminId)`. Participant proofs (`X-Media-Participant-Token`, HMAC-signed, 24 h) bind a person to one participant of one session. No second auth system exists.

## 5. Database integration

PostgreSQL through `internal/database`; migrations embedded per module and tracked in `schema_migrations`. 58 migrations across the platform apply on a fresh database (executed in this release). Media tables: `media_settings`, `live_sessions`, `live_participants`, `live_tracks`, `live_session_events`, `live_logs`, `live_usage`, `permission_requests`, `permission_audit_log`, `breakout_rooms`, `breakout_room_participants`, `waiting_room_queue`, `attendance_records`, `speaker_queue_entries`. Admission serialises per session with `LockSession`; every child-resource lookup takes `session_id` as a required SQL parameter.

## 6. Realtime integration

Media does not run a second realtime engine. `service.emit` publishes through the platform Realtime hub on channel `media.<sessionId>` (project-scoped; the realtime engine refuses client-side publish/subscribe to `media.*` channels — `TestMediaChannelsAreServerOnly`) and mirrors to the dashboard SSE feed. The WebSocket at `GET /v1/media/signal` is WebRTC signalling only.

## 7. WebRTC/SFU flow

Client opens `/v1/media/signal?session_id&role=publisher|subscriber&participant_token|Bearer&api_key[&breakout_room_id]` → `PrepareConnection` (identity, admission state, breakout routing, seat/publisher reservation) → upgrade → `ConnectionOpened` → server sends `ready` (ICE servers, ids, `media_constraints`). Publishers send `offer` and `track_info {track_id, source}`; the SFU answers, receives RTP in `OnTrack`, and forwards to every other participant's subscriber connection, renegotiating with server `offer`s. Publisher re-offers are answered with RFC 3264-compatible directions (`engine/sdpdir.go`): after a client stops a track with `removeTrack` (screen-share stop), its m-line is `recvonly` and the SFU answers `inactive`. Pion v3 would answer `recvonly`, which current browsers and flutter_webrtc reject ("Incompatible send direction"). Policy (audio/camera/screen) is enforced on the RTP path per packet from server state. RTCP PLI/FIR are relayed to the publisher; NACK/TWCC negotiated; speaking detected from the RFC 6464 audio-level extension.

**Identity travels with the media.** Each forwarded track's MediaStream id (SDP msid) is the publisher's participant id (`<participant_id>`, screen share `<participant_id>-screen`); SDKs expose `parseRemoteStreamId`.

**One connection per participant per role per room.** A newer connection replaces an older one; the older receives `disconnect MEDIA_SUPERSEDED` (terminal) and its tracks are detached. Consequences for applications: publish camera, microphone and screen share on the same publisher PeerConnection; a second tab or device of the same user takes over that user's media; send `track_info` before the offer that adds a track (the forwarded stream id is fixed when the SFU receives it). A late "track ended" from a superseded connection never switches off a media flag that a live track of the newer connection still backs.

## 8. Room lifecycle

Created (`scheduled`) → `live` (start; owner or privileged participant only) → `ended` (host, sweeper, or admin) / `cancelled` (deleted before start) → `archived`; purge deletes. The sweeper (`service.Sweep`) ends sessions whose host never returned (`host_leave_timeout_sec`), whose max duration elapsed, or whose `expires_at` passed; deadlines are persisted so a restarted instance reconciles (`Reconcile`).

## 9. Session lifecycle

See §8. Counters (`peak_participants`, `peak_publishers`, `total_participants`, `duration_sec`) are maintained on connect/leave. Terminal sessions refuse joins (`MEDIA_SESSION_ENDED`).

## 10. Participant lifecycle

`Join` is the only place a participant row is created: it finds the existing row by participant token or by `(session_id, user_id)` — so a returning user is the **same** participant (no duplicate), with `reconnect_count` incremented and attendance `rejoined`. Statuses: `ready/waiting → joined → left`, plus terminal `kicked`/`banned`. A dropped connection stays `joined` for `LeaveGrace` (10 s; 60 s for breakout moves) before the leave is recorded. Display name/username/avatar/email are resolved from Auth on every response and event (`service/identity.go`, `enrichOne`/`enrichMany`); guests persist their own name. A failed identity lookup is logged at WARN with project/session/participant/user ids.

## 11. Publisher lifecycle

A publisher connection is created per `role=publisher` signalling socket; `is_publisher` is set on connect and cleared when the last publisher connection of the participant closes. Capacity (`max_publishers`) is reserved under `connMu`. A publisher without `MayPublish` is refused (`MEDIA_PUBLISH_NOT_ALLOWED`).

## 12. Subscriber lifecycle

A subscriber connection receives every other participant's current tracks on join and every later track via renegotiation; tracks removed when a publisher leaves. Subscribers never receive their own tracks.

## 13. Track lifecycle

`TrackStarted` persists a `live_tracks` row (kind, source, codec, SSRC) and mirrors the source into participant flags (`microphone_enabled`, `camera_enabled`, `screen_share_active`), emitting `participant_media_state_changed` (+ `screen_share_started/stopped`). `TrackEnded` closes the row with packet/byte/keyframe statistics and clears the flag. Unlabelled video whose ids contain `screen` is a screen share; other video is camera.

## 14. Waiting room

When `waiting_room` is on, non-privileged newcomers get a `waiting_room_queue` entry and status `waiting`; signalling is refused (`MEDIA_NOT_ADMITTED`) until a host admits (admit, admit-all, reject, ban). A previously admitted participant is not queued again. Events `waiting.*`.

## 15. Speaker queue

Participants join/leave the queue (`/speaker-queue`); hosts promote (next or specific), end a turn, remove, and set priority. State is persisted (`speaker_queue_entries`) and broadcast as `speaker_queue.updated`.

## 16. Moderation

`service/moderation.go`: camera/microphone/screen approve/reject/revoke, mute/unmute, force-mute/clear, hide/show video, pin/unpin (atomic — pin and unpin-others are one transaction), spotlight, stage approve/reject/invite/remove, promote/demote/assign-role, kick, ban. Destructive actions require strictly higher rank and no self-targeting (`rankGuarded`). Policy changes reach the SFU within ~250 ms.

## 17. Breakout rooms

Create/update/close/close-all/remove; move participant in; return to main. A move closes the participant's sockets with `MEDIA_BREAKOUT_MOVED` (reason = room id) and the SDK reconnects to the breakout SFU room; closing a room sends `MEDIA_BREAKOUT_CLOSED`. Media is isolated per room (tested).

## 18. Attendance

Written on real signalling connect/disconnect (`joined`, `rejoined`, `left`, `kicked`, `timeout`) with durations; `GET .../attendance` (summary) and `.../attendance/events` (rows); events `attendance.joined/left`.

## 19. Public endpoints

SDK router `/v1/media/*` (106): sessions & voice rooms (CRUD, start/end, join, participants, timeline, tracks), self-service media state and permission requests, host moderation, waiting room, breakouts, speaker queue, attendance, speakers, usage/settings/overview, telemetry, and the signalling WebSocket. Per-endpoint auth, request/response, errors, realtime effect and SDK method: `docs/media.md` and `docs/internal/media-api-matrix.md` (111 logical operations, 0 gaps).

## 20. Admin endpoints

Admin router (110): the same operations plus project-wide participant directory, publishers/subscribers/tracks views, audit (`/audit`), SSE event streams (`/events`, `/sessions/:id/events`), settings, and purge/archive. Admin requests act as the project owner (`ActorAdmin`).

## 21. Internal endpoints

None. There is no server-to-server Media API outside the two routers; SDKs never depend on admin endpoints.

## 22. Realtime events

77 events (`service.AllEvents`), single emit path, project-scoped. Catalogue, triggers, payloads, audit linkage, SDK helpers and tests: `docs/internal/media-event-matrix.md` (0 unresolved triggers, 0 events without a behavioural test).

## 23. Web SDK mapping

`supersosdk` `media.*` modules map 1:1 to the 105 REST routes (contract test asserts exactly one case per method, and route parity against the live inventory) plus `MediaConnection` for signalling (reconnect policy, participant-token store, `track_info`, `restartIce`) and `parseRemoteStreamId`. No `any`, `@ts-ignore` or empty `catch` in `src/media`. `connect()` always settles: a refused handshake rejects it even on runtimes that fire `error` without `close` (Node 22), and a refused reconnect attempt keeps backing off. Packaging: `dist/` is an ES-module build for bundlers (Vite/webpack/Next — consumption of the packed tarball verified with Vite); plain Node `require`/`import` of `dist/` is not supported (extensionless imports).

Both SDKs also ship the client-side media-state control lifecycle (`MediaStateControl`, `ScreenShareLifecycle`, `ServerConfirmation`, `SerialTask`). It holds one request in flight, applies ON only after server confirmation, reverts on failure, ignores stale reads, and keeps a host restriction separate from the user's own preference. It adds no endpoint or event.

## 24. Flutter SDK mapping

`superso_flutter_sdk` `media` mirrors the Web SDK: 105/105 REST call sites resolve to real routes (static parser); `GET /v1/media/signal` is the WebSocket handled by `MediaSignalingConnection`; `decideSignalingReconnect`, token store, event catalogue and `parseRemoteStreamId` are mirrored. Capability model is aligned with the Web SDK; neither bundles a WebRTC capture engine (the app supplies `RTCPeerConnection`). Dart: `dart analyze` 0 errors / 0 warnings, `flutter test` 195/195 on Flutter 3.38.9 / Dart 3.10.8 (see §31). A refused handshake makes `connect()` throw (`WebSocketChannel.ready` fails), so it cannot hang.

## 25. Permissions

Rank order (owner > host > co-host/teacher > moderator > participant > viewer/guest) in `service.RankOf`. Host-gated routes use `requireHost`; self routes `requireSelf`; mixed `requireSelfOrHost`. Start is limited to the session creator or a privileged participant. Frontend state never grants privileges; every check is server-side and DB-backed.

## 26. Errors

64 codes in `errors/errors.go` (`MEDIA_*`), each mapped to a client HTTP status (`TestEveryCodeHasAClientStatus`); causes are wrapped and never leaked (`TestWrapHidesCause`). Signalling failures are sent as `error {code}` frames and logged server-side. Concepts of the standard error list map to: unauthorized→`MEDIA_UNAUTHORIZED`, forbidden/permission_denied→`MEDIA_FORBIDDEN`/`MEDIA_NOT_HOST`/`MEDIA_INSUFFICIENT_RANK`, room/session_not_found→`MEDIA_SESSION_NOT_FOUND`, participant_not_found→`MEDIA_PARTICIPANT_NOT_FOUND`, invalid_state→`MEDIA_INVALID_STATE`, admission_required→`MEDIA_WAITING_ROOM_REQUIRED`/`MEDIA_NOT_ADMITTED`, session_ended→`MEDIA_SESSION_ENDED`, track_not_found→`MEDIA_NOT_FOUND`. `already_joined`/`already_publishing` are idempotent successes by design (see §27), `connection_failed`/`reconnect_required` are signalling `disconnect`/`error` codes, and `rate_limited` is not implemented (see §34).

## 27. Idempotency

Join is idempotent per user per session (same participant returned, serialised by the session row lock). Leave on an already-left participant is a no-op (`recordLeave` guards on `connection_state`). Pin is idempotent; unpin-others runs in the pin transaction. Moderation actions that do not apply to the participant's current state (for example `unmute` while force-muted, or `approve-stage` twice) are refused deterministically with `409 MEDIA_INVALID_STATE` — never a 500 and never a silent double application (`TestStageMediaStateAndForceMute`). A second publisher connection supersedes the first rather than failing.

## 28. Security

Tenant isolation at two layers (`sessionScope` loads the session within the caller's project; repositories require `session_id`), IDOR tests, key-scope tests (read/write/delete), participant-token forgery/expiry tests, kick/ban stickiness across reconnect, private-field redaction in public views, capacity enforcement under concurrency, malformed/foreign-id handling — all in `tests/security_test.go`. SFU policy is enforced at packet level, not only by signalling flags.

## 29. Observability

`log/slog` structured logs with project/session/participant ids on signalling connect/disconnect, refused signalling handshakes (`media: signaling refused`, INFO, with code and reason — browsers cannot read the upgrade response, so this is the operator's only view of why a join failed), identity-lookup failures, signalling error frames (SDP/PeerConnection failures at WARN; malformed client frames at DEBUG), sweep failures, audit-write failures. Per-action audit rows in `live_logs` (with `session_id` filter) and `permission_audit_log`; timeline in `live_session_events`; usage/analytics (`/overview`, `/usage`) from `live_usage` and session counters; per-participant telemetry (`rtt`, loss, jitter, bitrate, `connection_score` via `ComputeQuality`). There is no Prometheus endpoint (see §34).

## 30. Performance

SFU forwards RTP with no transcoding, one goroutine per forwarded track plus per-sender RTCP readers, all released on connection close. Room objects are removed when empty. Participant lists and logs are paginated (`limit`/`offset`/`total`); identity enrichment is one batched Auth query per list. Seat/publisher reservations are counted under one mutex.

## 31. Testing

Go: 49 test functions across `engine`, `errors`, `service`, `tests` (integration against real PostgreSQL, real Pion transport) and `realtime/engine`, all passing, also under `-race`. Web SDK: 137 unit/contract tests. Web SDK interop (`TestWebSDKInterop` + `supersosdk/tests/interop/webrtc-interop.cjs`): the real Web SDK with libwebrtc (`@roamhq/wrtc`, Chrome's WebRTC engine) and synthetic media against the real backend — 40 checks covering join, identity, publish/subscribe of mic/camera/screen, three mute/unmute cycles at RTP level, screen-share stop → server reconciliation → restart, `MEDIA_SUPERSEDED` with no reconnect loop, no duplicate participant, leave/rejoin identity, speaker queue, attendance, failed join, host authorization, waiting room before/after admission, kick, and session end on empty room. This is automated simulation, not physical-device testing. Flutter: 195 tests (`flutter test`, run on the owner's Mac). Admin frontend: `tsc -b` and `vite build`. Physical acceptance kit (`acceptance/media/`): one-command preflight, automated suite, service start/stop, a browser participant built on the real Web SDK (type-checked and bundled), and a Flutter macOS participant built on the real Flutter SDK + `flutter_webrtc` (analyzed, widget-tested and compiled with `flutter build macos`).

## 32. Supported capabilities

Meetings/classrooms/webinars/interviews/community and creator rooms (configuration of one entity), voice rooms with stage/audience, camera, microphone, screen share (stop/restart), force-mute and rank-guarded moderation, waiting room, speaker queue, breakout rooms, attendance, host-leave timeout and max-duration enforcement, reconnect with identity preservation, telemetry and analytics, audit, Web and Flutter SDK signalling clients.

## 33. Limitations

1. **Physical acceptance pending (owner-run).** No real camera, microphone, display capture or browser UI has been exercised yet. Real-time behaviour is verified with Pion peers (Go tests) and with libwebrtc in Node driving the real Web SDK (interop). The owner-run session (two browsers + a Flutter participant) is fully scripted in `acceptance/media/README.md` / `run_acceptance.command`, with results recorded in `acceptance/media/CHECKLIST.md`.
2. **Flutter WebRTC runtime not yet exercised against the backend.** The Flutter SDK is analysed and tested (195/195) and the Flutter acceptance participant compiles for macOS with `flutter_webrtc`, but a live Flutter↔Web session is part of the pending owner-run acceptance. The Flutter SDK owns signalling only; the app supplies the PeerConnection.
3. **Web SDK `dist/` is bundler-only.** Node `require('supersosdk')` and Node-native ESM import fail (`ERR_UNSUPPORTED_DIR_IMPORT`); unchanged since 0.4.0.
4. **SFU state is per process.** Rooms, connection counters and policies are in memory; running several backend instances requires session-sticky routing of `/v1/media/signal` (persisted deadlines and `Reconcile` make restarts safe).
5. **No simulcast / SVC.** Single-layer forwarding.
6. **No ICE-restart on the server.** Reconnects are cold restarts of the PeerConnection.
7. **No rate limiter** (see §34).
8. **Admin settings page** sends the whole form on save rather than a diff (harmless; unchanged values are no-ops).
9. **Lint debt outside Media:** `gofmt` drift in non-Media Go modules; 81 Dart `info` lints (mostly non-Media), so `flutter analyze` with default fatal-infos exits 1.

## 34. Future extension points

Rate limiting / abuse throttling (needs a platform-level limiter first; Media should reuse it rather than add a second system); Prometheus metrics endpoint; horizontal SFU scaling (room-to-node routing); several concurrent publisher connections per participant (e.g. a separate screen-share connection from a mobile broadcast extension) — today a new connection supersedes the old one; simulcast/SVC; server-side recording; per-connection track caps (not required by the contract today — session/publisher limits and negotiated SDP bound tracks).

## 35. Final verification (this release)

Executed, with exact results in `docs/internal/MEDIA_ENGINE_FABLE5_FINAL_REPORT.md`: `go build ./...`, `go vet ./...`, `go test` on media/realtime against a freshly initialised PostgreSQL (58 migrations), `go test -race`, `TestRouteInventory` (216 routes), `TestWebSDKInterop` (40 checks), Web SDK `build`/`typecheck`/`test` (137/137), admin `tsc -b` and `vite build`, Flutter `dart analyze` + `flutter test` (195/195) and the Flutter participant's analyze/test/`flutter build macos` (owner's Mac, via `acceptance/media/verify_flutter.command`), `acceptance/media/run_automated.sh` end-to-end, static Flutter route parity, and regeneration of `docs/media.md` and both matrices by the official generators (0 gaps).
