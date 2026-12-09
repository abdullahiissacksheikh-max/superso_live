> Historical 0.5.1 evaluation, preserved 2026-12-07. These results do not verify 0.5.2, 0.5.3, 0.5.4, 0.6.0 or 0.7.0. See [current verification](verification-0.7.0.md).

# Fresh unrelated-project acceptance

**PASS.** A fresh Codex CLI session, started with `codex exec --ephemeral --ignore-user-config --ignore-rules --skip-git-repo-check --sandbox workspace-write`, loaded the installed user-level `$superso-flutter-sdk` skill. Its temporary Flutter project pinned pub.dev `superso_flutter_sdk: 0.5.1` with the publisher digest in its lockfile. The prompt directed the session to use only the installed Markdown and inventories to select APIs, and the recorded commands used those sources. The session wrote [new typed workflows](acceptance-fixture/lib/recipes.dart) and [their tests](acceptance-fixture/test/acceptance_test.dart). The manager preserved those files with their fixture manifests.

The first fresh attempt discovered the skill and began consulting the guides before the model service returned a usage limit. A new session after reset completed authoring, formatting and strict `dart analyze lib test`. Its sandbox blocked the Flutter launcher from updating the system toolchain's `engine.stamp`. The manager ran the generated fixture from that same temporary project with the regular shell. `flutter analyze --no-pub` reported no issues and `flutter test --no-pub --reporter expanded --timeout 30s` passed all eight. The installed skill was discovered separately through a fresh local app-server `skills/list` from another directory.

| Domain | Status | Independent behavior checked |
|---|---|---|
| Authentication | PASS | Login JSON, key, captured Bearer token and profile result |
| Database | PASS | Filtered POST query and typed document page |
| Realtime | PASS | REST publish route, payload and shared headers |
| Media | PASS | Signaling ICE decoding and typed fields |
| Storage | PASS | Multipart fields, MIME and file contents |
| Notifications | PASS | Inbox read route and decoded state |
| Payments | PASS | Stripe Checkout body and URL on the shared versioned base |
| AI | PASS | Follow-up includes ordered conversation history |

Seven cases inject a mock HTTP client. Media uses the public signaling decoder. The primary skill fixture separately covers real loopback sockets and widget ownership. See [limitations](limitations.md) for device and live-service boundaries.

To reproduce these eight tests alone, copy the [acceptance fixture manifest](acceptance-fixture/pubspec.yaml), [lockfile](acceptance-fixture/pubspec.lock), [analysis options](acceptance-fixture/analysis_options.yaml), recipe and test to a temporary Flutter project. Run `flutter pub get --enforce-lockfile`, `dart format --output=none --set-exit-if-changed lib test`, `flutter analyze --no-pub`, and `flutter test --no-pub --reporter expanded`. The [full verifier](../scripts/verify.sh) includes this suite.
