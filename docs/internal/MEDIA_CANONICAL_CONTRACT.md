# Superso Media Engine — Canonical Contract (v0.4.0)

Status: **FROZEN for implementation.** Every layer (backend, JS SDK, Flutter SDK,
frontend, docs) implements exactly this contract. Changes require the Manager to
update this file first.

Baseline: `docs/MEDIA_ENGINE_CURRENT_STATE.md` (forensic audit). This contract
removes the duplicate/insecure surfaces that audit found and closes its gaps.

---

## 1. Platform boundaries

Media REUSES, never re-implements: Auth end-user JWT (`extauth`), admin JWT
(`middleware.JWTProtected`), project ownership (`project/repository.FindByID`),
API keys (`extauth.APIKeyMiddleware`, scopes `read` < `write` < `delete`),
PostgreSQL via `internal/database`, Realtime Hub (`realtime/engine.Hub`).
Media owns: its tables, migrations, services, handlers, the Pion SFU, and the
signaling WebSocket.

Deployment note (truthful): SFU rooms live in process memory. A session's media
must be served by one backend instance.

## 2. Identity

| Actor | Credential | Resolves to |
|---|---|---|
| Dashboard admin | `Authorization: Bearer <admin JWT>` on `/api/v1/projects/:projectId/media/*` | admin_id; **must own :projectId** (403 otherwise) |
| App (API key) | `x-api-key` / `?api_key=` | project_id |
| End user | `Authorization: Bearer <end-user JWT>` (REST) or `?token=` (WebSocket) | user_id, must be scoped to the key's project |
| Participant | `X-Media-Participant-Token: <token>` (REST) or `?participant_token=` (WebSocket) | participant_id + session_id + project_id |

**Participant token**: HMAC-SHA256 signed, issued by `POST /sessions/:sessionId/join`
(and echoed in the signaling `ready` frame). Payload `{pid, sid, prj, iat, exp}`,
TTL 24h. It is the only way a guest can prove who they are, and lets any client
resume the same participant row (reconnect, second publisher/subscriber socket).

**Participant proof (P)**: a request acting *as* participant `:participantId`
must present either a participant token for that participant, or an end-user
JWT whose user_id equals that participant's user_id. Otherwise
`403 MEDIA_PARTICIPANT_MISMATCH`.

**Privileged participant (H)** — single definition, used by middleware, lifecycle
host counting, and moderation rank:

| Rank | Condition |
|---|---|
| 100 owner | `session.host_participant_id == p.id` or `classroom_role = owner` or `voice_role = host` |
| 80 teacher | `classroom_role IN (teacher, co_host)` |
| 60 assistant | `classroom_role = assistant_teacher` |
| 40 moderator | `classroom_role = moderator` or `voice_role = moderator` or `role = moderator` |
| 0 participant | anyone else |

Rules: a privileged actor may only moderate targets of **strictly lower rank**
(owner may moderate anyone but themselves via kick/ban/demote). `assign-role`
may only grant a role of rank strictly lower than the actor's own (owner may
grant up to teacher). A kicked/banned participant has no privileges.

## 3. Tenant isolation (enforced in 3 layers)

1. **Route scope middleware** — every route containing `:sessionId`/`:roomId`
   (voice room) loads the session and requires `session.project_id == caller
   project` → else `404 MEDIA_SESSION_NOT_FOUND` (404, not 403: no existence
   oracle). `:participantId` must belong to that session → else
   `404 MEDIA_PARTICIPANT_NOT_FOUND`. Breakout `:roomId`, waiting `:entryId`,
   speaker-queue `:entryId` must belong to that session → `404 MEDIA_*_NOT_FOUND`.
2. **Service layer** — every mutating service method re-checks
   participant/session/project membership (defense in depth; admin and SDK call
   the same method).
3. **Database** — composite foreign keys `(session_id, project_id) →
   live_sessions(id, project_id)` on every session-owned table; project_id is
   always taken from the session row, never from the client.

Realtime: `media.<sessionId>` channels are project-scoped by the Hub and are
**server-publish-only** (clients get `403` publishing to `media.*`).

## 4. Session lifecycle

`scheduled → waiting → live → ended → archived`; `scheduled|waiting → cancelled`.
Purge (admin only) hard-deletes `ended|cancelled|archived` sessions.
Terminal transitions go through one function with a SQL-guarded UPDATE.
End/cancel/purge **closes every signaling socket** of the session
(`session_ended` frame, then close).

