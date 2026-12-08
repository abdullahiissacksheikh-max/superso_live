# auth_types

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## AuthProfile

Class from `lib/src/auth/auth_types.dart:250`.

```dart
class AuthProfile {
  const AuthProfile({ required this.id, this.fullName, this.username, this.avatarUrl, this.country, this.timezone, this.metadata, this.updatedAt, })
  factory AuthProfile.fromJson(Map<String, dynamic> json)
  final String id
  final String? fullName
  final String? username
  final String? avatarUrl
  final String? country
  final String? timezone
  final Map<String, dynamic>? metadata
  final String? updatedAt
  String toString()
}
```

- `AuthProfile` constructor at line 252
- `AuthProfile.fromJson` constructor at line 264
- `id` field at line 276
- `fullName` field at line 279
- `username` field at line 282
- `avatarUrl` field at line 285
- `country` field at line 288
- `timezone` field at line 291
- `metadata` field at line 294
- `updatedAt` field at line 297
- `toString` method at line 300

## AuthProvider

Class from `lib/src/auth/auth_types.dart:19`.

```dart
abstract final class AuthProvider {
  static const String email = 'email'
  static const String phone = 'phone'
  static const String google = 'google'
  static const String facebook = 'facebook'
}
```

- `email` field at line 21
- `phone` field at line 24
- `google` field at line 27
- `facebook` field at line 30

## AuthSession

Class from `lib/src/auth/auth_types.dart:220`.

```dart
class AuthSession {
  const AuthSession({required this.user, required this.tokens})
  factory AuthSession.fromJson(Map<String, dynamic> json)
  final AuthUser user
  final AuthTokens tokens
  String get accessToken
  String get refreshToken
  String toString()
}
```

- `AuthSession` constructor at line 222
- `AuthSession.fromJson` constructor at line 225
- `user` field at line 233
- `tokens` field at line 236
- `accessToken` getter at line 239
- `refreshToken` getter at line 242
- `toString` method at line 245

## AuthTokens

Class from `lib/src/auth/auth_types.dart:176`.

```dart
class AuthTokens {
  const AuthTokens({ required this.accessToken, required this.refreshToken, required this.tokenType, required this.expiresIn, })
  factory AuthTokens.fromJson(Map<String, dynamic> json)
  final String accessToken
  final String refreshToken
  final String tokenType
  final int expiresIn
  DateTime expiresAtFrom(DateTime issuedAt)
  String toString()
}
```

- `AuthTokens` constructor at line 178
- `AuthTokens.fromJson` constructor at line 186
- `accessToken` field at line 194
- `refreshToken` field at line 197
- `tokenType` field at line 200
- `expiresIn` field at line 203
- `expiresAtFrom` method at line 210
- `toString` method at line 214

## AuthUser

Class from `lib/src/auth/auth_types.dart:35`.

```dart
class AuthUser {
  const AuthUser({ required this.id, required this.provider, this.publicId, this.projectId, this.email, this.phone, this.fullName, this.username, this.avatarUrl, this.country, this.timezone, this.role, this.metadata, this.verified, this.phoneVerified, this.disabled, this.lastLoginAt, this.createdAt, this.updatedAt, })
  factory AuthUser.fromJson(Map<String, dynamic> json)
  final String id
  final String provider
  final String? publicId
  final String? projectId
  final String? email
  final String? phone
  final String? fullName
  final String? username
  final String? avatarUrl
  final String? country
  final String? timezone
  final String? role
  final Map<String, dynamic>? metadata
  final bool? verified
  final bool? phoneVerified
  final bool? disabled
  final String? lastLoginAt
  final String? createdAt
  final String? updatedAt
  Map<String, dynamic> toJson()
  bool operator ==(Object other)
  int get hashCode
  String toString()
}
```

- `AuthUser` constructor at line 37
- `AuthUser.fromJson` constructor at line 60
- `id` field at line 83
- `provider` field at line 86
- `publicId` field at line 89
- `projectId` field at line 92
- `email` field at line 95
- `phone` field at line 98
- `fullName` field at line 101
- `username` field at line 104
- `avatarUrl` field at line 107
- `country` field at line 110
- `timezone` field at line 113
- `role` field at line 116
- `metadata` field at line 119
- `verified` field at line 122
- `phoneVerified` field at line 125
- `disabled` field at line 128
- `lastLoginAt` field at line 131
- `createdAt` field at line 134
- `updatedAt` field at line 137
- `toJson` method at line 140
- `==` operator at line 163
- `hashCode` getter at line 168
- `toString` method at line 171

## CreateUserRequest

Class from `lib/src/auth/auth_types.dart:548`.

```dart
class CreateUserRequest {
  const CreateUserRequest({ this.email, this.phone, this.fullName, this.password, this.metadata, })
  final String? email
  final String? phone
  final String? fullName
  final String? password
  final Map<String, dynamic>? metadata
  Map<String, dynamic> toJson()
}
```

