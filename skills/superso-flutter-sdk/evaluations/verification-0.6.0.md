> Historical 0.6.0 verification, preserved 2026-12-08. It does not verify 0.7.0. See [current verification](verification-0.7.0.md).

# Current Flutter verification — 8 December 2026

Status: skill synchronized to the exact published 0.6.0 artifact and verified locally; independent review pending. No live provider, backend, Production, publishing or global skill installation was performed.

The exact pub.dev `superso_flutter_sdk` 0.6.0 archive SHA-256 is `36af7da0bf78cdf47338676331847522d08ecbf4a035485222874c3d4c8bd2c0` (204,186 bytes, 70 files), published `2026-12-08T13:55:01.595616Z`; the release repository commit is `a2f236e` (pub.dev records no git head). [Provenance](../inventories/provenance.json) records registry metadata and every package file digest. Both fixtures resolve the hosted version and lockfile digest, with no path override or product SDK edits. The published `lib/**/*.dart` files (53) are byte-identical to the canonical SDK source at inspection.

| Actual check | Result |
|---|---|
| Dart analyzer extraction from exact published lib | 53 library files; 347 root exports; 1,055 explicit public callables |
| Regenerated inventories, references, coverage report and route adapters | Byte-identical to the skill sources |
| Strict `flutter analyze --no-pub` on main examples | Pass, no issues |
| Main fixture `flutter test --no-pub --reporter expanded` | 43/43 passed, injected HTTP and loopback socket only |
| Separate acceptance fixture analysis/tests | No analysis issues; 8/8 tests passed |
| Published package tests run in copied disposable fixture | 275/275 passed (includes the new `sdk_060_test.dart`) |
| Toolchain | Flutter 3.38.5, Flutter Dart 3.10.4, macOS arm64 |

New 0.6.0 tests cover `auth.users.create` (contact validation before any request, `full_name` wire, `PolicyDeniedError.policy` and the example's mapping), `auth.devices` list/trust/untrust with an encoded id, the strict versioned base URL (`ConfigurationError`; `allowUnversionedBaseUrl` proxy opt-out accepted), inbox batch calls without `user_id`, `PolicyDeniedError` passing through the notification wrapper, `FORBIDDEN_USER` as `PermissionError`, and `TrustedKeyRequiredError` from a payment refund. The removed queue/logs methods no longer compile and are absent from the inventory. Mocks prove SDK wire/error mapping only, not live policy enforcement.

[Coverage report](coverage-report.md) separates methods, HTTP dispatches, normalized routes and socket units. All HTTP operation adapters compile. The generated callable catalog documents all 1,055 declaration shapes; most individual local helpers/models are source-inventoried, not independently runtime exercised. Changes between exact published 0.5.4 and 0.6.0 are summarized in [migration](../references/migration-0.6.0.md); the authorization guidance is in the [authorization model](../references/authorization.md).

Reproduce using [verify.sh](../scripts/verify.sh) with a new scratch directory beneath the caller's authorized workspace. It downloads and verifies the exact public package, regenerates catalogs and compares them, analyzes pinned fixtures, and runs mocks and published tests. It neither starts a backend nor contacts payment/identity/delivery providers.

Unverified: real OAuth provider/redirect setup, real email/SMS, server authorization enforcement (policies, role collections, trusted server keys, report-only vs enforced, `payments.merchant`, order ownership, inbox ownership), backend acceptance of encoded ids, alternate Flutter versions, web builds/CORS, native device capture/WebRTC, real storage/network and payments. Historical [0.5.4](verification-0.5.4.md), [0.5.3](verification-0.5.3.md) and [0.5.2](verification-0.5.2.md) verification is preserved.
