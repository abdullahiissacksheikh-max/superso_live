# media_errors

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## HostAuthorizationError

Class from `lib/src/media/media_errors.dart:174`.

```dart
class HostAuthorizationError extends MediaError {
  const HostAuthorizationError( super.message, { String super.code = MediaErrorCodes.notHost, super.details, })
}
```

- `HostAuthorizationError` constructor at line 176

## MediaError

Class from `lib/src/media/media_errors.dart:156`.

```dart
class MediaError extends SupersoError {
  const MediaError( String message, { super.status, super.code, super.details, })
}
```

- `MediaError` constructor at line 158

## MediaErrorCodes

Class from `lib/src/media/media_errors.dart:15`.

```dart
abstract final class MediaErrorCodes {
  static const String invalidRequest = 'MEDIA_INVALID_REQUEST'
  static const String validationFailed = 'MEDIA_VALIDATION_FAILED'
  static const String unauthorized = 'MEDIA_UNAUTHORIZED'
  static const String forbidden = 'MEDIA_FORBIDDEN'
  static const String projectAccessDenied = 'MEDIA_PROJECT_ACCESS_DENIED'
  static const String notHost = 'MEDIA_NOT_HOST'
  static const String insufficientRank = 'MEDIA_INSUFFICIENT_RANK'
  static const String participantMismatch = 'MEDIA_PARTICIPANT_MISMATCH'
  static const String disabled = 'MEDIA_DISABLED'
  static const String moderationDisabled = 'MEDIA_MODERATION_DISABLED'
  static const String guestsNotAllowed = 'MEDIA_GUESTS_NOT_ALLOWED'
  static const String roomLocked = 'MEDIA_ROOM_LOCKED'
  static const String kicked = 'MEDIA_KICKED'
  static const String banned = 'MEDIA_BANNED'
  static const String publishNotAllowed = 'MEDIA_PUBLISH_NOT_ALLOWED'
  static const String waitingRoomRequired = 'MEDIA_WAITING_ROOM_REQUIRED'
  static const String notAdmitted = 'MEDIA_NOT_ADMITTED'
  static const String invalidPassword = 'MEDIA_INVALID_PASSWORD'
  static const String inBreakout = 'MEDIA_IN_BREAKOUT'
  static const String sessionNotFound = 'MEDIA_SESSION_NOT_FOUND'
  static const String participantNotFound = 'MEDIA_PARTICIPANT_NOT_FOUND'
  static const String breakoutNotFound = 'MEDIA_BREAKOUT_NOT_FOUND'
  static const String waitingEntryNotFound = 'MEDIA_WAITING_ENTRY_NOT_FOUND'
  static const String speakerEntryNotFound = 'MEDIA_SPEAKER_ENTRY_NOT_FOUND'
  static const String requestNotFound = 'MEDIA_REQUEST_NOT_FOUND'
  static const String notFound = 'MEDIA_NOT_FOUND'
  static const String sessionEnded = 'MEDIA_SESSION_ENDED'
  static const String invalidState = 'MEDIA_INVALID_STATE'
  static const String conflict = 'MEDIA_CONFLICT'
  static const String sessionFull = 'MEDIA_SESSION_FULL'
  static const String sessionLimitReached = 'MEDIA_SESSION_LIMIT_REACHED'
  static const String budgetExhausted = 'MEDIA_BUDGET_EXHAUSTED'
  static const String internal = 'MEDIA_INTERNAL'
  static const Set<String> all = <String>{ invalidRequest, validationFailed, unauthorized, forbidden, projectAccessDenied, notHost, insufficientRank, participantMismatch, disabled, moderationDisabled, guestsNotAllowed, roomLocked, kicked, banned, publishNotAllowed, waitingRoomRequired, notAdmitted, invalidPassword, inBreakout, sessionNotFound, participantNotFound, breakoutNotFound, waitingEntryNotFound, speakerEntryNotFound, requestNotFound, notFound, sessionEnded, invalidState, conflict, sessionFull, sessionLimitReached, budgetExhausted, internal, }
}
```

- `invalidRequest` field at line 17
- `validationFailed` field at line 20
- `unauthorized` field at line 23
- `forbidden` field at line 26
- `projectAccessDenied` field at line 29
- `notHost` field at line 32
- `insufficientRank` field at line 35
- `participantMismatch` field at line 38
- `disabled` field at line 41
- `moderationDisabled` field at line 44
- `guestsNotAllowed` field at line 47
- `roomLocked` field at line 50
- `kicked` field at line 53
- `banned` field at line 56
- `publishNotAllowed` field at line 59
- `waitingRoomRequired` field at line 62
- `notAdmitted` field at line 65
- `invalidPassword` field at line 68
- `inBreakout` field at line 71
- `sessionNotFound` field at line 74
- `participantNotFound` field at line 77
- `breakoutNotFound` field at line 80
- `waitingEntryNotFound` field at line 83
- `speakerEntryNotFound` field at line 86
- `requestNotFound` field at line 89
- `notFound` field at line 92
- `sessionEnded` field at line 95
- `invalidState` field at line 98
- `conflict` field at line 101
- `sessionFull` field at line 104
- `sessionLimitReached` field at line 107
- `budgetExhausted` field at line 110
- `internal` field at line 113
- `all` field at line 116

## mediaErrorCode

Function from `lib/src/media/media_errors.dart:187`.

```dart
String? mediaErrorCode(Object? details)
```

## withMediaErrors

Function from `lib/src/media/media_errors.dart:207`.

```dart
Future<T> withMediaErrors<T>(Future<T> Function() operation)
```
