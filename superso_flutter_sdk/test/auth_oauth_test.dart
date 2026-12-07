import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

Superso client(
  Future<http.Response> Function(http.Request) handler, {
  RetryPolicy retryPolicy = RetryPolicy.none,
}) {
  const baseUrl = 'https://api.example.test/v1';
  const apiKey = 'superso_dev_placeholder';
  final config =
      SupersoConfig(baseUrl: baseUrl, apiKey: apiKey, retryPolicy: retryPolicy);
  final superso = Superso(
    baseUrl: baseUrl,
    apiKey: apiKey,
    httpClient: SupersoHttpClient(config, httpClient: MockClient(handler)),
  );
  addTearDown(superso.dispose);
  return superso;
}

http.Response ok(Object data) =>
    http.Response(jsonEncode({'success': true, 'data': data}), 200);

void main() {
  for (final provider in ['google', 'facebook']) {
    OAuthModule module(Superso s) =>
        provider == 'google' ? s.auth.google : s.auth.facebook;

    test('$provider start posts the redirect URI and challenge', () async {
      late http.Request captured;
      final superso = client((request) async {
        captured = request;
        return ok({
          'authorization_url': 'https://provider.test/consent',
          'expires_in': 600
        });
      });
      final res = await module(superso)
          .start(redirectUri: 'app://callback', codeChallenge: 'challenge');
      expect(captured.method, 'POST');
      expect(captured.url.path, '/v1/auth/$provider/start');
      expect(jsonDecode(captured.body),
          {'redirect_uri': 'app://callback', 'code_challenge': 'challenge'});
      expect(res.data.authorizationUrl, 'https://provider.test/consent');
      expect(res.data.expiresIn, 600);
      expect(superso.auth.currentState.isSignedIn, isFalse);
    });

    test('$provider complete captures tokens and emits signed-in', () async {
      late http.Request captured;
      final superso = client((request) async {
        captured = request;
        return ok({
          'user': {'id': 'u1', 'provider': provider},
          'access_token': 'access',
          'refresh_token': 'refresh',
          'token_type': 'Bearer',
          'expires_in': 3600,
        });
      });
      final state = superso.auth.authStateChanges.first;
      await module(superso).complete(code: 'c', codeVerifier: 'v');
      expect(captured.url.path, '/v1/auth/$provider/complete');
      expect(jsonDecode(captured.body), {'code': 'c', 'code_verifier': 'v'});
      expect(superso.auth.tokens.getAccessToken(), 'access');
      expect(superso.auth.tokens.getRefreshToken(), 'refresh');
      expect((await state).user?.id, 'u1');
    });

    test('$provider calls are not retried even if POST is retryable', () async {
      var calls = 0;
      final superso = client(
        (request) async {
          calls++;
          return http.Response(jsonEncode({'success': false}), 503);
        },
        retryPolicy: const RetryPolicy(
          initialBackoff: Duration.zero,
          retryableMethods: {'POST'},
        ),
      );
      await expectLater(
          module(superso)
              .start(redirectUri: 'app://callback', codeChallenge: 'x'),
          throwsA(isA<SupersoError>()));
      await expectLater(module(superso).complete(code: 'c', codeVerifier: 'v'),
          throwsA(isA<SupersoError>()));
      expect(calls, 2);
    });
  }

  test('PKCE helpers produce unpadded base64url', () {
    final verifier = Pkce.generateCodeVerifier();
    expect(verifier, matches(RegExp(r'^[A-Za-z0-9_-]{43}$')));
    expect(Pkce.generateCodeVerifier(), isNot(verifier));
    // RFC 7636 appendix B: digest bytes and the expected challenge.
    expect(
      Pkce.codeChallenge(const [
        19, 211, 30, 150, 26, 26, 216, 236, 47, 22, 177, 12, 76, 152, 46, 8, //
        118, 168, 120, 173, 109, 241, 68, 86, 110, 225, 137, 74, 203, 112, 249,
        195,
      ]),
      'E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM',
    );
    expect(() => Pkce.codeChallenge(const [1]), throwsArgumentError);
  });
}
