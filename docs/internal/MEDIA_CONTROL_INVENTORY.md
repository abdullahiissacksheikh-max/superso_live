# Media control inventory — Admin console, Web SDK, Flutter SDK (2026-10-12)

Source-grounded inventory of every Media control and its backend contract. Read this with:
- `docs/internal/media-routes.txt`: the route inventory, written by the Go suite.
- `docs/internal/media-api-matrix.md`: the API matrix.
- `docs/internal/tools/media/schema_parity.py`: the payload check.

**Verification legend**

| Mark | Meaning |
|---|---|
| **S** | Source inspected. Route, payload and confirmation traced UI → client → handler → service → response. |
| **A** | Covered by an automated test. The test is named in each section. |
| **P** | Physically observed (owner report). |
| **NT** | Not tested physically. |

**Pending lifecycle** (the same semantics in every runtime):

> Idle → Pending(op) → server-confirmed success | failure → Idle

- One operation at a time per panel or control.
- "Saving…" (or the existing "Creating…" / "Deleting…" / "Starting…" / "Stopping…") appears only on the pending control.
- Success is shown only from the server's response.
- On failure the last confirmed state stays and the server's message and code are shown.
- Pending always settles, including when the panel or session goes away.

Where each runtime implements it:

| Runtime | Implementation | Tests |
|---|---|---|
| Admin console | `frontend/src/pages/projects/media/actionRunner.ts` and `useMediaAction.ts` | `frontend/tests/media/actionRunner.test.ts` (7) |
| Web SDK | `supersosdk/src/media/controls.ts` | `supersosdk/tests/media-controls.test.ts` (37) |
| Flutter SDK | `superso_flutter_sdk/lib/src/media/media_state_control.dart` | `superso_flutter_sdk/test/media_state_control_test.dart` (30) |

## 1. Admin console (admin JWT + project owner; `/api/v1/projects/:projectId/media/...`)

These routes go through the admin router: `media/api/routes.go` `register(..., admin=true)`. The surface is project-owner only and is not exposed through the SDKs. `archive` and `purge` exist only on the admin router.

