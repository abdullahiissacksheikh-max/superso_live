# Signaling, authoritative events and delivery

## WebSocket admission

`GET /v1/media/signal` upgrades after the read-key middleware. The project comes from that key. The upgrade validates session, optional breakout assignment, role (default subscriber), user or participant identity, admission, room settings and seat reservation through `PrepareConnection`. Client context includes optional platform, SDK, app version and network type. HTTP errors can occur before a socket exists; browsers generally cannot expose a rejected upgrade body. After upgrade, connection registration can still fail and send `disconnect`. The `ready` frame starts negotiation, not proof that RTP arrived. Token-bearing URLs require access-log/query redaction wherever proxies or diagnostics can observe them. [Upgrade](../../../../backend/internal/modules/media/api/signaling.go) · [admission service](../../../../backend/internal/modules/media/service/participants.go) · [wire implementation](../../../../backend/internal/modules/media/engine/signaling.go)

| Frame | Direction and role | Fields / resulting work |
|---|---|---|
| ready | server → admitted connection | Role, session_id, participant_id, participant_token, optional breakout_room_id, ice_servers and media_constraints. Server includes timestamp in milliseconds. |
| offer | publisher → server; server → subscriber | SDP offer. Publisher can re-offer after changing tracks. Subscriber negotiation originates on the server. |
| answer | server → publisher; subscriber → server | SDP answer. Role mismatch produces INVALID_MESSAGE. SDP/application failure produces SDP_ERROR. |
| ice_candidate | both; inbound alias ice-candidate | Trickle candidate, sdpMid and sdpMLineIndex. No delivery receipt implied. |
| track_info | publisher → server | track_id and source label; send before a new track offer to determine remote stream grouping. |
| ping / pong | client → server / server → client | Liveness observation only. Idle deadline can close an inactive socket. |
| error | server → client | code, error; includes INVALID_MESSAGE, UNKNOWN_TYPE, SDP_ERROR and PEER_CONNECTION_FAILED. Separate from REST errors. |
| disconnect | server → client | code and public reason. Moderation, session termination, breakout move and supersession have distinct recovery paths. Server-initiated closure can include WebSocket close code 4000. |

Top-level SDP/ICE and nested `data` are supported by normalization. SDKs must distinguish terminal supersession or denial from a transient network interruption; resnapshot room, role and permission state before resuming. The SFU sends operational frames only. Do not repurpose this socket as a general chat channel. [Server message type and Session.Run](../../../../backend/internal/modules/media/engine/signaling.go) · [SDP directions](../../../../backend/internal/modules/media/engine/sdpdir.go)

## Domain event catalog

Verified statically against all 77 names in `service.AllEvents`. The table identifies emitter and payload type. The linked existing event matrix supplies per-event audit, SDK subscription mapping and historical tests. A durable state change precedes event emission; there is no documented transactional outbox, persisted replay cursor or exactly-once guarantee here. Realtime receives the event on project-scoped `media.<sessionId>`; dashboard SSE mirrors it on this API process. Clients must re-fetch state after reconnect or gaps. [Emitters](../../../../backend/internal/modules/media/service/events.go) · [typed event matrix](../../../internal/media-event-matrix.md)

