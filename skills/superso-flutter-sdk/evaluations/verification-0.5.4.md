> Historical 0.5.4 verification, preserved 2026-12-08. It does not verify 0.6.0. See [current verification](verification-0.6.0.md).

# Flutter verification — 0.5.4, 8 December 2026

Status: skill synchronized to the exact published 0.5.4 artifact and verified locally; independent review pending. No live provider, backend, Production, publishing or global skill installation was performed.

The exact pub.dev `superso_flutter_sdk` 0.5.4 archive SHA-256 is `150513e073375cc1d32d79d9812decf9be26ea718f174089032e7a4d55b6f272` (195,011 bytes, 68 files), published `2026-12-08T08:56:55.489569Z`; the release repository commit is `d807fc4` (pub.dev records no git head). [Provenance](../inventories/provenance.json) records registry metadata and every package file digest. Both fixtures resolve the hosted version and lockfile digest, with no path override or product SDK edits. The published `lib/**/*.dart` files (52) are byte-identical to the canonical SDK source at inspection.

| Actual check | Result |
|---|---|
| Dart analyzer extraction from exact published lib | 52 library files; 338 root exports; 1,045 explicit public callables |
| Regenerated inventories, references, coverage report and route adapters | Byte-identical to the skill sources |
| Strict `flutter analyze --no-pub` on main examples | Pass, no issues |
| Main fixture `flutter test --no-pub --reporter expanded` | 41/41 passed, injected HTTP and loopback socket only |
| Separate acceptance fixture analysis/tests | No analysis issues; 8/8 tests passed |
| Published package tests run in copied disposable fixture | 253/253 passed (includes the new `payment_054_test.dart`) |
| Toolchain | Flutter 3.38.5, Flutter Dart 3.10.4, macOS arm64 |

New 0.5.4 tests cover `order: PaymentOrderRef(...)` sent as `order: {collection, doc_id}` with no client amount, `PaymentResult.idempotentReplay`, explicit `Idempotency-Key` on `hpp.refund` and `stripe.createRefund`, the automatic 32-hex key on `createRefund` without a key, `403 TRUSTED_KEY_REQUIRED` and `422 ORDER_NOT_PAYABLE` read through `backendCode`/`PaymentErrorCodes` (the latter a `PaymentError`, not `GatewayNotConfiguredError`), and amount-or-order validation. Existing tests cover auth/OAuth, database, realtime, media signaling, storage, notifications, payments, AI and widget ownership. Payment and delivery responses are local fixtures, not billing/delivery proof, and do not prove server enforcement of `payments:server`, order ownership or write protection.

[Coverage report](coverage-report.md) separates methods, HTTP dispatches, normalized routes and socket units. All HTTP operation adapters compile. The generated callable catalog documents all 1,045 declaration shapes; most individual local helpers/models are source-inventoried, not independently runtime exercised. The three changed library files between exact published 0.5.3 and 0.5.4 are summarized in [migration](../references/migration-0.5.4.md).

Reproduce using [verify.sh](../scripts/verify.sh) with a new scratch directory beneath the caller's authorized workspace. It downloads and verifies the exact public package, regenerates catalogs and compares them, analyzes pinned fixtures, and runs mocks and published tests. It neither starts a backend nor contacts payment/identity/delivery providers.

Unverified: real OAuth provider/redirect setup, real email/SMS, server authorization enforcement (including `payments:server` and order ownership), backend acceptance of POST inbox click and of encoded ids, alternate Flutter versions, web builds/CORS, native device capture/WebRTC, real storage/network and payments. Historical [0.5.3](verification-0.5.3.md) and [0.5.2](verification-0.5.2.md) verification is preserved.
