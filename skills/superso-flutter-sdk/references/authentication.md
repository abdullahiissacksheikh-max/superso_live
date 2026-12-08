# Authentication and identity

Import `package:superso_flutter_sdk/superso_flutter_sdk.dart` and use `Superso(baseUrl: versionedApiUrl, apiKey: projectKey).auth`. The auth and service modules share one client and one in-memory credential store. Create a separate SDK instance for each simultaneous identity. The [Dart examples](../examples/lib/authentication.dart) use public exports and cover each request. The [mock tests](../examples/test/authentication_test.dart) verify dispatch without credentials or a live service.

## Sessions and state

Use `auth.register` or `auth.login` when your UI listens to auth state. They and `auth.me` cache the decoded user and emit a signed-in `AuthState`. `auth.logout` and `auth.deleteAccount` clear the cached user and emit `AuthState.signedOut` after successful HTTP completion. Read `auth.currentState` for initial state when using `StreamBuilder<AuthState>`. `auth.authStateChanges` is broadcast and does not replay. `AuthState` has `isSignedIn: bool` and `user: AuthUser?`. The current getter derives signed-in state from a nonempty access token, whereas the signed-in events explicitly set the flag to true. Treat the stream as app state and validate authentication through actual requests.

Email register/login and phone login automatically capture tokens without notifying the top-level auth stream. Call `await auth.me()` afterward to populate user state and notify observers. A top-level refresh updates tokens but emits no event. Direct writes through `auth.tokens`, `Superso`, or the injected client's config also emit no event. The standalone exported `SessionModule` is transport only, and its `deleteAccount()` does not clear tokens. `Superso.dispose()` closes the auth stream with the other module resources. Cancel app subscriptions when the UI/service stops consuming state.

`auth.restoreSession({required String accessToken, String? refreshToken})` stores tokens locally and emits signed-in state with a null user. When omitted, the existing refresh token stays stored. The cached user in `currentState` is also retained until another top-level user operation replaces it. Use a fresh client or explicitly reset state when switching accounts. The SDK does not persist credentials across launches. Put storage, expiry scheduling and serialized refresh in the app. `AuthTokens.expiresAtFrom(DateTime issuedAt)` computes expiry from `expiresIn` seconds. `auth.tokens` has `getAccessToken()` and `getRefreshToken()` returning `String?`, `setAccessToken(String)`, `setRefreshToken(String)`, `clearAccessToken()`, `clearRefreshToken()`, `clear()` returning `void`, and `hasAccessToken: bool`. `Superso` has equivalent individual accessors and `setApiKey(String)`.

Successful token-returning calls decode first, then capture each nonempty token independently. An empty or missing token field does not erase an old token. Capture does not test the envelope's `success` flag. Logout and refresh use the explicit optional positional token or the stored refresh token. Both reject null or empty selection with `ValidationError`. `refresh` can throw before a Future is returned, so place the call itself inside the try block. Logout clears the local pair after a fulfilled response, including one whose HTTP status is 2xx and whose envelope flag is false. Failed HTTP logout preserves the pair. Top-level delete also clears the pair after a fulfilled response. Password reset does not clear local tokens. The bundled contract describes server-side session revocation after reset, so clear app credentials and require sign-in on confirmed reset.

Evidence: `lib/src/auth/auth_module.dart`, `session_module.dart`, `session_capture.dart`, `tokens_module.dart`, `auth_types.dart`.

## HTTP conventions

Each table signature returns `Future<ApiResponse<T>>`, where the Data column is `T`. Paths are relative to the configured base URL, which must already include the API version. The client adds JSON content type, default headers, configured `x-api-key` and the current `Authorization: Bearer …` when nonempty. The latter applies to any route if set, including credential exchange. End-user operations described below use an active user token. User admin requires an appropriately scoped project key according to the package comments. The SDK sends configured credentials and the service enforces access. Bodies are JSON. Request optional fields and null query values are generally omitted.

`ApiResponse<T>` exposes `success`, `message`, typed `data`, and optional `meta`. Check `success` before using application data. The void decoder discards response data. Auth model factories coalesce missing data maps to defaults such as empty ID and provider and an empty token pair. A malformed field type can still fail decoding. Non-2xx mapping follows the shared error hierarchy. 400/422 give `ValidationError`, 401 `AuthenticationError`, 403 `PermissionError`, 404 `NotFoundError`, 409 `ConflictError`, 429 `RateLimitError`, 5xx `ServerError`, and other failures use `SupersoError`. Transport and timeout failures use `NetworkError`. Canceling an eligible request surfaces `CancelledError`. The underlying HTTP operation may continue. The shared default timeout is 30 seconds for the transport send phase. The default retry policy permits 3 total attempts on GET and DELETE auth calls for configured retryable failures. POST and PATCH are excluded by default. A 401 is never retried by the transport, and no automatic auth refresh runs on 401.

