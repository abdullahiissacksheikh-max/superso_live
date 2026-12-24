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
| `session_started` | `MediaEventBase & { status: MediaSessionStatus; started_at?: string; }` | `onSessionStarted`, `media.onSessionStarted` | 62 |
| `session_updated` | `MediaEventBase & { session: MediaSession; }` | `onSessionUpdated` | 66 |
| `session_ended` | `MediaEventBase & { status: MediaSessionStatus; ended_reason: MediaSessionEndedReason; ended_at?: string; }` | `onSessionEnded`, `media.onSessionEnded` | 69 |
| `session_archived` | `MediaEventBase & { archived_at?: string; }` | `onSessionArchived` | 74 |
| `room_empty` | `MediaEventBase` | `onRoomEmpty` | 77 |
| `host_left` | `MediaEventBase & { host_left_at: string; timeout_sec: number; }` | `onHostLeft` | 78 |
| `host_returned` | `MediaEventBase & { returned_at: string; }` | `onHostReturned` | 82 |
| `participant_joined` | `ParticipantEventPayload & { rejoin: boolean; }` | `onParticipantJoined`, `media.onParticipantJoined` | 85 |
| `participant_left` | `ParticipantEventPayload & { duration_sec: number; reason: string; }` | `onParticipantLeft`, `media.onParticipantLeft` | 88 |
| `participant_reconnected` | `ParticipantEventPayload & { reconnect_count: number; }` | `onParticipantReconnected` | 92 |
| `participant_kicked` | `ParticipantEventPayload` | `onKicked` | 95 |
| `participant_banned` | `ParticipantEventPayload` | `onBanned` | 96 |
| `participant_media_state_changed` | `ParticipantEventPayload` | `onMediaStateChanged` | 97 |
| `participant_speaking_changed` | `MediaEventBase & { participant_id: string; is_speaking: boolean; audio_level: number; last_spoke_at?: string \| null; }` | `onSpeakingChanged` | 98 |
| `participant_state_changed` | `PermissionRequestEventPayload` | `onParticipantStateChanged` | 104 |
| `participant_role_changed` | `ParticipantEventPayload & { role: ClassroomRole; }` | `onRoleChanged` | 105 |
| `participant_requested_stage` | `PermissionRequestEventPayload` | `onStageRequested` | 108 |
| `participant_cancelled_request` | `PermissionRequestEventPayload` | `onRequestCancelled` | 109 |
| `participant_stage_approved` | `ParticipantEventPayload` | `onStageApproved` | 110 |
| `participant_stage_rejected` | `ParticipantEventPayload` | `onStageRejected` | 111 |
| `participant_invited_to_stage` | `ParticipantEventPayload` | `onInvitedToStage` | 112 |
| `participant_invite_accepted` | `ParticipantEventPayload` | `onStageInviteAccepted` | 113 |
| `participant_invite_declined` | `ParticipantEventPayload` | `onStageInviteDeclined` | 114 |
| `participant_removed_stage` | `ParticipantEventPayload` | `onRemovedFromStage` | 115 |
| `participant_promoted` | `ParticipantEventPayload` | `onPromoted` | 116 |
| `participant_demoted` | `ParticipantEventPayload` | `onDemoted` | 117 |
| `camera_requested` | `PermissionRequestEventPayload` | `onCameraRequested` | 118 |
| `microphone_requested` | `PermissionRequestEventPayload` | `onMicrophoneRequested` | 119 |
| `screen_requested` | `PermissionRequestEventPayload` | `onScreenRequested` | 120 |
| `camera_permission_granted` | `ParticipantEventPayload` | `onCameraPermissionGranted` | 122 |
| `camera_permission_revoked` | `ParticipantEventPayload` | `onCameraPermissionRevoked` | 123 |
| `camera_permission_rejected` | `ParticipantEventPayload` | `onCameraPermissionRejected` | 124 |
| `microphone_permission_granted` | `ParticipantEventPayload` | `onMicrophonePermissionGranted` | 125 |
| `microphone_permission_revoked` | `ParticipantEventPayload` | `onMicrophonePermissionRevoked` | 126 |
| `microphone_permission_rejected` | `ParticipantEventPayload` | `onMicrophonePermissionRejected` | 127 |
| `screen_permission_granted` | `ParticipantEventPayload` | `onScreenPermissionGranted` | 128 |
| `screen_permission_revoked` | `ParticipantEventPayload` | `onScreenPermissionRevoked` | 129 |
| `screen_permission_rejected` | `ParticipantEventPayload` | `onScreenPermissionRejected` | 130 |
| `screen_share_started` | `ParticipantEventPayload` | `onScreenStarted` | 131 |
| `screen_share_stopped` | `ParticipantEventPayload` | `onScreenStopped` | 132 |
| `participant_muted` | `ParticipantEventPayload` | `onMuted`, `media.onMuted` | 133 |
| `participant_unmuted` | `ParticipantEventPayload & { self?: boolean; }` | `onUnmuted` | 135 |
| `participant_force_muted` | `ParticipantEventPayload` | `onForceMuted` | 138 |
| `participant_force_mute_cleared` | `ParticipantEventPayload` | `onForceMuteCleared` | 139 |
| `participant_video_hidden` | `ParticipantEventPayload` | `onVideoHidden` | 140 |
| `participant_video_visible` | `ParticipantEventPayload` | `onVideoShown` | 141 |
| `participant_pinned` | `ParticipantEventPayload` | `onPinned` | 142 |
| `participant_unpinned` | `ParticipantEventPayload` | `onUnpinned` | 143 |
| `participant_spotlighted` | `ParticipantEventPayload` | `onSpotlightOn` | 144 |
| `participant_unspotlighted` | `ParticipantEventPayload` | `onSpotlightOff` | 145 |
| `voice_room.started` | `MediaEventBase & { status: MediaSessionStatus; started_at?: string; }` | `onVoiceRoomStarted` | 146 |
| `voice_room.updated` | `MediaEventBase & { session: MediaSession; }` | `onVoiceRoomUpdated` | 150 |
| `voice.participant_joined` | `VoiceParticipantEventPayload` | `onVoiceParticipantJoined` | 153 |
| `voice.hand_raised` | `VoiceParticipantEventPayload` | `onHandRaised` | 154 |
| `voice.hand_lowered` | `VoiceParticipantEventPayload` | `onHandLowered` | 155 |
| `voice.speaker_promoted` | `VoiceParticipantEventPayload` | `onSpeakerPromoted` | 156 |
| `voice.speaker_removed` | `VoiceParticipantEventPayload` | `onSpeakerRemoved` | 157 |
| `voice.muted` | `VoiceParticipantEventPayload` | `onMuted`, `media.onMuted` | 158 |
| `voice.unmuted` | `VoiceParticipantEventPayload` | `onUnmuted` | 159 |
| `voice.host_changed` | `ParticipantEventPayload & { new_host_participant_id: string; }` | `onVoiceHostChanged` | 160 |
| `voice.moderator_added` | `VoiceParticipantEventPayload` | `onModeratorAdded` | 163 |
| `voice.moderator_removed` | `VoiceParticipantEventPayload` | `onModeratorRemoved` | 164 |
| `breakout.created` | `MediaEventBase & { room: BreakoutRoomWithParticipants; }` | `onBreakoutUpdated` | 165 |
| `breakout.updated` | `MediaEventBase & { room: BreakoutRoom; }` | `onBreakoutUpdated` | 168 |
| `breakout.closed` | `MediaEventBase & { room_id: string; }` | `onBreakoutUpdated` | 171 |
| `breakout.deleted` | `MediaEventBase & { room_id: string; }` | `onBreakoutUpdated` | 174 |
| `breakout.participant_joined` | `MediaEventBase & { room_id: string; participant_id: string; }` | `onBreakoutParticipantMoved` | 177 |
| `breakout.participant_left` | `MediaEventBase & { room_id?: string; participant_id: string; returned?: boolean; }` | `onBreakoutParticipantMoved` | 182 |
| `waiting.participant_joined` | `ParticipantEventPayload & { entry: WaitingRoomEntry; }` | `onWaitingRoomUpdated` | 187 |
| `waiting.admitted` | `WaitingDecisionEventPayload` | `onWaitingRoomUpdated`, `onAdmitted` | 190 |
| `waiting.rejected` | `WaitingDecisionEventPayload` | `onWaitingRoomUpdated` | 191 |
| `waiting.banned` | `WaitingDecisionEventPayload` | `onWaitingRoomUpdated` | 192 |
| `attendance.joined` | `MediaEventBase & { participant_id: string; event: AttendanceEvent; }` | `onAttendanceUpdated` | 193 |
| `attendance.left` | `MediaEventBase & { participant_id: string; event: AttendanceEvent; duration_sec: number; }` | `onAttendanceUpdated` | 197 |
| `speaker_queue.updated` | `MediaEventBase & { queue: SpeakerQueueEntry[]; }` | `onSpeakerQueueUpdated` | 202 |
| `speaker_queue.promoted` | `MediaEventBase & { entry_id: string; participant_id: string; }` | `onSpeakerQueuePromoted` | 205 |
| `speaker_queue.done` | `MediaEventBase & { entry_id: string; participant_id: string; }` | `onSpeakerQueueDone` | 209 |
| `succession.offered` | `MediaEventBase & { offered_participant_id: string; }` | `onSuccessionOffered` | 214 |
| `succession.accepted` | `ParticipantEventPayload & { new_host_participant_id: string; }` | `onSuccessionAccepted` | 218 |
| `succession.declined` | `ParticipantEventPayload` | `onSuccessionDeclined` | 222 |
| `recording.consent_requested` | `MediaEventBase & { participant_id: string; }` | `onConsentRequested` | 224 |
| `recording.consent_updated` | `MediaEventBase & { participant_id: string \| null; consent_state: 'pending' \| 'granted' \| 'denied' \| 'withdrawn'; scope: string[]; }` | `onConsentUpdated` | 228 |
| `recording.started` | `MediaEventBase & { breakout_room_id?: string; }` | `onRecordingStarted` | 234 |
| `recording.stopped` | `MediaEventBase & { breakout_room_id?: string; }` | `onRecordingStopped` | 238 |
| `job.created` | `MediaEventBase & { job_id: string; job_type: string; }` | `onJobCreated` | 242 |
| `job.state_changed` | `MediaEventBase & { job_id: string; job_type: string; state: 'pending' \| 'claimed' \| 'running' \| 'done' \| 'failed' \| 'cancelled'; progress_pct: number \| null; }` | `onJobStateChanged` | 247 |
| `job.done` | `MediaEventBase & { job_id: string; job_type: string; result_ref: Record<string, unknown> \| null; }` | `onJobDone` | 254 |
| `job.failed` | `MediaEventBase & { job_id: string; job_type: string; error_message: string \| null; retry_count: number; }` | `onJobFailed` | 260 |
| `viewer.lease_expiring` | `MediaEventBase & { lease_token: string; expires_at: string; }` | `onViewerLeaseExpiring` | 267 |
| `e2ee.key_announced` | `MediaEventBase & { participant_id: string; epoch: number; algorithm: string; }` | `onE2EEKeyAnnounced` | 272 |
| `e2ee.epoch_changed` | `MediaEventBase & { participant_id: string; epoch: number; algorithm: string; }` | `onE2EEEpochChanged` | 278 |
| `rtmp.source_live` | `MediaEventBase & { rtmp_source_id: string; name: string; state?: import('./responses.js').RtmpState; }` | `onRtmpSourceLive` | 284 |
| `rtmp.source_ended` | `MediaEventBase & { rtmp_source_id: string; name: string; state?: import('./responses.js').RtmpState; }` | `onRtmpSourceEnded` | 290 |
| `ai.job_requested` | `MediaEventBase & { ai_job_id: string; purpose: string; }` | `onAIJobRequested` | 296 |
| `ai.job_cancelled` | `MediaEventBase & { ai_job_id: string; }` | `onAIJobCancelled` | 301 |
| `ai.job_completed` | `MediaEventBase & { ai_job_id: string; purpose: string; }` | `onAIJobCompleted` | 305 |
| `ai.job_failed` | `MediaEventBase & { ai_job_id: string; error_message?: string; }` | `onAIJobFailed` | 310 |
| `sip.leg_dialing` | `MediaEventBase & { sip_leg_id: string; direction: string; phone_number: string; }` | `onSipLegDialing` | 315 |
| `sip.leg_connected` | `MediaEventBase & { sip_leg_id: string; state?: import('./responses.js').SipLegState; }` | `onSipLegConnected` | 321 |
| `sip.leg_ended` | `MediaEventBase & { sip_leg_id: string; state?: import('./responses.js').SipLegState; }` | `onSipLegEnded` | 326 |
| `call.invited` | `MediaEventBase & { invite_id: string; invitee_id: string; deadline: string; }` | `onCallInvited` | 331 |
| `call.accepted` | `MediaEventBase & { invite_id: string; invitee_id: string; participant_id: string; }` | `onCallAccepted` | 337 |
| `call.declined` | `MediaEventBase & { invite_id: string; invitee_id: string; participant_id: string; }` | `onCallDeclined` | 343 |
| `call.missed` | `MediaEventBase & { invite_id: string; invitee_id: string; }` | `onCallMissed` | 349 |
| `call.cancelled` | `MediaEventBase` | `onCallCancelled` | 354 |

Declaration lines refer to `dist/src/media/events.d.ts`. Nested domain types such as `MediaParticipant` and `MediaSession` are in the [type inventory](../inventories/types.json).
