# media_types

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## AIJob

Class from `lib/src/media/media_types.dart:2240`.

```dart
class AIJob {
  const AIJob({ this.raw = const {}, required this.id, required this.sessionId, required this.purpose, required this.provider, required this.state, required this.createdAt, required this.updatedAt, this.finishedAt, })
  factory AIJob.fromJson(Map<String, dynamic> json)
  final Map<String, dynamic> raw
  String? get projectId
  Object? get resultRef
  Object? get metadata
  String? get startedAt
  String? get errorMessage
  final String id
  final String sessionId
  final String purpose
  final String provider
  final String state
  final String createdAt
  final String updatedAt
  final String? finishedAt
}
```

- `AIJob` constructor at line 2242
- `AIJob.fromJson` constructor at line 2255
- `raw` field at line 2267
- `projectId` getter at line 2269
- `resultRef` getter at line 2271
- `metadata` getter at line 2273
- `startedAt` getter at line 2275
- `errorMessage` getter at line 2277
- `id` field at line 2280
- `sessionId` field at line 2282
- `purpose` field at line 2284
- `provider` field at line 2286
- `state` field at line 2288
- `createdAt` field at line 2290
- `updatedAt` field at line 2292
- `finishedAt` field at line 2294

## ClassroomRole

Enum from `lib/src/media/media_types.dart:151`.

```dart
enum ClassroomRole {
  viewer('viewer')
  audience('audience')
  speaker('speaker')
  presenter('presenter')
  moderator('moderator')
  coHost('co_host')
  assistantTeacher('assistant_teacher')
  teacher('teacher')
  owner('owner')
  guest('guest')
  externalGuest('external_guest')
  const ClassroomRole(this.wireValue)
  final String wireValue
  bool get isPrivileged
  static ClassroomRole fromWire(String? value)
  static const List<ClassroomRole> assignable = <ClassroomRole>[ teacher, assistantTeacher, coHost, moderator, presenter, speaker, audience, viewer, ]
}
```

- `viewer` enumValue at line 153
- `audience` enumValue at line 156
- `speaker` enumValue at line 159
- `presenter` enumValue at line 162
- `moderator` enumValue at line 165
- `coHost` enumValue at line 168
- `assistantTeacher` enumValue at line 171
- `teacher` enumValue at line 174
- `owner` enumValue at line 177
- `guest` enumValue at line 180
- `externalGuest` enumValue at line 183
- `ClassroomRole` constructor at line 185
- `wireValue` field at line 188
- `isPrivileged` getter at line 191
- `fromWire` method at line 199
- `assignable` field at line 212

## E2EEKey

Class from `lib/src/media/media_types.dart:2139`.

```dart
class E2EEKey {
  const E2EEKey({ required this.id, required this.sessionId, required this.participantId, required this.epoch, required this.publicKey, required this.algorithm, required this.createdAt, required this.raw, })
  factory E2EEKey.fromJson(Map<String, dynamic> json)
  String? get membership
  final String id
  final String sessionId
  final String participantId
  final int epoch
  final String publicKey
  final String algorithm
  final String createdAt
  final Map<String, dynamic> raw
}
```

- `E2EEKey` constructor at line 2141
- `E2EEKey.fromJson` constructor at line 2153
- `membership` getter at line 2165
- `id` field at line 2168
- `sessionId` field at line 2170
- `participantId` field at line 2172
- `epoch` field at line 2174
- `publicKey` field at line 2176
- `algorithm` field at line 2179
- `createdAt` field at line 2181
- `raw` field at line 2183

## IceServerConfig

Class from `lib/src/media/media_types.dart:1110`.

```dart
class IceServerConfig {
  const IceServerConfig({required this.urls, this.username, this.credential})
  factory IceServerConfig.fromJson(Map<String, dynamic> json)
  static List<IceServerConfig> listFromJson(Object? value)
  final List<String> urls
  final String? username
  final String? credential
}
```

- `IceServerConfig` constructor at line 1112
- `IceServerConfig.fromJson` constructor at line 1115
- `listFromJson` method at line 1123
- `urls` field at line 1127
- `username` field at line 1130
- `credential` field at line 1133

## MediaBreakoutRoom

Class from `lib/src/media/media_types.dart:1453`.

```dart
class MediaBreakoutRoom {
  const MediaBreakoutRoom({ required this.id, required this.sessionId, required this.title, required this.status, required this.participantIds, required this.raw, this.projectId, this.createdBy, this.participantCount, this.createdAt, this.endedAt, this.updatedAt, })
  factory MediaBreakoutRoom.fromJson(Map<String, dynamic> json)
  final String id
  final String sessionId
  final String? projectId
  final String title
  final String status
  final String? createdBy
  final int? participantCount
  final List<String> participantIds
  final String? createdAt
  final String? endedAt
  final String? updatedAt
  final Map<String, dynamic> raw
  bool get isOpen
}
```

- `MediaBreakoutRoom` constructor at line 1455
- `MediaBreakoutRoom.fromJson` constructor at line 1471
- `id` field at line 1488
- `sessionId` field at line 1491
- `projectId` field at line 1494
- `title` field at line 1497
- `status` field at line 1500
- `createdBy` field at line 1503
- `participantCount` field at line 1506
- `participantIds` field at line 1509
- `createdAt` field at line 1512
- `endedAt` field at line 1515
- `updatedAt` field at line 1518
- `raw` field at line 1521
- `isOpen` getter at line 1524

