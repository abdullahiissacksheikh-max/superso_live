# auth_module

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## AuthModule

Class from `lib/src/auth/auth_module.dart:75`.

```dart
class AuthModule implements SdkModule, Disposable {
  AuthModule(this.client)
  final SupersoHttpClient client
  final ProfileModule profile
  final PasswordModule password
  final EmailModule email
  final PhoneModule phone
  late final GoogleAuthModule google = GoogleAuthModule(client, onSession: (session) => _emitSignedIn(session.user))
  late final FacebookAuthModule facebook = FacebookAuthModule(client, onSession: (session) => _emitSignedIn(session.user))
  final UserModule users
  final DeviceModule devices
  final TokensModule tokens
  Stream<AuthState> get authStateChanges
  AuthState get currentState
  Future<ApiResponse<AuthSession>> register({ required String email, required String password, String? name, Map<String, dynamic>? metadata, RegisterOptions? options, })
  Future<ApiResponse<AuthSession>> login({ required String email, required String password, LoginOptions? options, })
  Future<ApiResponse<void>> logout([String? refreshToken])
  Future<ApiResponse<AuthTokens>> refresh([String? refreshToken])
  Future<ApiResponse<AuthUser>> me()
  Future<ApiResponse<void>> deleteAccount()
  void restoreSession({required String accessToken, String? refreshToken})
  Future<void> dispose()
}
```

- `AuthModule` constructor at line 77
- `client` field at line 88
- `profile` field at line 91
- `password` field at line 94
- `email` field at line 97
- `phone` field at line 100
- `google` field at line 103
- `facebook` field at line 107
- `users` field at line 111
- `devices` field at line 114
- `tokens` field at line 117
- `authStateChanges` getter at line 138
- `currentState` getter at line 141
- `register` method at line 147
- `login` method at line 166
- `logout` method at line 181
- `refresh` method at line 190
- `me` method at line 194
- `deleteAccount` method at line 201
- `restoreSession` method at line 218
- `dispose` method at line 234

## AuthState

Class from `lib/src/auth/auth_module.dart:33`.

```dart
class AuthState {
  const AuthState({required this.isSignedIn, this.user})
  static const AuthState signedOut = AuthState(isSignedIn: false)
  final bool isSignedIn
  final AuthUser? user
  String toString()
}
```

- `AuthState` constructor at line 35
- `signedOut` field at line 38
- `isSignedIn` field at line 41
- `user` field at line 48
- `toString` method at line 51
