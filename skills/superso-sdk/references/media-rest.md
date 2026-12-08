# Media HTTP operations

Every route below is relative to the configured versioned API base URL. Read [Media lifecycle and credential handling](media.md) first. The HTTP inventory records runtime call sites and request expressions. The declarations and [type inventory](../inventories/types.json) define all request fields and optionality.

Route templates use `:parameter` for a segment encoded with `encodeURIComponent`. The table gives declaration locations and SDK calls. The [HTTP inventory](../inventories/http-endpoints.json) supplies runtime locations. Each operation has an independent typed invocation in [media-rest.ts](../examples/media-rest.ts).

Credential labels follow the bundled method comments. R = read key, W = write key, D = delete key, U = end-user token, H = privileged participant, P = target participant proof.

- [analytics](#analytics)
- [attendance](#attendance)
- [breakoutRooms](#breakoutrooms)
- [moderation](#moderation)
- [participants](#participants)
- [permissions](#permissions)
- [sessions](#sessions)
- [voiceRooms](#voicerooms)
- [settings](#settings)
- [speakerQueue](#speakerqueue)
- [speakers](#speakers)
- [telemetry](#telemetry)
- [usage](#usage)
- [waitingRoom](#waitingroom)

## analytics

| SDK signature on `media.analytics` | HTTP route | Credentials | Declaration |
|---|---|---|---|
| `overview(): Promise<MediaOverview>` | GET `/media/overview` | R | `dist/src/media/analytics.d.ts:9` |

## attendance

| SDK signature on `media.attendance` | HTTP route | Credentials | Declaration |
|---|---|---|---|
| `summary(sessionId: string): Promise<AttendanceSummaryResult>` | GET `/media/sessions/:sessionId/attendance` | R, U, H | `dist/src/media/attendance.d.ts:13` |
| `events(sessionId: string, params?: MediaPageParams): Promise<AttendanceEventsResult>` | GET `/media/sessions/:sessionId/attendance/events` | R, U, H | `dist/src/media/attendance.d.ts:15` |

## breakoutRooms

| SDK signature on `media.breakoutRooms` | HTTP route | Credentials | Declaration |
|---|---|---|---|
| `list(sessionId: string): Promise<ListBreakoutRoomsResult>` | GET `/media/sessions/:sessionId/breakout-rooms` | R | `dist/src/media/breakout-rooms.d.ts:20` |
| `get(sessionId: string, roomId: string): Promise<BreakoutRoomWithParticipants>` | GET `/media/sessions/:sessionId/breakout-rooms/:roomId` | R | `dist/src/media/breakout-rooms.d.ts:22` |
| `create(sessionId: string, request: BreakoutRoomRequest): Promise<BreakoutRoomWithParticipants>` | POST `/media/sessions/:sessionId/breakout-rooms` | W, U, H | `dist/src/media/breakout-rooms.d.ts:24` |
| `update(sessionId: string, roomId: string, request: BreakoutRoomRequest): Promise<BreakoutRoomWithParticipants>` | PATCH `/media/sessions/:sessionId/breakout-rooms/:roomId` | W, U, H | `dist/src/media/breakout-rooms.d.ts:26` |
| `close(sessionId: string, roomId: string): Promise<void>` | POST `/media/sessions/:sessionId/breakout-rooms/:roomId/close` | W, U, H | `dist/src/media/breakout-rooms.d.ts:28` |
| `closeAll(sessionId: string): Promise<CloseAllBreakoutRoomsResult>` | POST `/media/sessions/:sessionId/breakout-rooms/close-all` | W, U, H | `dist/src/media/breakout-rooms.d.ts:30` |
| `remove(sessionId: string, roomId: string): Promise<void>` | DELETE `/media/sessions/:sessionId/breakout-rooms/:roomId` | W, U, H | `dist/src/media/breakout-rooms.d.ts:32` |
| `move(sessionId: string, roomId: string, participantId: string): Promise<BreakoutRoomParticipant>` | POST `/media/sessions/:sessionId/breakout-rooms/:roomId/participants/:participantId/move` | W, U, H | `dist/src/media/breakout-rooms.d.ts:34` |
| `returnToMain(sessionId: string, participantId: string): Promise<void>` | POST `/media/sessions/:sessionId/breakout-rooms/participants/:participantId/return` | W, U, H | `dist/src/media/breakout-rooms.d.ts:36` |

## moderation

| SDK signature on `media.moderation` | HTTP route | Credentials | Declaration |
|---|---|---|---|
| `approveCamera(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/approve-camera` | W, U, H | `dist/src/media/moderation.d.ts:28` |
| `rejectCamera(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/reject-camera` | W, U, H | `dist/src/media/moderation.d.ts:30` |
| `revokeCamera(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/revoke-camera` | W, U, H | `dist/src/media/moderation.d.ts:32` |
| `approveMicrophone(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/approve-microphone` | W, U, H | `dist/src/media/moderation.d.ts:34` |
| `rejectMicrophone(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/reject-microphone` | W, U, H | `dist/src/media/moderation.d.ts:36` |
| `revokeMicrophone(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/revoke-microphone` | W, U, H | `dist/src/media/moderation.d.ts:38` |
| `approveScreen(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/approve-screen` | W, U, H | `dist/src/media/moderation.d.ts:40` |
| `rejectScreen(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/reject-screen` | W, U, H | `dist/src/media/moderation.d.ts:42` |
| `revokeScreen(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/revoke-screen` | W, U, H | `dist/src/media/moderation.d.ts:44` |
| `mute(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/mute` | W, U, H | `dist/src/media/moderation.d.ts:46` |
| `unmute(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/unmute` | W, U, H | `dist/src/media/moderation.d.ts:48` |
| `forceMute(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/force-mute` | W, U, H | `dist/src/media/moderation.d.ts:50` |
| `clearForceMute(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/clear-force-mute` | W, U, H | `dist/src/media/moderation.d.ts:52` |
| `hideVideo(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/hide-video` | W, U, H | `dist/src/media/moderation.d.ts:54` |
| `showVideo(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/show-video` | W, U, H | `dist/src/media/moderation.d.ts:56` |
| `pin(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/pin` | W, U, H | `dist/src/media/moderation.d.ts:58` |
| `unpin(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/unpin` | W, U, H | `dist/src/media/moderation.d.ts:60` |
| `spotlight(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/spotlight` | W, U, H | `dist/src/media/moderation.d.ts:62` |
| `unspotlight(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/unspotlight` | W, U, H | `dist/src/media/moderation.d.ts:64` |
| `approveStageRequest(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/approve-stage` | W, U, H | `dist/src/media/moderation.d.ts:66` |
| `rejectStageRequest(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/reject-stage` | W, U, H | `dist/src/media/moderation.d.ts:68` |
| `inviteToStage(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/invite-to-stage` | W, U, H | `dist/src/media/moderation.d.ts:70` |
| `removeFromStage(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/remove-from-stage` | W, U, H | `dist/src/media/moderation.d.ts:72` |
| `promote(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/promote` | W, U, H | `dist/src/media/moderation.d.ts:74` |
| `demote(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/demote` | W, U, H | `dist/src/media/moderation.d.ts:76` |
| `assignRole(sessionId: string, participantId: string, request: AssignRoleRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/assign-role` | W, U, H | `dist/src/media/moderation.d.ts:78` |
| `kick(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/kick` | W, U, H | `dist/src/media/moderation.d.ts:80` |
| `ban(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>` | POST `/media/sessions/:sessionId/participants/:participantId/ban` | W, U, H | `dist/src/media/moderation.d.ts:82` |

## participants

| SDK signature on `media.participants` | HTTP route | Credentials | Declaration |
|---|---|---|---|
| `list(params?: ListParticipantsParams): Promise<ListParticipantsResult>` | GET `/media/participants` | R | `dist/src/media/participants.d.ts:23` |
| `get(participantId: string): Promise<MediaParticipantDetail>` | GET `/media/participants/:participantId` | R | `dist/src/media/participants.d.ts:25` |
| `leave(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<void>` | POST `/media/sessions/:sessionId/participants/:participantId/leave` | W, P | `dist/src/media/participants.d.ts:31` |
| `updateMediaState(sessionId: string, participantId: string, request: MediaStateRequest, options?: ParticipantCallOptions): Promise<MediaParticipant>` | PATCH `/media/sessions/:sessionId/participants/:participantId/media-state` | W, P | `dist/src/media/participants.d.ts:38` |

## permissions

| SDK signature on `media.permissions` | HTTP route | Credentials | Declaration |
|---|---|---|---|
| `requestStage(sessionId: string, participantId: string, request?: SelfServiceRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>` | POST `/media/sessions/:sessionId/participants/:participantId/request-stage` | W, P | `dist/src/media/permissions.d.ts:28` |
| `cancelStageRequest(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>` | POST `/media/sessions/:sessionId/participants/:participantId/cancel-stage-request` | W, P | `dist/src/media/permissions.d.ts:30` |
| `acceptStageInvite(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>` | POST `/media/sessions/:sessionId/participants/:participantId/accept-stage-invite` | W, P | `dist/src/media/permissions.d.ts:32` |
| `declineStageInvite(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>` | POST `/media/sessions/:sessionId/participants/:participantId/decline-stage-invite` | W, P | `dist/src/media/permissions.d.ts:34` |
| `requestCamera(sessionId: string, participantId: string, request?: SelfServiceRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>` | POST `/media/sessions/:sessionId/participants/:participantId/request-camera` | W, P | `dist/src/media/permissions.d.ts:36` |
| `requestMicrophone(sessionId: string, participantId: string, request?: SelfServiceRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>` | POST `/media/sessions/:sessionId/participants/:participantId/request-microphone` | W, P | `dist/src/media/permissions.d.ts:38` |
| `requestScreen(sessionId: string, participantId: string, request?: SelfServiceRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>` | POST `/media/sessions/:sessionId/participants/:participantId/request-screen` | W, P | `dist/src/media/permissions.d.ts:40` |
| `cancelRequest(sessionId: string, participantId: string, request: CancelPermissionRequestRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>` | POST `/media/sessions/:sessionId/participants/:participantId/cancel-request` | W, P | `dist/src/media/permissions.d.ts:42` |
| `stopScreenShare(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>` | POST `/media/sessions/:sessionId/participants/:participantId/stop-screen-share` | W, P | `dist/src/media/permissions.d.ts:44` |
| `listRequests(sessionId: string): Promise<ListPermissionRequestsResult>` | GET `/media/sessions/:sessionId/permission-requests` | R, U, H | `dist/src/media/permissions.d.ts:46` |
| `audit(sessionId: string, params?: MediaPageParams): Promise<PermissionAuditResult>` | GET `/media/sessions/:sessionId/permission-audit` | R, U, H | `dist/src/media/permissions.d.ts:48` |

## sessions

| SDK signature on `media.sessions` | HTTP route | Credentials | Declaration |
|---|---|---|---|
| `join(sessionId: string, request?: JoinSessionRequest, options?: JoinOptions): Promise<MediaJoinResult>` | POST `/media/sessions/:sessionId/join` | W, U optional | `dist/src/media/sessions.d.ts:57` |
| `list(params?: ListSessionsParams): Promise<ListSessionsResult>` | GET `/media/sessions` | R | `dist/src/media/sessions.d.ts:28` |
| `create(request: CreateSessionRequest): Promise<MediaSession>` | POST `/media/sessions` | W, U optional | `dist/src/media/sessions.d.ts:34` |
| `resolveJoinToken(joinToken: string): Promise<JoinTokenResolution>` | GET `/media/sessions/by-join-token` | R | `dist/src/media/sessions.d.ts:36` |
| `get(sessionId: string): Promise<MediaSession>` | GET `/media/sessions/:sessionId` | R | `dist/src/media/sessions.d.ts:38` |
| `update(sessionId: string, request: UpdateSessionRequest): Promise<MediaSession>` | PATCH `/media/sessions/:sessionId` | W, U, H | `dist/src/media/sessions.d.ts:40` |
| `start(sessionId: string): Promise<MediaSession>` | POST `/media/sessions/:sessionId/start` | W. U + H if owned | `dist/src/media/sessions.d.ts:46` |
| `end(sessionId: string): Promise<MediaSession>` | POST `/media/sessions/:sessionId/end` | W, U, H | `dist/src/media/sessions.d.ts:48` |
| `delete(sessionId: string): Promise<MediaSession>` | DELETE `/media/sessions/:sessionId` | W, U, H | `dist/src/media/sessions.d.ts:50` |
| `participants(sessionId: string, params?: ListParticipantsParams): Promise<ListParticipantsResult>` | GET `/media/sessions/:sessionId/participants` | R | `dist/src/media/sessions.d.ts:59` |
| `getParticipant(sessionId: string, participantId: string): Promise<MediaParticipant>` | GET `/media/sessions/:sessionId/participants/:participantId` | R | `dist/src/media/sessions.d.ts:61` |
| `timeline(sessionId: string, params?: MediaPageParams): Promise<SessionTimelineResult>` | GET `/media/sessions/:sessionId/timeline` | R | `dist/src/media/sessions.d.ts:63` |
| `tracks(sessionId: string, params?: MediaPageParams): Promise<SessionTracksResult>` | GET `/media/sessions/:sessionId/tracks` | R | `dist/src/media/sessions.d.ts:65` |

## voiceRooms

| SDK signature on `media.voiceRooms` | HTTP route | Credentials | Declaration |
|---|---|---|---|
| `join(roomId: string, request?: JoinSessionRequest, options?: JoinOptions): Promise<MediaJoinResult>` | POST `/media/voice-rooms/:roomId/join` | W, U optional | `dist/src/media/voice-rooms.d.ts:40` |
| `list(params?: ListVoiceRoomsParams): Promise<ListVoiceRoomsResult>` | GET `/media/voice-rooms` | R | `dist/src/media/voice-rooms.d.ts:26` |
| `create(request: CreateVoiceRoomRequest): Promise<VoiceRoom>` | POST `/media/voice-rooms` | W, U optional | `dist/src/media/voice-rooms.d.ts:28` |
| `get(roomId: string): Promise<VoiceRoom>` | GET `/media/voice-rooms/:roomId` | R | `dist/src/media/voice-rooms.d.ts:30` |
| `update(roomId: string, request: UpdateVoiceRoomRequest): Promise<VoiceRoom>` | PATCH `/media/voice-rooms/:roomId` | W, U, H | `dist/src/media/voice-rooms.d.ts:32` |
| `start(roomId: string): Promise<VoiceRoom>` | POST `/media/voice-rooms/:roomId/start` | W. U + H if owned | `dist/src/media/voice-rooms.d.ts:34` |
| `end(roomId: string): Promise<VoiceRoom>` | POST `/media/voice-rooms/:roomId/end` | W, U, H | `dist/src/media/voice-rooms.d.ts:36` |
| `transferHost(roomId: string, participantId: string): Promise<MediaParticipant>` | POST `/media/voice-rooms/:roomId/transfer-host` | W, U, H (owner rank) | `dist/src/media/voice-rooms.d.ts:38` |
| `participants(roomId: string, params?: ListParticipantsParams): Promise<ListParticipantsResult>` | GET `/media/voice-rooms/:roomId/participants` | R | `dist/src/media/voice-rooms.d.ts:42` |
| `raiseHand(roomId: string, participantId: string, options?: ParticipantCallOptions): Promise<MediaParticipant>` | POST `/media/voice-rooms/:roomId/participants/:participantId/raise-hand` | W, P | `dist/src/media/voice-rooms.d.ts:46` |
| `lowerHand(roomId: string, participantId: string, options?: ParticipantCallOptions): Promise<MediaParticipant>` | POST `/media/voice-rooms/:roomId/participants/:participantId/lower-hand` | W, P | `dist/src/media/voice-rooms.d.ts:48` |
| `promote(roomId: string, participantId: string): Promise<MediaParticipant>` | POST `/media/voice-rooms/:roomId/participants/:participantId/promote` | W, U, H | `dist/src/media/voice-rooms.d.ts:50` |
| `demote(roomId: string, participantId: string): Promise<MediaParticipant>` | POST `/media/voice-rooms/:roomId/participants/:participantId/demote` | W, U, H | `dist/src/media/voice-rooms.d.ts:52` |
| `mute(roomId: string, participantId: string): Promise<MediaParticipant>` | POST `/media/voice-rooms/:roomId/participants/:participantId/mute` | W, U, H | `dist/src/media/voice-rooms.d.ts:54` |
| `unmute(roomId: string, participantId: string): Promise<MediaParticipant>` | POST `/media/voice-rooms/:roomId/participants/:participantId/unmute` | W, U, H | `dist/src/media/voice-rooms.d.ts:56` |
| `acceptHand(roomId: string, participantId: string): Promise<MediaParticipant>` | POST `/media/voice-rooms/:roomId/participants/:participantId/accept-hand` | W, U, H | `dist/src/media/voice-rooms.d.ts:58` |
| `rejectHand(roomId: string, participantId: string): Promise<MediaParticipant>` | POST `/media/voice-rooms/:roomId/participants/:participantId/reject-hand` | W, U, H | `dist/src/media/voice-rooms.d.ts:60` |
| `addModerator(roomId: string, participantId: string): Promise<MediaParticipant>` | POST `/media/voice-rooms/:roomId/participants/:participantId/add-moderator` | W, U, H (host only) | `dist/src/media/voice-rooms.d.ts:62` |
| `removeModerator(roomId: string, participantId: string): Promise<MediaParticipant>` | POST `/media/voice-rooms/:roomId/participants/:participantId/remove-moderator` | W, U, H (host only) | `dist/src/media/voice-rooms.d.ts:64` |

## settings

| SDK signature on `media.settings` | HTTP route | Credentials | Declaration |
|---|---|---|---|
| `get(): Promise<MediaSettings>` | GET `/media/settings` | R | `dist/src/media/settings.d.ts:10` |
| `update(request: UpdateMediaSettingsRequest): Promise<MediaSettings>` | PUT `/media/settings` | D | `dist/src/media/settings.d.ts:19` |

## speakerQueue

| SDK signature on `media.speakerQueue` | HTTP route | Credentials | Declaration |
|---|---|---|---|
| `list(sessionId: string): Promise<SpeakerQueueResult>` | GET `/media/sessions/:sessionId/speaker-queue` | R | `dist/src/media/speaker-queue.d.ts:18` |
| `join(sessionId: string, participantId: string, request?: JoinSpeakerQueueOptions, options?: ParticipantCallOptions): Promise<SpeakerQueueEntry>` | POST `/media/sessions/:sessionId/speaker-queue` | W, P | `dist/src/media/speaker-queue.d.ts:20` |
| `leave(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<void>` | DELETE `/media/sessions/:sessionId/speaker-queue/:participantId` | W. P or U + H | `dist/src/media/speaker-queue.d.ts:22` |
| `promote(sessionId: string, request?: PromoteSpeakerRequest): Promise<SpeakerQueueEntry>` | POST `/media/sessions/:sessionId/speaker-queue/promote` | W, U, H | `dist/src/media/speaker-queue.d.ts:24` |
| `endTurn(sessionId: string, entryId: string): Promise<void>` | POST `/media/sessions/:sessionId/speaker-queue/entries/:entryId/end` | W, U, H | `dist/src/media/speaker-queue.d.ts:26` |
| `remove(sessionId: string, entryId: string): Promise<void>` | DELETE `/media/sessions/:sessionId/speaker-queue/entries/:entryId` | W, U, H | `dist/src/media/speaker-queue.d.ts:28` |
| `setPriority(sessionId: string, entryId: string, priority: number): Promise<void>` | PATCH `/media/sessions/:sessionId/speaker-queue/entries/:entryId/priority` | W, U, H | `dist/src/media/speaker-queue.d.ts:30` |

## speakers

| SDK signature on `media.speakers` | HTTP route | Credentials | Declaration |
|---|---|---|---|
| `list(sessionId: string): Promise<ActiveSpeakersResult>` | GET `/media/sessions/:sessionId/speakers` | R | `dist/src/media/speakers.d.ts:14` |

## telemetry

| SDK signature on `media.telemetry` | HTTP route | Credentials | Declaration |
|---|---|---|---|
| `push(participantId: string, payload: TelemetryPayload, options?: ParticipantCallOptions): Promise<MediaParticipant \| null>` | PATCH `/media/participants/:participantId/telemetry` | W, P | `dist/src/media/telemetry.d.ts:20` |

## usage

| SDK signature on `media.usage` | HTTP route | Credentials | Declaration |
|---|---|---|---|
| `get(days?: number): Promise<DailyUsageResult>` | GET `/media/usage` | R | `dist/src/media/usage.d.ts:9` |

## waitingRoom

| SDK signature on `media.waitingRoom` | HTTP route | Credentials | Declaration |
|---|---|---|---|
| `queue(sessionId: string): Promise<WaitingRoomQueue>` | GET `/media/sessions/:sessionId/waiting-room/queue` | R, U, H | `dist/src/media/waiting-room.d.ts:24` |
| `status(sessionId: string, entryId: string, options?: ParticipantCallOptions): Promise<WaitingRoomEntry>` | GET `/media/sessions/:sessionId/waiting-room/:entryId` | R. Entry token or U + H | `dist/src/media/waiting-room.d.ts:30` |
| `admitAll(sessionId: string): Promise<AdmitAllResult>` | POST `/media/sessions/:sessionId/waiting-room/admit-all` | W, U, H | `dist/src/media/waiting-room.d.ts:32` |
| `admit(sessionId: string, entryId: string, request?: WaitingRoomDecisionRequest): Promise<WaitingRoomEntry>` | POST `/media/sessions/:sessionId/waiting-room/:entryId/admit` | W, U, H | `dist/src/media/waiting-room.d.ts:34` |
| `reject(sessionId: string, entryId: string, request?: WaitingRoomDecisionRequest): Promise<WaitingRoomEntry>` | POST `/media/sessions/:sessionId/waiting-room/:entryId/reject` | W, U, H | `dist/src/media/waiting-room.d.ts:36` |
| `ban(sessionId: string, entryId: string, request?: WaitingRoomDecisionRequest): Promise<WaitingRoomEntry>` | POST `/media/sessions/:sessionId/waiting-room/:entryId/ban` | W, U, H | `dist/src/media/waiting-room.d.ts:38` |

Publisher helper aliases `media.publishers.requestCamera`, `requestMicrophone`, `requestScreen`, and `stopScreenShare` delegate to `media.permissions` and have the same routes, proof and return values. See `dist/src/media/publishers.js:26–39`.
