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


## 8. Endpoint reference

Every endpoint below is registered once in `backend/internal/modules/media/api/routes.go` and exists on **both** surfaces unless marked *Admin only* or *SDK only*. Full URLs: SDK `https://api.superso.live/v1/media<path>`, Admin `https://api.superso.live/api/v1/projects/:projectId/media<path>`. The authoritative route list is `docs/internal/media-routes.txt` (enforced by the Go test suite); this reference is checked against it.

Auth legend: **R/W/D** API-key scope (SDK) · **U** end-user access token · **U?** optional · **H** privileged participant of the session (rank rules §2.3) · **P** participant proof (§2.2) · **admin** dashboard JWT of the project owner. On the Admin surface the admin always acts with owner rank (`actor_type: admin`).


### 8.1 Project


#### GET /overview

- **METHOD**: `GET`
- **PATH**: `/overview` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/overview` · `https://api.superso.live/api/v1/projects/:projectId/media/overview`
- **AUTH**: R
- **REQUEST**: —
- **RESPONSE**: `200` — `{active_sessions, active_publishers, active_subscribers, live_sessions, today_sessions, today_publishers, today_participants, today_duration_sec, today_bandwidth_bytes, peak_concurrent_participants, peak_concurrent_publishers, media_enabled, permission_stats}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Live counters and today's usage for the project dashboard.

#### GET /usage

- **METHOD**: `GET`
- **PATH**: `/usage` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/usage` · `https://api.superso.live/api/v1/projects/:projectId/media/usage`
- **AUTH**: R
- **REQUEST**: Query: `days` (1–90, default 30).
- **RESPONSE**: `200` — `{usage: UsageDay[], days}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Daily usage rows (sessions, participants, publishers, minutes, bandwidth, peaks).

#### GET /settings

- **METHOD**: `GET`
- **PATH**: `/settings` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/settings` · `https://api.superso.live/api/v1/projects/:projectId/media/settings`
- **AUTH**: R
- **REQUEST**: —
- **RESPONSE**: `200` — `Settings` (§3.5)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Project media settings (created with defaults on first read).

#### PUT /settings

- **METHOD**: `PUT`
- **PATH**: `/settings` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/settings` · `https://api.superso.live/api/v1/projects/:projectId/media/settings`
- **AUTH**: D
- **REQUEST**: `Settings` fields (§3.5) except `id`, `project_id`, timestamps.
- **RESPONSE**: `200` — `Settings`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_VALIDATION_FAILED` (negative limits, connection_timeout_sec outside 15–600, default_resolution not one of 180p…2160p, stun_urls not stun:/stuns:, turn_url not turn:/turns:); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Partial update of project media settings. Every field is optional.

#### GET /audit

- **METHOD**: `GET`
- **PATH**: `/audit` (Admin only)
- **FULL URL**: `https://api.superso.live/api/v1/projects/:projectId/media/audit`
- **AUTH**: admin
- **REQUEST**: Query: `limit` (default 50, max 200), `offset`. Filters: `session_id`, `event_type`.
- **RESPONSE**: `200` — `{items: AuditEntry[], total, limit, offset, has_more}`
- **ERRORS**: 401 (admin JWT missing/invalid); `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Media audit log (every mutating operation; see §6).

#### GET /events

- **METHOD**: `GET`
- **PATH**: `/events` (Admin only)
- **FULL URL**: `https://api.superso.live/api/v1/projects/:projectId/media/events`
- **AUTH**: admin
- **REQUEST**: —
- **RESPONSE**: `200` — `text/event-stream`: `event: <name>` / `data: {project_id, session_id, event, data, at}`; `: keep-alive` every 15 s.
- **ERRORS**: 401 (admin JWT missing/invalid); `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Dashboard live feed for the whole project (Server-Sent Events).

#### GET /participants

- **METHOD**: `GET`
- **PATH**: `/participants` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/participants` · `https://api.superso.live/api/v1/projects/:projectId/media/participants`
- **AUTH**: R
- **REQUEST**: Query: `status` (waiting|ready|joined|left|kicked|banned), `publishers_only=true`, `is_publisher=true|false`, `voice_role`, `limit`, `offset`.
- **RESPONSE**: `200` — `{items: Participant[], total, limit, offset, has_more}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Participants across every session of the project.

#### GET /participants/:participantId

- **METHOD**: `GET`
- **PATH**: `/participants/:participantId` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/participants/:participantId` · `https://api.superso.live/api/v1/projects/:projectId/media/participants/:participantId`
- **AUTH**: R
- **REQUEST**: —
- **RESPONSE**: `200` — `{participant: Participant, tracks: Track[]}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_NOT_FOUND`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: One participant (any session of the project) with its tracks.

#### PATCH /participants/:participantId/telemetry

- **METHOD**: `PATCH`
- **PATH**: `/participants/:participantId/telemetry` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/participants/:participantId/telemetry` · `https://api.superso.live/api/v1/projects/:projectId/media/participants/:participantId/telemetry`
- **AUTH**: W, P
- **REQUEST**: `{bitrate_kbps?, packet_loss_pct?, rtt_ms?, jitter_ms?, network_type?, ice_state?, dtls_state?}`
- **RESPONSE**: `200` — `Participant` (200), or `null` with 202 when `analytics_enabled=false` (accepted, not stored).
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_PARTICIPANT_NOT_FOUND`; `MEDIA_PARTICIPANT_MISMATCH`; `MEDIA_VALIDATION_FAILED` (negative values, packet_loss_pct > 100); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Client WebRTC statistics push; drives `connection_score`/`network_quality`.

### 8.2 Sessions


#### GET /sessions

- **METHOD**: `GET`
- **PATH**: `/sessions` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions`
- **AUTH**: R
- **REQUEST**: Query: `limit` (default 50, max 200), `offset`. Filter: `status`.
- **RESPONSE**: `200` — `{items: Session[], total, limit, offset, has_more}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: List sessions (video/audio; voice rooms are listed under `/voice-rooms`).

#### POST /sessions

- **METHOD**: `POST`
- **PATH**: `/sessions` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions`
- **AUTH**: W, U?
- **REQUEST**: `{title*, description?, type? (video|audio), visibility? (public|private|invite_only|password_protected), password? (required for password_protected, 4–128 chars), session_mode? (conference|classroom|webinar), max_publishers?, max_participants?, waiting_room?, screen_share_enabled?, guest_allowed?, attendance_enabled?, allow_self_unmute?, host_leave_timeout_sec?, topic?, scheduled_at?, expires_at?, metadata?, host_user_id?}`
- **RESPONSE**: `201` — `Session` (§3.1)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_DISABLED`; `MEDIA_VALIDATION_FAILED` (title 1–200 chars, type/visibility/session_mode enums, capacities > 0, host_leave_timeout_sec 0–86400, password rules, expires_at must be in the future); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Create a session. With an end-user token the user is the owner (becomes host on first join); a trusted server may pass `host_user_id` instead. Without either the session is server-managed.

#### GET /sessions/by-join-token

- **METHOD**: `GET`
- **PATH**: `/sessions/by-join-token` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/by-join-token` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/by-join-token`
- **AUTH**: R
- **REQUEST**: Query: `join_token*`.
- **RESPONSE**: `200` — `{session: Session, valid}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_INVALID_REQUEST` (missing token); `MEDIA_SESSION_NOT_FOUND`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Resolve an invitation token to its session (private / invite-only sessions).

#### GET /sessions/:sessionId

- **METHOD**: `GET`
- **PATH**: `/sessions/:sessionId` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId`
- **AUTH**: R
- **REQUEST**: —
- **RESPONSE**: `200` — `Session` (§3.1)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Get one session. `join_token` is only returned to the dashboard, the owner and privileged participants.

#### PATCH /sessions/:sessionId

- **METHOD**: `PATCH`
- **PATH**: `/sessions/:sessionId` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId`
- **AUTH**: W, U, H
- **REQUEST**: `{title?, description?, topic?, room_locked?, waiting_room?, guest_allowed?, screen_share_enabled?, allow_self_unmute?, max_publishers?, max_participants?, host_leave_timeout_sec?}`
- **RESPONSE**: `200` — `Session` (§3.1)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Partial update of a session's configuration (host only). Event `session_updated`.

#### POST /sessions/:sessionId/start

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/start` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/start` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/start`
- **AUTH**: W (+ U, H when the session has an owner)
- **REQUEST**: —
- **RESPONSE**: `200` — `Session` (§3.1)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_NOT_HOST`; `MEDIA_DISABLED`; `MEDIA_SESSION_ENDED`; `MEDIA_INVALID_STATE`; `MEDIA_SESSION_LIMIT_REACHED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Start a scheduled/waiting session (idempotent on a live session). Enforces `max_sessions`. Event `session_started`.

