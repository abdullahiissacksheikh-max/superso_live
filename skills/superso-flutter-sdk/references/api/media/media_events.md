# media_events

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## MediaAttendanceEvents

Class from `lib/src/media/media_events.dart:250`.

```dart
abstract final class MediaAttendanceEvents {
  static const String joined = 'attendance.joined'
  static const String left = 'attendance.left'
}
```

- `joined` field at line 252
- `left` field at line 255

## MediaEvents

Class from `lib/src/media/media_events.dart:271`.

```dart
abstract final class MediaEvents {
  static const Set<String> all = <String>{ MediaSessionEvents.started, MediaSessionEvents.updated, MediaSessionEvents.ended, MediaSessionEvents.archived, MediaSessionEvents.roomEmpty, MediaSessionEvents.hostLeft, MediaSessionEvents.hostReturned, MediaParticipantEvents.joined, MediaParticipantEvents.left, MediaParticipantEvents.reconnected, MediaParticipantEvents.kicked, MediaParticipantEvents.banned, MediaParticipantEvents.mediaStateChanged, MediaParticipantEvents.speakingChanged, MediaParticipantEvents.stateChanged, MediaParticipantEvents.roleChanged, MediaParticipantEvents.promoted, MediaParticipantEvents.demoted, MediaParticipantEvents.muted, MediaParticipantEvents.unmuted, MediaParticipantEvents.forceMuted, MediaParticipantEvents.forceMuteCleared, MediaParticipantEvents.videoHidden, MediaParticipantEvents.videoVisible, MediaParticipantEvents.pinned, MediaParticipantEvents.unpinned, MediaParticipantEvents.spotlighted, MediaParticipantEvents.unspotlighted, MediaStageEvents.requested, MediaStageEvents.cancelled, MediaStageEvents.approved, MediaStageEvents.rejected, MediaStageEvents.invited, MediaStageEvents.inviteAccepted, MediaStageEvents.inviteDeclined, MediaStageEvents.removed, MediaPermissionEvents.cameraRequested, MediaPermissionEvents.microphoneRequested, MediaPermissionEvents.screenRequested, MediaPermissionEvents.cameraGranted, MediaPermissionEvents.cameraRevoked, MediaPermissionEvents.cameraRejected, MediaPermissionEvents.microphoneGranted, MediaPermissionEvents.microphoneRevoked, MediaPermissionEvents.microphoneRejected, MediaPermissionEvents.screenGranted, MediaPermissionEvents.screenRevoked, MediaPermissionEvents.screenRejected, MediaPermissionEvents.screenShareStarted, MediaPermissionEvents.screenShareStopped, MediaVoiceEvents.roomStarted, MediaVoiceEvents.roomUpdated, MediaVoiceEvents.participantJoined, MediaVoiceEvents.handRaised, MediaVoiceEvents.handLowered, MediaVoiceEvents.speakerPromoted, MediaVoiceEvents.speakerRemoved, MediaVoiceEvents.muted, MediaVoiceEvents.unmuted, MediaVoiceEvents.hostChanged, MediaVoiceEvents.moderatorAdded, MediaVoiceEvents.moderatorRemoved, MediaRoomEvents.breakoutCreated, MediaRoomEvents.breakoutUpdated, MediaRoomEvents.breakoutClosed, MediaRoomEvents.breakoutDeleted, MediaRoomEvents.breakoutParticipantJoined, MediaRoomEvents.breakoutParticipantLeft, MediaRoomEvents.waitingJoined, MediaRoomEvents.waitingAdmitted, MediaRoomEvents.waitingRejected, MediaRoomEvents.waitingBanned, MediaAttendanceEvents.joined, MediaAttendanceEvents.left, MediaSpeakerQueueEvents.updated, MediaSpeakerQueueEvents.promoted, MediaSpeakerQueueEvents.done, }
  static const Set<String> permissionDecisions = <String>{ MediaPermissionEvents.cameraGranted, MediaPermissionEvents.cameraRevoked, MediaPermissionEvents.cameraRejected, MediaPermissionEvents.microphoneGranted, MediaPermissionEvents.microphoneRevoked, MediaPermissionEvents.microphoneRejected, MediaPermissionEvents.screenGranted, MediaPermissionEvents.screenRevoked, MediaPermissionEvents.screenRejected, }
}
```

