# Authentication and identity

Use `import { Superso, OtpPurpose } from "supersosdk"`. The normal entry point is `new Superso({ baseUrl, apiKey }).auth`. Supply your deployment's versioned base URL. Auth and the other SDK modules share the client and token state, so use separate `Superso` instances for separate identities on a server. Root exports include `AuthModule`, `SessionModule`, `ProfileModule`, `PasswordModule`, `EmailModule`, `PhoneModule`, `GoogleModule`, `FacebookModule`, `UserModule`, and `TokensModule`. Each constructor takes a shared `HttpClient`. You can obtain one from the public `auth.client` property when intentionally composing modules yourself. Auth exposes its six session methods directly. The underlying session property is private and there is no `auth.otp` property. Use `auth.email` and `auth.phone` for OTP operations. Evidence: `dist/index.d.ts`, `dist/src/auth/index.{js,d.ts}`, `dist/src/auth/auth.d.ts:32–55`, `dist/src/auth/auth.js:29–65`.

[TypeScript examples for every auth operation](../examples/authentication.ts) are exported functions with no top-level calls. Treat them as independent actions or explicit user-driven workflows. In particular, `sendOTP` and the following verification/login need an OTP supplied by the user after delivery.

## Shared request and error behavior

Each HTTP signature below returns `Promise<ApiResponse<T>>`, with `T` in the “Data” column. `ApiResponse<T>` declares `success: boolean`, `message: string`, `data: T`, and optional `meta: Record<string, unknown>`. The SDK forwards a parsed response on HTTP success without checking `success` or validating `data`. An empty body gets `{ success: true, message: "", data: undefined }`. Check the envelope before using the data.

The client sends `Content-Type: application/json` and configured default headers. A truthy `apiKey` attaches `x-api-key` and a truthy stored access token attaches `Authorization: Bearer …`. Routes below are appended to the configured base URL. Bodies are JSON. Only `users.list()` supplies query options. The SDK applies the shared timeout (30,000 ms by default) to the fetch phase and performs no auth request retry or automatic refresh on 401.

All HTTP routes use the same error mapping. HTTP 400/422 → `ValidationError`, 401 → `AuthenticationError`, 403 → `PermissionError`, 404 → `NotFoundError`, 409 → `ConflictError`, 429 → `RateLimitError`, 5xx → `ServerError`, other non-OK statuses → `SupersoError`. A rejected fetch maps to `NetworkError`. Auth uses the common error types. `logout()` and `refresh()` also throw `ValidationError` synchronously when no usable refresh token is available. Wrap the call and its await in the same try/catch. Evidence: `dist/src/types/common.d.ts:5–15`, `dist/src/config/SupersoConfig.js:9–18,65–72`, `dist/src/client/HttpClient.js:94–175`, `dist/src/errors/SupersoError.js:8–95`, `dist/src/auth/session.js:26–54`.

## Sessions and token lifecycle

The following methods are available on `auth` and the exported `SessionModule`. Evidence: `dist/src/auth/session.d.ts:11–33` and `dist/src/auth/session.js` lines below. “Bearer” indicates a documented authenticated action or a recommendation for operations on the current identity. Access to these routes is enforced by the service. The auth wrappers themselves attach credentials through the shared client.

| Method and parameters | HTTP route and body | Data | Behavior | JS line |
|---|---|---|---|---:|
| `register(body: RegisterRequest)` | POST `/auth/register`, body | `RegisterResponse` | Create account and capture session tokens | 14 |
| `login(body: LoginRequest)` | POST `/auth/login`, body | `LoginResponse` | Sign in and capture session tokens | 18 |
| `logout(refreshToken?: string)` | POST `/auth/logout`, `{ refresh_token }` | `null` | Revoke the supplied or stored refresh token and clear local tokens after HTTP fulfillment | 26 |
| `refresh(refreshToken?: string)` | POST `/auth/refresh`, `{ refresh_token }` | `AuthTokens` | Use the supplied or stored refresh token and capture returned token rotation | 49 |
| `me()` | GET `/auth/me` | `AuthUser` | Current user, Bearer required | 57 |
| `deleteAccount()` | DELETE `/auth/account` | `null` | Irreversible account deletion, Bearer required. Clear app and SDK session state after confirmed success | 61 |

