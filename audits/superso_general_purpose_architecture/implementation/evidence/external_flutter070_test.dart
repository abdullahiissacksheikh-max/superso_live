// Fresh external package using only the published superso_flutter_sdk 0.7.0
// against local Staging (real HTTP). Credentials read from the ignored
// accounts file; never printed.
import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

const origin = 'http://localhost:8081';

Map<String, String> accounts() {
  final f = File(Platform.environment['ACCOUNTS_FILE']!);
  final out = <String, String>{};
  for (final l in f.readAsLinesSync()) {
    final i = l.indexOf('=');
    if (i > 0 && RegExp(r'^[A-Z_]+$').hasMatch(l.substring(0, i))) {
      out[l.substring(0, i)] = l.substring(i + 1);
    }
  }
  return out;
}

Future<Map<String, dynamic>> owner(String m, String p, Object? b, [String? jwt]) async {
  final req = http.Request(m, Uri.parse('$origin/api/v1$p'))..headers['Content-Type'] = 'application/json';
  if (jwt != null) req.headers['Authorization'] = 'Bearer $jwt';
  if (b != null) req.body = jsonEncode(b);
  final r = await http.Response.fromStream(await req.send());
  return (jsonDecode(r.body.isEmpty ? '{}' : r.body) as Map).cast<String, dynamic>();
}

void main() {
  test('published 0.7.0 against Staging', () async {
    final env = accounts();
    final login = await owner('POST', '/admin/login',
        {'email': env['STAGING_DEVELOPER_EMAIL'], 'password': env['STAGING_DEVELOPER_PASSWORD']});
    final jwt = (login['data']?['access_token'] ?? login['data']?['token']) as String;
    final pid = (await owner('POST', '/projects/', {
      'name': 'External Flutter 0.7.0 ${DateTime.now().millisecondsSinceEpoch}',
      'description': 'disposable', 'environment': 'development', 'region': 'africa', 'timezone': 'UTC', 'color': 'blue'
    }, jwt))['data']['id'] as String;
    final key = (await owner('POST', '/projects/$pid/api-keys/', {
      'name': 'ext', 'permissions': ['read', 'write', 'delete'], 'allowed_domains': [], 'allowed_ips': [], 'expires_in': '30d'
    }, jwt))['data']['plain_key'] as String;
    await owner('PUT', '/projects/$pid/database/rules', {'collection': 'notes', 'rules': {'read': 'owner', 'write': 'owner'}}, jwt);
    await owner('POST', '/projects/$pid/database/rules/deploy', {'collection': 'notes'}, jwt);

    expect(() => Superso(baseUrl: origin, apiKey: key), throwsA(isA<ConfigurationError>()));

    Future<Superso> mk(String tag) async {
      final s = Superso(baseUrl: '$origin/v1', apiKey: key, timeout: const Duration(seconds: 90));
      final email = 'extf-$tag-${DateTime.now().microsecondsSinceEpoch}@example.test';
      await s.auth.email.register(email: email, password: 'Correct-Horse-9x!', name: tag);
      await s.auth.email.login(email: email, password: 'Correct-Horse-9x!');
      return s;
    }

    final alice = await mk('alice');
    final bob = await mk('bob');
    await alice.database.documents.create('notes', {'t': 'a'}, docId: 'a1');
    await bob.database.documents.create('notes', {'t': 'b'}, docId: 'b1');
    final page = await alice.database.documents.list('notes');
    final ids = page.data.items.map((d) => d.docId).toList();
    expect(ids, contains('a1'));
    expect(ids, isNot(contains('b1')));
    await expectLater(alice.database.documents.get('notes', 'b1'),
        throwsA(isA<SupersoError>().having((e) => e.status, 'status', 403)));
    await expectLater(
        alice.auth.users.create(CreateUserRequest(email: 'x-${DateTime.now().microsecondsSinceEpoch}@example.test')),
        throwsA(isA<PolicyDeniedError>().having((e) => e.policy, 'policy', 'users.create')));
    await expectLater(alice.payment.hpp.refund(transactionId: 't1', amount: 1), throwsA(isA<TrustedKeyRequiredError>()));
    await expectLater(alice.notification.send(channel: NotificationChannel.inapp, recipientId: 'x', body: 'b'),
        throwsA(isA<PolicyDeniedError>()));
    final devices = await alice.auth.devices.list();
    expect(devices.data, isA<List<AuthDevice>>());

    // 0.7.0: notification methods and user scoping from the token.
    final langs = await alice.notification.preferences.languages();
    expect(langs.data, isNotEmpty);
    final channels = await alice.notification.channels.list();
    expect(channels.data, isA<List<NotificationChannelDetail>>());
    final prefs = await alice.notification.preferences.get();
    expect(prefs.data, isA<NotificationPreference>());
    final cats = await alice.notification.preferences.categories();
    expect(cats.data, isA<List<NotificationPreferenceCategory>>());
    final dev = await alice.notification.devices.register(
        deviceToken: 'extf-${DateTime.now().microsecondsSinceEpoch}', platform: DevicePlatform.web);
    final mine = await alice.notification.devices.list();
    expect(mine.data.items.map((d) => d.id), contains(dev.data.id));
    final bobsId = (await bob.notification.devices.register(
            deviceToken: 'extf-b-${DateTime.now().microsecondsSinceEpoch}', platform: DevicePlatform.web))
        .data
        .userId;
    await expectLater(
        alice.notification.devices.register(userId: bobsId, deviceToken: 'x-${DateTime.now().microsecondsSinceEpoch}', platform: DevicePlatform.web),
        throwsA(isA<SupersoError>().having((e) => e.status, 'status', 403)));
    expect(dev.data.userId, isNot(bobsId));
  }, timeout: const Timeout(Duration(minutes: 8)));
}
