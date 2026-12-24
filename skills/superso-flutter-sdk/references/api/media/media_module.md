# media_module

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## MediaAttendanceModule

Class from `lib/src/media/media_module.dart:1956`.

```dart
class MediaAttendanceModule {
  const MediaAttendanceModule(this._client)
  Future<ApiResponse<List<MediaResource>>> summary(String sessionId)
  Future<ApiResponse<MediaPage<MediaResource>>> events( String sessionId, { int? limit, int? offset, })
}
```

- `MediaAttendanceModule` constructor at line 1958
- `summary` method at line 1964
- `events` method at line 1977

## MediaBreakoutRoomsModule

Class from `lib/src/media/media_module.dart:1587`.

```dart
class MediaBreakoutRoomsModule {
  const MediaBreakoutRoomsModule(this._client)
  Future<ApiResponse<List<MediaBreakoutRoom>>> list(String sessionId)
  Future<ApiResponse<MediaBreakoutRoom>> get(String sessionId, String roomId)
  Future<ApiResponse<MediaBreakoutRoom>> create( String sessionId, { required String title, })
  Future<ApiResponse<MediaBreakoutRoom>> update( String sessionId, String roomId, { required String title, })
  Future<ApiResponse<void>> close(String sessionId, String roomId)
  Future<ApiResponse<int>> closeAll(String sessionId)
  Future<ApiResponse<void>> delete(String sessionId, String roomId)
  Future<ApiResponse<MediaResource>> move( String sessionId, String roomId, String participantId, )
  Future<ApiResponse<void>> returnToMain( String sessionId, String participantId, )
}
```

- `MediaBreakoutRoomsModule` constructor at line 1589
- `list` method at line 1595
- `get` method at line 1607
- `create` method at line 1617
- `update` method at line 1632
- `close` method at line 1648
- `closeAll` method at line 1662
- `delete` method at line 1672
- `move` method at line 1683
- `returnToMain` method at line 1702

## MediaEvent

Class from `lib/src/media/media_module.dart:2549`.

```dart
class MediaEvent {
  const MediaEvent({required this.event, required this.raw, this.data})
  factory MediaEvent.fromJson(Map<String, dynamic> json)
  final String event
  final Object? data
  final Map<String, dynamic> raw
  Map<String, dynamic> get dataAsMap
  String? get sessionId
  String? get participantId
  MediaParticipant get asParticipant
  MediaSession get asSession
  String toString()
}
```

- `MediaEvent` constructor at line 2551
- `MediaEvent.fromJson` constructor at line 2554
- `event` field at line 2561
- `data` field at line 2564
- `raw` field at line 2567
- `dataAsMap` getter at line 2570
- `sessionId` getter at line 2578
- `participantId` getter at line 2584
- `asParticipant` getter at line 2591
- `asSession` getter at line 2600
- `toString` method at line 2608

## MediaModerationModule

Class from `lib/src/media/media_module.dart:1094`.

```dart
class MediaModerationModule {
  const MediaModerationModule(this._client)
  Future<ApiResponse<MediaParticipant>> approveCamera( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> rejectCamera( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> revokeCamera( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> approveMicrophone( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> rejectMicrophone( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> revokeMicrophone( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> approveScreen( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> rejectScreen( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> revokeScreen( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> mute( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> unmute( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> forceMute( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> clearForceMute( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> hideVideo( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> showVideo( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> pin( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> unpin( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> spotlight( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> unspotlight( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> approveStageRequest( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> rejectStageRequest( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> inviteToStage( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> removeFromStage( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> promote( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> demote( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> kick( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> ban( String sessionId, String participantId, {String? reason})
  Future<ApiResponse<MediaParticipant>> assignRole( String sessionId, String participantId, ClassroomRole role, { String? reason, })
}
```

- `MediaModerationModule` constructor at line 1096
- `approveCamera` method at line 1101
- `rejectCamera` method at line 1106
- `revokeCamera` method at line 1111
- `approveMicrophone` method at line 1116
- `rejectMicrophone` method at line 1121
- `revokeMicrophone` method at line 1126
- `approveScreen` method at line 1131
- `rejectScreen` method at line 1136
- `revokeScreen` method at line 1141
- `mute` method at line 1146
- `unmute` method at line 1151
- `forceMute` method at line 1157
- `clearForceMute` method at line 1162
- `hideVideo` method at line 1167
- `showVideo` method at line 1172
- `pin` method at line 1177
- `unpin` method at line 1182
- `spotlight` method at line 1187
- `unspotlight` method at line 1192
- `approveStageRequest` method at line 1197
- `rejectStageRequest` method at line 1202
- `inviteToStage` method at line 1207
- `removeFromStage` method at line 1212
- `promote` method at line 1217
- `demote` method at line 1223
- `kick` method at line 1228
- `ban` method at line 1233
- `assignRole` method at line 1241

