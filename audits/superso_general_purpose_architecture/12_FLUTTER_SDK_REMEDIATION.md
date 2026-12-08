# 12 — Flutter SDK remediation (`superso_flutter_sdk`)

Verified 2026-12-08: pub.dev latest 0.5.2 (archive SHA-256 matches); published `lib/` identical to `superso_flutter_sdk/lib`. Surface: 1035 callables, 252 endpoint rows (+2 WebSocket endpoints mapped from source). Payment paths already correct.

## 0.5.3 (Workstream A)

| # | Change | Files | Finding | Test |
|---|---|---|---|---|
| F1 | inbox click → `POST` | `lib/src/notification/notification_module.dart:189-190` | AUD-009 | verb assertion with `MockClient` |
| F2 | queue `history/get/statistics/worker` and `logs()` → `@Deprecated`, throw `UnsupportedOperationError` without a request | `notification_module.dart:836-857,865-894,1592-1600` | AUD-008 | no request issued |
| F3 | base normalization (trim, reject whitespace/scheme-less/query/fragment/userinfo), version warning via `SupersoLogger` | `lib/src/config/superso_config.dart:170-195,283-290` | AUD-011 | edge-case table |
| F4 | runtime check: purchase/HPP need `referenceId ?? invoiceId`; preauthorize `referenceId` | `lib/src/payment/payment_module.dart:149-180,496-521,543-566` | AUD-016 | validation |
| F5 | **fix** `backendCode` (reads `details['error']`, but `details` = `error.details ?? error`, `superso_http_client.dart:451-461`); align `details` contents with JS (ARCH-F14) | `lib/src/errors/superso_error.dart`, `lib/src/client/superso_http_client.dart` | AUD-013, ARCH-F14 | 403 round-trip |
| F6 | moved to 0.5.4 (after backend B): optional `idempotencyKey`, `USER_TOKEN_REQUIRED`/`IN_PROGRESS` handling, `order` reference | `payment_module.dart` | AUD-007 | header |
| F7 | shared URL-contract test generated from the backend route table | `test/contract_test.dart` (new) | parity | every request matches a `/v1` route |

## 0.6.0

Same as JS J9-J13 (strict base URL, phantom removal, `auth.users.create`, typed policy errors, payment ownership/order reference). Session/token handling: no change required (retry policy retries only idempotent verbs; tokens resolved per request, `realtime_socket.dart:291-300`).

## Equivalence rule

No JS-specific workaround is ported. Naming stays idiomatic (`sendOtp` vs `sendOTP`, flat Stripe methods vs nested JS modules, AUD-014); the parity matrix records each difference as intentional.

## Release gates

`flutter test` + `dart analyze` clean; `dart pub publish --dry-run` package listing; published by the owner-confirmed method after GitHub push and approval; clean external Flutter app installs the published version and passes the URL harness.
