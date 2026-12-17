/// Shared SDK error hierarchy.
///
/// Every module throws these — and only these — so consumers can rely on a
/// single set of error types regardless of which module (auth, database,
/// storage, realtime, media, notification, payment, ai) raised the error.
///
/// Dart port of `supersosdk/src/errors/SupersoError.ts`. The class names,
/// status mapping, and `code` values are identical to the TypeScript SDK so
/// error-handling logic ports across the two SDKs unchanged.
library;

// Raw backend `error` object per thrown error, so backendCode works without
// changing the shape of [SupersoError.details] (which stays
// `error.details ?? error` for 0.5.x compatibility).
final Expando<Map<String, dynamic>> _errorEnvelopes =
    Expando<Map<String, dynamic>>('supersoErrorEnvelope');

/// SDK-internal: records the backend error envelope on [error].
void attachErrorEnvelope(SupersoError error, Object? json) {
  if (json is Map<String, dynamic>) {
    final envelope = json['error'];
    if (envelope is Map<String, dynamic>) _errorEnvelopes[error] = envelope;
  }
}

/// SDK-internal: carries the backend error envelope of [from] over to [to]
/// when a module re-wraps an error in its own class.
void copyErrorEnvelope(SupersoError from, SupersoError to) {
  final envelope = _errorEnvelopes[from];
  if (envelope != null) _errorEnvelopes[to] = envelope;
}

/// Base class for every error thrown by the SDK.
///
/// Catch this to handle any Superso failure uniformly:
///
/// ```dart
/// try {
///   await superso.auth.login(email: email, password: password);
/// } on SupersoError catch (e) {
///   debugPrint('${e.code}: ${e.message}');
/// }
/// ```
class SupersoError implements Exception {
  /// Creates a Superso error.
  const SupersoError({
    required this.message,
    this.status,
    this.code,
    this.details,
  });

  /// Human-readable description. May be localized — switch on [code] instead.
  final String message;

  /// HTTP status code, or `null` for transport-level failures.
  final int? status;

  /// Machine-readable error code. This is the stable identifier to branch on.
  final String? code;

  /// Additional structured context supplied by the backend.
  ///
  /// The platform populates this for several error classes — for example the
  /// Database module's document errors and, since backend v0.3.1, API-key
  /// permission rejections (`required_permission` / `granted_permissions`).
  final Object? details;

  /// The backend's own error code (e.g. `INSUFFICIENT_PERMISSIONS`,
  /// `ACCESS_DENIED`) from the response envelope
  /// `{success:false, error:{code, message, retry_after, policy, details}}`.
  /// [code] stays the SDK's generic class code (`PERMISSION_ERROR`, …).
  String? get backendCode {
    final envelope = _errorEnvelopes[this];
    final code = envelope?['code'];
    if (code is String && code.isNotEmpty) return code;
    final value = details;
    if (value is Map) {
      final legacy = value['error'];
      if (legacy is String) return legacy;
    }
    return null;
  }

  /// Server supplied retry delay; auth requests are never retried automatically.
  int? get retryAfterSeconds {
    for (final source in <Object?>[_errorEnvelopes[this], details]) {
      if (source is Map) {
        final seconds = source['retry_after'];
        if (seconds is int && seconds >= 0) return seconds;
      }
    }
    return null;
  }

  /// For `INSUFFICIENT_PERMISSIONS`: the API key permission the operation required.
  String? get requiredPermission {
    for (final source in <Object?>[
      _errorEnvelopes[this]?['details'],
      details
    ]) {
      if (source is Map) {
        final value = source['required_permission'];
        if (value is String) return value;
      }
    }
    return null;
  }

  @override
  String toString() {
    final buffer = StringBuffer('$runtimeType: $message');
    if (code != null) buffer.write(' (code: $code)');
    if (status != null) buffer.write(' [HTTP $status]');
    return buffer.toString();
  }
}

/// Request payload failed validation (HTTP 400 / 422).
///
/// [status] is the real HTTP status (400 or 422) so modules that give 422 a
/// specific meaning (Payment: gateway not configured) can still tell them
/// apart; it defaults to 400 for client-side validation failures.
class ValidationError extends SupersoError {
  /// Creates a validation error.
  const ValidationError(String message, [Object? details, int status = 400])
      : super(
          message: message,
          status: status,
          code: 'VALIDATION_ERROR',
          details: details,
        );
}

/// Missing, invalid, or expired credentials (HTTP 401).
class AuthenticationError extends SupersoError {
  /// Creates an authentication error.
  const AuthenticationError([
    String message = 'Authentication failed.',
    Object? details,
  ]) : super(
          message: message,
          status: 401,
          code: 'AUTHENTICATION_ERROR',
          details: details,
        );
}

