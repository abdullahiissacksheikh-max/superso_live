# Media service

Historical snapshot below the integration notes describes the working tree on 2026-12-04 (base `c167bce` plus uncommitted AUTH VNEXT changes). Method: static source reading; no live verification. Owner: project owner.

## Integration notes, 17 December 2026

The combined candidate retains the in-process SFU, canonical Storage Engine and project AI Gateway. The API is the sole migration owner. Media workers must start against a compatible catalog. Keep project credentials in the canonical services. For service recovery, allow the API to recover recordings and renew active placements before enabling new ingress. Inspect pending and failed worker events before resuming delivery.

### Same-host owner routing

With no node ID, use the existing embedded profile. For a privately isolated same-host cluster, set a unique `MEDIA_NODE_ID`, `MEDIA_NODE_REGION` and positive `MEDIA_NODE_CAPACITY` on each API. Assign each process a dedicated loopback HTTP listener. Set the identical `MEDIA_NODE_ROUTES` table on every participant, for example `primary=127.0.0.1:8101,other=127.0.0.1:8102`. Use the same stage, project database and authenticated service configuration. Reserve every listed listener exclusively for its designated API. The relay carries scoped credentials over loopback, so use only a trusted, isolated network namespace. It cannot establish peer identity on a shared machine. Do not use this profile for remote hosts.

The table rejects missing local names, duplicate names or addresses, hostnames, privileged ports, non-loopback addresses and IPv4-mapped IPv6 addresses. The database selects the current regional placement and epoch. Only operator-defined listeners receive requests. The relay performs one direct request, follows no redirect and never automatically retries a mutation. The recipient repeats authorization and checks the epoch. Unknown destinations, stale epochs or a second handoff fail closed. Refresh placement and reconcile any uncertain mutation before retrying. Without a routing table, clustered operation requires an independent affinity layer.

This path covers active and waiting session-scoped SDK and dashboard routes, WebSocket signaling, authenticated RTMP and SIP callbacks. Project-wide requests, archived resources and lease-token paths retain their own routing. Keep multi-host transport, long outage recovery, production capacity, public ingress and paid carrier acceptance as distinct qualifications.

### Private multi-host owner routing

For separate hosts, set all three file references `MEDIA_NODE_TLS_CA`, `MEDIA_NODE_TLS_CERT` and `MEDIA_NODE_TLS_KEY` on every node. Use absolute regular files, private-key mode 0600 and a dedicated stage CA. The certificate chain must be valid for server and client authentication with one exact DNS SAN named `<node-id>.media.internal`. Each node ID is a lowercase DNS label. The only permitted destinations are operator-configured private or loopback IP literals on ports 1024–65535. Do not reuse public API listeners. The local table entry selects this process's dedicated private listener, and each node requires a separate certificate and private key. Partial configurations fail closed.

TLS 1.3 validates client and server chains, checks the destination node name and restricts peer identities to the configured table. The private listener filters paths and requires a forwarding epoch. The canonical application router performs normal authentication on the receiving side. No client-specified proxy target or system proxy is consulted. Both local and multi-host operation require identity key alignment, isolated project state per stage and stable service-to-service network policy. Separate-host latency, host firewall policy, certificate rotation and physical networking still require deployment qualification. The automated two-node TLS tests use ephemeral local certificates and separate loopback ports. They include signaling, callbacks, API key checks, job transitions and actual encrypted media. No customer or platform keys are needed.

### Authenticated membership snapshots

The default profile preserves unsigned key announcements. To require authenticated key announcements, configure every API process for this stage with the same dedicated Ed25519 issuer using `MEDIA_MEMBERSHIP_SIGNER_FILE`. Supply an absolute path to a regular owner-only PKCS#8 PEM file. Keep the issuer separate from TLS and API signing keys. Distribute the raw 32-byte public key to clients through a separately trusted channel. Avoid mixed signed and unsigned writers. Pin the new issuer on clients before switching the stage as a unit.

