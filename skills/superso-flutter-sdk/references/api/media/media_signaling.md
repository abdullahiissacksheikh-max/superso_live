# media_signaling

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## IceCandidatePayload

Class from `lib/src/media/media_signaling.dart:315`.

```dart
class IceCandidatePayload {
  const IceCandidatePayload({ required this.candidate, this.sdpMid, this.sdpMLineIndex, })
  factory IceCandidatePayload.fromJson(Map<String, dynamic> json)
  Map<String, dynamic> toJson()
  final String candidate
  final String? sdpMid
  final int? sdpMLineIndex
}
```

- `IceCandidatePayload` constructor at line 317
- `IceCandidatePayload.fromJson` constructor at line 324
- `toJson` method at line 332
- `candidate` field at line 339
- `sdpMid` field at line 342
- `sdpMLineIndex` field at line 345

## MediaDisconnectCodes

Class from `lib/src/media/media_signaling.dart:52`.

```dart
abstract final class MediaDisconnectCodes {
  static const String kicked = 'MEDIA_KICKED'
  static const String banned = 'MEDIA_BANNED'
  static const String sessionEnded = 'MEDIA_SESSION_ENDED'
  static const String breakoutMoved = 'MEDIA_BREAKOUT_MOVED'
  static const String breakoutClosed = 'MEDIA_BREAKOUT_CLOSED'
  static const String publishRevoked = 'MEDIA_PUBLISH_REVOKED'
  static const String left = 'MEDIA_LEFT'
  static const String superseded = 'MEDIA_SUPERSEDED'
  static const String connectionTimeout = 'MEDIA_CONNECTION_TIMEOUT'
}
```

- `kicked` field at line 54
- `banned` field at line 57
- `sessionEnded` field at line 60
- `breakoutMoved` field at line 63
- `breakoutClosed` field at line 66
- `publishRevoked` field at line 69
- `left` field at line 72
- `superseded` field at line 76
- `connectionTimeout` field at line 79

## MediaSignalingConnection

Class from `lib/src/media/media_signaling.dart:429`.

```dart
class MediaSignalingConnection {
  MediaSignalingConnection( this._client, { MediaParticipantTokens? tokens, this.reconnectPolicy = const ReconnectPolicy( initialDelay: Duration(milliseconds: 100), maxDelay: Duration(seconds: 30), multiplier: 2, ), })
  final ReconnectPolicy reconnectPolicy
  Stream<MediaSignalingReady> get onReady
  Stream<SessionDescriptionPayload> get onOffer
  Stream<SessionDescriptionPayload> get onAnswer
  Stream<IceCandidatePayload> get onIceCandidate
  Stream<MediaSignalingDisconnect> get onDisconnect
  Stream<Map<String, dynamic>?> get onSessionEnded
  Stream<MediaSignalingError> get onError
  Stream<void> get onAuthMissing
  RealtimeConnectionState get state
  Stream<RealtimeConnectionState> get connectionState
  bool get isConnected
  String? get participantToken
  String? get breakoutRoomId
  MediaSignalingDisconnect? get lastDisconnect
  MediaSignalingInfo info()
  Future<void> connect( String sessionId, SignalingRole role, { String? participantToken, String? breakoutRoomId, String? displayName, String? platform, String? sdkVersion, String? appVersion, String? networkType, })
  Future<void> disconnect()
  Future<void> restartIce()
  void sendOffer(String sdp)
  void sendAnswer(String sdp)
  void sendIceCandidate(IceCandidatePayload candidate)
  void sendTrackInfo(String trackId, MediaTrackSource source)
  Future<void> dispose()
  Map<String, String> signalingQuery()
}
```

- `MediaSignalingConnection` constructor at line 432
- `reconnectPolicy` field at line 446
- `onReady` getter at line 491
- `onOffer` getter at line 494
- `onAnswer` getter at line 497
- `onIceCandidate` getter at line 500
- `onDisconnect` getter at line 503
- `onSessionEnded` getter at line 506
- `onError` getter at line 509
- `onAuthMissing` getter at line 513
- `state` getter at line 516
- `connectionState` getter at line 519
- `isConnected` getter at line 522
- `participantToken` getter at line 525
- `breakoutRoomId` getter at line 528
- `lastDisconnect` getter at line 531
- `info` method at line 534
- `connect` method at line 549
- `disconnect` method at line 577
- `restartIce` method at line 587
- `sendOffer` method at line 601
- `sendAnswer` method at line 605
- `sendIceCandidate` method at line 609
- `sendTrackInfo` method at line 626
- `dispose` method at line 635
- `signalingQuery` method at line 656

## MediaSignalingDisconnect

Class from `lib/src/media/media_signaling.dart:379`.

```dart
class MediaSignalingDisconnect {
  const MediaSignalingDisconnect({required this.code, this.reason})
  final String code
  final String? reason
  String toString()
}
```

- `MediaSignalingDisconnect` constructor at line 381
- `code` field at line 384
- `reason` field at line 387
- `toString` method at line 390

## MediaSignalingError