## MediaCapabilitiesResponse

Class from `lib/src/media/media_types.dart:1913`.

```dart
class MediaCapabilitiesResponse {
  const MediaCapabilitiesResponse({ required this.features, required this.limits, required this.raw, })
  factory MediaCapabilitiesResponse.fromJson(Map<String, dynamic> json)
  final MediaCapabilityFeatures features
  final MediaCapabilityLimits limits
  final Map<String, dynamic> raw
}
```

- `MediaCapabilitiesResponse` constructor at line 1915
- `MediaCapabilitiesResponse.fromJson` constructor at line 1922
- `features` field at line 1930
- `limits` field at line 1933
- `raw` field at line 1936

## MediaCapabilityFeatures

Class from `lib/src/media/media_types.dart:1807`.

```dart
class MediaCapabilityFeatures {
  const MediaCapabilityFeatures({ required this.raw, this.voiceRooms = false, this.webrtc = false, this.waitingRoom = false, this.breakoutRooms = false, this.screenShare = false, this.attendance = false, this.speakerQueue = false, this.optInSuccession = false, })
  factory MediaCapabilityFeatures.fromJson(Map<String, dynamic> json)
  final bool voiceRooms
  final bool webrtc
  final bool waitingRoom
  final bool breakoutRooms
  final bool screenShare
  final bool attendance
  final bool speakerQueue
  final bool optInSuccession
  final Map<String, dynamic> raw
}
```

- `MediaCapabilityFeatures` constructor at line 1809
- `MediaCapabilityFeatures.fromJson` constructor at line 1822
- `voiceRooms` field at line 1836
- `webrtc` field at line 1839
- `waitingRoom` field at line 1842
- `breakoutRooms` field at line 1845
- `screenShare` field at line 1848
- `attendance` field at line 1851
- `speakerQueue` field at line 1854
- `optInSuccession` field at line 1857
- `raw` field at line 1860

## MediaCapabilityLimits

Class from `lib/src/media/media_types.dart:1865`.

```dart
class MediaCapabilityLimits {
  const MediaCapabilityLimits({ required this.raw, this.maxSessions, this.maxPublishersPerSession, this.maxParticipantsPerSession, this.maxSessionDurationSec, this.maxVideoBitrateKbps, this.maxAudioBitrateKbps, })
  factory MediaCapabilityLimits.fromJson(Map<String, dynamic> json)
  final int? maxSessions
  final int? maxPublishersPerSession
  final int? maxParticipantsPerSession
  final int? maxSessionDurationSec
  final int? maxVideoBitrateKbps
  final int? maxAudioBitrateKbps
  final Map<String, dynamic> raw
}
```

- `MediaCapabilityLimits` constructor at line 1867
- `MediaCapabilityLimits.fromJson` constructor at line 1878
- `maxSessions` field at line 1890
- `maxPublishersPerSession` field at line 1893
- `maxParticipantsPerSession` field at line 1896
- `maxSessionDurationSec` field at line 1899
- `maxVideoBitrateKbps` field at line 1902
- `maxAudioBitrateKbps` field at line 1905
- `raw` field at line 1908

## MediaConstraints

Class from `lib/src/media/media_types.dart:1142`.

```dart
class MediaConstraints {
  const MediaConstraints({ required this.raw, this.maxVideoBitrateKbps, this.maxAudioBitrateKbps, this.resolution, this.fps, this.noiseSuppression = false, this.echoCancellation = false, })
  factory MediaConstraints.fromJson(Map<String, dynamic> json)
  final int? maxVideoBitrateKbps
  final int? maxAudioBitrateKbps
  final String? resolution
  final int? fps
  final bool noiseSuppression
  final bool echoCancellation
  final Map<String, dynamic> raw
}
```

- `MediaConstraints` constructor at line 1144
- `MediaConstraints.fromJson` constructor at line 1155
- `maxVideoBitrateKbps` field at line 1167
- `maxAudioBitrateKbps` field at line 1170
- `resolution` field at line 1173
- `fps` field at line 1176
- `noiseSuppression` field at line 1179
- `echoCancellation` field at line 1182
- `raw` field at line 1185

## MediaJoinAdmission

Enum from `lib/src/media/media_types.dart:266`.

```dart
enum MediaJoinAdmission {
  admitted('admitted')
  waiting('waiting')
  const MediaJoinAdmission(this.wireValue)
  final String wireValue
  static MediaJoinAdmission fromWire(String? value)
}
```

- `admitted` enumValue at line 268
- `waiting` enumValue at line 271
- `MediaJoinAdmission` constructor at line 273
- `wireValue` field at line 276
- `fromWire` method at line 279

## MediaJoinResult

Class from `lib/src/media/media_types.dart:1274`.

```dart
class MediaJoinResult {
  const MediaJoinResult({ required this.participant, required this.participantToken, required this.admission, required this.iceServers, required this.mediaConstraints, required this.raw, this.participantTokenExpiresAt, this.waitingEntry, this.breakoutRoomId, this.signalPath, })
  factory MediaJoinResult.fromJson(Map<String, dynamic> json)
  final MediaParticipant participant
  final String participantToken
  final String? participantTokenExpiresAt
  final MediaJoinAdmission admission
  final MediaWaitingEntry? waitingEntry
  final String? breakoutRoomId
  final List<IceServerConfig> iceServers
  final MediaConstraints mediaConstraints
  final String? signalPath
  final Map<String, dynamic> raw
  bool get isWaiting
}
```

