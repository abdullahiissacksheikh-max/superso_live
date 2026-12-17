import 'dart:collection';
import 'dart:convert';
import '../client/superso_http_client.dart';
import '../errors/superso_error.dart';
import '../types/common.dart';
import 'functions_types.dart';

String _id(String v) {
  if (!RegExp(
          r'^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$')
      .hasMatch(v)) {
    throw const ValidationError(
        'Functions identifiers and idempotency keys must be UUIDs.');
  }
  return Uri.encodeComponent(v);
}

Map<String, dynamic> _correlated(Object? data, String field, String expected) {
  if (data is! Map<String, dynamic> || data[field] is! String ||
      (data[field] as String).toLowerCase() != expected.toLowerCase()) {
    throw const FormatException('Functions response identity mismatch.');
  }
  return data;
}

Map<String, dynamic> _invocationForFunction(Object? data, String functionId) {
  if (data is! Map<String, dynamic>) {
    throw const FormatException('Invalid Functions invocation.');
  }
  _correlated(data['execution'], 'function_id', functionId);
  return data;
}

void _json(Object? v, [Set<Object>? ancestors, int depth = 0]) {
  if (depth > 32) {
    throw const ValidationError('Function input exceeds JSON depth 32.');
  }
  if (v == null || v is String || v is bool) return;
  if (v is num && v.isFinite && (v > -9007199254740992 && v < 9007199254740992)) {
    return;
  }
  final seen = ancestors ?? HashSet<Object>.identity();
  if (v is! List && v is! Map || !seen.add(v)) {
    throw const ValidationError(
        'Function input must be finite JSON without cycles.');
  }
  if (v is List) {
    for (final e in v) {
      _json(e, seen, depth + 1);
    }
  }
  if (v is Map) {
    for (final e in v.entries) {
      if (e.key is! String) {
        throw const ValidationError('JSON keys must be strings.');
      }
      _json(e.value, seen, depth + 1);
    }
  }
  seen.remove(v);
}

RequestOptions _mutation(String key, RequestOptions? o) {
  _id(key);
  return RequestOptions(headers: {
    for (final e in (o?.headers ?? <String, String>{}).entries)
      if (e.key.toLowerCase() != 'idempotency-key') e.key: e.value,
    'Idempotency-Key': key
  }, cancelToken: o?.cancelToken, timeout: o?.timeout, disableRetry: true);
}

/// Application runtime API. Client cancellation does not stop an admitted execution.
class FunctionsModule {
  /// Uses the platform shared HTTP client and authentication state.
  FunctionsModule(this._client);
  final SupersoHttpClient _client;

  /// Invokes synchronously; may return accepted when the bounded server wait ends.
  /// [decoder] validates the JSON output for the requested application type.
  Future<ApiResponse<InvocationOutcome<T>>> invoke<T>(
      String functionId, Object? input,
      {required String idempotencyKey,
      required T Function(Object?) decoder,
      RequestOptions? options}) {
    final path = '/functions/${_id(functionId)}/invoke';
    _json(input);
    if (utf8.encode(jsonEncode(input)).length > 256 * 1024) {
      throw const ValidationError('Function input exceeds 256 KiB.');
    }
    return _client.post(path,
        body: {'input': input, 'mode': 'sync'},
        options: _mutation(idempotencyKey, options),
        decoder: (d) =>
            InvocationOutcome.fromJson(_invocationForFunction(d, functionId), decoder));
  }

  /// Admits asynchronous execution; no automatic POST retries are performed.
  Future<ApiResponse<AcceptedInvocation<Object?>>> invokeAsync(
      String functionId, Object? input,
      {required String idempotencyKey, RequestOptions? options}) {
    final path = '/functions/${_id(functionId)}/invoke';
    _json(input);
    if (utf8.encode(jsonEncode(input)).length > 256 * 1024) {
      throw const ValidationError('Function input exceeds 256 KiB.');
    }
    return _client.post(path,
        body: {'input': input, 'mode': 'async'},
        options: _mutation(idempotencyKey, options), decoder: (d) {
      final outcome =
          InvocationOutcome.fromJson(_invocationForFunction(d, functionId), (v) => v);
      if (outcome is! AcceptedInvocation<Object?>) {
        throw const FormatException(
            'Expected accepted asynchronous invocation.');
      }
      return outcome;
    });
  }

  /// Reads execution metadata for the current key and application subject.
  Future<ApiResponse<FunctionExecution>> getExecution(String executionId,
          {RequestOptions? options}) =>
      _client.get('/functions/executions/${_id(executionId)}',
          options: options,
          decoder: (d) =>
              FunctionExecution.fromJson(_correlated(d, 'id', executionId)));

  /// Retrieves a terminal result; pending and expired results throw shared errors.
  Future<ApiResponse<FunctionResult<T>>> getResult<T>(String executionId,
          {required T Function(Object?) decoder, RequestOptions? options}) =>
      _client.get('/functions/executions/${_id(executionId)}/result',
          options: options,
          decoder: (d) =>
              FunctionResult.fromJson(_correlated(d, 'execution_id', executionId), decoder));

  /// Requests explicit server cancellation, separately from cancelling a client wait.
  Future<ApiResponse<FunctionExecution>> cancelExecution(String executionId,
      {required String reason,
      required String idempotencyKey,
      RequestOptions? options}) {
    final path = '/functions/executions/${_id(executionId)}/cancel';
    if (reason.runes.length > 200) {
      throw const ValidationError(
          'Cancellation reason must be at most 200 characters.');
    }
    return _client.post(path,
        body: {'reason': reason},
        options: _mutation(idempotencyKey, options),
        decoder: (d) => FunctionExecution.fromJson(_correlated(d, 'id', executionId)));
  }
}
