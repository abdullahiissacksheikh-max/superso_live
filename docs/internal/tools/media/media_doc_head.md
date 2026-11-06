# Superso Media Engine

Real-time video, audio, voice rooms and screen sharing for Superso projects:
sessions, admission (waiting room, passwords, invitations), host moderation,
stage and permission requests, breakout rooms, speaker queue, attendance,
analytics, and a WebRTC SFU.

This document is the public reference for **Media Engine v0.4.0**. It is
written from the backend source (`backend/internal/modules/media`) and the
frozen contract (`docs/internal/MEDIA_CANONICAL_CONTRACT.md`). Every endpoint
listed in §8 is registered in `api/routes.go`; the list is machine-checked
against `docs/internal/media-routes.txt`, which the Go test suite regenerates
and enforces.

Contents: 1 Architecture · 2 Authentication & identity · 3 Objects ·
4 Lifecycles · 5 Signaling & WebRTC · 6 Audit & observability · 7 Errors ·
8 Endpoint reference · 9 Realtime events · 10 SDK usage · 11 Configuration ·
12 Limits & guarantees.

---

## 1. Architecture

```
Client app ──REST──▶ /v1/media/*            (API key, end-user JWT, participant token)
          ──WS────▶ /v1/media/signal        (WebRTC signaling → Pion SFU)
          ──WS────▶ /v1/realtime            (channel media.<sessionId>, receive-only)
Dashboard ──REST──▶ /api/v1/projects/:projectId/media/*   (admin JWT, project owner)
          ──SSE───▶ /api/v1/projects/:projectId/media/events
```

Media reuses the platform: Auth (end-user JWT), admin JWT and project
ownership, API keys (`read` < `write` < `delete`), PostgreSQL, and the
Realtime hub. It owns its tables, services, the Pion SFU and the signaling
socket.

- **One route table for two surfaces.** `register()` declares every route
  once; the SDK surface (`/v1/media`) and the Admin surface
  (`/api/v1/projects/:projectId/media`) call the same handlers and services.
  Only the actor differs: on the Admin surface the dashboard admin acts with
  owner rank.
- **Request path.** URL → router → middleware (API key / admin JWT, tenant
  scope, user, host, participant proof) → handler (DTO decode) → service
  (business rules, transactions, events, audit) → repository (SQL) →
  PostgreSQL → `{success, message, data}`.
- **SFU.** Each participant uses two PeerConnections: one `publisher`
  (client → SFU) and one `subscriber` (SFU → client). Breakout rooms are
  separate SFU rooms. SFU state lives in process memory: a session's media is
  served by one backend instance (see §12).

## 2. Authentication & identity

### 2.1 Credentials

| Actor | Credential | Resolves to |
|---|---|---|
| Dashboard admin | `Authorization: Bearer <admin JWT>` on the Admin surface | admin; **must own `:projectId`** (`403 MEDIA_PROJECT_ACCESS_DENIED`) |
| App | API key: header `x-api-key` or query `api_key` | project |
| End user | `Authorization: Bearer <access token>` (REST) or `?token=` (signaling) | user of the key's project |
| Participant | `X-Media-Participant-Token: <token>` (REST) or `?participant_token=` (signaling) | participant + session + project |

### 2.2 Participant token and participant proof (P)

`POST /sessions/:sessionId/join` returns a **participant token** (HMAC-SHA256,
format `mpt1.<payload>.<signature>`, payload `{pid, sid, prj, iat, exp}`,
lifetime 24 h). The signing key is derived from the platform JWT secret with a
Media-specific label, so a participant token can never be used as, or forged
from, any other platform token. The token:

- proves who a guest is (guests have no user account);
- resumes the same participant row (reconnect, second socket, rejoin);
- is required for signaling (`participant_token`) unless the client relies on
  the implicit join (end-user `token`).

A request acting **as** participant `:participantId` (routes marked **P**)
must present either that participant's token or the access token of that
participant's user. Otherwise `403 MEDIA_PARTICIPANT_MISMATCH`.

### 2.3 Privileged participants (H) and ranks