Register and login capture tokens at both the core and email routes. Phone login and session refresh also capture tokens. The helper examines only `response.data` and stores each nonempty string token independently, leaving an existing token in place when the new field is absent or empty. It returns the original response. `logout` and `refresh` choose the explicit argument with nullish fallback to the stored refresh token and reject a falsy result. A failed logout request preserves the tokens. A fulfilled request clears both tokens even if the response envelope says `success: false`. Passing a different refresh token still clears the current instance on fulfillment. `deleteAccount()` and `password.reset()` do not clear local tokens automatically.

`auth.tokens` and `Superso` expose `setAccessToken(token: string): void`, `getAccessToken(): string | undefined`, `clearAccessToken(): void`, `setRefreshToken(token: string): void`, `getRefreshToken(): string | undefined`, and `clearRefreshToken(): void`. These work on the same in-memory state, without HTTP. Restore an application-managed session with the `accessToken` and `refreshToken` constructor options or the setters. Manage persistence, expiry timing, refresh concurrency and local cleanup in the application. `Superso.setApiKey(apiKey: string): void` updates the key used on later requests. Auth has no role/permission or API-key-management methods. User administration below is a separate project-scoped surface. Evidence: `dist/src/auth/capture.js:29–57`, `dist/src/auth/session.js:21–63`, `dist/src/auth/tokens.js:9–30`, `dist/src/config/SupersoConfig.js:9–18,32–58`, `dist/index.js:32–71`.

## Email, password and profile

The email module uses a distinct route prefix even for register/login. Use numeric OTP codes as strings. Verification sends a code and then confirms it with a second call. Generic OTP purposes let the application distinguish flows. Initiate contact changes from an authenticated session and keep that session for confirmation. The SDK documents Bearer requirements for initiation and does not enforce a token check in either wrapper. Evidence: `dist/src/auth/email.{d.ts,js}`, `dist/src/auth/password.{d.ts,js}`, `dist/src/auth/profile.{d.ts,js}`.

| Method and parameters | HTTP route and body | Data | Behavior | JS file:line |
|---|---|---|---|---|
| `email.register(body: RegisterRequest)` | POST `/auth/email/register`, body | `RegisterResponse` | Capture session | `email.js:13` |
| `email.login(body: LoginRequest)` | POST `/auth/email/login`, body | `LoginResponse` | Capture session | `email.js:17` |
| `email.sendVerification(email: string)` | POST `/auth/email/send-verification`, `{ email }` | `null` | Send verification OTP | `email.js:25` |
| `email.verify(email: string, code: string)` | POST `/auth/email/verify`, `{ email, code }` | `null` | Verify address with OTP | `email.js:32` |
| `email.change(body: ChangeEmailRequest)` | POST `/auth/email/change`, body | `null` | Start change with Bearer; password accounts require current password, recently signed-in phone-only accounts may omit it | `email.js:39` |
| `email.confirmChange(body: ConfirmEmailChangeRequest)` | POST `/auth/email/confirm-change`, body | `null` | Confirm new address using its OTP | `email.js:46` |
| `email.sendOTP(body: SendEmailOtpRequest)` | POST `/auth/email/send-otp`, body | `null` | Send a purpose-scoped code | `email.js:50` |
| `email.verifyOTP(body: VerifyEmailOtpRequest)` | POST `/auth/email/verify-otp`, body | `null` | Verify email, code and matching purpose | `email.js:54` |
| `password.forgot(email: string, options?: ForgotPasswordOptions)` | POST `/auth/email/forgot-password`, `{ email, options }` | `null` | Request reset OTP. The bundled comment describes a neutral HTTP 200 whether or not the address exists, and SMS when project policy enables it | `password.js:17` |
| `password.reset(body: ResetPasswordRequest)` | POST `/auth/email/reset-password`, body | `null` | Submit reset OTP and new password. The bundled comment describes server-side session revocation on success | `password.js:24` |
| `profile.update(body: UpdateProfileRequest)` | PATCH `/auth/profile`, body | `AuthProfile` | Patch supplied fields of current user's profile with Bearer | `profile.js:10` |