#### POST /sessions/:sessionId/end

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/end` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/end` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/end`
- **AUTH**: W, U, H
- **REQUEST**: —
- **RESPONSE**: `200` — `Session` (§3.1)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: End a live session for everyone (idempotent). Every signaling socket receives `disconnect {MEDIA_SESSION_ENDED}`. Event `session_ended {ended_reason: host_ended}`.

#### DELETE /sessions/:sessionId

- **METHOD**: `DELETE`
- **PATH**: `/sessions/:sessionId` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId`
- **AUTH**: W, U, H
- **REQUEST**: —
- **RESPONSE**: `200` — `Session` (§3.1)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Cancel a session (history kept; status `cancelled`). A live session is ended first. Event `session_ended {ended_reason: cancelled}`.

#### POST /sessions/:sessionId/archive

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/archive` (Admin only)
- **FULL URL**: `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/archive`
- **AUTH**: admin
- **REQUEST**: —
- **RESPONSE**: `200` — `Session` (§3.1)
- **ERRORS**: 401 (admin JWT missing/invalid); `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INVALID_STATE` (not ended/cancelled); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Archive an ended/cancelled session. Event `session_archived`.

#### DELETE /sessions/:sessionId/purge

- **METHOD**: `DELETE`
- **PATH**: `/sessions/:sessionId/purge` (Admin only)
- **FULL URL**: `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/purge`
- **AUTH**: admin
- **REQUEST**: —
- **RESPONSE**: `200` — `null`
- **ERRORS**: 401 (admin JWT missing/invalid); `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INVALID_STATE` (live/scheduled session); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Hard-delete an ended/cancelled/archived session and every row it owns. The audit log keeps a `session.purged` entry.

#### GET /sessions/:sessionId/events

- **METHOD**: `GET`
- **PATH**: `/sessions/:sessionId/events` (Admin only)
- **FULL URL**: `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/events`
- **AUTH**: admin
- **REQUEST**: —
- **RESPONSE**: `200` — `text/event-stream`
- **ERRORS**: 401 (admin JWT missing/invalid); `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Dashboard live feed for one session (Server-Sent Events, same frames as `/events`).

#### POST /sessions/:sessionId/join

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/join` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/join` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/join`
- **AUTH**: W, U?
- **REQUEST**: `{display_name? (guests), password?, join_token?, participant_token?, platform?, sdk_version?, app_version?, network_type?}`
- **RESPONSE**: `200` — `{participant: Participant, participant_token, participant_token_expires_at, admission: admitted|waiting, waiting_entry?, breakout_room_id?, ice_servers, media_constraints, signal_path}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_SESSION_ENDED`; `MEDIA_INVALID_STATE` (not started); `MEDIA_DISABLED`; `MEDIA_KICKED`; `MEDIA_BANNED`; `MEDIA_GUESTS_NOT_ALLOWED`; `MEDIA_ROOM_LOCKED`; `MEDIA_INVALID_PASSWORD`; `MEDIA_FORBIDDEN` (missing/invalid join_token); `MEDIA_PARTICIPANT_MISMATCH` (participant_token of another session/user); `MEDIA_UNAUTHORIZED` (invalid access token); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: The single admission gate (contract §5). Authenticated users always get the same participant row; guests get a new row unless `participant_token` resumes one. Returns the participant token used for every participant-scoped call and for signaling. Waiting room: `admission: waiting` + `waiting.participant_joined`.

#### GET /sessions/:sessionId/participants

- **METHOD**: `GET`
- **PATH**: `/sessions/:sessionId/participants` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants`
- **AUTH**: R
- **REQUEST**: Query: `status` (waiting|ready|joined|left|kicked|banned), `publishers_only=true`, `is_publisher=true|false`, `voice_role`, `limit`, `offset`.
- **RESPONSE**: `200` — `{items: Participant[], total, limit, offset, has_more}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Participants of a session.

#### GET /sessions/:sessionId/speakers

- **METHOD**: `GET`
- **PATH**: `/sessions/:sessionId/speakers` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/speakers` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/speakers`
- **AUTH**: R
- **REQUEST**: —
- **RESPONSE**: `200` — `{speakers: Participant[], count}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Participants currently speaking (server-side audio-level detection).

#### GET /sessions/:sessionId/timeline

- **METHOD**: `GET`
- **PATH**: `/sessions/:sessionId/timeline` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/timeline` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/timeline`
- **AUTH**: R
- **REQUEST**: Query: `limit` (default 50, max 200), `offset`.
- **RESPONSE**: `200` — `{items: SessionEvent[], total, limit, offset, has_more}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Session event timeline (created, started, joins, leaves, tracks, ended…).

#### GET /sessions/:sessionId/tracks

- **METHOD**: `GET`
- **PATH**: `/sessions/:sessionId/tracks` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/tracks` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/tracks`
- **AUTH**: R
- **REQUEST**: Query: `limit` (default 50, max 200), `offset`.
- **RESPONSE**: `200` — `{items: Track[], total, limit, offset, has_more}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Every published track (open and ended) with codec, ssrc, packets/bytes/keyframes, duration.

#### GET /sessions/:sessionId/permission-requests

- **METHOD**: `GET`
- **PATH**: `/sessions/:sessionId/permission-requests` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/permission-requests` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/permission-requests`
- **AUTH**: R, U, H
- **REQUEST**: —
- **RESPONSE**: `200` — `{requests: PermissionRequest[], total}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Pending camera/microphone/screen/stage requests.

#### GET /sessions/:sessionId/permission-audit

- **METHOD**: `GET`
- **PATH**: `/sessions/:sessionId/permission-audit` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/permission-audit` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/permission-audit`
- **AUTH**: R, U, H
- **REQUEST**: Query: `limit` (default 50, max 200), `offset`.
- **RESPONSE**: `200` — `{items: PermissionAuditEntry[], total, limit, offset, has_more}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Before/after snapshots of every permission change.

### 8.3 Participant


#### GET /sessions/:sessionId/participants/:participantId

- **METHOD**: `GET`
- **PATH**: `/sessions/:sessionId/participants/:participantId` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId`
- **AUTH**: R
- **REQUEST**: —
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: One participant of the session (public view on the SDK).

#### POST /sessions/:sessionId/participants/:participantId/leave

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/leave` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/leave` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/leave`
- **AUTH**: W, P
- **REQUEST**: —
- **RESPONSE**: `200` — `null`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Leave immediately: closes the participant's signaling sockets (`disconnect {MEDIA_LEFT}`) and records the departure. Events `participant_left`, `attendance.left`.

#### PATCH /sessions/:sessionId/participants/:participantId/media-state

- **METHOD**: `PATCH`
- **PATH**: `/sessions/:sessionId/participants/:participantId/media-state` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/media-state` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/media-state`
- **AUTH**: W, P
- **REQUEST**: `{camera_enabled?, microphone_enabled?, screen_share_active?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_FORBIDDEN` (force-muted, permission revoked, muted with can_unmute=false, screen not permitted); `MEDIA_KICKED`; `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED` (empty body); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Report the client's media state. Enabling a source the server policy forbids is refused; enabling the microphone while muted (and allowed) clears `is_muted`. Event `participant_media_state_changed` (+ `participant_unmuted {self: true}`).

#### POST /sessions/:sessionId/participants/:participantId/request-stage

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/request-stage` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/request-stage` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/request-stage`
- **AUTH**: W, P
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `{participant: Participant, request?: PermissionRequest}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INVALID_STATE` (nothing to cancel / not invited / already granted); `MEDIA_REQUEST_NOT_FOUND`; `MEDIA_NOT_ADMITTED` (still in the waiting room); `MEDIA_KICKED`; `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Ask to join the stage (webinar/classroom). Re-requesting is idempotent. Events: `participant_requested_stage, participant_state_changed`.

