# phone_module

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## PhoneModule

Class from `lib/src/auth/phone_module.dart:17`.

```dart
class PhoneModule {
  const PhoneModule(this._client)
  Future<ApiResponse<void>> sendOtp({ required String phone, String? purpose, })
  Future<ApiResponse<void>> verifyOtp({ required String phone, required String code, String? purpose, })
  Future<ApiResponse<AuthSession>> login({ required String phone, required String code, PhoneLoginOptions? options, Map<String, dynamic>? metadata, })
  Future<ApiResponse<void>> change({ required String newPhone, String? password, })
  Future<ApiResponse<void>> confirmChange({ required String newPhone, required String code, })
}
```

- `PhoneModule` constructor at line 19
- `sendOtp` method at line 26
- `verifyOtp` method at line 42
- `login` method at line 62
- `change` method at line 87
- `confirmChange` method at line 103