Auto-end: room empty → `room_empty`; no privileged participant connected for
`host_leave_timeout_sec` → `host_leave_timeout`; `max_session_duration_sec`
exceeded (project setting, 0 = unlimited) → `max_duration`.

## 5. Participant lifecycle

`POST /sessions/:sessionId/join` (W, U optional) is the single admission gate:

1. session must be `live` or `waiting`; project media `enabled`; `webrtc_enabled`.
2. authenticated user: reuse their row (unique per session+user). Guest: new row
   unless a valid `participant_token` for this session is supplied (resume).
3. refused with: `MEDIA_SESSION_ENDED`, `MEDIA_KICKED` (status kicked),
   `MEDIA_BANNED` (banned row or active waiting-room ban for this user),
   `MEDIA_GUESTS_NOT_ALLOWED` (guest when `guest_allowed=false`),
   `MEDIA_ROOM_LOCKED` (non-privileged when `room_locked`),
   `MEDIA_INVALID_PASSWORD` / `MEDIA_FORBIDDEN` (§14 access control).
   Capacity (`MEDIA_SESSION_FULL`) is enforced when the participant opens its
   signaling connection (§6): a seat is reserved atomically per session, so
   concurrent connects cannot exceed min(session.max_participants,
   settings.max_participants_per_session); privileged participants are exempt.
4. waiting room (`session.waiting_room=true`) and caller not privileged and not
   already admitted → row status `waiting`, waiting-room entry created
   (idempotent), response `admission: "waiting"`. Admit → status `ready`,
   event `waiting.admitted`. Reject → `rejected` status on entry, row `left`.
   Ban → row `banned` (sticky: the same user can never rejoin the session).
5. otherwise row status `ready`, `admission: "admitted"`.

Response: `{participant, participant_token, admission, waiting_entry?,
ice_servers, media_constraints}`.

Participant `status`: `waiting | ready | joined | left | kicked | banned`.
`joined` = at least one live signaling connection. Leave is recorded when the
**last** connection of that participant closes.

## 6. Signaling (`GET /v1/media/signal`, WebSocket, R key)

Query: `session_id`, `role=publisher|subscriber`, `participant_token`
(recommended), `token` (end-user JWT, optional), `breakout_room_id` (optional),
plus metadata `network_type, sdk_version, app_version, platform, display_name`.

Without `participant_token` the server performs an implicit `join` with the same
rules (so existing clients keep working), except that a waiting-room session
refuses with `MEDIA_WAITING_ROOM_REQUIRED`.

Refusals (HTTP before upgrade): same codes as join, plus
`MEDIA_PUBLISH_NOT_ALLOWED`, `MEDIA_IN_BREAKOUT` (assigned to a breakout room but
connecting to main or another room), `MEDIA_NOT_ADMITTED`.

Publish policy (role=publisher):
- voice room: `voice_role IN (host, moderator, speaker)`
- `session_mode = webinar`: privileged or `publish_permission`
- otherwise (conference/classroom/voice-less default): allowed.
Capacity: publishers ≤ min(session.max_publishers, settings.max_publishers_per_session).

Frames client→server: `offer`, `answer`, `ice_candidate`, `ping`,
`track_info {track_id, source: camera|microphone|screen}`.
Frames server→client: `ready {role, participant_id, participant_token,
ice_servers, media_constraints}`, `offer`, `answer`, `ice_candidate`, `pong`,
`error {code, error}`, `disconnect {code, reason}` (sent before a server-initiated
close: `MEDIA_KICKED`, `MEDIA_BANNED`, `MEDIA_SESSION_ENDED`,
`MEDIA_BREAKOUT_MOVED`, `MEDIA_BREAKOUT_CLOSED`, `MEDIA_PUBLISH_REVOKED`,
`MEDIA_CONNECTION_TIMEOUT`).

SFU guarantees:
- own tracks are never forwarded back to the same participant;
- publisher leave removes its tracks from every subscriber (renegotiation);
- server media policy is enforced on the RTP path: audio packets are dropped
  while `force_muted OR is_muted OR NOT microphone_permission`; `camera`-labelled
  (or unlabelled) video dropped while `NOT camera_permission OR video_hidden`;
  `screen`-labelled video dropped while `NOT screen_permission` (privileged
  participants always have screen permission); voice rooms never forward video;
- NACK/RTCP reports/TWCC interceptors are registered (publisher congestion
  control works; retransmission from SFU buffer);
- simulcast is **not supported** (single-layer forwarding); SDKs must not enable
  multiple encodings;
- every track is persisted in `live_tracks` at start (id, kind, source, codec,
  ssrc, rid, mid) and closed at end with packets/bytes counts.
