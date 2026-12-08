# auth callable examples

## AuthDevice.AuthDevice

Published `lib/src/auth/device_module.dart:16`; [AuthDevice.AuthDevice declaration](../api/auth/device_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
AuthDevice(id: id, deviceName: deviceName, deviceType: deviceType, browser: browser, browserVersion: browserVersion, os: os, osVersion: osVersion, platform: platform, appVersion: appVersion, sdkVersion: sdkVersion, lastIp: lastIp, country: country, city: city, isEmulator: isEmulator, trusted: trusted, trustedAt: trustedAt, isCurrent: isCurrent, raw: raw);
```

## AuthDevice.AuthDevice.fromJson

Published `lib/src/auth/device_module.dart:38`; [AuthDevice.AuthDevice.fromJson declaration](../api/auth/device_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
AuthDevice.fromJson(json);
```

## AuthModule.AuthModule

Published `lib/src/auth/auth_module.dart:77`; [AuthModule.AuthModule declaration](../api/auth/auth_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
AuthModule(client);
```

## AuthModule.authStateChanges

Published `lib/src/auth/auth_module.dart:138`; [AuthModule.authStateChanges declaration](../api/auth/auth_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.authStateChanges;
```

## AuthModule.currentState

Published `lib/src/auth/auth_module.dart:141`; [AuthModule.currentState declaration](../api/auth/auth_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.currentState;
```

## AuthModule.register

Published `lib/src/auth/auth_module.dart:147`; [AuthModule.register declaration](../api/auth/auth_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.register(email: email, password: password, name: name, metadata: metadata, options: options);
```

## AuthModule.login

Published `lib/src/auth/auth_module.dart:166`; [AuthModule.login declaration](../api/auth/auth_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.login(email: email, password: password, options: options);
```

## AuthModule.logout

Published `lib/src/auth/auth_module.dart:181`; [AuthModule.logout declaration](../api/auth/auth_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.logout(refreshToken);
```

## AuthModule.refresh

Published `lib/src/auth/auth_module.dart:190`; [AuthModule.refresh declaration](../api/auth/auth_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.refresh(refreshToken);
```

## AuthModule.me

Published `lib/src/auth/auth_module.dart:194`; [AuthModule.me declaration](../api/auth/auth_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.me();
```

## AuthModule.deleteAccount

Published `lib/src/auth/auth_module.dart:201`; [AuthModule.deleteAccount declaration](../api/auth/auth_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.deleteAccount();
```

## AuthModule.restoreSession

Published `lib/src/auth/auth_module.dart:218`; [AuthModule.restoreSession declaration](../api/auth/auth_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.restoreSession(accessToken: accessToken, refreshToken: refreshToken);
```

## AuthModule.dispose

Published `lib/src/auth/auth_module.dart:234`; [AuthModule.dispose declaration](../api/auth/auth_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.dispose();
```

## AuthProfile.AuthProfile

Published `lib/src/auth/auth_types.dart:252`; [AuthProfile.AuthProfile declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
AuthProfile(id: id, fullName: fullName, username: username, avatarUrl: avatarUrl, country: country, timezone: timezone, metadata: metadata, updatedAt: updatedAt);
```

## AuthProfile.AuthProfile.fromJson

Published `lib/src/auth/auth_types.dart:264`; [AuthProfile.AuthProfile.fromJson declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
AuthProfile.fromJson(json);
```

## AuthProfile.toString

Published `lib/src/auth/auth_types.dart:300`; [AuthProfile.toString declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## AuthSession.AuthSession

Published `lib/src/auth/auth_types.dart:222`; [AuthSession.AuthSession declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
AuthSession(user: user, tokens: tokens);
```

## AuthSession.AuthSession.fromJson

Published `lib/src/auth/auth_types.dart:225`; [AuthSession.AuthSession.fromJson declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
AuthSession.fromJson(json);
```

## AuthSession.accessToken

Published `lib/src/auth/auth_types.dart:239`; [AuthSession.accessToken declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.accessToken;
```

## AuthSession.refreshToken

Published `lib/src/auth/auth_types.dart:242`; [AuthSession.refreshToken declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.refreshToken;
```

## AuthSession.toString

Published `lib/src/auth/auth_types.dart:245`; [AuthSession.toString declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## AuthState.AuthState

Published `lib/src/auth/auth_module.dart:35`; [AuthState.AuthState declaration](../api/auth/auth_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
AuthState(isSignedIn: isSignedIn, user: user);
```

## AuthState.toString

Published `lib/src/auth/auth_module.dart:51`; [AuthState.toString declaration](../api/auth/auth_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## AuthTokens.AuthTokens

Published `lib/src/auth/auth_types.dart:178`; [AuthTokens.AuthTokens declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
AuthTokens(accessToken: accessToken, refreshToken: refreshToken, tokenType: tokenType, expiresIn: expiresIn);
```

## AuthTokens.AuthTokens.fromJson

Published `lib/src/auth/auth_types.dart:186`; [AuthTokens.AuthTokens.fromJson declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
AuthTokens.fromJson(json);
```

## AuthTokens.expiresAtFrom

Published `lib/src/auth/auth_types.dart:210`; [AuthTokens.expiresAtFrom declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.expiresAtFrom(issuedAt);
```

## AuthTokens.toString

Published `lib/src/auth/auth_types.dart:214`; [AuthTokens.toString declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## AuthUser.AuthUser

Published `lib/src/auth/auth_types.dart:37`; [AuthUser.AuthUser declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
AuthUser(id: id, provider: provider, publicId: publicId, projectId: projectId, email: email, phone: phone, fullName: fullName, username: username, avatarUrl: avatarUrl, country: country, timezone: timezone, role: role, metadata: metadata, verified: verified, phoneVerified: phoneVerified, disabled: disabled, lastLoginAt: lastLoginAt, createdAt: createdAt, updatedAt: updatedAt);
```

## AuthUser.AuthUser.fromJson

Published `lib/src/auth/auth_types.dart:60`; [AuthUser.AuthUser.fromJson declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
AuthUser.fromJson(json);
```

## AuthUser.toJson

Published `lib/src/auth/auth_types.dart:140`; [AuthUser.toJson declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toJson();
```

## AuthUser.==

Published `lib/src/auth/auth_types.dart:163`; [AuthUser.== declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver == other;
```

## AuthUser.hashCode

Published `lib/src/auth/auth_types.dart:168`; [AuthUser.hashCode declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.hashCode;
```

## AuthUser.toString

Published `lib/src/auth/auth_types.dart:171`; [AuthUser.toString declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## CreateUserRequest.CreateUserRequest

Published `lib/src/auth/auth_types.dart:550`; [CreateUserRequest.CreateUserRequest declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
CreateUserRequest(email: email, phone: phone, fullName: fullName, password: password, metadata: metadata);
```

## CreateUserRequest.toJson

Published `lib/src/auth/auth_types.dart:575`; [CreateUserRequest.toJson declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toJson();
```

## DeviceModule.DeviceModule

Published `lib/src/auth/device_module.dart:123`; [DeviceModule.DeviceModule declaration](../api/auth/device_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DeviceModule(_client);
```

## DeviceModule.list

Published `lib/src/auth/device_module.dart:129`; [DeviceModule.list declaration](../api/auth/device_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.list();
```

## DeviceModule.trust

Published `lib/src/auth/device_module.dart:142`; [DeviceModule.trust declaration](../api/auth/device_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.trust(id);
```

## DeviceModule.untrust

Published `lib/src/auth/device_module.dart:150`; [DeviceModule.untrust declaration](../api/auth/device_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.untrust(id);
```

## DisabledUserResult.DisabledUserResult

Published `lib/src/auth/auth_types.dart:307`; [DisabledUserResult.DisabledUserResult declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DisabledUserResult(id: id, disabled: disabled);
```

## DisabledUserResult.DisabledUserResult.fromJson

Published `lib/src/auth/auth_types.dart:310`; [DisabledUserResult.DisabledUserResult.fromJson declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
DisabledUserResult.fromJson(json);
```

## DisabledUserResult.toString

Published `lib/src/auth/auth_types.dart:323`; [DisabledUserResult.toString declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## EmailModule.EmailModule

Published `lib/src/auth/email_module.dart:21`; [EmailModule.EmailModule declaration](../api/auth/email_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
EmailModule(_client);
```

## EmailModule.register

Published `lib/src/auth/email_module.dart:26`; [EmailModule.register declaration](../api/auth/email_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.register(email: email, password: password, name: name, metadata: metadata, options: options);
```

## EmailModule.login

Published `lib/src/auth/email_module.dart:51`; [EmailModule.login declaration](../api/auth/email_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.login(email: email, password: password, options: options);
```

## EmailModule.sendVerification

Published `lib/src/auth/email_module.dart:75`; [EmailModule.sendVerification declaration](../api/auth/email_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.sendVerification(email);
```

## EmailModule.verify

Published `lib/src/auth/email_module.dart:86`; [EmailModule.verify declaration](../api/auth/email_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.verify(email: email, code: code);
```

## EmailModule.change

Published `lib/src/auth/email_module.dart:102`; [EmailModule.change declaration](../api/auth/email_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.change(newEmail: newEmail, password: password);
```

## EmailModule.confirmChange

Published `lib/src/auth/email_module.dart:118`; [EmailModule.confirmChange declaration](../api/auth/email_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.confirmChange(newEmail: newEmail, code: code);
```

## EmailModule.sendOtp

Published `lib/src/auth/email_module.dart:133`; [EmailModule.sendOtp declaration](../api/auth/email_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.sendOtp(email: email, purpose: purpose);
```

## EmailModule.verifyOtp

Published `lib/src/auth/email_module.dart:148`; [EmailModule.verifyOtp declaration](../api/auth/email_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.verifyOtp(email: email, code: code, purpose: purpose);
```

## FacebookAuthModule.FacebookAuthModule

Published `lib/src/auth/oauth_module.dart:147`; [FacebookAuthModule.FacebookAuthModule declaration](../api/auth/oauth_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
FacebookAuthModule(client, onSession: onSession);
```

## ForgotPasswordOptions.ForgotPasswordOptions

Published `lib/src/auth/auth_types.dart:424`; [ForgotPasswordOptions.ForgotPasswordOptions declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
ForgotPasswordOptions(sendPasswordResetEmail: sendPasswordResetEmail, sendPasswordResetSms: sendPasswordResetSms);
```

## ForgotPasswordOptions.toJson

Published `lib/src/auth/auth_types.dart:436`; [ForgotPasswordOptions.toJson declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toJson();
```

## GoogleAuthModule.GoogleAuthModule

Published `lib/src/auth/oauth_module.dart:137`; [GoogleAuthModule.GoogleAuthModule declaration](../api/auth/oauth_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
GoogleAuthModule(client, onSession: onSession);
```

## ListUsersQuery.ListUsersQuery

Published `lib/src/auth/auth_types.dart:508`; [ListUsersQuery.ListUsersQuery declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
ListUsersQuery(page: page, limit: limit, search: search, provider: provider, status: status);
```

## ListUsersQuery.toQuery

Published `lib/src/auth/auth_types.dart:532`; [ListUsersQuery.toQuery declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toQuery();
```

## LoginOptions.LoginOptions

Published `lib/src/auth/auth_types.dart:404`; [LoginOptions.LoginOptions declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
LoginOptions(sendLoginAlertEmail: sendLoginAlertEmail, sendLoginAlertSms: sendLoginAlertSms);
```

## LoginOptions.toJson

Published `lib/src/auth/auth_types.dart:413`; [LoginOptions.toJson declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toJson();
```

## OAuthModule.OAuthModule

Published `lib/src/auth/oauth_module.dart:79`; [OAuthModule.OAuthModule declaration](../api/auth/oauth_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
OAuthModule(_client, providerPath, onSession: onSession);
```

## OAuthModule.start

Published `lib/src/auth/oauth_module.dart:90`; [OAuthModule.start declaration](../api/auth/oauth_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.start(redirectUri: redirectUri, codeChallenge: codeChallenge);
```

## OAuthModule.complete

Published `lib/src/auth/oauth_module.dart:108`; [OAuthModule.complete declaration](../api/auth/oauth_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.complete(code: code, codeVerifier: codeVerifier);
```

## OAuthModule.signInUrl

Published `lib/src/auth/oauth_module.dart:129`; [OAuthModule.signInUrl declaration](../api/auth/oauth_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.signInUrl();
```

## OAuthStartResult.OAuthStartResult

Published `lib/src/auth/oauth_module.dart:19`; [OAuthStartResult.OAuthStartResult declaration](../api/auth/oauth_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
OAuthStartResult(authorizationUrl: authorizationUrl, expiresIn: expiresIn);
```

## OAuthStartResult.OAuthStartResult.fromJson

Published `lib/src/auth/oauth_module.dart:23`; [OAuthStartResult.OAuthStartResult.fromJson declaration](../api/auth/oauth_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
OAuthStartResult.fromJson(json);
```

## PasswordModule.PasswordModule

Published `lib/src/auth/password_module.dart:17`; [PasswordModule.PasswordModule declaration](../api/auth/password_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
PasswordModule(_client);
```

## PasswordModule.forgot

Published `lib/src/auth/password_module.dart:28`; [PasswordModule.forgot declaration](../api/auth/password_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.forgot(email, options: options);
```

## PasswordModule.reset

Published `lib/src/auth/password_module.dart:46`; [PasswordModule.reset declaration](../api/auth/password_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.reset(email: email, code: code, newPassword: newPassword);
```

## PhoneLoginOptions.PhoneLoginOptions

Published `lib/src/auth/auth_types.dart:448`; [PhoneLoginOptions.PhoneLoginOptions declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
PhoneLoginOptions(sendLoginAlertSms: sendLoginAlertSms);
```

## PhoneLoginOptions.toJson

Published `lib/src/auth/auth_types.dart:454`; [PhoneLoginOptions.toJson declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toJson();
```

## PhoneModule.PhoneModule

Published `lib/src/auth/phone_module.dart:19`; [PhoneModule.PhoneModule declaration](../api/auth/phone_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
PhoneModule(_client);
```

## PhoneModule.sendOtp

Published `lib/src/auth/phone_module.dart:26`; [PhoneModule.sendOtp declaration](../api/auth/phone_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.sendOtp(phone: phone, purpose: purpose);
```

## PhoneModule.verifyOtp

Published `lib/src/auth/phone_module.dart:42`; [PhoneModule.verifyOtp declaration](../api/auth/phone_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.verifyOtp(phone: phone, code: code, purpose: purpose);
```

## PhoneModule.login

Published `lib/src/auth/phone_module.dart:62`; [PhoneModule.login declaration](../api/auth/phone_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.login(phone: phone, code: code, options: options, metadata: metadata);
```

## PhoneModule.change

Published `lib/src/auth/phone_module.dart:87`; [PhoneModule.change declaration](../api/auth/phone_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.change(newPhone: newPhone, password: password);
```

## PhoneModule.confirmChange

Published `lib/src/auth/phone_module.dart:103`; [PhoneModule.confirmChange declaration](../api/auth/phone_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.confirmChange(newPhone: newPhone, code: code);
```

## Pkce.generateCodeVerifier

Published `lib/src/auth/oauth_module.dart:48`; [Pkce.generateCodeVerifier declaration](../api/auth/oauth_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.generateCodeVerifier();
```

## Pkce.codeChallenge

Published `lib/src/auth/oauth_module.dart:54`; [Pkce.codeChallenge declaration](../api/auth/oauth_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.codeChallenge(sha256Digest);
```

## ProfileModule.ProfileModule

Published `lib/src/auth/profile_module.dart:18`; [ProfileModule.ProfileModule declaration](../api/auth/profile_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
ProfileModule(_client);
```

## ProfileModule.update

Published `lib/src/auth/profile_module.dart:25`; [ProfileModule.update declaration](../api/auth/profile_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.update(request);
```

## RegisterOptions.RegisterOptions

Published `lib/src/auth/auth_types.dart:376`; [RegisterOptions.RegisterOptions declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
RegisterOptions(sendWelcomeEmail: sendWelcomeEmail, sendVerificationEmail: sendVerificationEmail, sendWelcomeSms: sendWelcomeSms);
```

## RegisterOptions.toJson

Published `lib/src/auth/auth_types.dart:392`; [RegisterOptions.toJson declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toJson();
```

## SessionModule.SessionModule

Published `lib/src/auth/session_module.dart:20`; [SessionModule.SessionModule declaration](../api/auth/session_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
SessionModule(_client);
```

## SessionModule.register

Published `lib/src/auth/session_module.dart:28`; [SessionModule.register declaration](../api/auth/session_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.register(email: email, password: password, name: name, metadata: metadata, options: options, requestOptions: requestOptions);
```

## SessionModule.login

Published `lib/src/auth/session_module.dart:55`; [SessionModule.login declaration](../api/auth/session_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.login(email: email, password: password, options: options, requestOptions: requestOptions);
```

## SessionModule.logout

Published `lib/src/auth/session_module.dart:90`; [SessionModule.logout declaration](../api/auth/session_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.logout(refreshToken);
```

## SessionModule.refresh

Published `lib/src/auth/session_module.dart:112`; [SessionModule.refresh declaration](../api/auth/session_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.refresh(refreshToken);
```

## SessionModule.me

Published `lib/src/auth/session_module.dart:134`; [SessionModule.me declaration](../api/auth/session_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.me(requestOptions: requestOptions);
```

## SessionModule.deleteAccount

Published `lib/src/auth/session_module.dart:145`; [SessionModule.deleteAccount declaration](../api/auth/session_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.deleteAccount();
```

## TokensModule.TokensModule

Published `lib/src/auth/tokens_module.dart:17`; [TokensModule.TokensModule declaration](../api/auth/tokens_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
TokensModule(_client);
```

## TokensModule.setAccessToken

Published `lib/src/auth/tokens_module.dart:22`; [TokensModule.setAccessToken declaration](../api/auth/tokens_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.setAccessToken(token);
```

## TokensModule.getAccessToken

Published `lib/src/auth/tokens_module.dart:25`; [TokensModule.getAccessToken declaration](../api/auth/tokens_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.getAccessToken();
```

## TokensModule.clearAccessToken

Published `lib/src/auth/tokens_module.dart:28`; [TokensModule.clearAccessToken declaration](../api/auth/tokens_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.clearAccessToken();
```

## TokensModule.setRefreshToken

Published `lib/src/auth/tokens_module.dart:31`; [TokensModule.setRefreshToken declaration](../api/auth/tokens_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.setRefreshToken(token);
```

## TokensModule.getRefreshToken

Published `lib/src/auth/tokens_module.dart:34`; [TokensModule.getRefreshToken declaration](../api/auth/tokens_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.getRefreshToken();
```

## TokensModule.clearRefreshToken

Published `lib/src/auth/tokens_module.dart:37`; [TokensModule.clearRefreshToken declaration](../api/auth/tokens_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.clearRefreshToken();
```

## TokensModule.hasAccessToken

Published `lib/src/auth/tokens_module.dart:44`; [TokensModule.hasAccessToken declaration](../api/auth/tokens_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.hasAccessToken;
```

## TokensModule.clear

Published `lib/src/auth/tokens_module.dart:50`; [TokensModule.clear declaration](../api/auth/tokens_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.clear();
```

## UpdateProfileRequest.UpdateProfileRequest

Published `lib/src/auth/auth_types.dart:463`; [UpdateProfileRequest.UpdateProfileRequest declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
UpdateProfileRequest(fullName: fullName, username: username, avatarUrl: avatarUrl, country: country, timezone: timezone, metadata: metadata);
```

## UpdateProfileRequest.toJson

Published `lib/src/auth/auth_types.dart:494`; [UpdateProfileRequest.toJson declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toJson();
```

## UserListResult.UserListResult

Published `lib/src/auth/auth_types.dart:330`; [UserListResult.UserListResult declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
UserListResult(users: users, total: total, page: page, limit: limit, totalPages: totalPages);
```

## UserListResult.UserListResult.fromJson

Published `lib/src/auth/auth_types.dart:339`; [UserListResult.UserListResult.fromJson declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
UserListResult.fromJson(json);
```

## UserListResult.toString

Published `lib/src/auth/auth_types.dart:366`; [UserListResult.toString declaration](../api/auth/auth_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## UserModule.UserModule

Published `lib/src/auth/user_module.dart:33`; [UserModule.UserModule declaration](../api/auth/user_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
UserModule(_client);
```

## UserModule.list

Published `lib/src/auth/user_module.dart:38`; [UserModule.list declaration](../api/auth/user_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.list(query);
```

## UserModule.create

Published `lib/src/auth/user_module.dart:56`; [UserModule.create declaration](../api/auth/user_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.create(request);
```

## UserModule.get

Published `lib/src/auth/user_module.dart:70`; [UserModule.get declaration](../api/auth/user_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.get(id);
```

## UserModule.update

Published `lib/src/auth/user_module.dart:78`; [UserModule.update declaration](../api/auth/user_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.update(id, request);
```

## UserModule.delete

Published `lib/src/auth/user_module.dart:90`; [UserModule.delete declaration](../api/auth/user_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.delete(id);
```

## UserModule.disable

Published `lib/src/auth/user_module.dart:98`; [UserModule.disable declaration](../api/auth/user_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.disable(userId);
```

## UserModule.enable

Published `lib/src/auth/user_module.dart:107`; [UserModule.enable declaration](../api/auth/user_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.enable(userId);
```