Evidence: `lib/src/client/superso_http_client.dart` (`send`, `_attempt`, `_handleResponse`, `_buildHeaders`), `lib/src/config/superso_config.dart` (`RetryPolicy`, `resolveUrl`), `lib/src/errors/superso_error.dart`, `lib/src/types/common.dart`, `lib/src/auth/auth_decoders.dart`.

## Core auth

Arguments inside braces are named. `required` marks required named arguments. Brackets mark optional positional arguments. The root-exported `SessionModule(client)` has the same core operation parameters, plus optional named `RequestOptions? requestOptions` on `register`, `login`, and `me`. Top-level `AuthModule` does not expose its private session instance or an OTP module.

| Method on `auth` | HTTP and body | Data | Credential and behavior |
|---|---|---|---|
| `register({required String email, required String password, String? name, Map<String, dynamic>? metadata, RegisterOptions? options})` | POST `/auth/register`, `{email,password,name?,metadata?,options?}` | `AuthSession` | Create user and capture session |
| `login({required String email, required String password, LoginOptions? options})` | POST `/auth/login`, `{email,password,options?}` | `AuthSession` | Capture session |
| `logout([String? refreshToken])` | POST `/auth/logout`, `{refresh_token}` | `void` | Uses explicit or stored refresh token and clears pair on fulfillment |
| `refresh([String? refreshToken])` | POST `/auth/refresh`, `{refresh_token}` | `AuthTokens` | Uses explicit or stored refresh token and captures returned pair |
| `me()` | GET `/auth/me` | `AuthUser` | Active Bearer token |
| `deleteAccount()` | DELETE `/auth/account` | `void` | Active Bearer token and irreversible account deletion |

Evidence: `lib/src/auth/session_module.dart` and `auth_module.dart`.

## Email, profile and password

| Method on `auth` | HTTP and body | Data | Credential and behavior |
|---|---|---|---|
| `email.register({required String email, required String password, String? name, Map<String, dynamic>? metadata, RegisterOptions? options})` | POST `/auth/email/register`, `{email,password,name?,metadata?,options?}` | `AuthSession` | Capture session |
| `email.login({required String email, required String password, LoginOptions? options})` | POST `/auth/email/login`, `{email,password,options?}` | `AuthSession` | Capture session |
| `email.sendVerification(String email)` | POST `/auth/email/send-verification`, `{email}` | `void` | Send numeric OTP |
| `email.verify({required String email, required String code})` | POST `/auth/email/verify`, `{email,code}` | `void` | Confirm address |
| `email.change({required String newEmail, String? password})` | POST `/auth/email/change`, `{new_email,password?}` | `void` | Bearer; password accounts require password, phone-only accounts may omit after recent sign-in; server enforces reauthentication |
| `email.confirmChange({required String newEmail, required String code})` | POST `/auth/email/confirm-change`, `{new_email,code}` | `void` | Keep the same authenticated session and submit the code |
| `email.sendOtp({required String email, String? purpose})` | POST `/auth/email/send-otp`, `{email,purpose?}` | `void` | Request generic purpose-scoped OTP |
| `email.verifyOtp({required String email, required String code, String? purpose})` | POST `/auth/email/verify-otp`, `{email,code,purpose?}` | `void` | Submit code using its original purpose |
| `profile.update(UpdateProfileRequest request)` | PATCH `/auth/profile`, serialized request | `AuthProfile` | Active Bearer token and partial update |
| `password.forgot(String email, {ForgotPasswordOptions? options})` | POST `/auth/email/forgot-password`, `{email,options?}` | `void` | Reset OTP request. Bundled comments describe neutral HTTP 200 for registered and unregistered addresses |
| `password.reset({required String email, required String code, required String newPassword})` | POST `/auth/email/reset-password`, `{email,code,new_password}` | `void` | Submit the reset code and new password |

Email verification and password reset use numeric OTPs as strings, preserving leading zeroes. Evidence: `lib/src/auth/email_module.dart`, `profile_module.dart`, `password_module.dart`.

## Email OTP is not passwordless email sign-in

The published SDK has no passwordless email OTP session-login method. `email.sendOtp` / `email.verifyOtp` verify a purpose-scoped code and return `ApiResponse<void>`; they do not return or capture an `AuthSession`. Email/password `login`, phone OTP `phone.login`, and OAuth `complete` are distinct session-producing paths. Do not invent `email.loginWithOtp` or treat verification success as a signed-in session.

## Phone OTP