| Rank | Who |
|---|---|
| 100 owner | the session host (`host_participant_id`), `classroom_role = owner`, or `voice_role = host` |
| 80 teacher | `classroom_role` `teacher` or `co_host` |
| 60 assistant | `classroom_role = assistant_teacher` |
| 40 moderator | `classroom_role = moderator`, `voice_role = moderator`, or `role = moderator` |
| 0 participant | everyone else; kicked/banned participants always have rank 0 |

Rules: host-only routes (**H**) need rank ≥ 40. Mute, force-mute, hide-video,
remove-from-stage, demote, assign-role, kick and ban require the actor to
**strictly outrank** the target and can't target yourself
(`MEDIA_INSUFFICIENT_RANK` / `MEDIA_INVALID_REQUEST`). `assign-role` can only
grant a role strictly below the actor's own rank; `owner` can never be
assigned. The dashboard admin has rank 1000.

### 2.4 Tenant isolation

Every `:sessionId` / `:roomId` route loads the session and requires it to
belong to the caller's project; otherwise `404 MEDIA_SESSION_NOT_FOUND` (404,
never 403, so ids cannot be probed). `:participantId`, breakout `:roomId`,
waiting `:entryId` and speaker-queue `:entryId` must belong to that session
(`404 MEDIA_*_NOT_FOUND`). Services re-check membership, and the database
enforces it with composite foreign keys `(session_id, project_id)` and
`(participant_id, session_id)` on every session-owned table. `media.*`
realtime channels are project-scoped and **server-publish-only**.

## 3. Objects

All responses use the platform envelope `{"success": true, "message": "…",
"data": …}`. Paginated lists return `data = {items, total, limit, offset,
has_more}` (query `limit` default 50, max 200; `offset`).

### 3.1 Session

`id, project_id, title, description, topic, type (video|audio), status
(scheduled|waiting|live|ended|cancelled|archived), visibility
(public|private|invite_only|password_protected), session_mode
(conference|classroom|webinar|voice), voice_room, room_type
(open|stage|moderated, voice rooms), allow_listeners_to_speak,
require_hand_raise, host_participant_id, max_publishers, max_participants,
waiting_room, room_locked, screen_share_enabled, guest_allowed,
attendance_enabled, allow_self_unmute, join_token (dashboard, owner and
privileged participants only), metadata, peak_publishers, peak_participants,
total_participants, duration_sec, scheduled_at, started_at, ended_at,
expires_at, ended_reason (host_ended|room_empty|host_leave_timeout|
admin_force_end|system_shutdown|cancelled|max_duration|expired), archived_at,
host_left_at, host_leave_timeout_sec, last_activity_at, created_by,
created_at, updated_at`. The password is stored as a bcrypt hash and is never
returned.

### 3.2 Participant

Identity: `id, session_id, user_id, display_name, username, avatar_url,
guest_id, is_guest, is_host`. Status: `status
(waiting|ready|joined|left|kicked|banned), role (publisher|subscriber),
connection_state, is_publisher, participant_state
(viewer|waiting|requested|invited|accepted|stage|publisher|presenter|muted|
removed|kicked), classroom_role, voice_role (host|moderator|speaker|listener)`.
Media: `camera_enabled, microphone_enabled, screen_share_active, had_camera,
had_microphone, had_screen, is_speaking, audio_level, last_spoke_at,
total_spoke_sec`. Permissions & moderation: `camera_permission,
microphone_permission, screen_permission, publish_permission, can_unmute,
is_muted, force_muted, video_hidden, is_pinned, is_spotlighted,
hand_raised_at, request_type, request_reason, stage_requested_at,
invited_at`. Quality: `bitrate_kbps, packet_loss_pct, rtt_ms, jitter_ms,
connection_score, network_quality, ice_state, dtls_state, network_type`.
Client: `country, browser, browser_version, os, device_type, platform,
sdk_version, app_version`. Times: `joined_at, left_at, last_seen_at,
duration_sec, reconnect_count, disconnect_reason`.

`email`, `ip_address` and `user_agent` are returned **only on the Admin
surface**; SDK responses and realtime events never carry them.

### 3.3 Join result

`{participant, participant_token, participant_token_expires_at, admission
("admitted"|"waiting"), waiting_entry?, breakout_room_id?, ice_servers,
media_constraints, signal_path: "/v1/media/signal"}`.