## MediaModule

Class from `lib/src/media/media_module.dart:2111`.

```dart
class MediaModule implements SdkModule, Disposable {
  MediaModule(SupersoHttpClient client)
  final SupersoHttpClient client
  final MediaParticipantTokens tokens
  final MediaSessionsModule sessions
  final MediaParticipantsModule participants
  final MediaPermissionsModule permissions
  final MediaModerationModule moderation
  final MediaVoiceRoomsModule voiceRooms
  final MediaBreakoutRoomsModule breakoutRooms
  final MediaWaitingRoomModule waitingRoom
  final MediaSpeakerQueueModule speakerQueue
  final MediaAttendanceModule attendance
  final MediaPublishersModule publishers
  final MediaSubscribersModule subscribers
  final MediaSignalingConnection websocket
  Future<ApiResponse<MediaResource>> overview()
  Future<ApiResponse<List<MediaResource>>> usage({int? days})
  Future<ApiResponse<MediaSettings>> getSettings()
  Future<ApiResponse<MediaCapabilitiesResponse>> getCapabilities()
  Future<ApiResponse<List<MediaRegion>>> listRegions()
  Future<ApiResponse<E2EEKey>> announceE2EEKey( String sessionId, { required int epoch, required String publicKey, String algorithm = 'x25519', })
  Future<ApiResponse<List<E2EEKey>>> listE2EEKeys(String sessionId)
  Future<ApiResponse<RtmpSource>> createRtmpSource( String sessionId, { required String name, })
  Future<ApiResponse<List<RtmpSource>>> listRtmpSources(String sessionId)
  Future<ApiResponse<RtmpSource>> regenerateStreamKey( String sessionId, String sourceId, )
  Future<ApiResponse<void>> deleteRtmpSource( String sessionId, String sourceId, )
  Future<ApiResponse<AIJob>> requestAIJob( String sessionId, { required String purpose, String provider = 'internal', })
  Future<ApiResponse<List<AIJob>>> listAIJobs(String sessionId)
  Future<ApiResponse<AIJob>> getAIJob(String sessionId, String jobId)
  Future<ApiResponse<AIJob>> processAIJob( String sessionId, String jobId, String transcript)
  Future<ApiResponse<void>> cancelAIJob(String sessionId, String jobId)
  Future<ApiResponse<SipLeg>> dialOut( String sessionId, { required String phoneNumber, String? displayName, String provider = 'internal', })
  Future<ApiResponse<List<SipLeg>>> listSipLegs(String sessionId)
  Future<ApiResponse<void>> hangupSipLeg(String sessionId, String legId)
  Future<ApiResponse<MediaSettings>> updateSettings({ bool? enabled, int? maxSessions, int? maxPublishersPerSession, int? maxParticipantsPerSession, int? maxSessionDurationSec, int? connectionTimeoutSec, bool? voiceRoomsEnabled, bool? webrtcEnabled, List<String>? stunUrls, bool? turnEnabled, String? turnUrl, String? turnUsername, String? turnCredential, int? maxVideoBitrateKbps, int? maxAudioBitrateKbps, String? defaultResolution, int? defaultFps, bool? noiseSuppression, bool? echoCancellation, bool? waitingRoomDefault, bool? screenShareDefault, bool? moderationEnabled, bool? analyticsEnabled, bool? auditEnabled, })
  Stream<MediaEvent> events(String sessionId)
  Stream<MediaEvent> on(String sessionId, String eventName)
  Future<void> disconnect(String sessionId)
  Future<void> disconnectAll()
  Future<void> dispose()
}
```

