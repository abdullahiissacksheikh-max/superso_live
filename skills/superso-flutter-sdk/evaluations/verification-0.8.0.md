# Current Flutter verification — 24 December 2026

Status: skill revision 2 (revision 1 had identical SDK evidence; revision 2 regenerates the media room event catalog for all 105 names and points example evidence at this record) synchronized to the exact published `superso_flutter_sdk` 0.8.0 artifact and verified locally; independent review pending. No live provider, Production request, publishing or global skill installation was performed by this verification. **Functions and Media are NOT available on superso.live.**

The exact pub.dev archive SHA-256 is `9bdb3f093615324358bf5e0f213aea424cdacca6f1b2cf8b25dba46ee44a81f3` (264,466 bytes, 94 files), published `2026-12-24T18:39:48.325944Z`, equal to the registry `archive_sha256`. Every file of the archive is byte-identical to the canonical `superso_flutter_sdk/` source at release-preparation commit `be6c66f`.

| Actual check (`scripts/verify.sh`, fresh scratch directory) | Result |
|---|---|
| Dart analyzer extraction from exact published lib | 66 library files, 2 public entrypoints (application library and `superso_management.dart`); 457 exported names; 1,396 explicit public callables (706 methods, 471 constructors, 180 getters, 34 functions, 5 operators) |
| HTTP | 250 direct SDK sites; 306 fixed dispatch rows plus one dynamic CDN row; 301 unique fixed verb/path shapes (media 142, storage 15, functions 4) |
| Regenerated inventories, references, coverage report and route adapters | Byte-identical to the skill sources |
| Local Markdown links, JSON inventories, route/public-operation reconciliation (`audit.py`) | 1,911 links / 18 inventories; pass |
| Strict `flutter analyze --no-pub` on main examples | Pass, no issues |
| Main fixture `flutter test --no-pub --reporter expanded` | 44/44 passed (injected HTTP and loopback socket only); media room events now 105 names |
| Separate acceptance fixture analysis/tests | No analysis issues; 8/8 passed |
| Published package tests run in copied disposable fixture | 367/367 passed |
| Toolchain | Flutter 3.38.5, macOS arm64 |

Test expectations updated to the published 0.8.0 behaviour (not to make tests pass by weakening them): upload `tags` are comma-joined instead of a JSON array string; an already-cancelled `CancelToken` now throws `CancelledError` before any request is sent; `MediaEvents.all` has 105 names. The verifier now copies the publisher's `test/fixtures` so the new published media tests can read them.

Production evidence (outside this skill verifier): the 0.8.0 candidate passed production acceptance run `20261224t183435z-12c34c` against `https://api.superso.live` (Dart 35 pass, 0 fail, 1 optional foreign-key skip), covering auth, database, realtime and storage (including resumable uploads and download tokens). Functions and Media were excluded because they are not available on superso.live.

Unverified: real OAuth providers, real email/SMS, Functions and Media on any live deployment, the management library against superso.live, real devices and capture.