| Event | Trigger | Payload contract |
|---|---|---|
| `session_started` | StartSession | `MediaEventBase & { status: MediaSessionStatus; started_at?: string }` |
| `session_updated` | UpdateSession | `MediaEventBase & { session: MediaSession }` |
| `session_ended` | terminate | `MediaEventBase & { status: MediaSessionStatus; ended_reason: MediaSessionEndedReason; ended_at?: string }` |
| `session_archived` | ArchiveSession | `MediaEventBase & { archived_at?: string }` |
| `room_empty` | afterLeave | `MediaEventBase` |
| `host_left` | afterLeave | `MediaEventBase & { host_left_at: string; timeout_sec: number }` |
| `host_returned` | afterPrivilegedPresent | `MediaEventBase & { returned_at: string }` |
| `participant_joined` | ConnectionOpened | `ParticipantEventPayload & { rejoin: boolean }` |
| `participant_left` | recordLeave | `ParticipantEventPayload & { duration_sec: number; reason: string }` |
| `participant_reconnected` | ConnectionOpened | `ParticipantEventPayload & { reconnect_count: number }` |
| `participant_kicked` | Moderate | `ParticipantEventPayload` |
| `participant_banned` | DecideWaiting, Moderate | `ParticipantEventPayload` |
| `participant_media_state_changed` | SelfService, TrackSourceChanged, UpdateMediaState, sourceChanged | `ParticipantEventPayload` |
| `participant_speaking_changed` | SpeakingChanged | `MediaEventBase & { participant_id: string; is_speaking: boolean; audio_level: number; last_spoke_at?: string or null }` |
| `participant_state_changed` | Moderate, SelfService | `PermissionRequestEventPayload` |
| `participant_role_changed` | Moderate | `ParticipantEventPayload & { role: ClassroomRole }` |
| `participant_requested_stage` | SelfService | `PermissionRequestEventPayload` |
| `participant_cancelled_request` | SelfService | `PermissionRequestEventPayload` |
| `participant_stage_approved` | Moderate | `ParticipantEventPayload` |
| `participant_stage_rejected` | Moderate | `ParticipantEventPayload` |
| `participant_invited_to_stage` | Moderate | `ParticipantEventPayload` |
| `participant_invite_accepted` | SelfService | `ParticipantEventPayload` |
| `participant_invite_declined` | SelfService | `ParticipantEventPayload` |
| `participant_removed_stage` | Moderate | `ParticipantEventPayload` |
| `participant_promoted` | Moderate, SelfService | `ParticipantEventPayload` |
| `participant_demoted` | Moderate | `ParticipantEventPayload` |
| `camera_requested` | SelfService | `PermissionRequestEventPayload` |
| `microphone_requested` | SelfService | `PermissionRequestEventPayload` |
| `screen_requested` | SelfService | `PermissionRequestEventPayload` |
| `camera_permission_granted` | Moderate | `ParticipantEventPayload` |
| `camera_permission_revoked` | Moderate | `ParticipantEventPayload` |
| `camera_permission_rejected` | Moderate | `ParticipantEventPayload` |
| `microphone_permission_granted` | Moderate | `ParticipantEventPayload` |
| `microphone_permission_revoked` | Moderate | `ParticipantEventPayload` |
| `microphone_permission_rejected` | Moderate | `ParticipantEventPayload` |
| `screen_permission_granted` | Moderate | `ParticipantEventPayload` |
| `screen_permission_revoked` | Moderate | `ParticipantEventPayload` |
| `screen_permission_rejected` | Moderate | `ParticipantEventPayload` |
| `screen_share_started` | sourceChanged | `ParticipantEventPayload` |
| `screen_share_stopped` | Moderate, SelfService, sourceChanged | `ParticipantEventPayload` |
| `participant_muted` | Moderate | `ParticipantEventPayload` |
| `participant_unmuted` | Moderate, UpdateMediaState | `ParticipantEventPayload & { self?: boolean }` |
| `participant_force_muted` | Moderate | `ParticipantEventPayload` |
| `participant_force_mute_cleared` | Moderate | `ParticipantEventPayload` |
| `participant_video_hidden` | Moderate | `ParticipantEventPayload` |
| `participant_video_visible` | Moderate | `ParticipantEventPayload` |
| `participant_pinned` | Moderate | `ParticipantEventPayload` |
| `participant_unpinned` | Moderate | `ParticipantEventPayload` |
| `participant_spotlighted` | Moderate | `ParticipantEventPayload` |
| `participant_unspotlighted` | Moderate | `ParticipantEventPayload` |
| `voice_room.started` | StartSession | `MediaEventBase & { status: MediaSessionStatus; started_at?: string }` |
| `voice_room.updated` | UpdateVoiceRoom | `MediaEventBase & { session: MediaSession }` |
| `voice.participant_joined` | ConnectionOpened | `VoiceParticipantEventPayload` |
| `voice.hand_raised` | VoiceAction | `VoiceParticipantEventPayload` |
| `voice.hand_lowered` | VoiceAction | `VoiceParticipantEventPayload` |
| `voice.speaker_promoted` | VoiceAction | `VoiceParticipantEventPayload` |
| `voice.speaker_removed` | VoiceAction | `VoiceParticipantEventPayload` |
| `voice.muted` | VoiceAction | `VoiceParticipantEventPayload` |
| `voice.unmuted` | VoiceAction | `VoiceParticipantEventPayload` |
| `voice.host_changed` | TransferHost | `ParticipantEventPayload & { new_host_participant_id: string }` |
| `voice.moderator_added` | VoiceAction | `VoiceParticipantEventPayload` |
| `voice.moderator_removed` | VoiceAction | `VoiceParticipantEventPayload` |
| `breakout.created` | CreateBreakoutRoom | `MediaEventBase & { room: BreakoutRoomWithParticipants }` |
| `breakout.updated` | RenameBreakoutRoom | `MediaEventBase & { room: BreakoutRoom }` |
| `breakout.closed` | closeRoom | `MediaEventBase & { room_id: string }` |
| `breakout.deleted` | DeleteBreakoutRoom | `MediaEventBase & { room_id: string }` |
| `breakout.participant_joined` | MoveToBreakout | `MediaEventBase & { room_id: string; participant_id: string }` |
| `breakout.participant_left` | MoveToBreakout, ReturnFromBreakout, closeRoom | `MediaEventBase & { room_id?: string; participant_id: string; returned?: boolean }` |
| `waiting.participant_joined` | Join | `ParticipantEventPayload & { entry: WaitingRoomEntry }` |
| `waiting.admitted` | DecideWaiting | `WaitingDecisionEventPayload` |
| `waiting.rejected` | DecideWaiting | `WaitingDecisionEventPayload` |
| `waiting.banned` | DecideWaiting | `WaitingDecisionEventPayload` |
| `attendance.joined` | ConnectionOpened | `MediaEventBase & { participant_id: string; event: AttendanceEvent }` |
| `attendance.left` | recordLeave | `MediaEventBase & { participant_id: string; event: AttendanceEvent; duration_sec: number }` |
| `speaker_queue.updated` | emitSpeakerQueue | `MediaEventBase & { queue: SpeakerQueueEntry[] }` |
| `speaker_queue.promoted` | PromoteNextSpeaker | `MediaEventBase & { entry_id: string; participant_id: string }` |
| `speaker_queue.done` | EndSpeakerTurn, PromoteNextSpeaker | `MediaEventBase & { entry_id: string; participant_id: string }` |

