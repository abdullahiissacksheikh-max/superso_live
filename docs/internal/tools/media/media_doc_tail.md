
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
