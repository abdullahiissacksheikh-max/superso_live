/// Minimal injected wire interface. Real transport refuses redirects.
class ManagementHttpRequest {
  /// Creates this typed control-plane value or project-bound module.
  const ManagementHttpRequest(
      {required this.method,
      required this.uri,
      required this.headers,
      required this.timeout,
      this.body});

  /// Canonical HTTP request method.
  final String method;

  /// Bound management origin and path.
  final Uri uri;

  /// Explicit wire headers; credentials must never be logged.
  final Map<String, String> headers;

  /// Wire JSON body; may contain bootstrap secrets and must never be logged.
  final String? body;

  /// Maximum duration of the wire request.
  final Duration timeout;
}

/// Typed control-plane http response.
class ManagementHttpResponse {
  /// Creates this typed control-plane value or project-bound module.
  const ManagementHttpResponse(
      {required this.status,
      required this.body,
      this.headers = const {},
      this.redirected = false});

  /// Transport or Core outcome; request acceptance is not operation completion.
  final int status;

  /// Wire JSON body; may contain bootstrap secrets and must never be logged.
  final String body;

  /// Explicit wire headers; credentials must never be logged.
  final Map<String, String> headers;

  /// Whether an injected sender followed a redirect; true is rejected.
  final bool redirected;
}

/// Typed control-plane sender.
typedef ManagementSender = Future<ManagementHttpResponse> Function(
    ManagementHttpRequest request);