- `media_constraints` (resolution, fps, max bitrates, noise suppression, echo
  cancellation) are **client hints** from project settings; SDKs apply them to
  capture/encodings; the server does not transcode.

Server-side idle timeout: `connection_timeout_sec` (min 15s) without any frame →
`MEDIA_CONNECTION_TIMEOUT`. SDKs ping every 15s.

## 7. Media state

`PATCH /v1/media/sessions/:sessionId/participants/:participantId/media-state` (W, P)
body `{camera_enabled?, microphone_enabled?, screen_share_active?}`.
Enabling a source forbidden by server policy → `403 MEDIA_FORBIDDEN`
(`microphone` while force-muted, or muted with `can_unmute=false`, etc).
Enabling the microphone while `is_muted` and allowed clears `is_muted`
(self-unmute). Persists `*_enabled` and sticky `had_*`; event
`participant_media_state_changed`. The SFU also sets
`screen_share_active`/`had_*` from real labelled track start/stop.

## 8. Error contract

Envelope unchanged: `{"success": false, "error": {"code", "message"}}`.
500s never carry internal detail (`MEDIA_INTERNAL`, generic message; detail logged).

| Code | HTTP |
|---|---|
| MEDIA_INVALID_REQUEST | 400 |
| MEDIA_VALIDATION_FAILED | 422 |
| MEDIA_UNAUTHORIZED | 401 |
| MEDIA_FORBIDDEN | 403 |
| MEDIA_PROJECT_ACCESS_DENIED | 403 (admin not owner of project) |
| MEDIA_NOT_HOST | 403 |
| MEDIA_INSUFFICIENT_RANK | 403 |
| MEDIA_PARTICIPANT_MISMATCH | 403 |
| MEDIA_DISABLED | 403 |
| MEDIA_MODERATION_DISABLED | 403 |
| MEDIA_GUESTS_NOT_ALLOWED | 403 |
| MEDIA_ROOM_LOCKED | 403 |
| MEDIA_KICKED | 403 |
| MEDIA_BANNED | 403 |
| MEDIA_PUBLISH_NOT_ALLOWED | 403 |
| MEDIA_WAITING_ROOM_REQUIRED | 403 |
| MEDIA_NOT_ADMITTED | 403 |
| MEDIA_INVALID_PASSWORD | 403 (password-protected session: missing/wrong `password`) |
| MEDIA_IN_BREAKOUT | 409 |
| MEDIA_SESSION_NOT_FOUND | 404 |
| MEDIA_PARTICIPANT_NOT_FOUND | 404 |
| MEDIA_BREAKOUT_NOT_FOUND | 404 |
| MEDIA_WAITING_ENTRY_NOT_FOUND | 404 |
| MEDIA_SPEAKER_ENTRY_NOT_FOUND | 404 |
| MEDIA_REQUEST_NOT_FOUND | 404 |
| MEDIA_NOT_FOUND | 404 |
| MEDIA_SESSION_ENDED | 409 |
| MEDIA_INVALID_STATE | 409 |
| MEDIA_CONFLICT | 409 |
| MEDIA_SESSION_FULL | 409 |
| MEDIA_SESSION_LIMIT_REACHED | 409 |
| MEDIA_INTERNAL | 500 |

## 9. Endpoint contract

Legend: R/W/D = API key scope read/write/delete · U = end-user JWT required ·
U? = optional · H = privileged participant of the session (rank rules §2) ·
P = participant proof (§2). Every `:sessionId` route is tenant-scoped (§3).
SDK base: `https://api.superso.live/v1/media`. Admin base:
`https://api.superso.live/api/v1/projects/:projectId/media` (admin JWT + project owner;
admin acts with owner rank, actor_type `admin`).

### 9.1 SDK router