### 3.4 Other objects

- **Track**: `id, session_id, project_id, participant_id, track_id, kind
  (audio|video), source (camera|microphone|screen|unknown), codec, ssrc, rid,
  mid, muted, enabled, bitrate_kbps, keyframe_count, packets_sent,
  bytes_sent, started_at, ended_at, duration_sec`.
- **WaitingEntry**: `id, session_id, participant_id, status
  (waiting|admitted|rejected|expired|banned), position, reviewed_at,
  ban_reason, created_at, updated_at, participant`.
- **BreakoutRoom**: `id, session_id, title, status (open|closed),
  participant_count, participant_ids, created_at, closed_at`.
- **SpeakerQueueEntry**: `id, session_id, participant_id, status
  (waiting|speaking|done|removed), priority, position, reason, created_at,
  started_at, ended_at`.
- **PermissionRequest**: `id, session_id, participant_id, request_type
  (camera|microphone|screen|stage), status
  (pending|approved|denied|cancelled|expired), reason, reviewed_by,
  created_at, reviewed_at`.

### 3.5 Settings

| Field | Default | Effect |
|---|---|---|
| `enabled` | true | false → create/start/join/connect refused `MEDIA_DISABLED` |
| `max_sessions` | 0 (∞) | concurrent live sessions, checked on start (`MEDIA_SESSION_LIMIT_REACHED`) |
| `max_publishers_per_session` | 25 | publisher capacity (with the session's `max_publishers`) |
| `max_participants_per_session` | 1000 | connected-participant capacity |
| `max_session_duration_sec` | 0 (∞) | live sessions are ended with `max_duration` |
| `connection_timeout_sec` | 45 (15–600) | signaling idle timeout → `MEDIA_CONNECTION_TIMEOUT` |
| `voice_rooms_enabled` | true | false → voice room create refused |
| `webrtc_enabled` | true | false → signaling refused |
| `stun_urls`, `turn_enabled`, `turn_url`, `turn_username`, `turn_credential` | Google STUN | ICE servers sent to clients |
| `max_video_bitrate_kbps`, `max_audio_bitrate_kbps`, `default_resolution`, `default_fps`, `noise_suppression`, `echo_cancellation` | 2500, 64, 720p, 30, true, true | client capture/encoding hints (`media_constraints`); the server does not transcode |
| `waiting_room_default`, `screen_share_default` | false, true | applied when a create request omits the field |
| `moderation_enabled` | true | false → SDK host moderation refused `MEDIA_MODERATION_DISABLED` (dashboard unaffected) |
| `analytics_enabled` | true | false → telemetry accepted (202) but not stored |
| `audit_enabled` | true | false → no `live_logs` rows |

## 4. Lifecycles

### 4.1 Session

`scheduled → waiting → live → ended → archived`, and `scheduled|waiting →
cancelled`. Purge (dashboard only) hard-deletes `ended|cancelled|archived`
sessions. Ending, cancelling or purging closes every signaling socket of the
session (`disconnect {MEDIA_SESSION_ENDED}`). Automatic end: room empty
(`room_empty`), no privileged participant connected for
`host_leave_timeout_sec` (`host_leave_timeout`), `max_session_duration_sec`
exceeded (`max_duration`), `expires_at` passed (`expired`), server shutdown
(`system_shutdown`).

### 4.2 Participant

`POST /sessions/:sessionId/join` is the only admission gate. Authenticated
users always map to one participant row per session (database-enforced);
guests get a new row unless a valid `participant_token` resumes theirs.
Refusals: ended/not started, media disabled, kicked or banned (permanent for
the session, including token resume), guests not allowed, room locked
(non-privileged), wrong/missing password, missing invitation token.

`status`: `waiting` (in the waiting room) → `ready` (admitted, not connected)
→ `joined` (at least one live signaling socket) → `left`; or `kicked` /
`banned`. A dropped connection is not a leave: the participant stays `joined`
for 10 s (60 s after a breakout move) so a reconnect produces no leave/join
events. Capacity is enforced when the participant connects (§5).

### 4.3 Waiting room

With `waiting_room = true`, non-privileged newcomers get `admission:
"waiting"` and a waiting entry. They cannot signal (`MEDIA_NOT_ADMITTED`, or
`MEDIA_WAITING_ROOM_REQUIRED` for an implicit join) until a host admits them.
A rejected participant waits again on its next join; a banned one can never
rejoin. Clients poll `GET …/waiting-room/:entryId` or listen for
`waiting.admitted`.

### 4.4 Breakout rooms

A breakout room is an isolated SFU room inside the session. Moving a
participant closes its main-room sockets with `disconnect
{MEDIA_BREAKOUT_MOVED, reason: <roomId>}`; the client reconnects with
`breakout_room_id`. Connecting to the main room (or another room) while
assigned is refused (`MEDIA_IN_BREAKOUT`). Closing a room returns its members
(`MEDIA_BREAKOUT_CLOSED`).

## 5. Signaling & WebRTC

`GET wss://api.superso.live/v1/media/signal` (API key, `read` scope). Query:
`session_id`, `role` (`publisher` | `subscriber`), `participant_token`
(recommended) or `token` (end-user JWT → implicit join), `breakout_room_id`,
and optional client metadata (`display_name`, `platform`, `sdk_version`,
`app_version`, `network_type`). Refusals are plain HTTP errors before the
upgrade, with `MEDIA_*` codes.

**Admission checks at connect:** session live, participant not
kicked/banned/waiting, breakout routing, publish right (`MEDIA_PUBLISH_NOT_ALLOWED`:
voice rooms need host/moderator/speaker, or an open room with
`allow_listeners_to_speak`; webinars need `publish_permission` or privilege),
and capacity: a seat (and a publisher slot for publishers) is reserved
atomically, so concurrent connects never exceed
min(session limit, project limit) (`MEDIA_SESSION_FULL`; privileged
participants are exempt).

**Frames.** Client → server: `offer` (publisher), `answer` (subscriber),
`ice_candidate`, `ping`, `track_info {track_id, source:
camera|microphone|screen}`. Server → client: `ready {role, session_id,
participant_id, participant_token, breakout_room_id?, ice_servers,
media_constraints}`, `offer` (subscriber renegotiation), `answer`,
`ice_candidate`, `pong`, `error {code, error}`, `disconnect {code, reason}`.
SDP/ICE are accepted at top level or inside `data` and emitted in both shapes.

**Server-initiated close.** The server sends `disconnect {code, reason}` and
closes with WebSocket code 4000: `MEDIA_KICKED`, `MEDIA_BANNED`,
`MEDIA_SESSION_ENDED`, `MEDIA_BREAKOUT_MOVED`, `MEDIA_BREAKOUT_CLOSED`,
`MEDIA_PUBLISH_REVOKED`, `MEDIA_LEFT`, `MEDIA_SUPERSEDED`, `MEDIA_CONNECTION_TIMEOUT`.
`MEDIA_SUPERSEDED` is sent to an older connection of the same participant and
role when a newer one opens (a reconnect before the server noticed the drop);
it is terminal — never auto-reconnect.

**Identity on the wire.** A WebRTC connection is not a person, so identity
travels with the media: every track a subscriber receives arrives in a
MediaStream whose id (SDP `msid`) is the publisher's **participant id** —
camera and microphone in `<participant_id>`, a screen share in
`<participant_id>-screen`. The random stream id the publishing browser chose
is never forwarded. Resolve a tile's owner from `ontrack` alone with the SDK
helper `parseRemoteStreamId(event.streams[0].id)` (Web) /
`parseRemoteStreamId(event.streams.first.id)` (Flutter) and label it from the
participant list or the `participant_joined` / `participant_reconnected`
events, which carry the Auth-resolved `display_name`. The participant id is
stable across leave/rejoin, so a returning user is the same tile.

**SFU guarantees** (covered by real Pion end-to-end tests):

- a participant never receives its own tracks;
- a publisher leaving removes its tracks from every subscriber;
- a participant has at most one connection per role per room: a newer
  connection replaces the older one (`MEDIA_SUPERSEDED`), so reconnects never
  produce duplicate or ghost tracks;
- after a signaling socket closes, late callbacks can never write to it (the
  pooled connection may already serve another client);
- server policy is enforced on the RTP path: audio is dropped while
  force-muted, muted or without microphone permission; camera video while
  hidden or without camera permission; screen video without screen
  permission; voice rooms never forward video;
- NACK, RTCP reports and TWCC are negotiated;
- every track is persisted at start and closed with packet, byte and
  keyframe statistics;
- speaking is detected from the RFC 6464 audio-level header extension
  (`participant_speaking_changed`).

Label tracks with `track_info` before sending the offer. Unlabelled video
whose track or stream id contains `screen` is treated as screen share; other
video as camera. Simulcast is not supported (single-layer forwarding): send
one encoding per track. Send `ping` at least every 15 s.

## 6. Audit & observability

Every mutating operation writes one `live_logs` row (`event_type`,
`actor_type` admin|participant|system|api_key, `actor_id`, `participant_id`,
`session_id`, `result`, `message`, `metadata`) unless `audit_enabled =
false`; read it via the dashboard `GET /audit`. Permission changes also keep
before/after snapshots (`GET …/permission-audit`). Session timelines,
tracks, attendance and daily usage are recorded automatically. Background
writes that must not fail a request are logged at WARN when they fail; they
are never silently dropped.

## 7. Errors

`{"success": false, "error": {"code": "MEDIA_…", "message": "…"}}`. 5xx
responses carry a generic message only (details are logged server-side).
API-key failures come from the shared platform middleware (401/403 with its
own codes).

| Code | HTTP | Meaning |
|---|---|---|
| MEDIA_INVALID_REQUEST | 400 | malformed JSON / query, or acting on yourself |
| MEDIA_VALIDATION_FAILED | 422 | a field failed validation |
| MEDIA_UNAUTHORIZED | 401 | credential missing or invalid |
| MEDIA_FORBIDDEN | 403 | action not allowed by policy |
| MEDIA_PROJECT_ACCESS_DENIED | 403 | admin does not own the project |
| MEDIA_NOT_HOST | 403 | requires a privileged participant |
| MEDIA_INSUFFICIENT_RANK | 403 | target has equal or higher rank |
| MEDIA_PARTICIPANT_MISMATCH | 403 | no proof for this participant |
| MEDIA_DISABLED | 403 | media (or voice rooms) disabled for the project |
| MEDIA_MODERATION_DISABLED | 403 | SDK moderation disabled for the project |
| MEDIA_GUESTS_NOT_ALLOWED | 403 | guest join on a members-only session |
| MEDIA_ROOM_LOCKED | 403 | room locked |
| MEDIA_KICKED | 403 | participant was kicked |
| MEDIA_BANNED | 403 | participant is banned |
| MEDIA_PUBLISH_NOT_ALLOWED | 403 | publisher connection not allowed |
| MEDIA_WAITING_ROOM_REQUIRED | 403 | implicit signaling join into a waiting-room session |
| MEDIA_NOT_ADMITTED | 403 | still in the waiting room |
| MEDIA_INVALID_PASSWORD | 403 | password missing or wrong |
| MEDIA_IN_BREAKOUT | 409 | assigned to a different breakout room |
| MEDIA_SESSION_NOT_FOUND | 404 | unknown session (or another project's) |
| MEDIA_PARTICIPANT_NOT_FOUND | 404 | unknown participant in this session |
| MEDIA_BREAKOUT_NOT_FOUND | 404 | unknown breakout room in this session |
| MEDIA_WAITING_ENTRY_NOT_FOUND | 404 | unknown waiting entry in this session |
| MEDIA_SPEAKER_ENTRY_NOT_FOUND | 404 | unknown speaker-queue entry |
| MEDIA_REQUEST_NOT_FOUND | 404 | no pending permission request |
| MEDIA_NOT_FOUND | 404 | other unknown resource |
| MEDIA_SESSION_ENDED | 409 | session has ended |
| MEDIA_INVALID_STATE | 409 | operation not valid in the current state |
| MEDIA_CONFLICT | 409 | conflicting concurrent/duplicate operation |
| MEDIA_SESSION_FULL | 409 | participant or publisher capacity reached |
| MEDIA_SESSION_LIMIT_REACHED | 409 | `max_sessions` live sessions already running |
| MEDIA_INTERNAL | 500 | internal error |
