import 'dart:convert';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';
import '../lib/oauth.dart';

void main() {
  test('both providers start/complete, PKCE, token capture and auth events',
      () async {
    final requests = <http.Request>[];
    final mock = MockClient((request) async {
      requests.add(request);
      return http.Response(
          jsonEncode({
            'success': true,
            'message': '',
            'data': request.url.path.endsWith('/start')
                ? {
                    'authorization_url':
                        'https://provider.example.invalid/authorize',
                    'expires_in': 300
                  }
                : {
                    'user': {
                      'id': 'fixture',
                      'provider': 'google',
                      'role': 'label',
                      'metadata': {'plan': 'trial'}
                    },
                    'access_token': 'fixture-access',
                    'refresh_token': 'fixture-refresh',
                    'expires_in': 3600
                  }
          }),
          200);
    });
    final config = SupersoConfig(
        baseUrl: 'https://api.example.invalid/v1',
        apiKey: 'fixture-public-key');
    final sdk = Superso(
        baseUrl: config.baseUrl,
        httpClient: SupersoHttpClient(config, httpClient: mock));
    addTearDown(sdk.dispose);
    final events = <AuthState>[];
    final sub = sdk.auth.authStateChanges.listen(events.add);
    addTearDown(sub.cancel);
    for (final provider in [sdk.auth.google, sdk.auth.facebook]) {
      final flow = await beginOAuth(provider, 'fixture-app://auth/callback');
      expect(flow.verifier.length, 43);
      expect(flow.verifier, matches(RegExp(r'^[A-Za-z0-9_-]{43}$')));
      expect(flow.start.expiresIn, 300);
      final body = jsonDecode(requests.last.body) as Map<String, dynamic>;
      expect(body['redirect_uri'], 'fixture-app://auth/callback');
      expect((body['code_challenge'] as String).length, 43);
      final session =
          await finishOAuth(provider, 'single-use-fixture', flow.verifier);
      expect(session.user.role, 'label');
      expect(session.user.metadata, {'plan': 'trial'});
      expect(jsonDecode(requests.last.body),
          {'code': 'single-use-fixture', 'code_verifier': flow.verifier});
      expect(sdk.getAccessToken(), 'fixture-access');
    }
    await Future<void>.delayed(Duration.zero);
    expect(events.length, 2);
    expect(requests.map((r) => r.url.path).toList(), [
      '/v1/auth/google/start',
      '/v1/auth/google/complete',
      '/v1/auth/facebook/start',
      '/v1/auth/facebook/complete'
    ]);
    expect(
        requests.every((r) =>
            r.method == 'POST' &&
            r.headers['x-api-key'] == 'fixture-public-key'),
        isTrue);
    expect(() => Pkce.codeChallenge([1]), throwsArgumentError);
    expect(Pkce.codeChallenge(List<int>.filled(32, 0)),
        'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA');
  });

  test('OAuth suppresses configured POST retries and exposes structured errors',
      () async {
    var attempts = 0;
    final mock = MockClient((request) async {
      attempts++;
      return http.Response(
          jsonEncode(
              {'message': 'wait', 'error': 'cooldown', 'retry_after': 7}),
          429);
    });
    final config = SupersoConfig(
        baseUrl: 'https://api.example.invalid/v1',
        retryPolicy:
            const RetryPolicy(maxAttempts: 3, retryableMethods: {'POST'}));
    final sdk = Superso(
        baseUrl: config.baseUrl,
        httpClient: SupersoHttpClient(config, httpClient: mock));
    addTearDown(sdk.dispose);
    for (final provider in [sdk.auth.google, sdk.auth.facebook]) {
      await expectLater(
          provider.start(
              redirectUri: 'fixture://callback', codeChallenge: 'fixture'),
          throwsA(isA<RateLimitError>()
              .having((e) => e.backendCode, 'code', 'cooldown')
              .having((e) => e.retryAfterSeconds, 'delay', 7)));
      await expectLater(
          provider.complete(code: 'fixture', codeVerifier: 'fixture'),
          throwsA(isA<RateLimitError>()));
    }
    expect(attempts, 4);
    expect(
        const SupersoError(message: 'fixture', details: {'retry_after': -1})
            .retryAfterSeconds,
        isNull);
    expect(
        const SupersoError(message: 'fixture', details: {'error': 7})
            .backendCode,
        isNull);
  });

  test('metadata requests and phone-only email change omit absent password',
      () async {
    final bodies = <Map<String, dynamic>>[];
    final mock = MockClient((request) async {
      bodies.add(jsonDecode(request.body) as Map<String, dynamic>);
      return http.Response(
          jsonEncode({
            'success': true,
            'message': '',
            'data': request.url.path.endsWith('/profile')
                ? {
                    'id': 'fixture',
                    'metadata': {'x': 1}
                  }
                : {
                    'user': {'id': 'fixture', 'provider': 'email'},
                    'access_token': 'fixture'
                  }
          }),
          200);
    });
    final config = SupersoConfig(baseUrl: 'https://api.example.invalid/v1');
    final sdk = Superso(
        baseUrl: config.baseUrl,
        httpClient: SupersoHttpClient(config, httpClient: mock));
    addTearDown(sdk.dispose);
    await sdk.auth.register(
        email: 'fixture@example.invalid',
        password: 'fixture',
        metadata: {'x': 1});
    await sdk.auth.email.register(
        email: 'fixture@example.invalid',
        password: 'fixture',
        metadata: {'x': 1});
    await sdk.auth.phone
        .login(phone: '+12025550101', code: '001234', metadata: {'x': 1});
    final profile = await sdk.auth.profile
        .update(const UpdateProfileRequest(metadata: {'x': 1}));
    expect(profile.data.metadata, {'x': 1});
    await sdk.auth.email.change(newEmail: 'new@example.invalid');
    expect(bodies.take(4).every((b) => b['metadata'].toString() == '{x: 1}'),
        isTrue);
    expect(bodies.last, {'new_email': 'new@example.invalid'});
    final user = AuthUser.fromJson({
      'id': 'fixture',
      'provider': 'email',
      'role': 'label',
      'metadata': {'x': 1}
    });
    expect(user.toJson()['role'], 'label');
    expect(user.toJson()['metadata'], {'x': 1});
  });
}
