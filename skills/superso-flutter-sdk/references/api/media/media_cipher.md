# media_cipher

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## MediaFrameCipher

Class from `lib/src/media/media_cipher.dart:9`.

```dart
class MediaFrameCipher {
  MediaFrameCipher(List<int> key, int epoch)
  void rotate(List<int> key, int epoch)
  Future<Uint8List> seal(Uint8List frame)
  Future<Uint8List> open(Uint8List packet)
  Stream<Uint8List> protect(Stream<Uint8List> frames)
  Stream<Uint8List> unprotect(Stream<Uint8List> packets)
}
```

- `MediaFrameCipher` constructor at line 11
- `rotate` method at line 28
- `seal` method at line 37
- `open` method at line 46
- `protect` method at line 59
- `unprotect` method at line 62
