# Historical Flutter verification (0.7.0) — 9 December 2026

Superseded on 24 December 2026 by [0.8.0 verification](verification-0.8.0.md); results below are unchanged.

Revision 2 (9 December 2026): corrects the `preferences.list` wording (only `listAll` is project-wide and needs a trusted server key; the published package docs still say otherwise) and the `payments.md` key-only-read wording after independent review of revision 1 (PASS-WITH-CORRECTIONS); the checks below were re-run on revision 2. Revision 1 (same date, never released) had identical SDK evidence and is historical.

Status: skill synchronized to the exact published 0.7.0 artifact and verified locally; independent review pending. No live provider, backend, Production, publishing or global skill installation was performed.

The exact pub.dev `superso_flutter_sdk` 0.7.0 archive SHA-256 is `0bacc4c459e5fc927b75804777918f975b4e19a4e8e88340c2e447aaee7a52ae` (210,541 bytes, 71 files), published `2026-12-08T19:47:01.466982Z`; the release repository commit is `b101644` (pub.dev records no git head; published `lib/` 53/53 files byte-identical to the canonical source). [Provenance](../inventories/provenance.json) records registry metadata and every package file digest. Both fixtures resolve the SDK from pub.dev at that digest (`pubspec.lock`).

| Actual check | Result |
|---|---|
| Dart analyzer extraction from exact published lib | 53 library files; 353 root exports; 1,081 explicit public callables (576 methods, 377 constructors, 91 getters, 32 functions, 5 operators) |
| HTTP | 207 direct SDK sites; 259 fixed dispatch rows plus one dynamic CDN row; 256 unique fixed verb/path shapes |
| Regenerated inventories, references, coverage report and route adapters | Byte-identical to the skill sources |
| Local Markdown links, JSON inventories, route/public-operation reconciliation (`audit.py`) | 1,540 links / 18 inventories at the final run; pass |
| Strict `flutter analyze --no-pub` on main examples | Pass, no issues |
| Main fixture `flutter test --no-pub --reporter expanded` | 44/44 passed, injected HTTP and loopback socket only |
| Separate acceptance fixture analysis/tests | No analysis issues; 8/8 tests passed |
| Published package tests run in copied disposable fixture | 290/290 passed |
| Toolchain | Flutter 3.38.5, Flutter Dart 3.10.4, macOS arm64 |

New 0.7.0 test (`notifications_test.dart`) covers: device registration and push preference update without `userId`; `preferences.get()`/`reset()` without a query or body user; `categories()` with and without `userId`; `preview` body; `languages`; `channels.list`/`get`; `getEventTemplates` with an encoded id; `testEvent` with `dryRun: true`; `queue.retry` POST with an encoded id; and `ValidationError` without a request for an empty `deviceId` or `recipientId`. These prove SDK request construction and decoding against mocks only.

[Coverage report](coverage-report.md) separates methods, HTTP dispatches, normalized routes and socket units. All HTTP operation adapters compile. The generated callable catalog documents all 1,081 declaration shapes; most individual local helpers/models are source-inventoried, not independently runtime exercised. Changes between exact published 0.6.0 and 0.7.0 are summarized in [migration](../references/migration-0.7.0.md): eight new notification routes, optional `userId` on user-scoped preferences and devices, and earlier id validation.

Reproduce using [verify.sh](../scripts/verify.sh) with a new scratch directory beneath the caller's authorized workspace. It downloads and verifies the exact public package, regenerates catalogs and compares them, analyzes pinned fixtures, and runs mocks and published tests. It neither starts a backend nor contacts payment/identity/delivery providers.

Unverified: real OAuth provider/redirect setup, real email/SMS, server authorization enforcement (policies, role collections, trusted server keys, report-only vs enforced, `payments.merchant`, order ownership, inbox/preferences/device ownership, `PROTECTED_TARGET`, owner-ruled realtime subscriptions, payment-read 404), real notification delivery from `testEvent`, backend acceptance of encoded ids, alternate Flutter versions, web builds/CORS, native device capture/WebRTC, real storage/network and payments. Historical [0.6.0](verification-0.6.0.md), [0.5.4](verification-0.5.4.md), [0.5.3](verification-0.5.3.md) and [0.5.2](verification-0.5.2.md) evidence is preserved.
