import 'dart:async';
import 'dart:convert';
import 'package:cryptography/cryptography.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';
import '../lib/flutter_encoded_tracks.dart';
import '../lib/native_tracks.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();
  final messenger =
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger;
  const codec = StandardMethodCodec();
  late String name;

  Future<dynamic> invoke(String method, Uint8List data) async {
    final channel = 'superso.media.encoded.v1/$name';
    final reply = Completer<ByteData?>();
    await messenger.handlePlatformMessage(
        channel,
        codec.encodeMethodCall(
            MethodCall(method, {'kind': 'audio', 'data': data})),
        reply.complete);
    final bytes = await reply.future;
    return bytes == null ? null : codec.decodeEnvelope(bytes);
  }

  Uint8List key(int n) => Uint8List.fromList(List.filled(32, n));
  Future<NativeTracks> bind({bool reuse = false, int age = 0}) async {
    String id(int n) => '${n}2345678-0123-4567-8123-456789abcdef';
    final ed = Ed25519();
    final pair = await ed.newKeyPair();
    String enc(List<int> data) => base64UrlEncode(data).replaceAll('=', '');
    final now = DateTime.now().millisecondsSinceEpoch ~/ 1000 - age;
    final claims = {
      'project': id(1),
      'session': id(2),
      'participant': id(3),
      'id': id(4),
      'epoch': 1,
      'algorithm': 'p-256',
      'public_key': 'YWJj',
      'issued': now,
      'expires': now + 30
    };
    final body =
        'superso-media-member-v1.${enc(utf8.encode(jsonEncode(claims)))}';
    final proof =
        '$body.${enc((await ed.sign(utf8.encode(body), keyPair: pair)).bytes)}';
    final row = E2EEKey.fromJson({
      ...claims,
      'session_id': id(2),
      'participant_id': id(3),
      'membership': proof
    });
    return NativeTracks.bind(
        remote: row,
        pin: 'YWJj',
        issuer: (await pair.extractPublicKey()).bytes,
        project: id(1),
        session: id(2),
        participant: id(3),
        epoch: 1,
        receive: {'audio': key(1), 'video': key(2)},
        transmit: {'audio': key(reuse ? 1 : 3), 'video': key(4)});
  }

  test('independent keys and fresh proof required', () async {
    await expectLater(bind(reuse: true), throwsArgumentError);
    await expectLater(bind(age: 32), throwsStateError);
  });
  test('binary messenger encrypts and authenticates both ways, replay closes',
      () async {
    final endpoint =
        FlutterEncodedTracks.attach(await bind(), messenger: messenger);
    name = endpoint.instance;
    addTearDown(endpoint.close);
    final clear = Uint8List.fromList([1, 2, 3, 4]);
    final packet = await MediaFrameCipher(key(1), 1).seal(clear);
    expect(await invoke('unprotect', packet), clear);
    final sealed = await invoke('protect', clear) as Uint8List;
    expect(await MediaFrameCipher(key(3), 1).open(sealed), clear);
    await expectLater(
        invoke('unprotect', packet), throwsA(isA<PlatformException>()));
    expect(await invoke('protect', clear), isNull);
  });
  test('cancellation detaches callback and invalidates keys', () async {
    final tracks = await bind();
    final endpoint = FlutterEncodedTracks.attach(tracks, messenger: messenger);
    name = endpoint.instance;
    addTearDown(endpoint.close);
    await invoke('cancel', key(1));
    final fresh =
        FlutterEncodedTracks.attach(await bind(), messenger: messenger);
    addTearDown(fresh.close);
    expect(fresh.instance, isNot(name));
    expect(await invoke('protect', key(1)), isNull);
    await expectLater(tracks.protect('audio', key(1)), throwsStateError);
  });
}