## Phone OTP and passwordless login

For login, call `phone.sendOTP({ phone, purpose: OtpPurpose.PhoneLogin })`, then `phone.login({ phone, code })` once the user supplies the code. The bundled implementation comment describes automatic registration when the number has no account. For verification without login, use `phone.sendOTP` and `phone.verifyOTP` with a matching purpose. `OtpPurpose.PhoneLogin` is `"phone_login"`, `VerifyPhone` is `"verify_phone"`, and `VerifyEmail` is `"verify_email"`. `KnownOtpPurpose` is the union of these values and the request type also accepts other strings. Evidence: `dist/src/auth/phone.{d.ts,js}`, `dist/src/auth/otp.{d.ts,js}`.

| Method and parameters | HTTP route and body | Data | Behavior | JS line |
|---|---|---|---|---:|
| `phone.sendOTP(body: SendPhoneOtpRequest)` | POST `/auth/phone/send-otp`, body | `null` | Request six-digit SMS code | 12 |
| `phone.verifyOTP(body: VerifyPhoneOtpRequest)` | POST `/auth/phone/verify-otp`, body | `null` | Verify phone, code and purpose without session capture | 19 |
| `phone.login(body: PhoneLoginRequest)` | POST `/auth/phone/login`, body | `LoginResponse` | Sign in and capture session tokens | 27 |
| `phone.change(body: ChangePhoneRequest)` | POST `/auth/phone/change`, body | `null` | Start number change with Bearer and optional password | 34 |
| `phone.confirmChange(body: ConfirmPhoneChangeRequest)` | POST `/auth/phone/confirm-change`, body | `null` | Confirm new number using its OTP | 41 |

## OAuth redirect handoff (0.5.2)

Use `createPkcePair()` from the package root. It requires `globalThis.crypto.subtle` and `getRandomValues` (secure browser context or compatible Node runtime). Keep `code_verifier` private in the initiating flow. Call `auth.google.start({redirect_uri, code_challenge})` or `auth.facebook.start(...)`, check the envelope, and open `data.authorization_url`. The redirect URI must match the project's allowlist. On callback inspect `error` before accepting `code`; complete with the same provider's `complete({code, code_verifier})`. Completion captures access and refresh tokens. Each operation posts JSON to `/auth/{provider}/start` or `/auth/{provider}/complete`; start data is `{authorization_url, expires_in}`, completion data is `AuthSession`. There are no automatic retries; completion codes are single-use. Application-owned correlation and verifier storage must bind the returned redirect to the initiating session and remove secrets after completion/failure. See [auth example](../examples/authentication.ts).

`signIn()` remains exported for compatibility but is deprecated and cannot work as a browser navigation: it cannot send `x-api-key`. Do not use it for new integrations. Evidence: `dist/src/auth/{google,facebook,pkce}.{js,d.ts}`, `OAuthStartRequest`, `OAuthCompleteRequest` and `OAuthStartResponse` in the [auth type catalog](api/auth/types.md).

## Project user administration

`auth.users` is an administrative surface. Since 0.6.0 a call is allowed for **a signed-in app admin allowed by the project's `users.*` policies** (`users.read`, `users.create`, `users.update`, `users.disable`, `users.delete`; all deny by default; the owner sets them under Authentication → Settings → User management access, typically with a role from your own write-protected role collection), **or a trusted server key** on your server. Legacy `users:admin` keys keep working on servers. Never use a public key in a client app for this, and never ship a trusted or `users:admin` key. A denial is `PolicyDeniedError` (`error.policy`); an admin acting on their own account with update/disable/delete gets 409. Profile `role` labels do not grant API or platform permissions. The SDK does not check key scopes or policies. See the [authorization model](authorization.md). `list` serializes `ListUsersQuery` with `URLSearchParams` and skips undefined or null fields. `get`, `update` and `delete` percent-encode the ID (empty/`.`/`..` → `ValidationError`). Evidence: `dist/src/auth/user.{d.ts,js}`, `dist/src/utils/url.js:6–15`.