#### POST /sessions/:sessionId/participants/:participantId/cancel-stage-request

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/cancel-stage-request` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/cancel-stage-request` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/cancel-stage-request`
- **AUTH**: W, P
- **REQUEST**: —
- **RESPONSE**: `200` — `{participant: Participant, request?: PermissionRequest}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_STATE` (nothing to cancel / not invited / already granted); `MEDIA_REQUEST_NOT_FOUND`; `MEDIA_NOT_ADMITTED` (still in the waiting room); `MEDIA_KICKED`; `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Withdraw a pending stage request. Events: `participant_cancelled_request, participant_state_changed`.

#### POST /sessions/:sessionId/participants/:participantId/accept-stage-invite

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/accept-stage-invite` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/accept-stage-invite` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/accept-stage-invite`
- **AUTH**: W, P
- **REQUEST**: —
- **RESPONSE**: `200` — `{participant: Participant, request?: PermissionRequest}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_STATE` (nothing to cancel / not invited / already granted); `MEDIA_REQUEST_NOT_FOUND`; `MEDIA_NOT_ADMITTED` (still in the waiting room); `MEDIA_KICKED`; `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Accept a host's stage invitation (becomes a publisher). Events: `participant_invite_accepted, participant_promoted, participant_state_changed`.

#### POST /sessions/:sessionId/participants/:participantId/decline-stage-invite

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/decline-stage-invite` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/decline-stage-invite` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/decline-stage-invite`
- **AUTH**: W, P
- **REQUEST**: —
- **RESPONSE**: `200` — `{participant: Participant, request?: PermissionRequest}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_STATE` (nothing to cancel / not invited / already granted); `MEDIA_REQUEST_NOT_FOUND`; `MEDIA_NOT_ADMITTED` (still in the waiting room); `MEDIA_KICKED`; `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Decline a host's stage invitation. Events: `participant_invite_declined, participant_state_changed`.

#### POST /sessions/:sessionId/participants/:participantId/request-camera

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/request-camera` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/request-camera` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/request-camera`
- **AUTH**: W, P
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `{participant: Participant, request?: PermissionRequest}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INVALID_STATE` (nothing to cancel / not invited / already granted); `MEDIA_REQUEST_NOT_FOUND`; `MEDIA_NOT_ADMITTED` (still in the waiting room); `MEDIA_KICKED`; `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Ask for camera permission. Events: `camera_requested`.

#### POST /sessions/:sessionId/participants/:participantId/request-microphone

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/request-microphone` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/request-microphone` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/request-microphone`
- **AUTH**: W, P
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `{participant: Participant, request?: PermissionRequest}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INVALID_STATE` (nothing to cancel / not invited / already granted); `MEDIA_REQUEST_NOT_FOUND`; `MEDIA_NOT_ADMITTED` (still in the waiting room); `MEDIA_KICKED`; `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Ask for microphone permission. Events: `microphone_requested`.

#### POST /sessions/:sessionId/participants/:participantId/request-screen

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/request-screen` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/request-screen` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/request-screen`
- **AUTH**: W, P
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `{participant: Participant, request?: PermissionRequest}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INVALID_STATE` (nothing to cancel / not invited / already granted); `MEDIA_REQUEST_NOT_FOUND`; `MEDIA_NOT_ADMITTED` (still in the waiting room); `MEDIA_KICKED`; `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Ask for screen-share permission (not in voice rooms). Events: `screen_requested`.

#### POST /sessions/:sessionId/participants/:participantId/cancel-request

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/cancel-request` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/cancel-request` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/cancel-request`
- **AUTH**: W, P
- **REQUEST**: `{request_type*: camera|microphone|screen|stage}`
- **RESPONSE**: `200` — `{participant: Participant, request?: PermissionRequest}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INVALID_STATE` (nothing to cancel / not invited / already granted); `MEDIA_REQUEST_NOT_FOUND`; `MEDIA_NOT_ADMITTED` (still in the waiting room); `MEDIA_KICKED`; `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Withdraw a pending camera/microphone/screen/stage request. Events: `participant_cancelled_request`.

#### POST /sessions/:sessionId/participants/:participantId/stop-screen-share

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/stop-screen-share` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/stop-screen-share` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/stop-screen-share`
- **AUTH**: W, P
- **REQUEST**: —
- **RESPONSE**: `200` — `{participant: Participant, request?: PermissionRequest}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_STATE` (nothing to cancel / not invited / already granted); `MEDIA_REQUEST_NOT_FOUND`; `MEDIA_NOT_ADMITTED` (still in the waiting room); `MEDIA_KICKED`; `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Stop sharing the screen (state + SFU policy). Events: `screen_share_stopped, participant_media_state_changed`.

### 8.4 Moderation


#### POST /sessions/:sessionId/participants/:participantId/approve-camera

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/approve-camera` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/approve-camera` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/approve-camera`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_REQUEST_NOT_FOUND` (reject without a pending request); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Grant camera permission (resolves a pending request). Events: `camera_permission_granted` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/reject-camera

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/reject-camera` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/reject-camera` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/reject-camera`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_REQUEST_NOT_FOUND` (reject without a pending request); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Reject a pending camera request. Events: `camera_permission_rejected` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/revoke-camera

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/revoke-camera` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/revoke-camera` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/revoke-camera`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Revoke camera permission; camera packets are dropped by the SFU. Events: `camera_permission_revoked` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/approve-microphone

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/approve-microphone` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/approve-microphone` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/approve-microphone`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_REQUEST_NOT_FOUND` (reject without a pending request); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Grant microphone permission. Events: `microphone_permission_granted` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/reject-microphone

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/reject-microphone` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/reject-microphone` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/reject-microphone`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_REQUEST_NOT_FOUND` (reject without a pending request); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Reject a pending microphone request. Events: `microphone_permission_rejected` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/revoke-microphone

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/revoke-microphone` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/revoke-microphone` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/revoke-microphone`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Revoke microphone permission; audio packets are dropped. Events: `microphone_permission_revoked` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/approve-screen

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/approve-screen` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/approve-screen` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/approve-screen`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_REQUEST_NOT_FOUND` (reject without a pending request); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Grant screen-share permission (not in voice rooms). Events: `screen_permission_granted` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/reject-screen

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/reject-screen` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/reject-screen` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/reject-screen`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_REQUEST_NOT_FOUND` (reject without a pending request); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Reject a pending screen request. Events: `screen_permission_rejected` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/revoke-screen

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/revoke-screen` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/revoke-screen` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/revoke-screen`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Revoke screen permission; an active share stops (screen packets dropped). Events: `screen_permission_revoked (+ screen_share_stopped)` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/mute

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/mute` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/mute` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/mute`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INSUFFICIENT_RANK` (target of equal/higher rank); `MEDIA_INVALID_REQUEST` (self); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Mute (the participant may unmute itself). Events: `participant_muted` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/unmute

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/unmute` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/unmute` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/unmute`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Unmute. Refused while force-muted. Events: `participant_unmuted` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/force-mute

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/force-mute` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/force-mute` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/force-mute`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INSUFFICIENT_RANK` (target of equal/higher rank); `MEDIA_INVALID_REQUEST` (self); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Force mute: audio dropped by the SFU, self-unmute refused until cleared. Events: `participant_force_muted` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/clear-force-mute

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/clear-force-mute` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/clear-force-mute` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/clear-force-mute`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Clear a force mute (the participant may unmute again). Events: `participant_force_mute_cleared` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/hide-video

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/hide-video` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/hide-video` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/hide-video`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INSUFFICIENT_RANK` (target of equal/higher rank); `MEDIA_INVALID_REQUEST` (self); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Hide the participant's camera (camera packets dropped). Events: `participant_video_hidden` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/show-video

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/show-video` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/show-video` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/show-video`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Show the participant's camera again. Events: `participant_video_visible` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/pin

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/pin` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/pin` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/pin`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Pin (unpins any other pinned participant). Events: `participant_pinned` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/unpin

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/unpin` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/unpin` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/unpin`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Unpin. Events: `participant_unpinned` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/spotlight

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/spotlight` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/spotlight` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/spotlight`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Spotlight. Events: `participant_spotlighted` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/unspotlight

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/unspotlight` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/unspotlight` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/unspotlight`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Remove the spotlight. Events: `participant_unspotlighted` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/approve-stage

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/approve-stage` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/approve-stage` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/approve-stage`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Approve a pending stage request (publish permission granted). Events: `participant_stage_approved, participant_promoted, participant_state_changed` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/reject-stage

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/reject-stage` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/reject-stage` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/reject-stage`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Reject a pending stage request. Events: `participant_stage_rejected, participant_state_changed` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/invite-to-stage

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/invite-to-stage` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/invite-to-stage` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/invite-to-stage`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Invite to the stage. Events: `participant_invited_to_stage, participant_state_changed` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/remove-from-stage

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/remove-from-stage` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/remove-from-stage` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/remove-from-stage`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INSUFFICIENT_RANK` (target of equal/higher rank); `MEDIA_INVALID_REQUEST` (self); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Remove from the stage; publisher connections are closed (`MEDIA_PUBLISH_REVOKED`). Events: `participant_removed_stage, participant_demoted, participant_state_changed` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/promote

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/promote` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/promote` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/promote`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Promote to publisher directly. Events: `participant_promoted, participant_state_changed` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/demote

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/demote` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/demote` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/demote`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INSUFFICIENT_RANK` (target of equal/higher rank); `MEDIA_INVALID_REQUEST` (self); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Demote to viewer; publisher connections are closed when publishing is no longer allowed. Events: `participant_demoted, participant_state_changed` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/assign-role

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/assign-role` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/assign-role` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/assign-role`
- **AUTH**: W, U, H
- **REQUEST**: `{role*: viewer|audience|speaker|presenter|moderator|co_host|assistant_teacher|teacher|guest|external_guest}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INSUFFICIENT_RANK` (target of equal/higher rank); `MEDIA_INVALID_REQUEST` (self); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Assign a classroom role strictly below the actor's own rank (`owner` cannot be assigned; guests only get guest/viewer roles). Events: `participant_role_changed` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/kick

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/kick` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/kick` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/kick`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INSUFFICIENT_RANK` (target of equal/higher rank); `MEDIA_INVALID_REQUEST` (self); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Remove from the session (sticky: cannot rejoin). Sockets receive `disconnect {MEDIA_KICKED}`. Events: `participant_kicked` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

#### POST /sessions/:sessionId/participants/:participantId/ban

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/participants/:participantId/ban` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/participants/:participantId/ban` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/participants/:participantId/ban`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INSUFFICIENT_RANK` (target of equal/higher rank); `MEDIA_INVALID_REQUEST` (self); `MEDIA_MODERATION_DISABLED` (SDK, project setting); `MEDIA_INVALID_STATE`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Ban permanently from the session. Sockets receive `disconnect {MEDIA_BANNED}`. Events: `participant_banned` (with `actor_id`, `actor_type`, `reason`). Permission changes are written to the permission audit.

### 8.5 Waiting room


#### GET /sessions/:sessionId/waiting-room/queue

- **METHOD**: `GET`
- **PATH**: `/sessions/:sessionId/waiting-room/queue` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/waiting-room/queue` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/waiting-room/queue`
- **AUTH**: R, U, H
- **REQUEST**: —
- **RESPONSE**: `200` — `{entries: WaitingEntry[], total}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Waiting participants in order (each entry embeds the participant).

