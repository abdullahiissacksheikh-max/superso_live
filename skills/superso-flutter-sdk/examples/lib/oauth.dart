import 'dart:convert';
import 'package:crypto/crypto.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

/// Keep the verifier app-side until a validated callback completes this flow.
Future<({String verifier, OAuthStartResult start})> beginOAuth(
    OAuthModule provider, String registeredRedirectUri) async {
  final verifier = Pkce.generateCodeVerifier();
  final challenge =
      Pkce.codeChallenge(sha256.convert(ascii.encode(verifier)).bytes);
  final response = await provider.start(
      redirectUri: registeredRedirectUri, codeChallenge: challenge);
  if (!response.success) throw StateError(response.message);
  return (verifier: verifier, start: response.data);
}

/// Invoke only after the app validates callback origin, path and provider.
Future<AuthSession> finishOAuth(
    OAuthModule provider, String code, String savedVerifier) async {
  final response =
      await provider.complete(code: code, codeVerifier: savedVerifier);
  if (!response.success) throw StateError(response.message);
  return response.data;
}
