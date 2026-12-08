# HTTP routes for media

[Domain behavior and usage](../media.md). This table records concrete dispatches. Use the [route inventory](../../inventories/http-routes.json) for source body, query, header, and decoder expressions, including wrapper arguments and exact encoding. [Typed call adapters](../../examples/lib/routes/media.dart) preserve each operation’s argument shape. See the [shared transport](../transport-and-errors.md) for headers, errors, cancellation and retries.

| Operation | Method and relative path | Response data type | Source |
|---|---|---|---|
| `MediaSessionsModule.join` | `POST /media/sessions/:sessionId/join` | `MediaJoinResult` | `lib/src/media/media_module.dart:134` / `lib/src/media/media_module.dart:375` |
| `MediaVoiceRoomsModule.join` | `POST /media/voice-rooms/:roomId/join` | `MediaJoinResult` | `lib/src/media/media_module.dart:134` / `lib/src/media/media_module.dart:1145` |
| `MediaSessionsModule.create` | `POST /media/sessions` | `MediaSession` | `lib/src/media/media_module.dart:206` |
| `MediaSessionsModule.list` | `GET /media/sessions` | `MediaSessionList` | `lib/src/media/media_module.dart:245` |
| `MediaSessionsModule.byJoinToken` | `GET /media/sessions/by-join-token` | `MediaJoinTokenResolution` | `lib/src/media/media_module.dart:263` |
| `MediaSessionsModule.get` | `GET /media/sessions/:sessionId` | `MediaSession` | `lib/src/media/media_module.dart:276` |
| `MediaSessionsModule.update` | `PATCH /media/sessions/:sessionId` | `MediaSession` | `lib/src/media/media_module.dart:300` |
| `MediaSessionsModule.start` | `POST /media/sessions/:sessionId/start` | `MediaSession` | `lib/src/media/media_module.dart:326` |
| `MediaSessionsModule.end` | `POST /media/sessions/:sessionId/end` | `MediaSession` | `lib/src/media/media_module.dart:336` |
| `MediaSessionsModule.cancel` | `DELETE /media/sessions/:sessionId` | `MediaSession` | `lib/src/media/media_module.dart:347` |
| `MediaSessionsModule.participants` | `GET /media/sessions/:sessionId/participants` | `MediaParticipantList` | `lib/src/media/media_module.dart:403` |
| `MediaSessionsModule.getParticipant` | `GET /media/sessions/:sessionId/participants/:participantId` | `MediaParticipant` | `lib/src/media/media_module.dart:426` |
| `MediaSessionsModule.leave` | `POST /media/sessions/:sessionId/participants/:participantId/leave` | `void` | `lib/src/media/media_module.dart:442` |
| `MediaSessionsModule.updateMediaState` | `PATCH /media/sessions/:sessionId/participants/:participantId/media-state` | `MediaParticipant` | `lib/src/media/media_module.dart:465` |
| `MediaSessionsModule.speakers` | `GET /media/sessions/:sessionId/speakers` | `List<MediaParticipant>` | `lib/src/media/media_module.dart:486` |
| `MediaSessionsModule.timeline` | `GET /media/sessions/:sessionId/timeline` | `MediaPage<MediaResource>` | `lib/src/media/media_module.dart:503` |
| `MediaSessionsModule.tracks` | `GET /media/sessions/:sessionId/tracks` | `MediaPage<MediaResource>` | `lib/src/media/media_module.dart:519` |
| `MediaParticipantsModule.list` | `GET /media/participants` | `MediaParticipantList` | `lib/src/media/media_module.dart:552` |
| `MediaParticipantsModule.get` | `GET /media/participants/:participantId` | `MediaParticipantDetail` | `lib/src/media/media_module.dart:572` |
| `MediaParticipantsModule.pushTelemetry` | `PATCH /media/participants/:participantId/telemetry` | `MediaParticipant?` | `lib/src/media/media_module.dart:597` |
| `MediaPermissionsModule.listRequests` | `GET /media/sessions/:sessionId/permission-requests` | `List<PermissionRequest>` | `lib/src/media/media_module.dart:736` |
| `MediaPermissionsModule.audit` | `GET /media/sessions/:sessionId/permission-audit` | `MediaPage<MediaResource>` | `lib/src/media/media_module.dart:753` |
| `MediaPermissionsModule.requestStage` | `POST /media/sessions/:sessionId/participants/:participantId/request-stage` | `MediaSelfServiceResult` | `lib/src/media/media_module.dart:769` / `lib/src/media/media_module.dart:641` |
| `MediaPermissionsModule.cancelStageRequest` | `POST /media/sessions/:sessionId/participants/:participantId/cancel-stage-request` | `MediaSelfServiceResult` | `lib/src/media/media_module.dart:769` / `lib/src/media/media_module.dart:650` |
| `MediaPermissionsModule.acceptStageInvite` | `POST /media/sessions/:sessionId/participants/:participantId/accept-stage-invite` | `MediaSelfServiceResult` | `lib/src/media/media_module.dart:769` / `lib/src/media/media_module.dart:659` |
| `MediaPermissionsModule.declineStageInvite` | `POST /media/sessions/:sessionId/participants/:participantId/decline-stage-invite` | `MediaSelfServiceResult` | `lib/src/media/media_module.dart:769` / `lib/src/media/media_module.dart:668` |
| `MediaPermissionsModule.requestCamera` | `POST /media/sessions/:sessionId/participants/:participantId/request-camera` | `MediaSelfServiceResult` | `lib/src/media/media_module.dart:769` / `lib/src/media/media_module.dart:678` |
| `MediaPermissionsModule.requestMicrophone` | `POST /media/sessions/:sessionId/participants/:participantId/request-microphone` | `MediaSelfServiceResult` | `lib/src/media/media_module.dart:769` / `lib/src/media/media_module.dart:688` |
| `MediaPermissionsModule.requestScreen` | `POST /media/sessions/:sessionId/participants/:participantId/request-screen` | `MediaSelfServiceResult` | `lib/src/media/media_module.dart:769` / `lib/src/media/media_module.dart:698` |
| `MediaPermissionsModule.cancelRequest` | `POST /media/sessions/:sessionId/participants/:participantId/cancel-request` | `MediaSelfServiceResult` | `lib/src/media/media_module.dart:769` / `lib/src/media/media_module.dart:714` |
| `MediaPermissionsModule.stopScreenShare` | `POST /media/sessions/:sessionId/participants/:participantId/stop-screen-share` | `MediaSelfServiceResult` | `lib/src/media/media_module.dart:769` / `lib/src/media/media_module.dart:729` |
| `MediaModerationModule.assignRole` | `POST /media/sessions/:sessionId/participants/:participantId/assign-role` | `MediaParticipant` | `lib/src/media/media_module.dart:952` |
| `MediaModerationModule.approveCamera` | `POST /media/sessions/:sessionId/participants/:participantId/approve-camera` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:801` |
| `MediaModerationModule.rejectCamera` | `POST /media/sessions/:sessionId/participants/:participantId/reject-camera` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:806` |
| `MediaModerationModule.revokeCamera` | `POST /media/sessions/:sessionId/participants/:participantId/revoke-camera` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:811` |
| `MediaModerationModule.approveMicrophone` | `POST /media/sessions/:sessionId/participants/:participantId/approve-microphone` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:816` |
| `MediaModerationModule.rejectMicrophone` | `POST /media/sessions/:sessionId/participants/:participantId/reject-microphone` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:821` |
| `MediaModerationModule.revokeMicrophone` | `POST /media/sessions/:sessionId/participants/:participantId/revoke-microphone` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:826` |
| `MediaModerationModule.approveScreen` | `POST /media/sessions/:sessionId/participants/:participantId/approve-screen` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:831` |
| `MediaModerationModule.rejectScreen` | `POST /media/sessions/:sessionId/participants/:participantId/reject-screen` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:836` |
| `MediaModerationModule.revokeScreen` | `POST /media/sessions/:sessionId/participants/:participantId/revoke-screen` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:841` |
| `MediaModerationModule.mute` | `POST /media/sessions/:sessionId/participants/:participantId/mute` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:846` |
| `MediaModerationModule.unmute` | `POST /media/sessions/:sessionId/participants/:participantId/unmute` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:851` |
| `MediaModerationModule.forceMute` | `POST /media/sessions/:sessionId/participants/:participantId/force-mute` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:857` |
| `MediaModerationModule.clearForceMute` | `POST /media/sessions/:sessionId/participants/:participantId/clear-force-mute` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:862` |
| `MediaModerationModule.hideVideo` | `POST /media/sessions/:sessionId/participants/:participantId/hide-video` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:867` |
| `MediaModerationModule.showVideo` | `POST /media/sessions/:sessionId/participants/:participantId/show-video` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:872` |
| `MediaModerationModule.pin` | `POST /media/sessions/:sessionId/participants/:participantId/pin` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:877` |
| `MediaModerationModule.unpin` | `POST /media/sessions/:sessionId/participants/:participantId/unpin` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:882` |
| `MediaModerationModule.spotlight` | `POST /media/sessions/:sessionId/participants/:participantId/spotlight` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:887` |
| `MediaModerationModule.unspotlight` | `POST /media/sessions/:sessionId/participants/:participantId/unspotlight` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:892` |
| `MediaModerationModule.approveStageRequest` | `POST /media/sessions/:sessionId/participants/:participantId/approve-stage` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:897` |
| `MediaModerationModule.rejectStageRequest` | `POST /media/sessions/:sessionId/participants/:participantId/reject-stage` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:902` |
| `MediaModerationModule.inviteToStage` | `POST /media/sessions/:sessionId/participants/:participantId/invite-to-stage` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:907` |
| `MediaModerationModule.removeFromStage` | `POST /media/sessions/:sessionId/participants/:participantId/remove-from-stage` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:912` |
| `MediaModerationModule.promote` | `POST /media/sessions/:sessionId/participants/:participantId/promote` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:917` |
| `MediaModerationModule.demote` | `POST /media/sessions/:sessionId/participants/:participantId/demote` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:923` |
| `MediaModerationModule.kick` | `POST /media/sessions/:sessionId/participants/:participantId/kick` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:928` |
| `MediaModerationModule.ban` | `POST /media/sessions/:sessionId/participants/:participantId/ban` | `MediaParticipant` | `lib/src/media/media_module.dart:970` / `lib/src/media/media_module.dart:933` |
| `MediaVoiceRoomsModule.list` | `GET /media/voice-rooms` | `MediaSessionList` | `lib/src/media/media_module.dart:1000` |
| `MediaVoiceRoomsModule.create` | `POST /media/voice-rooms` | `MediaSession` | `lib/src/media/media_module.dart:1035` |
| `MediaVoiceRoomsModule.get` | `GET /media/voice-rooms/:roomId` | `MediaSession` | `lib/src/media/media_module.dart:1062` |
| `MediaVoiceRoomsModule.update` | `PATCH /media/voice-rooms/:roomId` | `MediaSession` | `lib/src/media/media_module.dart:1079` |
| `MediaVoiceRoomsModule.start` | `POST /media/voice-rooms/:roomId/start` | `MediaSession` | `lib/src/media/media_module.dart:1099` |
| `MediaVoiceRoomsModule.end` | `POST /media/voice-rooms/:roomId/end` | `MediaSession` | `lib/src/media/media_module.dart:1109` |
| `MediaVoiceRoomsModule.transferHost` | `POST /media/voice-rooms/:roomId/transfer-host` | `MediaParticipant` | `lib/src/media/media_module.dart:1123` |
| `MediaVoiceRoomsModule.participants` | `GET /media/voice-rooms/:roomId/participants` | `MediaParticipantList` | `lib/src/media/media_module.dart:1173` |
| `MediaVoiceRoomsModule.raiseHand` | `POST /media/voice-rooms/:roomId/participants/:participantId/raise-hand` | `MediaParticipant` | `lib/src/media/media_module.dart:1253` / `lib/src/media/media_module.dart:1196` |
| `MediaVoiceRoomsModule.lowerHand` | `POST /media/voice-rooms/:roomId/participants/:participantId/lower-hand` | `MediaParticipant` | `lib/src/media/media_module.dart:1253` / `lib/src/media/media_module.dart:1204` |
| `MediaVoiceRoomsModule.promote` | `POST /media/voice-rooms/:roomId/participants/:participantId/promote` | `MediaParticipant` | `lib/src/media/media_module.dart:1269` / `lib/src/media/media_module.dart:1209` |
| `MediaVoiceRoomsModule.demote` | `POST /media/voice-rooms/:roomId/participants/:participantId/demote` | `MediaParticipant` | `lib/src/media/media_module.dart:1269` / `lib/src/media/media_module.dart:1214` |
| `MediaVoiceRoomsModule.mute` | `POST /media/voice-rooms/:roomId/participants/:participantId/mute` | `MediaParticipant` | `lib/src/media/media_module.dart:1269` / `lib/src/media/media_module.dart:1219` |
| `MediaVoiceRoomsModule.unmute` | `POST /media/voice-rooms/:roomId/participants/:participantId/unmute` | `MediaParticipant` | `lib/src/media/media_module.dart:1269` / `lib/src/media/media_module.dart:1224` |
| `MediaVoiceRoomsModule.acceptHand` | `POST /media/voice-rooms/:roomId/participants/:participantId/accept-hand` | `MediaParticipant` | `lib/src/media/media_module.dart:1269` / `lib/src/media/media_module.dart:1229` |
| `MediaVoiceRoomsModule.rejectHand` | `POST /media/voice-rooms/:roomId/participants/:participantId/reject-hand` | `MediaParticipant` | `lib/src/media/media_module.dart:1269` / `lib/src/media/media_module.dart:1234` |
| `MediaVoiceRoomsModule.addModerator` | `POST /media/voice-rooms/:roomId/participants/:participantId/add-moderator` | `MediaParticipant` | `lib/src/media/media_module.dart:1269` / `lib/src/media/media_module.dart:1239` |
| `MediaVoiceRoomsModule.removeModerator` | `POST /media/voice-rooms/:roomId/participants/:participantId/remove-moderator` | `MediaParticipant` | `lib/src/media/media_module.dart:1269` / `lib/src/media/media_module.dart:1244` |
| `MediaBreakoutRoomsModule.list` | `GET /media/sessions/:sessionId/breakout-rooms` | `List<MediaBreakoutRoom>` | `lib/src/media/media_module.dart:1295` |
| `MediaBreakoutRoomsModule.get` | `GET /media/sessions/:sessionId/breakout-rooms/:roomId` | `MediaBreakoutRoom` | `lib/src/media/media_module.dart:1307` |
| `MediaBreakoutRoomsModule.create` | `POST /media/sessions/:sessionId/breakout-rooms` | `MediaBreakoutRoom` | `lib/src/media/media_module.dart:1320` |
| `MediaBreakoutRoomsModule.update` | `PATCH /media/sessions/:sessionId/breakout-rooms/:roomId` | `MediaBreakoutRoom` | `lib/src/media/media_module.dart:1336` |
| `MediaBreakoutRoomsModule.close` | `POST /media/sessions/:sessionId/breakout-rooms/:roomId/close` | `void` | `lib/src/media/media_module.dart:1348` |
| `MediaBreakoutRoomsModule.closeAll` | `POST /media/sessions/:sessionId/breakout-rooms/close-all` | `int` | `lib/src/media/media_module.dart:1362` |
| `MediaBreakoutRoomsModule.delete` | `DELETE /media/sessions/:sessionId/breakout-rooms/:roomId` | `void` | `lib/src/media/media_module.dart:1372` |
| `MediaBreakoutRoomsModule.move` | `POST /media/sessions/:sessionId/breakout-rooms/:roomId/participants/:participantId/move` | `MediaResource` | `lib/src/media/media_module.dart:1387` |
| `MediaBreakoutRoomsModule.returnToMain` | `POST /media/sessions/:sessionId/breakout-rooms/participants/:participantId/return` | `void` | `lib/src/media/media_module.dart:1405` |
| `MediaWaitingRoomModule.queue` | `GET /media/sessions/:sessionId/waiting-room/queue` | `List<MediaWaitingEntry>` | `lib/src/media/media_module.dart:1434` |
| `MediaWaitingRoomModule.status` | `GET /media/sessions/:sessionId/waiting-room/:entryId` | `MediaWaitingEntry` | `lib/src/media/media_module.dart:1453` |
| `MediaWaitingRoomModule.admitAll` | `POST /media/sessions/:sessionId/waiting-room/admit-all` | `int` | `lib/src/media/media_module.dart:1493` |
| `MediaWaitingRoomModule.admit` | `POST /media/sessions/:sessionId/waiting-room/:entryId/admit` | `MediaWaitingEntry` | `lib/src/media/media_module.dart:1507` / `lib/src/media/media_module.dart:1469` |
| `MediaWaitingRoomModule.reject` | `POST /media/sessions/:sessionId/waiting-room/:entryId/reject` | `MediaWaitingEntry` | `lib/src/media/media_module.dart:1507` / `lib/src/media/media_module.dart:1478` |
| `MediaWaitingRoomModule.ban` | `POST /media/sessions/:sessionId/waiting-room/:entryId/ban` | `MediaWaitingEntry` | `lib/src/media/media_module.dart:1507` / `lib/src/media/media_module.dart:1487` |
| `MediaSpeakerQueueModule.list` | `GET /media/sessions/:sessionId/speaker-queue` | `MediaSpeakerQueue` | `lib/src/media/media_module.dart:1535` |
| `MediaSpeakerQueueModule.join` | `POST /media/sessions/:sessionId/speaker-queue` | `MediaSpeakerQueueEntry` | `lib/src/media/media_module.dart:1551` |
| `MediaSpeakerQueueModule.leave` | `DELETE /media/sessions/:sessionId/speaker-queue/:participantId` | `void` | `lib/src/media/media_module.dart:1573` |
| `MediaSpeakerQueueModule.promote` | `POST /media/sessions/:sessionId/speaker-queue/promote` | `MediaSpeakerQueueEntry` | `lib/src/media/media_module.dart:1593` |
| `MediaSpeakerQueueModule.endTurn` | `POST /media/sessions/:sessionId/speaker-queue/entries/:entryId/end` | `void` | `lib/src/media/media_module.dart:1605` |
| `MediaSpeakerQueueModule.remove` | `DELETE /media/sessions/:sessionId/speaker-queue/entries/:entryId` | `void` | `lib/src/media/media_module.dart:1619` |
| `MediaSpeakerQueueModule.setPriority` | `PATCH /media/sessions/:sessionId/speaker-queue/entries/:entryId/priority` | `void` | `lib/src/media/media_module.dart:1637` |
| `MediaAttendanceModule.summary` | `GET /media/sessions/:sessionId/attendance` | `List<MediaResource>` | `lib/src/media/media_module.dart:1664` |
| `MediaAttendanceModule.events` | `GET /media/sessions/:sessionId/attendance/events` | `MediaPage<MediaResource>` | `lib/src/media/media_module.dart:1681` |
| `MediaModule.overview` | `GET /media/overview` | `MediaResource` | `lib/src/media/media_module.dart:1877` |
| `MediaModule.usage` | `GET /media/usage` | `List<MediaResource>` | `lib/src/media/media_module.dart:1885` |
| `MediaModule.getSettings` | `GET /media/settings` | `MediaSettings` | `lib/src/media/media_module.dart:1898` |
| `MediaModule.updateSettings` | `PUT /media/settings` | `MediaSettings` | `lib/src/media/media_module.dart:1935` |