| Method | Path | Auth |
|---|---|---|
| GET | /overview | R |
| GET | /usage | R |
| GET | /settings | R |
| PUT | /settings | D |
| GET | /sessions | R |
| POST | /sessions | W, U? (body may carry `host_user_id`) |
| GET | /sessions/by-join-token | R |
| GET | /sessions/:sessionId | R |
| POST | /sessions/:sessionId/start | W (+ owner/privileged U when the session has an owner) |
| POST | /sessions/:sessionId/end | W, U, H |
| DELETE | /sessions/:sessionId | W, U, H |
| POST | /sessions/:sessionId/join | W, U? |
| GET | /sessions/:sessionId/participants | R |
| GET | /sessions/:sessionId/speakers | R |
| GET | /sessions/:sessionId/timeline | R |
| GET | /sessions/:sessionId/tracks | R |
| GET | /sessions/:sessionId/permission-requests | R, U, H |
| GET | /sessions/:sessionId/permission-audit | R, U, H |
| PATCH | /sessions/:sessionId/participants/:participantId/media-state | W, P |
| POST | …/participants/:participantId/{request-stage, cancel-stage-request, accept-stage-invite, decline-stage-invite, request-camera, request-microphone, request-screen, cancel-request, stop-screen-share} | W, P |
| POST | …/participants/:participantId/{approve,reject,revoke}-{camera,microphone,screen} | W, U, H |
| POST | …/participants/:participantId/{mute, unmute, force-mute, clear-force-mute, hide-video, show-video, pin, unpin, spotlight, unspotlight} | W, U, H |
| POST | …/participants/:participantId/{approve-stage, reject-stage, invite-to-stage, remove-from-stage, promote, demote, assign-role, kick, ban} | W, U, H |
| GET | /participants | R |
| GET | /participants/:participantId | R |
| PATCH | /participants/:participantId/telemetry | W, P |
| GET | /voice-rooms | R |
| POST | /voice-rooms | W, U? |
| GET | /voice-rooms/:roomId | R |
| PATCH | /voice-rooms/:roomId | W, U, H |
| POST | /voice-rooms/:roomId/start | W (as session start) |
| POST | /voice-rooms/:roomId/end | W, U, H |
| POST | /voice-rooms/:roomId/transfer-host | W, U, H(owner) |
| GET | /voice-rooms/:roomId/participants | R |
| POST | /voice-rooms/:roomId/participants/:participantId/{raise-hand, lower-hand} | W, P |
| POST | /voice-rooms/:roomId/participants/:participantId/{promote, demote, mute, unmute, accept-hand, reject-hand, add-moderator, remove-moderator} | W, U, H |
| GET | /sessions/:sessionId/breakout-rooms | R |
| GET | /sessions/:sessionId/breakout-rooms/:roomId | R |
| POST | /sessions/:sessionId/breakout-rooms | W, U, H |
| POST | /sessions/:sessionId/breakout-rooms/close-all | W, U, H |
| PATCH | /sessions/:sessionId/breakout-rooms/:roomId | W, U, H |
| POST | /sessions/:sessionId/breakout-rooms/:roomId/close | W, U, H |
| DELETE | /sessions/:sessionId/breakout-rooms/:roomId | W, U, H |
| POST | /sessions/:sessionId/breakout-rooms/:roomId/participants/:participantId/move | W, U, H |
| POST | /sessions/:sessionId/breakout-rooms/participants/:participantId/return | W, U, H |
| GET | /sessions/:sessionId/waiting-room/queue | R, U, H |
| GET | /sessions/:sessionId/waiting-room/:entryId | R, (P for the entry's participant, or U+H) |
| POST | /sessions/:sessionId/waiting-room/admit-all | W, U, H |
| POST | /sessions/:sessionId/waiting-room/:entryId/{admit, reject, ban} | W, U, H |
| GET | /sessions/:sessionId/attendance | R, U, H |
| GET | /sessions/:sessionId/attendance/events | R, U, H |
| GET | /sessions/:sessionId/speaker-queue | R |
| POST | /sessions/:sessionId/speaker-queue | W, P (body `participant_id`) |
| DELETE | /sessions/:sessionId/speaker-queue/:participantId | W, (P or U+H) |
| POST | /sessions/:sessionId/speaker-queue/promote | W, U, H |
| POST | /sessions/:sessionId/speaker-queue/entries/:entryId/end | W, U, H |
| DELETE | /sessions/:sessionId/speaker-queue/entries/:entryId | W, U, H |
| PATCH | /sessions/:sessionId/speaker-queue/entries/:entryId/priority | W, U, H |
| GET (WS) | /signal | R |

Removed (duplicates of the canonical routes above): SDK `raise-hand`/`lower-hand`
on sessions (→ `request-stage`/`cancel-stage-request`), `request-screen-share`
(→ `request-screen`), `POST /sessions/:id/waiting-room` enqueue (→ `join`).

### 9.2 Admin router

Same resource paths and semantics as the SDK for: overview, usage, settings
(GET/PUT), sessions (list/create/get/start/end/delete), purge
(`DELETE /sessions/:id/purge`), archive, participants (session list, project
list, detail), speakers, timeline, tracks, permission-requests,
permission-audit, the full host-moderation set of §9.1 (as admin), voice rooms
(full set incl. update/transfer-host/moderation), breakout rooms (full set incl.
list/get/return), waiting room (`GET /sessions/:id/waiting-room/queue`, `GET /sessions/:id/waiting-room/:entryId`,
`admit-all`, `/sessions/:id/waiting-room/:entryId/{admit,reject,ban}`),
attendance (+events), speaker queue (full set), audit (`GET /audit`), dashboard
live feed (`GET /events`, `GET /sessions/:id/events`, §14). The participant
self-service routes are registered on the admin router too (the admin acts with
owner rank on behalf of the participant). The authoritative list of every
registered route is `docs/internal/media-routes.txt` (enforced by the Go suite).

Removed from admin: all 13 Stage-Management-v007 routes (`approve-stage` with
body on session, `promote-to-publisher`, `demote-to-viewer`, `allow-screen-share`,
`reject-screen-share`, `revoke-screen-share`, `grant/revoke-camera-permission`,
`grant/revoke-microphone-permission`, `invite-to-stage` duplicate, `stage-requests`),
all 18 session-scoped body-based Permission-Engine action routes, the
`/waiting-room/:entryId/*` routes (moved under the session), `approve-screen-share`.

## 10. Realtime events (channel `media.<sessionId>`)

Every payload contains `session_id`. Participant events contain
`participant_id` and `participant` (public view: no ip_address, user_agent,
email). Moderation events add `actor_id` (participant id, or null for admin) and
`reason` when supplied.

Session: `session_started, session_ended{ended_reason}, session_archived,
room_empty, host_left{host_left_at, timeout_sec}, host_returned`.
Participants: `participant_joined, participant_left{duration_sec},
participant_reconnected, participant_kicked, participant_banned,
participant_media_state_changed, participant_state_changed,
participant_role_changed{role}`.
Permissions: `participant_requested_stage, participant_cancelled_request,
participant_stage_approved, participant_stage_rejected, participant_invited_to_stage,
participant_invite_accepted, participant_invite_declined, participant_removed_stage,
participant_promoted, participant_demoted, camera_requested, microphone_requested,
screen_requested, camera_permission_{granted,revoked,rejected},
microphone_permission_{granted,revoked,rejected},
screen_permission_{granted,revoked,rejected}, screen_share_started,
screen_share_stopped, participant_muted, participant_unmuted,
participant_force_muted, participant_force_mute_cleared,
participant_video_hidden, participant_video_visible, participant_pinned,
participant_unpinned, participant_spotlighted, participant_unspotlighted`.
Voice: `voice_room.started, voice_room.updated, voice.participant_joined,
voice.hand_raised, voice.hand_lowered, voice.speaker_promoted,
voice.speaker_removed, voice.muted, voice.unmuted, voice.host_changed,
voice.moderator_added, voice.moderator_removed`.
Breakout: `breakout.created, breakout.updated, breakout.closed,
breakout.deleted, breakout.participant_joined{room_id},
breakout.participant_left{room_id}`.
Waiting: `waiting.participant_joined, waiting.admitted, waiting.rejected,
waiting.banned`.
Attendance/speaker queue: `attendance.joined, attendance.left,
speaker_queue.updated{queue}, speaker_queue.promoted, speaker_queue.done`.

Removed: all `stage.*` (v007 engine), `publisher_joined`, `subscriber_joined`,
`permissions_updated`, `participant_permission_updated`, `classroom.*`
(renamed to `attendance.*` / `speaker_queue.*` / `participant_role_changed` /
`participant_force_muted*`).

## 11. Audit

Every mutating Media operation (session lifecycle, join admission refusals are
not audited, moderation, waiting room, breakout, speaker queue, settings,
voice room) writes one `live_logs` row: `event_type`, `actor_type`
(`admin|participant|system|api_key`), `actor_id`, `participant_id`,
`session_id`, `result`, `message`, `metadata`. Respects `settings.audit_enabled`.
`permission_audit_log` keeps before/after permission snapshots.

## 12. Settings — enforced semantics

`enabled` (create/start/join refused `MEDIA_DISABLED`), `max_sessions` (concurrent
live sessions on start; 0=∞), `max_publishers_per_session`,
`max_participants_per_session`, `max_session_duration_sec`,
`connection_timeout_sec`, `voice_rooms_enabled`, `webrtc_enabled`, STUN/TURN,
`max_video_bitrate_kbps`/`max_audio_bitrate_kbps`/`default_resolution`/`default_fps`/
`noise_suppression`/`echo_cancellation` (client hints, §6), `waiting_room_default`
and `screen_share_default` (applied when a create request omits the field),
`moderation_enabled` (false → SDK host-moderation routes `MEDIA_MODERATION_DISABLED`;
admin unaffected), `analytics_enabled` (false → telemetry push accepted but not
stored, 202), `audit_enabled`.
Removed (never implemented): `simulcast_enabled`, `adaptive_bitrate_enabled`.

## 13. Schema changes (migration 014)

Drop orphaned: `session_invitations`, `session_links`; columns
`live_sessions.{chat_enabled, whiteboard_enabled, reactions_enabled, polls_enabled}`,
`live_participants.{hand_raise_priority, hand_raise_emoji, hand_raise_question_type}`,
`media_settings.{simulcast_enabled, adaptive_bitrate_enabled}`.
Add: `UNIQUE live_sessions(id, project_id)`; backfill + composite FKs for
`live_participants, live_tracks, live_session_events, permission_requests,
breakout_rooms, breakout_room_participants, waiting_room_queue,
attendance_records, speaker_queue_entries`; partial unique
`live_participants(session_id, user_id) WHERE user_id IS NOT NULL`
(after de-duplication); CHECK constraints on participant `status`,
`live_sessions.status`, waiting/breakout/speaker statuses; `live_tracks`
packet/byte columns already exist.

---

## 14. Implementation addendum (frozen with the backend, v0.4.0)

Source of truth for routes and middleware order: `backend/internal/modules/media/api/routes.go`
(one `register()` declares every route for both routers). Additions beyond §9:

- `PATCH /sessions/:sessionId` (W,U,H) — partial session update (title, description, topic,
  room_locked, waiting_room, guest_allowed, screen_share_enabled, allow_self_unmute,
  max_publishers, max_participants, host_leave_timeout_sec). Event `session_updated`.
- `GET /sessions/:sessionId/participants/:participantId` (R).
- `POST /sessions/:sessionId/participants/:participantId/leave` (W,P) — immediate leave.
- `POST /voice-rooms/:roomId/join` (W,U?) — same as session join.
- `POST /sessions/:sessionId/breakout-rooms/participants/:participantId/return` (W,U,H).

### Response envelopes

`{"success": true, "message": "...", "data": ...}`. Paginated lists (`GET /sessions`,
`/voice-rooms`, `/participants`, `/sessions/:id/participants`, `/voice-rooms/:id/participants`,
`/timeline`, `/tracks`, `/permission-audit`, `/attendance/events`, admin `/audit`) return
`data = {items, total, limit, offset, has_more}` (query `limit`, `offset`). Other collections:
`speakers` → `{speakers, count}`; waiting queue → `{entries, total}` (each entry embeds
`participant`); breakout rooms → `{rooms, total}` (each room has `participant_ids`);
speaker queue → `{session_id, entries, total}`; attendance → `{summary, total}`;
permission requests → `{requests, total}`; usage → `{usage, days}`;
by-join-token → `{session, valid}`; participant detail → `{participant, tracks}`;
self-service actions → `{participant, request?}`; moderation/voice actions → participant;
admit-all → `{admitted}`; close-all → `{closed}`.

Join response: `{participant, participant_token, participant_token_expires_at,
admission: "admitted"|"waiting", waiting_entry?, breakout_room_id?, ice_servers,
media_constraints, signal_path: "/v1/media/signal"}`.

Participant object: see `dto.ParticipantResponse` (new fields: `is_host`, `classroom_role`,
`voice_role`, `force_muted`, `is_speaking`, `audio_level`, `can_unmute`; `email`,
`ip_address`, `user_agent` are Admin-only).

Session object: `dto.SessionResponse` (`join_token` only for the dashboard, the session
owner and privileged participants; removed: reactions_enabled, polls_enabled,
classroom_mode, stage_locked, speaker_timer_seconds, spatial_audio_enabled).

Settings object: `model.MediaSettings` (removed: simulcast_enabled, adaptive_bitrate_enabled).

### Events added to §10

`session_updated{session}`, `participant_speaking_changed{participant_id, is_speaking,
audio_level, last_spoke_at}`, `breakout.deleted{room_id}`, `voice_room.updated{session}`.
`breakout.created/updated` carry `{room}`; `speaker_queue.updated` carries `{queue}`;
`waiting.*` carry `{participant_id, participant, entry_id, entry}`.

### Signaling

`ready` also carries `session_id`, `participant_id`, `participant_token`,
`breakout_room_id?`, `media_constraints`. Server-initiated close sends
`{"type":"disconnect","code","reason"}` then closes the socket with WebSocket close
code 4000 and the Media code as reason. Codes: `MEDIA_KICKED`, `MEDIA_BANNED`,
`MEDIA_SESSION_ENDED`, `MEDIA_BREAKOUT_MOVED` (reason = target room id → reconnect with
`breakout_room_id`), `MEDIA_BREAKOUT_CLOSED` (reconnect to the main room),
`MEDIA_PUBLISH_REVOKED`, `MEDIA_LEFT`, `MEDIA_SUPERSEDED` (a newer connection of the same
participant+role replaced this one; terminal), `MEDIA_CONNECTION_TIMEOUT`.
Forwarded tracks carry the publisher's participant id as MediaStream id (`<pid>`; screen
share `<pid>-screen`) so subscribers resolve track→person from `ontrack` alone.
Client `track_info {track_id, source}` labels a published track (camera|microphone|screen);
unlabelled video whose track/stream id contains "screen" is treated as screen, other
video as camera. Reconnecting within 10 s of a drop keeps the participant `joined`
(no leave/rejoin events); 60 s after a breakout move/close.

