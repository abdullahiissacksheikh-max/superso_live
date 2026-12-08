# media_module

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## MediaAttendanceModule

Class from `lib/src/media/media_module.dart:1654`.

```dart
class MediaAttendanceModule {
  const MediaAttendanceModule(this._client)
  Future<ApiResponse<List<MediaResource>>> summary(String sessionId)
  Future<ApiResponse<MediaPage<MediaResource>>> events( String sessionId, { int? limit, int? offset, })
}
```

- `MediaAttendanceModule` constructor at line 1656
- `summary` method at line 1662
- `events` method at line 1675

## MediaBreakoutRoomsModule

Class from `lib/src/media/media_module.dart:1285`.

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

- `MediaBreakoutRoomsModule` constructor at line 1287
- `list` method at line 1293
- `get` method at line 1305
- `create` method at line 1315
- `update` method at line 1330
- `close` method at line 1346
- `closeAll` method at line 1360
- `delete` method at line 1370
- `move` method at line 1381
- `returnToMain` method at line 1400

## MediaEvent

Class from `lib/src/media/media_module.dart:2016`.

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

- `MediaEvent` constructor at line 2018
- `MediaEvent.fromJson` constructor at line 2021
- `event` field at line 2028
- `data` field at line 2031
- `raw` field at line 2034
- `dataAsMap` getter at line 2037
- `sessionId` getter at line 2045
- `participantId` getter at line 2051
- `asParticipant` getter at line 2058
- `asSession` getter at line 2067
- `toString` method at line 2075

## MediaModerationModule

Class from `lib/src/media/media_module.dart:792`.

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

- `MediaModerationModule` constructor at line 794
- `approveCamera` method at line 799
- `rejectCamera` method at line 804
- `revokeCamera` method at line 809
- `approveMicrophone` method at line 814
- `rejectMicrophone` method at line 819
- `revokeMicrophone` method at line 824
- `approveScreen` method at line 829
- `rejectScreen` method at line 834
- `revokeScreen` method at line 839
- `mute` method at line 844
- `unmute` method at line 849
- `forceMute` method at line 855
- `clearForceMute` method at line 860
- `hideVideo` method at line 865
- `showVideo` method at line 870
- `pin` method at line 875
- `unpin` method at line 880
- `spotlight` method at line 885
- `unspotlight` method at line 890
- `approveStageRequest` method at line 895
- `rejectStageRequest` method at line 900
- `inviteToStage` method at line 905
- `removeFromStage` method at line 910
- `promote` method at line 915
- `demote` method at line 921
- `kick` method at line 926
- `ban` method at line 931
- `assignRole` method at line 939

## MediaModule

Class from `lib/src/media/media_module.dart:1809`.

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
  Future<ApiResponse<MediaSettings>> updateSettings({ bool? enabled, int? maxSessions, int? maxPublishersPerSession, int? maxParticipantsPerSession, int? maxSessionDurationSec, int? connectionTimeoutSec, bool? voiceRoomsEnabled, bool? webrtcEnabled, List<String>? stunUrls, bool? turnEnabled, String? turnUrl, String? turnUsername, String? turnCredential, int? maxVideoBitrateKbps, int? maxAudioBitrateKbps, String? defaultResolution, int? defaultFps, bool? noiseSuppression, bool? echoCancellation, bool? waitingRoomDefault, bool? screenShareDefault, bool? moderationEnabled, bool? analyticsEnabled, bool? auditEnabled, })
  Stream<MediaEvent> events(String sessionId)
  Stream<MediaEvent> on(String sessionId, String eventName)
  Future<void> disconnect(String sessionId)
  Future<void> disconnectAll()
  Future<void> dispose()
}
```

- `MediaModule` constructor at line 1811
- `client` field at line 1829
- `tokens` field at line 1833
- `sessions` field at line 1836
- `participants` field at line 1839
- `permissions` field at line 1842
- `moderation` field at line 1845
- `voiceRooms` field at line 1848
- `breakoutRooms` field at line 1851
- `waitingRoom` field at line 1854
- `speakerQueue` field at line 1857
- `attendance` field at line 1860
- `publishers` field at line 1863
- `subscribers` field at line 1866
- `websocket` field at line 1870
- `overview` method at line 1875
- `usage` method at line 1883
- `getSettings` method at line 1896
- `updateSettings` method at line 1908
- `events` method at line 1979
- `on` method at line 1988
- `disconnect` method at line 1992
- `disconnectAll` method at line 1998
- `dispose` method at line 2005

## MediaParticipantsModule

Class from `lib/src/media/media_module.dart:533`.

```dart
class MediaParticipantsModule {
  MediaParticipantsModule(this._client, this._tokens)
  Future<ApiResponse<MediaParticipantList>> list({ String? status, bool? publishersOnly, bool? isPublisher, String? voiceRole, int? limit, int? offset, })
  Future<ApiResponse<MediaParticipantDetail>> get(String participantId)
  Future<ApiResponse<MediaParticipant?>> pushTelemetry( String participantId, { int? bitrateKbps, double? packetLossPct, int? rttMs, double? jitterMs, String? networkType, String? iceState, String? dtlsState, String? participantToken, })
}
```

- `MediaParticipantsModule` constructor at line 535
- `list` method at line 543
- `get` method at line 570
- `pushTelemetry` method at line 585

## MediaPermissionsModule

Class from `lib/src/media/media_module.dart:627`.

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
  Future<ApiResponse<List<PermissionRequest>>> listRequests(String sessionId)
  Future<ApiResponse<MediaPage<MediaResource>>> audit( String sessionId, { int? limit, int? offset, })
}
```

