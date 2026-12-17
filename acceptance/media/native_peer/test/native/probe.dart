// Synthetic loopback for disposable native codec runners only.
import 'dart:convert';
import 'dart:math';
import 'package:cryptography/cryptography.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';
import '../../lib/flutter_encoded_tracks.dart';
import '../../lib/native_tracks.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  final random = Random.secure();
  Uint8List material() =>
      Uint8List.fromList(List.generate(32, (_) => random.nextInt(256)));
  final forward = {'audio': material(), 'video': material()};
  final reverse = {'audio': material(), 'video': material()};
  final ed = Ed25519();
  final pair = await ed.newKeyPair();
  final issuer = (await pair.extractPublicKey()).bytes;
  String id(int n) => '${n}2345678-0123-4567-8123-456789abcdef';
  String enc(List<int> data) => base64UrlEncode(data).replaceAll('=', '');
  Future<FlutterEncodedTracks> endpoint(int peer, bool sending) async {
    final now = DateTime.now().millisecondsSinceEpoch ~/ 1000;
    final pin =
        enc((await (await X25519().newKeyPair()).extractPublicKey()).bytes);
    final claims = {
      'project': id(1),
      'session': id(2),
      'participant': id(peer),
      'id': id(peer + 2),
      'epoch': 1,
      'algorithm': 'x25519',
      'public_key': pin,
      'issued': now,
      'expires': now + 30
    };
    final body =
        'superso-media-member-v1.${enc(utf8.encode(jsonEncode(claims)))}';
    final row = E2EEKey.fromJson({
      ...claims,
      'session_id': id(2),
      'participant_id': id(peer),
      'membership':
          '$body.${enc((await ed.sign(utf8.encode(body), keyPair: pair)).bytes)}'
    });
    return FlutterEncodedTracks.attach(await NativeTracks.bind(
        remote: row,
        pin: pin,
        issuer: issuer,
        project: id(1),
        session: id(2),
        participant: id(peer),
        epoch: 1,
        receive: sending ? reverse : forward,
        transmit: sending ? forward : reverse));
  }

  final sender = await endpoint(3, true), receiver = await endpoint(4, false);
  try {
    await const MethodChannel('superso.codec.probe')
        .invokeMethod<void>('start', [sender.instance, receiver.instance]);
  } finally {
    sender.close();
    receiver.close();
  }
}
