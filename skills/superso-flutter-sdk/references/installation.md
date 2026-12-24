# Pin the Flutter dependency

Use a Flutter project and declare the exact published dependency:

```yaml
dependencies:
  flutter:
    sdk: flutter
  superso_flutter_sdk: 0.8.0
```

Run `flutter pub get` and inspect the `superso_flutter_sdk` stanza in `pubspec.lock` for version and hosted source. The package requires Flutter >=3.19.0 and Dart >=3.3.0 <4.0.0. Transitive dependency resolution may require a newer compatible toolchain. Use the application's existing lockfile and Flutter toolchain for compatibility checks.

```dart
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';
```

The [package metadata](https://pub.dev/packages/superso_flutter_sdk/versions/0.8.0), [published API documentation](https://pub.dev/documentation/superso_flutter_sdk/0.8.0/), and [archive provenance](../inventories/provenance.json) identify the exact version. Continue with [initialization](initialization.md).