- `MediaJoinResult` constructor at line 1276
- `MediaJoinResult.fromJson` constructor at line 1290
- `participant` field at line 1310
- `participantToken` field at line 1314
- `participantTokenExpiresAt` field at line 1317
- `admission` field at line 1320
- `waitingEntry` field at line 1323
- `breakoutRoomId` field at line 1327
- `iceServers` field at line 1330
- `mediaConstraints` field at line 1333
- `signalPath` field at line 1336
- `raw` field at line 1339
- `isWaiting` getter at line 1342

## MediaJoinTokenResolution

Class from `lib/src/media/media_types.dart:1087`.

```dart
class MediaJoinTokenResolution {
  const MediaJoinTokenResolution({required this.session, required this.valid})
  factory MediaJoinTokenResolution.fromJson(Map<String, dynamic> json)
  final MediaSession session
  final bool valid
}
```

- `MediaJoinTokenResolution` constructor at line 1089
- `MediaJoinTokenResolution.fromJson` constructor at line 1092
- `session` field at line 1099
- `valid` field at line 1102

## MediaPage

Class from `lib/src/media/media_types.dart:888`.

```dart
class MediaPage<T> {
  const MediaPage({ required this.items, required this.total, required this.limit, required this.offset, required this.hasMore, })
  factory MediaPage.fromJson( Map<String, dynamic> json, T Function(Map<String, dynamic> item) decodeItem, )
  final List<T> items
  final int total
  final int limit
  final int offset
  final bool hasMore
  String toString()
}
```

- `MediaPage` constructor at line 890
- `MediaPage.fromJson` constructor at line 899
- `items` field at line 912
- `total` field at line 915
- `limit` field at line 918
- `offset` field at line 921
- `hasMore` field at line 924
- `toString` method at line 927

## MediaParticipant

Class from `lib/src/media/media_types.dart:520`.

```dart
class MediaParticipant {
  const MediaParticipant({ required this.id, required this.sessionId, required this.role, required this.raw, this.userId, this.status, this.isPublisher = false, this.connectionState, this.networkQuality, this.displayName, this.username, this.avatarUrl, this.guestId, this.isGuest = false, this.country, this.browser, this.browserVersion, this.os, this.deviceType, this.platform, this.networkType, this.sdkVersion, this.appVersion, this.cameraEnabled = false, this.microphoneEnabled = false, this.screenShareActive = false, this.hadCamera = false, this.hadMicrophone = false, this.hadScreen = false, this.isSpeaking = false, this.audioLevel, this.lastSpokeAt, this.totalSpokeSec, this.participantState, this.classroomRole, this.voiceRole, this.isHost = false, this.cameraPermission = false, this.microphonePermission = false, this.screenPermission = false, this.publishPermission = false, this.canUnmute = false, this.isMuted = false, this.forceMuted = false, this.videoHidden = false, this.isPinned = false, this.isSpotlighted = false, this.handRaisedAt, this.requestType, this.requestReason, this.stageRequestedAt, this.invitedAt, this.bitrateKbps, this.packetLossPct, this.rttMs, this.jitterMs, this.connectionScore, this.iceState, this.dtlsState, this.disconnectReason, this.reconnectCount, this.joinedAt, this.leftAt, this.lastSeenAt, this.durationSec, })
  factory MediaParticipant.fromJson(Map<String, dynamic> json)
  final String id
  final String sessionId
  final MediaParticipantRole role
  final String? userId
  final String? status
  final bool isPublisher
  final String? connectionState
  final String? networkQuality
  final String? displayName
  final String? username
  final String? avatarUrl
  final String? guestId
  final bool isGuest
  final String? country
  final String? browser
  final String? browserVersion
  final String? os
  final String? deviceType
  final String? platform
  final String? networkType
  final String? sdkVersion
  final String? appVersion
  final bool cameraEnabled
  final bool microphoneEnabled
  final bool screenShareActive
  final bool hadCamera
  final bool hadMicrophone
  final bool hadScreen
  final bool isSpeaking
  final double? audioLevel
  final String? lastSpokeAt
  final int? totalSpokeSec
  final String? participantState
  final ClassroomRole? classroomRole
  final String? voiceRole
  final bool isHost
  final bool cameraPermission
  final bool microphonePermission
  final bool screenPermission
  final bool publishPermission
  final bool canUnmute
  final bool isMuted
  final bool forceMuted
  final bool videoHidden
  final bool isPinned
  final bool isSpotlighted
  final String? handRaisedAt
  final String? requestType
  final String? requestReason
  final String? stageRequestedAt
  final String? invitedAt
  final int? bitrateKbps
  final double? packetLossPct
  final int? rttMs
  final double? jitterMs
  final int? connectionScore
  final String? iceState
  final String? dtlsState
  final String? disconnectReason
  final int? reconnectCount
  final String? joinedAt
  final String? leftAt
  final String? lastSeenAt
  final int? durationSec
  final Map<String, dynamic> raw
  bool get handRaised
  bool get screenSharing
  bool get isPrivileged
  String toString()
}
```

