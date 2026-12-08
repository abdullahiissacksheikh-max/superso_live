# HTTP routes for auth

[Domain behavior and usage](../authentication.md). This table records concrete dispatches. Use the [route inventory](../../inventories/http-routes.json) for source body, query, header, and decoder expressions, including wrapper arguments and exact encoding. [Typed call adapters](../../examples/lib/routes/auth.dart) preserve each operation’s argument shape. See the [shared transport](../transport-and-errors.md) for headers, errors, cancellation and retries.

| Operation | Method and relative path | Response data type | Source |
|---|---|---|---|
| `DeviceModule.list` | `GET /auth/devices` | `List<AuthDevice>` | `lib/src/auth/device_module.dart:130` |
| `DeviceModule.trust` | `POST /auth/devices/:id/trust` | `void` | `lib/src/auth/device_module.dart:143` |
| `DeviceModule.untrust` | `DELETE /auth/devices/:id/trust` | `void` | `lib/src/auth/device_module.dart:151` |
| `EmailModule.register` | `POST /auth/email/register` | `AuthSession` | `lib/src/auth/email_module.dart:35` |
| `EmailModule.login` | `POST /auth/email/login` | `AuthSession` | `lib/src/auth/email_module.dart:58` |
| `EmailModule.sendVerification` | `POST /auth/email/send-verification` | `void` | `lib/src/auth/email_module.dart:76` |
| `EmailModule.verify` | `POST /auth/email/verify` | `void` | `lib/src/auth/email_module.dart:90` |
| `EmailModule.change` | `POST /auth/email/change` | `void` | `lib/src/auth/email_module.dart:106` |
| `EmailModule.confirmChange` | `POST /auth/email/confirm-change` | `void` | `lib/src/auth/email_module.dart:122` |
| `EmailModule.sendOtp` | `POST /auth/email/send-otp` | `void` | `lib/src/auth/email_module.dart:137` |
| `EmailModule.verifyOtp` | `POST /auth/email/verify-otp` | `void` | `lib/src/auth/email_module.dart:153` |
| `OAuthModule.start` | `POST /auth/google/start` | `OAuthStartResult` | `lib/src/auth/oauth_module.dart:94` |
| `OAuthModule.start` | `POST /auth/facebook/start` | `OAuthStartResult` | `lib/src/auth/oauth_module.dart:94` |
| `OAuthModule.complete` | `POST /auth/google/complete` | `AuthSession` | `lib/src/auth/oauth_module.dart:114` |
| `OAuthModule.complete` | `POST /auth/facebook/complete` | `AuthSession` | `lib/src/auth/oauth_module.dart:114` |
| `PasswordModule.forgot` | `POST /auth/email/forgot-password` | `void` | `lib/src/auth/password_module.dart:32` |
| `PasswordModule.reset` | `POST /auth/email/reset-password` | `void` | `lib/src/auth/password_module.dart:51` |
| `PhoneModule.sendOtp` | `POST /auth/phone/send-otp` | `void` | `lib/src/auth/phone_module.dart:30` |
| `PhoneModule.verifyOtp` | `POST /auth/phone/verify-otp` | `void` | `lib/src/auth/phone_module.dart:47` |
| `PhoneModule.login` | `POST /auth/phone/login` | `AuthSession` | `lib/src/auth/phone_module.dart:70` |
| `PhoneModule.change` | `POST /auth/phone/change` | `void` | `lib/src/auth/phone_module.dart:91` |
| `PhoneModule.confirmChange` | `POST /auth/phone/confirm-change` | `void` | `lib/src/auth/phone_module.dart:107` |
| `ProfileModule.update` | `PATCH /auth/profile` | `AuthProfile` | `lib/src/auth/profile_module.dart:26` |
| `SessionModule.register` | `POST /auth/register` | `AuthSession` | `lib/src/auth/session_module.dart:38` |
| `SessionModule.login` | `POST /auth/login` | `AuthSession` | `lib/src/auth/session_module.dart:63` |
| `SessionModule.logout` | `POST /auth/logout` | `void` | `lib/src/auth/session_module.dart:98` |
| `SessionModule.refresh` | `POST /auth/refresh` | `AuthTokens` | `lib/src/auth/session_module.dart:122` |
| `SessionModule.me` | `GET /auth/me` | `AuthUser` | `lib/src/auth/session_module.dart:135` |
| `SessionModule.deleteAccount` | `DELETE /auth/account` | `void` | `lib/src/auth/session_module.dart:146` |
| `UserModule.list` | `GET /users` | `UserListResult` | `lib/src/auth/user_module.dart:39` |
| `UserModule.create` | `POST /users` | `AuthUser` | `lib/src/auth/user_module.dart:62` |
| `UserModule.get` | `GET /users/:id` | `AuthUser` | `lib/src/auth/user_module.dart:71` |
| `UserModule.update` | `PATCH /users/:id` | `AuthUser` | `lib/src/auth/user_module.dart:82` |
| `UserModule.delete` | `DELETE /users/:id` | `void` | `lib/src/auth/user_module.dart:91` |
| `UserModule.disable` | `POST /users/disable` | `DisabledUserResult` | `lib/src/auth/user_module.dart:99` |
| `UserModule.enable` | `POST /users/enable` | `DisabledUserResult` | `lib/src/auth/user_module.dart:108` |
