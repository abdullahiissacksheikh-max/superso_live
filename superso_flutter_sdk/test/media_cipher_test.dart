import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

void main() {
  test('encoded stream exchange, shared JS vector, tamper and rotation',
      () async {
    final a = MediaFrameCipher(List.filled(32, 7), 4);
    final b = MediaFrameCipher(List.filled(32, 7), 4);
    final frame = Uint8List.fromList([9, 8, 7]);
    final packet = await a.protect(Stream.value(frame)).single;
    expect(await b.unprotect(Stream.value(packet)).single, frame);
    expect(
        await b.open(
            base64Decode('AAAABAMDAwMDAwMDAwMDAyz2pM3Uaw35HILM3z2yzb42S9I=')),
        frame);
    final broken = Uint8List.fromList(packet)..[16] ^= 1;
    await expectLater(b.open(broken), throwsA(anything));
    b.rotate(List.filled(32, 8), 5);
    await expectLater(b.open(packet), throwsStateError);
    a.rotate(List.filled(32, 8), 5);
    expect(await a.open(await b.seal(frame)), frame);
  });

  test('AI output, error, metadata and capture details survive decoding', () {
    final job = AIJob.fromJson({
      'result_ref': {'summary': 'ok'},
      'started_at': 'then',
      'metadata': {'language': 'en'},
      'project_id': 'p'
    });
    expect(job.resultRef, {'summary': 'ok'});
    expect(job.projectId, 'p');
    expect(job.startedAt, 'then');
    expect(job.metadata, {'language': 'en'});
    expect(
        AIJob.fromJson({'error_message': 'invalid'}).errorMessage, 'invalid');
    final state = RecordingStatus.fromJson(
        {'recording': true, 'paused': true, 'partial': true});
    expect(state.recording && state.paused && state.partial, isTrue);
  });
}
