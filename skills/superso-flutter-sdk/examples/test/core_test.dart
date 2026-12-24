import 'dart:async';
import 'dart:convert';

import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

import '../lib/integration.dart';
import '../lib/sdk_scope.dart';

http.Response envelope(Object? data) =>
    http.Response(jsonEncode({'success': true, 'data': data}), 200);

class ObservedSuperso extends Superso {
  ObservedSuperso({required super.baseUrl, super.httpClient});

  int disposeCalls = 0;

  @override
  Future<void> dispose() {
    disposeCalls++;
    return super.dispose();
  }
}

void main() {
  test('shared auth credentials reach database, logout and disposal', () async {
    final seen = <String>[];
    final transport = MockClient((request) async {
      final path = request.url.path;
      seen.add(path);
      expect(request.headers['x-api-key'], 'fixture-key');
      switch (path) {
        case '/v1/auth/login':
          expect(request.headers['authorization'], isNull);
          return envelope({
            'access_token': 'mock-user',
            'refresh_token': 'mock-refresh',
            'user': {'id': 'person-1', 'email': 'user@example.invalid'},
          });
        case '/v1/database/query':
          expect(request.headers['authorization'], 'Bearer mock-user');
          expect(jsonDecode(request.body), {
            'collection': 'notes',
            'where': [
              {'field': 'published', 'op': '==', 'value': true},
            ],
            'limit': 20,
          });
          return envelope({
            'documents': <Object?>[],
            'total': 0,
            'has_more': false,
          });
        case '/v1/auth/logout':
          expect(request.headers['authorization'], 'Bearer mock-user');
          expect(jsonDecode(request.body), {'refresh_token': 'mock-refresh'});
          return envelope(null);
        default:
          throw StateError('Unexpected mock request $path');
      }
    });
    addTearDown(transport.close);
    final config = SupersoConfig(
      baseUrl: 'https://fixture.invalid/v1/',
      apiKey: 'fixture-key',
      retryPolicy: RetryPolicy.none,
    );
    final sdk = Superso(
      baseUrl: 'https://ignored.invalid',
      httpClient: SupersoHttpClient(config, httpClient: transport),
    );
    expect(identical(config, sdk.config), isTrue);
    final page = await readPublishedNotes(
      sdk,
      email: 'user@example.invalid',
      password: 'fixture-password',
    );
    expect(page.items, isEmpty);
    expect(seen, ['/v1/auth/login', '/v1/database/query', '/v1/auth/logout']);
    expect(sdk.getAccessToken(), isNull);
    expect(sdk.getRefreshToken(), isNull);
    await expectLater(
      sdk.auth.me(),
      throwsA(
        isA<SupersoError>().having((e) => e.code, 'code', 'CLIENT_DISPOSED'),
      ),
    );
  });

  test('rejected login still disposes the owned client', () async {
    final calls = <String>[];
    final raw = MockClient((request) async {
      calls.add(request.url.path);
      return http.Response('{"message":"denied"}', 401);
    });
    addTearDown(raw.close);
    final config = SupersoConfig(baseUrl: 'https://fixture.invalid/v1');
    final sdk = Superso(
      baseUrl: config.baseUrl,
      httpClient: SupersoHttpClient(config, httpClient: raw),
    );
    await expectLater(
      readPublishedNotes(
        sdk,
        email: 'user@example.invalid',
        password: 'fixture-password',
      ),
      throwsA(isA<AuthenticationError>()),
    );
    expect(calls, ['/v1/auth/login']);
    await expectLater(
      sdk.auth.me(),
      throwsA(
        isA<SupersoError>().having((e) => e.code, 'code', 'CLIENT_DISPOSED'),
      ),
    );
  });

  test(
    'shared retries, interceptors, response errors and cancellation',
    () async {
      var attempts = 0;
      var pendingAttempts = 0;
      final pending = Completer<http.Response>();
      final raw = MockClient((request) async {
        expect(request.headers['x-intercepted'], 'true');
        if (request.url.path.endsWith('/pending')) {
          pendingAttempts++;
          return pending.future;
        }
        if (request.url.path.endsWith('/forbidden')) {
          return http.Response('{"error":{"message":"denied"}}', 403);
        }
        attempts++;
        expect(request.url.queryParameters, {'q': 'a / b'});
        if (attempts == 1) return http.Response('{}', 503);
        return envelope({'ignored': true});
      });
      addTearDown(raw.close);
      final config = SupersoConfig(
        baseUrl: 'https://fixture.invalid/v1',
        retryPolicy: const RetryPolicy(initialBackoff: Duration.zero),
      );
      final removeRequest = config.addRequestInterceptor((request) async {
        request.headers['x-intercepted'] = 'true';
        return request;
      });
      final removeResponse = config.addResponseInterceptor((response) async {
        if (response.statusCode == 200) {
          response.body = '{"success":true,"data":4}';
        }
        return response;
      });
      final client = SupersoHttpClient(config, httpClient: raw);
      addTearDown(client.dispose);
      final answer = await client.get<int>(
        '/query',
        options: const RequestOptions(query: {'q': 'a / b', 'absent': null}),
      );
      expect(answer.data, 4);
      expect(attempts, 2);
      final nullable = await client.get<String?>(
        '/query',
        options: const RequestOptions(query: {'q': 'a / b'}),
      );
      expect(nullable.data, isNull);
      await expectLater(
        client.get<void>('/forbidden'),
        throwsA(isA<PermissionError>()),
      );

      final token = CancelToken();
      final cancellation = expectLater(
        client.get<void>(
          '/pending',
          options: RequestOptions(cancelToken: token),
        ),
        throwsA(isA<CancelledError>()),
      );
      await Future<void>.delayed(Duration.zero);
      token.cancel('mock teardown');
      await cancellation;
      pending.complete(envelope(null));
      final alreadyCancelled = CancelToken()
        ..cancel('cancelled before the call');
      await expectLater(
        client.get<void>(
          '/pending',
          options: RequestOptions(cancelToken: alreadyCancelled),
        ),
        throwsA(isA<CancelledError>()),
      );
      await Future<void>.delayed(Duration.zero);
      // 0.8.0: an already-cancelled token throws CancelledError before any
      // request is sent (0.7.0 still dispatched it), so only one attempt.
      expect(pendingAttempts, 1);
      removeRequest();
      removeResponse();
    },
  );

  testWidgets('widget observes auth state and disposes its client', (
    tester,
  ) async {
    final raw = MockClient((_) async => throw StateError('Unexpected network'));
    addTearDown(raw.close);
    final config = SupersoConfig(baseUrl: 'https://fixture.invalid/v1');
    final sdk = ObservedSuperso(
      baseUrl: config.baseUrl,
      httpClient: SupersoHttpClient(config, httpClient: raw),
    );
    await tester.pumpWidget(
      SupersoScope(
        createSdk: () => sdk,
        onDisposeError: (error, stack) =>
            fail('Unexpected dispose error: $error'),
        builder: (context, client, auth) => Text(
          auth.isSignedIn ? 'Signed in' : 'Signed out',
          textDirection: TextDirection.ltr,
        ),
      ),
    );
    expect(find.text('Signed out'), findsOneWidget);
    sdk.auth.restoreSession(accessToken: 'fixture-user');
    await tester.pumpAndSettle();
    expect(find.text('Signed in'), findsOneWidget);
    await tester.pumpWidget(const SizedBox.shrink());
    await tester.pumpAndSettle();
    expect(sdk.disposeCalls, 1);
  });

  test('base URL validation and one versioned client for payments', () async {
    for (final bad in <String>[
      'ftp://fixture.invalid/v1',
      'https://fixture.invalid/v1?x=1',
      'https://fixture.invalid/v1/v1',
      'https://fixture.invalid/a/../v1',
    ]) {
      expect(
        () => SupersoConfig(baseUrl: bad),
        throwsA(isA<ConfigurationError>()),
        reason: bad,
      );
    }
    expect(const ConfigurationError('x'), isA<ValidationError>());
    final config = SupersoConfig(baseUrl: ' https://fixture.invalid/v1/ ');
    expect(config.isVersioned, isTrue);
    expect(config.baseUrl, 'https://fixture.invalid/v1');
    final seen = <Uri>[];
    final sdk = Superso(
      baseUrl: config.baseUrl,
      httpClient: SupersoHttpClient(
        config,
        httpClient: MockClient((request) async {
          seen.add(request.url);
          return envelope(<String, Object?>{
            'gateway': 'waafipay',
            'environment': 'sandbox',
            'active': true,
          });
        }),
      ),
    );
    addTearDown(sdk.dispose);
    await sdk.payment.gateway.get();
    expect(
      seen.single.toString(),
      startsWith('https://fixture.invalid/v1/payment/gateway'),
    );
  });
}