In signed mode only active, user-linked participants may announce canonical base64url SPKI P-256 or X25519 public keys. The latest key may be repeated. A change requires a strictly greater epoch within the nonnegative PostgreSQL integer range. Listing keys may include a `membership` proof for each participant's latest active announcement. Historical rows, departed members and unsigned profiles have no proof. The signature binds the project, session, participant, key ID, epoch, algorithm, public key, issue time and expiry. A proof lasts 30 seconds. Departure stops renewal but cannot retract a proof already issued.

Use the SDK `verifyMediaMembership` helper with the independent issuer pin and expected project, session, participant and epoch. Refresh by listing before expiration and on membership changes. Refuse absent, invalid, expired or mismatched proofs before distributing keys. Maintain synchronized clocks and rotate media keys on membership changes. Applications remain responsible for device authentication, proof of key possession and confidential key distribution. A membership proof grants no API access.

### Ownership recovery and local connectors

Clustered admission binds each signaling connection and RTP publisher to the current placement epoch. If the same process receives a successor lease after an outage, the prior generation must drain at heartbeat before retry. A delayed disconnect cannot close the new seat. Deferred recorder finalization compares the captured recorder instance under the recording lock. Reconnect with fresh room state after placement changes. This is recovery evidence for a forced lease loss, not a prolonged host outage drill.

The local MediaMTX bridge terminates a stalled FFmpeg relay after ten seconds without successful RTP writes and reaps it before retry. The local SIP profile acknowledges a repeated successful INVITE answer on the same dialog without changing its media target. Contradictory directions or non-loopback addressing fail closed. Validate real provider timing, metering and carrier behavior separately.

### Local acceptance and encryption boundary

Set `MEDIA_BROWSER_INTEROP=1` with Chrome, Node, frontend dependencies, current SDK sources and a fresh disposable `MEDIA_TEST_DATABASE_URL`. Run the Media integration tests with race detection. `TestRegionalCommandAffinity`, `TestRegionalCallbackAffinity`, `TestRegionalOwnerAdmissionAndFailover` and `TestBrowserSDKInterop` exercise two local listeners, project isolation, stale handoff refusal, callback state transitions and ownership change. The browser uses actual SDK joins and WebSocket negotiation through the non-owner. Loopback-only test peers omit external ICE servers.

The browser fixture verifies both public-key announcements through the API and pins each participant's expected public key locally. It verifies the signed membership with the JavaScript SDK and rejects incorrect project and epoch inputs. The two SDK clients derive matching P-256 ECDH keys and wrap separate ephemeral audio and video keys inside the fixture. Native Chrome sender and receiver encoded transforms must authenticate more than five frames per kind and the receiver must decode multiple video frames. Synthetic oscillator and canvas sources avoid device access. This proves a two-party browser flow. Physical Flutter clients require separate native qualification. The historical Node wrtc harness retains its own provenance and acceptance requirements.

### Mixed browser and native Dart qualification

For a three-peer run of `TestBrowserSDKInterop`, also set `MEDIA_NATIVE_INTEROP=1`, ensure the Dart VM is on PATH and resolve the candidate Flutter SDK dependencies locally. The native peer uses the Flutter SDK from this tree to join, verify signed membership, announce an X25519 key, signal through the two-node route and authenticate at least 80 Opus and 80 VP8 frames. It re-encrypts each received sample with distinct outbound keys. The browser verifies the signed native announcement and authenticates at least eight returned frames of each kind. An embedded Pion WebRTC endpoint handles loopback ICE, DTLS, SRTP and RTP sample assembly. It assembles contiguous VP8 packets through the final marker before passing encoded samples over a private pipe. The Chrome subscriber must independently decrypt both tracks and decode video. The test creates fresh per-track keys for each run. This isolated fixture pre-provisions the third peer, while the browser pair exercises ECDH wrapping.

From the integration root, with the prerequisites above and a dedicated disposable test database configured, run the focused test as follows.

```sh
(cd superso_flutter_sdk && flutter pub get --offline)
(cd backend && MEDIA_BROWSER_INTEROP=1 MEDIA_NATIVE_INTEROP=1 ../local/go.sh test -count=1 -race -v ./internal/modules/media/tests -run '^TestBrowserSDKInterop$')
```