- `MediaParticipant` constructor at line 522
- `MediaParticipant.fromJson` constructor at line 591
- `id` field at line 663
- `sessionId` field at line 666
- `role` field at line 669
- `userId` field at line 672
- `status` field at line 675
- `isPublisher` field at line 678
- `connectionState` field at line 681
- `networkQuality` field at line 684
- `displayName` field at line 687
- `username` field at line 690
- `avatarUrl` field at line 693
- `guestId` field at line 696
- `isGuest` field at line 699
- `country` field at line 702
- `browser` field at line 705
- `browserVersion` field at line 708
- `os` field at line 711
- `deviceType` field at line 714
- `platform` field at line 717
- `networkType` field at line 720
- `sdkVersion` field at line 723
- `appVersion` field at line 726
- `cameraEnabled` field at line 729
- `microphoneEnabled` field at line 732
- `screenShareActive` field at line 735
- `hadCamera` field at line 738
- `hadMicrophone` field at line 741
- `hadScreen` field at line 744
- `isSpeaking` field at line 747
- `audioLevel` field at line 750
- `lastSpokeAt` field at line 753
- `totalSpokeSec` field at line 756
- `participantState` field at line 761
- `classroomRole` field at line 764
- `voiceRole` field at line 767
- `isHost` field at line 770
- `cameraPermission` field at line 773
- `microphonePermission` field at line 776
- `screenPermission` field at line 779
- `publishPermission` field at line 782
- `canUnmute` field at line 785
- `isMuted` field at line 788
- `forceMuted` field at line 791
- `videoHidden` field at line 794
- `isPinned` field at line 797
- `isSpotlighted` field at line 800
- `handRaisedAt` field at line 804
- `requestType` field at line 807
- `requestReason` field at line 810
- `stageRequestedAt` field at line 813
- `invitedAt` field at line 816
- `bitrateKbps` field at line 819
- `packetLossPct` field at line 822
- `rttMs` field at line 825
- `jitterMs` field at line 828
- `connectionScore` field at line 831
- `iceState` field at line 834
- `dtlsState` field at line 837
- `disconnectReason` field at line 840
- `reconnectCount` field at line 843
- `joinedAt` field at line 846
- `leftAt` field at line 849
- `lastSeenAt` field at line 852
- `durationSec` field at line 855
- `raw` field at line 858
- `handRaised` getter at line 861
- `screenSharing` getter at line 865
- `isPrivileged` getter at line 870
- `toString` method at line 878

## MediaParticipantDetail

Class from `lib/src/media/media_types.dart:1062`.

```dart
class MediaParticipantDetail {
  const MediaParticipantDetail({ required this.participant, required this.tracks, })
  factory MediaParticipantDetail.fromJson(Map<String, dynamic> json)
  final MediaParticipant participant
  final List<MediaResource> tracks
}
```

- `MediaParticipantDetail` constructor at line 1064
- `MediaParticipantDetail.fromJson` constructor at line 1070
- `participant` field at line 1079
- `tracks` field at line 1082

## MediaParticipantList

Class from `lib/src/media/media_types.dart:975`.

```dart
class MediaParticipantList {
  const MediaParticipantList({ required this.participants, required this.total, this.limit = 0, this.offset = 0, this.hasMore = false, })
  factory MediaParticipantList.fromJson(Map<String, dynamic> json)
  final List<MediaParticipant> participants
  final int total
  final int limit
  final int offset
  final bool hasMore
  String toString()
}
```

- `MediaParticipantList` constructor at line 977
- `MediaParticipantList.fromJson` constructor at line 986
- `participants` field at line 999
- `total` field at line 1002
- `limit` field at line 1005
- `offset` field at line 1008
- `hasMore` field at line 1011
- `toString` method at line 1014

## MediaParticipantRole

Enum from `lib/src/media/media_types.dart:120`.

```dart
enum MediaParticipantRole {
  publisher('publisher')
  subscriber('subscriber')
  moderator('moderator')
  viewer('viewer')
  const MediaParticipantRole(this.wireValue)
  final String wireValue
  static MediaParticipantRole fromWire(String? value)
}
```

- `publisher` enumValue at line 122
- `subscriber` enumValue at line 125
- `moderator` enumValue at line 128
- `viewer` enumValue at line 131
- `MediaParticipantRole` constructor at line 133
- `wireValue` field at line 136
- `fromWire` method at line 140

## MediaRegion

Class from `lib/src/media/media_types.dart:2091`.

```dart
class MediaRegion {
  const MediaRegion({ required this.id, required this.projectId, required this.name, required this.displayName, required this.admissionMode, required this.relayEnabled, required this.maxRelayHops, required this.raw, })
  factory MediaRegion.fromJson(Map<String, dynamic> json)
  final String id
  final String projectId
  final String name
  final String? displayName
  final String admissionMode
  final bool relayEnabled
  final int maxRelayHops
  final Map<String, dynamic> raw
}
```

- `MediaRegion` constructor at line 2093
- `MediaRegion.fromJson` constructor at line 2105
- `id` field at line 2117
- `projectId` field at line 2119
- `name` field at line 2121
- `displayName` field at line 2123
- `admissionMode` field at line 2126
- `relayEnabled` field at line 2128
- `maxRelayHops` field at line 2130
- `raw` field at line 2132

## MediaRequestType

Enum from `lib/src/media/media_types.dart:226`.

```dart
enum MediaRequestType {
  camera('camera')
  microphone('microphone')
  screen('screen')
  stage('stage')
  speaking('speaking')
  const MediaRequestType(this.wireValue)
  final String wireValue
}
```

