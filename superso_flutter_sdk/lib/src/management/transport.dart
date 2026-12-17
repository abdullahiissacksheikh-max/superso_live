import 'dart:convert';
import 'errors.dart';
import 'models.dart';
import 'platform_stub.dart' if (dart.library.io) 'platform_io.dart' as platform;
import 'wire.dart';

/// Validates a UUID without accessing credentials.
String managementUuid(String value) {
  if (!RegExp(
          r'^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$')
      .hasMatch(value)) {
    throw const ManagementValidationError('VALIDATION_FAILED');
  }
  return value;
}

/// Encodes a validated UUID as one route segment.
String managementId(String value) => Uri.encodeComponent(managementUuid(value));

/// Encodes the canonical default or collection UUID scope.
String managementScope(String value) =>
    value == 'default' ? value : managementId(value);
void _finite(Object? value) {
  if (value is num && !value.isFinite) {
    throw const ManagementValidationError('VALIDATION_FAILED');
  }
  if (value is List<Object?>) {
    for (final item in value) {
      _finite(item);
    }
  } else if (value is Map<String, Object?>) {
    for (final item in value.values) {
      _finite(item);
    }
  }
}

Object? _safeDetails(Object? value, List<String> secrets, [int depth = 0]) {
  if (depth > 5) return null;
  if (value is String) {
    return value.length <= 512 &&
            !secrets
                .any((secret) => secret.isNotEmpty && value.contains(secret))
        ? value
        : null;
  }
  if (value == null || value is bool || value is num && value.isFinite) {
    return value;
  }
  if (value is List<Object?>) {
    return value
        .take(100)
        .map((item) => _safeDetails(item, secrets, depth + 1))
        .where((item) => item != null)
        .toList();
  }
  if (value is Map<String, Object?>) {
    final result = <String, Object?>{};
    for (final entry in value.entries.take(100)) {
      if (RegExp(
              r'token|secret|password|credential|authorization|cookie|api.?key|hpp.?key|device.?code|verifier|raw.?body',
              caseSensitive: false)
          .hasMatch(entry.key)) {
        continue;
      }
      final safe = _safeDetails(entry.value, secrets, depth + 1);
      if (safe != null) result[entry.key] = safe;
    }
    return result;
  }
  return null;
}

/// Separate management transport. No app token/key fallback, logging or persistence.
class ManagementTransport {
  /// Creates this typed control-plane value or project-bound module.
  ManagementTransport(
      {required String baseUrl,
      required this.projectId,
      required ManagementCredentialProvider credentialProvider,
      Duration timeout = const Duration(seconds: 30),
      ManagementSender? sender})
      : _credentialProvider = credentialProvider,
        _timeout = timeout,
        _sender = sender ?? platform.sendManagement {
    platform.requireTrustedPlatform();
    managementUuid(projectId);
    final uri = Uri.tryParse(baseUrl);
    if (uri == null ||
        !uri.hasAuthority ||
        uri.host.isEmpty ||
        uri.userInfo.isNotEmpty ||
        uri.hasQuery ||
        uri.hasFragment ||
        !RegExp(r'/v\d+/?$').hasMatch(uri.path) ||
        (uri.scheme != 'https' &&
            !(uri.scheme == 'http' &&
                const ['localhost', '127.0.0.1', '::1'].contains(uri.host))) ||
        timeout <= Duration.zero) {
      throw const ManagementValidationError('VALIDATION_FAILED');
    }
    _base = baseUrl.replaceFirst(RegExp(r'/$'), '');
  }

  /// Selected project identifier; must match the management grant.
  final String projectId;
  late final String _base;
  final ManagementCredentialProvider _credentialProvider;
  final Duration _timeout;
  final ManagementSender _sender;

