> Historical 0.5.3 verification, preserved 2026-12-08. It does not verify 0.5.4, 0.6.0 or 0.7.0. See [current verification](verification-0.7.0.md).

# Flutter verification 0.5.3 — 8 December 2026

Status: skill synchronized to the exact published 0.5.3 artifact and verified locally; independent review pending. No live provider, backend, Production, publishing or global skill installation was performed.

The exact pub.dev `superso_flutter_sdk` 0.5.3 archive SHA-256 is `92f835f2ab8473ec85f99af18886692dba0b63ee83e0fd43c852c9983acba43d` (191,359 bytes, 67 files), published `2026-12-08T08:12:47.294299Z`; the release repository commit is `97b0174` (pub.dev records no git head). [Provenance](../inventories/provenance.json) records registry metadata and every package file digest. Both fixtures resolve the hosted version and lockfile digest, with no path override or product SDK edits. The published `lib/**/*.dart` files (52) are byte-identical to the canonical SDK source at inspection.

| Actual check | Result |
|---|---|
| Dart analyzer extraction from exact published lib | 52 library files; 335 root exports; 1,042 explicit public callables |
| Regenerated inventories, references, coverage report and route adapters | Byte-identical to the skill sources |
| Strict `flutter analyze --no-pub` on main examples | Pass, no issues |
| Main fixture `flutter test --no-pub --reporter expanded` | 40/40 passed, injected HTTP and loopback socket only |
| Separate acceptance fixture analysis/tests | No analysis issues; 8/8 tests passed |
| Published package tests run in copied disposable fixture | 248/248 passed (includes the new `url_contract_test.dart`) |
| Toolchain | Flutter 3.38.5, Flutter Dart 3.10.4, macOS arm64 |

New 0.5.3 tests cover `inbox.click` sending POST, the deprecated dashboard-only `queue.get/statistics/worker/history` and `logs` completing with `UnsupportedOperationError` without any request, rejection of a `..` id before dispatch, `ConfigurationError` (a `ValidationError`) for invalid base URLs including `/v1/v1`, base normalization, and one versioned client requesting `/v1/payment/gateway`. Existing tests cover auth/OAuth, database, realtime, media signaling, storage, notifications, payments, AI and widget ownership. Payment and delivery responses are local fixtures, not billing/delivery proof.

[Coverage report](coverage-report.md) separates methods, HTTP dispatches, normalized routes and socket units. All HTTP operation adapters compile. The generated callable catalog documents all 1,042 declaration shapes; most individual local helpers/models are source-inventoried, not independently runtime exercised. The six changed library files between exact published 0.5.2 and 0.5.3 are summarized in [migration](../references/migration-0.5.3.md).

Reproduce using [verify.sh](../scripts/verify.sh) with a new scratch directory beneath the caller's authorized workspace. It downloads and verifies the exact public package, regenerates catalogs and compares them, analyzes pinned fixtures, and runs mocks and published tests. It neither starts a backend nor contacts payment/identity/delivery providers.

Unverified: real OAuth provider/redirect setup, real email/SMS, server authorization enforcement, backend acceptance of POST inbox click and of encoded ids, alternate Flutter versions, web builds/CORS, native device capture/WebRTC, real storage/network and payments. Historical [0.5.2 verification](verification-0.5.2.md) is preserved.
