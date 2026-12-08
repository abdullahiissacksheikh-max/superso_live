# Media event catalog

Use `media.events.on(sessionId, name, handler)` for any event below. Named helpers are on `media.events` unless prefixed with `media.`. Grouped helpers accept the payload plus the event name when their declaration exposes both. Payloads are forwarded from the realtime envelope without validation.

See [Media lifecycle and transport](media.md) for connection behavior, [signaling](media-signaling.md) for the separate WebRTC socket events, and the [machine-readable event catalog](../inventories/media-events.json) for declaration and implementation locations.

- `MediaEventBase` with `session_id: string`.
- `ParticipantEventPayload` extends `MediaEventBase` with `participant_id: string`, `participant: MediaParticipant`, `actor_id?: string | null`, `actor_type?: MediaActorType`, `reason?: string`.
- `PermissionRequestEventPayload` extends `ParticipantEventPayload` with `request_id?: string`, `request_type?: PermissionRequestType`.
- `VoiceParticipantEventPayload` extends `ParticipantEventPayload` with `voice_role?: VoiceRole`.
- `WaitingDecisionEventPayload` extends `ParticipantEventPayload` with `entry_id: string`, `entry: WaitingRoomEntry`.

| Event | Payload | Helper | Declaration line |
|---|---|---|---:|
| `session_started` | `MediaEventBase & { status: MediaSessionStatus; started_at?: string; }` | `onSessionStarted`, `media.onSessionStarted` | 60 |
| `session_updated` | `MediaEventBase & { session: MediaSession; }` | `onSessionUpdated` | 64 |
| `session_ended` | `MediaEventBase & { status: MediaSessionStatus; ended_reason: MediaSessionEndedReason; ended_at?: string; }` | `onSessionEnded`, `media.onSessionEnded` | 67 |
| `session_archived` | `MediaEventBase & { archived_at?: string; }` | `onSessionArchived` | 72 |
| `room_empty` | `MediaEventBase` | `onRoomEmpty` | 75 |
| `host_left` | `MediaEventBase & { host_left_at: string; timeout_sec: number; }` | `onHostLeft` | 76 |
| `host_returned` | `MediaEventBase & { returned_at: string; }` | `onHostReturned` | 80 |
| `participant_joined` | `ParticipantEventPayload & { rejoin: boolean; }` | `onParticipantJoined`, `media.onParticipantJoined` | 83 |
| `participant_left` | `ParticipantEventPayload & { duration_sec: number; reason: string; }` | `onParticipantLeft`, `media.onParticipantLeft` | 86 |
| `participant_reconnected` | `ParticipantEventPayload & { reconnect_count: number; }` | `onParticipantReconnected` | 90 |
| `participant_kicked` | `ParticipantEventPayload` | `onKicked` | 93 |
| `participant_banned` | `ParticipantEventPayload` | `onBanned` | 94 |
| `participant_media_state_changed` | `ParticipantEventPayload` | `onMediaStateChanged` | 95 |
| `participant_speaking_changed` | `MediaEventBase & { participant_id: string; is_speaking: boolean; audio_level: number; last_spoke_at?: string \| null; }` | `onSpeakingChanged` | 96 |
| `participant_state_changed` | `PermissionRequestEventPayload` | `onParticipantStateChanged` | 102 |
| `participant_role_changed` | `ParticipantEventPayload & { role: ClassroomRole; }` | `onRoleChanged` | 103 |
| `participant_requested_stage` | `PermissionRequestEventPayload` | `onStageRequested` | 106 |
| `participant_cancelled_request` | `PermissionRequestEventPayload` | `onRequestCancelled` | 107 |
| `participant_stage_approved` | `ParticipantEventPayload` | `onStageApproved` | 108 |
| `participant_stage_rejected` | `ParticipantEventPayload` | `onStageRejected` | 109 |
| `participant_invited_to_stage` | `ParticipantEventPayload` | `onInvitedToStage` | 110 |
| `participant_invite_accepted` | `ParticipantEventPayload` | `onStageInviteAccepted` | 111 |
| `participant_invite_declined` | `ParticipantEventPayload` | `onStageInviteDeclined` | 112 |
| `participant_removed_stage` | `ParticipantEventPayload` | `onRemovedFromStage` | 113 |
| `participant_promoted` | `ParticipantEventPayload` | `onPromoted` | 114 |
| `participant_demoted` | `ParticipantEventPayload` | `onDemoted` | 115 |
| `camera_requested` | `PermissionRequestEventPayload` | `onCameraRequested` | 116 |
| `microphone_requested` | `PermissionRequestEventPayload` | `onMicrophoneRequested` | 117 |
| `screen_requested` | `PermissionRequestEventPayload` | `onScreenRequested` | 118 |
| `camera_permission_granted` | `ParticipantEventPayload` | `onCameraPermissionGranted` | 120 |
| `camera_permission_revoked` | `ParticipantEventPayload` | `onCameraPermissionRevoked` | 121 |
| `camera_permission_rejected` | `ParticipantEventPayload` | `onCameraPermissionRejected` | 122 |
| `microphone_permission_granted` | `ParticipantEventPayload` | `onMicrophonePermissionGranted` | 123 |
| `microphone_permission_revoked` | `ParticipantEventPayload` | `onMicrophonePermissionRevoked` | 124 |
| `microphone_permission_rejected` | `ParticipantEventPayload` | `onMicrophonePermissionRejected` | 125 |
| `screen_permission_granted` | `ParticipantEventPayload` | `onScreenPermissionGranted` | 126 |
| `screen_permission_revoked` | `ParticipantEventPayload` | `onScreenPermissionRevoked` | 127 |
| `screen_permission_rejected` | `ParticipantEventPayload` | `onScreenPermissionRejected` | 128 |
| `screen_share_started` | `ParticipantEventPayload` | `onScreenStarted` | 129 |
| `screen_share_stopped` | `ParticipantEventPayload` | `onScreenStopped` | 130 |
| `participant_muted` | `ParticipantEventPayload` | `onMuted`, `media.onMuted` | 131 |
| `participant_unmuted` | `ParticipantEventPayload & { self?: boolean; }` | `onUnmuted` | 133 |
| `participant_force_muted` | `ParticipantEventPayload` | `onForceMuted` | 136 |
| `participant_force_mute_cleared` | `ParticipantEventPayload` | `onForceMuteCleared` | 137 |
| `participant_video_hidden` | `ParticipantEventPayload` | `onVideoHidden` | 138 |
| `participant_video_visible` | `ParticipantEventPayload` | `onVideoShown` | 139 |
| `participant_pinned` | `ParticipantEventPayload` | `onPinned` | 140 |
| `participant_unpinned` | `ParticipantEventPayload` | `onUnpinned` | 141 |
| `participant_spotlighted` | `ParticipantEventPayload` | `onSpotlightOn` | 142 |
| `participant_unspotlighted` | `ParticipantEventPayload` | `onSpotlightOff` | 143 |
| `voice_room.started` | `MediaEventBase & { status: MediaSessionStatus; started_at?: string; }` | `onVoiceRoomStarted` | 144 |
| `voice_room.updated` | `MediaEventBase & { session: MediaSession; }` | `onVoiceRoomUpdated` | 148 |
| `voice.participant_joined` | `VoiceParticipantEventPayload` | `onVoiceParticipantJoined` | 151 |
| `voice.hand_raised` | `VoiceParticipantEventPayload` | `onHandRaised` | 152 |
| `voice.hand_lowered` | `VoiceParticipantEventPayload` | `onHandLowered` | 153 |
| `voice.speaker_promoted` | `VoiceParticipantEventPayload` | `onSpeakerPromoted` | 154 |
| `voice.speaker_removed` | `VoiceParticipantEventPayload` | `onSpeakerRemoved` | 155 |
| `voice.muted` | `VoiceParticipantEventPayload` | `onMuted`, `media.onMuted` | 156 |
| `voice.unmuted` | `VoiceParticipantEventPayload` | `onUnmuted` | 157 |
| `voice.host_changed` | `ParticipantEventPayload & { new_host_participant_id: string; }` | `onVoiceHostChanged` | 158 |
| `voice.moderator_added` | `VoiceParticipantEventPayload` | `onModeratorAdded` | 161 |
| `voice.moderator_removed` | `VoiceParticipantEventPayload` | `onModeratorRemoved` | 162 |
| `breakout.created` | `MediaEventBase & { room: BreakoutRoomWithParticipants; }` | `onBreakoutUpdated` | 163 |
| `breakout.updated` | `MediaEventBase & { room: BreakoutRoom; }` | `onBreakoutUpdated` | 166 |
| `breakout.closed` | `MediaEventBase & { room_id: string; }` | `onBreakoutUpdated` | 169 |
| `breakout.deleted` | `MediaEventBase & { room_id: string; }` | `onBreakoutUpdated` | 172 |
| `breakout.participant_joined` | `MediaEventBase & { room_id: string; participant_id: string; }` | `onBreakoutParticipantMoved` | 175 |
| `breakout.participant_left` | `MediaEventBase & { room_id?: string; participant_id: string; returned?: boolean; }` | `onBreakoutParticipantMoved` | 180 |
| `waiting.participant_joined` | `ParticipantEventPayload & { entry: WaitingRoomEntry; }` | `onWaitingRoomUpdated` | 185 |
| `waiting.admitted` | `WaitingDecisionEventPayload` | `onWaitingRoomUpdated`, `onAdmitted` | 188 |
| `waiting.rejected` | `WaitingDecisionEventPayload` | `onWaitingRoomUpdated` | 189 |
| `waiting.banned` | `WaitingDecisionEventPayload` | `onWaitingRoomUpdated` | 190 |
| `attendance.joined` | `MediaEventBase & { participant_id: string; event: AttendanceEvent; }` | `onAttendanceUpdated` | 191 |
| `attendance.left` | `MediaEventBase & { participant_id: string; event: AttendanceEvent; duration_sec: number; }` | `onAttendanceUpdated` | 195 |
| `speaker_queue.updated` | `MediaEventBase & { queue: SpeakerQueueEntry[]; }` | `onSpeakerQueueUpdated` | 200 |
| `speaker_queue.promoted` | `MediaEventBase & { entry_id: string; participant_id: string; }` | `onSpeakerQueuePromoted` | 203 |
| `speaker_queue.done` | `MediaEventBase & { entry_id: string; participant_id: string; }` | `onSpeakerQueueDone` | 207 |

Declaration lines refer to `dist/src/media/events.d.ts`. Nested domain types such as `MediaParticipant` and `MediaSession` are in the [type inventory](../inventories/types.json).
