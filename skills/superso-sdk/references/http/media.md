# HTTP routes: media

Read the [domain guide](../media.md) for facade aliases, parameters, authentication, response transforms, errors and usage. `:param` denotes a runtime segment; see [machine inventory](../../inventories/http-endpoints.json) for its source encoding expression and the body/query/header expressions. Repeated verb/path rows represent different operation call sites.

| Verb | Relative path | Direct operation or dispatch | Evidence |
|---|---|---|---|
| GET | `/media/overview` | `MediaAnalyticsModule.overview` | `dist/src/media/analytics.js:10` |
| GET | `/media/sessions/:sessionId/attendance` | `AttendanceModule.summary` | `dist/src/media/attendance.js:14` |
| GET | `/media/sessions/:sessionId/attendance/events` | `AttendanceModule.events` | `dist/src/media/attendance.js:21` |
| GET | `/media/sessions/:sessionId/breakout-rooms` | `BreakoutRoomsModule.list` | `dist/src/media/breakout-rooms.js:20` |
| GET | `/media/sessions/:sessionId/breakout-rooms/:roomId` | `BreakoutRoomsModule.get` | `dist/src/media/breakout-rooms.js:27` |
| POST | `/media/sessions/:sessionId/breakout-rooms` | `BreakoutRoomsModule.create` | `dist/src/media/breakout-rooms.js:34` |
| PATCH | `/media/sessions/:sessionId/breakout-rooms/:roomId` | `BreakoutRoomsModule.update` | `dist/src/media/breakout-rooms.js:41` |
| POST | `/media/sessions/:sessionId/breakout-rooms/:roomId/close` | `BreakoutRoomsModule.close` | `dist/src/media/breakout-rooms.js:48` |
| POST | `/media/sessions/:sessionId/breakout-rooms/close-all` | `BreakoutRoomsModule.closeAll` | `dist/src/media/breakout-rooms.js:54` |
| DELETE | `/media/sessions/:sessionId/breakout-rooms/:roomId` | `BreakoutRoomsModule.remove` | `dist/src/media/breakout-rooms.js:61` |
| POST | `/media/sessions/:sessionId/breakout-rooms/:roomId/participants/:participantId/move` | `BreakoutRoomsModule.move` | `dist/src/media/breakout-rooms.js:67` |
| POST | `/media/sessions/:sessionId/breakout-rooms/participants/:participantId/return` | `BreakoutRoomsModule.returnToMain` | `dist/src/media/breakout-rooms.js:74` |
| POST | `/media/sessions/:sessionId/participants/:participantId/approve-camera` | `ModerationModule.approveCamera` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:61` |
| POST | `/media/sessions/:sessionId/participants/:participantId/reject-camera` | `ModerationModule.rejectCamera` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:65` |
| POST | `/media/sessions/:sessionId/participants/:participantId/revoke-camera` | `ModerationModule.revokeCamera` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:69` |
| POST | `/media/sessions/:sessionId/participants/:participantId/approve-microphone` | `ModerationModule.approveMicrophone` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:73` |
| POST | `/media/sessions/:sessionId/participants/:participantId/reject-microphone` | `ModerationModule.rejectMicrophone` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:77` |
| POST | `/media/sessions/:sessionId/participants/:participantId/revoke-microphone` | `ModerationModule.revokeMicrophone` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:81` |
| POST | `/media/sessions/:sessionId/participants/:participantId/approve-screen` | `ModerationModule.approveScreen` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:85` |
| POST | `/media/sessions/:sessionId/participants/:participantId/reject-screen` | `ModerationModule.rejectScreen` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:89` |
| POST | `/media/sessions/:sessionId/participants/:participantId/revoke-screen` | `ModerationModule.revokeScreen` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:93` |
| POST | `/media/sessions/:sessionId/participants/:participantId/mute` | `ModerationModule.mute` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:97` |
| POST | `/media/sessions/:sessionId/participants/:participantId/unmute` | `ModerationModule.unmute` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:101` |
| POST | `/media/sessions/:sessionId/participants/:participantId/force-mute` | `ModerationModule.forceMute` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:105` |
| POST | `/media/sessions/:sessionId/participants/:participantId/clear-force-mute` | `ModerationModule.clearForceMute` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:109` |
| POST | `/media/sessions/:sessionId/participants/:participantId/hide-video` | `ModerationModule.hideVideo` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:113` |
| POST | `/media/sessions/:sessionId/participants/:participantId/show-video` | `ModerationModule.showVideo` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:117` |
| POST | `/media/sessions/:sessionId/participants/:participantId/pin` | `ModerationModule.pin` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:121` |
| POST | `/media/sessions/:sessionId/participants/:participantId/unpin` | `ModerationModule.unpin` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:125` |
| POST | `/media/sessions/:sessionId/participants/:participantId/spotlight` | `ModerationModule.spotlight` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:129` |
| POST | `/media/sessions/:sessionId/participants/:participantId/unspotlight` | `ModerationModule.unspotlight` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:133` |
| POST | `/media/sessions/:sessionId/participants/:participantId/approve-stage` | `ModerationModule.approveStageRequest` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:137` |
| POST | `/media/sessions/:sessionId/participants/:participantId/reject-stage` | `ModerationModule.rejectStageRequest` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:141` |
| POST | `/media/sessions/:sessionId/participants/:participantId/invite-to-stage` | `ModerationModule.inviteToStage` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:145` |
| POST | `/media/sessions/:sessionId/participants/:participantId/remove-from-stage` | `ModerationModule.removeFromStage` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:149` |
| POST | `/media/sessions/:sessionId/participants/:participantId/promote` | `ModerationModule.promote` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:153` |
| POST | `/media/sessions/:sessionId/participants/:participantId/demote` | `ModerationModule.demote` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:157` |
| POST | `/media/sessions/:sessionId/participants/:participantId/assign-role` | `ModerationModule.assignRole` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:161` |
| POST | `/media/sessions/:sessionId/participants/:participantId/kick` | `ModerationModule.kick` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:165` |
| POST | `/media/sessions/:sessionId/participants/:participantId/ban` | `ModerationModule.ban` | `dist/src/media/moderation.js:55` / `dist/src/media/moderation.js:169` |
| GET | `/media/participants` | `ParticipantsModule.list` | `dist/src/media/participants.js:22` |
| GET | `/media/participants/:participantId` | `ParticipantsModule.get` | `dist/src/media/participants.js:29` |
| POST | `/media/sessions/:sessionId/participants/:participantId/leave` | `ParticipantsModule.leave` | `dist/src/media/participants.js:41` |
| PATCH | `/media/sessions/:sessionId/participants/:participantId/media-state` | `ParticipantsModule.updateMediaState` | `dist/src/media/participants.js:53` |
| POST | `/media/sessions/:sessionId/participants/:participantId/request-stage` | `PermissionsModule.requestStage` | `dist/src/media/permissions.js:37` / `dist/src/media/permissions.js:45` |
| POST | `/media/sessions/:sessionId/participants/:participantId/cancel-stage-request` | `PermissionsModule.cancelStageRequest` | `dist/src/media/permissions.js:37` / `dist/src/media/permissions.js:49` |
| POST | `/media/sessions/:sessionId/participants/:participantId/accept-stage-invite` | `PermissionsModule.acceptStageInvite` | `dist/src/media/permissions.js:37` / `dist/src/media/permissions.js:53` |
| POST | `/media/sessions/:sessionId/participants/:participantId/decline-stage-invite` | `PermissionsModule.declineStageInvite` | `dist/src/media/permissions.js:37` / `dist/src/media/permissions.js:57` |
| POST | `/media/sessions/:sessionId/participants/:participantId/request-camera` | `PermissionsModule.requestCamera` | `dist/src/media/permissions.js:37` / `dist/src/media/permissions.js:61` |
| POST | `/media/sessions/:sessionId/participants/:participantId/request-microphone` | `PermissionsModule.requestMicrophone` | `dist/src/media/permissions.js:37` / `dist/src/media/permissions.js:65` |
| POST | `/media/sessions/:sessionId/participants/:participantId/request-screen` | `PermissionsModule.requestScreen` | `dist/src/media/permissions.js:37` / `dist/src/media/permissions.js:69` |
| POST | `/media/sessions/:sessionId/participants/:participantId/cancel-request` | `PermissionsModule.cancelRequest` | `dist/src/media/permissions.js:37` / `dist/src/media/permissions.js:74` |
| POST | `/media/sessions/:sessionId/participants/:participantId/stop-screen-share` | `PermissionsModule.stopScreenShare` | `dist/src/media/permissions.js:37` / `dist/src/media/permissions.js:78` |
| GET | `/media/sessions/:sessionId/permission-requests` | `PermissionsModule.listRequests` | `dist/src/media/permissions.js:83` |
| GET | `/media/sessions/:sessionId/permission-audit` | `PermissionsModule.audit` | `dist/src/media/permissions.js:90` |
| POST | `path` (caller supplied) | `joinAndStore` | `dist/src/media/sessions.js:18` |
| POST | `/media/sessions/:sessionId/join` | `SessionsModule.join` | `dist/src/media/sessions.js:18` / `dist/src/media/sessions.js:118` |
| POST | `/media/voice-rooms/:roomId/join` | `VoiceRoomsModule.join` | `dist/src/media/sessions.js:18` / `dist/src/media/voice-rooms.js:84` |
| GET | `/media/sessions` | `SessionsModule.list` | `dist/src/media/sessions.js:47` |
| POST | `/media/sessions` | `SessionsModule.create` | `dist/src/media/sessions.js:59` |
| GET | `/media/sessions/by-join-token` | `SessionsModule.resolveJoinToken` | `dist/src/media/sessions.js:66` |
| GET | `/media/sessions/:sessionId` | `SessionsModule.get` | `dist/src/media/sessions.js:75` |
| PATCH | `/media/sessions/:sessionId` | `SessionsModule.update` | `dist/src/media/sessions.js:82` |
| POST | `/media/sessions/:sessionId/start` | `SessionsModule.start` | `dist/src/media/sessions.js:93` |
| POST | `/media/sessions/:sessionId/end` | `SessionsModule.end` | `dist/src/media/sessions.js:100` |
| DELETE | `/media/sessions/:sessionId` | `SessionsModule.delete` | `dist/src/media/sessions.js:107` |
| GET | `/media/sessions/:sessionId/participants` | `SessionsModule.participants` | `dist/src/media/sessions.js:123` |
| GET | `/media/sessions/:sessionId/participants/:participantId` | `SessionsModule.getParticipant` | `dist/src/media/sessions.js:132` |
| GET | `/media/sessions/:sessionId/timeline` | `SessionsModule.timeline` | `dist/src/media/sessions.js:139` |
| GET | `/media/sessions/:sessionId/tracks` | `SessionsModule.tracks` | `dist/src/media/sessions.js:148` |
| GET | `/media/settings` | `SettingsModule.get` | `dist/src/media/settings.js:10` |
| PUT | `/media/settings` | `SettingsModule.update` | `dist/src/media/settings.js:24` |
| GET | `/media/sessions/:sessionId/speaker-queue` | `SpeakerQueueModule.list` | `dist/src/media/speaker-queue.js:18` |
| POST | `/media/sessions/:sessionId/speaker-queue` | `SpeakerQueueModule.join` | `dist/src/media/speaker-queue.js:30` |
| DELETE | `/media/sessions/:sessionId/speaker-queue/:participantId` | `SpeakerQueueModule.leave` | `dist/src/media/speaker-queue.js:38` |
| POST | `/media/sessions/:sessionId/speaker-queue/promote` | `SpeakerQueueModule.promote` | `dist/src/media/speaker-queue.js:44` |
| POST | `/media/sessions/:sessionId/speaker-queue/entries/:entryId/end` | `SpeakerQueueModule.endTurn` | `dist/src/media/speaker-queue.js:51` |
| DELETE | `/media/sessions/:sessionId/speaker-queue/entries/:entryId` | `SpeakerQueueModule.remove` | `dist/src/media/speaker-queue.js:57` |
| PATCH | `/media/sessions/:sessionId/speaker-queue/entries/:entryId/priority` | `SpeakerQueueModule.setPriority` | `dist/src/media/speaker-queue.js:63` |
| GET | `/media/sessions/:sessionId/speakers` | `SpeakersModule.list` | `dist/src/media/speakers.js:16` |
| PATCH | `/media/participants/:participantId/telemetry` | `TelemetryModule.push` | `dist/src/media/telemetry.js:23` |
| GET | `/media/usage` | `UsageModule.get` | `dist/src/media/usage.js:10` |
| GET | `/media/voice-rooms` | `VoiceRoomsModule.list` | `dist/src/media/voice-rooms.js:35` |
| POST | `/media/voice-rooms` | `VoiceRoomsModule.create` | `dist/src/media/voice-rooms.js:43` |
| GET | `/media/voice-rooms/:roomId` | `VoiceRoomsModule.get` | `dist/src/media/voice-rooms.js:50` |
| PATCH | `/media/voice-rooms/:roomId` | `VoiceRoomsModule.update` | `dist/src/media/voice-rooms.js:57` |
| POST | `/media/voice-rooms/:roomId/start` | `VoiceRoomsModule.start` | `dist/src/media/voice-rooms.js:64` |
| POST | `/media/voice-rooms/:roomId/end` | `VoiceRoomsModule.end` | `dist/src/media/voice-rooms.js:71` |
| POST | `/media/voice-rooms/:roomId/transfer-host` | `VoiceRoomsModule.transferHost` | `dist/src/media/voice-rooms.js:78` |
| GET | `/media/voice-rooms/:roomId/participants` | `VoiceRoomsModule.participants` | `dist/src/media/voice-rooms.js:89` |
| POST | `/media/voice-rooms/:roomId/participants/:participantId/raise-hand` | `VoiceRoomsModule.raiseHand` | `dist/src/media/voice-rooms.js:97` / `dist/src/media/voice-rooms.js:106` |
| POST | `/media/voice-rooms/:roomId/participants/:participantId/lower-hand` | `VoiceRoomsModule.lowerHand` | `dist/src/media/voice-rooms.js:97` / `dist/src/media/voice-rooms.js:110` |
| POST | `/media/voice-rooms/:roomId/participants/:participantId/promote` | `VoiceRoomsModule.promote` | `dist/src/media/voice-rooms.js:97` / `dist/src/media/voice-rooms.js:114` |
| POST | `/media/voice-rooms/:roomId/participants/:participantId/demote` | `VoiceRoomsModule.demote` | `dist/src/media/voice-rooms.js:97` / `dist/src/media/voice-rooms.js:118` |
| POST | `/media/voice-rooms/:roomId/participants/:participantId/mute` | `VoiceRoomsModule.mute` | `dist/src/media/voice-rooms.js:97` / `dist/src/media/voice-rooms.js:122` |
| POST | `/media/voice-rooms/:roomId/participants/:participantId/unmute` | `VoiceRoomsModule.unmute` | `dist/src/media/voice-rooms.js:97` / `dist/src/media/voice-rooms.js:126` |
| POST | `/media/voice-rooms/:roomId/participants/:participantId/accept-hand` | `VoiceRoomsModule.acceptHand` | `dist/src/media/voice-rooms.js:97` / `dist/src/media/voice-rooms.js:130` |
| POST | `/media/voice-rooms/:roomId/participants/:participantId/reject-hand` | `VoiceRoomsModule.rejectHand` | `dist/src/media/voice-rooms.js:97` / `dist/src/media/voice-rooms.js:134` |
| POST | `/media/voice-rooms/:roomId/participants/:participantId/add-moderator` | `VoiceRoomsModule.addModerator` | `dist/src/media/voice-rooms.js:97` / `dist/src/media/voice-rooms.js:138` |
| POST | `/media/voice-rooms/:roomId/participants/:participantId/remove-moderator` | `VoiceRoomsModule.removeModerator` | `dist/src/media/voice-rooms.js:97` / `dist/src/media/voice-rooms.js:142` |
| GET | `/media/sessions/:sessionId/waiting-room/queue` | `WaitingRoomModule.queue` | `dist/src/media/waiting-room.js:23` |
| GET | `/media/sessions/:sessionId/waiting-room/:entryId` | `WaitingRoomModule.status` | `dist/src/media/waiting-room.js:35` |
| POST | `/media/sessions/:sessionId/waiting-room/admit-all` | `WaitingRoomModule.admitAll` | `dist/src/media/waiting-room.js:42` |
| POST | `/media/sessions/:sessionId/waiting-room/:entryId/admit` | `WaitingRoomModule.admit` | `dist/src/media/waiting-room.js:60` / `dist/src/media/waiting-room.js:48` |
| POST | `/media/sessions/:sessionId/waiting-room/:entryId/reject` | `WaitingRoomModule.reject` | `dist/src/media/waiting-room.js:60` / `dist/src/media/waiting-room.js:52` |
| POST | `/media/sessions/:sessionId/waiting-room/:entryId/ban` | `WaitingRoomModule.ban` | `dist/src/media/waiting-room.js:60` / `dist/src/media/waiting-room.js:56` |