- `camera` enumValue at line 228
- `microphone` enumValue at line 231
- `screen` enumValue at line 234
- `stage` enumValue at line 237
- `speaking` enumValue at line 240
- `MediaRequestType` constructor at line 242
- `wireValue` field at line 245

## MediaResource

Class from `lib/src/media/media_types.dart:1021`.

```dart
class MediaResource {
  const MediaResource(this.raw)
  factory MediaResource.fromJson(Map<String, dynamic> json)
  final Map<String, dynamic> raw
  String? get id
  String? get sessionId
  String? get createdAt
  Object? field(String key)
  String? stringField(String key)
  int? intField(String key)
  bool? boolField(String key)
  String toString()
}
```

- `MediaResource` constructor at line 1023
- `MediaResource.fromJson` constructor at line 1026
- `raw` field at line 1030
- `id` getter at line 1033
- `sessionId` getter at line 1036
- `createdAt` getter at line 1039
- `field` method at line 1042
- `stringField` method at line 1045
- `intField` method at line 1048
- `boolField` method at line 1051
- `toString` method at line 1057

## MediaSelfServiceResult

Class from `lib/src/media/media_types.dart:1426`.

```dart
class MediaSelfServiceResult {
  const MediaSelfServiceResult({required this.participant, this.request})
  factory MediaSelfServiceResult.fromJson(Map<String, dynamic> json)
  final MediaParticipant participant
  final PermissionRequest? request
}
```

- `MediaSelfServiceResult` constructor at line 1428
- `MediaSelfServiceResult.fromJson` constructor at line 1431
- `participant` field at line 1442
- `request` field at line 1446

## MediaSession

Class from `lib/src/media/media_types.dart:288`.

```dart
class MediaSession {
  const MediaSession({ required this.id, required this.projectId, required this.title, required this.status, required this.raw, this.description, this.topic, this.type, this.visibility, this.sessionMode, this.voiceRoom = false, this.roomType, this.allowListenersToSpeak = false, this.requireHandRaise = false, this.hostParticipantId, this.maxPublishers, this.maxParticipants, this.waitingRoom = false, this.roomLocked = false, this.screenShareEnabled = false, this.guestAllowed = false, this.attendanceEnabled = false, this.allowSelfUnmute = false, this.joinToken, this.metadata, this.peakPublishers, this.peakParticipants, this.totalParticipants, this.durationSec, this.scheduledAt, this.startedAt, this.endedAt, this.expiresAt, this.endedReason, this.archivedAt, this.hostLeftAt, this.hostLeaveTimeoutSec, this.lastActivityAt, this.createdBy, this.createdAt, this.updatedAt, })
  factory MediaSession.fromJson(Map<String, dynamic> json)
  final String id
  final String projectId
  final String title
  final MediaSessionStatus status
  final String? description
  final String? topic
  final String? type
  final String? visibility
  final String? sessionMode
  final bool voiceRoom
  final String? roomType
  final bool allowListenersToSpeak
  final bool requireHandRaise
  final String? hostParticipantId
  final int? maxPublishers
  final int? maxParticipants
  final bool waitingRoom
  final bool roomLocked
  final bool screenShareEnabled
  final bool guestAllowed
  final bool attendanceEnabled
  final bool allowSelfUnmute
  final String? joinToken
  final Map<String, dynamic>? metadata
  final int? peakPublishers
  final int? peakParticipants
  final int? totalParticipants
  final int? durationSec
  final String? scheduledAt
  final String? startedAt
  final String? endedAt
  final String? expiresAt
  final MediaSessionEndedReason? endedReason
  final String? archivedAt
  final String? hostLeftAt
  final int? hostLeaveTimeoutSec
  final String? lastActivityAt
  final String? createdBy
  final String? createdAt
  final String? updatedAt
  final Map<String, dynamic> raw
  bool get isLive
  String toString()
}
```

- `MediaSession` constructor at line 290
- `MediaSession.fromJson` constructor at line 335
- `id` field at line 383
- `projectId` field at line 386
- `title` field at line 389
- `status` field at line 392
- `description` field at line 395
- `topic` field at line 398
- `type` field at line 401
- `visibility` field at line 404
- `sessionMode` field at line 407
- `voiceRoom` field at line 410
- `roomType` field at line 413
- `allowListenersToSpeak` field at line 416
- `requireHandRaise` field at line 419
- `hostParticipantId` field at line 422
- `maxPublishers` field at line 425
- `maxParticipants` field at line 428
- `waitingRoom` field at line 431
- `roomLocked` field at line 434
- `screenShareEnabled` field at line 437
- `guestAllowed` field at line 440
- `attendanceEnabled` field at line 443
- `allowSelfUnmute` field at line 446
- `joinToken` field at line 450
- `metadata` field at line 453
- `peakPublishers` field at line 456
- `peakParticipants` field at line 459
- `totalParticipants` field at line 462
- `durationSec` field at line 465
- `scheduledAt` field at line 468
- `startedAt` field at line 471
- `endedAt` field at line 474
- `expiresAt` field at line 477
- `endedReason` field at line 480
- `archivedAt` field at line 483
- `hostLeftAt` field at line 486
- `hostLeaveTimeoutSec` field at line 490
- `lastActivityAt` field at line 493
- `createdBy` field at line 496
- `createdAt` field at line 499
- `updatedAt` field at line 502
- `raw` field at line 505
- `isLive` getter at line 508
- `toString` method at line 511

## MediaSessionEndedReason

