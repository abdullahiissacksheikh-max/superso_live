# HTTP routes: auth

Read the [domain guide](../authentication.md) for facade aliases, parameters, authentication, response transforms, errors and usage. `:param` denotes a runtime segment; see [machine inventory](../../inventories/http-endpoints.json) for its source encoding expression and the body/query/header expressions. Repeated verb/path rows represent different operation call sites.

| Verb | Relative path | Direct operation or dispatch | Evidence |
|---|---|---|---|
| GET | `/auth/devices` | `AuthDevicesModule.list` | `dist/src/auth/devices.js:15` |
| POST | `/auth/devices/:deviceId/trust` | `AuthDevicesModule.trust` | `dist/src/auth/devices.js:19` |
| DELETE | `/auth/devices/:deviceId/trust` | `AuthDevicesModule.untrust` | `dist/src/auth/devices.js:23` |
| POST | `/auth/email/register` | `EmailModule.register` | `dist/src/auth/email.js:14` |
| POST | `/auth/email/login` | `EmailModule.login` | `dist/src/auth/email.js:18` |
| POST | `/auth/email/send-verification` | `EmailModule.sendVerification` | `dist/src/auth/email.js:26` |
| POST | `/auth/email/verify` | `EmailModule.verify` | `dist/src/auth/email.js:33` |
| POST | `/auth/email/change` | `EmailModule.change` | `dist/src/auth/email.js:42` |
| POST | `/auth/email/confirm-change` | `EmailModule.confirmChange` | `dist/src/auth/email.js:49` |
| POST | `/auth/email/send-otp` | `EmailModule.sendOTP` | `dist/src/auth/email.js:53` |
| POST | `/auth/email/verify-otp` | `EmailModule.verifyOTP` | `dist/src/auth/email.js:57` |
| POST | `/auth/facebook/start` | `FacebookModule.start` | `dist/src/auth/facebook.js:15` |
| POST | `/auth/facebook/complete` | `FacebookModule.complete` | `dist/src/auth/facebook.js:22` |
| POST | `/auth/google/start` | `GoogleModule.start` | `dist/src/auth/google.js:15` |
| POST | `/auth/google/complete` | `GoogleModule.complete` | `dist/src/auth/google.js:22` |
| POST | `/auth/email/forgot-password` | `PasswordModule.forgot` | `dist/src/auth/password.js:18` |
| POST | `/auth/email/reset-password` | `PasswordModule.reset` | `dist/src/auth/password.js:25` |
| POST | `/auth/phone/send-otp` | `PhoneModule.sendOTP` | `dist/src/auth/phone.js:13` |
| POST | `/auth/phone/verify-otp` | `PhoneModule.verifyOTP` | `dist/src/auth/phone.js:20` |
| POST | `/auth/phone/login` | `PhoneModule.login` | `dist/src/auth/phone.js:28` |
| POST | `/auth/phone/change` | `PhoneModule.change` | `dist/src/auth/phone.js:35` |
| POST | `/auth/phone/confirm-change` | `PhoneModule.confirmChange` | `dist/src/auth/phone.js:42` |
| PATCH | `/auth/profile` | `ProfileModule.update` | `dist/src/auth/profile.js:11` |
| POST | `/auth/register` | `SessionModule.register` | `dist/src/auth/session.js:15` |
| POST | `/auth/login` | `SessionModule.login` | `dist/src/auth/session.js:19` |
| POST | `/auth/logout` | `SessionModule.logout` | `dist/src/auth/session.js:38` |
| POST | `/auth/refresh` | `SessionModule.refresh` | `dist/src/auth/session.js:54` |
| GET | `/auth/me` | `SessionModule.me` | `dist/src/auth/session.js:58` |
| DELETE | `/auth/account` | `SessionModule.deleteAccount` | `dist/src/auth/session.js:62` |
| GET | `/users` | `UserModule.list` | `dist/src/auth/user.js:27` |
| GET | `/users/:id` | `UserModule.get` | `dist/src/auth/user.js:33` |
| PATCH | `/users/:id` | `UserModule.update` | `dist/src/auth/user.js:37` |
| DELETE | `/users/:id` | `UserModule.delete` | `dist/src/auth/user.js:41` |
| POST | `/users/disable` | `UserModule.disable` | `dist/src/auth/user.js:45` |
| POST | `/users/enable` | `UserModule.enable` | `dist/src/auth/user.js:49` |
| POST | `/users` | `UserModule.create` | `dist/src/auth/user.js:78` |