### Dashboard live feed (Admin only)

`GET /api/v1/projects/:projectId/media/events` (whole project) and
`GET /api/v1/projects/:projectId/media/sessions/:sessionId/events` stream Media events as
Server-Sent Events (`event: <name>\ndata: {"project_id","session_id","event","data","at"}`),
keep-alive comment every 15 s. Authenticate with the normal `Authorization: Bearer <admin JWT>`
header (use `fetch` + a stream reader; `EventSource` cannot send headers).

### Moderation set (final)

`service.ModerationActions` (host, W·U·H·P): `approve|reject|revoke-{camera,microphone,screen}`,
`mute, unmute, force-mute, clear-force-mute, hide-video, show-video, pin, unpin, spotlight,
unspotlight, approve-stage, reject-stage, invite-to-stage, remove-from-stage, promote, demote,
assign-role {role}, kick {reason?}, ban {reason?}`. `ban` takes no expiry
(a ban is permanent for the session). `service.SelfActions` (W·P): `request-stage,
cancel-stage-request, accept-stage-invite, decline-stage-invite, request-camera,
request-microphone, request-screen, cancel-request {request_type}, stop-screen-share`.

### Access control (create/update)

`visibility = password_protected` requires `password` (bcrypt-hashed, never returned);
join without/with a wrong password → `403 MEDIA_INVALID_PASSWORD` (privileged participants and
the owner bypass). `visibility = private` requires the session `join_token` on join
(`403 MEDIA_FORBIDDEN` otherwise).

