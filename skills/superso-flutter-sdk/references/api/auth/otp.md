# otp

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## OtpPurpose

Class from `lib/src/auth/otp.dart:12`.

```dart
abstract final class OtpPurpose {
  static const String phoneLogin = 'phone_login'
  static const String verifyPhone = 'verify_phone'
  static const String verifyEmail = 'verify_email'
  static const List<String> values = <String>[ phoneLogin, verifyPhone, verifyEmail, ]
}
```

- `phoneLogin` field at line 14
- `verifyPhone` field at line 17
- `verifyEmail` field at line 20
- `values` field at line 23