  /// Sends one project-bound request with no automatic write retries.
  Future<ManagementResult<T>> request<T>(
      String method, String path, T Function(Object?) decode,
      {Object? body,
      ManagementJson? query,
      ManagementReadOptions? options,
      bool auth = true,
      bool global = false}) async {
    platform.requireTrustedPlatform();
    _finite(body);
    if (!path.startsWith('/') || path.contains('://') || path.contains('..')) {
      throw const ManagementValidationError('VALIDATION_FAILED');
    }
    final mutation = method != 'GET' &&
        RegExp(r'^/(database|policies|security/enforcement)(/|$)')
            .hasMatch(path) &&
        !path.endsWith('/validate');
    if (mutation && options is! ManagementMutationOptions) {
      throw const ManagementValidationError('PRECONDITION_REQUIRED');
    }
    final headers = <String, String>{
      'Accept': 'application/json',
      if (body != null) 'Content-Type': 'application/json'
    };
    if (options?.ifNoneMatch != null) {
      headers['If-None-Match'] = options!.ifNoneMatch!;
    }
    if (options is ManagementWorkflowOptions) {
      if (options.ifMatch != null) headers['If-Match'] = options.ifMatch!;
      if (options.idempotencyKey != null) {
        headers['Idempotency-Key'] = managementUuid(options.idempotencyKey!);
      }
    }
    if (options is ManagementMutationOptions) {
      if ((options.ifMatch != null && options.ifNoneMatch != null) ||
          (options.ifMatch == null && options.ifNoneMatch != '*')) {
        throw const ManagementValidationError('PRECONDITION_REQUIRED');
      }
      headers['X-Superso-Plan-ID'] = managementUuid(options.planId);
      headers['X-Superso-Approval-ID'] = managementUuid(options.approvalId);
      headers['Idempotency-Key'] = managementUuid(options.idempotencyKey);
      if (options.ifMatch != null) headers['If-Match'] = options.ifMatch!;
    }
    var token = '';
    if (auth) {
      ManagementCredential credential;
      try {
        credential = await _credentialProvider();
      } catch (_) {
        throw const ManagementAuthenticationError('MANAGEMENT_UNAUTHENTICATED');
      }
      if (credential.projectId != projectId ||
          credential.accessToken.isEmpty ||
          RegExp(r'\s').hasMatch(credential.accessToken)) {
        throw const ManagementAuthenticationError('PROJECT_SCOPE_DENIED');
      }
      if (credential.expiresAt != null &&
          !credential.expiresAt!.isAfter(DateTime.now())) {
        throw const ManagementAuthenticationError('MANAGEMENT_EXPIRED');
      }
      token = credential.accessToken;
      headers['Authorization'] = 'Bearer $token';
    }
    final parameters = <String, String>{};
    query?.forEach((key, value) {
      if (value != null) parameters[key] = value.toString();
    });
    final uri = Uri.parse(
            '$_base/management${global ? '' : '/projects/$projectId'}$path')
        .replace(queryParameters: parameters.isEmpty ? null : parameters);
    ManagementHttpResponse response;
    try {
      response = await _sender(ManagementHttpRequest(
              method: method,
              uri: uri,
              headers: headers,
              body: body == null ? null : jsonEncode(body),
              timeout: _timeout))
          .timeout(_timeout);
    } on ManagementError {
      rethrow;
    } catch (_) {
      throw const ManagementError('TRANSPORT_FAILED');
    }
    if (response.redirected ||
        (response.status >= 300 &&
            response.status < 400 &&
            response.status != 304)) {
      throw const ManagementError('REDIRECT_REFUSED');
    }
    final responseHeaders = response.headers
        .map((key, value) => MapEntry(key.toLowerCase(), value));
    final secrets = <String>[token];
    if (!auth && body is Map<String, Object?>) {
      for (final entry in body.entries) {
        if (RegExp(r'secret|device_code|code_verifier').hasMatch(entry.key) &&
            entry.value is String) {
          secrets.add(entry.value! as String);
        }
      }
    }
    String? meta(String? value) => value != null &&
            !secrets
                .any((secret) => secret.isNotEmpty && value.contains(secret))
        ? value
        : null;
    final requestId = meta(responseHeaders['x-request-id']);
    if (response.status == 304) {
      throw managementFailure('NOT_MODIFIED', 304, requestId, null);
    }
    if (response.status == 204) {
      return ManagementResult(
          data: decode(null), status: 204, requestId: requestId);
    }
    ManagementJson envelope;
    try {
      envelope = Map<String, Object?>.from(
          jsonDecode(response.body) as Map<String, dynamic>);
    } catch (_) {
      throw ManagementError('INVALID_RESPONSE',
          status: response.status, requestId: requestId);
    }
    if (response.status < 200 ||
        response.status >= 300 ||
        envelope['success'] != true) {
      final error = envelope['error'] is Map<String, dynamic>
          ? Map<String, Object?>.from(
              envelope['error']! as Map<String, dynamic>)
          : <String, Object?>{};
      final rawCode = error['code'];
      final code = rawCode is String &&
              RegExp(r'^[A-Z][A-Z0-9_]{0,79}$').hasMatch(rawCode) &&
              !secrets.any(
                  (secret) => secret.isNotEmpty && rawCode.contains(secret))
          ? rawCode
          : 'REQUEST_FAILED';
      throw managementFailure(
          code,
          response.status,
          requestId,
          meta(responseHeaders['retry-after'] ??
              error['retry_after'] as String?),
          _safeDetails(error['details'], secrets));
    }
    try {
      return ManagementResult(
          data: decode(envelope['data']),
          status: response.status,
          etag: meta(responseHeaders['etag']),
          requestId: requestId);
    } on ManagementError {
      rethrow;
    } catch (_) {
      throw ManagementError('INVALID_RESPONSE',
          status: response.status, requestId: requestId);
    }
  }
}

/// Decodes a Core JSON object without revision-number coercion.
ManagementJson managementObject(Object? value) =>
    Map<String, Object?>.from(value! as Map<String, dynamic>);