- `MediaModule` constructor at line 2113
- `client` field at line 2131
- `tokens` field at line 2135
- `sessions` field at line 2138
- `participants` field at line 2141
- `permissions` field at line 2144
- `moderation` field at line 2147
- `voiceRooms` field at line 2150
- `breakoutRooms` field at line 2153
- `waitingRoom` field at line 2156
- `speakerQueue` field at line 2159
- `attendance` field at line 2162
- `publishers` field at line 2165
- `subscribers` field at line 2168
- `websocket` field at line 2172
- `overview` method at line 2177
- `usage` method at line 2185
- `getSettings` method at line 2198
- `getCapabilities` method at line 2209
- `listRegions` method at line 2221
- `announceE2EEKey` method at line 2237
- `listE2EEKeys` method at line 2259
- `createRtmpSource` method at line 2272
- `listRtmpSources` method at line 2287
- `regenerateStreamKey` method at line 2299
- `deleteRtmpSource` method at line 2314
- `requestAIJob` method at line 2329
- `listAIJobs` method at line 2348
- `getAIJob` method at line 2359
- `processAIJob` method at line 2372
- `cancelAIJob` method at line 2385
- `dialOut` method at line 2397
- `listSipLegs` method at line 2418
- `hangupSipLeg` method at line 2429
- `updateSettings` method at line 2441
- `events` method at line 2512
- `on` method at line 2521
- `disconnect` method at line 2525
- `disconnectAll` method at line 2531
- `dispose` method at line 2538

## MediaParticipantsModule

Class from `lib/src/media/media_module.dart:793`.

```dart
class MediaParticipantsModule {
  MediaParticipantsModule(this._client, this._tokens)
  Future<ApiResponse<MediaParticipantList>> list({ String? status, bool? publishersOnly, bool? isPublisher, String? voiceRole, int? limit, int? offset, })
  Future<ApiResponse<MediaParticipantDetail>> get(String participantId)
  Future<ApiResponse<MediaParticipant?>> pushTelemetry( String participantId, { int? bitrateKbps, double? packetLossPct, int? rttMs, double? jitterMs, String? networkType, String? iceState, String? dtlsState, String? participantToken, })
}
```

- `MediaParticipantsModule` constructor at line 795
- `list` method at line 803
- `get` method at line 830
- `pushTelemetry` method at line 845

## MediaPermissionsModule

Class from `lib/src/media/media_module.dart:887`.

```dart
class MediaPermissionsModule {
  MediaPermissionsModule(this._client, this._tokens)
  Future<ApiResponse<MediaSelfServiceResult>> requestStage( String sessionId, String participantId, { String? reason, String? participantToken, })
  Future<ApiResponse<MediaSelfServiceResult>> cancelStageRequest( String sessionId, String participantId, { String? participantToken, })
  Future<ApiResponse<MediaSelfServiceResult>> acceptStageInvite( String sessionId, String participantId, { String? participantToken, })
  Future<ApiResponse<MediaSelfServiceResult>> declineStageInvite( String sessionId, String participantId, { String? participantToken, })
  Future<ApiResponse<MediaSelfServiceResult>> requestCamera( String sessionId, String participantId, { String? reason, String? participantToken, })
  Future<ApiResponse<MediaSelfServiceResult>> requestMicrophone( String sessionId, String participantId, { String? reason, String? participantToken, })
  Future<ApiResponse<MediaSelfServiceResult>> requestScreen( String sessionId, String participantId, { String? reason, String? participantToken, })
  Future<ApiResponse<MediaSelfServiceResult>> cancelRequest( String sessionId, String participantId, MediaRequestType requestType, { String? participantToken, })
  Future<ApiResponse<MediaSelfServiceResult>> stopScreenShare( String sessionId, String participantId, { String? participantToken, })
  Future<ApiResponse<MediaSelfServiceResult>> acceptSuccession( String sessionId, String participantId, { String? participantToken, })
  Future<ApiResponse<MediaSelfServiceResult>> declineSuccession( String sessionId, String participantId, { String? participantToken, })
  Future<ApiResponse<MediaSelfServiceResult>> acceptCall( String sessionId, String participantId, { String? participantToken, })
  Future<ApiResponse<MediaSelfServiceResult>> declineCall( String sessionId, String participantId, { String? participantToken, })
  Future<ApiResponse<List<PermissionRequest>>> listRequests(String sessionId)
  Future<ApiResponse<MediaPage<MediaResource>>> audit( String sessionId, { int? limit, int? offset, })
}
```

