# Flutter SDK 0.5.1 release preparation

Status as of 4 November 2026 (Africa/Nairobi): **locally prepared; production integration BLOCKED; not published**.

## Scope and baseline

- Package: `superso_flutter_sdk`, nested Git repository on `main` (baseline `d7320bb`, clean before edits). The authoritative `pubspec.yaml` version was `0.5.0`; it is now `0.5.1`. The example is a separate, non-publishable app with its own version. Package resolution lockfiles are ignored and no lockfile was changed in Git.
- Reviewed the public entrypoint, configuration, HTTP URL resolution, realtime socket, media signaling, manifests, example, tests and documentation, and matched the socket routes against Go route registration. Existing SDK-specific skill files were not found in the searched local skills/project directories; no skill-specific workflow is claimed.
- `Superso` and `SupersoConfig` require a caller-supplied, versioned `baseUrl`. No library runtime host default was introduced or changed. The old hosted URL was present in documentation and the bundled example. The production-origin migration justifies a patch release without changing the library API.

| Surface | Candidate production endpoint | Source / compatibility |
|---|---|---|
| HTTP: auth, database, storage, notifications, payments, AI and media/realtime REST | `https://api.superso.live/v1` + existing paths | Shared `SupersoConfig` resolution, no per-module host changes. |
| Realtime socket | `wss://api.superso.live/v1/realtime` | `RealtimeSocket` resolves `/realtime`, derives the socket scheme from the configured base; existing Go SDK route. |
| Media signaling socket | `wss://api.superso.live/v1/media/signal` | `MediaSignaling` uses the same socket and resolves `/media/signal`; existing Go media route. No changes to media transport or ICE. |
| Local/custom | Caller-supplied versioned base; example accepts `SUPERSO_API_BASE_URL` via `--dart-define` | HTTP still derives WS and HTTPS still derives WSS. The README localhost and the example's local override are intentional. |
| Package documentation metadata | Existing `https://docs.superso.io` | Not an API endpoint; retained. No documentation DNS change assumed. |

Changed paths in `superso_flutter_sdk/`:

- `pubspec.yaml`: authoritative release version.
- `CHANGELOG.md`: accurate 0.5.1 release notes.
- `README.md`: install version, production quickstart, and custom/local URL guidance.
- `example/lib/main.dart`: production example default plus compile-time override; placeholder API key retained.
- `lib/src/config/superso_config.dart` and `lib/superso_flutter_sdk.dart`: public API documentation examples; formatter also normalized constructor indentation in the public entrypoint. No semantic changes.

## Verification

Tools: Flutter 3.38.9 and Dart 3.10.8 from `~/flutter`. Commands below were run in the SDK unless otherwise noted.

| Check | Status | Command / observed result |
|---|---|---|
| Dependencies | PASS | `~/flutter/bin/flutter pub get --offline`, including example resolution. |
| Tests | PASS | `~/flutter/bin/flutter test --no-pub --reporter expanded`: 225 passed, 0 failed. Local tests, not production acceptance. |
| Static analysis | FAIL (pre-existing info-level lint gate) | `~/flutter/bin/flutter analyze --no-pub` exited 1 with 81 info diagnostics, no warnings/errors. Compared diagnostic multisets (ignoring line numbers) with a disposable pristine Git snapshot of 0.5.0: zero added or removed. |
| Formatting | PASS changed Dart files; FAIL full baseline gate | `dart format --output=none --set-exit-if-changed example/lib/main.dart lib/superso_flutter_sdk.dart lib/src/config/superso_config.dart`: 3 files, 0 changes. Same check over `lib example/lib test` reports 6 unmodified files; pristine 0.5.0 reported those six plus the now-normalized entrypoint. No blanket reformat. |
| Clean consumer build | PASS | Created a disposable Flutter web consumer, copied the revised example into it, used the local SDK path dependency, then ran `flutter pub get --offline` and `flutter build web --no-pub`. Build succeeded; informational font/Wasm notices. |
| Package contents and validation | PASS in disposable clean checkout | `FLUTTER_ROOT="$HOME/flutter" ~/flutter/bin/cache/dart-sdk/bin/dart pub publish --dry-run`. Working checkout initially reported only the expected dirty-Git warning. Repeated from a disposable clean Git snapshot of the exact tracked file set with release edits: 178 KB compressed, **0 warnings**, exit 0. Output included package manifests, source, example, tests, LICENSE, README and changelog; no dotenv, lockfiles, Git metadata, generated build output or logs. No upload or publishing command without dry-run was performed. |
| Production HTTP/WSS/media integration | BLOCKED | `curl --connect-timeout 5 --max-time 12 https://api.superso.live/health`: TCP connect timeout, HTTP 000. No authenticated production test or remote mutation attempted. |
| Registry | PASS | Read-only `https://pub.dev/api/packages/superso_flutter_sdk`: latest 0.5.0; 0.5.1 absent at check time. **Neither this workstream nor any command here published a package.** |

## Release gate and operator steps

1. Bring up HTTPS on the approved origin; verify the real hostname, API health, WebSocket upgrade, and media signaling. Repeat feature integration with an authorized disposable project and credentials. Until then, this candidate is not production-verified.
2. Review the patch, including the inherited lint/format status, and commit the intended SDK release files in its own repository so the shipping checkout is clean. Repeat the package dry run from that checkout.
3. **Operator only**, after the production checks and explicit release decision: from `superso_flutter_sdk/`, use the existing authenticated pub.dev publisher account and run `flutter pub publish` manually. Confirm registry version 0.5.1 and check a clean consumer install. Do not paste publishing credentials into reports or chat.
4. If deployment is delayed, leave 0.5.0 published. The 0.5.1 patch is local and reversible. Existing consumers keep using their configured base URL.

No SDK method, model, route, authentication contract, developer configuration, provider, or backend code was changed by this workstream.

5 November 2026 integrated rerun: `flutter test --no-pub --reporter expanded` passed all 225 tests. No new SDK runtime change was needed for dashboard endpoint derivation. The earlier isolated package and consumer checks remain applicable. Hosted integration remains blocked. No package published.