Call `phone.sendOtp(phone: number, purpose: OtpPurpose.phoneLogin)` and submit the resulting user-entered code to `phone.login(phone: number, code: code)`. The bundled contract describes auto-registration of an unknown phone number. For verification without sign-in, send and verify with the same purpose. `OtpPurpose.phoneLogin`, `verifyPhone`, and `verifyEmail` are `phone_login`, `verify_phone`, and `verify_email`. `OtpPurpose.values` enumerates them. The methods also accept arbitrary purpose strings.

| Method on `auth.phone` | HTTP and body | Data | Credential and behavior |
|---|---|---|---|
| `sendOtp({required String phone, String? purpose})` | POST `/auth/phone/send-otp`, `{phone,purpose?}` | `void` | Request SMS code |
| `verifyOtp({required String phone, required String code, String? purpose})` | POST `/auth/phone/verify-otp`, `{phone,code,purpose?}` | `void` | Verify without capturing session |
| `login({required String phone, required String code, PhoneLoginOptions? options, Map<String, dynamic>? metadata})` | POST `/auth/phone/login`, `{phone,code,options?,metadata?}` | `AuthSession` | Capture session |
| `change({required String newPhone, String? password})` | POST `/auth/phone/change`, `{new_phone,password?}` | `void` | Bearer, optional password, sends OTP |
| `confirmChange({required String newPhone, required String code})` | POST `/auth/phone/confirm-change`, `{new_phone,code}` | `void` | Keep the same authenticated session and submit the code |

Evidence: `lib/src/auth/phone_module.dart`, `otp.dart`.

## Google and Facebook OAuth

Use `auth.google.start(redirectUri: callbackUri, codeChallenge: challenge)` or the equivalent Facebook helper. Both return `ApiResponse<OAuthStartResult>` (`authorizationUrl: String`, `expiresIn: int`). Open the returned URL with an app-selected browser launcher. Generate a fresh `Pkce.generateCodeVerifier()` for each flow and compute SHA-256 of its ASCII bytes with an application dependency, then `Pkce.codeChallenge(digestBytes)`. This method base64url-encodes a 32-byte SHA-256 digest; it does not hash the verifier.

The app owns safe verifier storage, its registered redirect URI and deep-link association/validation. Callback query parameters are `code` and `provider`, or `error`; do not expect access/refresh tokens in the callback URL. Call the same provider's `complete(code: code, codeVerifier: verifier)` once. Completion stores returned tokens and, when reached through `auth.google`/`auth.facebook`, emits signed-in state. Standalone provider instances emit only if an `onSession` callback is supplied. Both start and complete force `RequestOptions(disableRetry: true)` even if POST is enabled in the client's retry policy. Do not blindly repeat a single-use exchange.

`signInUrl()` remains callable but is deprecated: a browser cannot attach the required API-key header. Do not build new flows on it. The SDK has no browser launcher or deep-link dependency. See [migration](migration-0.5.2.md) and [tested PKCE example](../examples/lib/oauth.dart). Published evidence: `lib/src/auth/oauth_module.dart`, `auth_module.dart`.

## Project users

Since 0.6.0 each `auth.users` call is admitted for **a signed-in app admin allowed by the project's `users.*` policies** (`users.read`, `users.create`, `users.update`, `users.disable`, `users.delete`; all deny by default; the owner sets them under Authentication → Settings → User management access, typically with a role from your own write-protected role collection; the SDK sends the admin's access token automatically), **or a trusted server key** on your server. Legacy `users:admin` keys keep working on servers. Never a public key in a client app, and never embed a trusted or `users:admin` key. A denial is `PolicyDeniedError` (`policy` names it); an admin cannot update, disable or delete their own account here (409 `SELF_ACTION_NOT_ALLOWED`); a key-only caller without authority gets `PermissionError`. See the [authorization model](authorization.md). `ListUsersQuery` has optional `int? page, limit` and `String? search, provider, status`, with `toQuery()` mapping them to URL keys of the same names. Named statuses in the comments are `active`, `disabled`, and `unverified`. `AuthProvider` supplies `email`, `phone`, `google`, and `facebook` string constants. ID segments are percent-encoded.

| Method on `auth.users` | HTTP and body | Data |
|---|---|---|
| `list([ListUsersQuery? query])` | GET `/users`, query `page,limit,search,provider,status` | `UserListResult` |
| `get(String id)` | GET `/users/:id` | `AuthUser` |
| `update(String id, UpdateProfileRequest request)` | PATCH `/users/:id`, serialized request | `AuthUser` |
| `delete(String id)` | DELETE `/users/:id` | `void` |
| `disable(String userId)` | POST `/users/disable`, `{user_id}` | `DisabledUserResult` |
| `enable(String userId)` | POST `/users/enable`, `{user_id}` | `DisabledUserResult` |
| `create(CreateUserRequest request)` (0.6.0, `users.create`) | POST `/users`, `{email?, phone?, full_name?, password?, metadata?}` | `AuthUser`; non-empty `email` or `phone` required (`ValidationError`, no request); without `password` the user signs in via OTP or reset; duplicate → `ConflictError`, invalid email 422; the caller's session is unchanged |

