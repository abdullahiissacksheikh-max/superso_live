# superso_error

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## AuthenticationError

Class from `lib/src/errors/superso_error.dart:136`.

```dart
class AuthenticationError extends SupersoError {
  const AuthenticationError([ String message = 'Authentication failed.', Object? details, ])
}
```

- `AuthenticationError` constructor at line 138

## AuthorizationErrorCodes

Class from `lib/src/errors/superso_error.dart:302`.

```dart
abstract final class AuthorizationErrorCodes {
  static const policyDenied = 'POLICY_DENIED'
  static const trustedKeyRequired = 'TRUSTED_KEY_REQUIRED'
  static const missingAccessToken = 'MISSING_ACCESS_TOKEN'
  static const policyUnavailable = 'POLICY_UNAVAILABLE'
  static const forbiddenUser = 'FORBIDDEN_USER'
  static const userIdRequired = 'USER_ID_REQUIRED'
  static const roleSourceNotProtected = 'ROLE_SOURCE_NOT_PROTECTED'
  static const roleSourceInUse = 'ROLE_SOURCE_IN_USE'
  static const Set<String> all = <String>{ policyDenied, trustedKeyRequired, missingAccessToken, policyUnavailable, forbiddenUser, userIdRequired, roleSourceNotProtected, roleSourceInUse, }
}
```

- `policyDenied` field at line 306
- `trustedKeyRequired` field at line 311
- `missingAccessToken` field at line 315
- `policyUnavailable` field at line 319
- `forbiddenUser` field at line 323
- `userIdRequired` field at line 327
- `roleSourceNotProtected` field at line 331
- `roleSourceInUse` field at line 335
- `all` field at line 338

## CancelledError

Class from `lib/src/errors/superso_error.dart:220`.

```dart
class CancelledError extends SupersoError {
  const CancelledError([String message = 'Request cancelled by caller.'])
}
```

- `CancelledError` constructor at line 222

## ConfigurationError

Class from `lib/src/errors/superso_error.dart:414`.

```dart
class ConfigurationError extends ValidationError {
  const ConfigurationError(super.message)
}
```

- `ConfigurationError` constructor at line 416

## ConflictError

Class from `lib/src/errors/superso_error.dart:178`.

```dart
class ConflictError extends SupersoError {
  const ConflictError([ String message = 'This resource already exists.', Object? details, ])
}
```

- `ConflictError` constructor at line 180

## NetworkError

Class from `lib/src/errors/superso_error.dart:206`.

```dart
class NetworkError extends SupersoError {
  const NetworkError([ String message = 'A network error occurred while contacting Superso.', Object? details, ])
}
```

- `NetworkError` constructor at line 208

## NotFoundError

Class from `lib/src/errors/superso_error.dart:164`.

```dart
class NotFoundError extends SupersoError {
  const NotFoundError([ String message = 'The requested resource was not found.', Object? details, ])
}
```

- `NotFoundError` constructor at line 166

## PermissionError

Class from `lib/src/errors/superso_error.dart:150`.

```dart
class PermissionError extends SupersoError {
  const PermissionError([ String message = 'You do not have permission to perform this action.', Object? details, ])
}
```

- `PermissionError` constructor at line 152

## PolicyDeniedError

Class from `lib/src/errors/superso_error.dart:366`.

```dart
class PolicyDeniedError extends PermissionError {
  const PolicyDeniedError([ super.message = "This operation is not allowed by the project's policy.", super.details, ])
  String? get policy
}
```

- `PolicyDeniedError` constructor at line 368
- `policy` getter at line 375

## RateLimitError

Class from `lib/src/errors/superso_error.dart:192`.

```dart
class RateLimitError extends SupersoError {
  const RateLimitError([ String message = 'Too many requests, please try again later.', Object? details, ])
}
```

- `RateLimitError` constructor at line 194

## ServerError

Class from `lib/src/errors/superso_error.dart:227`.

```dart
class ServerError extends SupersoError {
  const ServerError([ String message = 'Superso encountered an internal error.', int status = 500, Object? details, ])
}
```

- `ServerError` constructor at line 229

## SupersoError

Class from `lib/src/errors/superso_error.dart:44`.

```dart
class SupersoError implements Exception {
  const SupersoError({ required this.message, this.status, this.code, this.details, })
  final String message
  final int? status
  final String? code
  final Object? details
  String? get backendCode
  int? get retryAfterSeconds
  String? get requiredPermission
  String toString()
}
```

- `SupersoError` constructor at line 46
- `message` field at line 54
- `status` field at line 57
- `code` field at line 60
- `details` field at line 67
- `backendCode` getter at line 73
- `retryAfterSeconds` getter at line 86
- `requiredPermission` getter at line 97
- `toString` method at line 111

## TrustedKeyRequiredError

Class from `lib/src/errors/superso_error.dart:392`.

```dart
class TrustedKeyRequiredError extends PermissionError {
  const TrustedKeyRequiredError([ super.message = 'This operation requires a trusted server key.', super.details, ])
}
```

- `TrustedKeyRequiredError` constructor at line 394

## UnsupportedOperationError

Class from `lib/src/errors/superso_error.dart:421`.

```dart
class UnsupportedOperationError extends SupersoError {
  const UnsupportedOperationError(String message)
}
```

- `UnsupportedOperationError` constructor at line 423

## UserTokenRequiredError

Class from `lib/src/errors/superso_error.dart:403`.

```dart
class UserTokenRequiredError extends AuthenticationError {
  const UserTokenRequiredError([ super.message = "A signed-in user's access token is required.", super.details, ])
}
```

- `UserTokenRequiredError` constructor at line 405

## ValidationError

Class from `lib/src/errors/superso_error.dart:124`.

```dart
class ValidationError extends SupersoError {
  const ValidationError(String message, [Object? details, int status = 400])
}
```

- `ValidationError` constructor at line 126

## attachErrorEnvelope

Function from `lib/src/errors/superso_error.dart:19`.

```dart
void attachErrorEnvelope(SupersoError error, Object? json)
```

## backendCodeOf

Function from `lib/src/errors/superso_error.dart:286`.

```dart
String? backendCodeOf(Object? json)
```

## copyErrorEnvelope

Function from `lib/src/errors/superso_error.dart:28`.

```dart
void copyErrorEnvelope(SupersoError from, SupersoError to)
```

## errorFromResponse

Function from `lib/src/errors/superso_error.dart:253`.

```dart
SupersoError errorFromResponse(
  int status,
  String message, [
  Object? details,
  String? backendCode,
])
```

## isAuthorizationPolicyError

Function from `lib/src/errors/superso_error.dart:353`.

```dart
bool isAuthorizationPolicyError(Object? error)
```