For the full regression on a prepared integration worktree with a fresh `.run/p10` slot, set both flags on `bash local/engineering-tools/core-regression.sh` alongside the other qualification flags. Native mode defaults to disabled. Requesting it without browser mode or resolved dependencies fails the run.

### Mobile encoded-frame binding

The [native example](../../acceptance/media/native_peer/lib/native_tracks.dart) uses the candidate SDK and an independently authenticated peer. In `acceptance/media/native_peer`, run `flutter pub get --offline`, `dart analyze` and `flutter test --no-pub`. The example is private and outside both published SDKs.

1. Require device authentication and a current signed peer announcement. Call `NativeTracks.bind` with the trusted issuer, pinned peer key, project, session, participant, epoch and four independent random 32-byte keys for transmit and receive audio and video. Establish the keys over authenticated application channels. Never pass clear keys to a routing service.
2. After Flutter initializes, call `FlutterEncodedTracks.attach(tracks)`. Give the resulting fresh `instance` only to the corresponding native host on the same Flutter engine. Instantiate [Android EncryptedTracks](../../acceptance/media/native_peer/android/EncryptedTracks.java) or [iOS EncryptedTracks](../../acceptance/media/native_peer/ios/EncryptedTracks.swift) with its binary messenger and that instance. Install both hooks before negotiation. A compatible encoded-frame source and sink are required. The stock flutter_webrtc frame cryptor has a different wire format.
3. On the main thread call `transform` with outbound true between encode and packetization, or false after complete depacketization and before decode. Use audio or video as the kind. Preserve timestamps and track identity separately. Serialize calls per track for ordered delivery. Only submit returned bytes to the next stage. Never forward the original input on error. The envelope adds 32 bytes. Both input and output are limited to 4 MiB. Each instance allows eight outstanding operations with a two-second native timeout.
4. On cancellation, null output, timeout, membership change or transport loss, stop both pipelines and call `close()` on the native host and Dart binding. A binding expires with its membership proof and rejects duplicate nonces. Refresh the proof before expiry and obtain a fresh epoch, directional keys and instance when rebinding. A channel ID identifies the local callback, never an authenticated device.

The messenger tests cover encryption, authentication, replay refusal, fresh channel IDs and cancellation. The Android and iOS clients compile against Flutter platform libraries. Camera capture, native codec callbacks, physical playback and background transitions remain device qualifications.

## Overview
Video, audio, voice rooms, screen share, moderation, breakout and waiting rooms, whiteboard and related session features.

## Architecture
Pion SFU in process (`engine/`), WebSocket signaling, 30s lifecycle sweeper, sessions ended on shutdown. `MEDIA_PUBLIC_IPS`, `MEDIA_UDP_PORT_MIN/MAX` configure ICE.
Source: [backend/internal/modules/media](../../backend/internal/modules/media).

## API contract
Admin `/api/v1/projects/:projectId/media/*`; SDK `/v1/media/*`, signaling `/v1/media/signal`. References: [docs/media.md](../media.md), [canonical contract](../internal/MEDIA_CANONICAL_CONTRACT.md), [current state](../../src/media/MEDIA_ENGINE_CURRENT_STATE.md), [feature matrix](../../src/media/MEDIA_FEATURE_MATRIX.md).
Route table extracted statically from registrations (authorization middleware is defined in the linked source, not in this table; unusual registration forms may be missed).

<details><summary>61 registrations in <code>backend/internal/modules/media/api/routes.go</code></summary>