Enum from `lib/src/media/media_types.dart:80`.

```dart
enum MediaSessionEndedReason {
  hostEnded('host_ended')
  roomEmpty('room_empty')
  hostLeaveTimeout('host_leave_timeout')
  adminForceEnd('admin_force_end')
  systemShutdown('system_shutdown')
  cancelled('cancelled')
  maxDuration('max_duration')
  expired('expired')
  const MediaSessionEndedReason(this.wireValue)
  final String wireValue
  static MediaSessionEndedReason? fromWire(String? value)
}
```

- `hostEnded` enumValue at line 82
- `roomEmpty` enumValue at line 85
- `hostLeaveTimeout` enumValue at line 88
- `adminForceEnd` enumValue at line 91
- `systemShutdown` enumValue at line 94
- `cancelled` enumValue at line 97
- `maxDuration` enumValue at line 100
- `expired` enumValue at line 103
- `MediaSessionEndedReason` constructor at line 105
- `wireValue` field at line 108
- `fromWire` method at line 111

## MediaSessionList

Class from `lib/src/media/media_types.dart:932`.

```dart
class MediaSessionList {
  const MediaSessionList({ required this.sessions, required this.total, this.limit = 0, this.offset = 0, this.hasMore = false, })
  factory MediaSessionList.fromJson(Map<String, dynamic> json)
  final List<MediaSession> sessions
  final int total
  final int limit
  final int offset
  final bool hasMore
  String toString()
}
```

- `MediaSessionList` constructor at line 934
- `MediaSessionList.fromJson` constructor at line 943
- `sessions` field at line 955
- `total` field at line 958
- `limit` field at line 961
- `offset` field at line 964
- `hasMore` field at line 967
- `toString` method at line 970

## MediaSessionStatus

Enum from `lib/src/media/media_types.dart:47`.

```dart
enum MediaSessionStatus {
  scheduled('scheduled')
  waiting('waiting')
  live('live')
  ended('ended')
  archived('archived')
  cancelled('cancelled')
  const MediaSessionStatus(this.wireValue)
  final String wireValue
  static MediaSessionStatus fromWire(String? value)
}
```

- `scheduled` enumValue at line 49
- `waiting` enumValue at line 52
- `live` enumValue at line 55
- `ended` enumValue at line 58
- `archived` enumValue at line 61
- `cancelled` enumValue at line 64
- `MediaSessionStatus` constructor at line 66
- `wireValue` field at line 69
- `fromWire` method at line 73

## MediaSettings

Class from `lib/src/media/media_types.dart:1647`.

```dart
class MediaSettings {
  const MediaSettings({ required this.raw, this.id, this.projectId, this.enabled = false, this.maxSessions, this.maxPublishersPerSession, this.maxParticipantsPerSession, this.maxSessionDurationSec, this.connectionTimeoutSec, this.voiceRoomsEnabled = false, this.webrtcEnabled = false, this.stunUrls = const <String>[], this.turnEnabled = false, this.turnUrl, this.turnUsername, this.turnCredential, this.maxVideoBitrateKbps, this.maxAudioBitrateKbps, this.defaultResolution, this.defaultFps, this.noiseSuppression = false, this.echoCancellation = false, this.waitingRoomDefault = false, this.screenShareDefault = false, this.moderationEnabled = false, this.analyticsEnabled = false, this.auditEnabled = false, this.createdAt, this.updatedAt, })
  factory MediaSettings.fromJson(Map<String, dynamic> json)
  final String? id
  final String? projectId
  final bool enabled
  final int? maxSessions
  final int? maxPublishersPerSession
  final int? maxParticipantsPerSession
  final int? maxSessionDurationSec
  final int? connectionTimeoutSec
  final bool voiceRoomsEnabled
  final bool webrtcEnabled
  final List<String> stunUrls
  final bool turnEnabled
  final String? turnUrl
  final String? turnUsername
  final String? turnCredential
  final int? maxVideoBitrateKbps
  final int? maxAudioBitrateKbps
  final String? defaultResolution
  final int? defaultFps
  final bool noiseSuppression
  final bool echoCancellation
  final bool waitingRoomDefault
  final bool screenShareDefault
  final bool moderationEnabled
  final bool analyticsEnabled
  final bool auditEnabled
  final String? createdAt
  final String? updatedAt
  final Map<String, dynamic> raw
}
```

- `MediaSettings` constructor at line 1649
- `MediaSettings.fromJson` constructor at line 1682
- `id` field at line 1715
- `projectId` field at line 1718
- `enabled` field at line 1721
- `maxSessions` field at line 1724
- `maxPublishersPerSession` field at line 1727
- `maxParticipantsPerSession` field at line 1730
- `maxSessionDurationSec` field at line 1733
- `connectionTimeoutSec` field at line 1736
- `voiceRoomsEnabled` field at line 1739
- `webrtcEnabled` field at line 1742
- `stunUrls` field at line 1745
- `turnEnabled` field at line 1748
- `turnUrl` field at line 1751
- `turnUsername` field at line 1754
- `turnCredential` field at line 1757
- `maxVideoBitrateKbps` field at line 1760
- `maxAudioBitrateKbps` field at line 1763
- `defaultResolution` field at line 1766
- `defaultFps` field at line 1769
- `noiseSuppression` field at line 1772
- `echoCancellation` field at line 1775
- `waitingRoomDefault` field at line 1778
- `screenShareDefault` field at line 1781
- `moderationEnabled` field at line 1785
- `analyticsEnabled` field at line 1788
- `auditEnabled` field at line 1791
- `createdAt` field at line 1794
- `updatedAt` field at line 1797
- `raw` field at line 1800

