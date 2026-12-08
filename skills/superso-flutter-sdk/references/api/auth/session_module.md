# session_module

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## SessionModule

Class from `lib/src/auth/session_module.dart:18`.

```dart
class SessionModule {
  const SessionModule(this._client)
  Future<ApiResponse<AuthSession>> register({ required String email, required String password, String? name, Map<String, dynamic>? metadata, RegisterOptions? options, RequestOptions? requestOptions, })
  Future<ApiResponse<AuthSession>> login({ required String email, required String password, LoginOptions? options, RequestOptions? requestOptions, })
  Future<ApiResponse<void>> logout([String? refreshToken])
  Future<ApiResponse<AuthTokens>> refresh([String? refreshToken])
  Future<ApiResponse<AuthUser>> me({RequestOptions? requestOptions})
  Future<ApiResponse<void>> deleteAccount()
}
```

- `SessionModule` constructor at line 20
- `register` method at line 28
- `login` method at line 55
- `logout` method at line 90
- `refresh` method at line 112
- `me` method at line 134
- `deleteAccount` method at line 145