### SFU network configuration (`.env`)

`MEDIA_PUBLIC_IPS` (comma-separated public IPs advertised as host candidates behind 1:1 NAT),
`MEDIA_UDP_PORT_MIN` / `MEDIA_UDP_PORT_MAX` (UDP port range for ICE/media; both or neither),
`MEDIA_ICE_INCLUDE_LOOPBACK=true` (single-host development only). Invalid values fail startup.

### Background writes

Observability writes that must not fail the user request (session events, attendance rows,
counters, track statistics, usage) are logged at WARN (`media: background write failed`)
when they fail; they are never silently dropped.

### Participant list filters

`status`, `publishers_only=true`, `is_publisher=true|false`, `voice_role`, `limit`, `offset`.

## 15. Final Media candidate addendum

This section describes the local engineering candidate on fix/final-media-closure. It supersedes earlier Media behavior where specified. It does not establish release approval. The 306 registered routes are enumerated in media-routes.txt.

### Capture and distribution

Use the existing project key, scoped user authorization and matching X-Media-Participant-Token. Privileged operations still require their declared user and role checks. PUT consent for the current participant with consent_state and a JSON array named scope. Each write replaces the full selection. A granted empty array retains legacy microphone and camera behavior. Clients should always send explicit choices. Audio selects the microphone, camera and video select camera, and screen selects screen sharing. Unknown or malformed scopes fail. A pending, denied or withdrawn decision grants nothing. Revocation during an active capture discards affected segments. Regrant starts new segments. Removing already finalized assets requires the deletion flow.

