# media API index

[All package-root APIs](../index.md). Select the declaration file containing the symbol.

- [analytics](analytics.md) — `MediaAnalyticsModule`
- [attendance](attendance.md) — `AttendanceModule`
- [breakout-rooms](breakout-rooms.md) — `BreakoutRoomsModule`
- [client](client.md) — `MEDIA_PARTICIPANT_TOKEN_HEADER`, `seg`, `sessionParticipantPath`, `sessionPath`, `toMediaQuery`, `voiceRoomPath`
- [connection](connection.md) — `MEDIA_SCREEN_STREAM_SUFFIX`, `MEDIA_TERMINAL_DISCONNECT_CODES`, `MediaConnection`, `MediaConnectionEventMap`, `MediaConnectionTuning`, `MediaConnectOptions`, `MediaReadyInfo`, `mediaReconnectDecision`, `MediaReconnectDecision`, `parseRemoteStreamId`, `RemoteStreamIdentity`
- [controls](controls.md) — `cameraServerState`, `hostMuteServerState`, `MediaControlSnapshot`, `MediaServerState`, `MediaStateControl`, `MediaStateControlOptions`, `microphoneServerState`, `ScreenShareLifecycle`, `ScreenShareLifecycleDeps`, `screenShareServerState`, `SerialTask`, `ServerConfirmation`
- [enums](enums.md) — `AssignableClassroomRole`, `AttendanceEvent`, `BreakoutRoomStatus`, `CancellablePermissionRequestType`, `ClassroomRole`, `MediaActorType`, `MediaAdmission`, `MediaConnectionState`, `MediaSessionEndedReason`, `MediaSessionMode`, `MediaSessionStatus`, `MediaSessionType`, `MediaSessionVisibility`, `NetworkQuality`, `ParticipantRole`, `ParticipantState`, `ParticipantStatus`, `PermissionRequestStatus`, `PermissionRequestType`, `SignalingRole`, `SpeakerQueueStatus`, `TrackKind`, `TrackLabelSource`, `TrackSource`, `VoiceRole`, `VoiceRoomType`, `WaitingRoomStatus`
- [errors](errors.md) — `extractMediaCode`, `HostAuthorizationError`, `isMediaError`, `MEDIA_DISCONNECT_CODES`, `MEDIA_ERROR_CODES`, `MediaDisconnectCode`, `MediaError`, `mediaErrorCode`, `MediaErrorCode`, `MediaErrorContext`, `MediaResourceNotFoundError`, `ModerationError`, `ParticipantError`, `SessionAccessError`, `SessionError`, `TelemetryError`, `toMediaError`, `VoiceRoomError`, `WebSocketError`, `withMediaErrors`
- [events](events.md) — `EventsModule`, `MEDIA_CANONICAL_EVENTS`, `MEDIA_EVENT_NAMES`, `MediaEventBase`, `MediaEventHandler`, `MediaEventName`, `MediaEventPayloadMap`, `MediaRawEventHandler`, `MediaRealtimeClient`, `MediaRealtimeMessage`, `MediaUnsubscribe`, `ParticipantEventPayload`, `PermissionRequestEventPayload`, `SimpleEmitter`, `VoiceParticipantEventPayload`, `WaitingDecisionEventPayload`
- [interfaces](interfaces.md) — `IAttendanceModule`, `IBreakoutRoomsModule`, `IMediaAnalyticsModule`, `IModerationModule`, `IParticipantsModule`, `IPermissionsModule`, `ISessionsModule`, `ISettingsModule`, `ISpeakerQueueModule`, `ISpeakersModule`, `ITelemetryModule`, `IUsageModule`, `IVoiceRoomsModule`, `IWaitingRoomModule`
- [media](media.md) — `MediaModule`
- [moderation](moderation.md) — `MEDIA_MODERATION_ACTIONS`, `MediaModerationAction`, `ModerationModule`
- [participant-tokens](participant-tokens.md) — `ParticipantTokenStore`, `StoredParticipantToken`
- [participants](participants.md) — `ParticipantsModule`
- [permissions](permissions.md) — `MEDIA_SELF_ACTIONS`, `MediaSelfAction`, `PermissionsModule`
- [publishers](publishers.md) — `PublishersModule`
- [requests](requests.md) — `AssignRoleRequest`, `BreakoutRoomRequest`, `CancelPermissionRequestRequest`, `CreateBreakoutRoomRequest`, `CreateSessionRequest`, `CreateVoiceRoomRequest`, `JoinOptions`, `JoinSessionRequest`, `JoinSpeakerQueueOptions`, `ListParticipantsParams`, `ListSessionsParams`, `ListVoiceRoomsParams`, `MediaPageParams`, `MediaStateRequest`, `ModerationReasonRequest`, `ParticipantCallOptions`, `PromoteSpeakerRequest`, `PushTelemetryRequest`, `SelfServiceRequest`, `TelemetryPayload`, `UpdateBreakoutRoomRequest`, `UpdateMediaSettingsRequest`, `UpdateSessionRequest`, `UpdateVoiceRoomRequest`, `WaitingRoomDecisionRequest`
- [responses](responses.md) — `ActiveSpeakersResult`, `AdmitAllResult`, `AttendanceEventsResult`, `AttendanceSummaryResult`, `CloseAllBreakoutRoomsResult`, `DailyUsageResult`, `JoinTokenResolution`, `ListBreakoutRoomsResult`, `ListParticipantsResult`, `ListPermissionRequestsResult`, `ListSessionsResult`, `ListVoiceRoomsResult`, `MediaJoinResult`, `PermissionAuditResult`, `SelfServiceResult`, `SessionTimelineResult`, `SessionTracksResult`, `SpeakerQueueResult`, `WaitingRoomQueue`
- [sessions](sessions.md) — `joinAndStore`, `SessionsModule`
- [settings](settings.md) — `SettingsModule`
- [signaling](signaling.md) — `candidateOf`, `ClientSignalingMessage`, `decodeSignalingMessage`, `encodeSignalingMessage`, `sdpOf`, `ServerSignalingMessage`, `SignalingDisconnectFrame`, `SignalingErrorFrame`, `SignalingIceFrame`, `SignalingReadyFrame`, `SignalingSdpFrame`
- [speaker-queue](speaker-queue.md) — `SpeakerQueueModule`
- [speakers](speakers.md) — `SpeakersModule`
- [subscribers](subscribers.md) — `SubscribersModule`
- [telemetry](telemetry.md) — `TelemetryModule`
- [types](types.md) — `AttendanceRecord`, `BreakoutRoom`, `BreakoutRoomParticipant`, `BreakoutRoomWithParticipants`, `ConnectionQuality`, `DailyMediaUsage`, `IceCandidatePayload`, `IceServerConfig`, `MediaConnectionInfo`, `MediaConstraints`, `MediaOverview`, `MediaPage`, `MediaParticipant`, `MediaParticipantDetail`, `MediaSession`, `MediaSettings`, `ParticipantAttendanceSummary`, `PermissionAuditEntry`, `PermissionRequest`, `PermissionSnapshot`, `PermissionStats`, `SessionDescriptionPayload`, `SpeakerQueueEntry`, `TimelineEvent`, `Track`, `VoiceRoom`, `WaitingRoomEntry`
- [usage](usage.md) — `UsageModule`
- [validators](validators.md) — `validateCancelPermissionRequestRequest`, `validateCreateSessionRequest`, `validateCreateVoiceRoomRequest`, `validateParticipantId`, `validateTelemetryPayload`
- [voice-rooms](voice-rooms.md) — `MEDIA_VOICE_HOST_ACTIONS`, `MEDIA_VOICE_SELF_ACTIONS`, `MediaVoiceAction`, `VoiceRoomsModule`
- [waiting-room](waiting-room.md) — `WaitingRoomModule`
- [websocket](websocket.md) — `createMediaSocket`, `MEDIA_SOCKET_READY_STATE`, `MediaSocketLike`, `WebSocketModule`