- `MediaPermissionsModule` constructor at line 889
- `requestStage` method at line 895
- `cancelStageRequest` method at line 905
- `acceptStageInvite` method at line 914
- `declineStageInvite` method at line 923
- `requestCamera` method at line 932
- `requestMicrophone` method at line 942
- `requestScreen` method at line 952
- `cancelRequest` method at line 964
- `stopScreenShare` method at line 984
- `acceptSuccession` method at line 996
- `declineSuccession` method at line 1006
- `acceptCall` method at line 1018
- `declineCall` method at line 1027
- `listRequests` method at line 1036
- `audit` method at line 1049

## MediaPublishersModule

Class from `lib/src/media/media_module.dart:2001`.

```dart
class MediaPublishersModule {
  MediaPublishersModule(this._client, this._tokens)
  late final MediaSignalingConnection connection = MediaSignalingConnection(_client, tokens: _tokens)
  Future<MediaSignalingConnection> join( String sessionId, { String? participantToken, String? breakoutRoomId, String? displayName, String? platform, String? sdkVersion, String? appVersion, String? networkType, })
  Future<void> leave()
}
```

- `MediaPublishersModule` constructor at line 2003
- `connection` field at line 2009
- `join` method at line 2016
- `leave` method at line 2041

## MediaSessionsModule

Class from `lib/src/media/media_module.dart:167`.

```dart
class MediaSessionsModule {
  MediaSessionsModule(this._client, this._tokens)
  Future<ApiResponse<MediaSession>> create({ required String title, String? description, String? type, String? visibility, String? password, String? sessionMode, int? maxPublishers, int? maxParticipants, bool? waitingRoom, bool? screenShareEnabled, bool? guestAllowed, bool? attendanceEnabled, bool? allowSelfUnmute, int? hostLeaveTimeoutSec, String? topic, String? scheduledAt, String? expiresAt, Map<String, dynamic>? metadata, String? hostUserId, List<String>? inviteSubjects, int? callRingDeadlineSec, })
  Future<ApiResponse<MediaSessionList>> list({ String? status, bool? voiceRoom, int? limit, int? offset, })
  Future<ApiResponse<MediaJoinTokenResolution>> byJoinToken(String joinToken)
  Future<ApiResponse<MediaSession>> get(String sessionId)
  Future<ApiResponse<MediaSession>> update( String sessionId, { String? title, String? description, String? topic, bool? roomLocked, bool? waitingRoom, bool? guestAllowed, bool? screenShareEnabled, bool? allowSelfUnmute, int? maxPublishers, int? maxParticipants, int? hostLeaveTimeoutSec, })
  Future<ApiResponse<MediaSession>> start(String sessionId)
  Future<ApiResponse<MediaSession>> end(String sessionId)
  Future<ApiResponse<MediaSession>> cancel(String sessionId)
  Future<ApiResponse<MediaJoinResult>> join( String sessionId, { String? displayName, String? password, String? joinToken, String? participantToken, bool resume = true, String? platform, String? sdkVersion, String? appVersion, String? networkType, })
  Future<ApiResponse<MediaParticipantList>> participants( String sessionId, { String? status, bool? publishersOnly, bool? isPublisher, String? voiceRole, int? limit, int? offset, })
  Future<ApiResponse<MediaParticipant>> getParticipant( String sessionId, String participantId, )
  Future<ApiResponse<void>> leave( String sessionId, String participantId, { String? participantToken, })
  Future<ApiResponse<MediaParticipant>> updateMediaState( String sessionId, String participantId, { bool? cameraEnabled, bool? microphoneEnabled, bool? screenShareActive, String? participantToken, })
  Future<ApiResponse<List<MediaParticipant>>> speakers(String sessionId)
  Future<ApiResponse<MediaPage<MediaResource>>> timeline( String sessionId, { int? limit, int? offset, })
  Future<ApiResponse<MediaPage<MediaResource>>> tracks( String sessionId, { int? limit, int? offset, })
  Future<ApiResponse<SessionPlacement>> getPlacement(String sessionId)
  Future<ApiResponse<RecordingConsent>> setConsent( String sessionId, Map<String, dynamic> body, )
  Future<ApiResponse<RecordingConsent>> getConsent(String sessionId, {String? participantId})
  Future<ApiResponse<ProcessingJob>> createJob( String sessionId, Map<String, dynamic> body, )
  Future<ApiResponse<List<ProcessingJob>>> listJobs(String sessionId)
  Future<ApiResponse<ProcessingJob>> getJob(String sessionId, String jobId)
  Future<ApiResponse<ProcessingJob>> cancelJob( String sessionId, String jobId)
  Future<ApiResponse<void>> deleteJob(String sessionId, String jobId)
  Future<ApiResponse<void>> startRecording(String sessionId, {String? breakoutRoomId})
  Future<ApiResponse<void>> pauseRecording(String sessionId, {String? breakoutRoomId})
  Future<ApiResponse<void>> resumeRecording(String sessionId, {String? breakoutRoomId})
  Future<ApiResponse<ProcessingJob>> stopRecording(String sessionId, {String? breakoutRoomId})
  Future<ApiResponse<bool>> recordingStatus(String sessionId, {String? breakoutRoomId})
  Future<ApiResponse<RecordingStatus>> recordingDetails(String sessionId, {String? breakoutRoomId})
  Future<ApiResponse<ViewerLease>> issueViewerLease( String sessionId, Map<String, dynamic> body, { String? participantToken, })
  Future<ApiResponse<ViewerLease>> renewViewerLease(String leaseToken)
  Future<ApiResponse<void>> revokeViewerLease(String leaseToken)
  String thumbnailUrl(String leaseToken)
  String livePlaybackUrl(String leaseToken)
  String playbackUrl(String leaseToken)
  Future<ApiResponse<ViewerLease>> streamDelivery(String leaseToken)
}
```

