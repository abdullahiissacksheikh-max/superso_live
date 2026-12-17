import 'dart:typed_data';

import 'package:cryptography/cryptography.dart';

/// Authenticated encoded-frame adapter matching the JS MediaFrameCipher.
/// Use distinct trusted 32-byte keys for each direction and track. Connect
/// [protect] and [unprotect] to encoded frame streams before negotiation.
/// Unsupported clients must refuse encrypted calls.
class MediaFrameCipher {
  /// Creates a cipher for one active epoch.
  MediaFrameCipher(List<int> key, int epoch)
      : _epoch = epoch,
        _key = _validate(key, epoch);

  static SecretKey _validate(List<int> key, int epoch) {
    RangeError.checkValueInInterval(epoch, 0, 0xffffffff);
    if (key.length != 32 || key.any((x) => x < 0 || x > 255)) {
      throw ArgumentError('AES-256 requires a 32-byte media key');
    }
    return SecretKey(Uint8List.fromList(key));
  }

  int _epoch;
  SecretKey _key;
  final _cipher = AesGcm.with256bits();

  /// Reject rollback and require a fresh key for each new epoch.
  void rotate(List<int> key, int epoch) {
    if (epoch <= _epoch) throw StateError('Stale media epoch');
    final next = _validate(key, epoch);
    if (_key == next) throw StateError('Fresh key required');
    _key = next;
    _epoch = epoch;
  }

  /// Encodes uint32 BE epoch, 12-byte nonce, ciphertext and 16-byte tag.
  Future<Uint8List> seal(Uint8List frame) async {
    final epoch = _epoch;
    final header = (ByteData(4)..setUint32(0, epoch)).buffer.asUint8List();
    final box = await _cipher.encrypt(frame, secretKey: _key, aad: header);
    if (epoch != _epoch) throw StateError('Stale media epoch');
    return Uint8List.fromList([...header, ...box.concatenation()]);
  }

  /// Authenticate before releasing any bytes.
  Future<Uint8List> open(Uint8List packet) async {
    if (packet.length < 32) throw const FormatException('Truncated frame');
    final epoch = ByteData.sublistView(packet).getUint32(0);
    if (epoch != _epoch) throw StateError('Stale media epoch');
    final box = SecretBox.fromConcatenation(packet.sublist(4),
        nonceLength: 12, macLength: 16);
    final plain =
        await _cipher.decrypt(box, secretKey: _key, aad: packet.sublist(0, 4));
    if (epoch != _epoch) throw StateError('Stale media epoch');
    return Uint8List.fromList(plain);
  }

  /// Outgoing encoded frame stream.
  Stream<Uint8List> protect(Stream<Uint8List> frames) => frames.asyncMap(seal);

  /// Incoming encoded frame stream.
  Stream<Uint8List> unprotect(Stream<Uint8List> packets) =>
      packets.asyncMap(open);
}