## MediaSpeakerQueue

Class from `lib/src/media/media_types.dart:1612`.

```dart
class MediaSpeakerQueue {
  const MediaSpeakerQueue({ required this.sessionId, required this.entries, required this.total, })
  factory MediaSpeakerQueue.fromJson(Map<String, dynamic> json)
  final String sessionId
  final List<MediaSpeakerQueueEntry> entries
  final int total
}
```

- `MediaSpeakerQueue` constructor at line 1614
- `MediaSpeakerQueue.fromJson` constructor at line 1621
- `sessionId` field at line 1631
- `entries` field at line 1634
- `total` field at line 1637

## MediaSpeakerQueueEntry

Class from `lib/src/media/media_types.dart:1529`.

```dart
class MediaSpeakerQueueEntry {
  const MediaSpeakerQueueEntry({ required this.id, required this.sessionId, required this.participantId, required this.status, required this.raw, this.projectId, this.position, this.reason, this.priority, this.startedAt, this.endedAt, this.durationSec, this.createdAt, this.updatedAt, })
  factory MediaSpeakerQueueEntry.fromJson(Map<String, dynamic> json)
  final String id
  final String sessionId
  final String participantId
  final String? projectId
  final int? position
  final String status
  final String? reason
  final int? priority
  final String? startedAt
  final String? endedAt
  final int? durationSec
  final String? createdAt
  final String? updatedAt
  final Map<String, dynamic> raw
}
```

- `MediaSpeakerQueueEntry` constructor at line 1531
- `MediaSpeakerQueueEntry.fromJson` constructor at line 1549
- `id` field at line 1568
- `sessionId` field at line 1571
- `participantId` field at line 1574
- `projectId` field at line 1577
- `position` field at line 1580
- `status` field at line 1583
- `reason` field at line 1586
- `priority` field at line 1589
- `startedAt` field at line 1592
- `endedAt` field at line 1595
- `durationSec` field at line 1598
- `createdAt` field at line 1601
- `updatedAt` field at line 1604
- `raw` field at line 1607

## MediaTrackSource

Enum from `lib/src/media/media_types.dart:249`.

```dart
enum MediaTrackSource {
  camera('camera')
  microphone('microphone')
  screen('screen')
  const MediaTrackSource(this.wireValue)
  final String wireValue
}
```

- `camera` enumValue at line 251
- `microphone` enumValue at line 254
- `screen` enumValue at line 257
- `MediaTrackSource` constructor at line 259
- `wireValue` field at line 262

## MediaWaitingEntry

Class from `lib/src/media/media_types.dart:1190`.

```dart
class MediaWaitingEntry {
  const MediaWaitingEntry({ required this.id, required this.sessionId, required this.participantId, required this.status, required this.raw, this.position, this.reviewedAt, this.banReason, this.banExpiresAt, this.createdAt, this.updatedAt, this.participant, })
  factory MediaWaitingEntry.fromJson(Map<String, dynamic> json)
  final String id
  final String sessionId
  final String participantId
  final String status
  final int? position
  final String? reviewedAt
  final String? banReason
  final String? banExpiresAt
  final String? createdAt
  final String? updatedAt
  final MediaParticipant? participant
  final Map<String, dynamic> raw
  bool get isWaiting
  bool get isAdmitted
}
```

- `MediaWaitingEntry` constructor at line 1192
- `MediaWaitingEntry.fromJson` constructor at line 1208
- `id` field at line 1229
- `sessionId` field at line 1232
- `participantId` field at line 1235
- `status` field at line 1238
- `position` field at line 1241
- `reviewedAt` field at line 1244
- `banReason` field at line 1247
- `banExpiresAt` field at line 1250
- `createdAt` field at line 1253
- `updatedAt` field at line 1256
- `participant` field at line 1259
- `raw` field at line 1262
- `isWaiting` getter at line 1265
- `isAdmitted` getter at line 1268

## PermissionRequest

Class from `lib/src/media/media_types.dart:1349`.

```dart
class PermissionRequest {
  const PermissionRequest({ required this.id, required this.sessionId, required this.participantId, required this.projectId, required this.requestType, required this.status, required this.createdAt, required this.updatedAt, this.reason, this.reviewedBy, this.reviewedAt, this.expiresAt, })
  factory PermissionRequest.fromJson(Map<String, dynamic> json)
  final String id
  final String sessionId
  final String participantId
  final String projectId
  final String requestType
  final String status
  final String? reason
  final String? reviewedBy
  final String? reviewedAt
  final String? expiresAt
  final String createdAt
  final String updatedAt
  String toString()
}
```

- `PermissionRequest` constructor at line 1351
- `PermissionRequest.fromJson` constructor at line 1367
- `id` field at line 1384
- `sessionId` field at line 1387
- `participantId` field at line 1390
- `projectId` field at line 1393
- `requestType` field at line 1396
- `status` field at line 1399
- `reason` field at line 1402
- `reviewedBy` field at line 1405
- `reviewedAt` field at line 1408
- `expiresAt` field at line 1411
- `createdAt` field at line 1414
- `updatedAt` field at line 1417
- `toString` method at line 1420

## ProcessingJob

Class from `lib/src/media/media_types.dart:2008`.

