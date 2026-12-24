# realtime_errors

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## ConnectionError

Class from `lib/src/realtime/realtime_errors.dart:29`.

```dart
class ConnectionError extends RealtimeError {
  const ConnectionError([ super.message = 'The realtime connection failed.', String? errorCode, Object? details, ])
}
```

- `ConnectionError` constructor at line 31

## ProtocolError

Class from `lib/src/realtime/realtime_errors.dart:60`.

```dart
class ProtocolError extends RealtimeError {
  const ProtocolError([ super.message = 'A realtime protocol error occurred.', String? errorCode, Object? details, ])
}
```

- `ProtocolError` constructor at line 62

## RealtimeError

Class from `lib/src/realtime/realtime_errors.dart:14`.

```dart
class RealtimeError extends SupersoError {
  const RealtimeError( String message, { String? errorCode, super.status, super.details, })
}
```

- `RealtimeError` constructor at line 16

## RealtimeTimeoutError

Class from `lib/src/realtime/realtime_errors.dart:50`.

```dart
class RealtimeTimeoutError extends RealtimeError {
  const RealtimeTimeoutError([ super.message = 'The realtime request timed out waiting for a server response.', Object? details, ])
}
```

- `RealtimeTimeoutError` constructor at line 52

## SubscriptionError

Class from `lib/src/realtime/realtime_errors.dart:40`.

```dart
class SubscriptionError extends RealtimeError {
  const SubscriptionError([ super.message = 'The channel subscription request failed.', String? errorCode, Object? details, ])
}
```

- `SubscriptionError` constructor at line 42

## mapRealtimeErrorFrame

Function from `lib/src/realtime/realtime_errors.dart:73`.

```dart
SupersoError mapRealtimeErrorFrame(RealtimeFrame frame)
```

## mapRealtimeRestError

Function from `lib/src/realtime/realtime_errors.dart:111`.

```dart
SupersoError mapRealtimeRestError(Object error)
```

## withRealtimeRestErrors

Function from `lib/src/realtime/realtime_errors.dart:141`.

```dart
Future<T> withRealtimeRestErrors<T>(Future<T> Function() operation)
```