The three independent scopes live_audio, live_camera and sip_audio authorize distribution only. The first two together enable the current main-room host feed. The third allows room speech to the local gateway. None of them alone authorizes recording. Every connector receives a new guest identity and needs fresh permission. The transport tests grant synthetic guest consent through the service. They do not establish a legal consent workflow for a remote human.

Under /sessions/{sessionId}/recording, POST start, pause, resume and stop as host or trusted server. Select breakout_room_id consistently for a breakout. GET the recording resource for recording, paused and partial booleans. Pausing seals current segments. Resume preserves wall-clock offsets. Stop returns a processing job. A missing recorder or an empty capture returns a conflict. Partial recovery is conservative. Unreadable or consent-ambiguous media is excluded. Durability requires a private persistent per-process spool and recovery on startup.

A participant-bound HLS lease without a job uses GET /leases/{leaseToken}/stream?live=master. The same URL without a query returns lease metadata. Resolve relative rendition and segment references against that lease path. Use a job-bound lease for completed output. Breakout playback rechecks privilege for each participant-bound request. Disallow caching or URL logging. Renew before expiry. On handoff establish the SFU subscriber and verify media before relinquishing playback. No guarantee covers media already delivered.

### Transport, signaling and results

A clustered process needs a unique node identity, region and capacity. All commands and connections for a session must reach its owner. MEDIA_OWNER_CHANGED triggers ordinary reconnect through the same routed endpoint. A deployment must supply routing affinity. For ingress see deploy/media/MEDIA_CONNECTORS.md. The RTMP pull owns stream termination. A delayed key-only notification cannot terminate a replacement. A failed local SIP teardown remains unconfirmed. Leg responses use carrier_provider and optional carrier_ref and metadata. A completed dialog may include connected_at, terminal_at and connected_ms in metadata.

