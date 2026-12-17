import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'package:cryptography/cryptography.dart';
import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';
import '../../lib/flutter_encoded_tracks.dart';
import '../../lib/native_tracks.dart';

void check(bool ok) {
  if (!ok) throw StateError('probe');
}

Future<void> refused(String expected, Future<void> Function() call) async {
  try {
    await call();
  } on StateError catch (e) {
    check(e.message == expected);
    return;
  }
  throw StateError('unexpected acceptance');
}

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  const port = int.fromEnvironment('CODEC_PORT');
  const pin = String.fromEnvironment('CODEC_ISSUER');
  check(port > 1023 && port <= 65535);
  final issuer = base64Url.decode(base64Url.normalize(pin));
  String id(int n) => '${n}2345678-0123-4567-8123-456789abcdef';
  const host = MethodChannel('superso.codec.probe');
  const link = MethodChannel('superso.codec.exchange');
  late WebSocket socket;
  late StreamIterator<dynamic> messages;
  Future<dynamic> receive() async {
    check(await messages.moveNext().timeout(const Duration(seconds: 15)));
    return messages.current;
  }

  late Uint8List prior;
  final client = HttpClient()..findProxy = (_) => 'DIRECT';
  for (int epoch = 1; epoch <= 3; epoch++) {
    if (epoch != 2) {
      socket = await WebSocket.connect('ws://127.0.0.1:$port/device',
          customClient: client, compression: CompressionOptions.compressionOff);
      messages = StreamIterator(socket);
    }
    final algorithm = X25519();
    final pair = await algorithm.newKeyPair();
    final own = await pair.extractPublicKey();
    const header = [48, 42, 48, 5, 6, 3, 43, 101, 110, 3, 33, 0];
    socket.add(Uint8List.fromList([...header, ...own.bytes]));
    final row = E2EEKey.fromJson(jsonDecode(await receive() as String));
    final raw = base64Url.decode(base64Url.normalize(row.publicKey));
    check(row.algorithm == 'x25519' &&
        raw.length == 44 &&
        base64Encode(raw.sublist(0, 12)) == base64Encode(header));
    check(await verifyMediaMembership(row, issuer,
        project: id(1), session: id(2), participant: id(4), epoch: epoch));
    final shared = await algorithm.sharedSecretKey(
        keyPair: pair,
        remotePublicKey:
            SimplePublicKey(raw.sublist(12), type: KeyPairType.x25519));
    check((await shared.extractBytes()).any((n) => n != 0));
    Future<Map<String, Uint8List>> keys(String direction) async {
      final hkdf = Hkdf(hmac: Hmac.sha256(), outputLength: 32);
      return {
        for (final kind in ['audio', 'video'])
          kind: Uint8List.fromList(await (await hkdf.deriveKey(
                  secretKey: shared,
                  nonce: Uint8List(32),
                  info: utf8
                      .encode('superso-codec-test/$epoch/$direction/$kind')))
              .extractBytes())
      };
    }

    final tracks = await NativeTracks.bind(
        remote: row,
        pin: row.publicKey,
        issuer: issuer,
        project: id(1),
        session: id(2),
        participant: id(4),
        epoch: epoch,
        receive: await keys('browser'),
        transmit: await keys('device'));
    if (epoch > 1)
      await refused('Stale media epoch', () async {
        await tracks.unprotect('video', prior);
      });
    final binding = FlutterEncodedTracks.attach(tracks);
    var index = 0;
    var revoked = false;
    link.setMethodCallHandler((call) async {
      if (call.method == 'revoke') {
        check(epoch == 2 && index == 2 && !revoked);
        // Confirm the live sender can still seal a frame before withdrawal.
        final pending = await tracks.protect('audio', Uint8List(10));
        socket.add('decoded');
        check(await receive() == 'revoked');
        binding.close();
        await refused('invalid track or inactive binding', () async {
          await tracks.protect('audio', Uint8List(10));
        });
        await refused('invalid track or inactive binding', () async {
          await tracks.unprotect('video', prior);
        });
        // A queued encrypted sample must not be forwarded after withdrawal.
        socket.add(pending);
        check(await receive() == 'denied');
        revoked = true;
        return true;
      }
      check(call.method == ['audio', 'video'][index++]);
      socket.add(call.arguments as Uint8List);
      prior = Uint8List.fromList(await receive() as List<int>);
      return prior;
    });
    try {
      await host
          .invokeMethod<void>('network', [binding.instance, binding.instance]);
      check(index == 2);
    } finally {
      link.setMethodCallHandler(null);
      binding.close();
    }
    if (epoch == 2) {
      check(revoked);
      socket.add('closed');
      check(!await messages.moveNext().timeout(const Duration(seconds: 10)) &&
          socket.closeCode == 4003);
      continue;
    }
    socket.add('decoded');
    final next = await receive();
    if (epoch == 1) {
      check(next == 'rotate');
    } else {
      check(next == 'complete');
      socket.add('done');
      await socket.close();
    }
  }
  client.close(force: true);
  await host.invokeMethod<void>('done');
}