Class from `lib/src/media/media_signaling.dart:363`.

```dart
class MediaSignalingError {
  const MediaSignalingError({required this.code, required this.message})
  final String code
  final String message
  String toString()
}
```

- `MediaSignalingError` constructor at line 365
- `code` field at line 368
- `message` field at line 371
- `toString` method at line 374

## MediaSignalingInfo

Class from `lib/src/media/media_signaling.dart:395`.

```dart
class MediaSignalingInfo {
  const MediaSignalingInfo({ required this.state, required this.reconnectAttempts, this.sessionId, this.role, this.participantId, this.breakoutRoomId, })
  final RealtimeConnectionState state
  final String? sessionId
  final SignalingRole? role
  final String? participantId
  final String? breakoutRoomId
  final int reconnectAttempts
}
```

- `MediaSignalingInfo` constructor at line 397
- `state` field at line 407
- `sessionId` field at line 410
- `role` field at line 413
- `participantId` field at line 416
- `breakoutRoomId` field at line 419
- `reconnectAttempts` field at line 422

## MediaSignalingReady

Class from `lib/src/media/media_signaling.dart:253`.

```dart
class MediaSignalingReady {
  const MediaSignalingReady({ required this.iceServers, this.role, this.sessionId, this.participantId, this.participantToken, this.breakoutRoomId, this.mediaConstraints, })
  factory MediaSignalingReady.fromFrame(Map<String, dynamic> frame)
  final SignalingRole? role
  final List<IceServerConfig> iceServers
  final String? sessionId
  final String? participantId
  final String? participantToken
  final String? breakoutRoomId
  final MediaConstraints? mediaConstraints
}
```

- `MediaSignalingReady` constructor at line 255
- `MediaSignalingReady.fromFrame` constructor at line 266
- `role` field at line 292
- `iceServers` field at line 295
- `sessionId` field at line 298
- `participantId` field at line 301
- `participantToken` field at line 304
- `breakoutRoomId` field at line 307
- `mediaConstraints` field at line 310

## RemoteStreamIdentity

Class from `lib/src/media/media_signaling.dart:179`.

```dart
class RemoteStreamIdentity {
  const RemoteStreamIdentity({required this.participantId, required this.stream})
  final String participantId
  final RemoteStreamKind stream
  bool operator ==(Object other)
  int get hashCode
  String toString()
}
```

- `RemoteStreamIdentity` constructor at line 181
- `participantId` field at line 185
- `stream` field at line 188
- `==` operator at line 191
- `hashCode` getter at line 197
- `toString` method at line 200

## RemoteStreamKind

Enum from `lib/src/media/media_signaling.dart:169`.

```dart
enum RemoteStreamKind {
  main
  screen
}
```

- `main` enumValue at line 171
- `screen` enumValue at line 174

## SessionDescriptionPayload

Class from `lib/src/media/media_signaling.dart:350`.

```dart
class SessionDescriptionPayload {
  const SessionDescriptionPayload({required this.type, required this.sdp})
  final String type
  final String sdp
}
```

- `SessionDescriptionPayload` constructor at line 352
- `type` field at line 355
- `sdp` field at line 358

## SignalingReconnectAction

Enum from `lib/src/media/media_signaling.dart:83`.

```dart
enum SignalingReconnectAction {
  none
  reconnect
  reconnectToBreakout
  reconnectToMain
}
```

- `none` enumValue at line 85
- `reconnect` enumValue at line 88
- `reconnectToBreakout` enumValue at line 92
- `reconnectToMain` enumValue at line 95

## SignalingReconnectDecision

Class from `lib/src/media/media_signaling.dart:100`.

```dart
class SignalingReconnectDecision {
  const SignalingReconnectDecision(this.action, {this.breakoutRoomId})
  final SignalingReconnectAction action
  final String? breakoutRoomId
  bool get shouldReconnect
  String toString()
}
```

- `SignalingReconnectDecision` constructor at line 102
- `action` field at line 105
- `breakoutRoomId` field at line 109
- `shouldReconnect` getter at line 112
- `toString` method at line 115

## SignalingRole

Enum from `lib/src/media/media_signaling.dart:37`.

```dart
enum SignalingRole {
  publisher('publisher')
  subscriber('subscriber')
  const SignalingRole(this.wireValue)
  final String wireValue
}
```

- `publisher` enumValue at line 39
- `subscriber` enumValue at line 42
- `SignalingRole` constructor at line 44
- `wireValue` field at line 47

## decideSignalingReconnect

Function from `lib/src/media/media_signaling.dart:123`.

```dart
SignalingReconnectDecision decideSignalingReconnect({
  required SignalingRole role,
  String? disconnectCode,
  String? reason,
})
```

## mediaScreenStreamSuffix

Variable from `lib/src/media/media_signaling.dart:166`.

```dart
const String mediaScreenStreamSuffix = '-screen'
```

## parseRemoteStreamId

Function from `lib/src/media/media_signaling.dart:229`.

```dart
RemoteStreamIdentity? parseRemoteStreamId(String? streamId)
```