| Method and parameters | HTTP route and body | Data | Behavior | JS line |
|---|---|---|---|---:|
| `users.list(query?: ListUsersQuery)` | GET `/users`, query | `UserListResult` | Paginated project users (`users.read`) | 26 |
| `users.get(id: string)` | GET `/users/${id}` | `AuthUser` | Look up user (`users.read`) | 32 |
| `users.update(id: string, body: UpdateProfileRequest)` | PATCH `/users/${id}`, body | `AuthUser` | Update selected profile fields (`users.update`) | 36 |
| `users.delete(id: string)` | DELETE `/users/${id}` | `null` | Bundled comment describes soft deletion and session revocation (`users.delete`) | 40 |
| `users.disable(userId: string)` | POST `/users/disable`, `{ user_id: userId }` | `DisabledUserResult` | Disable login (`users.disable`) | 44 |
| `users.enable(userId: string)` | POST `/users/enable`, `{ user_id: userId }` | `DisabledUserResult` | Re-enable user | 48 |
| `users.create(body: CreateUserRequest)` (0.6.0) | POST `/users`, `{ email?, phone?, full_name?, password?, metadata? }` | `AuthUser` | Create an end user (`users.create`). Needs a non-blank `email` or `phone` (`ValidationError`, no request). Without `password` the user signs in via OTP or password reset. Duplicates 409, invalid email 422; role, verification flags and identities cannot be set. The caller's session is unchanged | 60 |

## Devices of the signed-in user (0.6.0)

`auth.devices` (`AuthDevicesModule`) needs the user's access token and acts only on that user's devices; it is unrelated to push devices in `notification.devices`.

| Method | HTTP route | Data | JS line |
|---|---|---|---:|
| `devices.list()` | GET `/auth/devices` | `AuthDevice[]` (`is_current` marks this device; `trusted`, `trusted_at`, `last_seen_at`, platform fields) | 14 |
| `devices.trust(deviceId: string)` | POST `/auth/devices/${id}/trust` | `null` | 18 |
| `devices.untrust(deviceId: string)` | DELETE `/auth/devices/${id}/trust` | `null` | 22 |

Ids are percent-encoded. Evidence: `dist/src/auth/devices.{d.ts,js}`, `AuthDevice` in the [auth type catalog](api/auth/types.md). Examples: `createUserAsAdmin`, `trustCurrentDevice` in the [auth example](../examples/authentication.ts).

## Request and response fields

Fields below are sourced from `dist/src/auth/types.d.ts:8–155`. A question mark marks an optional field. Runtime request methods generally pass these objects through without field validation.

| Request | Fields |
|---|---|
| `RegisterRequest` | `email: string`, `password: string`, `name?: string`, `metadata?: Record<string, unknown>`, `options?: RegisterOptions` |
| `RegisterOptions` | Optional boolean `sendWelcomeEmail`, `sendVerificationEmail`, `sendWelcomeSMS` |
| `LoginRequest` | `email: string`, `password: string`, `options?: LoginOptions` |
| `LoginOptions` | Optional boolean `sendLoginAlertEmail`, `sendLoginAlertSMS` |
| `UpdateProfileRequest` | Optional string `full_name`, `username`, `avatar_url`, `country`, `timezone`; optional `metadata: Record<string, unknown>` |
| `ForgotPasswordRequest` | `email: string`, `options?: ForgotPasswordOptions`. Public method takes these as positional arguments |
| `ForgotPasswordOptions` | Optional boolean `sendPasswordResetEmail`, `sendPasswordResetSMS` |
| `ResetPasswordRequest` | Required string `email`, `code`, `new_password` |
| `ChangeEmailRequest` | Required string `new_email`; optional string `password` |
| `ConfirmEmailChangeRequest` | Required string `new_email`, `code` |
| `SendEmailOtpRequest` | `email: string`, `purpose?: KnownOtpPurpose \| string` |
| `VerifyEmailOtpRequest` | `email: string`, `code: string`, `purpose?: KnownOtpPurpose \| string` |
| `SendPhoneOtpRequest` | `phone: string`, `purpose?: KnownOtpPurpose \| string` |
| `VerifyPhoneOtpRequest` | `phone: string`, `code: string`, `purpose?: KnownOtpPurpose \| string` |
| `PhoneLoginRequest` | `phone: string`, `code: string`, `options?: PhoneLoginOptions`, `metadata?: Record<string, unknown>` (first-time accounts only) |
| `PhoneLoginOptions` | `sendLoginAlertSMS?: boolean` |
| `ChangePhoneRequest` | `new_phone: string`, `password?: string` |
| `ConfirmPhoneChangeRequest` | Required string `new_phone`, `code` |
| `ListUsersQuery` | `page?: number`, `limit?: number`, `search?: string`, `provider?: string` (named values `email`, `phone`, `google`, `facebook`), `status?: string` (named values `active`, `disabled`, `unverified`) |

