# media_tokens

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## MediaParticipantCredential

Class from `lib/src/media/media_tokens.dart:19`.

```dart
class MediaParticipantCredential {
  const MediaParticipantCredential({ required this.sessionId, required this.participantId, required this.token, this.expiresAt, })
  final String sessionId
  final String participantId
  final String token
  final String? expiresAt
}
```

- `MediaParticipantCredential` constructor at line 21
- `sessionId` field at line 29
- `participantId` field at line 32
- `token` field at line 35
- `expiresAt` field at line 38

## MediaParticipantTokens

Class from `lib/src/media/media_tokens.dart:47`.

```dart
class MediaParticipantTokens {
  void store({ required String sessionId, required String participantId, required String token, String? expiresAt, })
  String? forParticipant(String participantId)
  String? forSession(String sessionId)
  MediaParticipantCredential? credentialForSession(String sessionId)
  void clearSession(String sessionId)
  void clearParticipant(String participantId)
  void clear()
}
```

- `store` method at line 54
- `forParticipant` method at line 71
- `forSession` method at line 75
- `credentialForSession` method at line 78
- `clearSession` method at line 84
- `clearParticipant` method at line 90
- `clear` method at line 99

## mediaParticipantTokenHeader

Variable from `lib/src/media/media_tokens.dart:15`.

```dart
const String mediaParticipantTokenHeader = 'X-Media-Participant-Token'
```