/// Authenticated but not authorized for this action (HTTP 403).
class PermissionError extends SupersoError {
  /// Creates a permission error.
  const PermissionError([
    String message = 'You do not have permission to perform this action.',
    Object? details,
  ]) : super(
          message: message,
          status: 403,
          code: 'PERMISSION_ERROR',
          details: details,
        );
}

/// Requested resource does not exist (HTTP 404).
class NotFoundError extends SupersoError {
  /// Creates a not-found error.
  const NotFoundError([
    String message = 'The requested resource was not found.',
    Object? details,
  ]) : super(
          message: message,
          status: 404,
          code: 'NOT_FOUND_ERROR',
          details: details,
        );
}

/// Resource already exists, e.g. a duplicate email or phone (HTTP 409).
class ConflictError extends SupersoError {
  /// Creates a conflict error.
  const ConflictError([
    String message = 'This resource already exists.',
    Object? details,
  ]) : super(
          message: message,
          status: 409,
          code: 'CONFLICT_ERROR',
          details: details,
        );
}

/// Too many requests in a given time window (HTTP 429).
class RateLimitError extends SupersoError {
  /// Creates a rate-limit error.
  const RateLimitError([
    String message = 'Too many requests, please try again later.',
    Object? details,
  ]) : super(
          message: message,
          status: 429,
          code: 'RATE_LIMIT_ERROR',
          details: details,
        );
}

/// Request never reached the server (timeout, DNS failure, offline, aborted).
class NetworkError extends SupersoError {
  /// Creates a network error.
  const NetworkError([
    String message = 'A network error occurred while contacting Superso.',
    Object? details,
  ]) : super(message: message, code: 'NETWORK_ERROR', details: details);
}

/// The request was cancelled via a `CancelToken` before it completed.
///
/// This has no TypeScript equivalent by name — the JS SDK surfaces an aborted
/// `fetch` as a [NetworkError]. Dart separates it so callers can distinguish
/// "the user navigated away" from "the network failed", which matters for
/// error reporting and retry logic in a mobile app.
class CancelledError extends SupersoError {
  /// Creates a cancellation error.
  const CancelledError([String message = 'Request cancelled by caller.'])
      : super(message: message, code: 'CANCELLED');
}

/// Superso responded with a server-side failure (HTTP 5xx).
class ServerError extends SupersoError {
  /// Creates a server error.
  const ServerError([
    String message = 'Superso encountered an internal error.',
    int status = 500,
    Object? details,
  ]) : super(
          message: message,
          status: status,
          code: 'SERVER_ERROR',
          details: details,
        );
}

/// Maps an HTTP status code to the appropriate [SupersoError] subclass.
///
/// This is the ONLY place status-to-error mapping happens — it is used
/// exclusively by the shared HTTP client so every module gets identical error
/// handling. Mirrors `errorFromResponse` in the TypeScript SDK exactly.
///
/// [backendCode] (the envelope's `error.code`) refines the class (0.6.0):
/// 403 `POLICY_DENIED` → [PolicyDeniedError], 403 `TRUSTED_KEY_REQUIRED` →
/// [TrustedKeyRequiredError], 401 `MISSING_ACCESS_TOKEN` →
/// [UserTokenRequiredError]. Each is a subclass of
/// the status class, so existing `on PermissionError` /
/// `on AuthenticationError` handlers keep catching them.
SupersoError errorFromResponse(
  int status,
  String message, [
  Object? details,
  String? backendCode,
]) {
  if (status == 400 || status == 422) {
    return ValidationError(message, details, status);
  }
  if (status == 401) {
    if (backendCode == AuthorizationErrorCodes.missingAccessToken) {
      return UserTokenRequiredError(message, details);
    }
    return AuthenticationError(message, details);
  }
  if (status == 403) {
    if (backendCode == AuthorizationErrorCodes.policyDenied) {
      return PolicyDeniedError(message, details);
    }
    if (backendCode == AuthorizationErrorCodes.trustedKeyRequired) {
      return TrustedKeyRequiredError(message, details);
    }
    return PermissionError(message, details);
  }
  if (status == 404) return NotFoundError(message, details);
  if (status == 409) return ConflictError(message, details);
  if (status == 429) return RateLimitError(message, details);
  if (status >= 500) return ServerError(message, status, details);
  return SupersoError(message: message, status: status, details: details);
}

/// SDK-internal: the backend error code of a decoded error body — the
/// envelope's `error.code`, or the legacy string `error` field.
String? backendCodeOf(Object? json) {
  if (json is Map<String, dynamic>) {
    final error = json['error'];
    if (error is Map<String, dynamic>) {
      final code = error['code'];
      if (code is String && code.isNotEmpty) return code;
    } else if (error is String && error.isNotEmpty) {
      return error;
    }
  }
  return null;
}

