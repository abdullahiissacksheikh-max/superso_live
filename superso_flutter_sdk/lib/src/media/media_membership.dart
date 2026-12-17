import 'dart:convert';

import 'package:cryptography/cryptography.dart';

import 'media_types.dart';

/// Checks a listed key against a separately pinned raw Ed25519 issuer and
/// expected project, session, participant and epoch. Refresh with listE2EEKeys
/// before expiry. This proves membership only, not device identity or possession.
Future<bool> verifyMediaMembership(
  E2EEKey row,
  List<int> trustedIssuer, {
  required String project,
  required String session,
  required String participant,
  required int epoch,
}) async {
  try {
    final token = row.membership;
    final uuid = RegExp(r'^[0-9a-f]{8}-(?:[0-9a-f]{4}-){3}[0-9a-f]{12}$');
    if (token == null ||
        token.length > 2048 ||
        trustedIssuer.length != 32 ||
        trustedIssuer.every((b) => b == 0) ||
        trustedIssuer.any((b) => b < 0 || b > 255) ||
        ![project, session, participant, row.id].every(uuid.hasMatch) ||
        row.sessionId != session ||
        row.participantId != participant ||
        row.epoch != epoch ||
        epoch < 0 ||
        epoch > 9007199254740991 ||
        !['p-256', 'x25519'].contains(row.algorithm) ||
        !RegExp(r'^[A-Za-z0-9_-]{1,256}$').hasMatch(row.publicKey)) {
      return false;
    }
    final parts = token.split('.');
    if (parts.length != 3 || parts.first != 'superso-media-member-v1') {
      return false;
    }
    List<int> decode(String value) {
      final bytes = base64Url.decode(base64Url.normalize(value));
      if (base64Url.encode(bytes).replaceAll('=', '') != value) {
        throw const FormatException();
      }
      return bytes;
    }

    final sig = decode(parts.last);
    if (sig.length != 64 ||
        !await Ed25519().verify(
          utf8.encode('${parts.first}.${parts[1]}'),
          signature: Signature(sig,
              publicKey: SimplePublicKey(List<int>.of(trustedIssuer),
                  type: KeyPairType.ed25519)),
        )) {
      return false;
    }
    final payload = decode(parts[1]);
    // Dart's UTF-8 decoder strips a leading BOM. The issuer never includes it.
    if (payload.isEmpty || payload.first != 0x7b) return false;
    final raw = utf8.decode(payload);
    final claims = jsonDecode(raw) as Map<String, dynamic>;
    final issued = claims['issued'] as int;
    final expires = claims['expires'] as int;
    final now = DateTime.now().millisecondsSinceEpoch ~/ 1000;
    return expires - issued == 30 &&
        issued <= now &&
        now < expires &&
        token == row.membership &&
        raw ==
            jsonEncode(<String, Object>{
              'project': project,
              'session': session,
              'participant': participant,
              'id': row.id,
              'epoch': epoch,
              'algorithm': row.algorithm,
              'public_key': row.publicKey,
              'issued': issued,
              'expires': expires,
            });
  } on Object {
    return false;
  }
}
