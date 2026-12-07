# Media service

Status: describes the working tree on 2026-12-04 (base `c167bce` plus uncommitted AUTH VNEXT changes). Method: static source reading; no live verification. Owner: project owner.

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