#### POST /sessions/:sessionId/waiting-room/admit-all

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/waiting-room/admit-all` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/waiting-room/admit-all` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/waiting-room/admit-all`
- **AUTH**: W, U, H
- **REQUEST**: —
- **RESPONSE**: `200` — `{admitted}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_MODERATION_DISABLED`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Admit everyone waiting. Event `waiting.admitted` per entry.

#### GET /sessions/:sessionId/waiting-room/:entryId

- **METHOD**: `GET`
- **PATH**: `/sessions/:sessionId/waiting-room/:entryId` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/waiting-room/:entryId` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/waiting-room/:entryId`
- **AUTH**: R, (P of the entry's participant, or U+H)
- **REQUEST**: —
- **RESPONSE**: `200` — `WaitingEntry`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_WAITING_ENTRY_NOT_FOUND` (also returned for other participants' entries); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: One waiting entry — lets a waiting client poll its own status.

#### POST /sessions/:sessionId/waiting-room/:entryId/admit

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/waiting-room/:entryId/admit` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/waiting-room/:entryId/admit` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/waiting-room/:entryId/admit`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `WaitingEntry`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_WAITING_ENTRY_NOT_FOUND`; `MEDIA_CONFLICT` (entry already decided); `MEDIA_MODERATION_DISABLED`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Admit: participant becomes `ready` and may connect. Event `waiting.admitted`.

#### POST /sessions/:sessionId/waiting-room/:entryId/reject

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/waiting-room/:entryId/reject` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/waiting-room/:entryId/reject` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/waiting-room/:entryId/reject`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `WaitingEntry`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_WAITING_ENTRY_NOT_FOUND`; `MEDIA_CONFLICT` (entry already decided); `MEDIA_MODERATION_DISABLED`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Reject: the participant must wait again on its next join. Event `waiting.rejected`.

#### POST /sessions/:sessionId/waiting-room/:entryId/ban

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/waiting-room/:entryId/ban` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/waiting-room/:entryId/ban` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/waiting-room/:entryId/ban`
- **AUTH**: W, U, H
- **REQUEST**: `{reason?}`
- **RESPONSE**: `200` — `WaitingEntry`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_WAITING_ENTRY_NOT_FOUND`; `MEDIA_CONFLICT` (entry already decided); `MEDIA_MODERATION_DISABLED`; `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Ban from the session (permanent). Event `waiting.banned`.

### 8.6 Breakout rooms


#### GET /sessions/:sessionId/breakout-rooms

- **METHOD**: `GET`
- **PATH**: `/sessions/:sessionId/breakout-rooms` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/breakout-rooms` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/breakout-rooms`
- **AUTH**: R
- **REQUEST**: —
- **RESPONSE**: `200` — `{rooms: BreakoutRoom[], total}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Breakout rooms of the session.

#### POST /sessions/:sessionId/breakout-rooms

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/breakout-rooms` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/breakout-rooms` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/breakout-rooms`
- **AUTH**: W, U, H
- **REQUEST**: `{title*}` (1–100 chars)
- **RESPONSE**: `201` — `BreakoutRoom` (`{id, session_id, title, status, participant_count, participant_ids, created_at, closed_at}`)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_VALIDATION_FAILED`; `MEDIA_SESSION_ENDED`; `MEDIA_INVALID_STATE` (voice room); `MEDIA_MODERATION_DISABLED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Create a breakout room (an isolated SFU room). Event `breakout.created`.

#### POST /sessions/:sessionId/breakout-rooms/close-all

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/breakout-rooms/close-all` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/breakout-rooms/close-all` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/breakout-rooms/close-all`
- **AUTH**: W, U, H
- **REQUEST**: —
- **RESPONSE**: `200` — `{closed}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_MODERATION_DISABLED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Close every open room; members return to the main room (`disconnect {MEDIA_BREAKOUT_CLOSED}`). Events `breakout.closed`, `breakout.participant_left`.

#### POST /sessions/:sessionId/breakout-rooms/participants/:participantId/return

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/breakout-rooms/participants/:participantId/return` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/breakout-rooms/participants/:participantId/return` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/breakout-rooms/participants/:participantId/return`
- **AUTH**: W, U, H
- **REQUEST**: —
- **RESPONSE**: `200` — `null`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_STATE` (not in a breakout room); `MEDIA_MODERATION_DISABLED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Return a participant to the main room. Event `breakout.participant_left {returned: true}`.

#### GET /sessions/:sessionId/breakout-rooms/:roomId

- **METHOD**: `GET`
- **PATH**: `/sessions/:sessionId/breakout-rooms/:roomId` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/breakout-rooms/:roomId` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/breakout-rooms/:roomId`
- **AUTH**: R
- **REQUEST**: —
- **RESPONSE**: `200` — `BreakoutRoom` (`{id, session_id, title, status, participant_count, participant_ids, created_at, closed_at}`)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_BREAKOUT_NOT_FOUND`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: One breakout room with its member ids.

#### PATCH /sessions/:sessionId/breakout-rooms/:roomId

- **METHOD**: `PATCH`
- **PATH**: `/sessions/:sessionId/breakout-rooms/:roomId` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/breakout-rooms/:roomId` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/breakout-rooms/:roomId`
- **AUTH**: W, U, H
- **REQUEST**: `{title*}`
- **RESPONSE**: `200` — `BreakoutRoom` (`{id, session_id, title, status, participant_count, participant_ids, created_at, closed_at}`)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_BREAKOUT_NOT_FOUND`; `MEDIA_VALIDATION_FAILED`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Rename. Event `breakout.updated`.

#### POST /sessions/:sessionId/breakout-rooms/:roomId/close

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/breakout-rooms/:roomId/close` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/breakout-rooms/:roomId/close` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/breakout-rooms/:roomId/close`
- **AUTH**: W, U, H
- **REQUEST**: —
- **RESPONSE**: `200` — `BreakoutRoom` (`{id, session_id, title, status, participant_count, participant_ids, created_at, closed_at}`)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_BREAKOUT_NOT_FOUND`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Close a room; members return to the main room. Event `breakout.closed`.

#### DELETE /sessions/:sessionId/breakout-rooms/:roomId

- **METHOD**: `DELETE`
- **PATH**: `/sessions/:sessionId/breakout-rooms/:roomId` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/breakout-rooms/:roomId` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/breakout-rooms/:roomId`
- **AUTH**: W, U, H
- **REQUEST**: —
- **RESPONSE**: `200` — `null`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_BREAKOUT_NOT_FOUND`; `MEDIA_CONFLICT` (room still has members); `MEDIA_MODERATION_DISABLED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Delete an empty room. Event `breakout.deleted`.

#### POST /sessions/:sessionId/breakout-rooms/:roomId/participants/:participantId/move

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/breakout-rooms/:roomId/participants/:participantId/move` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/breakout-rooms/:roomId/participants/:participantId/move` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/breakout-rooms/:roomId/participants/:participantId/move`
- **AUTH**: W, U, H
- **REQUEST**: —
- **RESPONSE**: `200` — `null`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_BREAKOUT_NOT_FOUND`; `MEDIA_INVALID_STATE` (room closed / participant removed); `MEDIA_SESSION_ENDED`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Move a participant into a room. Its main-room sockets receive `disconnect {MEDIA_BREAKOUT_MOVED, reason: <roomId>}`; reconnect with `breakout_room_id`. Event `breakout.participant_joined`.

### 8.7 Attendance & speaker queue


#### GET /sessions/:sessionId/attendance

- **METHOD**: `GET`
- **PATH**: `/sessions/:sessionId/attendance` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/attendance` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/attendance`
- **AUTH**: R, U, H
- **REQUEST**: —
- **RESPONSE**: `200` — `{summary: AttendanceSummary[], total}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Per-participant attendance summary (first join, last leave, total time, rejoins).

#### GET /sessions/:sessionId/attendance/events

- **METHOD**: `GET`
- **PATH**: `/sessions/:sessionId/attendance/events` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/attendance/events` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/attendance/events`
- **AUTH**: R, U, H
- **REQUEST**: Query: `limit` (default 50, max 200), `offset`.
- **RESPONSE**: `200` — `{items: AttendanceRecord[], total, limit, offset, has_more}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Raw attendance events (joined, left, rejoined, kicked, timeout).

#### GET /sessions/:sessionId/speaker-queue

- **METHOD**: `GET`
- **PATH**: `/sessions/:sessionId/speaker-queue` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/speaker-queue` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/speaker-queue`
- **AUTH**: R
- **REQUEST**: —
- **RESPONSE**: `200` — `{session_id, entries: SpeakerQueueEntry[], total}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: The speaker queue (waiting + speaking) in order.

#### POST /sessions/:sessionId/speaker-queue

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/speaker-queue` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/speaker-queue` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/speaker-queue`
- **AUTH**: W, P (body participant)
- **REQUEST**: `{participant_id*, reason?}`
- **RESPONSE**: `201` — `SpeakerQueueEntry`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_PARTICIPANT_MISMATCH`; `MEDIA_PARTICIPANT_NOT_FOUND`; `MEDIA_INVALID_STATE` (not connected/admitted); `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Join the speaker queue (idempotent). Event `speaker_queue.updated`.

#### POST /sessions/:sessionId/speaker-queue/promote

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/speaker-queue/promote` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/speaker-queue/promote` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/speaker-queue/promote`
- **AUTH**: W, U, H
- **REQUEST**: `{entry_id?}`
- **RESPONSE**: `200` — `SpeakerQueueEntry`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INVALID_STATE` (queue empty); `MEDIA_SPEAKER_ENTRY_NOT_FOUND`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Promote the next (or a given) entry to speaking; the current speaker's turn ends. Events `speaker_queue.promoted`, `speaker_queue.done`, `speaker_queue.updated`.

#### POST /sessions/:sessionId/speaker-queue/entries/:entryId/end

- **METHOD**: `POST`
- **PATH**: `/sessions/:sessionId/speaker-queue/entries/:entryId/end` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/speaker-queue/entries/:entryId/end` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/speaker-queue/entries/:entryId/end`
- **AUTH**: W, U, H
- **REQUEST**: —
- **RESPONSE**: `200` — `null`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_SPEAKER_ENTRY_NOT_FOUND`; `MEDIA_INVALID_STATE`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: End a speaking turn (`done`). Event `speaker_queue.done`.

#### DELETE /sessions/:sessionId/speaker-queue/entries/:entryId

- **METHOD**: `DELETE`
- **PATH**: `/sessions/:sessionId/speaker-queue/entries/:entryId` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/speaker-queue/entries/:entryId` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/speaker-queue/entries/:entryId`
- **AUTH**: W, U, H
- **REQUEST**: —
- **RESPONSE**: `200` — `null`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_SPEAKER_ENTRY_NOT_FOUND`; `MEDIA_INVALID_STATE`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Remove an entry (`removed`). Event `speaker_queue.updated`.

#### PATCH /sessions/:sessionId/speaker-queue/entries/:entryId/priority

- **METHOD**: `PATCH`
- **PATH**: `/sessions/:sessionId/speaker-queue/entries/:entryId/priority` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/speaker-queue/entries/:entryId/priority` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/speaker-queue/entries/:entryId/priority`
- **AUTH**: W, U, H
- **REQUEST**: `{priority*}` (−100…100)
- **RESPONSE**: `200` — `null`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_SPEAKER_ENTRY_NOT_FOUND`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INVALID_STATE`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Set an entry's priority (higher first). Event `speaker_queue.updated`.

#### DELETE /sessions/:sessionId/speaker-queue/:participantId

- **METHOD**: `DELETE`
- **PATH**: `/sessions/:sessionId/speaker-queue/:participantId` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/sessions/:sessionId/speaker-queue/:participantId` · `https://api.superso.live/api/v1/projects/:projectId/media/sessions/:sessionId/speaker-queue/:participantId`
- **AUTH**: W, P or U+H
- **REQUEST**: —
- **RESPONSE**: `200` — `null`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_SPEAKER_ENTRY_NOT_FOUND`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Leave the speaker queue (self) or remove a participant (host). Event `speaker_queue.updated`.

### 8.8 Voice rooms


#### GET /voice-rooms

- **METHOD**: `GET`
- **PATH**: `/voice-rooms` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/voice-rooms` · `https://api.superso.live/api/v1/projects/:projectId/media/voice-rooms`
- **AUTH**: R
- **REQUEST**: Query: `limit` (default 50, max 200), `offset`. Filter: `status`.
- **RESPONSE**: `200` — `{items: Session[], total, limit, offset, has_more}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: List voice rooms.

#### POST /voice-rooms

- **METHOD**: `POST`
- **PATH**: `/voice-rooms` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/voice-rooms` · `https://api.superso.live/api/v1/projects/:projectId/media/voice-rooms`
- **AUTH**: W, U?
- **REQUEST**: `{title*, description?, visibility?, password?, room_type? (open|stage|moderated), allow_listeners_to_speak?, require_hand_raise?, max_participants?, waiting_room?, guest_allowed?, topic?, scheduled_at?, expires_at?, host_user_id?}`
- **RESPONSE**: `201` — `Session` (§3.1)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_DISABLED` (media or voice rooms disabled); `MEDIA_VALIDATION_FAILED` (title 1–200 chars, room_type open|stage|moderated, visibility/password rules); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Create a voice room (audio session, `voice_room=true`). The creator becomes voice host on first join.

#### GET /voice-rooms/:roomId

- **METHOD**: `GET`
- **PATH**: `/voice-rooms/:roomId` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/voice-rooms/:roomId` · `https://api.superso.live/api/v1/projects/:projectId/media/voice-rooms/:roomId`
- **AUTH**: R
- **REQUEST**: —
- **RESPONSE**: `200` — `Session` (§3.1)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Get a voice room (a video session id returns 404).

#### PATCH /voice-rooms/:roomId

- **METHOD**: `PATCH`
- **PATH**: `/voice-rooms/:roomId` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/voice-rooms/:roomId` · `https://api.superso.live/api/v1/projects/:projectId/media/voice-rooms/:roomId`
- **AUTH**: W, U, H
- **REQUEST**: `{title?, description?, topic?, room_type?, allow_listeners_to_speak?, require_hand_raise?, room_locked?}`
- **RESPONSE**: `200` — `Session` (§3.1)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_SESSION_ENDED`; `MEDIA_VALIDATION_FAILED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Partial update. Event `voice_room.updated`.

#### POST /voice-rooms/:roomId/start

- **METHOD**: `POST`
- **PATH**: `/voice-rooms/:roomId/start` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/voice-rooms/:roomId/start` · `https://api.superso.live/api/v1/projects/:projectId/media/voice-rooms/:roomId/start`
- **AUTH**: W (+ U, H when owned)
- **REQUEST**: —
- **RESPONSE**: `200` — `Session` (§3.1)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_NOT_HOST`; `MEDIA_DISABLED`; `MEDIA_SESSION_ENDED`; `MEDIA_INVALID_STATE`; `MEDIA_SESSION_LIMIT_REACHED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Start the voice room. Event `voice_room.started`.

#### POST /voice-rooms/:roomId/end

- **METHOD**: `POST`
- **PATH**: `/voice-rooms/:roomId/end` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/voice-rooms/:roomId/end` · `https://api.superso.live/api/v1/projects/:projectId/media/voice-rooms/:roomId/end`
- **AUTH**: W, U, H
- **REQUEST**: —
- **RESPONSE**: `200` — `Session` (§3.1)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: End the voice room. Event `session_ended`.

#### POST /voice-rooms/:roomId/transfer-host

- **METHOD**: `POST`
- **PATH**: `/voice-rooms/:roomId/transfer-host` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/voice-rooms/:roomId/transfer-host` · `https://api.superso.live/api/v1/projects/:projectId/media/voice-rooms/:roomId/transfer-host`
- **AUTH**: W, U, H (owner)
- **REQUEST**: `{participant_id*}`
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INVALID_REQUEST` (malformed JSON); `MEDIA_INSUFFICIENT_RANK` (actor is not the owner); `MEDIA_PARTICIPANT_NOT_FOUND`; `MEDIA_INVALID_STATE` (target not connected/removed); `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Transfer voice host to another participant. Event `voice.host_changed`.

#### POST /voice-rooms/:roomId/join

- **METHOD**: `POST`
- **PATH**: `/voice-rooms/:roomId/join` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/voice-rooms/:roomId/join` · `https://api.superso.live/api/v1/projects/:projectId/media/voice-rooms/:roomId/join`
- **AUTH**: W, U?
- **REQUEST**: Same as session join.
- **RESPONSE**: `200` — Same as session join.
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INVALID_REQUEST` (malformed JSON); Same as session join.; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Join a voice room (same admission gate as session join). Joiners of `stage`/`moderated` rooms are listeners.

#### GET /voice-rooms/:roomId/participants

- **METHOD**: `GET`
- **PATH**: `/voice-rooms/:roomId/participants` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/voice-rooms/:roomId/participants` · `https://api.superso.live/api/v1/projects/:projectId/media/voice-rooms/:roomId/participants`
- **AUTH**: R
- **REQUEST**: Query: `status` (waiting|ready|joined|left|kicked|banned), `publishers_only=true`, `is_publisher=true|false`, `voice_role`, `limit`, `offset`.
- **RESPONSE**: `200` — `{items: Participant[], total, limit, offset, has_more}`
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Voice room participants.

#### POST /voice-rooms/:roomId/participants/:participantId/raise-hand

- **METHOD**: `POST`
- **PATH**: `/voice-rooms/:roomId/participants/:participantId/raise-hand` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/voice-rooms/:roomId/participants/:participantId/raise-hand` · `https://api.superso.live/api/v1/projects/:projectId/media/voice-rooms/:roomId/participants/:participantId/raise-hand`
- **AUTH**: W, P
- **REQUEST**: —
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_STATE` (hand not raised / role unchanged / removed participant); `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Raise hand (listener asks to speak). Event `voice.hand_raised`.

#### POST /voice-rooms/:roomId/participants/:participantId/lower-hand

- **METHOD**: `POST`
- **PATH**: `/voice-rooms/:roomId/participants/:participantId/lower-hand` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/voice-rooms/:roomId/participants/:participantId/lower-hand` · `https://api.superso.live/api/v1/projects/:projectId/media/voice-rooms/:roomId/participants/:participantId/lower-hand`
- **AUTH**: W, P
- **REQUEST**: —
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_PARTICIPANT_MISMATCH` (no proof for this participant); `MEDIA_INVALID_STATE` (hand not raised / role unchanged / removed participant); `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Lower own hand. Event `voice.hand_lowered`.

#### POST /voice-rooms/:roomId/participants/:participantId/promote

- **METHOD**: `POST`
- **PATH**: `/voice-rooms/:roomId/participants/:participantId/promote` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/voice-rooms/:roomId/participants/:participantId/promote` · `https://api.superso.live/api/v1/projects/:projectId/media/voice-rooms/:roomId/participants/:participantId/promote`
- **AUTH**: W, U, H
- **REQUEST**: —
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INSUFFICIENT_RANK`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INVALID_STATE` (hand not raised / role unchanged / removed participant); `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Promote to speaker (may publish). Event `voice.speaker_promoted`.

#### POST /voice-rooms/:roomId/participants/:participantId/demote

- **METHOD**: `POST`
- **PATH**: `/voice-rooms/:roomId/participants/:participantId/demote` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/voice-rooms/:roomId/participants/:participantId/demote` · `https://api.superso.live/api/v1/projects/:projectId/media/voice-rooms/:roomId/participants/:participantId/demote`
- **AUTH**: W, U, H
- **REQUEST**: —
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INSUFFICIENT_RANK`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INVALID_STATE` (hand not raised / role unchanged / removed participant); `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Demote to listener (publisher sockets closed). Event `voice.speaker_removed`.

#### POST /voice-rooms/:roomId/participants/:participantId/mute

- **METHOD**: `POST`
- **PATH**: `/voice-rooms/:roomId/participants/:participantId/mute` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/voice-rooms/:roomId/participants/:participantId/mute` · `https://api.superso.live/api/v1/projects/:projectId/media/voice-rooms/:roomId/participants/:participantId/mute`
- **AUTH**: W, U, H
- **REQUEST**: —
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INSUFFICIENT_RANK`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INVALID_STATE` (hand not raised / role unchanged / removed participant); `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Mute a speaker. Event `voice.muted`.

#### POST /voice-rooms/:roomId/participants/:participantId/unmute

- **METHOD**: `POST`
- **PATH**: `/voice-rooms/:roomId/participants/:participantId/unmute` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/voice-rooms/:roomId/participants/:participantId/unmute` · `https://api.superso.live/api/v1/projects/:projectId/media/voice-rooms/:roomId/participants/:participantId/unmute`
- **AUTH**: W, U, H
- **REQUEST**: —
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INSUFFICIENT_RANK`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INVALID_STATE` (hand not raised / role unchanged / removed participant); `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Unmute a speaker. Event `voice.unmuted`.

#### POST /voice-rooms/:roomId/participants/:participantId/accept-hand

- **METHOD**: `POST`
- **PATH**: `/voice-rooms/:roomId/participants/:participantId/accept-hand` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/voice-rooms/:roomId/participants/:participantId/accept-hand` · `https://api.superso.live/api/v1/projects/:projectId/media/voice-rooms/:roomId/participants/:participantId/accept-hand`
- **AUTH**: W, U, H
- **REQUEST**: —
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INSUFFICIENT_RANK`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INVALID_STATE` (hand not raised / role unchanged / removed participant); `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Accept a raised hand (promote to speaker). Event `voice.speaker_promoted`.

#### POST /voice-rooms/:roomId/participants/:participantId/reject-hand

- **METHOD**: `POST`
- **PATH**: `/voice-rooms/:roomId/participants/:participantId/reject-hand` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/voice-rooms/:roomId/participants/:participantId/reject-hand` · `https://api.superso.live/api/v1/projects/:projectId/media/voice-rooms/:roomId/participants/:participantId/reject-hand`
- **AUTH**: W, U, H
- **REQUEST**: —
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INSUFFICIENT_RANK`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INVALID_STATE` (hand not raised / role unchanged / removed participant); `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Reject a raised hand. Event `voice.hand_lowered`.

#### POST /voice-rooms/:roomId/participants/:participantId/add-moderator

- **METHOD**: `POST`
- **PATH**: `/voice-rooms/:roomId/participants/:participantId/add-moderator` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/voice-rooms/:roomId/participants/:participantId/add-moderator` · `https://api.superso.live/api/v1/projects/:projectId/media/voice-rooms/:roomId/participants/:participantId/add-moderator`
- **AUTH**: W, U, H
- **REQUEST**: —
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INSUFFICIENT_RANK`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INVALID_STATE` (hand not raised / role unchanged / removed participant); `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Make a voice moderator (rank rules apply). Event `voice.moderator_added`.

#### POST /voice-rooms/:roomId/participants/:participantId/remove-moderator

- **METHOD**: `POST`
- **PATH**: `/voice-rooms/:roomId/participants/:participantId/remove-moderator` (Admin + SDK)
- **FULL URL**: `https://api.superso.live/v1/media/voice-rooms/:roomId/participants/:participantId/remove-moderator` · `https://api.superso.live/api/v1/projects/:projectId/media/voice-rooms/:roomId/participants/:participantId/remove-moderator`
- **AUTH**: W, U, H
- **REQUEST**: —
- **RESPONSE**: `200` — `Participant` (§3.2)
- **ERRORS**: SDK: API-key errors 401/403 (platform `extauth` codes); Admin: 401 (admin JWT) or `MEDIA_PROJECT_ACCESS_DENIED`; `MEDIA_SESSION_NOT_FOUND` (unknown id or another project's session); `MEDIA_PARTICIPANT_NOT_FOUND` (not a participant of this session); `MEDIA_UNAUTHORIZED` (SDK: end-user access token required); `MEDIA_NOT_HOST` (SDK: caller is not a privileged participant); `MEDIA_INSUFFICIENT_RANK`; `MEDIA_MODERATION_DISABLED`; `MEDIA_INVALID_STATE` (hand not raised / role unchanged / removed participant); `MEDIA_SESSION_ENDED`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: Remove voice moderator (back to speaker). Event `voice.moderator_removed`.

### 8.9 Signaling


#### GET /signal

- **METHOD**: `GET`
- **PATH**: `/signal` (SDK only)
- **FULL URL**: `wss://api.superso.live/v1/media/signal`
- **AUTH**: R (WebSocket)
- **REQUEST**: Query: `session_id*`, `role` (publisher|subscriber, default subscriber), `participant_token` (recommended) or `token` (end-user JWT, implicit join), `breakout_room_id?`, `display_name?`, `platform?`, `sdk_version?`, `app_version?`, `network_type?`.
- **RESPONSE**: `101 Switching Protocols`, then frames (§5).
- **ERRORS**: API-key errors 401/403 (platform `extauth` codes); `MEDIA_SESSION_NOT_FOUND`; `MEDIA_SESSION_ENDED`; `MEDIA_INVALID_STATE`; `MEDIA_DISABLED`; `MEDIA_KICKED`; `MEDIA_BANNED`; `MEDIA_NOT_ADMITTED`; `MEDIA_WAITING_ROOM_REQUIRED`; `MEDIA_IN_BREAKOUT`; `MEDIA_BREAKOUT_NOT_FOUND`; `MEDIA_PUBLISH_NOT_ALLOWED`; `MEDIA_SESSION_FULL`; `MEDIA_GUESTS_NOT_ALLOWED`; `MEDIA_ROOM_LOCKED`; `MEDIA_PARTICIPANT_MISMATCH`; `MEDIA_UNAUTHORIZED`; `MEDIA_INVALID_REQUEST`; `MEDIA_INTERNAL` (500, generic message)
- **PURPOSE**: WebRTC signaling WebSocket (one per role). See §5.

## 9. Realtime events

Subscribe to channel `media.<sessionId>` on the shared Realtime socket
(`wss://api.superso.live/v1/realtime?api_key=…&token=…`). Media channels are
project-scoped and receive-only (publishing to `media.*` is refused). The
dashboard receives the same events over Server-Sent Events (`GET /events`,
`GET /sessions/:sessionId/events`).

Every payload carries `session_id`. **Participant events** carry
`participant_id` and `participant` (public view, never email / IP /
user agent); moderation-driven events add `actor_id` (acting participant, or
`null` for dashboard/API-key/system actors), `actor_type` and `reason` when
one was given. The authoritative list is `service.AllEvents` (77 events);
both SDKs are tested against it.

| Event | Extra payload | Emitted when |
|---|---|---|
| `session_started` | `status, started_at` | session started |
| `session_updated` | `session` | PATCH session |
| `session_ended` | `status, ended_reason, ended_at` | end, cancel, auto-end |
| `session_archived` | `archived_at` | archive |
| `room_empty` | — | last participant left a live session |
| `host_left` | `host_left_at, timeout_sec` | last privileged participant disconnected |
| `host_returned` | `returned_at` | a privileged participant reconnected |
| `participant_joined` | participant, `rejoin` | first signaling connection |
| `participant_left` | participant, `duration_sec, reason` | leave recorded |
| `participant_reconnected` | participant, `reconnect_count` | rejoin after a recorded leave |
| `participant_kicked` / `participant_banned` | participant, actor | kick / ban |
| `participant_media_state_changed` | participant | media-state PATCH, track start/stop |
| `participant_speaking_changed` | `participant_id, is_speaking, audio_level, last_spoke_at` | SFU speaking detection |
| `participant_state_changed` | participant (+ `request_id, request_type`) | stage state changes |
| `participant_role_changed` | participant, `role` | assign-role |
| `participant_requested_stage`, `participant_cancelled_request` | participant, `request_id, request_type` | self-service |
| `participant_stage_approved`, `participant_stage_rejected`, `participant_invited_to_stage`, `participant_invite_accepted`, `participant_invite_declined`, `participant_removed_stage`, `participant_promoted`, `participant_demoted` | participant, actor | stage flow |
| `camera_requested`, `microphone_requested`, `screen_requested` | participant, `request_id, request_type` | permission requests |
| `camera_permission_granted\|revoked\|rejected`, `microphone_permission_granted\|revoked\|rejected`, `screen_permission_granted\|revoked\|rejected` | participant, actor | host decisions |
| `screen_share_started`, `screen_share_stopped` | participant | real screen track start/stop, revoke, stop-screen-share |
| `participant_muted`, `participant_unmuted` (`self: true` for self-unmute), `participant_force_muted`, `participant_force_mute_cleared`, `participant_video_hidden`, `participant_video_visible`, `participant_pinned`, `participant_unpinned`, `participant_spotlighted`, `participant_unspotlighted` | participant, actor | moderation |
| `voice_room.started`, `voice_room.updated` | `status, started_at` / `session` | voice room lifecycle |
| `voice.participant_joined`, `voice.hand_raised`, `voice.hand_lowered`, `voice.speaker_promoted`, `voice.speaker_removed`, `voice.muted`, `voice.unmuted`, `voice.moderator_added`, `voice.moderator_removed` | participant, `voice_role` | voice actions |
| `voice.host_changed` | participant, `new_host_participant_id` | transfer-host |
| `breakout.created`, `breakout.updated` | `room` | create / rename |
| `breakout.closed`, `breakout.deleted` | `room_id` | close / delete |
| `breakout.participant_joined` | `room_id, participant_id` | move |
| `breakout.participant_left` | `room_id?, participant_id, returned?` | return / room closed |
| `waiting.participant_joined` | participant, `entry` | newcomer queued |
| `waiting.admitted`, `waiting.rejected`, `waiting.banned` | participant, `entry_id, entry` | host decision |
| `attendance.joined` | `participant_id, event` | joined / rejoined |
| `attendance.left` | `participant_id, event, duration_sec` | left |
| `speaker_queue.updated` | `queue` | any queue change |
| `speaker_queue.promoted`, `speaker_queue.done` | `entry_id, participant_id` | turn start / end |

## 10. SDK usage

Both SDKs (`supersosdk` for JavaScript/TypeScript, `superso_flutter_sdk` for
Dart/Flutter) expose the same modules: `sessions`, `participants`,
`permissions`, `moderation`, `voiceRooms`, `breakoutRooms`, `waitingRoom`,
`speakerQueue`, `attendance`, `settings`, `analytics`/`usage`, `telemetry`,
`events` and the signaling connection. `join()` stores the participant token
and every participant-scoped call sends it automatically.

```ts
const superso = new Superso({ apiKey: 'pk_…', baseUrl: 'https://api.superso.live/v1' });
superso.setAccessToken(userAccessToken);                // optional (guests omit)

const { data: session } = await superso.media.sessions.create({ title: 'Standup' });
await superso.media.sessions.start(session.id);
const { data: joined } = await superso.media.sessions.join(session.id);

if (joined.admission === 'waiting') {
  superso.media.events.onAdmitted(session.id, () => connect());
} else {
  connect();
}

superso.media.events.onParticipantJoined(session.id, (e) => console.log(e.participant.display_name));
```

```dart
final joined = await superso.media.sessions.join(sessionId);
superso.media.events
    .on(sessionId, MediaParticipantEvents.joined)
    .listen((e) => print(e.data));
await superso.media.permissions.requestCamera(sessionId, joined.data!.participant.id);
```

Handle `disconnect` codes from the signaling socket: `MEDIA_BREAKOUT_MOVED`
→ reconnect with the room id in `reason`; `MEDIA_BREAKOUT_CLOSED` →
reconnect to the main room; `MEDIA_KICKED` / `MEDIA_BANNED` /
`MEDIA_SESSION_ENDED` / `MEDIA_LEFT` / `MEDIA_SUPERSEDED` → do not reconnect;
`MEDIA_PUBLISH_REVOKED` → keep the subscriber, close the publisher;
`MEDIA_CONNECTION_TIMEOUT` → reconnect.

## 11. Configuration

Server `.env` (SFU transport; all optional):

| Variable | Meaning |
|---|---|
| `MEDIA_PUBLIC_IPS` | comma-separated public IPs advertised as ICE host candidates when the server runs behind 1:1 NAT (cloud VMs, containers) |
| `MEDIA_UDP_PORT_MIN`, `MEDIA_UDP_PORT_MAX` | UDP port range for ICE/media (set both); open it in the firewall |
| `MEDIA_ICE_INCLUDE_LOOPBACK` | `true` to gather 127.0.0.1 candidates — single-host development only |

Invalid values stop the server at startup. Participant tokens are signed with
a key derived from `JWT_SECRET`. Per-project behaviour is configured through
Settings (§3.5).

## 12. Limits & guarantees

- **Single instance per session.** SFU rooms live in the memory of the
  process that serves them; run Media on one instance, or route every
  request and socket of a session to the same instance. On startup the
  server marks stale `joined` participants `left` and closes open tracks.
- **No simulcast / no transcoding.** One encoding per track is forwarded as
  is; `media_constraints` are client-side hints.
- **Capacity** is enforced per process at connect time with atomic seat
  reservations.
- **Bans and kicks** are permanent for the session (no expiry).
- **Recording, chat, whiteboard, reactions, polls, invitations/share links
  and webhooks are not part of the Media Engine.**

## Server-side recording

| Endpoint | Who | Effect |
|---|---|---|
| `POST /v1/media/sessions/:sessionId/recording/start` | host or trusted server | Starts capturing the main room |
| `POST /v1/media/sessions/:sessionId/recording/stop` | host or trusted server | Stores the tracks and returns the composite job |
| `GET /v1/media/sessions/:sessionId/recording` | read key | `{ "recording": bool }` |

- **Consent is per participant.** Only participants whose own consent is `granted`
  are captured, including ones who grant it during the recording. Withdrawing
  consent discards that participant's tracks. Muted or server-blocked media is not
  captured. A session-level consent record does not count for capture.
- Clients receive `recording.started` and `recording.stopped`; show participants
  that they are being recorded.
- Refused for end-to-end encrypted sessions, without recording storage, or without
  FFmpeg on the API host. Breakout rooms are not captured.
- Stops by itself when the session ends, or after 4 hours. A server shutdown
  ends live sessions and waits for their recordings to be stored.
- A track silent for more than about 10 seconds (mute, paused camera) continues
  in a new segment; each camera or screen keeps one tile. At most 32 tracks are
  captured at once and 128 segments per recording.
- The worker composites up to 9 video tracks in a grid and mixes all audio.
- Capture runs on the API instance that hosts the room and is held in memory until
  stopped: a restart of that instance loses the recording in progress. Each track
  uses one FFmpeg process and local disk. If storing the tracks fails, the files
  stay in the temporary directory named in the error log.

## Processing jobs

`job_type` is `record_composite`, `transcode` or `package_hls`. Creating or
cancelling a job needs a session host or a trusted server key. `source_ref` may be
set only by a trusted server key or the dashboard, and is shown only to them and
to session hosts. A job without a source is for your own worker
(`/worker/claim`); the platform worker fails it.

- `{"type":"storage","file_id":"..."}` a file of the project in the Storage Engine
- `{"type":"tracks","tracks":[...]}` captured tracks (created by `recording/stop`)
- `{"type":"local_file","path":"..."}` an operator-placed file under `MEDIA_WORKER_SOURCE_ROOT`

Playlists and concat lists are refused as sources. The worker writes output only
through the Storage Engine; a job that cannot be stored fails.

## Recording playback

Recordings are played through a viewer lease issued with `job_id`. Only the
project owner, a trusted server key or a current participant of the session may
obtain one. A lease that names a participant (always so for member-issued leases)
stops serving once that participant leaves or is removed; a server granting later
playback omits `participant_id`.

- `GET /v1/media/leases/:leaseToken/stream` returns the HLS manifest. The SDKs
  build this URL with `playbackUrl(leaseToken)`.
- `GET /v1/media/leases/:leaseToken/segments/:fileId` serves each segment. The
  manifest links to it, so players need no SDK call. The lease is checked on every
  request; renew it during playback.

Recordings need an `s3` (planned primary: Contabo Object Storage) or `local`
storage provider configured for the project. A project with only a Cloudinary
provider cannot record; its jobs fail.

## AI jobs

`POST .../ai-jobs` records a job; `POST .../ai-jobs/:jobId/process` with
`{"transcript":"..."}` runs `summary`, `sentiment` or `moderation` through the
project's AI Gateway provider, limits and usage accounting. The transcript is not
stored. `transcription` cannot be processed: no speech-to-text is available.
Reading AI jobs and their results needs a session host or a trusted server key.

## Telephony and ingest limits

- Carrier (Africa's Talking) calls are placed only for projects listed in
  `MEDIA_SIP_CARRIER_PROJECTS`, at most 5 per session and 30 per project in any
  hour. With
  `AFRICAS_TALKING_SANDBOX=true` only the `sandbox` account is used.
- SIP legs carry signalling state only. No audio is bridged between a phone call
  and the room, and hanging up does not end the carrier's call.
- RTMP sources track publish state from the ingest server's webhook. No media is
  bridged into the room.

## Operator settings

All are off unless set.

| Variable | Effect |
|---|---|
| `MEDIA_WORKER_SOURCE_ROOT` | `local_file` job sources must be inside `<root>/<project id>/`. Without it they are refused. |
| `STORAGE_LOCAL_ROOT` | Enables the `local` storage provider, confined to this directory. Set it for both the API and the worker. |
| `STORAGE_S3_ALLOW_PRIVATE_ENDPOINTS` | `true` lets a project's S3 endpoint resolve to a private or loopback address. |
| `AI_ALLOW_PRIVATE_ENDPOINTS` | `true` lets a project's AI `base_url` (for example Ollama) resolve to a private or loopback address. |
| `MEDIA_SIP_CARRIER_PROJECTS` | Comma-separated project IDs allowed to place carrier calls. |
