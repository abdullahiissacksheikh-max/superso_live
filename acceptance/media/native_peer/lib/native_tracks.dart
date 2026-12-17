import 'dart:convert';
import 'dart:typed_data';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

/// One native pair of directional Opus/VP8 tracks per membership epoch.
/// Attach after device authentication, before allowing any RTP. Close the
/// entire binding on revocation or transport failure. Rebind using fresh
/// keys after rekeying. The transport never receives clear media keys.
final class NativeTracks {
  NativeTracks._(this._rx, this._tx, this._expires);
  final Map<String, MediaFrameCipher> _rx, _tx;
  final int _expires;
  final _nonces = <String>{};
  bool _closed = false;
  static Future<NativeTracks> bind({
    required E2EEKey remote,
    required String pin,
    required List<int> issuer,
    required String project,
    required String session,
    required String participant,
    required int epoch,
    required Map<String, Uint8List> receive,
    required Map<String, Uint8List> transmit,
  }) async {
    const kinds = {'audio', 'video'};
    final all = <String>{};
    Map<String, MediaFrameCipher> ciphers(Map<String, Uint8List> keys) {
      if (keys.length != 2 || !keys.keys.every(kinds.contains))
        throw ArgumentError('track inventory');
      return keys.map((kind, key) {
        if (key.length != 32 ||
            key.every((n) => n == 0) ||
            !all.add(base64Encode(key)))
          throw ArgumentError('independent keys required');
        return MapEntry(kind, MediaFrameCipher(key, epoch));
      });
    }

    final rx = ciphers(receive), tx = ciphers(transmit);
    if (remote.publicKey != pin ||
        !await verifyMediaMembership(
          remote,
          issuer,
          project: project,
          session: session,
          participant: participant,
          epoch: epoch,
        )) {
      throw StateError('unverified peer');
    }
    final token = remote.membership!.split('.')[1];
    final claims =
        jsonDecode(utf8.decode(base64Url.decode(base64Url.normalize(token))))
            as Map<String, dynamic>;
    return NativeTracks._(rx, tx, claims['expires'] as int);
  }

  void _guard(String kind, Uint8List data) {
    if (_closed ||
        DateTime.now().millisecondsSinceEpoch >= _expires * 1000 ||
        !_rx.containsKey(kind) ||
        data.isEmpty ||
        data.length > (4 << 20))
      throw StateError('invalid track or inactive binding');
  }

  Future<Uint8List> unprotect(String kind, Uint8List packet) async {
    _guard(kind, packet);
    final copy = Uint8List.fromList(packet);
    final clear = await _rx[kind]!.open(copy);
    _guard(kind, clear);
    // Bound replay memory. A fresh binding is required before the limit.
    if (_nonces.length >= 16384 ||
        !_nonces.add('$kind/${base64Encode(copy.sublist(4, 16))}'))
      throw StateError('duplicate frame or rotation required');
    return clear;
  }

  Future<Uint8List> protect(String kind, Uint8List data) async {
    _guard(kind, data);
    final packet = await _tx[kind]!.seal(Uint8List.fromList(data));
    _guard(kind, packet);
    return packet;
  }

  void close() {
    _closed = true;
    _rx.clear();
    _tx.clear();
    _nonces.clear();
  }
}