- `CreateUserRequest` constructor at line 550
- `email` field at line 559
- `phone` field at line 562
- `fullName` field at line 565
- `password` field at line 568
- `metadata` field at line 571
- `toJson` method at line 575

## DisabledUserResult

Class from `lib/src/auth/auth_types.dart:305`.

```dart
class DisabledUserResult {
  const DisabledUserResult({required this.id, required this.disabled})
  factory DisabledUserResult.fromJson(Map<String, dynamic> json)
  final String id
  final bool disabled
  String toString()
}
```

- `DisabledUserResult` constructor at line 307
- `DisabledUserResult.fromJson` constructor at line 310
- `id` field at line 317
- `disabled` field at line 320
- `toString` method at line 323

## ForgotPasswordOptions

Class from `lib/src/auth/auth_types.dart:422`.

```dart
class ForgotPasswordOptions {
  const ForgotPasswordOptions({ this.sendPasswordResetEmail, this.sendPasswordResetSms, })
  final bool? sendPasswordResetEmail
  final bool? sendPasswordResetSms
  Map<String, dynamic> toJson()
}
```

- `ForgotPasswordOptions` constructor at line 424
- `sendPasswordResetEmail` field at line 430
- `sendPasswordResetSms` field at line 433
- `toJson` method at line 436

## ListUsersQuery

Class from `lib/src/auth/auth_types.dart:506`.

```dart
class ListUsersQuery {
  const ListUsersQuery({ this.page, this.limit, this.search, this.provider, this.status, })
  final int? page
  final int? limit
  final String? search
  final String? provider
  final String? status
  Map<String, Object?> toQuery()
}
```

- `ListUsersQuery` constructor at line 508
- `page` field at line 517
- `limit` field at line 520
- `search` field at line 523
- `provider` field at line 526
- `status` field at line 529
- `toQuery` method at line 532

## LoginOptions

Class from `lib/src/auth/auth_types.dart:402`.

```dart
class LoginOptions {
  const LoginOptions({this.sendLoginAlertEmail, this.sendLoginAlertSms})
  final bool? sendLoginAlertEmail
  final bool? sendLoginAlertSms
  Map<String, dynamic> toJson()
}
```

- `LoginOptions` constructor at line 404
- `sendLoginAlertEmail` field at line 407
- `sendLoginAlertSms` field at line 410
- `toJson` method at line 413

## PhoneLoginOptions

Class from `lib/src/auth/auth_types.dart:446`.

```dart
class PhoneLoginOptions {
  const PhoneLoginOptions({this.sendLoginAlertSms})
  final bool? sendLoginAlertSms
  Map<String, dynamic> toJson()
}
```

- `PhoneLoginOptions` constructor at line 448
- `sendLoginAlertSms` field at line 451
- `toJson` method at line 454

## RegisterOptions

Class from `lib/src/auth/auth_types.dart:374`.

```dart
class RegisterOptions {
  const RegisterOptions({ this.sendWelcomeEmail, this.sendVerificationEmail, this.sendWelcomeSms, })
  final bool? sendWelcomeEmail
  final bool? sendVerificationEmail
  final bool? sendWelcomeSms
  Map<String, dynamic> toJson()
}
```

- `RegisterOptions` constructor at line 376
- `sendWelcomeEmail` field at line 383
- `sendVerificationEmail` field at line 386
- `sendWelcomeSms` field at line 389
- `toJson` method at line 392

## UpdateProfileRequest

Class from `lib/src/auth/auth_types.dart:461`.

```dart
class UpdateProfileRequest {
  const UpdateProfileRequest({ this.fullName, this.username, this.avatarUrl, this.country, this.timezone, this.metadata, })
  final String? fullName
  final String? username
  final String? avatarUrl
  final String? country
  final String? timezone
  final Map<String, dynamic>? metadata
  Map<String, dynamic> toJson()
}
```

- `UpdateProfileRequest` constructor at line 463
- `fullName` field at line 473
- `username` field at line 476
- `avatarUrl` field at line 479
- `country` field at line 482
- `timezone` field at line 485
- `metadata` field at line 488
- `toJson` method at line 494

## UserListResult

Class from `lib/src/auth/auth_types.dart:328`.

```dart
class UserListResult {
  const UserListResult({ required this.users, required this.total, required this.page, required this.limit, required this.totalPages, })
  factory UserListResult.fromJson(Map<String, dynamic> json)
  final List<AuthUser> users
  final int total
  final int page
  final int limit
  final int totalPages
  String toString()
}
```

- `UserListResult` constructor at line 330
- `UserListResult.fromJson` constructor at line 339
- `users` field at line 351
- `total` field at line 354
- `page` field at line 357
- `limit` field at line 360
- `totalPages` field at line 363
- `toString` method at line 366
