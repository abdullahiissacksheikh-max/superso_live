# pub.dev publication report

## superso_flutter_sdk 0.5.3 (ARCH-05) — 2026-12-08

| Item | Evidence |
|---|---|
| Owner approval | chat, 2026-12-08 ("Approve 0.5.3 release") |
| Source | `superso_live` `f98ed53` (`superso_flutter_sdk/`), synchronized to the release repository `superso_flutter_sdk` as `97b0174` "Release v0.5.3" (parent `a903523` = 0.5.2) |
| Checks in the release checkout | `flutter test` 248/248; `dart pub publish --dry-run` 0 warnings; `dart analyze lib` 0 errors/warnings (pre-existing infos only) |
| GitHub push | before publication; `origin/main = 97b0174` |
| Publication | existing owner-authorized method: `flutter pub publish --force` from the release checkout with the publisher credentials already on this machine → "Successfully uploaded … version 0.5.3" |
| Registry | pub.dev `latest = 0.5.3`; archive SHA-256 `92f835f2ab8473ec…` |
| Artifact = source | downloaded archive `lib/` and `pubspec.yaml` identical to `97b0174` |
| Clean install | fresh Flutter package: `flutter pub add superso_flutter_sdk:0.5.3` → test passes: `GET /v1/payment/gateway`, `POST /v1/payment/purchase`, `GET /v1/stripe/payment-intents/pi`, `POST /v1/notifications/inbox/n1/click`; invalid base → `ConfigurationError` |

## superso_flutter_sdk 0.5.4 (ARCH-07) — 2026-12-08

| Item | Evidence |
|---|---|
| Owner approval | chat, 2026-12-08 ("Approve ARCH-07 release") |
| Review | independent AI review PASS-WITH-CORRECTIONS — Flutter CHANGELOG idempotency wording corrected before release |
| Source | `superso_live` `8a945f5` (`superso_flutter_sdk/`), synchronized to the release repository as `d807fc4` "Release v0.5.4" (parent `97b0174`) |
| Checks in the release checkout | `flutter test` all passed (253); `dart analyze lib` 0 errors/warnings; `dart pub publish --dry-run` 0 warnings |
| GitHub push | before publication; `origin/main = d807fc4` |
| Publication | established method `flutter pub publish --force` → "Successfully uploaded … version 0.5.4" |
| Registry | pub.dev `latest = 0.5.4`; archive SHA-256 `150513e073375cc1…` |
| Artifact = source | archive `lib/` and `pubspec.yaml` identical to `d807fc4` |
| Clean install | fresh package `flutter pub add superso_flutter_sdk:0.5.4`: test passes — purchase URL `/v1/payment/purchase` with `order`, `idempotentReplay`, Stripe refund `Idempotency-Key`, `PaymentErrorCodes` |

## superso_flutter_sdk 0.6.0 (ARCH-10) — 2026-12-08

| Item | Evidence |
|---|---|
| Owner approval | chat, 2026-12-08 ("Approve D and 0.6.0") |
| Review | independent AI review PASS-WITH-CORRECTIONS — applied (isAuthorizationPolicyError parity, POLICY_UNAVAILABLE pass-through, media wrapper, changelog) |
| Source | `superso_live` `a62c4f7` (`superso_flutter_sdk/`), synchronized to the release repository as `a2f236e` "Release v0.6.0" |
| Checks in the release checkout | `flutter test` all passed (275); `dart analyze lib` 0 errors/warnings; `dart pub publish --dry-run` 0 warnings |
| GitHub push | before publication; `origin/main = a2f236e` |
| Publication | `flutter pub publish --force` → "Successfully uploaded … version 0.6.0" |
| Registry | pub.dev `latest = 0.6.0`; archive SHA-256 `36af7da0bf78cdf4…`; `lib/` and `pubspec.yaml` identical to `a2f236e` |
| Fresh external package | new Flutter package depending only on `superso_flutter_sdk: 0.6.0`, real HTTP against local Staging: pass ([result](evidence/external_flutter060_staging_result.json), [test](evidence/external_flutter060_test.dart)) — same flows as the JS external test |

## superso_flutter_sdk 0.7.0 (2026-12-08)

Release repo `abdullahiissacksheikh-max/superso_flutter_sdk` `a2f236e` → `8b5cd29` ("Release v0.7.0"), pushed before publication. `flutter test` 290/290; `dart analyze` 0 errors/warnings; `flutter pub publish --dry-run` 0 warnings; `flutter pub publish --force` uploaded at 2026-12-08T19:47Z (archive sha256 `0bacc4c459e5fc92…`). pub.dev API reports 0.7.0 latest; earlier versions untouched. Independent verification: fresh external package resolved 0.7.0 from pub.dev (lock-file hash recorded) and its test passed against Staging ([result](evidence/external_flutter070_staging_result.json)).
