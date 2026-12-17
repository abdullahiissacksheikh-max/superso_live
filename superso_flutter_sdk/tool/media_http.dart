// Isolated test harness input. Never print the fixture or a raw exception.
import 'dart:convert';
import 'dart:io';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

Future<void> main() async {
  int step = 0;
  Superso? client;
  try {
    final f = (jsonDecode(await stdin.transform(utf8.decoder).join()) as Map)
        .cast<String, String>();
    final uri = Uri.parse(f['base']!);
    if (uri.host != '127.0.0.1' || uri.scheme != 'http' || uri.path != '/v1') {
      throw StateError('origin');
    }
    client = Superso(
        baseUrl: f['base']!, apiKey: f['key']!, retryPolicy: RetryPolicy.none);
    client.setAccessToken(f['user']!);
    final m = client.media;
    final s = f['session']!;
    m.tokens.store(sessionId: s, participantId: f['pid']!, token: f['proof']!);
    step = 1;
    if ((await m.sessions.get(s)).data.id != s) throw StateError('session');
    step = 2;
    await m.sessions.setConsent(s, {
      'consent_state': 'granted',
      'scope': ['camera']
    });
    final consent =
        (await m.sessions.getConsent(s, participantId: f['pid'])).data;
    if (consent.participantId != f['pid'] ||
        (consent.raw['scope'] as List).single != 'camera') {
      throw StateError('scope');
    }
    step = 3;
    if ((await m.sessions.recordingStatus(s)).data) throw StateError('capture');
    step = 4;
    final src = (await m.createRtmpSource(s, name: 'dart-qa')).data;
    final next = (await m.regenerateStreamKey(s, src.id)).data;
    if (next.name != src.name ||
        next.streamKey == null ||
        next.streamKey == src.streamKey) {
      throw StateError('rotation');
    }
    await m.deleteRtmpSource(s, src.id);
    step = 5;
    final job = (await m.requestAIJob(s, purpose: 'summary')).data;
    if (job.state != 'pending' || job.projectId != f['project']) {
      throw StateError('job');
    }
    await m.cancelAIJob(s, job.id);
    if ((await m.getAIJob(s, job.id)).data.state != 'cancelled') {
      throw StateError('cancel');
    }
    step = 6;
    final leg =
        (await m.dialOut(s, phoneNumber: '+12025550123', provider: 'internal'))
            .data;
    if (leg.provider != 'internal') throw StateError('leg');
    await m.hangupSipLeg(s, leg.id);
    if (!(await m.listSipLegs(s))
        .data
        .any((l) => l.id == leg.id && l.state == 'ended')) {
      throw StateError('hangup');
    }
    step = 7;
    bool refused = false;
    try {
      await m.sessions.getConsent(s, participantId: f['foreign']);
    } on SupersoError catch (e) {
      refused = e.status == 404;
    }
    if (!refused) throw StateError('scope');
    stdout.write('ok');
  } catch (_) {
    stdout.write(step);
    exitCode = 1;
  } finally {
    await client?.dispose();
  }
}