| Control (page) | Kind | Route · payload | Confirmed by | Preconditions / failure | Status |
|---|---|---|---|---|---|
| Create session (Sessions, modal) | mutation | `POST /sessions` `dto.CreateSessionRequest` | 201 + session → row added | validation 422 shown | S; "Creating…" (existing) |
| Start / End / Cancel / Archive (Sessions list) | mutation | `POST /:id/start`, `POST /:id/end`, `DELETE /:id`, `POST /:id/archive` | returned session replaces the row | 409 `MEDIA_INVALID_STATE` / `MEDIA_SESSION_ENDED` shown | S; **fixed**: there was no pending state at all, so double clicks sent duplicate requests. Now "Saving…" with one operation at a time |
| Delete permanently (Sessions list, Session detail) | mutation | `DELETE /:id/purge` | 200, then a list reload or navigation | live sessions are refused by the server (409) and the button is hidden | S; "Deleting…" (list), "Saving…" (detail) |
| Start / End / Cancel / Archive (Session detail header) | mutation | as above | returned session | as above | S; **fixed**: the buttons were disabled but had no indicator; now "Saving…" on the clicked one |
| Session settings form (title, description, topic, room lock, waiting room, guests, screen share, self-unmute, limits, host leave timeout) | mutation | `PATCH /:id` `dto.UpdateSessionRequest` (diff only) | returned session re-syncs the form | terminal sessions are read-only | S; "Saving…" (existing); **fixed**: a live event reset the whole form and discarded unsaved edits; now only fields the host has not changed are re-synced |
| Moderation panel (Session detail → Participants, Participant directory): mute/unmute, force-mute/clear-force-mute, hide/show video, pin/unpin, spotlight/unspotlight, approve/reject/revoke camera·microphone·screen, approve/reject stage, invite to stage, remove from stage, promote, demote, assign role (+ role select), kick, ban, reason field | mutation | `POST /sessions/:sid/participants/:pid/<action>` `{reason?, role?}` (handler `Moderate`) | returned participant replaces the local copy | rank rules → `MEDIA_INSUFFICIENT_RANK`/`MEDIA_NOT_HOST`; removed → 409; force-muted unmute → 409; reject without request → `MEDIA_REQUEST_NOT_FOUND` | S, A (`TestModerationMatrix`, `TestHostMuteUnmuteContract`, security tests); label changed from "…" to "Saving…"; **fixed**: controls disabled with a reason when the server would refuse with `MEDIA_INVALID_STATE` (see note) |
| Permission requests tab: Approve / Reject | mutation | the moderation routes above | 200, then the list reloads | as above | S; "Saving…" per button (was none) |
| Speaker queue tab: Promote next, Add (+ reason), Set priority, Promote, End turn, Remove | mutation | `POST /speaker-queue/promote`, `POST /speaker-queue`, `PATCH …/entries/:id/priority`, `POST …/entries/:id/end`, `DELETE …/entries/:id` | 200, then reload | host-only | S, A (`TestSpeakerQueueAndAttendance`); **fixed**: one key per row covered four buttons, so no indicator was possible; now one key per operation |
| Waiting queue: Admit / Reject / Ban (+ reason), Admit all | mutation | `POST /waiting-room/:entryId/{admit\|reject\|ban}` `{reason?}`, `POST /waiting-room/admit-all` | 200, then reload | ban asks for confirmation | S, A (`TestWaitingRoom`); "Saving…" (was "Admitting…" only for admit-all) |
| Breakout rooms: Create (button + Enter), Rename, Close, Close all, Delete, Move, Return | mutation | `POST /breakout-rooms`, `PATCH /:roomId`, `POST /:roomId/close`, `POST /close-all`, `DELETE /:roomId`, `POST /:roomId/participants/:pid/move`, `POST /participants/:pid/return` | 200, then reload | host-only | S, A (`TestBreakoutRooms`); **fixed**: Enter could submit "Create" again while a create was pending |
| Voice rooms: Create (modal), Start, End | mutation | `POST /voice-rooms`, `POST /voice-rooms/:id/{start\|end}` | returned room | — | S; **fixed**: Start/End had no pending state |
| Voice room detail: Start, End, settings form | mutation | as above, `PATCH /voice-rooms/:id` | returned room | — | S; "Saving…"; unsaved-edits fix as for sessions |
| Voice participants: promote, demote, mute, unmute, make/remove moderator, accept/reject hand, Make host | mutation | `POST /voice-rooms/:id/participants/:pid/<action>`, `POST /voice-rooms/:id/transfer-host` | returned participant / reload | host-only | S, A (`TestVoiceRoom`); label "…" → "Saving…" |
| Media settings page | mutation | `PUT /settings` `dto.UpdateSettingsRequest` | returned settings | validation 422 | S; "Saving…" (existing, correct, unchanged) |
| Overview, Usage, Analytics, Audit, Devices, Tracks, Timeline, Attendance, Permission audit, Active speakers, Participant directory, Refresh buttons, filters | read | the `GET` routes | — | — | S; no "Saving…" (read-only) |

Note on disabled moderation controls. A control is disabled, with the reason in its title, only when the participant row proves the server would refuse the request:

| Control | Disabled when | Server rule |
|---|---|---|
| approve-stage, reject-stage | not `requested` | `MEDIA_INVALID_STATE` |
| invite-to-stage | already a publisher or presenter | `MEDIA_INVALID_STATE` |
| remove-from-stage | not on stage | `MEDIA_INVALID_STATE` |
| unmute | force-muted | `MEDIA_INVALID_STATE` |
| assign-role → `guest`, `external_guest` | participant is not a guest (option hidden) | `MEDIA_VALIDATION_FAILED` |

Kicked and banned rows were already disabled. Reject camera, microphone and screen stay enabled because `request_type` holds only the latest request; the server's `MEDIA_REQUEST_NOT_FOUND` is shown when there is no request.

