# Authentication regression audit — AUDIT-01

Scope: email/password, email OTP, phone OTP, Google/Facebook OAuth handoff, provider enforcement, sessions (refresh, logout, revocation), profile, verification status — both SDKs 0.5.2 against backend `69b62a4`. Real SMS, email and OAuth providers were not contacted.

## Route ↔ SDK parity (33 `/v1/auth` routes)

| Backend route | JS 0.5.2 | Flutter 0.5.2 | Status |
|---|---|---|---|
| `POST /v1/auth/register`, `/login`, `/logout`, `/refresh`; `GET /me`; `DELETE /account` | `auth.register/login/logout/refresh/me/deleteAccount` | same names | parity |
| `PATCH /v1/auth/profile` | `ProfileModule.update` | `ProfileModule.update` | parity |
| `POST /v1/auth/email/{register,login,send-verification,verify,change,confirm-change,send-otp,verify-otp}` | `EmailModule.*` (`sendOTP`, `verifyOTP`) | `EmailModule.*` (`sendOtp`, `verifyOtp`) | parity (idiomatic casing) |
| `POST /v1/auth/email/{forgot-password,reset-password}` | `PasswordModule.forgot/reset` | same | parity |
| `POST /v1/auth/phone/{send-otp,verify-otp,login,change,confirm-change}` | `PhoneModule.*` | `PhoneModule.*` | parity |
| `POST /v1/auth/{google,facebook}/{start,complete}` (PKCE handoff, ADR-0003) | `GoogleModule/FacebookModule.start/complete` | `OAuthModule.start/complete` | parity |
| `GET /v1/auth/{google,facebook}[/callback]` | deprecated `signIn()` URL helper (`src/auth/google.ts:31-35` documents it "cannot work") | deprecated `signInUrl` | navigation only |
| `GET /v1/auth/devices`, `POST/DELETE /v1/auth/devices/:id/trust` | — | — | parity gap (AUD-015) |

All 30 SDK-called auth paths resolve to a single `/v1` in both SDKs (harness verified `auth.login`; the rest share the same `resolveUrl` path and unversioned literals — static, see [UNIFIED_BASE_URL_AUDIT](UNIFIED_BASE_URL_AUDIT.md)).

## Backend behaviour re-verified

| Area | Evidence (2026-12-08) | Result |
|---|---|---|
| Provider enforcement | Go gate includes `extauth/tests/plat03_test.go` and `TestDisabledProviderRoutesRejectBeforeSideEffects` (15 SDK routes → 403 `AUTH_PROVIDER_DISABLED`, no user/OTP/SMS side effects) | pass (gate exit 0) |
| Session revocation | AUDIT-01 matrix: access token after logout → 401 `INVALID_ACCESS_TOKEN`; refresh after logout → 401 | pass |
| Disabled user | `POST /v1/users/disable` then: existing access token → 401, login → 403, refresh → 401 | pass |
| Cross-project tokens | other project's user JWT → 401 `INVALID_ACCESS_TOKEN` on `/v1/auth/me` | pass |
| Verification status | PLAT-03 identity-based `account_status` is owner-API only; SDK `verified`/`phone_verified` unchanged (no SDK impact) | no regression |
| SDK suites | JS 187/187 (`npm test`, includes `auth-vnext-contract`, `auth-oauth-contract`); Flutter 237/237 (`flutter test`, includes `auth_oauth_test`, `auth_vnext_candidate_test`) | pass (mock transport) |

## Findings

No authentication regression found in either SDK or the backend at `69b62a4`. Related lower-severity items: AUD-013 (403 code mapping), AUD-012 (token in WebSocket URL), AUD-015 (device-trust routes not exposed). Note: the JS working tree has an uncommitted modification to `supersosdk/tests/auth-oauth-contract.test.ts` made by someone else; it was not changed and the suite passed with it.

Not verified: real email delivery (Resend), real SMS (Hormuud, Africa's Talking), real Google/Facebook consent and return URLs, device/browser storage behaviour.
