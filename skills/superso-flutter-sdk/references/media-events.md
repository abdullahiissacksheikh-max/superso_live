# Media room event catalog

Subscribe with `media.events(sessionId)` for all incoming frames, or `media.on(sessionId, name)` for one event. The tables list all 105 names declared in `MediaEvents.all`. The nine camera, microphone and screen decisions are also in `MediaEvents.permissionDecisions`.

Flutter uses a generic `MediaEvent` for every event. `event` uses `event` from the raw frame, then `type`, then an empty string. `data` is `Object?`, `raw` is the decoded map, and `dataAsMap` falls back to an empty map. Use `sessionId` and `participantId` to read the matching fields, `asParticipant` on participant events and `asSession` on session-update events. These typed projections decode the nested object when present and otherwise decode the data map. The package defines no event-specific payload validator.

See [media transport and lifecycle](media.md) and the [machine-readable inventory](../inventories/media-contracts.json).

| Event | Dart constant | Bundled description | Source line |
|---|---|---|---:|
| `session_started` | `MediaSessionEvents.started` | The session transitioned to live. | 17 |
| `session_updated` | `MediaSessionEvents.updated` | The session configuration changed (`{session}`). | 20 |
| `session_ended` | `MediaSessionEvents.ended` | The session ended (`{ended_reason}`). | 23 |
| `session_archived` | `MediaSessionEvents.archived` | The session was archived. | 26 |
| `room_empty` | `MediaSessionEvents.roomEmpty` | The last participant left. | 29 |
| `host_left` | `MediaSessionEvents.hostLeft` | The last privileged participant left (`{host_left_at, timeout_sec}`). | 32 |
| `host_returned` | `MediaSessionEvents.hostReturned` | A privileged participant came back before the timeout. | 35 |
| `participant_joined` | `MediaParticipantEvents.joined` | A participant joined. | 41 |
| `participant_left` | `MediaParticipantEvents.left` | A participant left (`{duration_sec}`). | 44 |
| `participant_reconnected` | `MediaParticipantEvents.reconnected` | A participant reconnected within the grace window. | 47 |
| `participant_kicked` | `MediaParticipantEvents.kicked` | A host kicked a participant. | 50 |
| `participant_banned` | `MediaParticipantEvents.banned` | A host banned a participant. | 53 |
| `participant_media_state_changed` | `MediaParticipantEvents.mediaStateChanged` | Camera / microphone / screen state changed. | 56 |
| `participant_speaking_changed` | `MediaParticipantEvents.speakingChanged` | Speaking state changed (`{participant_id, is_speaking, audio_level, last_spoke_at}`). | 60 |
| `participant_state_changed` | `MediaParticipantEvents.stateChanged` | The participant's stage state changed. | 63 |
| `participant_role_changed` | `MediaParticipantEvents.roleChanged` | The participant's classroom role changed (`{role}`). | 66 |
| `participant_promoted` | `MediaParticipantEvents.promoted` | A participant was promoted to publisher. | 69 |
| `participant_demoted` | `MediaParticipantEvents.demoted` | A participant was demoted to viewer. | 72 |
| `participant_muted` | `MediaParticipantEvents.muted` | A participant was muted. | 75 |
| `participant_unmuted` | `MediaParticipantEvents.unmuted` | A participant was unmuted. | 78 |
| `participant_force_muted` | `MediaParticipantEvents.forceMuted` | A participant was force-muted. | 81 |
| `participant_force_mute_cleared` | `MediaParticipantEvents.forceMuteCleared` | A force-mute was cleared. | 84 |
| `participant_video_hidden` | `MediaParticipantEvents.videoHidden` | A participant's video was hidden. | 87 |
| `participant_video_visible` | `MediaParticipantEvents.videoVisible` | A participant's video was restored. | 90 |
| `participant_pinned` | `MediaParticipantEvents.pinned` | A participant was pinned. | 93 |
| `participant_unpinned` | `MediaParticipantEvents.unpinned` | A participant was unpinned. | 96 |
| `participant_spotlighted` | `MediaParticipantEvents.spotlighted` | A participant was spotlighted. | 99 |
| `participant_unspotlighted` | `MediaParticipantEvents.unspotlighted` | A participant's spotlight was removed. | 102 |
| `participant_requested_stage` | `MediaStageEvents.requested` | A participant requested the stage. | 108 |
| `participant_cancelled_request` | `MediaStageEvents.cancelled` | A participant cancelled a pending request. | 111 |
| `participant_stage_approved` | `MediaStageEvents.approved` | A stage request was approved. | 114 |
| `participant_stage_rejected` | `MediaStageEvents.rejected` | A stage request was rejected. | 117 |
| `participant_invited_to_stage` | `MediaStageEvents.invited` | A host invited a participant onto the stage. | 120 |
| `participant_invite_accepted` | `MediaStageEvents.inviteAccepted` | A participant accepted a stage invitation. | 123 |
| `participant_invite_declined` | `MediaStageEvents.inviteDeclined` | A participant declined a stage invitation. | 126 |
| `participant_removed_stage` | `MediaStageEvents.removed` | A participant was removed from the stage. | 129 |
| `camera_requested` | `MediaPermissionEvents.cameraRequested` | A participant requested camera access. | 135 |
| `microphone_requested` | `MediaPermissionEvents.microphoneRequested` | A participant requested microphone access. | 138 |
| `screen_requested` | `MediaPermissionEvents.screenRequested` | A participant requested screen-share access. | 141 |
| `camera_permission_granted` | `MediaPermissionEvents.cameraGranted` | Camera access was granted. | 144 |
| `camera_permission_revoked` | `MediaPermissionEvents.cameraRevoked` | Camera access was revoked. | 147 |
| `camera_permission_rejected` | `MediaPermissionEvents.cameraRejected` | A camera request was rejected. | 150 |
| `microphone_permission_granted` | `MediaPermissionEvents.microphoneGranted` | Microphone access was granted. | 153 |
| `microphone_permission_revoked` | `MediaPermissionEvents.microphoneRevoked` | Microphone access was revoked. | 156 |
| `microphone_permission_rejected` | `MediaPermissionEvents.microphoneRejected` | A microphone request was rejected. | 159 |
| `screen_permission_granted` | `MediaPermissionEvents.screenGranted` | Screen-share access was granted. | 162 |
| `screen_permission_revoked` | `MediaPermissionEvents.screenRevoked` | Screen-share access was revoked. | 165 |
| `screen_permission_rejected` | `MediaPermissionEvents.screenRejected` | A screen-share request was rejected. | 168 |
| `screen_share_started` | `MediaPermissionEvents.screenShareStarted` | A screen share started (real labelled track). | 171 |
| `screen_share_stopped` | `MediaPermissionEvents.screenShareStopped` | A screen share stopped. | 174 |
| `voice_room.started` | `MediaVoiceEvents.roomStarted` | The voice room started. | 180 |
| `voice_room.updated` | `MediaVoiceEvents.roomUpdated` | The voice room configuration changed (`{session}`). | 183 |
| `voice.participant_joined` | `MediaVoiceEvents.participantJoined` | A participant joined the voice room. | 186 |
| `voice.hand_raised` | `MediaVoiceEvents.handRaised` | A hand was raised. | 189 |
| `voice.hand_lowered` | `MediaVoiceEvents.handLowered` | A hand was lowered. | 192 |
| `voice.speaker_promoted` | `MediaVoiceEvents.speakerPromoted` | A participant was promoted to speaker. | 195 |
| `voice.speaker_removed` | `MediaVoiceEvents.speakerRemoved` | A speaker was moved back to listener. | 198 |
| `voice.muted` | `MediaVoiceEvents.muted` | A participant was muted. | 201 |
| `voice.unmuted` | `MediaVoiceEvents.unmuted` | A participant was unmuted. | 204 |
| `voice.host_changed` | `MediaVoiceEvents.hostChanged` | The host changed. | 207 |
| `voice.moderator_added` | `MediaVoiceEvents.moderatorAdded` | A moderator was added. | 210 |
| `voice.moderator_removed` | `MediaVoiceEvents.moderatorRemoved` | A moderator was removed. | 213 |
| `breakout.created` | `MediaRoomEvents.breakoutCreated` | A breakout room was created (`{room}`). | 219 |
| `breakout.updated` | `MediaRoomEvents.breakoutUpdated` | A breakout room was renamed (`{room}`). | 222 |
| `breakout.closed` | `MediaRoomEvents.breakoutClosed` | A breakout room was closed. | 225 |
| `breakout.deleted` | `MediaRoomEvents.breakoutDeleted` | A breakout room was deleted (`{room_id}`). | 228 |
| `breakout.participant_joined` | `MediaRoomEvents.breakoutParticipantJoined` | A participant joined a breakout room (`{room_id}`). | 231 |
| `breakout.participant_left` | `MediaRoomEvents.breakoutParticipantLeft` | A participant left a breakout room (`{room_id}`). | 234 |
| `waiting.participant_joined` | `MediaRoomEvents.waitingJoined` | A participant entered the waiting room. | 237 |
| `waiting.admitted` | `MediaRoomEvents.waitingAdmitted` | A waiting participant was admitted. | 240 |
| `waiting.rejected` | `MediaRoomEvents.waitingRejected` | A waiting participant was rejected. | 243 |
| `waiting.banned` | `MediaRoomEvents.waitingBanned` | A waiting participant was banned. | 246 |
| `attendance.joined` | `MediaAttendanceEvents.joined` | Attendance recorded on join. | 252 |
| `attendance.left` | `MediaAttendanceEvents.left` | Attendance recorded on leave. | 255 |
| `speaker_queue.updated` | `MediaSpeakerQueueEvents.updated` | The queue changed (`{queue}`). | 261 |
| `speaker_queue.promoted` | `MediaSpeakerQueueEvents.promoted` | A speaker was promoted from the queue. | 264 |
| `speaker_queue.done` | `MediaSpeakerQueueEvents.done` | A speaker's turn ended. | 267 |
| `succession.offered` | `MediaSuccessionEvents.offered` | A succession offer was sent to a candidate (`{participant}`). | 273 |
| `succession.accepted` | `MediaSuccessionEvents.accepted` | A succession offer was accepted; a new host is now set (`{participant}`). | 276 |
| `succession.declined` | `MediaSuccessionEvents.declined` | A succession offer was declined (`{participant}`). | 279 |
| `recording.consent_requested` | `MediaRecordingEvents.consentRequested` | Wire event for recording consent requested. | 285 |
| `recording.consent_updated` | `MediaRecordingEvents.consentUpdated` | Wire event for recording consent updated. | 287 |
| `recording.started` | `MediaRecordingEvents.started` | The server started capturing: show participants that they are recorded. | 290 |
| `recording.stopped` | `MediaRecordingEvents.stopped` | Wire event for recording stopped. | 292 |
| `job.created` | `MediaJobEvents.created` | Wire event for job created. | 298 |
| `job.state_changed` | `MediaJobEvents.stateChanged` | Wire event for job state changed. | 300 |
| `job.done` | `MediaJobEvents.done` | Wire event for job done. | 302 |
| `job.failed` | `MediaJobEvents.failed` | Wire event for job failed. | 304 |
| `viewer.lease_expiring` | `MediaViewerEvents.leaseExpiring` | Wire event for viewer lease expiring. | 310 |
| `call.invited` | `MediaCallEvents.invited` | An invitee received a ring invitation (`{invite_id, caller_name, ring_deadline}`). | 316 |
| `call.accepted` | `MediaCallEvents.accepted` | An invitee accepted the call (`{invite_id, invitee_id}`). | 319 |
| `call.declined` | `MediaCallEvents.declined` | An invitee declined the call (`{invite_id, invitee_id}`). | 322 |
| `call.missed` | `MediaCallEvents.missed` | A pending invite passed its ring deadline (`{invite_id, invitee_id}`). | 325 |
| `call.cancelled` | `MediaCallEvents.cancelled` | The call session was terminated before acceptance (`{invite_id}`). | 328 |
| `e2ee.key_announced` | `MediaE2EEEvents.keyAnnounced` | Wire event for e2ee key announced. | 468 |
| `e2ee.epoch_changed` | `MediaE2EEEvents.epochChanged` | Wire event for e2ee epoch changed. | 470 |
| `rtmp.source_live` | `MediaRtmpEvents.sourceLive` | Wire event for rtmp source live. | 476 |
| `rtmp.source_ended` | `MediaRtmpEvents.sourceEnded` | Wire event for rtmp source ended. | 478 |
| `ai.job_requested` | `MediaAIJobEvents.jobRequested` | Wire event for ai job requested. | 484 |
| `ai.job_cancelled` | `MediaAIJobEvents.jobCancelled` | Wire event for ai job cancelled. | 486 |
| `ai.job_completed` | `MediaAIJobEvents.jobCompleted` | Wire event for ai job completed. | 488 |
| `ai.job_failed` | `MediaAIJobEvents.jobFailed` | Wire event for ai job failed. | 490 |
| `sip.leg_dialing` | `MediaSipEvents.legDialing` | Wire event for sip leg dialing. | 496 |
| `sip.leg_connected` | `MediaSipEvents.legConnected` | Wire event for sip leg connected. | 498 |
| `sip.leg_ended` | `MediaSipEvents.legEnded` | Wire event for sip leg ended. | 500 |

Source lines refer to `lib/src/media/media_events.dart`. The decoder and projections are in `lib/src/media/media_module.dart:2549–2609` (0.8.0).
