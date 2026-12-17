# Dual SDK parity at 0.7.0

Both published SDKs bind the same **105 fixed Media HTTP method/path pairs**. The classes below identify the actual operation even where the navigation differs. Paths are relative to the versioned SDK base. Join, for example, has the same admission route in both SDKs, while leave belongs to different modules. Each link leads to its exact published signature and types. Aliases, local controls and streams follow the HTTP table. Backend enforcement and actual RTC outcomes require separate evidence.

| HTTP contract | JavaScript | Flutter |
|---|---|---|
| `DELETE /media/sessions/:sessionId` | [`SessionsModule.delete`](../../../../skills/superso-sdk/references/api/media/sessions.md) | [`MediaSessionsModule.cancel`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `DELETE /media/sessions/:sessionId/breakout-rooms/:roomId` | [`BreakoutRoomsModule.remove`](../../../../skills/superso-sdk/references/api/media/breakout-rooms.md) | [`MediaBreakoutRoomsModule.delete`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `DELETE /media/sessions/:sessionId/speaker-queue/:participantId` | [`SpeakerQueueModule.leave`](../../../../skills/superso-sdk/references/api/media/speaker-queue.md) | [`MediaSpeakerQueueModule.leave`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `DELETE /media/sessions/:sessionId/speaker-queue/entries/:entryId` | [`SpeakerQueueModule.remove`](../../../../skills/superso-sdk/references/api/media/speaker-queue.md) | [`MediaSpeakerQueueModule.remove`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `GET /media/overview` | [`MediaAnalyticsModule.overview`](../../../../skills/superso-sdk/references/api/media/analytics.md) | [`MediaModule.overview`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `GET /media/participants` | [`ParticipantsModule.list`](../../../../skills/superso-sdk/references/api/media/participants.md) | [`MediaParticipantsModule.list`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `GET /media/participants/:participantId` | [`ParticipantsModule.get`](../../../../skills/superso-sdk/references/api/media/participants.md) | [`MediaParticipantsModule.get`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `GET /media/sessions` | [`SessionsModule.list`](../../../../skills/superso-sdk/references/api/media/sessions.md) | [`MediaSessionsModule.list`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `GET /media/sessions/:sessionId` | [`SessionsModule.get`](../../../../skills/superso-sdk/references/api/media/sessions.md) | [`MediaSessionsModule.get`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `GET /media/sessions/:sessionId/attendance` | [`AttendanceModule.summary`](../../../../skills/superso-sdk/references/api/media/attendance.md) | [`MediaAttendanceModule.summary`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `GET /media/sessions/:sessionId/attendance/events` | [`AttendanceModule.events`](../../../../skills/superso-sdk/references/api/media/attendance.md) | [`MediaAttendanceModule.events`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `GET /media/sessions/:sessionId/breakout-rooms` | [`BreakoutRoomsModule.list`](../../../../skills/superso-sdk/references/api/media/breakout-rooms.md) | [`MediaBreakoutRoomsModule.list`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `GET /media/sessions/:sessionId/breakout-rooms/:roomId` | [`BreakoutRoomsModule.get`](../../../../skills/superso-sdk/references/api/media/breakout-rooms.md) | [`MediaBreakoutRoomsModule.get`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `GET /media/sessions/:sessionId/participants` | [`SessionsModule.participants`](../../../../skills/superso-sdk/references/api/media/sessions.md) | [`MediaSessionsModule.participants`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `GET /media/sessions/:sessionId/participants/:participantId` | [`SessionsModule.getParticipant`](../../../../skills/superso-sdk/references/api/media/sessions.md) | [`MediaSessionsModule.getParticipant`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `GET /media/sessions/:sessionId/permission-audit` | [`PermissionsModule.audit`](../../../../skills/superso-sdk/references/api/media/permissions.md) | [`MediaPermissionsModule.audit`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `GET /media/sessions/:sessionId/permission-requests` | [`PermissionsModule.listRequests`](../../../../skills/superso-sdk/references/api/media/permissions.md) | [`MediaPermissionsModule.listRequests`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `GET /media/sessions/:sessionId/speaker-queue` | [`SpeakerQueueModule.list`](../../../../skills/superso-sdk/references/api/media/speaker-queue.md) | [`MediaSpeakerQueueModule.list`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `GET /media/sessions/:sessionId/speakers` | [`SpeakersModule.list`](../../../../skills/superso-sdk/references/api/media/speakers.md) | [`MediaSessionsModule.speakers`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `GET /media/sessions/:sessionId/timeline` | [`SessionsModule.timeline`](../../../../skills/superso-sdk/references/api/media/sessions.md) | [`MediaSessionsModule.timeline`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `GET /media/sessions/:sessionId/tracks` | [`SessionsModule.tracks`](../../../../skills/superso-sdk/references/api/media/sessions.md) | [`MediaSessionsModule.tracks`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `GET /media/sessions/:sessionId/waiting-room/:entryId` | [`WaitingRoomModule.status`](../../../../skills/superso-sdk/references/api/media/waiting-room.md) | [`MediaWaitingRoomModule.status`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `GET /media/sessions/:sessionId/waiting-room/queue` | [`WaitingRoomModule.queue`](../../../../skills/superso-sdk/references/api/media/waiting-room.md) | [`MediaWaitingRoomModule.queue`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `GET /media/sessions/by-join-token` | [`SessionsModule.resolveJoinToken`](../../../../skills/superso-sdk/references/api/media/sessions.md) | [`MediaSessionsModule.byJoinToken`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `GET /media/settings` | [`SettingsModule.get`](../../../../skills/superso-sdk/references/api/media/settings.md) | [`MediaModule.getSettings`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `GET /media/usage` | [`UsageModule.get`](../../../../skills/superso-sdk/references/api/media/usage.md) | [`MediaModule.usage`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `GET /media/voice-rooms` | [`VoiceRoomsModule.list`](../../../../skills/superso-sdk/references/api/media/voice-rooms.md) | [`MediaVoiceRoomsModule.list`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `GET /media/voice-rooms/:roomId` | [`VoiceRoomsModule.get`](../../../../skills/superso-sdk/references/api/media/voice-rooms.md) | [`MediaVoiceRoomsModule.get`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `GET /media/voice-rooms/:roomId/participants` | [`VoiceRoomsModule.participants`](../../../../skills/superso-sdk/references/api/media/voice-rooms.md) | [`MediaVoiceRoomsModule.participants`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `PATCH /media/participants/:participantId/telemetry` | [`TelemetryModule.push`](../../../../skills/superso-sdk/references/api/media/telemetry.md) | [`MediaParticipantsModule.pushTelemetry`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `PATCH /media/sessions/:sessionId` | [`SessionsModule.update`](../../../../skills/superso-sdk/references/api/media/sessions.md) | [`MediaSessionsModule.update`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `PATCH /media/sessions/:sessionId/breakout-rooms/:roomId` | [`BreakoutRoomsModule.update`](../../../../skills/superso-sdk/references/api/media/breakout-rooms.md) | [`MediaBreakoutRoomsModule.update`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `PATCH /media/sessions/:sessionId/participants/:participantId/media-state` | [`ParticipantsModule.updateMediaState`](../../../../skills/superso-sdk/references/api/media/participants.md) | [`MediaSessionsModule.updateMediaState`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `PATCH /media/sessions/:sessionId/speaker-queue/entries/:entryId/priority` | [`SpeakerQueueModule.setPriority`](../../../../skills/superso-sdk/references/api/media/speaker-queue.md) | [`MediaSpeakerQueueModule.setPriority`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `PATCH /media/voice-rooms/:roomId` | [`VoiceRoomsModule.update`](../../../../skills/superso-sdk/references/api/media/voice-rooms.md) | [`MediaVoiceRoomsModule.update`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions` | [`SessionsModule.create`](../../../../skills/superso-sdk/references/api/media/sessions.md) | [`MediaSessionsModule.create`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/breakout-rooms` | [`BreakoutRoomsModule.create`](../../../../skills/superso-sdk/references/api/media/breakout-rooms.md) | [`MediaBreakoutRoomsModule.create`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/breakout-rooms/:roomId/close` | [`BreakoutRoomsModule.close`](../../../../skills/superso-sdk/references/api/media/breakout-rooms.md) | [`MediaBreakoutRoomsModule.close`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/breakout-rooms/:roomId/participants/:participantId/move` | [`BreakoutRoomsModule.move`](../../../../skills/superso-sdk/references/api/media/breakout-rooms.md) | [`MediaBreakoutRoomsModule.move`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/breakout-rooms/close-all` | [`BreakoutRoomsModule.closeAll`](../../../../skills/superso-sdk/references/api/media/breakout-rooms.md) | [`MediaBreakoutRoomsModule.closeAll`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/breakout-rooms/participants/:participantId/return` | [`BreakoutRoomsModule.returnToMain`](../../../../skills/superso-sdk/references/api/media/breakout-rooms.md) | [`MediaBreakoutRoomsModule.returnToMain`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/end` | [`SessionsModule.end`](../../../../skills/superso-sdk/references/api/media/sessions.md) | [`MediaSessionsModule.end`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/join` | [`SessionsModule.join`](../../../../skills/superso-sdk/references/api/media/sessions.md) | [`MediaSessionsModule.join`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/accept-stage-invite` | [`PermissionsModule.acceptStageInvite`](../../../../skills/superso-sdk/references/api/media/permissions.md) | [`MediaPermissionsModule.acceptStageInvite`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/approve-camera` | [`ModerationModule.approveCamera`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.approveCamera`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/approve-microphone` | [`ModerationModule.approveMicrophone`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.approveMicrophone`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/approve-screen` | [`ModerationModule.approveScreen`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.approveScreen`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/approve-stage` | [`ModerationModule.approveStageRequest`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.approveStageRequest`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/assign-role` | [`ModerationModule.assignRole`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.assignRole`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/ban` | [`ModerationModule.ban`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.ban`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/cancel-request` | [`PermissionsModule.cancelRequest`](../../../../skills/superso-sdk/references/api/media/permissions.md) | [`MediaPermissionsModule.cancelRequest`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/cancel-stage-request` | [`PermissionsModule.cancelStageRequest`](../../../../skills/superso-sdk/references/api/media/permissions.md) | [`MediaPermissionsModule.cancelStageRequest`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/clear-force-mute` | [`ModerationModule.clearForceMute`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.clearForceMute`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/decline-stage-invite` | [`PermissionsModule.declineStageInvite`](../../../../skills/superso-sdk/references/api/media/permissions.md) | [`MediaPermissionsModule.declineStageInvite`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/demote` | [`ModerationModule.demote`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.demote`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/force-mute` | [`ModerationModule.forceMute`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.forceMute`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/hide-video` | [`ModerationModule.hideVideo`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.hideVideo`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/invite-to-stage` | [`ModerationModule.inviteToStage`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.inviteToStage`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/kick` | [`ModerationModule.kick`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.kick`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/leave` | [`ParticipantsModule.leave`](../../../../skills/superso-sdk/references/api/media/participants.md) | [`MediaSessionsModule.leave`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/mute` | [`ModerationModule.mute`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.mute`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/pin` | [`ModerationModule.pin`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.pin`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/promote` | [`ModerationModule.promote`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.promote`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/reject-camera` | [`ModerationModule.rejectCamera`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.rejectCamera`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/reject-microphone` | [`ModerationModule.rejectMicrophone`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.rejectMicrophone`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/reject-screen` | [`ModerationModule.rejectScreen`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.rejectScreen`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/reject-stage` | [`ModerationModule.rejectStageRequest`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.rejectStageRequest`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/remove-from-stage` | [`ModerationModule.removeFromStage`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.removeFromStage`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/request-camera` | [`PermissionsModule.requestCamera`](../../../../skills/superso-sdk/references/api/media/permissions.md) | [`MediaPermissionsModule.requestCamera`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/request-microphone` | [`PermissionsModule.requestMicrophone`](../../../../skills/superso-sdk/references/api/media/permissions.md) | [`MediaPermissionsModule.requestMicrophone`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/request-screen` | [`PermissionsModule.requestScreen`](../../../../skills/superso-sdk/references/api/media/permissions.md) | [`MediaPermissionsModule.requestScreen`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/request-stage` | [`PermissionsModule.requestStage`](../../../../skills/superso-sdk/references/api/media/permissions.md) | [`MediaPermissionsModule.requestStage`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/revoke-camera` | [`ModerationModule.revokeCamera`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.revokeCamera`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/revoke-microphone` | [`ModerationModule.revokeMicrophone`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.revokeMicrophone`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/revoke-screen` | [`ModerationModule.revokeScreen`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.revokeScreen`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/show-video` | [`ModerationModule.showVideo`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.showVideo`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/spotlight` | [`ModerationModule.spotlight`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.spotlight`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/stop-screen-share` | [`PermissionsModule.stopScreenShare`](../../../../skills/superso-sdk/references/api/media/permissions.md) | [`MediaPermissionsModule.stopScreenShare`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/unmute` | [`ModerationModule.unmute`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.unmute`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/unpin` | [`ModerationModule.unpin`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.unpin`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/participants/:participantId/unspotlight` | [`ModerationModule.unspotlight`](../../../../skills/superso-sdk/references/api/media/moderation.md) | [`MediaModerationModule.unspotlight`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/speaker-queue` | [`SpeakerQueueModule.join`](../../../../skills/superso-sdk/references/api/media/speaker-queue.md) | [`MediaSpeakerQueueModule.join`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/speaker-queue/entries/:entryId/end` | [`SpeakerQueueModule.endTurn`](../../../../skills/superso-sdk/references/api/media/speaker-queue.md) | [`MediaSpeakerQueueModule.endTurn`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/speaker-queue/promote` | [`SpeakerQueueModule.promote`](../../../../skills/superso-sdk/references/api/media/speaker-queue.md) | [`MediaSpeakerQueueModule.promote`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/start` | [`SessionsModule.start`](../../../../skills/superso-sdk/references/api/media/sessions.md) | [`MediaSessionsModule.start`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/waiting-room/:entryId/admit` | [`WaitingRoomModule.admit`](../../../../skills/superso-sdk/references/api/media/waiting-room.md) | [`MediaWaitingRoomModule.admit`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/waiting-room/:entryId/ban` | [`WaitingRoomModule.ban`](../../../../skills/superso-sdk/references/api/media/waiting-room.md) | [`MediaWaitingRoomModule.ban`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/waiting-room/:entryId/reject` | [`WaitingRoomModule.reject`](../../../../skills/superso-sdk/references/api/media/waiting-room.md) | [`MediaWaitingRoomModule.reject`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/sessions/:sessionId/waiting-room/admit-all` | [`WaitingRoomModule.admitAll`](../../../../skills/superso-sdk/references/api/media/waiting-room.md) | [`MediaWaitingRoomModule.admitAll`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/voice-rooms` | [`VoiceRoomsModule.create`](../../../../skills/superso-sdk/references/api/media/voice-rooms.md) | [`MediaVoiceRoomsModule.create`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/voice-rooms/:roomId/end` | [`VoiceRoomsModule.end`](../../../../skills/superso-sdk/references/api/media/voice-rooms.md) | [`MediaVoiceRoomsModule.end`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/voice-rooms/:roomId/join` | [`VoiceRoomsModule.join`](../../../../skills/superso-sdk/references/api/media/voice-rooms.md) | [`MediaVoiceRoomsModule.join`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/voice-rooms/:roomId/participants/:participantId/accept-hand` | [`VoiceRoomsModule.acceptHand`](../../../../skills/superso-sdk/references/api/media/voice-rooms.md) | [`MediaVoiceRoomsModule.acceptHand`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/voice-rooms/:roomId/participants/:participantId/add-moderator` | [`VoiceRoomsModule.addModerator`](../../../../skills/superso-sdk/references/api/media/voice-rooms.md) | [`MediaVoiceRoomsModule.addModerator`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/voice-rooms/:roomId/participants/:participantId/demote` | [`VoiceRoomsModule.demote`](../../../../skills/superso-sdk/references/api/media/voice-rooms.md) | [`MediaVoiceRoomsModule.demote`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/voice-rooms/:roomId/participants/:participantId/lower-hand` | [`VoiceRoomsModule.lowerHand`](../../../../skills/superso-sdk/references/api/media/voice-rooms.md) | [`MediaVoiceRoomsModule.lowerHand`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/voice-rooms/:roomId/participants/:participantId/mute` | [`VoiceRoomsModule.mute`](../../../../skills/superso-sdk/references/api/media/voice-rooms.md) | [`MediaVoiceRoomsModule.mute`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/voice-rooms/:roomId/participants/:participantId/promote` | [`VoiceRoomsModule.promote`](../../../../skills/superso-sdk/references/api/media/voice-rooms.md) | [`MediaVoiceRoomsModule.promote`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/voice-rooms/:roomId/participants/:participantId/raise-hand` | [`VoiceRoomsModule.raiseHand`](../../../../skills/superso-sdk/references/api/media/voice-rooms.md) | [`MediaVoiceRoomsModule.raiseHand`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/voice-rooms/:roomId/participants/:participantId/reject-hand` | [`VoiceRoomsModule.rejectHand`](../../../../skills/superso-sdk/references/api/media/voice-rooms.md) | [`MediaVoiceRoomsModule.rejectHand`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/voice-rooms/:roomId/participants/:participantId/remove-moderator` | [`VoiceRoomsModule.removeModerator`](../../../../skills/superso-sdk/references/api/media/voice-rooms.md) | [`MediaVoiceRoomsModule.removeModerator`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/voice-rooms/:roomId/participants/:participantId/unmute` | [`VoiceRoomsModule.unmute`](../../../../skills/superso-sdk/references/api/media/voice-rooms.md) | [`MediaVoiceRoomsModule.unmute`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/voice-rooms/:roomId/start` | [`VoiceRoomsModule.start`](../../../../skills/superso-sdk/references/api/media/voice-rooms.md) | [`MediaVoiceRoomsModule.start`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `POST /media/voice-rooms/:roomId/transfer-host` | [`VoiceRoomsModule.transferHost`](../../../../skills/superso-sdk/references/api/media/voice-rooms.md) | [`MediaVoiceRoomsModule.transferHost`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |
| `PUT /media/settings` | [`SettingsModule.update`](../../../../skills/superso-sdk/references/api/media/settings.md) | [`MediaModule.updateSettings`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) |

## Room events

The published catalogs agree on 77 wire names. JavaScript supports named callbacks where listed and a generic event subscription for every name. Flutter uses its generic filtered stream and the constant in the final column. Delivery alone cannot authorize an action or confirm a change. Payload fields and decoder differences are in the [JS event guide](../../../../skills/superso-sdk/references/media-events.md) and [Flutter event guide](../../../../skills/superso-flutter-sdk/references/media-events.md).

| Wire name | Additional JS convenience callbacks | Flutter constant passed to media.on |
|---|---|---|
| `session_started` | `onSessionStarted`, `media.onSessionStarted` | `MediaSessionEvents.started` |
| `session_updated` | `onSessionUpdated` | `MediaSessionEvents.updated` |
| `session_ended` | `onSessionEnded`, `media.onSessionEnded` | `MediaSessionEvents.ended` |
| `session_archived` | `onSessionArchived` | `MediaSessionEvents.archived` |
| `room_empty` | `onRoomEmpty` | `MediaSessionEvents.roomEmpty` |
| `host_left` | `onHostLeft` | `MediaSessionEvents.hostLeft` |
| `host_returned` | `onHostReturned` | `MediaSessionEvents.hostReturned` |
| `participant_joined` | `onParticipantJoined`, `media.onParticipantJoined` | `MediaParticipantEvents.joined` |
| `participant_left` | `onParticipantLeft`, `media.onParticipantLeft` | `MediaParticipantEvents.left` |
| `participant_reconnected` | `onParticipantReconnected` | `MediaParticipantEvents.reconnected` |
| `participant_kicked` | `onKicked` | `MediaParticipantEvents.kicked` |
| `participant_banned` | `onBanned` | `MediaParticipantEvents.banned` |
| `participant_media_state_changed` | `onMediaStateChanged` | `MediaParticipantEvents.mediaStateChanged` |
| `participant_speaking_changed` | `onSpeakingChanged` | `MediaParticipantEvents.speakingChanged` |
| `participant_state_changed` | `onParticipantStateChanged` | `MediaParticipantEvents.stateChanged` |
| `participant_role_changed` | `onRoleChanged` | `MediaParticipantEvents.roleChanged` |
| `participant_requested_stage` | `onStageRequested` | `MediaStageEvents.requested` |
| `participant_cancelled_request` | `onRequestCancelled` | `MediaStageEvents.cancelled` |
| `participant_stage_approved` | `onStageApproved` | `MediaStageEvents.approved` |
| `participant_stage_rejected` | `onStageRejected` | `MediaStageEvents.rejected` |
| `participant_invited_to_stage` | `onInvitedToStage` | `MediaStageEvents.invited` |
| `participant_invite_accepted` | `onStageInviteAccepted` | `MediaStageEvents.inviteAccepted` |
| `participant_invite_declined` | `onStageInviteDeclined` | `MediaStageEvents.inviteDeclined` |
| `participant_removed_stage` | `onRemovedFromStage` | `MediaStageEvents.removed` |
| `participant_promoted` | `onPromoted` | `MediaParticipantEvents.promoted` |
| `participant_demoted` | `onDemoted` | `MediaParticipantEvents.demoted` |
| `camera_requested` | `onCameraRequested` | `MediaPermissionEvents.cameraRequested` |
| `microphone_requested` | `onMicrophoneRequested` | `MediaPermissionEvents.microphoneRequested` |
| `screen_requested` | `onScreenRequested` | `MediaPermissionEvents.screenRequested` |
| `camera_permission_granted` | `onCameraPermissionGranted` | `MediaPermissionEvents.cameraGranted` |
| `camera_permission_revoked` | `onCameraPermissionRevoked` | `MediaPermissionEvents.cameraRevoked` |
| `camera_permission_rejected` | `onCameraPermissionRejected` | `MediaPermissionEvents.cameraRejected` |
| `microphone_permission_granted` | `onMicrophonePermissionGranted` | `MediaPermissionEvents.microphoneGranted` |
| `microphone_permission_revoked` | `onMicrophonePermissionRevoked` | `MediaPermissionEvents.microphoneRevoked` |
| `microphone_permission_rejected` | `onMicrophonePermissionRejected` | `MediaPermissionEvents.microphoneRejected` |
| `screen_permission_granted` | `onScreenPermissionGranted` | `MediaPermissionEvents.screenGranted` |
| `screen_permission_revoked` | `onScreenPermissionRevoked` | `MediaPermissionEvents.screenRevoked` |
| `screen_permission_rejected` | `onScreenPermissionRejected` | `MediaPermissionEvents.screenRejected` |
| `screen_share_started` | `onScreenStarted` | `MediaPermissionEvents.screenShareStarted` |
| `screen_share_stopped` | `onScreenStopped` | `MediaPermissionEvents.screenShareStopped` |
| `participant_muted` | `onMuted`, `media.onMuted` | `MediaParticipantEvents.muted` |
| `participant_unmuted` | `onUnmuted` | `MediaParticipantEvents.unmuted` |
| `participant_force_muted` | `onForceMuted` | `MediaParticipantEvents.forceMuted` |
| `participant_force_mute_cleared` | `onForceMuteCleared` | `MediaParticipantEvents.forceMuteCleared` |
| `participant_video_hidden` | `onVideoHidden` | `MediaParticipantEvents.videoHidden` |
| `participant_video_visible` | `onVideoShown` | `MediaParticipantEvents.videoVisible` |
| `participant_pinned` | `onPinned` | `MediaParticipantEvents.pinned` |
| `participant_unpinned` | `onUnpinned` | `MediaParticipantEvents.unpinned` |
| `participant_spotlighted` | `onSpotlightOn` | `MediaParticipantEvents.spotlighted` |
| `participant_unspotlighted` | `onSpotlightOff` | `MediaParticipantEvents.unspotlighted` |
| `voice_room.started` | `onVoiceRoomStarted` | `MediaVoiceEvents.roomStarted` |
| `voice_room.updated` | `onVoiceRoomUpdated` | `MediaVoiceEvents.roomUpdated` |
| `voice.participant_joined` | `onVoiceParticipantJoined` | `MediaVoiceEvents.participantJoined` |
| `voice.hand_raised` | `onHandRaised` | `MediaVoiceEvents.handRaised` |
| `voice.hand_lowered` | `onHandLowered` | `MediaVoiceEvents.handLowered` |
| `voice.speaker_promoted` | `onSpeakerPromoted` | `MediaVoiceEvents.speakerPromoted` |
| `voice.speaker_removed` | `onSpeakerRemoved` | `MediaVoiceEvents.speakerRemoved` |
| `voice.muted` | `onMuted`, `media.onMuted` | `MediaVoiceEvents.muted` |
| `voice.unmuted` | `onUnmuted` | `MediaVoiceEvents.unmuted` |
| `voice.host_changed` | `onVoiceHostChanged` | `MediaVoiceEvents.hostChanged` |
| `voice.moderator_added` | `onModeratorAdded` | `MediaVoiceEvents.moderatorAdded` |
| `voice.moderator_removed` | `onModeratorRemoved` | `MediaVoiceEvents.moderatorRemoved` |
| `breakout.created` | `onBreakoutUpdated` | `MediaRoomEvents.breakoutCreated` |
| `breakout.updated` | `onBreakoutUpdated` | `MediaRoomEvents.breakoutUpdated` |
| `breakout.closed` | `onBreakoutUpdated` | `MediaRoomEvents.breakoutClosed` |
| `breakout.deleted` | `onBreakoutUpdated` | `MediaRoomEvents.breakoutDeleted` |
| `breakout.participant_joined` | `onBreakoutParticipantMoved` | `MediaRoomEvents.breakoutParticipantJoined` |
| `breakout.participant_left` | `onBreakoutParticipantMoved` | `MediaRoomEvents.breakoutParticipantLeft` |
| `waiting.participant_joined` | `onWaitingRoomUpdated` | `MediaRoomEvents.waitingJoined` |
| `waiting.admitted` | `onWaitingRoomUpdated`, `onAdmitted` | `MediaRoomEvents.waitingAdmitted` |
| `waiting.rejected` | `onWaitingRoomUpdated` | `MediaRoomEvents.waitingRejected` |
| `waiting.banned` | `onWaitingRoomUpdated` | `MediaRoomEvents.waitingBanned` |
| `attendance.joined` | `onAttendanceUpdated` | `MediaAttendanceEvents.joined` |
| `attendance.left` | `onAttendanceUpdated` | `MediaAttendanceEvents.left` |
| `speaker_queue.updated` | `onSpeakerQueueUpdated` | `MediaSpeakerQueueEvents.updated` |
| `speaker_queue.promoted` | `onSpeakerQueuePromoted` | `MediaSpeakerQueueEvents.promoted` |
| `speaker_queue.done` | `onSpeakerQueueDone` | `MediaSpeakerQueueEvents.done` |

## Signaling, state and local helpers

| Operation | JavaScript | Flutter | Qualification |
|---|---|---|---|
| Open / leave a role | `publishers.join/leave`, `subscribers.join/leave`, `websocket.connect/disconnect` | Same role wrappers, `MediaSignalingConnection.connect/disconnect` | Socket open precedes ready. Role leave closes signaling. REST participant leave is separate. |
| SDP, candidates, track labels | `sendOffer`, `sendAnswer`, `sendIceCandidate`, `sendTrackInfo` | Same four methods on signaling connection | Native and browser peers must be supplied by application. |
| Signals | `onReady/onOffer/onAnswer/onIceCandidate/onError/onDisconnect/onAuthMissing` callbacks | Same names as broadcast streams | Register before opening; unsubscribe/cancel on departure. |
| Transport lifecycle | `onOpen/onClose/onTerminated/onReconnecting/onReconnected/onReconnectFailed`, `info/isConnected/mediaConstraints` | `connectionState/state/info/isConnected/lastDisconnect/onSessionEnded`; ready contains constraints | Events have different granularity. One client retry event cannot be mapped one-to-one to the other. |
| Retry / routing | `restartIce`, `mediaReconnectDecision` | `restartIce`, `decideSignalingReconnect` | Both reopen signaling. App rebuilds peer or renegotiates ICE. |
| Event subscriptions | `events.subscribe/on/onAny/disconnect`, `media.disconnectRealtime` | `media.events/on/disconnect/disconnectAll/dispose` | Realtime room events are independent of SDP signaling. |
| Participant credentials | `ParticipantTokenStore.set/get/validToken/tokenFor/tokenForParticipant/setBreakoutRoom/clear/clearAll/headers` | `MediaParticipantTokens.store/credentialForSession/forSession/forParticipant/clearSession/clearParticipant/clear` | JS session-scoped lookup checks expiry where applicable, Flutter lookup retains expiry metadata. Server must validate proof in either case. |
| Capture-state coordinator | `MediaStateControl.set/toggle/snapshot/adopt/dispose/currentGeneration/isDisposed` | Same operations, getters for `snapshot/generation/isDisposed` | Guard authoritative read with generation; roll back failed change and surface callback error. |
| Translate moderation into UI state | `microphoneServerState/cameraServerState/screenShareServerState/hostMuteServerState` | `MediaServerState.microphone/camera/screenShare/hostMute` | OS consent and server permission both apply. |
| Screen and ordered reads | `ScreenShareLifecycle.active/snapshot/set/toggle/beforeRead/observe/abort/dispose`, `SerialTask.run`, `ServerConfirmation.nextRead/observe/wait/waiting/abort` | Corresponding classes and member names, Dart getter versus method forms in declaration | App supplies capture, publisher, read and release; bound the overall wait in the app. |
| Rendering and telemetry | `parseRemoteStreamId`, `telemetry.push` | `parseRemoteStreamId`, `participants.pushTelemetry` | OS/browser RTC engine collects stats. Distinguish unsupported fields from zero. |
| Domain failures | `mediaErrorCode/toMediaError/withMediaErrors` and typed subclasses | `mediaErrorCode/withMediaErrors`, `MediaError`, `HostAuthorizationError` | Preserve domain code, HTTP/network/cancel distinctions and original failure; consult per-version guide. |
| Embedded media and hardware | Browser peer, capture, rendering and switch handled by app | Native/Web plugin and platform bindings selected by app | Neither SDK bundles an end-to-end hardware media client. |

## Declaration coverage and individual lookup

Every remaining Media-classified callable is indexed by owner below, including constructors, accessors, serializers, internal plumbing exposed in the distribution and protocol helpers. These rows describe language-specific forms. Publication of a declaration does not make every symbol a recommended root import. Use the linked reference for precise parameters, return types, accessors and visibility. Cross-language behavior maps through the operation and event tables above. Constructors and model helpers need no remote parity.

### JavaScript · 331 catalog entries

| Owner or function | Members in the published inventory |
|---|---|
| [`AttendanceModule`](../../../../skills/superso-sdk/references/api/media/attendance.md) | `constructor`, `summary`, `events` |
| [`BreakoutRoomsModule`](../../../../skills/superso-sdk/references/api/media/breakout-rooms.md) | `constructor`, `list`, `get`, `create`, `update`, `close`, `closeAll`, `remove`, `move`, `returnToMain` |
| [`EventsModule`](../../../../skills/superso-sdk/references/api/media/events.md) | `constructor`, `subscribe`, `on`, `onAny`, `onSessionStarted`, `onSessionUpdated`, `onSessionEnded`, `onSessionArchived`, `onRoomEmpty`, `onHostLeft`, `onHostReturned`, `onParticipantJoined`, `onParticipantLeft`, `onParticipantReconnected`, `onKicked`, `onBanned`, `onMediaStateChanged`, `onSpeakingChanged`, `onParticipantStateChanged`, `onRoleChanged`, `onMuted`, `onUnmuted`, `onForceMuted`, `onForceMuteCleared`, `onVideoHidden`, `onVideoShown`, `onPinned`, `onUnpinned`, `onSpotlightOn`, `onSpotlightOff`, `onStageRequested`, `onRequestCancelled`, `onStageApproved`, `onStageRejected`, `onInvitedToStage`, `onStageInviteAccepted`, `onStageInviteDeclined`, `onRemovedFromStage`, `onPromoted`, `onDemoted`, `onCameraRequested`, `onMicrophoneRequested`, `onScreenRequested`, `onCameraPermissionGranted`, `onCameraPermissionRevoked`, `onCameraPermissionRejected`, `onMicrophonePermissionGranted`, `onMicrophonePermissionRevoked`, `onMicrophonePermissionRejected`, `onScreenPermissionGranted`, `onScreenPermissionRevoked`, `onScreenPermissionRejected`, `onScreenStarted`, `onScreenStopped`, `onVoiceRoomStarted`, `onVoiceRoomUpdated`, `onVoiceParticipantJoined`, `onHandRaised`, `onHandLowered`, `onSpeakerPromoted`, `onSpeakerRemoved`, `onVoiceHostChanged`, `onModeratorAdded`, `onModeratorRemoved`, `onWaitingRoomUpdated`, `onAdmitted`, `onBreakoutUpdated`, `onBreakoutParticipantMoved`, `onAttendanceUpdated`, `onSpeakerQueueUpdated`, `onSpeakerQueuePromoted`, `onSpeakerQueueDone`, `disconnect` |
| [`HostAuthorizationError`](../../../../skills/superso-sdk/references/api/media/errors.md) | `constructor` |
| [`MediaAnalyticsModule`](../../../../skills/superso-sdk/references/api/media/analytics.md) | `constructor`, `overview` |
| [`MediaConnection`](../../../../skills/superso-sdk/references/api/media/connection.md) | `constructor`, `connectionState`, `info`, `isConnected`, `mediaConstraints`, `connect`, `disconnect`, `sendOffer`, `sendAnswer`, `sendIceCandidate`, `sendTrackInfo`, `restartIce`, `on`, `buildUrl` |
| [`MediaError`](../../../../skills/superso-sdk/references/api/media/errors.md) | `constructor` |
| [`MediaModule`](../../../../skills/superso-sdk/references/api/media/media.md) | `constructor`, `onParticipantJoined`, `onParticipantLeft`, `onSessionStarted`, `onSessionEnded`, `onMuted`, `onWebSocketClosed`, `subscribe`, `disconnectRealtime` |
| [`MediaRealtimeClient`](../../../../skills/superso-sdk/references/api/media/events.md) | `constructor`, `subscribe`, `on`, `dispatch`, `disconnect` |
| [`MediaResourceNotFoundError`](../../../../skills/superso-sdk/references/api/media/errors.md) | `constructor` |
| [`MediaStateControl`](../../../../skills/superso-sdk/references/api/media/controls.md) | `constructor`, `snapshot`, `isDisposed#get`, `toggle`, `set`, `currentGeneration#get`, `adopt`, `dispose` |
| [`ModerationError`](../../../../skills/superso-sdk/references/api/media/errors.md) | `constructor` |
| [`ModerationModule`](../../../../skills/superso-sdk/references/api/media/moderation.md) | `constructor`, `approveCamera`, `rejectCamera`, `revokeCamera`, `approveMicrophone`, `rejectMicrophone`, `revokeMicrophone`, `approveScreen`, `rejectScreen`, `revokeScreen`, `mute`, `unmute`, `forceMute`, `clearForceMute`, `hideVideo`, `showVideo`, `pin`, `unpin`, `spotlight`, `unspotlight`, `approveStageRequest`, `rejectStageRequest`, `inviteToStage`, `removeFromStage`, `promote`, `demote`, `assignRole`, `kick`, `ban` |
| [`ParticipantError`](../../../../skills/superso-sdk/references/api/media/errors.md) | `constructor` |
| [`ParticipantsModule`](../../../../skills/superso-sdk/references/api/media/participants.md) | `constructor`, `list`, `get`, `leave`, `updateMediaState` |
| [`ParticipantTokenStore`](../../../../skills/superso-sdk/references/api/media/participant-tokens.md) | `constructor`, `set`, `get`, `validToken`, `tokenFor`, `tokenForParticipant`, `setBreakoutRoom`, `clear`, `clearAll`, `headers` |
| [`PermissionsModule`](../../../../skills/superso-sdk/references/api/media/permissions.md) | `constructor`, `requestStage`, `cancelStageRequest`, `acceptStageInvite`, `declineStageInvite`, `requestCamera`, `requestMicrophone`, `requestScreen`, `cancelRequest`, `stopScreenShare`, `listRequests`, `audit` |
| [`PublishersModule`](../../../../skills/superso-sdk/references/api/media/publishers.md) | `constructor`, `join`, `leave`, `requestScreen`, `stopScreenShare`, `requestCamera`, `requestMicrophone` |
| [`ScreenShareLifecycle`](../../../../skills/superso-sdk/references/api/media/controls.md) | `constructor`, `active#get`, `snapshot`, `toggle`, `set`, `beforeRead`, `observe`, `abort`, `dispose` |
| [`SerialTask`](../../../../skills/superso-sdk/references/api/media/controls.md) | `constructor`, `run` |
| [`ServerConfirmation`](../../../../skills/superso-sdk/references/api/media/controls.md) | `nextRead`, `observe`, `wait`, `waiting#get`, `abort` |
| [`SessionAccessError`](../../../../skills/superso-sdk/references/api/media/errors.md) | `constructor` |
| [`SessionError`](../../../../skills/superso-sdk/references/api/media/errors.md) | `constructor` |
| [`SessionsModule`](../../../../skills/superso-sdk/references/api/media/sessions.md) | `constructor`, `list`, `create`, `resolveJoinToken`, `get`, `update`, `start`, `end`, `delete`, `join`, `participants`, `getParticipant`, `timeline`, `tracks` |
| [`SettingsModule`](../../../../skills/superso-sdk/references/api/media/settings.md) | `constructor`, `get`, `update` |
| [`SimpleEmitter`](../../../../skills/superso-sdk/references/api/media/events.md) | `on`, `emit`, `clear` |
| [`SpeakerQueueModule`](../../../../skills/superso-sdk/references/api/media/speaker-queue.md) | `constructor`, `list`, `join`, `leave`, `promote`, `endTurn`, `remove`, `setPriority` |
| [`SpeakersModule`](../../../../skills/superso-sdk/references/api/media/speakers.md) | `constructor`, `list` |
| [`SubscribersModule`](../../../../skills/superso-sdk/references/api/media/subscribers.md) | `constructor`, `join`, `leave` |
| [`TelemetryError`](../../../../skills/superso-sdk/references/api/media/errors.md) | `constructor` |
| [`TelemetryModule`](../../../../skills/superso-sdk/references/api/media/telemetry.md) | `constructor`, `push`, `connectionQuality` |
| [`UsageModule`](../../../../skills/superso-sdk/references/api/media/usage.md) | `constructor`, `get` |
| [`VoiceRoomError`](../../../../skills/superso-sdk/references/api/media/errors.md) | `constructor` |
| [`VoiceRoomsModule`](../../../../skills/superso-sdk/references/api/media/voice-rooms.md) | `constructor`, `list`, `create`, `get`, `update`, `start`, `end`, `transferHost`, `join`, `participants`, `raiseHand`, `lowerHand`, `promote`, `demote`, `mute`, `unmute`, `acceptHand`, `rejectHand`, `addModerator`, `removeModerator` |
| [`WaitingRoomModule`](../../../../skills/superso-sdk/references/api/media/waiting-room.md) | `constructor`, `queue`, `status`, `admitAll`, `admit`, `reject`, `ban` |
| [`WebSocketError`](../../../../skills/superso-sdk/references/api/media/errors.md) | `constructor` |
| [`WebSocketModule`](../../../../skills/superso-sdk/references/api/media/websocket.md) | `constructor`, `connect`, `disconnect`, `restartIce`, `isConnected`, `info`, `mediaConstraints`, `sendOffer`, `sendAnswer`, `sendIceCandidate`, `sendTrackInfo`, `onOpen`, `onReady`, `onClose`, `onError`, `onDisconnect`, `onTerminated`, `onReconnecting`, `onReconnected`, `onReconnectFailed`, `onAuthMissing`, `onOffer`, `onAnswer`, `onIceCandidate` |
| [`cameraServerState`](../../../../skills/superso-sdk/references/api/media/controls.md) | `(function)` |
| [`candidateOf`](../../../../skills/superso-sdk/references/api/media/signaling.md) | `(function)` |
| [`createMediaSocket`](../../../../skills/superso-sdk/references/api/media/websocket.md) | `(function)` |
| [`decodeSignalingMessage`](../../../../skills/superso-sdk/references/api/media/signaling.md) | `(function)` |
| [`encodeSignalingMessage`](../../../../skills/superso-sdk/references/api/media/signaling.md) | `(function)` |
| [`extractMediaCode`](../../../../skills/superso-sdk/references/api/media/errors.md) | `(function)` |
| [`hostMuteServerState`](../../../../skills/superso-sdk/references/api/media/controls.md) | `(function)` |
| [`isMediaError`](../../../../skills/superso-sdk/references/api/media/errors.md) | `(function)` |
| [`joinAndStore`](../../../../skills/superso-sdk/references/api/media/sessions.md) | `(function)` |
| [`mediaErrorCode`](../../../../skills/superso-sdk/references/api/media/errors.md) | `(function)` |
| [`mediaReconnectDecision`](../../../../skills/superso-sdk/references/api/media/connection.md) | `(function)` |
| [`microphoneServerState`](../../../../skills/superso-sdk/references/api/media/controls.md) | `(function)` |
| [`parseRemoteStreamId`](../../../../skills/superso-sdk/references/api/media/connection.md) | `(function)` |
| [`screenShareServerState`](../../../../skills/superso-sdk/references/api/media/controls.md) | `(function)` |
| [`sdpOf`](../../../../skills/superso-sdk/references/api/media/signaling.md) | `(function)` |
| [`seg`](../../../../skills/superso-sdk/references/api/media/client.md) | `(function)` |
| [`sessionParticipantPath`](../../../../skills/superso-sdk/references/api/media/client.md) | `(function)` |
| [`sessionPath`](../../../../skills/superso-sdk/references/api/media/client.md) | `(function)` |
| [`toMediaError`](../../../../skills/superso-sdk/references/api/media/errors.md) | `(function)` |
| [`toMediaQuery`](../../../../skills/superso-sdk/references/api/media/client.md) | `(function)` |
| [`validateCancelPermissionRequestRequest`](../../../../skills/superso-sdk/references/api/media/validators.md) | `(function)` |
| [`validateCreateSessionRequest`](../../../../skills/superso-sdk/references/api/media/validators.md) | `(function)` |
| [`validateCreateVoiceRoomRequest`](../../../../skills/superso-sdk/references/api/media/validators.md) | `(function)` |
| [`validateParticipantId`](../../../../skills/superso-sdk/references/api/media/validators.md) | `(function)` |
| [`validateTelemetryPayload`](../../../../skills/superso-sdk/references/api/media/validators.md) | `(function)` |
| [`voiceRoomPath`](../../../../skills/superso-sdk/references/api/media/client.md) | `(function)` |
| [`withMediaErrors`](../../../../skills/superso-sdk/references/api/media/errors.md) | `(function)` |
| [`MediaSocketLike`](../../../../skills/superso-sdk/references/api/media/websocket.md) | `send`, `close` |
### Flutter · 301 catalog entries

| Owner or function | Members in the published inventory |
|---|---|
| [`ClassroomRole`](../../../../skills/superso-flutter-sdk/references/api/media/media_types.md) | `ClassroomRole`, `isPrivileged`, `fromWire` |
| [`HostAuthorizationError`](../../../../skills/superso-flutter-sdk/references/api/media/media_errors.md) | `HostAuthorizationError` |
| [`IceCandidatePayload`](../../../../skills/superso-flutter-sdk/references/api/media/media_signaling.md) | `IceCandidatePayload`, `IceCandidatePayload.fromJson`, `toJson` |
| [`IceServerConfig`](../../../../skills/superso-flutter-sdk/references/api/media/media_types.md) | `IceServerConfig`, `IceServerConfig.fromJson`, `listFromJson` |
| [`MediaAttendanceModule`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) | `MediaAttendanceModule`, `summary`, `events` |
| [`MediaBreakoutRoom`](../../../../skills/superso-flutter-sdk/references/api/media/media_types.md) | `MediaBreakoutRoom`, `MediaBreakoutRoom.fromJson`, `isOpen` |
| [`MediaBreakoutRoomsModule`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) | `MediaBreakoutRoomsModule`, `list`, `get`, `create`, `update`, `close`, `closeAll`, `delete`, `move`, `returnToMain` |
| [`MediaConstraints`](../../../../skills/superso-flutter-sdk/references/api/media/media_types.md) | `MediaConstraints`, `MediaConstraints.fromJson` |
| [`MediaControlSnapshot`](../../../../skills/superso-flutter-sdk/references/api/media/media_state_control.md) | `MediaControlSnapshot`, `==`, `hashCode`, `toString` |
| [`MediaError`](../../../../skills/superso-flutter-sdk/references/api/media/media_errors.md) | `MediaError` |
| [`MediaEvent`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) | `MediaEvent`, `MediaEvent.fromJson`, `dataAsMap`, `sessionId`, `participantId`, `asParticipant`, `asSession`, `toString` |
| [`MediaJoinAdmission`](../../../../skills/superso-flutter-sdk/references/api/media/media_types.md) | `MediaJoinAdmission`, `fromWire` |
| [`MediaJoinResult`](../../../../skills/superso-flutter-sdk/references/api/media/media_types.md) | `MediaJoinResult`, `MediaJoinResult.fromJson`, `isWaiting` |
| [`MediaJoinTokenResolution`](../../../../skills/superso-flutter-sdk/references/api/media/media_types.md) | `MediaJoinTokenResolution`, `MediaJoinTokenResolution.fromJson` |
| [`MediaModerationModule`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) | `MediaModerationModule`, `approveCamera`, `rejectCamera`, `revokeCamera`, `approveMicrophone`, `rejectMicrophone`, `revokeMicrophone`, `approveScreen`, `rejectScreen`, `revokeScreen`, `mute`, `unmute`, `forceMute`, `clearForceMute`, `hideVideo`, `showVideo`, `pin`, `unpin`, `spotlight`, `unspotlight`, `approveStageRequest`, `rejectStageRequest`, `inviteToStage`, `removeFromStage`, `promote`, `demote`, `kick`, `ban`, `assignRole` |
| [`MediaModule`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) | `MediaModule`, `overview`, `usage`, `getSettings`, `updateSettings`, `events`, `on`, `disconnect`, `disconnectAll`, `dispose` |
| [`MediaPage`](../../../../skills/superso-flutter-sdk/references/api/media/media_types.md) | `MediaPage`, `MediaPage.fromJson`, `toString` |
| [`MediaParticipant`](../../../../skills/superso-flutter-sdk/references/api/media/media_types.md) | `MediaParticipant`, `MediaParticipant.fromJson`, `handRaised`, `screenSharing`, `isPrivileged`, `toString` |
| [`MediaParticipantCredential`](../../../../skills/superso-flutter-sdk/references/api/media/media_tokens.md) | `MediaParticipantCredential` |
| [`MediaParticipantDetail`](../../../../skills/superso-flutter-sdk/references/api/media/media_types.md) | `MediaParticipantDetail`, `MediaParticipantDetail.fromJson` |
| [`MediaParticipantList`](../../../../skills/superso-flutter-sdk/references/api/media/media_types.md) | `MediaParticipantList`, `MediaParticipantList.fromJson`, `toString` |
| [`MediaParticipantRole`](../../../../skills/superso-flutter-sdk/references/api/media/media_types.md) | `MediaParticipantRole`, `fromWire` |
| [`MediaParticipantTokens`](../../../../skills/superso-flutter-sdk/references/api/media/media_tokens.md) | `store`, `forParticipant`, `forSession`, `credentialForSession`, `clearSession`, `clearParticipant`, `clear` |
| [`MediaParticipantsModule`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) | `MediaParticipantsModule`, `list`, `get`, `pushTelemetry` |
| [`MediaPermissionsModule`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) | `MediaPermissionsModule`, `requestStage`, `cancelStageRequest`, `acceptStageInvite`, `declineStageInvite`, `requestCamera`, `requestMicrophone`, `requestScreen`, `cancelRequest`, `stopScreenShare`, `listRequests`, `audit` |
| [`MediaPublishersModule`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) | `MediaPublishersModule`, `join`, `leave` |
| [`MediaRequestType`](../../../../skills/superso-flutter-sdk/references/api/media/media_types.md) | `MediaRequestType` |
| [`MediaResource`](../../../../skills/superso-flutter-sdk/references/api/media/media_types.md) | `MediaResource`, `MediaResource.fromJson`, `id`, `sessionId`, `createdAt`, `field`, `stringField`, `intField`, `boolField`, `toString` |
| [`MediaSelfServiceResult`](../../../../skills/superso-flutter-sdk/references/api/media/media_types.md) | `MediaSelfServiceResult`, `MediaSelfServiceResult.fromJson` |
| [`MediaServerState`](../../../../skills/superso-flutter-sdk/references/api/media/media_state_control.md) | `MediaServerState`, `microphone`, `camera`, `screenShare`, `hostMute`, `==`, `hashCode`, `toString` |
| [`MediaSession`](../../../../skills/superso-flutter-sdk/references/api/media/media_types.md) | `MediaSession`, `MediaSession.fromJson`, `isLive`, `toString` |
| [`MediaSessionEndedReason`](../../../../skills/superso-flutter-sdk/references/api/media/media_types.md) | `MediaSessionEndedReason`, `fromWire` |
| [`MediaSessionList`](../../../../skills/superso-flutter-sdk/references/api/media/media_types.md) | `MediaSessionList`, `MediaSessionList.fromJson`, `toString` |
| [`MediaSessionStatus`](../../../../skills/superso-flutter-sdk/references/api/media/media_types.md) | `MediaSessionStatus`, `fromWire` |
| [`MediaSessionsModule`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) | `MediaSessionsModule`, `create`, `list`, `byJoinToken`, `get`, `update`, `start`, `end`, `cancel`, `join`, `participants`, `getParticipant`, `leave`, `updateMediaState`, `speakers`, `timeline`, `tracks` |
| [`MediaSettings`](../../../../skills/superso-flutter-sdk/references/api/media/media_types.md) | `MediaSettings`, `MediaSettings.fromJson` |
| [`MediaSignalingConnection`](../../../../skills/superso-flutter-sdk/references/api/media/media_signaling.md) | `MediaSignalingConnection`, `onReady`, `onOffer`, `onAnswer`, `onIceCandidate`, `onDisconnect`, `onSessionEnded`, `onError`, `onAuthMissing`, `state`, `connectionState`, `isConnected`, `participantToken`, `breakoutRoomId`, `lastDisconnect`, `info`, `connect`, `disconnect`, `restartIce`, `sendOffer`, `sendAnswer`, `sendIceCandidate`, `sendTrackInfo`, `dispose`, `signalingQuery` |
| [`MediaSignalingDisconnect`](../../../../skills/superso-flutter-sdk/references/api/media/media_signaling.md) | `MediaSignalingDisconnect`, `toString` |
| [`MediaSignalingError`](../../../../skills/superso-flutter-sdk/references/api/media/media_signaling.md) | `MediaSignalingError`, `toString` |
| [`MediaSignalingInfo`](../../../../skills/superso-flutter-sdk/references/api/media/media_signaling.md) | `MediaSignalingInfo` |
| [`MediaSignalingReady`](../../../../skills/superso-flutter-sdk/references/api/media/media_signaling.md) | `MediaSignalingReady`, `MediaSignalingReady.fromFrame` |
| [`MediaSpeakerQueue`](../../../../skills/superso-flutter-sdk/references/api/media/media_types.md) | `MediaSpeakerQueue`, `MediaSpeakerQueue.fromJson` |
| [`MediaSpeakerQueueEntry`](../../../../skills/superso-flutter-sdk/references/api/media/media_types.md) | `MediaSpeakerQueueEntry`, `MediaSpeakerQueueEntry.fromJson` |
| [`MediaSpeakerQueueModule`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) | `MediaSpeakerQueueModule`, `list`, `join`, `leave`, `promote`, `endTurn`, `remove`, `setPriority` |
| [`MediaStateControl`](../../../../skills/superso-flutter-sdk/references/api/media/media_state_control.md) | `MediaStateControl`, `snapshot`, `generation`, `isDisposed`, `toggle`, `set`, `adopt`, `dispose` |
| [`MediaSubscribersModule`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) | `MediaSubscribersModule`, `join`, `leave` |
| [`MediaTrackSource`](../../../../skills/superso-flutter-sdk/references/api/media/media_types.md) | `MediaTrackSource` |
| [`MediaVoiceRoomsModule`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) | `MediaVoiceRoomsModule`, `list`, `create`, `get`, `update`, `start`, `end`, `transferHost`, `join`, `participants`, `raiseHand`, `lowerHand`, `promote`, `demote`, `mute`, `unmute`, `acceptHand`, `rejectHand`, `addModerator`, `removeModerator` |
| [`MediaWaitingEntry`](../../../../skills/superso-flutter-sdk/references/api/media/media_types.md) | `MediaWaitingEntry`, `MediaWaitingEntry.fromJson`, `isWaiting`, `isAdmitted` |
| [`MediaWaitingRoomModule`](../../../../skills/superso-flutter-sdk/references/api/media/media_module.md) | `MediaWaitingRoomModule`, `queue`, `status`, `admit`, `reject`, `ban`, `admitAll` |
| [`PermissionRequest`](../../../../skills/superso-flutter-sdk/references/api/media/media_types.md) | `PermissionRequest`, `PermissionRequest.fromJson`, `toString` |
| [`RemoteStreamIdentity`](../../../../skills/superso-flutter-sdk/references/api/media/media_signaling.md) | `RemoteStreamIdentity`, `==`, `hashCode`, `toString` |
| [`ScreenShareLifecycle`](../../../../skills/superso-flutter-sdk/references/api/media/media_state_control.md) | `ScreenShareLifecycle`, `active`, `snapshot`, `toggle`, `set`, `beforeRead`, `observe`, `abort`, `dispose` |
| [`ScreenShareLifecycleDeps`](../../../../skills/superso-flutter-sdk/references/api/media/media_state_control.md) | `ScreenShareLifecycleDeps` |
| [`SerialTask`](../../../../skills/superso-flutter-sdk/references/api/media/media_state_control.md) | `SerialTask`, `run` |
| [`ServerConfirmation`](../../../../skills/superso-flutter-sdk/references/api/media/media_state_control.md) | `nextRead`, `observe`, `wait`, `waiting`, `abort` |
| [`SessionDescriptionPayload`](../../../../skills/superso-flutter-sdk/references/api/media/media_signaling.md) | `SessionDescriptionPayload` |
| [`SignalingReconnectDecision`](../../../../skills/superso-flutter-sdk/references/api/media/media_signaling.md) | `SignalingReconnectDecision`, `shouldReconnect`, `toString` |
| [`SignalingRole`](../../../../skills/superso-flutter-sdk/references/api/media/media_signaling.md) | `SignalingRole` |
| [`decideSignalingReconnect`](../../../../skills/superso-flutter-sdk/references/api/media/media_signaling.md) | `(function)` |
| [`mediaErrorCode`](../../../../skills/superso-flutter-sdk/references/api/media/media_errors.md) | `(function)` |
| [`parseRemoteStreamId`](../../../../skills/superso-flutter-sdk/references/api/media/media_signaling.md) | `(function)` |
| [`withMediaErrors`](../../../../skills/superso-flutter-sdk/references/api/media/media_errors.md) | `(function)` |