| Method | Path | Line |
|---|---|---|
| GET | `/v1/media/signal` | 27 |
| GET | `/v1/media/overview` | 71 |
| GET | `/v1/media/usage` | 72 |
| GET | `/v1/media/settings` | 73 |
| PUT | `/v1/media/settings` | 74 |
| GET | `/v1/media/audit` | 76 |
| GET | `/v1/media/events` | 77 |
| GET | `/v1/media/sessions/:sessionId/events` | 78 |
| GET | `/v1/media/participants` | 80 |
| GET | `/v1/media/participants/:participantId` | 81 |
| PATCH | `/v1/media/participants/:participantId/telemetry` | 82 |
| GET | `/v1/media/sessions` | 85 |
| POST | `/v1/media/sessions` | 86 |
| GET | `/v1/media/sessions/by-join-token` | 87 |
| GET | `/v1/media/sessions/:sessionId` | 88 |
| PATCH | `/v1/media/sessions/:sessionId` | 89 |
| POST | `/v1/media/sessions/:sessionId/start` | 90 |
| POST | `/v1/media/sessions/:sessionId/end` | 91 |
| DELETE | `/v1/media/sessions/:sessionId` | 92 |
| POST | `/v1/media/sessions/:sessionId/archive` | 94 |
| DELETE | `/v1/media/sessions/:sessionId/purge` | 95 |
| POST | `/v1/media/sessions/:sessionId/join` | 97 |
| GET | `/v1/media/sessions/:sessionId/participants` | 98 |
| GET | `/v1/media/sessions/:sessionId/speakers` | 99 |
| GET | `/v1/media/sessions/:sessionId/timeline` | 100 |
| GET | `/v1/media/sessions/:sessionId/tracks` | 101 |
| GET | `/v1/media/sessions/:sessionId/permission-requests` | 102 |
| GET | `/v1/media/sessions/:sessionId/permission-audit` | 103 |
| GET | `/v1/media/sessions/:sessionId/waiting-room/queue` | 106 |
| POST | `/v1/media/sessions/:sessionId/waiting-room/admit-all` | 107 |
| GET | `/v1/media/sessions/:sessionId/waiting-room/:entryId` | 108 |
| POST | `/v1/media/sessions/:sessionId/waiting-room/:entryId/admit` | 109 |
| POST | `/v1/media/sessions/:sessionId/waiting-room/:entryId/reject` | 110 |
| POST | `/v1/media/sessions/:sessionId/waiting-room/:entryId/ban` | 111 |
| GET | `/v1/media/sessions/:sessionId/breakout-rooms` | 114 |
| POST | `/v1/media/sessions/:sessionId/breakout-rooms` | 115 |
| POST | `/v1/media/sessions/:sessionId/breakout-rooms/close-all` | 116 |
| POST | `/v1/media/sessions/:sessionId/breakout-rooms/participants/:participantId/return` | 117 |
| GET | `/v1/media/sessions/:sessionId/breakout-rooms/:roomId` | 118 |
| PATCH | `/v1/media/sessions/:sessionId/breakout-rooms/:roomId` | 119 |
| POST | `/v1/media/sessions/:sessionId/breakout-rooms/:roomId/close` | 120 |
| DELETE | `/v1/media/sessions/:sessionId/breakout-rooms/:roomId` | 121 |
| POST | `/v1/media/sessions/:sessionId/breakout-rooms/:roomId/participants/:participantId/move` | 122 |
| GET | `/v1/media/sessions/:sessionId/attendance` | 125 |
| GET | `/v1/media/sessions/:sessionId/attendance/events` | 126 |
| GET | `/v1/media/sessions/:sessionId/speaker-queue` | 127 |
| POST | `/v1/media/sessions/:sessionId/speaker-queue` | 128 |
| POST | `/v1/media/sessions/:sessionId/speaker-queue/promote` | 129 |
| POST | `/v1/media/sessions/:sessionId/speaker-queue/entries/:entryId/end` | 130 |
| DELETE | `/v1/media/sessions/:sessionId/speaker-queue/entries/:entryId` | 131 |
| PATCH | `/v1/media/sessions/:sessionId/speaker-queue/entries/:entryId/priority` | 132 |
| DELETE | `/v1/media/sessions/:sessionId/speaker-queue/:participantId` | 133 |
| GET | `/v1/media/voice-rooms` | 148 |
| POST | `/v1/media/voice-rooms` | 149 |
| GET | `/v1/media/voice-rooms/:roomId` | 150 |
| PATCH | `/v1/media/voice-rooms/:roomId` | 151 |
| POST | `/v1/media/voice-rooms/:roomId/start` | 152 |
| POST | `/v1/media/voice-rooms/:roomId/end` | 153 |
| POST | `/v1/media/voice-rooms/:roomId/transfer-host` | 154 |
| POST | `/v1/media/voice-rooms/:roomId/join` | 155 |
| GET | `/v1/media/voice-rooms/:roomId/participants` | 156 |

