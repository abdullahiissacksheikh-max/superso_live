// Native Dart encrypted media echo peer. Only the local Pion transport handles SDP and RTP.
// One private process pipe per session, no key files or diagnostic payloads.
import 'dart:convert';
import 'dart:io';
import 'package:cryptography/cryptography.dart';
import '../lib/native_tracks.dart';

import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

void send(String kind, [Object? value]) =>
    stdout.writeln(jsonEncode({'type': kind, 'value': value}));

Future<void> main() async {
  var stage = 0;
  try {
    final messages = stdin
        .transform(utf8.decoder)
        .transform(const LineSplitter())
        .map((s) => jsonDecode(s) as Map<String, dynamic>);
    late NativeTracks tracks;
    final counts = {'audio': 0, 'video': 0};
    late MediaSignalingConnection conn, pub;
    var complete = false;
    await for (final message in messages) {
      if (complete) continue;
      final type = message['type'] as String;
      final value = message['value'];
      if (type == 'setup' && stage == 0) {
        stage = 1;
        final cfg = (value as Map).cast<String, String>();
        final origin = cfg['origin']!;
        if (!RegExp(r'^http://127\.0\.0\.1:\d+$').hasMatch(origin))
          throw StateError('origin');
        final sdk = Superso(
          baseUrl: '$origin/v1',
          apiKey: cfg['key']!,
          accessToken: cfg['token'],
        );
        final session = cfg['session']!;
        final joined = (await sdk.media.sessions.join(session)).data;
        stage = 2;
        final keys = (await sdk.media.listE2EEKeys(session)).data;
        final peer = keys.singleWhere(
          (k) => k.participantId == cfg['sender'] && k.publicKey == cfg['pin'],
        );
        tracks = await NativeTracks.bind(
          remote: peer,
          pin: cfg['pin']!,
          issuer: base64Url.decode(base64Url.normalize(cfg['issuer']!)),
          project: cfg['project']!,
          session: session,
          participant: cfg['sender']!,
          epoch: 1,
          receive: {
            for (final kind in counts.keys) kind: base64Decode(cfg[kind]!),
          },
          transmit: {
            for (final kind in counts.keys)
              kind: base64Decode(cfg['back-$kind']!),
          },
        );
        // Generate the native endpoint's X25519 public announcement (RFC 8410).
        final identity = await X25519().newKeyPair();
        final public = await identity.extractPublicKey();
        final pin = base64UrlEncode([
          0x30,
          0x2a,
          0x30,
          5,
          6,
          3,
          0x2b,
          0x65,
          0x6e,
          3,
          0x21,
          0,
          ...public.bytes,
        ]).replaceAll('=', '');
        await sdk.media.announceE2EEKey(session, epoch: 1, publicKey: pin);
        stage = 3;
        conn = await sdk.media.subscribers.join(session);
        conn.onOffer.listen((o) => send('offer', o.sdp));
        conn.onIceCandidate.listen((c) => send('ice', c.toJson()));
        pub = await sdk.media.publishers.join(session);
        pub.onAnswer.listen((a) => send('pubanswer', a.sdp));
        pub.onIceCandidate.listen((c) => send('pubice', c.toJson()));
        send('ready', {'participant': joined.participant.id, 'pin': pin});
      } else if (type == 'puboffer') {
        pub.sendTrackInfo('native-audio', MediaTrackSource.microphone);
        pub.sendTrackInfo('native-video', MediaTrackSource.camera);
        pub.sendOffer(value as String);
      } else if (type == 'pubice') {
        pub.sendIceCandidate(
          IceCandidatePayload.fromJson(value as Map<String, dynamic>),
        );
      } else if (type == 'answer') {
        conn.sendAnswer(value as String);
      } else if (type == 'ice') {
        conn.sendIceCandidate(
          IceCandidatePayload.fromJson(value as Map<String, dynamic>),
        );
      } else {
        stage = type == 'audio' ? 4 : 5;
        final plain = await tracks.unprotect(
          type,
          base64Decode(value as String),
        );
        if (plain.isEmpty) throw StateError('empty frame');
        send(type, base64Encode(await tracks.protect(type, plain)));
        counts[type] = counts[type]! + 1;
        if (counts.values.every((n) => n >= 80)) {
          tracks.close();
          send('complete');
          await stdout.flush();
          // Wait for transport to acknowledge and close the private pipe.
          complete = true;
        }
      }
    }
    if (complete) exit(0);
  } on Object catch (error) {
    if (stage == 5)
      stage = error is StateError
          ? 21
          : error is FormatException
              ? 22
              : error is SecretBoxAuthenticationError
                  ? 23
                  : 24;
    send('error', stage);
    await stdout.flush();
  }
  exit(1);
}
