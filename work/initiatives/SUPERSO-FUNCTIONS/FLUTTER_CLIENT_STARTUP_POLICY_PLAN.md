# Flutter client startup policy — read-only plan

Approval requested; no client command is qualified or released by this document. The preferred eventual workflow is the normal canonical launcher and normal locks in a separately approved owned tool mirror, not direct snapshots or cache/lock bypasses. Source fingerprints are in the companion JSON.

## Actual startup effects

Both installed bin/flutter and bin/dart resolve launcher symlinks and derive FLUTTER_ROOT from that real path. Merely linking a launcher into `.run` would still use the installed root. shared.sh may source bootstrap.sh before checks (currently no regular bootstrap observed), then always calls update_engine_version.sh before snapshot freshness validation. That script creates cache and writes/truncates engine.stamp and engine.realm. A warm snapshot therefore does not make normal startup read-only.

If snapshot/stamp/compile-key or pubspec/lock freshness checks fail, canonical startup may acquire the upgrade lock, update/download Dart, remove version metadata, create .dartignore, pub-upgrade with retries, touch pubspec.lock and rebuild/move snapshots. Command-level --no-pub is not part of that shell branch. Fluttertool runner also opens cache/lockfile for write, acquires the normal lock, performs informative cache updates and ensureVersionFile before dispatch. Universal/required command artifacts update before the project pub-get check. --no-pub suppresses that latter pub-get/platform regeneration; it is not a promise of no bootstrap, dependency activity or cache mutation. --no-version-check is only the optional freshness-check control.

## Preferences, analytics and HOME

The installed macOS Config implementation checks HOME/.flutter_settings first and uses it if present, before XDG_CONFIG_HOME. Its constructor creates the chosen parent and reads JSON; invalid unmanaged JSON may be deleted. No such user file, existence or content was inspected here. An owned XDG_CONFIG_HOME alone cannot establish privacy or write isolation.

FLUTTER_SUPPRESS_ANALYTICS=true selects NoOpAnalytics before creating the real analytics object, but the context runner passes globals.config as an evaluated argument first. It does not prove no preferences access. Do not run disable-analytics/config commands to mutate user settings, substitute/unset HOME, or inject test-only fake context as qualification.

Actual HOME must remain unchanged. Root must approve a filesystem policy protecting user configuration and the installed root before any startup; supported owned TMPDIR/PUB_CACHE/XDG settings are helpful but incomplete. The policy's compatibility is unverified. If canonical startup cannot proceed without disallowed legacy settings access, stop for an explicit owner policy decision; do not inspect, delete or rename settings, infer absence, or silently permit a read.

## Cached tester and local IPC

The advertised canonical cache contains a regular `bin/cache/artifacts/engine/darwin-x64/flutter_tester`, 60,841,472bytes. The cache source intentionally uses darwin-x64 as macOS destination while selecting a darwin-$arch archive. Missing a darwin-arm64 directory therefore does not prove missing tester, and the directory name does not prove binary architecture. No tester header, binary or runtime was loaded.

Normal Flutter test runner uses an ephemeral loopback IPv4/IPv6 WebSocket server to communicate with the engine, even when VM service is disabled. DDS/VM service are separate optional IPC. A blanket deny-network profile is not automatically compatible. Any permitted loopback IPC and outbound denial policy needs distinct review/release before functional tests; no failed call may be retried with broader policy as a workaround.

## Exact next decisions before execution

1. Root independently reviews this source mapping and approves the privacy/write/IPC contract. Installed-root startup is not currently safe as a read-only check, including help/version.
2. Define a finite owned canonical-tool mirror manifest: real launcher bytes, required source/Git metadata, truthful snapshot/stamp/pubspec times, cached Dart/engine artifacts and complete offline tool packages. Preserve normal canonical locks; no forged stamps, prebuilt-version overrides, FLUTTER_ALREADY_LOCKED, skip-lock or direct-snapshot shortcuts. No copy occurs now.
3. Separately release only the installed metadata needed to verify cache/compile-key/dependency closure. Current tool package-config roots were not read. Do not follow them into global pub caches/Home or copy an unreviewed dependency. Legitimate relocation must preserve identity and be recorded. Avoid ambient Git config via separately reviewed clean Git settings; do not read or modify user .gitconfig.
4. Approve an exact filesystem/network policy and owned outputs. The installed tree stays unmodified; all legitimate cache/locks/config/pub/tmp/log writes belong to the owned root/state. Qualify canonical startup only after preflight establishes it will not enter an unapproved rebuild/download/pub branch. Missing state is a stop, not permission to install/update/doctor/pub/retry.
5. Only after these reviews may root release a specific normal-launcher client qualification and exact SDK checks with canonical no-version-check/suppress-analytics/no-pub controls as applicable. Record input/tool identities, owned writes/cleanup and actual results independently. Functional SDK/source/artifact acceptance is later work.

No binary/version/help/doctor/pub/analyze/test/probe, IPC/network/browser, copy/cachewrite, preference/global-config/credential/oldproject access or held recovery was performed. Parent-reported Flutter3.38.5/Dart3.10.4 are historical cache metadata here, not a new executable version result. This is client Dart/Flutter tooling analysis, with no server Dart/tenant/Firecracker/physical runtime or full platform/stage claim.
