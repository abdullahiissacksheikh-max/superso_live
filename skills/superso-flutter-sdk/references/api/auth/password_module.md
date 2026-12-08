# password_module

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## PasswordModule

Class from `lib/src/auth/password_module.dart:15`.

```dart
class PasswordModule {
  const PasswordModule(this._client)
  Future<ApiResponse<void>> forgot( String email, { ForgotPasswordOptions? options, })
  Future<ApiResponse<void>> reset({ required String email, required String code, required String newPassword, })
}
```

- `PasswordModule` constructor at line 17
- `forgot` method at line 28
- `reset` method at line 46
