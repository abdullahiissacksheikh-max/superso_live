# Superso SDK 0.5.2 candidate skill addendum

> Historical candidate guidance: this addendum predates the released OAuth handoff and SDK0.5.2. Its 501/disabled/unpublished descriptions are preserved history, not current instructions. Use [auth service](docs/services/auth.md), [release registry](releases/RELEASE_REGISTRY.md) and [current provider handover](AUTH_VNEXT_RELEASE_HANDOVER.md#live-provider-verification-still-open-after-release-34d0d57) for later evidence; this file does not update installed skills.

This is a local release-review addendum for the two supplied v0.5.1 SDK skill archives. It does not alter the installed or archived skills and must not be published before backend rollout and owner review.

## Both official SDKs

- Keep the v0.5.1 `/v1/auth/*` and `/v1/users/*` method/path list and token envelope. OTP codes remain strings. There is no new email OTP login method.
- Email linking through `email.change` may omit the current password only for a phone-only account with a recently reauthenticated session; existing email/password accounts still send the password. Confirmation requires the actor-bound email code.
- Email registration, first phone login and profile patch may include project-defined `metadata`. Unknown, owner-only and reserved authorization fields are rejected. Public user responses include only visible metadata and an optional owner-managed `role` label; role does not grant authority.
- A `users:admin` key is required in addition to read/write/delete permission for all `/v1/users/*` administration. Use only from a trusted server. Never ship that key in web or mobile clients.
- Policy 403 and throttle 429 errors expose backend `error` code and optional `retry_after`. Display bounded guidance; never automatically repeat a paid OTP request.
- Google/Facebook URL builders remain unusable against the current 501 backend OAuth stubs. Browser navigation cannot supply the required project key header. Do not advertise OAuth readiness.
- Hormuud send is disabled by the backend pending verified billing, tariff, balance and reservation integration. Do not infer live delivery from a configured integration row.

## JavaScript/TypeScript source

Candidate implementation and tests: `supersosdk/src/auth/`, `supersosdk/src/errors/SupersoError.ts`, `supersosdk/tests/auth-vnext-contract.test.ts`. Run `npm run typecheck && npm test`. README and CHANGELOG contain migration examples.

## Flutter source

Candidate implementation and tests: `superso_flutter_sdk/lib/src/auth/`, `superso_flutter_sdk/lib/src/errors/superso_error.dart`, `superso_flutter_sdk/test/auth_vnext_candidate_test.dart`. Run `flutter test`. README and CHANGELOG contain migration examples.