- `MediaSessionsModule` constructor at line 169
- `create` method at line 181
- `list` method at line 243
- `byJoinToken` method at line 266
- `get` method at line 279
- `update` method at line 290
- `start` method at line 329
- `end` method at line 339
- `cancel` method at line 350
- `join` method at line 368
- `participants` method at line 398
- `getParticipant` method at line 426
- `leave` method at line 441
- `updateMediaState` method at line 461
- `speakers` method at line 489
- `timeline` method at line 502
- `tracks` method at line 518
- `getPlacement` method at line 535
- `setConsent` method at line 547
- `getConsent` method at line 562
- `createJob` method at line 579
- `listJobs` method at line 593
- `getJob` method at line 604
- `cancelJob` method at line 614
- `deleteJob` method at line 626
- `startRecording` method at line 638
- `pauseRecording` method at line 651
- `resumeRecording` method at line 664
- `stopRecording` method at line 679
- `recordingStatus` method at line 695
- `recordingDetails` method at line 709
- `issueViewerLease` method at line 726
- `renewViewerLease` method at line 743
- `revokeViewerLease` method at line 754
- `thumbnailUrl` method at line 764
- `livePlaybackUrl` method at line 767
- `playbackUrl` method at line 772
- `streamDelivery` method at line 778

## MediaSpeakerQueueModule

Class from `lib/src/media/media_module.dart:1826`.

```dart
class MediaSpeakerQueueModule {
  MediaSpeakerQueueModule(this._client, this._tokens)
  Future<ApiResponse<MediaSpeakerQueue>> list(String sessionId)
  Future<ApiResponse<MediaSpeakerQueueEntry>> join( String sessionId, String participantId, { String? reason, String? participantToken, })
  Future<ApiResponse<void>> leave( String sessionId, String participantId, { String? participantToken, })
  Future<ApiResponse<MediaSpeakerQueueEntry>> promote( String sessionId, { String? entryId, })
  Future<ApiResponse<void>> endTurn(String sessionId, String entryId)
  Future<ApiResponse<void>> remove(String sessionId, String entryId)
  Future<ApiResponse<void>> setPriority( String sessionId, String entryId, int priority, )
}
```

- `MediaSpeakerQueueModule` constructor at line 1828
- `list` method at line 1835
- `join` method at line 1846
- `leave` method at line 1869
- `promote` method at line 1890
- `endTurn` method at line 1905
- `remove` method at line 1919
- `setPriority` method at line 1933

## MediaSubscribersModule

Class from `lib/src/media/media_module.dart:2047`.

```dart
class MediaSubscribersModule {
  MediaSubscribersModule(this._client, this._tokens)
  late final MediaSignalingConnection connection = MediaSignalingConnection(_client, tokens: _tokens)
  Future<MediaSignalingConnection> join( String sessionId, { String? participantToken, String? breakoutRoomId, String? displayName, String? platform, String? sdkVersion, String? appVersion, String? networkType, })
  Future<void> leave()
}
```