Use the project AI Gateway for transcript text with summary, sentiment or moderation. Speech transcription requests fail before enqueue. Historical rows remain readable. AI events contain ai_job_id and purpose. Read result_ref, error_message, metadata and timestamps under the authorized job endpoint. Worker events carry a stable event_id for deduplication. A successful queue insertion is the local acknowledgement. Disconnected clients must refresh state. Ring events include invite_id, invitee_id and deadline. Cancellation may identify only the session.

MediaFrameCipher uses a four-byte big-endian epoch, 12-byte nonce, ciphertext and 16-byte GCM tag. The host application owns peer tracks. Authenticate membership and distribute distinct directional track keys through a trusted application channel. Attach both transforms before sending. Terminate the call if attachment or authentication fails. Announcing a public key alone provides no frame protection. A new epoch requires a fresh key. Server recording, external bridges and plaintext live distribution are incompatible with protected sessions.

### Finalization, posters and export authority

A missing consent record returns HTTP 404. A missing member proof or unauthorized read still follows the authorization rules above. Recovery checks the recording journal and current grant, then remuxes incomplete Matroska timelines on private scratch. Missing or disallowed samples cannot be recovered. A failed remux retains the spool for retry and requires operator attention before API readiness.

Submit an individual export only from a trusted project server or project administrator. POST the following body to the session jobs collection. Use a completed server capture and an actual recorded participant from that session.

```json
{
  "job_type": "record_individual",
  "source_ref": {
    "capture_id": "<completed-capture-job-uuid>",
    "participant_id": "<recorded-participant-uuid>"
  }
}
```

The service builds the source from eligible tracks and saves the current grant revision. The worker rechecks authority before and after encoding. Only a trusted server or project administrator can request an individual lease. Send only job_id in its body. A participant binding is invalid for these leases. Treat every issued URL as a secret. Playback checks the grant revision and parent for each origin request. A later regrant never reactivates the old export. Deleting a capture cancels queued and claimed exports, removes terminal derivatives and tombstones jobs. A running export causes a conflict. Wait for it to finish before retrying. The sweeper retries interrupted removal even when time-based retention is off. Storage deletion follows canonical provider lifecycle policy.

Both SDKs expose sessions.thumbnailUrl(token) for video recordings via GET /leases/{leaseToken}/stream?thumbnail=1. Expect a private 320 by 180 JPEG or HTTP 404 for audio-only material. The worker produces thumbnails automatically. No standalone thumbnail or caption job is offered. The supported HTTP lease type is hls. Requests for dash and low_latency_hls fail with HTTP 400. Live origin usage counts authorized GET payload bytes before transmission. It cannot measure player completion or third-party CDN traffic.

The dashboard session Recording tab shows the main room, processing jobs and connector lists. Refresh status after another operator changes a recording. Lost acknowledgements trigger a read without resending the command. The administrator may receive a full phone number over the authenticated API. Only a masked suffix is displayed. An internal SIP leg is a control record. Request local-sip for the explicitly enabled test bridge. Unknown providers fail with 400, and explicit unconfigured Africa's Talking requests fail with 403.