- `MediaPermissionsModule` constructor at line 629
- `requestStage` method at line 635
- `cancelStageRequest` method at line 645
- `acceptStageInvite` method at line 654
- `declineStageInvite` method at line 663
- `requestCamera` method at line 672
- `requestMicrophone` method at line 682
- `requestScreen` method at line 692
- `cancelRequest` method at line 704
- `stopScreenShare` method at line 724
- `listRequests` method at line 734
- `audit` method at line 747

## MediaPublishersModule

Class from `lib/src/media/media_module.dart:1699`.

```dart
class MediaPublishersModule {
  MediaPublishersModule(this._client, this._tokens)
  late final MediaSignalingConnection connection = MediaSignalingConnection(_client, tokens: _tokens)
  Future<MediaSignalingConnection> join( String sessionId, { String? participantToken, String? breakoutRoomId, String? displayName, String? platform, String? sdkVersion, String? appVersion, String? networkType, })
  Future<void> leave()
}
```

- `MediaPublishersModule` constructor at line 1701
- `connection` field at line 1707
- `join` method at line 1714
- `leave` method at line 1739

## MediaSessionsModule

Class from `lib/src/media/media_module.dart:167`.

```dart
class MediaSessionsModule {
  MediaSessionsModule(this._client, this._tokens)
  Future<ApiResponse<MediaSession>> create({ required String title, String? description, String? type, String? visibility, String? password, String? sessionMode, int? maxPublishers, int? maxParticipants, bool? waitingRoom, bool? screenShareEnabled, bool? guestAllowed, bool? attendanceEnabled, bool? allowSelfUnmute, int? hostLeaveTimeoutSec, String? topic, String? scheduledAt, String? expiresAt, Map<String, dynamic>? metadata, String? hostUserId, })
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
}
```

- `MediaSessionsModule` constructor at line 169
- `create` method at line 181
- `list` method at line 238
- `byJoinToken` method at line 261
- `get` method at line 274
- `update` method at line 285
- `start` method at line 324
- `end` method at line 334
- `cancel` method at line 345
- `join` method at line 363
- `participants` method at line 393
- `getParticipant` method at line 421
- `leave` method at line 436
- `updateMediaState` method at line 456
- `speakers` method at line 484
- `timeline` method at line 497
- `tracks` method at line 513

## MediaSpeakerQueueModule

Class from `lib/src/media/media_module.dart:1524`.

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

- `MediaSpeakerQueueModule` constructor at line 1526
- `list` method at line 1533
- `join` method at line 1544
- `leave` method at line 1567
- `promote` method at line 1588
- `endTurn` method at line 1603
- `remove` method at line 1617
- `setPriority` method at line 1631

## MediaSubscribersModule

Class from `lib/src/media/media_module.dart:1745`.

```dart
class MediaSubscribersModule {
  MediaSubscribersModule(this._client, this._tokens)
  late final MediaSignalingConnection connection = MediaSignalingConnection(_client, tokens: _tokens)
  Future<MediaSignalingConnection> join( String sessionId, { String? participantToken, String? breakoutRoomId, String? displayName, String? platform, String? sdkVersion, String? appVersion, String? networkType, })
  Future<void> leave()
}
```

- `MediaSubscribersModule` constructor at line 1747
- `connection` field at line 1753
- `join` method at line 1758
- `leave` method at line 1783

## MediaVoiceRoomsModule

Class from `lib/src/media/media_module.dart:986`.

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

- `MediaVoiceRoomsModule` constructor at line 988
- `list` method at line 994
- `create` method at line 1015
- `get` method at line 1060
- `update` method at line 1068
- `start` method at line 1097
- `end` method at line 1107
- `transferHost` method at line 1118
- `join` method at line 1133
- `participants` method at line 1163
- `raiseHand` method at line 1191
- `lowerHand` method at line 1199
- `promote` method at line 1207
- `demote` method at line 1212
- `mute` method at line 1217
- `unmute` method at line 1222
- `acceptHand` method at line 1227
- `rejectHand` method at line 1232
- `addModerator` method at line 1237
- `removeModerator` method at line 1242

## MediaWaitingRoomModule

Class from `lib/src/media/media_module.dart:1422`.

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

- `MediaWaitingRoomModule` constructor at line 1424
- `queue` method at line 1432
- `status` method at line 1447
- `admit` method at line 1464
- `reject` method at line 1473
- `ban` method at line 1482
- `admitAll` method at line 1491