- `MediaSubscribersModule` constructor at line 2049
- `connection` field at line 2055
- `join` method at line 2060
- `leave` method at line 2085

## MediaVoiceRoomsModule

Class from `lib/src/media/media_module.dart:1288`.

```dart
class MediaVoiceRoomsModule {
  MediaVoiceRoomsModule(this._client, this._tokens)
  Future<ApiResponse<MediaSessionList>> list({ String? status, int? limit, int? offset, })
  Future<ApiResponse<MediaSession>> create({ required String title, String? description, String? visibility, String? password, String? roomType, bool? allowListenersToSpeak, bool? requireHandRaise, int? maxParticipants, bool? waitingRoom, bool? guestAllowed, String? topic, String? scheduledAt, String? expiresAt, String? hostUserId, })
  Future<ApiResponse<MediaSession>> get(String roomId)
  Future<ApiResponse<MediaSession>> update( String roomId, { String? title, String? description, String? topic, String? roomType, bool? allowListenersToSpeak, bool? requireHandRaise, bool? roomLocked, })
  Future<ApiResponse<MediaSession>> start(String roomId)
  Future<ApiResponse<MediaSession>> end(String roomId)
  Future<ApiResponse<MediaParticipant>> transferHost( String roomId, String participantId, )
  Future<ApiResponse<MediaJoinResult>> join( String roomId, { String? displayName, String? password, String? joinToken, String? participantToken, bool resume = true, String? platform, String? sdkVersion, String? appVersion, String? networkType, })
  Future<ApiResponse<MediaParticipantList>> participants( String roomId, { String? status, bool? publishersOnly, bool? isPublisher, String? voiceRole, int? limit, int? offset, })
  Future<ApiResponse<MediaParticipant>> raiseHand( String roomId, String participantId, { String? participantToken, })
  Future<ApiResponse<MediaParticipant>> lowerHand( String roomId, String participantId, { String? participantToken, })
  Future<ApiResponse<MediaParticipant>> promote( String roomId, String participantId)
  Future<ApiResponse<MediaParticipant>> demote( String roomId, String participantId)
  Future<ApiResponse<MediaParticipant>> mute( String roomId, String participantId)
  Future<ApiResponse<MediaParticipant>> unmute( String roomId, String participantId)
  Future<ApiResponse<MediaParticipant>> acceptHand( String roomId, String participantId)
  Future<ApiResponse<MediaParticipant>> rejectHand( String roomId, String participantId)
  Future<ApiResponse<MediaParticipant>> addModerator( String roomId, String participantId)
  Future<ApiResponse<MediaParticipant>> removeModerator( String roomId, String participantId)
}
```

- `MediaVoiceRoomsModule` constructor at line 1290
- `list` method at line 1296
- `create` method at line 1317
- `get` method at line 1362
- `update` method at line 1370
- `start` method at line 1399
- `end` method at line 1409
- `transferHost` method at line 1420
- `join` method at line 1435
- `participants` method at line 1465
- `raiseHand` method at line 1493
- `lowerHand` method at line 1501
- `promote` method at line 1509
- `demote` method at line 1514
- `mute` method at line 1519
- `unmute` method at line 1524
- `acceptHand` method at line 1529
- `rejectHand` method at line 1534
- `addModerator` method at line 1539
- `removeModerator` method at line 1544

## MediaWaitingRoomModule

Class from `lib/src/media/media_module.dart:1724`.

```dart
class MediaWaitingRoomModule {
  MediaWaitingRoomModule(this._client, this._tokens)
  Future<ApiResponse<List<MediaWaitingEntry>>> queue(String sessionId)
  Future<ApiResponse<MediaWaitingEntry>> status( String sessionId, String entryId, { String? participantToken, })
  Future<ApiResponse<MediaWaitingEntry>> admit( String sessionId, String entryId, { String? reason, })
  Future<ApiResponse<MediaWaitingEntry>> reject( String sessionId, String entryId, { String? reason, })
  Future<ApiResponse<MediaWaitingEntry>> ban( String sessionId, String entryId, { String? reason, })
  Future<ApiResponse<int>> admitAll(String sessionId)
}
```

- `MediaWaitingRoomModule` constructor at line 1726
- `queue` method at line 1734
- `status` method at line 1749
- `admit` method at line 1766
- `reject` method at line 1775
- `ban` method at line 1784
- `admitAll` method at line 1793
