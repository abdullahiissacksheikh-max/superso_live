# Superso Auth vNext: SDK compatibility audit

Baseline repository commit: `c167bcec7dc8513112422670799d89e9ddd05414` (2026-12-03). This is an offline source and mock-contract audit, not proof of production behavior.

## Provenance

The exact timestamped filenames cited in the mission were not present on disk. The supplied equivalents were inspected:

| Archive | SHA-256 | Actual source |
| --- | --- | --- |
| `/Users/abdullahi/Downloads/superso-sdk-v0.5.1.zip` | `d54914f1fb2dc931ca8fbf07e95d4dfa10dd441b55e3525b764d85b49cac35e0` | `supersosdk/`, `package.json` version 0.5.1 |
| `/Users/abdullahi/Desktop/superso-flutter-sdk-v0.5.1.zip` | `ef8fb602b5bf3f95085e9905b4e74d3f0bdb88ef2b35b943d368b831fb60e737` | `superso_flutter_sdk/`, `pubspec.yaml` version 0.5.1 |

Both archives are **skills**, not publishable SDK source. Reviewed each `SKILL.md`, `references/authentication.md`, `references/http/auth.md`, transport/errors, examples, inventories and evaluation limits. The source trees are checked in to this repository. Published npm/pub.dev identity was documented by the skills but was not independently fetched here.

## Contract and behavior

Both v0.5.1 SDKs expose the same 28 authentication/user HTTP dispatches listed in the mission, plus Google and Facebook URL builders. The backend registers all 28 routes under `/v1` in `backend/internal/modules/extauth/routes/extauth_routes.go`. This establishes path parity only; several backend features remain to be implemented or tested in the current mission.

| Topic | JS/TS 0.5.1 | Flutter 0.5.1 | Consequence |
| --- | --- | --- | --- |
| Email/core register and login | Captures response access and refresh tokens | Captures tokens and updates auth state | Preserve current success envelope and token names. |
| Phone login | `auth.phone.sendOTP({phone,purpose: OtpPurpose.PhoneLogin})`, then `login({phone,code})` | `auth.phone.sendOtp(phone: ..., purpose: OtpPurpose.phoneLogin)`, then `login(phone: ...,code: ...)` | Codes must remain strings to preserve leading zeroes; phone login auto-registration is a backend policy decision. |
| OTP verify without login | Purpose-scoped verify; no session capture | Purpose-scoped verify; no session capture | Do not return or capture a login session from verification. |
| Existing contact change | `email.change/confirmChange`, `phone.change/confirmChange` | Equivalent named methods | They can cover contact linking only after backend safely supports passwordless reauthentication and verified first-time addition. |
| OAuth | Builders return `/auth/google` or `/auth/facebook` URL; no fetch | Same, no fetch | Browser navigation cannot attach the required `x-api-key` header. Backend OAuth handlers are currently stubs. Do not claim working OAuth or embed a privileged key in a URL. |
| 403 and 429 | `PermissionError` and `RateLimitError` | Same classes | Both can handle policy rejection and throttling without a new SDK method. Neither currently exposes `Retry-After` header as a typed field. |
| Retry | No automatic auth retry or refresh on 401 | Shared default retry excludes POST/PATCH | OTP sends and credentials are not automatically resent. |
| User administration | `auth.users.*` with project key | Equivalent | Must remain trusted-server-only until key scopes are separated. |
| User model | Optional nonidentity profile fields; required `id` and `provider` | Same decoding requirement | Additive response fields are ignored by 0.5.1, but typed access to roles/metadata needs a future additive SDK candidate. |

### Critical public key boundary

The baseline backend required the same project `write` key for public `/v1/auth/register`, `/login`, email/phone OTP and privileged `/v1/users/disable`, `/enable`, `PATCH /users/:id`. A client-held key therefore had excess project authority despite being authenticated. The local upgrade preserves the existing key lifecycle and read/write/delete hierarchy, but adds an exact `users:admin` scope to all `/v1/users/*` routes. An ordinary client key cannot inherit it through `write` or `delete`. Existing server callers must obtain an owner-issued privileged key; it must never be embedded in browser/mobile apps. Other SDK services still use their existing project key contracts.

### SDK version decision

**0.5.2 unpublished candidates are prepared in both source trees** because metadata, role response typing, passwordless verified email linking and typed policy error fields are public contract additions. Existing 0.5.1 method paths and success envelopes remain valid. The local JS suite passes 180 tests and the Flutter suite 230. TypeScript typecheck and npm pack dry run pass. Flutter publish dry run stops only because the worktree is intentionally uncommitted; analyzer has info-level baseline lints, no errors. These candidates are not published and cannot make the backend OAuth stubs operational.

Migration: continue using 0.5.1 for unchanged calls. For metadata and passwordless email linking, adopt the reviewed 0.5.2 candidate after backend deployment. Browser/mobile apps use ordinary project keys and never call `/v1/users/*`; server-side admin jobs need a newly issued `users:admin` key with the necessary read/write/delete action permission. A 403 `AUTH_PROVIDER_DISABLED` or 429 OTP limit response is surfaced as a typed SDK error with backend code and retry metadata; callers should show feedback and must not automatically retry OTP sends. Both repository READMEs and CHANGELOGs document examples. Supplied v0.5.1 skill archives remain immutable provenance evidence; a release-specific skill addendum is in `AUTH_SDK_V052_SKILL_ADDENDUM.md` for owner review before any published skill change.

## Baseline commands and results

| Command | Result |
| --- | --- |
| `cd supersosdk && npm run typecheck && npm test` | Passed: 175 tests, 0 failed. |
| `cd superso_flutter_sdk && flutter test --reporter compact` | Passed: 225 tests, 0 failed. |
| `cd superso_flutter_sdk && flutter analyze` | Exited 1 on 81 existing info-level lint findings (full baseline analyzer is not clean). No analyzer errors were reported. |

These tests are local SDK tests with mock transport. They do not establish live OTP delivery, production policy, or upgraded-backend end-to-end compatibility. The final acceptance report must separately record a local backend fixture for both SDKs, including 403/429 errors, response decoding, token lifecycle and all 28 route shapes.

## Update 2026-12-04
Published latest is 0.5.1 on npm and pub.dev; local manifests are unpublished 0.5.2. No endpoint was removed or renamed, and no SDK source change was needed for this continuation (examples only). New API keys use `superso_dev_` / `superso_live_`; neither SDK parses prefixes. OAuth URL builders remain non-functional. The Flutter pubspec `repository` points to a different repository than the git origin; fix before publishing. `supersosdk/` still contains a stale Flutter copy (not packed by npm).
