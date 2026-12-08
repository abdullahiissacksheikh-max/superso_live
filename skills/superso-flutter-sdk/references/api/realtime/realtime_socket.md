# realtime_socket

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## RealtimeConnectionState

Enum from `lib/src/realtime/realtime_socket.dart:25`.

```dart
enum RealtimeConnectionState {
  disconnected
  connecting
  connected
  reconnecting
  closed
}
```

- `disconnected` enumValue at line 27
- `connecting` enumValue at line 30
- `connected` enumValue at line 33
- `reconnecting` enumValue at line 36
- `closed` enumValue at line 39

## RealtimeSocket

Class from `lib/src/realtime/realtime_socket.dart:94`.

```dart
class RealtimeSocket {
  RealtimeSocket( this._client, { this.channel, this.path = '/realtime', this.reconnectPolicy = const ReconnectPolicy(), this.heartbeatInterval = const Duration(seconds: 30), Map<String, String>? queryParameters, })
  final String? channel
  final String path
  final ReconnectPolicy reconnectPolicy
  final Duration heartbeatInterval
  Stream<Map<String, dynamic>> get messages
  Stream<Map<String, dynamic>> get rawMessages
  Stream<RealtimeConnectionState> get connectionState
  RealtimeConnectionState get state
  bool get isConnected
  int get reconnectAttempts
  Future<void> connect()
  void send(Map<String, dynamic> frame)
  Future<void> disconnect()
  Future<void> dispose()
}
```

- `RealtimeSocket` constructor at line 99
- `channel` field at line 111
- `path` field at line 114
- `reconnectPolicy` field at line 117
- `heartbeatInterval` field at line 122
- `messages` getter at line 149
- `rawMessages` getter at line 160
- `connectionState` getter at line 185
- `state` getter at line 188
- `isConnected` getter at line 191
- `reconnectAttempts` getter at line 195
- `connect` method at line 200
- `send` method at line 250
- `disconnect` method at line 265
- `dispose` method at line 280

## ReconnectPolicy

Class from `lib/src/realtime/realtime_socket.dart:44`.

```dart
class ReconnectPolicy {
  const ReconnectPolicy({ this.enabled = true, this.maxAttempts = 10, this.initialDelay = const Duration(milliseconds: 500), this.maxDelay = const Duration(seconds: 30), this.multiplier = 2.0, })
  static const ReconnectPolicy none = ReconnectPolicy(enabled: false)
  final bool enabled
  final int maxAttempts
  final Duration initialDelay
  final Duration maxDelay
  final double multiplier
  Duration delayFor(int attempt)
}
```

- `ReconnectPolicy` constructor at line 46
- `none` field at line 55
- `enabled` field at line 58
- `maxAttempts` field at line 61
- `initialDelay` field at line 64
- `maxDelay` field at line 67
- `multiplier` field at line 70
- `delayFor` method at line 73
