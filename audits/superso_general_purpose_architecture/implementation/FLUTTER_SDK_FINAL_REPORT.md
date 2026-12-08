# Flutter SDK final report — `superso_flutter_sdk`

**Final published version: 0.6.0** (pub.dev `latest`, release repository `a2f236e`, archive SHA-256 `36af7da0…`).

| Version | Source commit (superso_live) | Release repo | Content | Tests |
|---|---|---|---|---|
| 0.5.3 | `f98ed53` | `97b0174` | canonical base URL contract, base validation, id encoding, error envelope, inbox click POST, phantom methods deprecated | 248 |
| 0.5.4 | `8a945f5` | `d807fc4` | `PaymentOrderRef`, `idempotencyKey`, Stripe refund key per call, `idempotentReplay`, `PaymentErrorCodes`, payment errors keep `backendCode` | 253 |
| 0.6.0 | `a62c4f7` | `a2f236e` | same contract as JS 0.6.0: strict base URL (+ opt-out), removed queue/logs, `auth.users.create(CreateUserRequest)`, `auth.devices`, typed policy errors (subtypes of `PermissionError`/`AuthenticationError`), `AuthorizationErrorCodes`, token-scoped inbox; `POLICY_UNAVAILABLE` passes through as `ServerError` | 275 |

Every publication: `flutter test`, `dart analyze lib` (0 errors/warnings), `dart pub publish --dry-run` (0 warnings) in the release checkout; GitHub push before publication; published archive `lib/` and `pubspec.yaml` identical to the release commit; fresh external package passes (0.6.0 against Staging with real HTTP). Details: [PUB_DEV_PUBLICATION_REPORT](PUB_DEV_PUBLICATION_REPORT.md).

Intentional idiomatic differences: typed request object `CreateUserRequest` vs JS options object; lowerCamel constant names; plain 403s rethrown as `PermissionError`.
