import 'dart:convert';

import 'package:cryptography/cryptography.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

void main() {
  test('membership binds current issuer, participant and epoch', () async {
    final ed = Ed25519();
    final pair = await ed.newKeyPair();
    final issuer = (await pair.extractPublicKey()).bytes;
    const project = '12345678-0123-4567-8123-456789abcdef';
    const session = '22345678-0123-4567-8123-456789abcdef';
    const participant = '32345678-0123-4567-8123-456789abcdef';
    const id = '42345678-0123-4567-8123-456789abcdef';
    final now = DateTime.now().millisecondsSinceEpoch ~/ 1000;
    String enc(List<int> bytes) => base64Url.encode(bytes).replaceAll('=', '');
    Future<String> proof(int issued, [int duration = 30]) async {
      final payload = enc(utf8.encode(jsonEncode(<String, Object>{
        'project': project,
        'session': session,
        'participant': participant,
        'id': id,
        'epoch': 7,
        'algorithm': 'p-256',
        'public_key': 'YWJj',
        'issued': issued,
        'expires': issued + duration
      })));
      final body = 'superso-media-member-v1.$payload';
      return '$body.${enc((await ed.sign(utf8.encode(body), keyPair: pair)).bytes)}';
    }

    Future<bool> check(String? token,
            {String key = 'YWJj', int epoch = 7, List<int>? pin}) =>
        verifyMediaMembership(
            E2EEKey.fromJson(<String, dynamic>{
              'membership': token,
              'id': id,
              'epoch': 7,
              'session_id': session,
              'participant_id': participant,
              'algorithm': 'p-256',
              'public_key': key
            }),
            pin ?? issuer,
            project: project,
            session: session,
            participant: participant,
            epoch: epoch);
    final valid = await proof(now);
    expect(await check(valid), isTrue);
    for (final invalid in [
      null,
      await proof(now - 30),
      await proof(now + 30),
      await proof(now, 31),
      '$valid='
    ]) {
      expect(await check(invalid), isFalse);
    }
    expect(await check(valid, key: 'YmFk'), isFalse);
    expect(await check(valid, epoch: 8), isFalse);
    expect(await check(valid, pin: List<int>.filled(32, 7)), isFalse);
    expect(await check(await proof(now - 2)), isTrue);
  });
}
