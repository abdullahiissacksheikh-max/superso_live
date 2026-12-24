# media: interfaces

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## IAttendanceModule

Root type-only export.

Evidence: `dist/src/media/interfaces.d.ts:156`.

```ts
export interface IAttendanceModule  {
  summary(sessionId: string): Promise<AttendanceSummaryResult>;
  events(sessionId: string, params?: MediaPageParams): Promise<AttendanceEventsResult>;
}
```

## IBreakoutRoomsModule

Root type-only export.

Evidence: `dist/src/media/interfaces.d.ts:125`.

```ts
export interface IBreakoutRoomsModule  {
  list(sessionId: string): Promise<ListBreakoutRoomsResult>;
  get(sessionId: string, roomId: string): Promise<BreakoutRoomWithParticipants>;
  create(sessionId: string, request: BreakoutRoomRequest): Promise<BreakoutRoomWithParticipants>;
  update(sessionId: string, roomId: string, request: BreakoutRoomRequest): Promise<BreakoutRoomWithParticipants>;
  close(sessionId: string, roomId: string): Promise<void>;
  closeAll(sessionId: string): Promise<CloseAllBreakoutRoomsResult>;
  remove(sessionId: string, roomId: string): Promise<void>;
  move(sessionId: string, roomId: string, participantId: string): Promise<BreakoutRoomParticipant>;
  returnToMain(sessionId: string, participantId: string): Promise<void>;
}
```

## IMediaAnalyticsModule

Root type-only export.

Evidence: `dist/src/media/interfaces.d.ts:65`.

```ts
export interface IMediaAnalyticsModule  {
  overview(): Promise<MediaOverview>;
}
```

## IModerationModule

Root type-only export.

Evidence: `dist/src/media/interfaces.d.ts:76`.

```ts
export interface IModerationModule  {
  approveCamera(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  rejectCamera(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  revokeCamera(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  approveMicrophone(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  rejectMicrophone(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  revokeMicrophone(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  approveScreen(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  rejectScreen(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  revokeScreen(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  mute(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  unmute(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  forceMute(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  clearForceMute(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  hideVideo(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  showVideo(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  pin(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  unpin(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  spotlight(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  unspotlight(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  approveStageRequest(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  rejectStageRequest(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  inviteToStage(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  removeFromStage(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  promote(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  demote(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  assignRole(sessionId: string, participantId: string, request: AssignRoleRequest): Promise<MediaParticipant>;
  kick(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
  ban(sessionId: string, participantId: string, request?: ModerationReasonRequest): Promise<MediaParticipant>;
}
```

## IParticipantsModule

Root type-only export.

Evidence: `dist/src/media/interfaces.d.ts:27`.

```ts
export interface IParticipantsModule  {
  list(params?: ListParticipantsParams): Promise<ListParticipantsResult>;
  get(participantId: string): Promise<MediaParticipantDetail>;
  leave(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<void>;
  updateMediaState(sessionId: string, participantId: string, request: MediaStateRequest, options?: ParticipantCallOptions): Promise<MediaParticipant>;
}
```

## IPermissionsModule

Root type-only export.

Evidence: `dist/src/media/interfaces.d.ts:107`.

```ts
export interface IPermissionsModule  {
  requestStage(sessionId: string, participantId: string, request?: SelfServiceRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  cancelStageRequest(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  acceptStageInvite(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  declineStageInvite(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  requestCamera(sessionId: string, participantId: string, request?: SelfServiceRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  requestMicrophone(sessionId: string, participantId: string, request?: SelfServiceRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  requestScreen(sessionId: string, participantId: string, request?: SelfServiceRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  cancelRequest(sessionId: string, participantId: string, request: CancelPermissionRequestRequest, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  stopScreenShare(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  acceptSuccession(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  declineSuccession(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<SelfServiceResult>;
  listRequests(sessionId: string): Promise<ListPermissionRequestsResult>;
  audit(sessionId: string, params?: MediaPageParams): Promise<PermissionAuditResult>;
}
```

## ISessionsModule

Root type-only export.

Evidence: `dist/src/media/interfaces.d.ts:11`.

```ts
export interface ISessionsModule  {
  list(params?: ListSessionsParams): Promise<ListSessionsResult>;
  create(request: CreateSessionRequest): Promise<MediaSession>;
  resolveJoinToken(joinToken: string): Promise<JoinTokenResolution>;
  get(sessionId: string): Promise<MediaSession>;
  update(sessionId: string, request: UpdateSessionRequest): Promise<MediaSession>;
  start(sessionId: string): Promise<MediaSession>;
  end(sessionId: string): Promise<MediaSession>;
  delete(sessionId: string): Promise<MediaSession>;
  join(sessionId: string, request?: JoinSessionRequest, options?: JoinOptions): Promise<MediaJoinResult>;
  participants(sessionId: string, params?: ListParticipantsParams): Promise<ListParticipantsResult>;
  getParticipant(sessionId: string, participantId: string): Promise<MediaParticipant>;
  timeline(sessionId: string, params?: MediaPageParams): Promise<SessionTimelineResult>;
  tracks(sessionId: string, params?: MediaPageParams): Promise<SessionTracksResult>;
}
```