</details>

Source: [backend/internal/modules/media/api/routes.go](../../backend/internal/modules/media/api/routes.go)

The tables above omit the routes below. Routes inside the shared `register` function exist on both routers, although the table lists each once under a single prefix.

### Participant routes built from variables and loops
Registered on both `/v1/media` and `/api/v1/projects/:projectId/media` (on the admin router, key and participant checks collapse to project owner). Action lists come from `media/service` variables.

| Method | Path suffix | Actor |
|---|---|---|
| GET | `/sessions/:sessionId/participants/:participantId` | participant |
| POST | `/sessions/:sessionId/participants/:participantId/leave` | self |
| PATCH | `/sessions/:sessionId/participants/:participantId/media-state` | self |
| POST | `/sessions/:sessionId/participants/:participantId/request-stage` | self |
| POST | `/sessions/:sessionId/participants/:participantId/cancel-stage-request` | self |
| POST | `/sessions/:sessionId/participants/:participantId/accept-stage-invite` | self |
| POST | `/sessions/:sessionId/participants/:participantId/decline-stage-invite` | self |
| POST | `/sessions/:sessionId/participants/:participantId/request-camera` | self |
| POST | `/sessions/:sessionId/participants/:participantId/request-microphone` | self |
| POST | `/sessions/:sessionId/participants/:participantId/request-screen` | self |
| POST | `/sessions/:sessionId/participants/:participantId/cancel-request` | self |
| POST | `/sessions/:sessionId/participants/:participantId/stop-screen-share` | self |
| POST | `/sessions/:sessionId/participants/:participantId/approve-camera` | host |
| POST | `/sessions/:sessionId/participants/:participantId/reject-camera` | host |
| POST | `/sessions/:sessionId/participants/:participantId/revoke-camera` | host |
| POST | `/sessions/:sessionId/participants/:participantId/approve-microphone` | host |
| POST | `/sessions/:sessionId/participants/:participantId/reject-microphone` | host |
| POST | `/sessions/:sessionId/participants/:participantId/revoke-microphone` | host |
| POST | `/sessions/:sessionId/participants/:participantId/approve-screen` | host |
| POST | `/sessions/:sessionId/participants/:participantId/reject-screen` | host |
| POST | `/sessions/:sessionId/participants/:participantId/revoke-screen` | host |
| POST | `/sessions/:sessionId/participants/:participantId/mute` | host |
| POST | `/sessions/:sessionId/participants/:participantId/unmute` | host |
| POST | `/sessions/:sessionId/participants/:participantId/force-mute` | host |
| POST | `/sessions/:sessionId/participants/:participantId/clear-force-mute` | host |
| POST | `/sessions/:sessionId/participants/:participantId/hide-video` | host |
| POST | `/sessions/:sessionId/participants/:participantId/show-video` | host |
| POST | `/sessions/:sessionId/participants/:participantId/pin` | host |
| POST | `/sessions/:sessionId/participants/:participantId/unpin` | host |
| POST | `/sessions/:sessionId/participants/:participantId/spotlight` | host |
| POST | `/sessions/:sessionId/participants/:participantId/unspotlight` | host |
| POST | `/sessions/:sessionId/participants/:participantId/approve-stage` | host |
| POST | `/sessions/:sessionId/participants/:participantId/reject-stage` | host |
| POST | `/sessions/:sessionId/participants/:participantId/invite-to-stage` | host |
| POST | `/sessions/:sessionId/participants/:participantId/remove-from-stage` | host |
| POST | `/sessions/:sessionId/participants/:participantId/promote` | host |
| POST | `/sessions/:sessionId/participants/:participantId/demote` | host |
| POST | `/sessions/:sessionId/participants/:participantId/assign-role` | host |
| POST | `/sessions/:sessionId/participants/:participantId/kick` | host |
| POST | `/sessions/:sessionId/participants/:participantId/ban` | host |
| POST | `/voice-rooms/:roomId/participants/:participantId/raise-hand` | self |
| POST | `/voice-rooms/:roomId/participants/:participantId/lower-hand` | self |
| POST | `/voice-rooms/:roomId/participants/:participantId/promote` | host |
| POST | `/voice-rooms/:roomId/participants/:participantId/demote` | host |
| POST | `/voice-rooms/:roomId/participants/:participantId/mute` | host |
| POST | `/voice-rooms/:roomId/participants/:participantId/unmute` | host |
| POST | `/voice-rooms/:roomId/participants/:participantId/accept-hand` | host |
| POST | `/voice-rooms/:roomId/participants/:participantId/reject-hand` | host |
| POST | `/voice-rooms/:roomId/participants/:participantId/add-moderator` | host |
| POST | `/voice-rooms/:roomId/participants/:participantId/remove-moderator` | host |

