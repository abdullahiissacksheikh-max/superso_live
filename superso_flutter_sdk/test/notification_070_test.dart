// 0.7.0: queue.retry, preferences.categories/languages/preview,
// getEventTemplates/testEvent, channels.list/get.

import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

({Superso s, List<http.Request> requests}) make([Object? data]) {
  final requests = <http.Request>[];
  final config = SupersoConfig(
      baseUrl: 'https://api.test/v1',
      apiKey: 'sp_test_key',
      retryPolicy: RetryPolicy.none);
  final s = Superso(
    baseUrl: 'https://api.test/v1',
    httpClient: SupersoHttpClient(config, httpClient: MockClient((r) async {
      requests.add(r);
      return http.Response(
          jsonEncode({'success': true, 'message': 'ok', 'data': data}), 200,
          headers: {'content-type': 'application/json'});
    })),
  );
  return (s: s, requests: requests);
}

Object? body(http.Request r) => r.body.isEmpty ? null : jsonDecode(r.body);

void main() {
  group('queue.retry', () {
    test('POSTs /queue/:id/retry with an encoded id', () async {
      final h = make();
      await h.s.notification.queue.retry('q/1 2');
      expect(h.requests.single.method, 'POST');
      expect(h.requests.single.url.path,
          '/v1/notifications/queue/q%2F1%202/retry');
    });

    test('rejects an empty id before any request', () {
      final h = make();
      expect(() => h.s.notification.queue.retry(''),
          throwsA(isA<ValidationError>()));
      expect(h.requests, isEmpty);
    });
  });

  group('preferences', () {
    test('categories sends user_id only when given and decodes items',
        () async {
      final h = make([
        {'key': 'marketing', 'name': 'Marketing', 'enabled': true}
      ]);
      final res = await h.s.notification.preferences.categories();
      expect(res.data.single.key, 'marketing');
      expect(res.data.single.enabled, isTrue);
      await h.s.notification.preferences.categories(userId: 'u 1');
      expect(h.requests[0].method, 'GET');
      expect(
          h.requests[0].url.path, '/v1/notifications/preferences/categories');
      expect(h.requests[0].url.queryParameters.containsKey('user_id'), isFalse);
      expect(h.requests[1].url.queryParameters['user_id'], 'u 1');
    });

    test('languages GETs /preferences/languages', () async {
      final h = make([
        {'value': 'en', 'label': 'English'}
      ]);
      final res = await h.s.notification.preferences.languages();
      expect(res.data.single.value, 'en');
      expect(res.data.single.label, 'English');
      expect(h.requests.single.method, 'GET');
      expect(h.requests.single.url.path,
          '/v1/notifications/preferences/languages');
    });

    test('preview POSTs only the supplied fields', () async {
      final h = make({
        'will_receive': false,
        'blocked_by': 'channel_disabled',
        'channels': {'email': false, 'push': true},
        'notes': ['email disabled'],
      });
      final res = await h.s.notification.preferences
          .preview(channel: NotificationChannel.email, category: 'marketing');
      expect(res.data.willReceive, isFalse);
      expect(res.data.blockedBy, 'channel_disabled');
      expect(res.data.channels, {'email': false, 'push': true});
      expect(res.data.notes, ['email disabled']);
      await h.s.notification.preferences.preview();
      await h.s.notification.preferences
          .preview(userId: 'u1', channel: NotificationChannel.push);
      expect(h.requests[0].method, 'POST');
      expect(h.requests[0].url.path, '/v1/notifications/preferences/preview');
      expect(
          body(h.requests[0]), {'channel': 'email', 'category': 'marketing'});
      expect(body(h.requests[1]), <String, dynamic>{});
      expect(body(h.requests[2]), {'user_id': 'u1', 'channel': 'push'});
    });
  });

  group('events', () {
    test('getEventTemplates GETs /events/:id/templates and decodes items',
        () async {
      final h = make({
        'items': [
          {
            'channel': 'email',
            'template_slug': 'welcome',
            'is_template_active': true
          }
        ],
        'total': 1,
      });
      final res = await h.s.notification.getEventTemplates('e/1');
      expect(res.data.total, 1);
      expect(res.data.items.single.channel, NotificationChannel.email);
      expect(res.data.items.single.templateSlug, 'welcome');
      expect(h.requests.single.method, 'GET');
      expect(h.requests.single.url.path,
          '/v1/notifications/events/e%2F1/templates');
      expect(() => h.s.notification.getEventTemplates(''),
          throwsA(isA<ValidationError>()));
      expect(h.requests, hasLength(1));
    });

    test('testEvent POSTs /events/:id/test with the request body', () async {
      final h = make(
          {'event_id': 'e1', 'is_dry_run': true, 'deliveries': <Object>[]});
      final res = await h.s.notification.testEvent(
        'e 1',
        recipientId: 'u1',
        recipientRef: 'ref',
        context: {'name': 'Ada'},
        channels: [NotificationChannel.email],
        dryRun: true,
      );
      expect(res.data.raw['is_dry_run'], isTrue);
      expect(h.requests.single.method, 'POST');
      expect(h.requests.single.url.path, '/v1/notifications/events/e%201/test');
      expect(body(h.requests.single), {
        'recipient_id': 'u1',
        'recipient_ref': 'ref',
        'context': {'name': 'Ada'},
        'channels': ['email'],
        'dry_run': true,
      });
    });

    test('testEvent validates id and recipientId before any request', () {
      final h = make();
      expect(() => h.s.notification.testEvent('', recipientId: 'u1'),
          throwsA(isA<ValidationError>()));
      expect(() => h.s.notification.testEvent('e1', recipientId: ' '),
          throwsA(isA<ValidationError>()));
      expect(h.requests, isEmpty);
    });
  });

  group('channels', () {
    const detail = {
      'channel': 'email',
      'name': 'Email',
      'description': 'Email delivery',
      'enabled': true,
    };

    test('list GETs /channels', () async {
      final h = make([detail]);
      final res = await h.s.notification.channels.list();
      expect(res.data.single.channel, NotificationChannel.email);
      expect(res.data.single.name, 'Email');
      expect(res.data.single.enabled, isTrue);
      expect(h.requests.single.method, 'GET');
      expect(h.requests.single.url.path, '/v1/notifications/channels');
    });

    test('get GETs /channels/:channel', () async {
      final h = make(detail);
      final res = await h.s.notification.channels.get(NotificationChannel.sms);
      expect(res.data.description, 'Email delivery');
      expect(h.requests.single.method, 'GET');
      expect(h.requests.single.url.path, '/v1/notifications/channels/sms');
    });
  });

  group('0.7.0 user-scoped preferences and devices', () {
    test('preferences get/update/reset send user_id only when given', () async {
      final h = make(<String, dynamic>{});
      final p = h.s.notification.preferences;
      await p.get();
      await p.get('u1');
      await p.update(emailEnabled: false);
      await p.update(userId: 'u1', pushEnabled: true);
      await p.reset();
      await p.reset('u1');
      expect(h.requests[0].method, 'GET');
      expect(h.requests[0].url.path, '/v1/notifications/preferences');
      expect(h.requests[0].url.queryParameters.containsKey('user_id'), isFalse);
      expect(h.requests[1].url.queryParameters['user_id'], 'u1');
      expect(h.requests[2].method, 'PATCH');
      expect(body(h.requests[2]), {'email_enabled': false});
      expect(body(h.requests[3]), {'user_id': 'u1', 'push_enabled': true});
      expect(h.requests[4].url.path, '/v1/notifications/preferences/reset');
      expect(body(h.requests[4]), <String, dynamic>{});
      expect(body(h.requests[5]), {'user_id': 'u1'});
    });

    test('devices register/list send user_id only when given', () async {
      final h = make(<String, dynamic>{});
      final d = h.s.notification.devices;
      await d.register(deviceToken: 't1', platform: DevicePlatform.android);
      await d.register(
          userId: 'u1', deviceToken: 't2', platform: DevicePlatform.ios);
      await d.list();
      expect(
          body(h.requests[0]), {'device_token': 't1', 'platform': 'android'});
      expect(body(h.requests[1]),
          {'user_id': 'u1', 'device_token': 't2', 'platform': 'ios'});
      expect(h.requests[2].url.path, '/v1/notifications/devices');
      expect(h.requests[2].url.queryParameters.containsKey('user_id'), isFalse);
    });

    test('device path params are validated before any request', () {
      final h = make();
      final d = h.s.notification.devices;
      expect(() => d.update(''), throwsA(isA<ValidationError>()));
      expect(() => d.unregister('..'), throwsA(isA<ValidationError>()));
      expect(() => d.register(deviceToken: ' ', platform: DevicePlatform.web),
          throwsA(isA<ValidationError>()));
      expect(h.requests, isEmpty);
    });

    test('FORBIDDEN_USER → PermissionError; TRUSTED_KEY_REQUIRED typed',
        () async {
      var h = makeError(403, 'FORBIDDEN_USER');
      await expectLater(
          h.s.notification.preferences.get('someone-else'),
          throwsA(isA<PermissionError>()
              .having((e) => e.backendCode, 'backendCode', 'FORBIDDEN_USER')));
      h = makeError(403, 'TRUSTED_KEY_REQUIRED');
      await expectLater(h.s.notification.preferences.listAll(),
          throwsA(isA<TrustedKeyRequiredError>()));
      h = makeError(401, 'MISSING_ACCESS_TOKEN');
      await expectLater(h.s.notification.devices.list(),
          throwsA(isA<UserTokenRequiredError>()));
    });

    test('415 UNSUPPORTED_MEDIA_TYPE keeps status and backendCode', () async {
      final h = makeError(415, 'UNSUPPORTED_MEDIA_TYPE');
      await expectLater(
          h.s.notification.preferences.update(emailEnabled: true),
          throwsA(isA<NotificationError>()
              .having((e) => e.status, 'status', 415)
              .having((e) => e.backendCode, 'backendCode',
                  'UNSUPPORTED_MEDIA_TYPE')));
    });
  });
}

({Superso s, List<http.Request> requests}) makeError(int status, String code) {
  final requests = <http.Request>[];
  final config = SupersoConfig(
      baseUrl: 'https://api.test/v1',
      apiKey: 'sp_test_key',
      retryPolicy: RetryPolicy.none);
  final s = Superso(
    baseUrl: 'https://api.test/v1',
    httpClient: SupersoHttpClient(config, httpClient: MockClient((r) async {
      requests.add(r);
      return http.Response(
          jsonEncode({
            'success': false,
            'error': {'code': code, 'message': 'm'},
          }),
          status,
          headers: {'content-type': 'application/json'});
    })),
  );
  return (s: s, requests: requests);
}