## Devices of the signed-in user (0.6.0)

`auth.devices` (`DeviceModule`) needs the user's access token and acts only on that user's devices; it is unrelated to push devices in `notification.devices`. `list()` → GET `/auth/devices` → `List<AuthDevice>` (`id`, `deviceName`, `deviceType`, `os`, `platform`, `trusted`, `trustedAt`, `isCurrent`, `raw`, …); `trust(String id)` → POST `/auth/devices/:id/trust`; `untrust(String id)` → DELETE `/auth/devices/:id/trust` (both `ApiResponse<void>`; ids percent-encoded). Examples: `createUserAsAdmin`, `trustCurrentDevice` in the [auth example](../examples/lib/authentication.dart).

The bundled contract describes `users.delete` as soft deletion with server session revocation, `disable` as blocking login, and `enable` as restoring access. The auth surface has no role-management, key-management or permission-administration methods. Evidence: `lib/src/auth/user_module.dart`, `lib/src/utils/url.dart`.

## Model and wire fields

- `RegisterOptions` holds optional bools `sendWelcomeEmail`, `sendVerificationEmail`, and `sendWelcomeSms`. Wire keys match except `sendWelcomeSMS`.
- `LoginOptions` holds optional bools `sendLoginAlertEmail` and `sendLoginAlertSms`. `PhoneLoginOptions` holds optional `sendLoginAlertSms`. The wire key is `sendLoginAlertSMS`.
- `ForgotPasswordOptions` holds optional bools `sendPasswordResetEmail` and `sendPasswordResetSms`. The latter serializes as `sendPasswordResetSMS`.
- `UpdateProfileRequest` has optional strings `fullName`, `username`, `avatarUrl`, `country`, `timezone`. Wire keys are `full_name`, `username`, `avatar_url`, `country`, `timezone`. Null values are omitted, so this request model cannot express an explicit null patch.
- `AuthUser` constructor requires string `id` and `provider`. Nullable strings are `publicId`, `projectId`, `email`, `phone`, `fullName`, `username`, `avatarUrl`, `country`, `timezone`, `lastLoginAt`, `createdAt`, and `updatedAt`. Nullable bools are `verified`, `phoneVerified`, and `disabled`. JSON uses snake case for multiword names. Timestamp fields are strings.
- `AuthProfile` has required string `id` and nullable strings `fullName`, `username`, `avatarUrl`, `country`, `timezone`, `updatedAt`. `DisabledUserResult` has `id: String` and `disabled: bool`.
- `AuthTokens` has string `accessToken`, `refreshToken`, `tokenType` and int `expiresIn`. Wire keys are `access_token`, `refresh_token`, `token_type`, and `expires_in`. `AuthSession` wraps `user: AuthUser` and `tokens: AuthTokens` with access/refresh getters. Its wire payload places the token keys alongside the nested `user` object.
- `UserListResult` has `users: List<AuthUser>` and ints `total`, `page`, `limit`, `totalPages` (wire `total_pages`).

Evidence: `lib/src/auth/auth_types.dart`. Source checks establish the wire contracts and local behavior. Mock tests establish SDK transport behavior. Server-side policy and delivery effects are described by the bundled comments.

## Profile data and errors (since 0.5.2)

`AuthUser.role: String?` is an owner-assigned label, never platform permission. `AuthUser.metadata`, `AuthProfile.metadata`, and `UpdateProfileRequest.metadata` are nullable `Map<String, dynamic>`. Registration (top-level, email, standalone session) and phone login accept optional metadata. The server validates keys/values; omitted update fields remain absent. There is no SDK role-assignment or provider identity-link/unlink/list method in this published version. Do not invent one from backend-only routes.

`SupersoError.backendCode` returns the envelope `error.code` (since 0.5.3; legacy fallback `details['error']` when it is a string); `retryAfterSeconds` returns a nonnegative integer `error.retry_after`; `requiredPermission` returns `error.details.required_permission`. See [transport](transport-and-errors.md). User ids are percent-encoded and empty/`.`/`..` ids throw `ValidationError`. They are nullable getters, not automatic retry behavior. General GET/DELETE retry behavior still applies unless per-request disableRetry is set. The published comment “auth requests are never retried automatically” on the error getter is broader than transport implementation; only OAuth explicitly forces this override. See [transport](transport-and-errors.md).