- `all` field at line 273
- `permissionDecisions` field at line 355

## MediaParticipantEvents

Class from `lib/src/media/media_events.dart:39`.

```dart
abstract final class MediaParticipantEvents {
  static const String joined = 'participant_joined'
  static const String left = 'participant_left'
  static const String reconnected = 'participant_reconnected'
  static const String kicked = 'participant_kicked'
  static const String banned = 'participant_banned'
  static const String mediaStateChanged = 'participant_media_state_changed'
  static const String speakingChanged = 'participant_speaking_changed'
  static const String stateChanged = 'participant_state_changed'
  static const String roleChanged = 'participant_role_changed'
  static const String promoted = 'participant_promoted'
  static const String demoted = 'participant_demoted'
  static const String muted = 'participant_muted'
  static const String unmuted = 'participant_unmuted'
  static const String forceMuted = 'participant_force_muted'
  static const String forceMuteCleared = 'participant_force_mute_cleared'
  static const String videoHidden = 'participant_video_hidden'
  static const String videoVisible = 'participant_video_visible'
  static const String pinned = 'participant_pinned'
  static const String unpinned = 'participant_unpinned'
  static const String spotlighted = 'participant_spotlighted'
  static const String unspotlighted = 'participant_unspotlighted'
}
```

- `joined` field at line 41
- `left` field at line 44
- `reconnected` field at line 47
- `kicked` field at line 50
- `banned` field at line 53
- `mediaStateChanged` field at line 56
- `speakingChanged` field at line 60
- `stateChanged` field at line 63
- `roleChanged` field at line 66
- `promoted` field at line 69
- `demoted` field at line 72
- `muted` field at line 75
- `unmuted` field at line 78
- `forceMuted` field at line 81
- `forceMuteCleared` field at line 84
- `videoHidden` field at line 87
- `videoVisible` field at line 90
- `pinned` field at line 93
- `unpinned` field at line 96
- `spotlighted` field at line 99
- `unspotlighted` field at line 102

## MediaPermissionEvents

Class from `lib/src/media/media_events.dart:133`.

```dart
abstract final class MediaPermissionEvents {
  static const String cameraRequested = 'camera_requested'
  static const String microphoneRequested = 'microphone_requested'
  static const String screenRequested = 'screen_requested'
  static const String cameraGranted = 'camera_permission_granted'
  static const String cameraRevoked = 'camera_permission_revoked'
  static const String cameraRejected = 'camera_permission_rejected'
  static const String microphoneGranted = 'microphone_permission_granted'
  static const String microphoneRevoked = 'microphone_permission_revoked'
  static const String microphoneRejected = 'microphone_permission_rejected'
  static const String screenGranted = 'screen_permission_granted'
  static const String screenRevoked = 'screen_permission_revoked'
  static const String screenRejected = 'screen_permission_rejected'
  static const String screenShareStarted = 'screen_share_started'
  static const String screenShareStopped = 'screen_share_stopped'
}
```

- `cameraRequested` field at line 135
- `microphoneRequested` field at line 138
- `screenRequested` field at line 141
- `cameraGranted` field at line 144
- `cameraRevoked` field at line 147
- `cameraRejected` field at line 150
- `microphoneGranted` field at line 153
- `microphoneRevoked` field at line 156
- `microphoneRejected` field at line 159
- `screenGranted` field at line 162
- `screenRevoked` field at line 165
- `screenRejected` field at line 168
- `screenShareStarted` field at line 171
- `screenShareStopped` field at line 174

## MediaRoomEvents

Class from `lib/src/media/media_events.dart:217`.