## Data model
`media_settings`, `live_*`, `session_*` and related tables; 14 migrations.

### Tables
Extracted from `CREATE TABLE` statements; later `ALTER TABLE` changes are not reflected, so "no" can mean the tenant key is indirect or added later. Migrations are authoritative.

| Table | `project_id` at creation | References |
|---|---|---|
| `attendance_records` | yes | live_participants, live_sessions |
| `breakout_room_participants` | yes | breakout_rooms, live_participants, live_sessions |
| `breakout_rooms` | yes | live_sessions |
| `classroom_reactions` | yes | live_participants, live_sessions |
| `live_logs` | yes | live_participants, live_sessions, projects |
| `live_participants` | yes | live_sessions |
| `live_recordings` | yes | live_sessions |
| `live_session_events` | yes | live_participants, live_sessions |
| `live_sessions` | yes | projects |
| `live_stream_keys` | yes | projects |
| `live_tracks` | yes | live_participants, live_sessions |
| `live_usage` | yes | projects |
| `lobby_chat_messages` | yes | live_participants, live_sessions |
| `media_settings` | yes | projects |
| `permission_audit_log` | yes | — |
| `permission_requests` | yes | live_participants, live_sessions |
| `session_chat_messages` | yes | live_participants, live_sessions, session_chat_messages |
| `session_invitations` | yes | live_sessions |
| `session_links` | yes | live_sessions |
| `session_poll_responses` | yes | live_participants, session_polls |
| `session_polls` | yes | live_participants, live_sessions |
| `session_webhook_deliveries` | no | session_webhooks |
| `session_webhooks` | yes | — |
| `speaker_queue_entries` | yes | live_participants, live_sessions |
| `waiting_room_queue` | yes | live_participants, live_sessions |
| `whiteboard_actions` | yes | live_participants, live_sessions, whiteboard_sessions |
| `whiteboard_sessions` | yes | live_participants, live_sessions |

## Security
API key, participant and host proofs, user identity resolved from Auth. Restart drops live SFU rooms.

## SDK integration
JS: [supersosdk/src/media](../../supersosdk/src/media). Flutter: [superso_flutter_sdk/lib/src/media](../../superso_flutter_sdk/lib/src/media). Existing reference: [docs/media.md](../../docs/media.md). Wire parity (0.5.1 inventory): [docs/internal/SDK_ROUTE_COMPATIBILITY.md](../../docs/internal/SDK_ROUTE_COMPATIBILITY.md).

## Tests
18 Go test files (DB-gated ones need `MEDIA_TEST_DATABASE_URL`), `acceptance/media` ([checklist](../../acceptance/media/CHECKLIST.md)). Physical devices and public ICE reachability need separate evidence.
Historical results and gate rules: [testing](../engineering/testing.md).

Risk acceptance: cross-project session denial, forged or expired participant proof, host-only actions, admission and ban enforcement, cleanup on restart.

## Change history
See `git log -- backend/internal/modules/media`. No per-service release history is recorded.
