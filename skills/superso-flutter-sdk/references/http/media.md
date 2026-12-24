# HTTP routes for media

[Domain behavior and usage](../media.md). This table records concrete dispatches. Use the [route inventory](../../inventories/http-routes.json) for source body, query, header, and decoder expressions, including wrapper arguments and exact encoding. [Typed call adapters](../../examples/lib/routes/media.dart) preserve each operation’s argument shape. See the [shared transport](../transport-and-errors.md) for headers, errors, cancellation and retries.

| Operation | Method and relative path | Response data type | Source |
|---|---|---|---|
| `MediaSessionsModule.join` | `POST /media/sessions/:sessionId/join` | `MediaJoinResult` | `lib/src/media/media_module.dart:134` / `lib/src/media/media_module.dart:380` |
| `MediaVoiceRoomsModule.join` | `POST /media/voice-rooms/:roomId/join` | `MediaJoinResult` | `lib/src/media/media_module.dart:134` / `lib/src/media/media_module.dart:1447` |
| `MediaSessionsModule.create` | `POST /media/sessions` | `MediaSession` | `lib/src/media/media_module.dart:208` |
| `MediaSessionsModule.list` | `GET /media/sessions` | `MediaSessionList` | `lib/src/media/media_module.dart:250` |
| `MediaSessionsModule.byJoinToken` | `GET /media/sessions/by-join-token` | `MediaJoinTokenResolution` | `lib/src/media/media_module.dart:268` |
| `MediaSessionsModule.get` | `GET /media/sessions/:sessionId` | `MediaSession` | `lib/src/media/media_module.dart:281` |
| `MediaSessionsModule.update` | `PATCH /media/sessions/:sessionId` | `MediaSession` | `lib/src/media/media_module.dart:305` |
| `MediaSessionsModule.start` | `POST /media/sessions/:sessionId/start` | `MediaSession` | `lib/src/media/media_module.dart:331` |
| `MediaSessionsModule.end` | `POST /media/sessions/:sessionId/end` | `MediaSession` | `lib/src/media/media_module.dart:341` |
| `MediaSessionsModule.cancel` | `DELETE /media/sessions/:sessionId` | `MediaSession` | `lib/src/media/media_module.dart:352` |
| `MediaSessionsModule.participants` | `GET /media/sessions/:sessionId/participants` | `MediaParticipantList` | `lib/src/media/media_module.dart:408` |
| `MediaSessionsModule.getParticipant` | `GET /media/sessions/:sessionId/participants/:participantId` | `MediaParticipant` | `lib/src/media/media_module.dart:431` |
| `MediaSessionsModule.leave` | `POST /media/sessions/:sessionId/participants/:participantId/leave` | `void` | `lib/src/media/media_module.dart:447` |
| `MediaSessionsModule.updateMediaState` | `PATCH /media/sessions/:sessionId/participants/:participantId/media-state` | `MediaParticipant` | `lib/src/media/media_module.dart:470` |
| `MediaSessionsModule.speakers` | `GET /media/sessions/:sessionId/speakers` | `List<MediaParticipant>` | `lib/src/media/media_module.dart:491` |
| `MediaSessionsModule.timeline` | `GET /media/sessions/:sessionId/timeline` | `MediaPage<MediaResource>` | `lib/src/media/media_module.dart:508` |
| `MediaSessionsModule.tracks` | `GET /media/sessions/:sessionId/tracks` | `MediaPage<MediaResource>` | `lib/src/media/media_module.dart:524` |
| `MediaSessionsModule.getPlacement` | `GET /media/sessions/:sessionId/placement` | `SessionPlacement` | `lib/src/media/media_module.dart:537` |
| `MediaSessionsModule.setConsent` | `PUT /media/sessions/:sessionId/consent` | `RecordingConsent` | `lib/src/media/media_module.dart:552` |
| `MediaSessionsModule.getConsent` | `GET /media/sessions/:sessionId/consent` | `RecordingConsent` | `lib/src/media/media_module.dart:564` |
| `MediaSessionsModule.createJob` | `POST /media/sessions/:sessionId/jobs` | `ProcessingJob` | `lib/src/media/media_module.dart:584` |
| `MediaSessionsModule.listJobs` | `GET /media/sessions/:sessionId/jobs` | `List<ProcessingJob>` | `lib/src/media/media_module.dart:595` |
| `MediaSessionsModule.getJob` | `GET /media/sessions/:sessionId/jobs/:jobId` | `ProcessingJob` | `lib/src/media/media_module.dart:606` |
| `MediaSessionsModule.cancelJob` | `POST /media/sessions/:sessionId/jobs/:jobId/cancel` | `ProcessingJob` | `lib/src/media/media_module.dart:617` |
| `MediaSessionsModule.deleteJob` | `DELETE /media/sessions/:sessionId/jobs/:jobId` | `void` | `lib/src/media/media_module.dart:628` |
| `MediaSessionsModule.startRecording` | `POST /media/sessions/:sessionId/recording/start` | `void` | `lib/src/media/media_module.dart:640` |
| `MediaSessionsModule.pauseRecording` | `POST /media/sessions/:sessionId/recording/pause` | `void` | `lib/src/media/media_module.dart:653` |
| `MediaSessionsModule.resumeRecording` | `POST /media/sessions/:sessionId/recording/resume` | `void` | `lib/src/media/media_module.dart:666` |
| `MediaSessionsModule.stopRecording` | `POST /media/sessions/:sessionId/recording/stop` | `ProcessingJob` | `lib/src/media/media_module.dart:681` |
| `MediaSessionsModule.recordingStatus` | `GET /media/sessions/:sessionId/recording` | `bool` | `lib/src/media/media_module.dart:697` |
| `MediaSessionsModule.recordingDetails` | `GET /media/sessions/:sessionId/recording` | `RecordingStatus` | `lib/src/media/media_module.dart:710` |
| `MediaSessionsModule.issueViewerLease` | `POST /media/sessions/:sessionId/leases` | `ViewerLease` | `lib/src/media/media_module.dart:732` |
| `MediaSessionsModule.renewViewerLease` | `POST /media/leases/:leaseToken/renew` | `ViewerLease` | `lib/src/media/media_module.dart:745` |
| `MediaSessionsModule.revokeViewerLease` | `POST /media/leases/:leaseToken/revoke` | `void` | `lib/src/media/media_module.dart:756` |
| `MediaSessionsModule.streamDelivery` | `GET /media/leases/:leaseToken/stream` | `ViewerLease` | `lib/src/media/media_module.dart:780` |
| `MediaParticipantsModule.list` | `GET /media/participants` | `MediaParticipantList` | `lib/src/media/media_module.dart:812` |
| `MediaParticipantsModule.get` | `GET /media/participants/:participantId` | `MediaParticipantDetail` | `lib/src/media/media_module.dart:832` |
| `MediaParticipantsModule.pushTelemetry` | `PATCH /media/participants/:participantId/telemetry` | `MediaParticipant?` | `lib/src/media/media_module.dart:857` |
| `MediaPermissionsModule.listRequests` | `GET /media/sessions/:sessionId/permission-requests` | `List<PermissionRequest>` | `lib/src/media/media_module.dart:1038` |
| `MediaPermissionsModule.audit` | `GET /media/sessions/:sessionId/permission-audit` | `MediaPage<MediaResource>` | `lib/src/media/media_module.dart:1055` |
| `MediaPermissionsModule.requestStage` | `POST /media/sessions/:sessionId/participants/:participantId/request-stage` | `MediaSelfServiceResult` | `lib/src/media/media_module.dart:1071` / `lib/src/media/media_module.dart:901` |
| `MediaPermissionsModule.cancelStageRequest` | `POST /media/sessions/:sessionId/participants/:participantId/cancel-stage-request` | `MediaSelfServiceResult` | `lib/src/media/media_module.dart:1071` / `lib/src/media/media_module.dart:910` |
| `MediaPermissionsModule.acceptStageInvite` | `POST /media/sessions/:sessionId/participants/:participantId/accept-stage-invite` | `MediaSelfServiceResult` | `lib/src/media/media_module.dart:1071` / `lib/src/media/media_module.dart:919` |
| `MediaPermissionsModule.declineStageInvite` | `POST /media/sessions/:sessionId/participants/:participantId/decline-stage-invite` | `MediaSelfServiceResult` | `lib/src/media/media_module.dart:1071` / `lib/src/media/media_module.dart:928` |
| `MediaPermissionsModule.requestCamera` | `POST /media/sessions/:sessionId/participants/:participantId/request-camera` | `MediaSelfServiceResult` | `lib/src/media/media_module.dart:1071` / `lib/src/media/media_module.dart:938` |
| `MediaPermissionsModule.requestMicrophone` | `POST /media/sessions/:sessionId/participants/:participantId/request-microphone` | `MediaSelfServiceResult` | `lib/src/media/media_module.dart:1071` / `lib/src/media/media_module.dart:948` |
| `MediaPermissionsModule.requestScreen` | `POST /media/sessions/:sessionId/participants/:participantId/request-screen` | `MediaSelfServiceResult` | `lib/src/media/media_module.dart:1071` / `lib/src/media/media_module.dart:958` |
| `MediaPermissionsModule.cancelRequest` | `POST /media/sessions/:sessionId/participants/:participantId/cancel-request` | `MediaSelfServiceResult` | `lib/src/media/media_module.dart:1071` / `lib/src/media/media_module.dart:974` |
| `MediaPermissionsModule.stopScreenShare` | `POST /media/sessions/:sessionId/participants/:participantId/stop-screen-share` | `MediaSelfServiceResult` | `lib/src/media/media_module.dart:1071` / `lib/src/media/media_module.dart:989` |
| `MediaPermissionsModule.acceptSuccession` | `POST /media/sessions/:sessionId/participants/:participantId/accept-succession` | `MediaSelfServiceResult` | `lib/src/media/media_module.dart:1071` / `lib/src/media/media_module.dart:1001` |
| `MediaPermissionsModule.declineSuccession` | `POST /media/sessions/:sessionId/participants/:participantId/decline-succession` | `MediaSelfServiceResult` | `lib/src/media/media_module.dart:1071` / `lib/src/media/media_module.dart:1011` |
| `MediaPermissionsModule.acceptCall` | `POST /media/sessions/:sessionId/participants/:participantId/accept-call` | `MediaSelfServiceResult` | `lib/src/media/media_module.dart:1071` / `lib/src/media/media_module.dart:1023` |
| `MediaPermissionsModule.declineCall` | `POST /media/sessions/:sessionId/participants/:participantId/decline-call` | `MediaSelfServiceResult` | `lib/src/media/media_module.dart:1071` / `lib/src/media/media_module.dart:1032` |
| `MediaModerationModule.assignRole` | `POST /media/sessions/:sessionId/participants/:participantId/assign-role` | `MediaParticipant` | `lib/src/media/media_module.dart:1254` |
| `MediaModerationModule.approveCamera` | `POST /media/sessions/:sessionId/participants/:participantId/approve-camera` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1103` |
| `MediaModerationModule.rejectCamera` | `POST /media/sessions/:sessionId/participants/:participantId/reject-camera` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1108` |
| `MediaModerationModule.revokeCamera` | `POST /media/sessions/:sessionId/participants/:participantId/revoke-camera` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1113` |
| `MediaModerationModule.approveMicrophone` | `POST /media/sessions/:sessionId/participants/:participantId/approve-microphone` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1118` |
| `MediaModerationModule.rejectMicrophone` | `POST /media/sessions/:sessionId/participants/:participantId/reject-microphone` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1123` |
| `MediaModerationModule.revokeMicrophone` | `POST /media/sessions/:sessionId/participants/:participantId/revoke-microphone` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1128` |
| `MediaModerationModule.approveScreen` | `POST /media/sessions/:sessionId/participants/:participantId/approve-screen` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1133` |
| `MediaModerationModule.rejectScreen` | `POST /media/sessions/:sessionId/participants/:participantId/reject-screen` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1138` |
| `MediaModerationModule.revokeScreen` | `POST /media/sessions/:sessionId/participants/:participantId/revoke-screen` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1143` |
| `MediaModerationModule.mute` | `POST /media/sessions/:sessionId/participants/:participantId/mute` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1148` |
| `MediaModerationModule.unmute` | `POST /media/sessions/:sessionId/participants/:participantId/unmute` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1153` |
| `MediaModerationModule.forceMute` | `POST /media/sessions/:sessionId/participants/:participantId/force-mute` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1159` |
| `MediaModerationModule.clearForceMute` | `POST /media/sessions/:sessionId/participants/:participantId/clear-force-mute` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1164` |
| `MediaModerationModule.hideVideo` | `POST /media/sessions/:sessionId/participants/:participantId/hide-video` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1169` |
| `MediaModerationModule.showVideo` | `POST /media/sessions/:sessionId/participants/:participantId/show-video` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1174` |
| `MediaModerationModule.pin` | `POST /media/sessions/:sessionId/participants/:participantId/pin` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1179` |
| `MediaModerationModule.unpin` | `POST /media/sessions/:sessionId/participants/:participantId/unpin` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1184` |
| `MediaModerationModule.spotlight` | `POST /media/sessions/:sessionId/participants/:participantId/spotlight` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1189` |
| `MediaModerationModule.unspotlight` | `POST /media/sessions/:sessionId/participants/:participantId/unspotlight` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1194` |
| `MediaModerationModule.approveStageRequest` | `POST /media/sessions/:sessionId/participants/:participantId/approve-stage` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1199` |
| `MediaModerationModule.rejectStageRequest` | `POST /media/sessions/:sessionId/participants/:participantId/reject-stage` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1204` |
| `MediaModerationModule.inviteToStage` | `POST /media/sessions/:sessionId/participants/:participantId/invite-to-stage` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1209` |
| `MediaModerationModule.removeFromStage` | `POST /media/sessions/:sessionId/participants/:participantId/remove-from-stage` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1214` |
| `MediaModerationModule.promote` | `POST /media/sessions/:sessionId/participants/:participantId/promote` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1219` |
| `MediaModerationModule.demote` | `POST /media/sessions/:sessionId/participants/:participantId/demote` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1225` |
| `MediaModerationModule.kick` | `POST /media/sessions/:sessionId/participants/:participantId/kick` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1230` |
| `MediaModerationModule.ban` | `POST /media/sessions/:sessionId/participants/:participantId/ban` | `MediaParticipant` | `lib/src/media/media_module.dart:1272` / `lib/src/media/media_module.dart:1235` |
| `MediaVoiceRoomsModule.list` | `GET /media/voice-rooms` | `MediaSessionList` | `lib/src/media/media_module.dart:1302` |
| `MediaVoiceRoomsModule.create` | `POST /media/voice-rooms` | `MediaSession` | `lib/src/media/media_module.dart:1337` |
| `MediaVoiceRoomsModule.get` | `GET /media/voice-rooms/:roomId` | `MediaSession` | `lib/src/media/media_module.dart:1364` |
| `MediaVoiceRoomsModule.update` | `PATCH /media/voice-rooms/:roomId` | `MediaSession` | `lib/src/media/media_module.dart:1381` |
| `MediaVoiceRoomsModule.start` | `POST /media/voice-rooms/:roomId/start` | `MediaSession` | `lib/src/media/media_module.dart:1401` |
| `MediaVoiceRoomsModule.end` | `POST /media/voice-rooms/:roomId/end` | `MediaSession` | `lib/src/media/media_module.dart:1411` |
| `MediaVoiceRoomsModule.transferHost` | `POST /media/voice-rooms/:roomId/transfer-host` | `MediaParticipant` | `lib/src/media/media_module.dart:1425` |
| `MediaVoiceRoomsModule.participants` | `GET /media/voice-rooms/:roomId/participants` | `MediaParticipantList` | `lib/src/media/media_module.dart:1475` |
| `MediaVoiceRoomsModule.raiseHand` | `POST /media/voice-rooms/:roomId/participants/:participantId/raise-hand` | `MediaParticipant` | `lib/src/media/media_module.dart:1555` / `lib/src/media/media_module.dart:1498` |
| `MediaVoiceRoomsModule.lowerHand` | `POST /media/voice-rooms/:roomId/participants/:participantId/lower-hand` | `MediaParticipant` | `lib/src/media/media_module.dart:1555` / `lib/src/media/media_module.dart:1506` |
| `MediaVoiceRoomsModule.promote` | `POST /media/voice-rooms/:roomId/participants/:participantId/promote` | `MediaParticipant` | `lib/src/media/media_module.dart:1571` / `lib/src/media/media_module.dart:1511` |
| `MediaVoiceRoomsModule.demote` | `POST /media/voice-rooms/:roomId/participants/:participantId/demote` | `MediaParticipant` | `lib/src/media/media_module.dart:1571` / `lib/src/media/media_module.dart:1516` |
| `MediaVoiceRoomsModule.mute` | `POST /media/voice-rooms/:roomId/participants/:participantId/mute` | `MediaParticipant` | `lib/src/media/media_module.dart:1571` / `lib/src/media/media_module.dart:1521` |
| `MediaVoiceRoomsModule.unmute` | `POST /media/voice-rooms/:roomId/participants/:participantId/unmute` | `MediaParticipant` | `lib/src/media/media_module.dart:1571` / `lib/src/media/media_module.dart:1526` |
| `MediaVoiceRoomsModule.acceptHand` | `POST /media/voice-rooms/:roomId/participants/:participantId/accept-hand` | `MediaParticipant` | `lib/src/media/media_module.dart:1571` / `lib/src/media/media_module.dart:1531` |
| `MediaVoiceRoomsModule.rejectHand` | `POST /media/voice-rooms/:roomId/participants/:participantId/reject-hand` | `MediaParticipant` | `lib/src/media/media_module.dart:1571` / `lib/src/media/media_module.dart:1536` |
| `MediaVoiceRoomsModule.addModerator` | `POST /media/voice-rooms/:roomId/participants/:participantId/add-moderator` | `MediaParticipant` | `lib/src/media/media_module.dart:1571` / `lib/src/media/media_module.dart:1541` |
| `MediaVoiceRoomsModule.removeModerator` | `POST /media/voice-rooms/:roomId/participants/:participantId/remove-moderator` | `MediaParticipant` | `lib/src/media/media_module.dart:1571` / `lib/src/media/media_module.dart:1546` |
| `MediaBreakoutRoomsModule.list` | `GET /media/sessions/:sessionId/breakout-rooms` | `List<MediaBreakoutRoom>` | `lib/src/media/media_module.dart:1597` |
| `MediaBreakoutRoomsModule.get` | `GET /media/sessions/:sessionId/breakout-rooms/:roomId` | `MediaBreakoutRoom` | `lib/src/media/media_module.dart:1609` |
| `MediaBreakoutRoomsModule.create` | `POST /media/sessions/:sessionId/breakout-rooms` | `MediaBreakoutRoom` | `lib/src/media/media_module.dart:1622` |
| `MediaBreakoutRoomsModule.update` | `PATCH /media/sessions/:sessionId/breakout-rooms/:roomId` | `MediaBreakoutRoom` | `lib/src/media/media_module.dart:1638` |
| `MediaBreakoutRoomsModule.close` | `POST /media/sessions/:sessionId/breakout-rooms/:roomId/close` | `void` | `lib/src/media/media_module.dart:1650` |
| `MediaBreakoutRoomsModule.closeAll` | `POST /media/sessions/:sessionId/breakout-rooms/close-all` | `int` | `lib/src/media/media_module.dart:1664` |
| `MediaBreakoutRoomsModule.delete` | `DELETE /media/sessions/:sessionId/breakout-rooms/:roomId` | `void` | `lib/src/media/media_module.dart:1674` |
| `MediaBreakoutRoomsModule.move` | `POST /media/sessions/:sessionId/breakout-rooms/:roomId/participants/:participantId/move` | `MediaResource` | `lib/src/media/media_module.dart:1689` |
| `MediaBreakoutRoomsModule.returnToMain` | `POST /media/sessions/:sessionId/breakout-rooms/participants/:participantId/return` | `void` | `lib/src/media/media_module.dart:1707` |
| `MediaWaitingRoomModule.queue` | `GET /media/sessions/:sessionId/waiting-room/queue` | `List<MediaWaitingEntry>` | `lib/src/media/media_module.dart:1736` |
| `MediaWaitingRoomModule.status` | `GET /media/sessions/:sessionId/waiting-room/:entryId` | `MediaWaitingEntry` | `lib/src/media/media_module.dart:1755` |
| `MediaWaitingRoomModule.admitAll` | `POST /media/sessions/:sessionId/waiting-room/admit-all` | `int` | `lib/src/media/media_module.dart:1795` |
| `MediaWaitingRoomModule.admit` | `POST /media/sessions/:sessionId/waiting-room/:entryId/admit` | `MediaWaitingEntry` | `lib/src/media/media_module.dart:1809` / `lib/src/media/media_module.dart:1771` |
| `MediaWaitingRoomModule.reject` | `POST /media/sessions/:sessionId/waiting-room/:entryId/reject` | `MediaWaitingEntry` | `lib/src/media/media_module.dart:1809` / `lib/src/media/media_module.dart:1780` |
| `MediaWaitingRoomModule.ban` | `POST /media/sessions/:sessionId/waiting-room/:entryId/ban` | `MediaWaitingEntry` | `lib/src/media/media_module.dart:1809` / `lib/src/media/media_module.dart:1789` |
| `MediaSpeakerQueueModule.list` | `GET /media/sessions/:sessionId/speaker-queue` | `MediaSpeakerQueue` | `lib/src/media/media_module.dart:1837` |
| `MediaSpeakerQueueModule.join` | `POST /media/sessions/:sessionId/speaker-queue` | `MediaSpeakerQueueEntry` | `lib/src/media/media_module.dart:1853` |
| `MediaSpeakerQueueModule.leave` | `DELETE /media/sessions/:sessionId/speaker-queue/:participantId` | `void` | `lib/src/media/media_module.dart:1875` |
| `MediaSpeakerQueueModule.promote` | `POST /media/sessions/:sessionId/speaker-queue/promote` | `MediaSpeakerQueueEntry` | `lib/src/media/media_module.dart:1895` |
| `MediaSpeakerQueueModule.endTurn` | `POST /media/sessions/:sessionId/speaker-queue/entries/:entryId/end` | `void` | `lib/src/media/media_module.dart:1907` |
| `MediaSpeakerQueueModule.remove` | `DELETE /media/sessions/:sessionId/speaker-queue/entries/:entryId` | `void` | `lib/src/media/media_module.dart:1921` |
| `MediaSpeakerQueueModule.setPriority` | `PATCH /media/sessions/:sessionId/speaker-queue/entries/:entryId/priority` | `void` | `lib/src/media/media_module.dart:1939` |
| `MediaAttendanceModule.summary` | `GET /media/sessions/:sessionId/attendance` | `List<MediaResource>` | `lib/src/media/media_module.dart:1966` |
| `MediaAttendanceModule.events` | `GET /media/sessions/:sessionId/attendance/events` | `MediaPage<MediaResource>` | `lib/src/media/media_module.dart:1983` |
| `MediaModule.overview` | `GET /media/overview` | `MediaResource` | `lib/src/media/media_module.dart:2179` |
| `MediaModule.usage` | `GET /media/usage` | `List<MediaResource>` | `lib/src/media/media_module.dart:2187` |
| `MediaModule.getSettings` | `GET /media/settings` | `MediaSettings` | `lib/src/media/media_module.dart:2200` |
| `MediaModule.getCapabilities` | `GET /media/capabilities` | `MediaCapabilitiesResponse` | `lib/src/media/media_module.dart:2211` |
| `MediaModule.listRegions` | `GET /media/regions` | `List<MediaRegion>` | `lib/src/media/media_module.dart:2223` |
| `MediaModule.announceE2EEKey` | `POST /media/sessions/:sessionId/e2ee/keys` | `E2EEKey` | `lib/src/media/media_module.dart:2244` |
| `MediaModule.listE2EEKeys` | `GET /media/sessions/:sessionId/e2ee/keys` | `List<E2EEKey>` | `lib/src/media/media_module.dart:2261` |
| `MediaModule.createRtmpSource` | `POST /media/sessions/:sessionId/rtmp-sources` | `RtmpSource` | `lib/src/media/media_module.dart:2277` |
| `MediaModule.listRtmpSources` | `GET /media/sessions/:sessionId/rtmp-sources` | `List<RtmpSource>` | `lib/src/media/media_module.dart:2289` |
| `MediaModule.regenerateStreamKey` | `POST /media/sessions/:sessionId/rtmp-sources/:sourceId/regenerate-key` | `RtmpSource` | `lib/src/media/media_module.dart:2304` |
| `MediaModule.deleteRtmpSource` | `DELETE /media/sessions/:sessionId/rtmp-sources/:sourceId` | `void` | `lib/src/media/media_module.dart:2319` |
| `MediaModule.requestAIJob` | `POST /media/sessions/:sessionId/ai-jobs` | `AIJob` | `lib/src/media/media_module.dart:2338` |
| `MediaModule.listAIJobs` | `GET /media/sessions/:sessionId/ai-jobs` | `List<AIJob>` | `lib/src/media/media_module.dart:2350` |
| `MediaModule.getAIJob` | `GET /media/sessions/:sessionId/ai-jobs/:jobId` | `AIJob` | `lib/src/media/media_module.dart:2361` |
| `MediaModule.processAIJob` | `POST /media/sessions/:sessionId/ai-jobs/:jobId/process` | `AIJob` | `lib/src/media/media_module.dart:2375` |
| `MediaModule.cancelAIJob` | `DELETE /media/sessions/:sessionId/ai-jobs/:jobId` | `void` | `lib/src/media/media_module.dart:2387` |
| `MediaModule.dialOut` | `POST /media/sessions/:sessionId/sip/dial` | `SipLeg` | `lib/src/media/media_module.dart:2404` |
| `MediaModule.listSipLegs` | `GET /media/sessions/:sessionId/sip/legs` | `List<SipLeg>` | `lib/src/media/media_module.dart:2420` |
| `MediaModule.hangupSipLeg` | `DELETE /media/sessions/:sessionId/sip/legs/:legId` | `void` | `lib/src/media/media_module.dart:2431` |
| `MediaModule.updateSettings` | `PUT /media/settings` | `MediaSettings` | `lib/src/media/media_module.dart:2468` |
