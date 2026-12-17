/// Safe failure metadata, excluding credentials and upstream request bodies.
class ManagementError implements Exception {
  /// Creates this typed control-plane value or project-bound module.
  const ManagementError(this.code,
      {this.status, this.requestId, this.retryAfter, this.details});

  /// Stable control-plane error code.
  final String code;

  /// Transport or Core outcome; request acceptance is not operation completion.
  final int? status;

  /// Canonical ry delay; value used by the control-plane contract.
  /// Server retry delay; does not authorize retrying an uncertain write.
  final String? requestId, retryAfter;

  /// Optional sanitized failure details.
  final Object? details;
  @override
  String toString() =>
      'Superso management error ($code${status == null ? '' : ', $status'}).';
}

/// Typed control-plane authentication error.
class ManagementAuthenticationError extends ManagementError {
  /// Creates this typed control-plane value or project-bound module.
  const ManagementAuthenticationError(super.code,
      {super.status, super.requestId, super.retryAfter, super.details});
}

/// Typed control-plane permission error.
class ManagementPermissionError extends ManagementError {
  /// Creates this typed control-plane value or project-bound module.
  const ManagementPermissionError(super.code,
      {super.status, super.requestId, super.retryAfter, super.details});
}

/// Typed control-plane conflict error.
class ManagementConflictError extends ManagementError {
  /// Creates this typed control-plane value or project-bound module.
  const ManagementConflictError(super.code,
      {super.status, super.requestId, super.retryAfter, super.details});
}

/// Typed control-plane validation error.
class ManagementValidationError extends ManagementError {
  /// Creates this typed control-plane value or project-bound module.
  const ManagementValidationError(super.code,
      {super.status, super.requestId, super.retryAfter, super.details});
}

/// Typed control-plane rate limit error.
class ManagementRateLimitError extends ManagementError {
  /// Creates this typed control-plane value or project-bound module.
  const ManagementRateLimitError(super.code,
      {super.status, super.requestId, super.retryAfter, super.details});
}

/// Typed control-plane not modified error.
class ManagementNotModifiedError extends ManagementError {
  /// Creates this typed control-plane value or project-bound module.
  const ManagementNotModifiedError(super.code,
      {super.status, super.requestId, super.retryAfter, super.details});
}

/// Typed control-plane unavailable error.
class ManagementUnavailableError extends ManagementError {
  /// Creates this typed control-plane value or project-bound module.
  const ManagementUnavailableError(super.code,
      {super.status, super.requestId, super.retryAfter, super.details});
}

/// Maps safe Core failure metadata to a typed management exception.
ManagementError managementFailure(
    String code, int status, String? requestId, String? retryAfter,
    [Object? details]) {
  switch (status) {
    case 401:
      return ManagementAuthenticationError(code,
          status: status,
          requestId: requestId,
          retryAfter: retryAfter,
          details: details);
    case 403:
      return ManagementPermissionError(code,
          status: status,
          requestId: requestId,
          retryAfter: retryAfter,
          details: details);
    case 409:
    case 412:
    case 428:
      return ManagementConflictError(code,
          status: status,
          requestId: requestId,
          retryAfter: retryAfter,
          details: details);
    case 400:
    case 413:
    case 422:
      return ManagementValidationError(code,
          status: status,
          requestId: requestId,
          retryAfter: retryAfter,
          details: details);
    case 429:
      return ManagementRateLimitError(code,
          status: status,
          requestId: requestId,
          retryAfter: retryAfter,
          details: details);
    case 304:
      return ManagementNotModifiedError(code,
          status: status,
          requestId: requestId,
          retryAfter: retryAfter,
          details: details);
    default:
      return ManagementUnavailableError(code,
          status: status,
          requestId: requestId,
          retryAfter: retryAfter,
          details: details);
  }
}