| Response data | Fields |
|---|---|
| `AuthUser` | Required string `id` and `provider` (named values `email`, `phone`, `google`, `facebook`). Optional string `public_id`, `project_id`, `created_at`, `updated_at`. Optional string or null `email`, `phone`, `full_name`, `username`, `avatar_url`, `country`, `timezone`, `last_login_at`. Optional `role: string`, `metadata: Record<string, unknown>`. Optional boolean `verified`, `phone_verified`, `disabled` |
| `AuthTokens`, alias `RefreshResponse` | Required string `access_token`, `refresh_token`, `token_type`. Required number `expires_in` |
| `AuthSession`, aliases `RegisterResponse` and `LoginResponse` | All `AuthTokens` fields and required `user: AuthUser` |
| `AuthProfile` | `id: string`, optional string or null `full_name`, `username`, `avatar_url`, `country`, `timezone`, `metadata?: Record<string, unknown>`, and `updated_at?: string` |
| `DisabledUserResult` | `id: string`, `disabled: boolean` |
| `UserListResult` | `users: AuthUser[]`, `total: number`, `page: number`, `limit: number`, `total_pages: number` |
| `OtpResponse` | Alias for `null` |

Interface exports `ISessionModule`, `IProfileModule`, `IPasswordModule`, `IEmailModule`, `IPhoneModule`, `IOAuthModule`, `IUserModule`, and `ITokensModule` mirror the methods in their respective sections. Evidence: `dist/src/auth/interfaces.d.ts`.

Signatures and mappings above were checked against the v0.7.0 declarations (0.6.0 added `users.create`, `auth.devices`, `CreateUserRequest`, `AuthDevice` and the users.* policy documentation; other auth surfaces unchanged from 0.5.4) and compiled runtime. Server-side effects identified as bundled comments describe the artifact's stated contract.

Metadata is project-defined data, not an authorization mechanism. Server policy controls accepted fields and visibility. `SupersoError.backendCode` reads the envelope `error.code` (legacy flat `details.error` fallback); `retryAfterSeconds` reads a finite nonnegative `error.retry_after`; `requiredPermission` reads `error.details.required_permission`. See [errors](errors.md). Missing or malformed metadata yields undefined. Respect server policy; retries and waiting belong to the application, and auth is never retried automatically.

Line numbers in manually maintained narrative tables were retained from the 0.5.1 archive where implementations are unchanged. The regenerated API/HTTP catalogs provide authoritative 0.8.0 source locations (auth sources are byte-identical to 0.7.0); the user-administration and device line numbers above are 0.6.0.

## Email OTP is not a passwordless session login

The published 0.7.0 SDK (like 0.5.2–0.6.0) has no passwordless email-OTP session-login method. `email.sendOTP` / `verifyOTP` verify a purpose-scoped code and return null data; they do not capture a login session. Email login uses the existing password-based `email.login`/`auth.login`; phone OTP login and OAuth complete are separate supported session-issuing flows. Do not invent `email.loginOTP`, infer login from verification success, or treat metadata as access control.
