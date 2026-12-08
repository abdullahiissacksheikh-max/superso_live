# Proposed implementation plan — SDK 0.5.3 and related corrections

**Status: proposal only. Nothing here has been implemented.** Each work item needs the owner's approval and then follows the mandatory workflow (task registration → Development → same-candidate Staging → owner release approval → separately authorized Production/publication). Impact is recorded independently for backend, JS SDK, Flutter SDK, JS skill and Flutter skill.

## Release 1 — SDK 0.5.3 patch (both SDKs; no backend change)

| # | Change | Fixes | JS SDK | Flutter SDK | Tests to add |
|---|---|---|---|---|---|
| 1 | Use unversioned paths in the 19 payment/Stripe requests (`/payment/...`, `/stripe/...`) | AUD-001 | patch | none | URL-contract test: every public request method with base `https://h/v1` produces exactly one `/v1/` and no `//` after the host |
| 2 | Validate `baseUrl`: parse as URL, require http/https, reject query/fragment and whitespace-only/padded values (Flutter accepts `'   '` today), strip all trailing slashes, warn (do not fail) if the path does not end with `/v1` | AUD-011 | patch | patch | table test of the 10 base variants in [UNIFIED_BASE_URL_AUDIT](UNIFIED_BASE_URL_AUDIT.md) |
| 3 | `encodeURIComponent` for `auth.users.get/update/delete` ids | AUD-010 | patch | none | `users.get('../x')` → `/users/..%2Fx` |
| 4 | Flutter `inbox.click` → `POST` | AUD-009 | none | patch | verb assertion |
| 5 | Notification queue `statistics`/`worker`/`history`/`get(id)` **and `notification.logs()`** (both SDKs): mark deprecated, throw a typed "owner-only" error without a network call (or remove in the next minor) | AUD-008 | patch | patch | no request issued |
| 6 | Require `referenceId` for purchase/preauthorize/HPP purchase client-side | AUD-016 | patch | patch | validation tests |
| 7 | Keep the backend error code: expose `backendCode` (and `requiredPermission` when present) on `SupersoError` | AUD-013 | patch (additive) | patch (additive) | 403 `INSUFFICIENT_PERMISSIONS` round-trip |

Prerequisite (AUD-021): build JS 0.5.3 from a commit whose history contains the published `d2ef19d`.

Versioning: both SDKs 0.5.3 (backward-compatible fixes; item 5 changes behaviour of already-broken methods only). Compatibility note for integrators who followed the skill's two-client workaround: after 0.5.3 the payment client must use the same `/v1` base as everything else; an unversioned base will trigger the new warning and 404s, exactly as other modules do today.

Skills (revision 2 for each 0.5.3 skill): remove the two-instance workaround and the `/v1/v1` mock (AUD-002); fix the Flutter skill's `PATCH` click (`skills/superso-flutter-sdk/references/http/notification.md:25`, `references/notifications.md:29`, manifest `http-176`) and both skills' queue/logs claims (`skills/superso-flutter-sdk/references/notifications.md:35-36`, `skills/superso-sdk/references/notifications.md:13`); correct `docs/payment-gateways/stripe.md:283,351` raw-HTTP base convention; document 0.5.2 → 0.5.3 migration, add the 403 `details` shape, and document the user-admin server-key pattern. Re-run `manage_skills.py validate/pack/verify-dist` against the exact published 0.5.3 archives.

Acceptance: both SDK suites green with the new tests; the URL harnesses from this audit re-run against the 0.5.3 candidates show 0 `/v1/v1`; Staging smoke with a sandbox gateway (no real money) for `payment.gateway.get` and `payment.status`.

## Release 2 — Backend and dashboard (separate task, owner approval, Staging first)

| # | Change | Fixes | Migration | SDK impact |
|---|---|---|---|---|
| 8 | Dashboard: separate "Server key — user administration" flow creating `read,write,delete,users:admin`, requiring Allowed IPs, forbidding Allowed Domains, with expiry and a warning; verify/configure `TRUSTED_PROXIES` so Allowed IPs see the real client IP behind Nginx | AUD-004 | none | none |
| 9 | New exact scope `payments:server` required (in addition to `write`) for refund, reversal, commit, cancel, capture and Stripe refund; transition period with dashboard warning and a per-project opt-in before enforcement | AUD-006 | data: add scope to existing server keys before enforcement | docs only (both skills) |
| 10 | WaafiPay idempotency: unique `(project_id, operation, reference_id)` (partial, non-empty) with replay of the stored result, or `Idempotency-Key` header | AUD-007 | yes (index; check existing duplicates first) | optional header support (minor) |
| 11 | Accept `?api_key=` only on `/v1/realtime` and `/v1/media/signal` | AUD-012 | none | none (no SDK REST call uses it) |
| 12 | `UserHandler.Update`: map `ErrUserNotFound` to 404 (`notFound`) instead of `domainError` 422 | AUD-019 | none | none |
| 13a | Stripe refund idempotency key includes a refund-specific id | AUD-022 | none | none |
| 13 | Build artifacts outside the VPS source tree so binaries report `vcs.modified=false` | AUD-018 | none | none |

## Release 3 — Design (ADR first)

14. Application-admin capability (AUD-005): owner-granted, revocable, audited capability on an end user; enforced by a middleware that requires project key + that user's access token; limited to list/search/read/update metadata/disable/enable within the project; never derived from `role` or user-editable metadata. Both SDKs gain documentation, not new methods (the existing `auth.users.*` would work with the user's token).
15. Short-lived WebSocket tickets (AUD-012).
16. Shared contract fixture: generate the `/v1` route table (verb + path) from the backend and assert in both SDK suites that every SDK request matches a route (would have caught AUD-001, AUD-008, AUD-009).

## Immediate owner actions (no code)

- Issue a server-only `users:admin` key for Miftax's server (IP-restricted, no domains) through the owner API, and have Miftax call `/v1/users/*` only from its server (see [USERS_ADMIN_AUTHORIZATION_AUDIT](USERS_ADMIN_AUTHORIZATION_AUDIT.md#recommendation)).
- Ask the Miftax maintainer to check the payment client's `baseUrl` variable (see [MIFTAX_ROOT_CAUSE_REPORT](MIFTAX_ROOT_CAUSE_REPORT.md)).
- Update `PROJECT_STATUS.md`, `work/tasks/PLAT-03.md`, `docs/security/security.md`, `docs/services/auth.md` to the verified Production state (AUD-017).