```dart
abstract final class MediaRoomEvents {
  static const String breakoutCreated = 'breakout.created'
  static const String breakoutUpdated = 'breakout.updated'
  static const String breakoutClosed = 'breakout.closed'
  static const String breakoutDeleted = 'breakout.deleted'
  static const String breakoutParticipantJoined = 'breakout.participant_joined'
  static const String breakoutParticipantLeft = 'breakout.participant_left'
  static const String waitingJoined = 'waiting.participant_joined'
  static const String waitingAdmitted = 'waiting.admitted'
  static const String waitingRejected = 'waiting.rejected'
  static const String waitingBanned = 'waiting.banned'
}
```

- `breakoutCreated` field at line 219
- `breakoutUpdated` field at line 222
- `breakoutClosed` field at line 225
- `breakoutDeleted` field at line 228
- `breakoutParticipantJoined` field at line 231
- `breakoutParticipantLeft` field at line 234
- `waitingJoined` field at line 237
- `waitingAdmitted` field at line 240
- `waitingRejected` field at line 243
- `waitingBanned` field at line 246

## MediaSessionEvents

Class from `lib/src/media/media_events.dart:15`.

```dart
abstract final class MediaSessionEvents {
  static const String started = 'session_started'
  static const String updated = 'session_updated'
  static const String ended = 'session_ended'
  static const String archived = 'session_archived'
  static const String roomEmpty = 'room_empty'
  static const String hostLeft = 'host_left'
  static const String hostReturned = 'host_returned'
}
```

- `started` field at line 17
- `updated` field at line 20
- `ended` field at line 23
- `archived` field at line 26
- `roomEmpty` field at line 29
- `hostLeft` field at line 32
- `hostReturned` field at line 35

## MediaSpeakerQueueEvents

Class from `lib/src/media/media_events.dart:259`.

```dart
abstract final class MediaSpeakerQueueEvents {
  static const String updated = 'speaker_queue.updated'
  static const String promoted = 'speaker_queue.promoted'
  static const String done = 'speaker_queue.done'
}
```

- `updated` field at line 261
- `promoted` field at line 264
- `done` field at line 267

## MediaStageEvents

Class from `lib/src/media/media_events.dart:106`.

```dart
abstract final class MediaStageEvents {
  static const String requested = 'participant_requested_stage'
  static const String cancelled = 'participant_cancelled_request'
  static const String approved = 'participant_stage_approved'
  static const String rejected = 'participant_stage_rejected'
  static const String invited = 'participant_invited_to_stage'
  static const String inviteAccepted = 'participant_invite_accepted'
  static const String inviteDeclined = 'participant_invite_declined'
  static const String removed = 'participant_removed_stage'
}
```

- `requested` field at line 108
- `cancelled` field at line 111
- `approved` field at line 114
- `rejected` field at line 117
- `invited` field at line 120
- `inviteAccepted` field at line 123
- `inviteDeclined` field at line 126
- `removed` field at line 129

## MediaVoiceEvents

Class from `lib/src/media/media_events.dart:178`.

```dart
abstract final class MediaVoiceEvents {
  static const String roomStarted = 'voice_room.started'
  static const String roomUpdated = 'voice_room.updated'
  static const String participantJoined = 'voice.participant_joined'
  static const String handRaised = 'voice.hand_raised'
  static const String handLowered = 'voice.hand_lowered'
  static const String speakerPromoted = 'voice.speaker_promoted'
  static const String speakerRemoved = 'voice.speaker_removed'
  static const String muted = 'voice.muted'
  static const String unmuted = 'voice.unmuted'
  static const String hostChanged = 'voice.host_changed'
  static const String moderatorAdded = 'voice.moderator_added'
  static const String moderatorRemoved = 'voice.moderator_removed'
}
```

- `roomStarted` field at line 180
- `roomUpdated` field at line 183
- `participantJoined` field at line 186
- `handRaised` field at line 189
- `handLowered` field at line 192
- `speakerPromoted` field at line 195
- `speakerRemoved` field at line 198
- `muted` field at line 201
- `unmuted` field at line 204
- `hostChanged` field at line 207
- `moderatorAdded` field at line 210
- `moderatorRemoved` field at line 213
