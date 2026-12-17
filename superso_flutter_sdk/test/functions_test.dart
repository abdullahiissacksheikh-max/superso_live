import 'dart:async';
import 'dart:convert';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

const functionId = '00000000-0000-4000-8000-000000000001';
const executionId = '00000000-0000-4000-8000-000000000002';
const key = '00000000-0000-4000-8000-000000000003';
Map<String, dynamic> execution([String state = 'queued']) => {
      'id': executionId,
      'project_id': functionId,
      'environment': 'development',
      'created_at': '2026-12-11T00:00:00Z',
      'function_id': functionId,
      'deployment_id': functionId,
      'state': state,
      'attempt_count': 0,
      'deadline_at': '2026-12-11T00:01:00Z',
      'cancel_requested': false
    };
({Superso s, List<http.Request> calls}) make(
    Object? Function(http.Request) data,
    {int status = 200,
    int Function(http.Request)? statusForRequest,
    RetryPolicy? retryPolicy}) {
  final calls = <http.Request>[];
  final config = SupersoConfig(
      baseUrl: 'https://api.test/v1',
      apiKey: 'test-key',
      accessToken: 'user-jwt',
      retryPolicy: retryPolicy ?? RetryPolicy.none);
  final s = Superso(
      baseUrl: 'https://api.test/v1',
      httpClient: SupersoHttpClient(config, httpClient: MockClient((r) async {
        calls.add(r);
        final responseStatus = statusForRequest?.call(r) ?? status;
        return http.Response(
            jsonEncode({
              'success': responseStatus < 400,
              'message': 'ok',
              'data': data(r),
              'error': {'code': 'RESULT_EXPIRED', 'message': 'expired'}
            }),
            responseStatus,
            headers: {'content-type': 'application/json'});
      })));
  return (s: s, calls: calls);
}

class _StreamingClient extends http.BaseClient {
  // Closed explicitly by each streaming transport test.
  // ignore: close_sinks
  final controller = StreamController<List<int>>();
  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) async =>
      http.StreamedResponse(controller.stream, 200);
}

