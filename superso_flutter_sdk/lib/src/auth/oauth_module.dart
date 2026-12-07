/// OAuth helpers (Google, Facebook).
///
/// Dart port of `supersosdk/src/auth/google.ts` and `facebook.ts`, merged into
/// one file because the two classes differ only by their endpoint path.
library;

import 'dart:convert';
import 'dart:math';

import '../client/superso_http_client.dart';
import '../types/common.dart';
import 'auth_decoders.dart';
import 'auth_types.dart';
import 'session_capture.dart';

/// Result of [OAuthModule.start].
class OAuthStartResult {
  /// Creates a start result.
  const OAuthStartResult(
      {required this.authorizationUrl, required this.expiresIn});

  /// Decodes the `data` payload of `POST /auth/{provider}/start`.
  factory OAuthStartResult.fromJson(Map<String, dynamic> json) =>
      OAuthStartResult(
        authorizationUrl: json['authorization_url'] as String? ?? '',
        expiresIn: (json['expires_in'] as num?)?.toInt() ?? 0,
      );

  /// Open this in the user's browser.
  final String authorizationUrl;

  /// Lifetime of the started flow, in seconds.
  final int expiresIn;
}

/// PKCE helpers that need no extra dependency.
///
/// The SDK has no SHA-256 implementation of its own, so the application hashes
/// the verifier, for example with `package:crypto`:
///
/// ```dart
/// final verifier = Pkce.generateCodeVerifier();
/// final challenge = Pkce.codeChallenge(
///     sha256.convert(ascii.encode(verifier)).bytes);
/// ```
abstract final class Pkce {
  /// A random 43-character verifier from a cryptographically secure source.
  static String generateCodeVerifier() {
    final random = Random.secure();
    return _base64Url(List<int>.generate(32, (_) => random.nextInt(256)));
  }

  /// The S256 challenge for the 32-byte SHA-256 digest of a verifier.
  static String codeChallenge(List<int> sha256Digest) {
    if (sha256Digest.length != 32) {
      throw ArgumentError.value(sha256Digest.length, 'sha256Digest.length',
          'A SHA-256 digest is 32 bytes.');
    }
    return _base64Url(sha256Digest);
  }

  static String _base64Url(List<int> bytes) =>
      base64Url.encode(bytes).replaceAll('=', '');
}

/// Base for the provider OAuth helpers.
///
/// Flow: [start] with a PKCE challenge, open
/// [OAuthStartResult.authorizationUrl], receive
/// `redirect_uri?code=...&provider=...` (or `?error=<code>`) on a deep link,
/// then [complete] with the code and the verifier.
///
/// The SDK deliberately does not bundle a browser/deep-link dependency —
/// `url_launcher` and `app_links` are application choices.
abstract class OAuthModule {
  /// Creates an OAuth helper bound to [client] for [providerPath].
  ///
  /// [onSession] is called after [complete] stores a session.
  const OAuthModule(this._client, this.providerPath,
      {void Function(AuthSession session)? onSession})
      : _onSession = onSession;

  final SupersoHttpClient _client;
  final void Function(AuthSession session)? _onSession;

  /// The provider's API path, e.g. `/auth/google`.
  final String providerPath;

  /// `POST /auth/{provider}/start`. Never retried automatically.
  Future<ApiResponse<OAuthStartResult>> start({
    required String redirectUri,
    required String codeChallenge,
  }) {
    return _client.post<OAuthStartResult>(
      '$providerPath/start',
      body: <String, dynamic>{
        'redirect_uri': redirectUri,
        'code_challenge': codeChallenge,
      },
      options: const RequestOptions(disableRetry: true),
      decoder: (data) => OAuthStartResult.fromJson(
          data as Map<String, dynamic>? ?? const <String, dynamic>{}),
    );
  }

  /// `POST /auth/{provider}/complete`. Stores the returned tokens like
  /// password login. The code is single-use; never retried automatically.
  Future<ApiResponse<AuthSession>> complete({
    required String code,
    required String codeVerifier,
  }) async {
    final response = await withSessionCapture(
      _client,
      _client.post<AuthSession>(
        '$providerPath/complete',
        body: <String, dynamic>{'code': code, 'code_verifier': codeVerifier},
        options: const RequestOptions(disableRetry: true),
        decoder: decodeAuthSession,
      ),
      sessionTokens,
    );
    _onSession?.call(response.data);
    return response;
  }

  /// The old browser URL for this provider.
  @Deprecated('Cannot work: a browser cannot send x-api-key. '
      'Use start() and complete().')
  String signInUrl() => _client.resolveUrl(providerPath);
}

/// Implements §7 Google OAuth from `docs/auth.md`.
///
/// Exposed at `superso.auth.google`.
class GoogleAuthModule extends OAuthModule {
  /// Creates the Google OAuth helper.
  const GoogleAuthModule(SupersoHttpClient client,
      {void Function(AuthSession session)? onSession})
      : super(client, '/auth/google', onSession: onSession);
}

/// Implements §8 Facebook OAuth from `docs/auth.md`.
///
/// Exposed at `superso.auth.facebook`.
class FacebookAuthModule extends OAuthModule {
  /// Creates the Facebook OAuth helper.
  const FacebookAuthModule(SupersoHttpClient client,
      {void Function(AuthSession session)? onSession})
      : super(client, '/auth/facebook', onSession: onSession);
}
