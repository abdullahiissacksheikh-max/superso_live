# email_module

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## EmailModule

Class from `lib/src/auth/email_module.dart:19`.

```dart
class EmailModule {
  const EmailModule(this._client)
  Future<ApiResponse<AuthSession>> register({ required String email, required String password, String? name, Map<String, dynamic>? metadata, RegisterOptions? options, })
  Future<ApiResponse<AuthSession>> login({ required String email, required String password, LoginOptions? options, })
  Future<ApiResponse<void>> sendVerification(String email)
  Future<ApiResponse<void>> verify({ required String email, required String code, })
  Future<ApiResponse<void>> change({ required String newEmail, String? password, })
  Future<ApiResponse<void>> confirmChange({ required String newEmail, required String code, })
  Future<ApiResponse<void>> sendOtp({ required String email, String? purpose, })
  Future<ApiResponse<void>> verifyOtp({ required String email, required String code, String? purpose, })
}
```

- `EmailModule` constructor at line 21
- `register` method at line 26
- `login` method at line 51
- `sendVerification` method at line 75
- `verify` method at line 86
- `change` method at line 102
- `confirmChange` method at line 118
- `sendOtp` method at line 133
- `verifyOtp` method at line 148
