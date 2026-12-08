# oauth_module

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## FacebookAuthModule

Class from `lib/src/auth/oauth_module.dart:145`.

```dart
class FacebookAuthModule extends OAuthModule {
  const FacebookAuthModule(SupersoHttpClient client, {void Function(AuthSession session)? onSession})
}
```

- `FacebookAuthModule` constructor at line 147

## GoogleAuthModule

Class from `lib/src/auth/oauth_module.dart:135`.

```dart
class GoogleAuthModule extends OAuthModule {
  const GoogleAuthModule(SupersoHttpClient client, {void Function(AuthSession session)? onSession})
}
```

- `GoogleAuthModule` constructor at line 137

## OAuthModule

Class from `lib/src/auth/oauth_module.dart:75`.

```dart
abstract class OAuthModule {
  const OAuthModule(this._client, this.providerPath, {void Function(AuthSession session)? onSession})
  final String providerPath
  Future<ApiResponse<OAuthStartResult>> start({ required String redirectUri, required String codeChallenge, })
  Future<ApiResponse<AuthSession>> complete({ required String code, required String codeVerifier, })
  String signInUrl()
}
```

- `OAuthModule` constructor at line 79
- `providerPath` field at line 87
- `start` method at line 90
- `complete` method at line 108
- `signInUrl` method at line 129

## OAuthStartResult

Class from `lib/src/auth/oauth_module.dart:17`.

```dart
class OAuthStartResult {
  const OAuthStartResult( {required this.authorizationUrl, required this.expiresIn})
  factory OAuthStartResult.fromJson(Map<String, dynamic> json)
  final String authorizationUrl
  final int expiresIn
}
```

- `OAuthStartResult` constructor at line 19
- `OAuthStartResult.fromJson` constructor at line 23
- `authorizationUrl` field at line 30
- `expiresIn` field at line 33

## Pkce

Class from `lib/src/auth/oauth_module.dart:46`.

```dart
abstract final class Pkce {
  static String generateCodeVerifier()
  static String codeChallenge(List<int> sha256Digest)
}
```

- `generateCodeVerifier` method at line 48
- `codeChallenge` method at line 54
