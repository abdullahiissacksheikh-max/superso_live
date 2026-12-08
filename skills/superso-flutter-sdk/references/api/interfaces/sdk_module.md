# sdk_module

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## Disposable

Class from `lib/src/interfaces/sdk_module.dart:27`.

```dart
abstract interface class Disposable {
  Future<void> dispose()
}
```

- `dispose` method at line 31

## SdkModule

Class from `lib/src/interfaces/sdk_module.dart:14`.

```dart
abstract interface class SdkModule {
  SupersoHttpClient get client
}
```

- `client` getter at line 16