void main() {
  test('non-wire aliases are metadata only', () {
    for (final alias in ['timedOut', 'deadLetter']) {
      expect(FunctionExecution.fromJson(execution(alias)).state, FunctionExecutionState.unknown);
      expect(() => FunctionResult.fromJson({
        'execution_id': executionId, 'expires_at': '2026-12-11T00:01:00Z',
        'state': alias, 'error': {'code':'FAILED','message':'failed'}
      }, (v) => v), throwsFormatException);
    }
  });
  test('rejects unsafe wire counts and empty states', () {
    expect(() => FunctionExecution.fromJson({...execution(), 'attempt_count': 9007199254740992}), throwsFormatException);
    expect(() => FunctionExecution.fromJson(execution('')), throwsFormatException);
  });
  test(
      'five runtime methods map to four routes using shared credentials and idempotency',
      () async {
    final h = make((r) => r.url.path.endsWith('/invoke')
        ? {'kind': 'accepted', 'execution': execution()}
        : r.url.path.endsWith('/result')
            ? {
                'execution_id': executionId,
                'state': 'succeeded',
                'output': null,
                'expires_at': '2026-12-12T00:00:00Z'
              }
            : execution(), statusForRequest: (r) =>
              r.url.path.endsWith('/invoke') || r.url.path.endsWith('/cancel') ? 202 : 200);
    addTearDown(h.s.dispose);
    final sync = await h.s.functions.invoke<Object?>(
        functionId, {'name': 'Ada 🌍'},
        idempotencyKey: key, decoder: (v) => v);
    expect(sync.data, isA<AcceptedInvocation<Object?>>());
    await h.s.functions.invokeAsync(functionId, null, idempotencyKey: key);
    await h.s.functions.getExecution(executionId);
    final result =
        await h.s.functions.getResult<Object?>(executionId, decoder: (v) => v);
    expect((result.data as FunctionSuccess<Object?>).output, isNull);
    await h.s.functions
        .cancelExecution(executionId, reason: 'stop', idempotencyKey: key);
    expect(h.calls.map((r) => '${r.method} ${r.url.path}').toList(), [
      'POST /v1/functions/$functionId/invoke',
      'POST /v1/functions/$functionId/invoke',
      'GET /v1/functions/executions/$executionId',
      'GET /v1/functions/executions/$executionId/result',
      'POST /v1/functions/executions/$executionId/cancel'
    ]);
    expect(jsonDecode(h.calls[0].body), {
      'input': {'name': 'Ada 🌍'},
      'mode': 'sync'
    });
    expect(jsonDecode(h.calls[1].body), {'input': null, 'mode': 'async'});
    expect(jsonDecode(h.calls[4].body), {'reason': 'stop'});
    for (final r in h.calls) {
      expect(r.headers['x-api-key'], 'test-key');
      expect(r.headers['Authorization'], 'Bearer user-jwt');
      if (r.method == 'POST') expect(r.headers['Idempotency-Key'], key);
    }
  });
  test('completed business failure is data; decoder only runs on success',
      () async {
    final h = make((_) => {
          'kind': 'completed',
          'execution': execution('failed'),
          'result': {
            'execution_id': executionId,
            'state': 'failed',
            'error': {'code': 'USER_ERROR', 'message': 'failure'},
            'expires_at': '2026-12-12T00:00:00Z'
          }
        });
    addTearDown(h.s.dispose);
    final result = await h.s.functions.invoke<String>(functionId, {},
        idempotencyKey: key,
        decoder: (_) => throw StateError('must not decode failure'));
    expect((result.data as CompletedInvocation<String>).result,
        isA<FunctionFailure<String>>());
  });
  test('unknown execution state and UTC fields remain readable', () {
    final e = FunctionExecution.fromJson(execution('future_state'));
    expect(e.state, FunctionExecutionState.unknown);
    expect(e.createdAt.isUtc, isTrue);
  });
  test(
      'mismatched completed result and missing output reject malformed response',
      () {
    expect(
        () => InvocationOutcome.fromJson({
              'kind': 'completed',
              'execution': execution('failed'),
              'result': {
                'execution_id': functionId,
                'state': 'failed',
                'error': {'code': 'x', 'message': 'x'},
                'expires_at': '2026-12-12T00:00:00Z'
              }
            }, (v) => v),
        throwsFormatException);
    expect(
        () => FunctionResult.fromJson({
              'execution_id': executionId,
              'state': 'succeeded',
              'expires_at': '2026-12-12T00:00:00Z'
            }, (v) => v),
        throwsFormatException);
  });
  test('invalid UUID, unsupported JSON and cycles never send', () {
    final h = make((_) => execution());
    addTearDown(h.s.dispose);
    expect(() => h.s.functions.getExecution('../secrets'),
        throwsA(isA<ValidationError>()));
    expect(
        () => h.s.functions.invokeAsync(functionId, {}, idempotencyKey: 'bad'),
        throwsA(isA<ValidationError>()));
    final cycle = <Object?>[];
    cycle.add(cycle);
    for (final v in [
      double.nan,
      double.infinity,
      9007199254740992,
      9007199254740992.0,
      DateTime.now(),
      {1: 'x'},
      cycle
    ]) {
      expect(
          () => h.s.functions.invokeAsync(functionId, v, idempotencyKey: key),
          throwsA(isA<ValidationError>()));
    }
    expect(h.calls, isEmpty);
  });
  test('expired result retains typed shared error and status', () async {
    final h = make((_) => null, status: 410);
    addTearDown(h.s.dispose);
    await expectLater(
        h.s.functions.getResult<Object?>(executionId, decoder: (v) => v),
        throwsA(isA<SupersoError>()
            .having((e) => e.status, 'status', 410)
            .having((e) => e.backendCode, 'backendCode', 'RESULT_EXPIRED')));
  });
  test('pre-cancelled client request does not issue network call', () async {
    final h = make((_) => execution());
    addTearDown(h.s.dispose);
    final token = CancelToken()..cancel();
    await expectLater(
        h.s.functions.getExecution(executionId,
            options: RequestOptions(cancelToken: token)),
        throwsA(isA<CancelledError>()));
    expect(h.calls, isEmpty);
  });
  test('timeout and cancellation bound streamed response body', () async {
    for (final cancel in [false, true]) {
      final raw = _StreamingClient();
      final client = SupersoHttpClient(
          SupersoConfig(
              baseUrl: 'https://api.test/v1', retryPolicy: RetryPolicy.none),
          httpClient: raw);
      final f = FunctionsModule(client);
      final token = CancelToken();
      final pending = f.getExecution(executionId,
          options: RequestOptions(
              timeout: const Duration(milliseconds: 10), cancelToken: token));
      if (cancel) {
        Timer(const Duration(milliseconds: 1), () => token.cancel());
      }
      await expectLater(pending,
          throwsA(cancel ? isA<CancelledError>() : isA<NetworkError>()));
      await raw.controller.close();
      client.dispose();
    }
  });
  test('Functions mutations disable even custom automatic POST retry policy',
      () async {
    final h = make((_) => null,
        status: 503,
        retryPolicy: const RetryPolicy(
            maxAttempts: 3,
            initialBackoff: Duration.zero,
            retryableMethods: {'POST'}));
    addTearDown(h.s.dispose);
    await expectLater(
        h.s.functions.invokeAsync(functionId, null, idempotencyKey: key),
        throwsA(isA<ServerError>()));
    expect(h.calls, hasLength(1));
    await expectLater(
        h.s.functions
            .cancelExecution(executionId, reason: 'stop', idempotencyKey: key),
        throwsA(isA<ServerError>()));
    expect(h.calls, hasLength(2));
    expect(h.calls.map((r) => r.headers['Idempotency-Key']), everyElement(key));
  });

  test('SP01 returned execution metadata validates UUID environment and attempts', () {
    for (final field in ['id', 'project_id', 'function_id', 'deployment_id']) {
      expect(() => FunctionExecution.fromJson({...execution(), field: 'not-a-uuid'}), throwsFormatException);
    }
    for (final environment in ['', 'staging', 'Development', null]) {
      expect(() => FunctionExecution.fromJson({...execution(), 'environment': environment}), throwsFormatException);
    }
    for (final count in [-1, 0.5, '1', null]) {
      expect(() => FunctionExecution.fromJson({...execution(), 'attempt_count': count}), throwsFormatException);
    }
    final future = FunctionExecution.fromJson({...execution('future_state'), 'environment': 'production', 'attempt_count': 2});
    expect(future.state, FunctionExecutionState.unknown);
    expect(future.rawState, 'future_state');
    expect(future.attemptCount, 2);
  });

  test('SP01 invoke and async correlate requested function before decoding', () async {
    var decoded = 0;
    final h = make((_) => {'kind': 'completed', 'execution': {...execution('succeeded'), 'function_id': key}, 'result': {'execution_id': executionId, 'state': 'succeeded', 'output': 1, 'expires_at': '2026-12-12T00:00:00Z'}});
    addTearDown(h.s.dispose);
    await expectLater(h.s.functions.invoke<int>(functionId, null, idempotencyKey: key, decoder: (_) {decoded++; return 1;}), throwsA(anyOf(isA<FormatException>(), isA<SupersoError>())));
    expect(decoded, 0);
    final a = make((_) => {'kind': 'accepted', 'execution': {...execution(), 'function_id': key}}, status: 202);
    addTearDown(a.s.dispose);
    await expectLater(a.s.functions.invokeAsync(functionId, null, idempotencyKey: key), throwsA(anyOf(isA<FormatException>(), isA<SupersoError>())));
  });

  test('SP01 get and cancel correlate requested execution', () async {
    final h = make((_) => {...execution(), 'id': key}, statusForRequest: (r) => r.url.path.endsWith('/cancel') ? 202 : 200);
    addTearDown(h.s.dispose);
    await expectLater(h.s.functions.getExecution(executionId), throwsA(anyOf(isA<FormatException>(), isA<SupersoError>())));
    await expectLater(h.s.functions.cancelExecution(executionId, reason: 'stop', idempotencyKey: key), throwsA(anyOf(isA<FormatException>(), isA<SupersoError>())));
  });

  test('SP01 result identities and completed state reject before user decoder', () async {
    var decoded = 0;
    final raw = {'execution_id': key, 'state': 'succeeded', 'output': null, 'expires_at': '2026-12-12T00:00:00Z'};
    final h = make((_) => raw);
    addTearDown(h.s.dispose);
    await expectLater(h.s.functions.getResult<Object?>(executionId, decoder: (v) {decoded++; return v;}), throwsA(anyOf(isA<FormatException>(), isA<SupersoError>())));
    for (final result in [raw, {...raw, 'execution_id': executionId}]) {
      expect(() => InvocationOutcome.fromJson({'kind': 'completed', 'execution': execution('failed'), 'result': result}, (v) {decoded++; return v;}), throwsFormatException);
    }
    expect(() => FunctionResult.fromJson({...raw, 'execution_id': 'bad'}, (v) {decoded++; return v;}), throwsFormatException);
    expect(decoded, 0);
  });

  test('SP01 UUID correlation accepts case-only differences', () async {
    const lower = 'abcdefab-cdef-abcd-efab-cdefabcdefab';
    final h = make((r) => r.url.path.endsWith('/invoke')
      ? {'kind': 'completed', 'execution': {...execution('succeeded'), 'id': lower.toUpperCase(), 'function_id': lower.toUpperCase()}, 'result': {'execution_id': lower, 'state': 'succeeded', 'output': null, 'expires_at': '2026-12-12T00:00:00Z'}}
      : r.url.path.endsWith('/result') ? {'execution_id': lower.toUpperCase(), 'state': 'succeeded', 'output': null, 'expires_at': '2026-12-12T00:00:00Z'} : {...execution(), 'id': lower.toUpperCase()},
      statusForRequest: (r) => r.url.path.endsWith('/cancel') ? 202 : 200);
    addTearDown(h.s.dispose);
    expect((await h.s.functions.invoke<Object?>(lower, null, idempotencyKey: key, decoder: (v) => v)).data, isA<CompletedInvocation<Object?>>());
    expect((await h.s.functions.getExecution(lower)).data.id, lower.toUpperCase());
    expect((await h.s.functions.getResult<Object?>(lower, decoder: (v) => v)).data, isA<FunctionSuccess<Object?>>());
    await h.s.functions.cancelExecution(lower, reason: 'stop', idempotencyKey: key);
  });

  test('SP01 exact Functions statuses deny before application decoding', () async {
    for (final kind in ['accepted', 'completed', 'execution', 'result', 'cancel']) {
      final goodStatus = kind == 'accepted' || kind == 'cancel' ? 202 : 200;
      for (final status in [200, 201, 202, 204, 206]) {
        if (status == goodStatus) continue;
        var decoded = 0;
        final h = make((_) => kind == 'accepted' ? {'kind': 'accepted', 'execution': execution()}
          : kind == 'completed' ? {'kind': 'completed', 'execution': execution('succeeded'), 'result': {'execution_id': executionId, 'state': 'succeeded', 'output': 1, 'expires_at': '2026-12-12T00:00:00Z'}}
          : kind == 'result' ? {'execution_id': executionId, 'state': 'succeeded', 'output': 1, 'expires_at': '2026-12-12T00:00:00Z'} : execution(), status: status);
        addTearDown(h.s.dispose);
        final Future<Object?> pending;
        if (kind == 'accepted') { pending = h.s.functions.invokeAsync(functionId, null, idempotencyKey: key); }
        else if (kind == 'completed') { pending = h.s.functions.invoke<int>(functionId, null, idempotencyKey: key, decoder: (_) {decoded++; return 1;}); }
        else if (kind == 'result') { pending = h.s.functions.getResult<int>(executionId, decoder: (_) {decoded++; return 1;}); }
        else if (kind == 'cancel') { pending = h.s.functions.cancelExecution(executionId, reason: 'stop', idempotencyKey: key); }
        else { pending = h.s.functions.getExecution(executionId); }
        await expectLater(pending, throwsA(anyOf(isA<FormatException>(), isA<SupersoError>())));
        expect(decoded, 0);
      }
    }
  });

  test('SP01 requires true envelope while unrelated shared transport stays compatible', () async {
    for (final success in [false, null, 1, 'true']) {
      var decoded = 0;
      final client = SupersoHttpClient(SupersoConfig(baseUrl: 'https://api.test/v1', retryPolicy: RetryPolicy.none), httpClient: MockClient((_) async => http.Response(jsonEncode({'success': success, 'message': 'ok', 'data': {'execution_id': executionId, 'state': 'succeeded', 'output': 1, 'expires_at': '2026-12-12T00:00:00Z'}}), 200)));
      addTearDown(client.dispose);
      await expectLater(FunctionsModule(client).getResult<int>(executionId, decoder: (_) {decoded++; return 1;}), throwsA(anyOf(isA<FormatException>(), isA<SupersoError>())));
      expect(decoded, 0);
    }
    final client = SupersoHttpClient(SupersoConfig(baseUrl: 'https://api.test/v1', retryPolicy: RetryPolicy.none), httpClient: MockClient((_) async => http.Response(jsonEncode({'success': false, 'data': 42}), 201)));
    addTearDown(client.dispose);
    final response = await client.get<int>('/unrelated', decoder: (v) => v as int);
    expect(response.success, isFalse);
    expect(response.data, 42);
  });

  test('SP01 requires string message before decoding and permits extra fields', () async {
    for (final message in [null, 1, true, 'ok']) {
      var decoded = 0;
      final client = SupersoHttpClient(SupersoConfig(baseUrl: 'https://api.test/v1', retryPolicy: RetryPolicy.none), httpClient: MockClient((_) async => http.Response(jsonEncode({'success': true, 'message': message, 'future_field': <String, dynamic>{}, 'data': {'execution_id': executionId, 'state': 'succeeded', 'output': null, 'expires_at': '2026-12-12T00:00:00Z'}}), 200)));
      addTearDown(client.dispose);
      final pending = FunctionsModule(client).getResult<Object?>(executionId, decoder: (v) {decoded++; return v;});
      if (message is String) { expect((await pending).data, isA<FunctionSuccess<Object?>>()); expect(decoded, 1); }
      else { await expectLater(pending, throwsA(isA<SupersoError>().having((e) => e.code, 'code', 'DECODE_ERROR'))); expect(decoded, 0); }
    }
  });

  test('SP01 rejects normalized invalid dates and empty failure codes', () {
    for (final date in ['2026-02-31T00:00:00Z', '2026-12-11', '2026-12-11T24:00:00Z', '2026-12-11T00:00:00+99:00']) {
      expect(() => FunctionExecution.fromJson({...execution(), 'created_at': date}), throwsFormatException);
      expect(() => FunctionResult.fromJson({'execution_id': executionId, 'state': 'succeeded', 'output': null, 'expires_at': date}, (v) => v), throwsFormatException);
    }
    final valid = FunctionExecution.fromJson({...execution(), 'created_at': '2024-02-29T01:00:00+01:00'});
    expect(valid.createdAt, DateTime.utc(2024, 2, 29));
    for (final code in ['', '   ', null]) {
      expect(() => FunctionResult.fromJson({'execution_id': executionId, 'state': 'failed', 'error': {'code': code, 'message': 'failed'}, 'expires_at': '2026-12-12T00:00:00Z'}, (v) => v), throwsFormatException);
    }
  });
}