The interrupted draft inherited two incomplete payload descriptions from the older generated event matrix. They were reconciled directly with `SpeakingChanged` in [SFU hooks](../../../../backend/internal/modules/media/service/sfu_hooks.go), `PromoteNextSpeaker` and `EndSpeakerTurn` in [room service](../../../../backend/internal/modules/media/service/rooms.go), and the current [JS payload declarations](../../../../supersosdk/src/media/events.ts). The existing historical matrix remains unchanged. `speaker_queue.done` is emitted when a speaking turn ends or is replaced, while removal follows the queue-updated path without that done event.

## Subscriptions and privacy

The Realtime dispatcher explicitly forbids client publication on `media.*`. Subscription code has dedicated presence/database guards; no Media room membership check was found in that branch. Authenticated project access and a channel name by themselves cannot establish private-room audience isolation. Private-profile proposals must address metadata reads, Realtime delivery and signaling together before claiming call confidentiality. Project-owner SSE uses an in-process buffered channel (256), drops updates to slow readers, revalidates dashboard session state on events/keepalive, and sends a 15-second heartbeat. Follow a reconnect with an authorized REST snapshot. [Realtime subscribe and publish](../../../../backend/internal/modules/realtime/engine/dispatcher.go) · [bus](../../../../backend/internal/modules/media/service/bus.go) · [admin stream](../../../../backend/internal/modules/media/api/stream.go)
