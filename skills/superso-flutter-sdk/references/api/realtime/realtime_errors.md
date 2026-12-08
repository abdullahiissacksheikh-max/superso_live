# realtime_errors

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## ConnectionError

Class from `lib/src/realtime/realtime_errors.dart:31`.

```dart
class ConnectionError extends RealtimeError {
  const ConnectionError([ String message = 'The realtime connection failed.', String? errorCode, Object? details, ])
}
```

- `ConnectionError` constructor at line 33

## ProtocolError

Class from `lib/src/realtime/realtime_errors.dart:62`.

```dart
class ProtocolError extends RealtimeError {
  const ProtocolError([ String message = 'A realtime protocol error occurred.', String? errorCode, Object? details, ])
}
```

- `ProtocolError` constructor at line 64

## RealtimeError

Class from `lib/src/realtime/realtime_errors.dart:14`.

```dart
class RealtimeError extends SupersoError {
  const RealtimeError( String message, { String? errorCode, int? status, Object? details, })
}
```

- `RealtimeError` constructor at line 16

## RealtimeTimeoutError

Class from `lib/src/realtime/realtime_errors.dart:52`.

```dart
class RealtimeTimeoutError extends RealtimeError {
  const RealtimeTimeoutError([ String message = 'The realtime request timed out waiting for a server response.', Object? details, ])
}
```

- `RealtimeTimeoutError` constructor at line 54

## SubscriptionError

Class from `lib/src/realtime/realtime_errors.dart:42`.

```dart
class SubscriptionError extends RealtimeError {
  const SubscriptionError([ String message = 'The channel subscription request failed.', String? errorCode, Object? details, ])
}
```

- `SubscriptionError` constructor at line 44

## mapRealtimeErrorFrame

Function from `lib/src/realtime/realtime_errors.dart:75`.

```dart
SupersoError mapRealtimeErrorFrame(RealtimeFrame frame)
```

## mapRealtimeRestError

Function from `lib/src/realtime/realtime_errors.dart:113`.

```dart
SupersoError mapRealtimeRestError(Object error)
```

## withRealtimeRestErrors

Function from `lib/src/realtime/realtime_errors.dart:143`.

```dart
Future<T> withRealtimeRestErrors<T>(Future<T> Function() operation)
```
