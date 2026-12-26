# errors

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## ManagementAuthenticationError

Class from `lib/src/management/errors.dart:25`.

```dart
class ManagementAuthenticationError extends ManagementError {
  const ManagementAuthenticationError(super.code, {super.status, super.requestId, super.retryAfter, super.details})
}
```

- `ManagementAuthenticationError` constructor at line 27

## ManagementConflictError

Class from `lib/src/management/errors.dart:39`.

```dart
class ManagementConflictError extends ManagementError {
  const ManagementConflictError(super.code, {super.status, super.requestId, super.retryAfter, super.details})
}
```

- `ManagementConflictError` constructor at line 41

## ManagementError

Class from `lib/src/management/errors.dart:2`.

```dart
class ManagementError implements Exception {
  const ManagementError(this.code, {this.status, this.requestId, this.retryAfter, this.details})
  final String code
  final int? status
  final String? requestId
  final String? retryAfter
  final Object? details
  String toString()
}
```

- `ManagementError` constructor at line 4
- `code` field at line 8
- `status` field at line 11
- `requestId` field at line 15
- `retryAfter` field at line 15
- `details` field at line 18
- `toString` method at line 20

## ManagementNotModifiedError

Class from `lib/src/management/errors.dart:60`.

```dart
class ManagementNotModifiedError extends ManagementError {
  const ManagementNotModifiedError(super.code, {super.status, super.requestId, super.retryAfter, super.details})
}
```

- `ManagementNotModifiedError` constructor at line 62

## ManagementPermissionError

Class from `lib/src/management/errors.dart:32`.

```dart
class ManagementPermissionError extends ManagementError {
  const ManagementPermissionError(super.code, {super.status, super.requestId, super.retryAfter, super.details})
}
```

- `ManagementPermissionError` constructor at line 34

## ManagementRateLimitError

Class from `lib/src/management/errors.dart:53`.

```dart
class ManagementRateLimitError extends ManagementError {
  const ManagementRateLimitError(super.code, {super.status, super.requestId, super.retryAfter, super.details})
}
```

- `ManagementRateLimitError` constructor at line 55

## ManagementUnavailableError

Class from `lib/src/management/errors.dart:67`.

```dart
class ManagementUnavailableError extends ManagementError {
  const ManagementUnavailableError(super.code, {super.status, super.requestId, super.retryAfter, super.details})
}
```

- `ManagementUnavailableError` constructor at line 69

## ManagementValidationError

Class from `lib/src/management/errors.dart:46`.

```dart
class ManagementValidationError extends ManagementError {
  const ManagementValidationError(super.code, {super.status, super.requestId, super.retryAfter, super.details})
}
```

- `ManagementValidationError` constructor at line 48

## managementFailure

Function from `lib/src/management/errors.dart:74`.

```dart
ManagementError managementFailure(
    String code, int status, String? requestId, String? retryAfter,
    [Object? details])
```