Out-of-order reads: event-triggered reloads and post-mutation reloads previously could land out of order. Each loader now drops a response older than the newest request (`LatestOnly`). This covers:
- session detail: session and participant names;
- session lists;
- voice room lists;
- breakout rooms;
- waiting queue;
- speaker queue;
- permission requests;
- voice participants.

## 2. Web SDK (`supersosdk`) and Flutter SDK (`superso_flutter_sdk`) — public API (`/v1/media`, API key + end-user JWT + participant token)

| Area | Web (`superso.media.*`) | Flutter (`superso.media.*`) | Backend | Verification |
|---|---|---|---|---|
| Sessions: list/get/create/update/start/end/delete/join/resolveJoinToken/participants/getParticipant/timeline/tracks | `sessions.*` | `sessions.*` | `/sessions…` | A: JS contract (105 cases: verb, path, body, headers); Dart route parity (105/106 REST routes; the 106th is the WebSocket `GET /signal`); `schema_parity.py` (payload fields) |
| Self: leave, media-state (mic/cam/screen flags), request camera·mic·screen·stage, cancel request, stop screen share, accept/decline stage invite | `participants.*`, `publishers.*`, `permissions.*` | `sessions.*`, `participants.*` | `/participants/:pid/<self action>` (`Self` handler binds `{reason, request_type}`) | A + `schema_parity.py`; participant token via `X-Media-Participant-Token` |
| Host moderation (public, host-authorised server-side): every action in §1's moderation panel | `moderation.*` | `moderation.*` | same `Moderate` handler (SDK router: `requireUser` + `requireHost`) | A: `TestModerationMatrix`, security tests; non-host → `MEDIA_NOT_HOST`/`MEDIA_INSUFFICIENT_RANK` |
| Waiting room, breakout rooms, speaker queue, attendance, voice rooms, permissions audit, settings (read/write with `delete` key) | modules of the same names | same | same | A + matrices |
| Signalling: publisher/subscriber, offer/answer/ICE, track_info, reconnect, supersede | `publishers.join`, `subscribers.join`, `websocket` | `publishers`, `subscribers`, `MediaSignalingConnection` | `GET /v1/media/signal` | A: interop (59 checks, libwebrtc); Pion e2e; **SDP direction rule now enforced on every publisher answer** |
| Realtime events (77) | `media.events` | `media.events(sid)` / `MediaEvents` | `service.AllEvents` | A: both SDK test suites assert exact equality with `AllEvents` |
| Pending lifecycle | `MediaStateControl`, `ScreenShareLifecycle`, `ServerConfirmation`, `SerialTask`, mappers (`microphoneServerState`, …) | same names (`MediaServerState.microphone(p)`, …) | — (client-side; no endpoint or event added) | A: 37 TS, 30 Dart |

Admin-only operations are not in either SDK: `archive`, `purge`, the audit log, and the dashboard SSE `GET …/events`. Both SDKs reach moderation only through the public host-authorised routes.

**Payload / schema parity** (`schema_parity.py`, part of `run_automated.sh`):

| Checked | Count |
|---|---|
| Web SDK request-body fields (105 contract cases) | 59 |
| Flutter request-body fields | 104 |
| Request/response interface pairs, across 3 clients vs the Go DTOs and models | 60 |

Result: **no client sends or reads a field the backend does not have.** Fields the backend has that a client does not model:
- Flutter `MediaParticipant`: `email`, `ip_address`, `user_agent`. These are admin-only private fields.
- Admin create forms: `host_user_id`, `metadata`. Intentional: the console creates sessions owned by nobody.

## 3. Screen share

| Platform | Status |
|---|---|
| Web browser (participant page) | Start/stop/restart and the browser's own "Stop sharing" are implemented with `ScreenShareLifecycle`. The SFU's RFC 3264 fix was verified by the Pion e2e (3 cycles), the libwebrtc interop (3 cycles plus the answer audit) and an engine unit test. **Physical: NT on this build.** |
| Flutter | The SDK signals screen tracks and provides `ScreenShareLifecycle`; capture itself is the app's (flutter_webrtc `getDisplayMedia` and platform pickers). **The acceptance Flutter app does not capture screens**, so this is not claimed. It receives and renders remote screen tiles. |