## ISettingsModule

Root type-only export.

Evidence: `dist/src/media/interfaces.d.ts:69`.

```ts
export interface ISettingsModule  {
  get(): Promise<MediaSettings>;
  update(request: UpdateMediaSettingsRequest): Promise<MediaSettings>;
  getCapabilities(): Promise<CapabilitiesResponse>;
}
```

## ISpeakerQueueModule

Root type-only export.

Evidence: `dist/src/media/interfaces.d.ts:146`.

```ts
export interface ISpeakerQueueModule  {
  list(sessionId: string): Promise<SpeakerQueueResult>;
  join(sessionId: string, participantId: string, request?: JoinSpeakerQueueOptions, options?: ParticipantCallOptions): Promise<SpeakerQueueEntry>;
  leave(sessionId: string, participantId: string, options?: ParticipantCallOptions): Promise<void>;
  promote(sessionId: string, request?: PromoteSpeakerRequest): Promise<SpeakerQueueEntry>;
  endTurn(sessionId: string, entryId: string): Promise<void>;
  remove(sessionId: string, entryId: string): Promise<void>;
  setPriority(sessionId: string, entryId: string, priority: number): Promise<void>;
}
```

## ISpeakersModule

Root type-only export.

Evidence: `dist/src/media/interfaces.d.ts:161`.

```ts
export interface ISpeakersModule  {
  list(sessionId: string): Promise<ActiveSpeakersResult>;
}
```

## ITelemetryModule

Root type-only export.

Evidence: `dist/src/media/interfaces.d.ts:56`.

```ts
export interface ITelemetryModule  {
  push(participantId: string, payload: TelemetryPayload, options?: ParticipantCallOptions): Promise<MediaParticipant | null>;
  connectionQuality(participant: MediaParticipant): ConnectionQuality;
}
```

## IUsageModule

Root type-only export.

Evidence: `dist/src/media/interfaces.d.ts:61`.

```ts
export interface IUsageModule  {
  get(days?: number): Promise<DailyUsageResult>;
}
```

## IVoiceRoomsModule

Root type-only export.

Evidence: `dist/src/media/interfaces.d.ts:34`.

```ts
export interface IVoiceRoomsModule  {
  list(params?: ListVoiceRoomsParams): Promise<ListVoiceRoomsResult>;
  create(request: CreateVoiceRoomRequest): Promise<VoiceRoom>;
  get(roomId: string): Promise<VoiceRoom>;
  update(roomId: string, request: UpdateVoiceRoomRequest): Promise<VoiceRoom>;
  start(roomId: string): Promise<VoiceRoom>;
  end(roomId: string): Promise<VoiceRoom>;
  transferHost(roomId: string, participantId: string): Promise<MediaParticipant>;
  join(roomId: string, request?: JoinSessionRequest, options?: JoinOptions): Promise<MediaJoinResult>;
  participants(roomId: string, params?: ListParticipantsParams): Promise<ListParticipantsResult>;
  raiseHand(roomId: string, participantId: string, options?: ParticipantCallOptions): Promise<MediaParticipant>;
  lowerHand(roomId: string, participantId: string, options?: ParticipantCallOptions): Promise<MediaParticipant>;
  promote(roomId: string, participantId: string): Promise<MediaParticipant>;
  demote(roomId: string, participantId: string): Promise<MediaParticipant>;
  mute(roomId: string, participantId: string): Promise<MediaParticipant>;
  unmute(roomId: string, participantId: string): Promise<MediaParticipant>;
  acceptHand(roomId: string, participantId: string): Promise<MediaParticipant>;
  rejectHand(roomId: string, participantId: string): Promise<MediaParticipant>;
  addModerator(roomId: string, participantId: string): Promise<MediaParticipant>;
  removeModerator(roomId: string, participantId: string): Promise<MediaParticipant>;
}
```

## IWaitingRoomModule

Root type-only export.

Evidence: `dist/src/media/interfaces.d.ts:137`.

```ts
export interface IWaitingRoomModule  {
  queue(sessionId: string): Promise<WaitingRoomQueue>;
  status(sessionId: string, entryId: string, options?: ParticipantCallOptions): Promise<WaitingRoomEntry>;
  admitAll(sessionId: string): Promise<AdmitAllResult>;
  admit(sessionId: string, entryId: string, request?: WaitingRoomDecisionRequest): Promise<WaitingRoomEntry>;
  reject(sessionId: string, entryId: string, request?: WaitingRoomDecisionRequest): Promise<WaitingRoomEntry>;
  ban(sessionId: string, entryId: string, request?: WaitingRoomDecisionRequest): Promise<WaitingRoomEntry>;
}
```