/// Backend error codes of the authorization layer (backend ARCH-08), read
/// through [SupersoError.backendCode]. [SupersoError.code] stays the SDK's
/// class code (`PERMISSION_ERROR`, …).
abstract final class AuthorizationErrorCodes {
  /// 403: the project's policy (e.g. `users.create`, `notifications.send`,
  /// `storage.write`) denies the signed-in user; see
  /// [PolicyDeniedError.policy]. Raised as [PolicyDeniedError].
  static const policyDenied = 'POLICY_DENIED';

  /// 403: the operation needs a trusted server key (e.g. listing every
  /// user's inbox, server-only payment operations). Raised as
  /// [TrustedKeyRequiredError].
  static const trustedKeyRequired = 'TRUSTED_KEY_REQUIRED';

  /// 401: no access token was sent where a signed-in user is required.
  /// Raised as [UserTokenRequiredError].
  static const missingAccessToken = 'MISSING_ACCESS_TOKEN';

  /// 503: the policy could not be evaluated; the request was refused (fail
  /// closed). A [ServerError]; retry later.
  static const policyUnavailable = 'POLICY_UNAVAILABLE';

  /// 403: a `userId` different from the signed-in user was supplied to the
  /// notification inbox. A [PermissionError].
  static const forbiddenUser = 'FORBIDDEN_USER';

  /// 400: no user is known for an inbox call (no access token and no
  /// `userId` with a trusted server key).
  static const userIdRequired = 'USER_ID_REQUIRED';

  /// 422: a collection used as a role source must deny create/update/delete
  /// to ordinary users (rules `false` or role-only).
  static const roleSourceNotProtected = 'ROLE_SOURCE_NOT_PROTECTED';

  /// 409: the collection is a role source referenced by a rule or policy and
  /// cannot be renamed or deleted.
  static const roleSourceInUse = 'ROLE_SOURCE_IN_USE';

  /// Every code above.
  static const Set<String> all = <String>{
    policyDenied,
    trustedKeyRequired,
    missingAccessToken,
    policyUnavailable,
    forbiddenUser,
    userIdRequired,
    roleSourceNotProtected,
    roleSourceInUse,
  };
}

/// True for an authorization-layer refusal: [PolicyDeniedError],
/// [TrustedKeyRequiredError], [UserTokenRequiredError], or a 503
/// `POLICY_UNAVAILABLE` [ServerError]. Same rule as the JavaScript SDK.
bool isAuthorizationPolicyError(Object? error) =>
    error is PolicyDeniedError ||
    error is TrustedKeyRequiredError ||
    error is UserTokenRequiredError ||
    (error is ServerError &&
        error.status == 503 &&
        error.backendCode == AuthorizationErrorCodes.policyUnavailable);

/// The project's policy denied the signed-in user (HTTP 403 `POLICY_DENIED`).
///
/// A [PermissionError], so `on PermissionError` keeps catching it. [policy]
/// names the denying policy (e.g. `users.create`); the response carries no
/// other data.
class PolicyDeniedError extends PermissionError {
  /// Creates a policy-denied error.
  const PolicyDeniedError([
    super.message = "This operation is not allowed by the project's policy.",
    super.details,
  ]);

  /// The denying policy name from `error.details.policy`, e.g.
  /// `users.create`, or `null` when the server did not send one.
  String? get policy {
    for (final source in <Object?>[
      _errorEnvelopes[this]?['details'],
      details
    ]) {
      if (source is Map) {
        final value = source['policy'];
        if (value is String && value.isNotEmpty) return value;
      }
    }
    return null;
  }
}

/// The operation needs a trusted server key (HTTP 403
/// `TRUSTED_KEY_REQUIRED`). Never ship such a key in an app; call the
/// operation from your server. A [PermissionError].
class TrustedKeyRequiredError extends PermissionError {
  /// Creates a trusted-key-required error.
  const TrustedKeyRequiredError([
    super.message = 'This operation requires a trusted server key.',
    super.details,
  ]);
}

/// A signed-in user's access token is required (HTTP 401
/// `MISSING_ACCESS_TOKEN`). Sign the user in (the
/// SDK then sends the token automatically). An [AuthenticationError].
class UserTokenRequiredError extends AuthenticationError {
  /// Creates a user-token-required error.
  const UserTokenRequiredError([
    super.message = "A signed-in user's access token is required.",
    super.details,
  ]);
}

/// The SDK was configured incorrectly (e.g. an invalid `baseUrl`). Thrown
/// synchronously by the constructor; no request is sent. A [ValidationError]
/// so existing `on ValidationError` handlers keep working.
class ConfigurationError extends ValidationError {
  /// Creates a configuration error.
  const ConfigurationError(super.message);
}

/// The method has no supported public API contract and makes no request
/// (e.g. dashboard-only notification queue statistics).
class UnsupportedOperationError extends SupersoError {
  /// Creates the error.
  const UnsupportedOperationError(String message)
      : super(message: message, code: 'UNSUPPORTED_OPERATION');
}
