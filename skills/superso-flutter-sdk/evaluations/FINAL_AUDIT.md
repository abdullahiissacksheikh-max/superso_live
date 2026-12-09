> Historical 0.5.1 evaluation, preserved 2026-12-07. These results do not verify 0.5.2, 0.5.3, 0.5.4, 0.6.0 or 0.7.0. See [current verification](verification-0.7.0.md).

# Superso Flutter SDK v0.5.1 final audit

**COMPLETE for the required offline acceptance criteria.** The globally installed Codex skill is `$superso-flutter-sdk`. A fresh Codex session discovered and used it from an unrelated Flutter project and the new strict examples passed all eight independent tests. Platform and live integration boundaries are listed below.

The authoritative [pub.dev release](https://pub.dev/packages/superso_flutter_sdk/versions/0.5.1) was retrieved on 2026-11-06. Its SHA-256 is `371e78e4b65ad3d012bd5745caf2190a1f2e4d249b61c3f72e30f9a733bb94d3`, matching publisher metadata and the hosted dependency lockfile. The [provenance manifest](../inventories/provenance.json) records the exact archive URL, 64 file hashes, published timestamp and manifest constraints. The [published API docs](https://pub.dev/documentation/superso_flutter_sdk/0.5.1/) were reachable.

| Check | Result | Evidence |
|---|---|---|
| Package integrity and public surface | PASS | 1 public entrypoint, 52 shipped Dart libraries, 328 root names and 2,362 explicit public members. Resolved analyzer export namespace and independent source-location comparison. |
| HTTP routes and call adapters | PASS | 195 direct HTTP sites including one dynamic CDN GET. 247 fixed dispatch rows normalize to 244 verb and path shapes. All catalogued HTTP operations have typed adapters that pass strict analysis. |
| WebSocket and media contracts | PASS | Four socket surfaces, two upgrade paths, 77 media room events, 12 media signaling frame variants, nine general server frames, seven general outgoing variants, seven database event names and two storage events. Representative local tests exercised these surfaces and all 77 room event names. |
| Toolchain and strict checks | PASS | macOS arm64, standalone Dart 3.10.6, Flutter 3.38.5 with Dart 3.10.4. Lockfile enforcement, `dart analyze`, `dart format --output=none --set-exit-if-changed`, and `flutter analyze --no-pub` passed. |
| Skill and publisher tests | PASS | 35 skill fixture tests and 225 tests from the published package passed using `flutter test --no-pub --reporter expanded`. The independent QA run passed 38 cases, including the 35 skill tests and three independently authored regression cases. |
| Documentation and inventory checks | PASS | Skill Creator validation, all local Markdown links, all JSON inventories, generated signatures, and reproducible HTTP route reconciliation. |
| Global installation and fresh use | PASS | Local app-server discovered one enabled user skill from an unrelated directory. Fresh model-backed use produced eight new typed examples and all eight independent acceptance tests passed. |
| Device, browser and live integration | NOT RUN | Browser capture, native media exchange, live SDK services, payment processors and alternate platform/toolchain matrix. |

QA found two example bugs. A failed sign-in could leave an owned SDK undisposed, and payment examples could unwrap an unsuccessful 2xx envelope. Both fixes passed independent regressions. Follow-up specialist reviews clarified nullable response decoding, pre-cancelled transport dispatch, socket startup and logging, and wallet and upload poller behavior. The [task board](task-board.md) records all ten specialist assignments and review stages.

All development and runtime verification used isolated temporary directories and local test transports. The installed skill and its fixtures use relative links and a pinned hosted dependency. See the [coverage report](coverage-report.md), [independent QA](10-independent-qa.md), [fresh acceptance](fresh-acceptance.md), [full verifier](../scripts/verify.sh), and [remaining verification boundaries](limitations.md).