```dart
class ProcessingJob {
  const ProcessingJob({ required this.id, required this.sessionId, required this.jobType, required this.state, required this.raw, })
  factory ProcessingJob.fromJson(Map<String, dynamic> json)
  Object? get sourceRef
  Object? get resultRef
  String? get errorMessage
  final String id
  final String sessionId
  final String jobType
  final String state
  final Map<String, dynamic> raw
}
```

- `ProcessingJob` constructor at line 2010
- `ProcessingJob.fromJson` constructor at line 2019
- `sourceRef` getter at line 2027
- `resultRef` getter at line 2029
- `errorMessage` getter at line 2031
- `id` field at line 2034
- `sessionId` field at line 2037
- `jobType` field at line 2040
- `state` field at line 2044
- `raw` field at line 2047

## RecordingConsent

Class from `lib/src/media/media_types.dart:1976`.

```dart
class RecordingConsent {
  const RecordingConsent({ required this.sessionId, required this.participantId, required this.consentState, required this.raw, })
  factory RecordingConsent.fromJson(Map<String, dynamic> json)
  final String sessionId
  final String participantId
  final String consentState
  final Map<String, dynamic> raw
}
```

- `RecordingConsent` constructor at line 1978
- `RecordingConsent.fromJson` constructor at line 1986
- `sessionId` field at line 1995
- `participantId` field at line 1998
- `consentState` field at line 2001
- `raw` field at line 2004

## RecordingStatus

Class from `lib/src/media/media_types.dart:2358`.

```dart
class RecordingStatus {
  RecordingStatus.fromJson(Map<String, dynamic> data)
  final bool recording
  final bool paused
  final bool partial
}
```

- `RecordingStatus.fromJson` constructor at line 2360
- `recording` field at line 2366
- `paused` field at line 2368
- `partial` field at line 2370

## RtmpSource

Class from `lib/src/media/media_types.dart:2189`.

```dart
class RtmpSource {
  const RtmpSource({ required this.id, required this.sessionId, required this.name, required this.streamKeyPrefix, required this.state, this.ingestUrl, this.streamKey, required this.createdAt, required this.updatedAt, })
  factory RtmpSource.fromJson(Map<String, dynamic> json)
  final String id
  final String sessionId
  final String name
  final String streamKeyPrefix
  final String state
  final String? ingestUrl
  final String? streamKey
  final String createdAt
  final String updatedAt
}
```

- `RtmpSource` constructor at line 2191
- `RtmpSource.fromJson` constructor at line 2204
- `id` field at line 2217
- `sessionId` field at line 2219
- `name` field at line 2221
- `streamKeyPrefix` field at line 2223
- `state` field at line 2225
- `ingestUrl` field at line 2227
- `streamKey` field at line 2230
- `createdAt` field at line 2232
- `updatedAt` field at line 2234

## SessionPlacement

Class from `lib/src/media/media_types.dart:1942`.

```dart
class SessionPlacement {
  const SessionPlacement({ required this.sessionId, required this.nodeId, required this.assignedAt, required this.raw, })
  factory SessionPlacement.fromJson(Map<String, dynamic> json)
  final String sessionId
  final String nodeId
  final String assignedAt
  final Map<String, dynamic> raw
}
```

- `SessionPlacement` constructor at line 1944
- `SessionPlacement.fromJson` constructor at line 1952
- `sessionId` field at line 1961
- `nodeId` field at line 1964
- `assignedAt` field at line 1967
- `raw` field at line 1970

## SipLeg

Class from `lib/src/media/media_types.dart:2300`.

```dart
class SipLeg {
  const SipLeg({ required this.id, required this.sessionId, required this.direction, required this.phoneNumber, required this.state, required this.provider, required this.createdAt, this.displayName, this.updatedAt, this.carrierRef, this.metadata = const {}, })
  factory SipLeg.fromJson(Map<String, dynamic> json)
  final String id
  final String sessionId
  final String direction
  final String phoneNumber
  final String? displayName
  final String state
  final String provider
  final String createdAt
  final String? updatedAt
  final String? carrierRef
  final Map<String, dynamic> metadata
  int? get connectedMilliseconds
}
```

- `SipLeg` constructor at line 2302
- `SipLeg.fromJson` constructor at line 2317
- `id` field at line 2332
- `sessionId` field at line 2334
- `direction` field at line 2336
- `phoneNumber` field at line 2338
- `displayName` field at line 2340
- `state` field at line 2342
- `provider` field at line 2344
- `createdAt` field at line 2346
- `updatedAt` field at line 2348
- `carrierRef` field at line 2350
- `metadata` field at line 2352
- `connectedMilliseconds` getter at line 2354

## ViewerLease

Class from `lib/src/media/media_types.dart:2053`.

```dart
class ViewerLease {
  const ViewerLease({ required this.leaseToken, required this.sessionId, required this.deliveryType, required this.expiresAt, required this.raw, })
  factory ViewerLease.fromJson(Map<String, dynamic> json)
  final String leaseToken
  final String sessionId
  final String deliveryType
  final String expiresAt
  final Map<String, dynamic> raw
}
```

- `ViewerLease` constructor at line 2055
- `ViewerLease.fromJson` constructor at line 2064
- `leaseToken` field at line 2073
- `sessionId` field at line 2076
- `deliveryType` field at line 2079
- `expiresAt` field at line 2082
- `raw` field at line 2085
