# media_state_control

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## MediaControlSnapshot

Class from `lib/src/media/media_state_control.dart:78`.

```dart
class MediaControlSnapshot {
  const MediaControlSnapshot({ required this.desired, required this.preference, required this.confirmed, required this.blocked, required this.pending, })
  final bool desired
  final bool preference
  final bool confirmed
  final bool blocked
  final bool pending
  bool operator ==(Object other)
  int get hashCode
  String toString()
}
```

- `MediaControlSnapshot` constructor at line 80
- `desired` field at line 89
- `preference` field at line 92
- `confirmed` field at line 95
- `blocked` field at line 98
- `pending` field at line 101
- `==` operator at line 104
- `hashCode` getter at line 113
- `toString` method at line 116

## MediaServerState

Class from `lib/src/media/media_state_control.dart:38`.

```dart
class MediaServerState {
  const MediaServerState(this.value, {this.blocked = false})
  final bool value
  final bool blocked
  static MediaServerState microphone(MediaParticipant p)
  static MediaServerState camera(MediaParticipant p)
  static MediaServerState screenShare(MediaParticipant p)
  static MediaServerState hostMute(MediaParticipant p)
  bool operator ==(Object other)
  int get hashCode
  String toString()
}
```

- `MediaServerState` constructor at line 40
- `value` field at line 43
- `blocked` field at line 46
- `microphone` method at line 50
- `camera` method at line 56
- `screenShare` method at line 60
- `hostMute` method at line 64
- `==` operator at line 67
- `hashCode` getter at line 71
- `toString` method at line 74

## MediaStateControl

Class from `lib/src/media/media_state_control.dart:121`.

```dart
class MediaStateControl {
  MediaStateControl({ required bool initial, this.applyLocal, required this.send, this.onChange, this.onError, })
  final void Function(bool on)? applyLocal
  final Future<MediaServerState> Function(bool value) send
  final void Function(MediaControlSnapshot s)? onChange
  final void Function(Object error, bool attempted)? onError
  MediaControlSnapshot get snapshot
  int get generation
  bool get isDisposed
  Future<void> toggle()
  Future<void> set(bool value)
  void adopt(MediaServerState server, int readGeneration)
  void dispose()
}
```

- `MediaStateControl` constructor at line 123
- `applyLocal` field at line 135
- `send` field at line 138
- `onChange` field at line 141
- `onError` field at line 144
- `snapshot` getter at line 158
- `generation` getter at line 167
- `isDisposed` getter at line 170
- `toggle` method at line 173
- `set` method at line 176
- `adopt` method at line 189
- `dispose` method at line 209

## ScreenShareLifecycle

Class from `lib/src/media/media_state_control.dart:415`.

```dart
class ScreenShareLifecycle<T extends Object> {
  ScreenShareLifecycle(this._deps)
  final ServerConfirmation confirm = ServerConfirmation()
  late final MediaStateControl control
  T? get active
  MediaControlSnapshot get snapshot
  Future<void> toggle()
  Future<void> set(bool v)
  ({int seq, int gen}) beforeRead()
  void observe(bool serverActive, ({int seq, int gen}) read)
  void abort(String reason)
  void dispose()
}
```

- `ScreenShareLifecycle` constructor at line 417
- `confirm` field at line 434
- `control` field at line 437
- `active` getter at line 445
- `snapshot` getter at line 448
- `toggle` method at line 451
- `set` method at line 454
- `beforeRead` method at line 457
- `observe` method at line 460
- `abort` method at line 466
- `dispose` method at line 469

## ScreenShareLifecycleDeps

Class from `lib/src/media/media_state_control.dart:363`.

```dart
class ScreenShareLifecycleDeps<T> {
  const ScreenShareLifecycleDeps({ required this.capture, required this.onEnded, required this.publish, required this.unpublish, required this.release, required this.context, required this.requestRead, this.onChange, this.onError, this.onLog, })
  final Future<T> Function() capture
  final void Function(T capture, void Function() cb) onEnded
  final Future<void> Function(T capture) publish
  final Future<void> Function(T capture) unpublish
  final void Function(T capture) release
  final Object? Function() context
  final void Function() requestRead
  final void Function(MediaControlSnapshot s)? onChange
  final void Function(Object error, bool attempted)? onError
  final void Function(String message)? onLog
}
```

- `ScreenShareLifecycleDeps` constructor at line 365
- `capture` field at line 379
- `onEnded` field at line 382
- `publish` field at line 385
- `unpublish` field at line 388
- `release` field at line 391
- `context` field at line 394
- `requestRead` field at line 397
- `onChange` field at line 400
- `onError` field at line 403
- `onLog` field at line 406

## SerialTask

Class from `lib/src/media/media_state_control.dart:331`.

```dart
class SerialTask {
  SerialTask(this._task)
  Future<void> run()
}
```

- `SerialTask` constructor at line 333
- `run` method at line 340

## ServerConfirmation

Class from `lib/src/media/media_state_control.dart:287`.

```dart
class ServerConfirmation {
  int nextRead()
  void observe(bool value, int readSeq)
  Future<void> wait(bool want)
  bool get waiting
  void abort(Object reason)
}
```

- `nextRead` method at line 292
- `observe` method at line 295
- `wait` method at line 303
- `waiting` getter at line 311
- `abort` method at line 314
