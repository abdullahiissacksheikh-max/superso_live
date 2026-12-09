> Historical 0.5.2 verification, preserved 2026-12-08. It does not verify 0.5.3, 0.5.4, 0.6.0 or 0.7.0. See [current verification](verification-0.7.0.md).

# Flutter verification for 0.5.2 — 7 December 2026

Status: implementation verified locally; independent review pending. No live provider, backend, production, publishing or global skill installation was performed.

The exact pub.dev `superso_flutter_sdk` 0.5.2 archive SHA-256 is `e51c86f4320bb56c7046ec370f3e31d8c8eb6f89e1a10cd890bf9e194582c59d`, published `2026-12-07T08:28:42.467258Z`. [Provenance](../inventories/provenance.json) records registry metadata and every package file digest. Both fixtures resolve the hosted version and lockfile digest, with no path override or product SDK edits.

| Actual check | Result |
|---|---|
| Dart analyzer extraction from exact published lib | 52 library files; 330 root exports; 1,035 explicit public callables |
| Strict `flutter analyze --no-pub` on main examples | Pass, no issues |
| Main fixture `flutter test --no-pub --reporter expanded` | 38/38 passed, injected HTTP and loopback socket only |
| Separate acceptance fixture analysis/tests | No analysis issues; 8/8 tests passed |
| Published package tests run in copied disposable fixture | 237/237 passed |
| Toolchain | Flutter 3.38.5, Flutter Dart 3.10.4, macOS arm64 |

New 0.5.2 tests cover both provider start/complete paths, PKCE encoding and invalid digest length, returned expiry/URL, request bodies, token capture and signed-in state, configured POST retry suppression, structured error getters, role/metadata decoding, three metadata registration/login paths, profile metadata, and optional email-change password omission. Existing tests cover database, realtime, media signaling, storage, notifications, payments, AI and widget ownership. Payment and delivery responses are local fixtures, not billing/delivery proof.

[Coverage report](coverage-report.md) separates methods, HTTP dispatches, normalized routes and socket units. All HTTP operation adapters compile. The generated callable catalog documents all 1,035 declaration shapes, including constructors/getters/operators/functions; most individual local helpers/models are source-inventoried, not independently runtime exercised. Constructors synthesized by Dart, implicit field accessors and inherited declarations at each subclass are excluded from the explicit denominator. Inherited contracts are linked through class signatures; declaring members are counted once. No root public extensions exist.

The 11 changed library files between exact published 0.5.1 and 0.5.2 are summarized in [migration](../references/migration-0.5.2.md). Unchanged service source bytes justify retaining detailed service/socket contracts. [Old archive disposition](../inventories/old-archive-disposition.json) records all 166 preserved-resource hashes and classifications. Historical 0.5.1 reports remain labelled and cannot establish a current pass.

Reproduce using [verify.sh](../scripts/verify.sh) with a new scratch directory beneath the caller's authorized workspace. It downloads and verifies the exact public package, regenerates catalogs and compares them, analyzes pinned fixtures, and runs mocks and published tests. It neither starts a backend nor contacts payment/identity/delivery providers. Public package/dependency retrieval requires network/cache access. Do not run `discover-skill.py` as an installation step: it only inspects an already installed skill and is retained for optional discovery verification.

Unverified: real OAuth provider/redirect setup and deep-link platform association, real email/SMS, server authorization enforcement, alternate Flutter versions, web builds/CORS, native device capture/WebRTC, real storage/network and payments. Published-package mock tests add coverage but do not prove those conditions. Examples must be adapted to app-owned lifecycle and registered redirect settings.

Full verifier completed twice successfully, including exact archive integrity and byte-for-byte generated inventory/reference comparisons. Repository read-only documentation validation passed with no errors/warnings at the final checkpoint. Independent-review feedback added explicit email OTP session boundaries and private-note server ownership/cross-user database and realtime negative recipes; those server checks remain unexecuted.
