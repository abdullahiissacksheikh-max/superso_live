import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

import '../lib/notifications.dart';

Superso _sdk(MockClient transport) {
  final config = SupersoConfig(
    baseUrl: 'https://project.example/v1',
    apiKey: 'fixture key',
    accessToken: 'fixture token',
    retryPolicy: RetryPolicy.none,
  );
  return Superso(
    baseUrl: config.baseUrl,
    httpClient: SupersoHttpClient(config, httpClient: transport),
  );
}

http.Response _ok(Object? data) => http.Response(
      jsonEncode(<String, Object?>{'success': true, 'data': data}),
      200,
      headers: <String, String>{'content-type': 'application/json'},
    );

Map<String, dynamic> _body(http.Request request) =>
    jsonDecode(request.body) as Map<String, dynamic>;

void main() {
  test(
    'send, selected broadcast, template test send and event dry run',
    () async {
      final requests = <http.Request>[];
      final sdk = _sdk(
        MockClient((request) async {
          requests.add(request);
          if (request.url.path.contains('/templates/')) {
            return _ok(<String, Object?>{'channel': 'email'});
          }
          if (request.url.path.endsWith('/broadcast')) {
            return _ok(<String, Object?>{
              'batch_id': 'batch-1',
              'total_count': 1,
            });
          }
          if (request.url.path.endsWith('/trigger')) {
            return _ok(<String, Object?>{
              'is_dry_run': true,
              'deliveries': <Object>[
                <String, Object?>{'rendered_body': 'Order ready'},
              ],
            });
          }
          return _ok(<String, Object?>{'log_id': 'log-1', 'queued': 1});
        }),
      );
      addTearDown(sdk.dispose);
      final workflows = NotificationWorkflows(sdk);

      final single = await workflows.sendOrderReady('user-1');
      expect(single.data.id, 'log-1');
      expect(single.data.queued, 1);
      expect(_body(requests[0]), <String, Object?>{
        'channel': 'inapp',
        'recipient_id': 'user-1',
        'subject': 'Order ready',
        'body': 'Your order is ready for pickup.',
      });

      final broadcast = await workflows.sendPickupNotice(<String>['user-1']);
      expect(broadcast.data.id, isNull);
      expect(broadcast.data.queued, isNull);
      expect(broadcast.data.raw['batch_id'], 'batch-1');
      expect(_body(requests[1])['target_mode'], 'selected_users');
      expect(_body(requests[1])['recipient_ids'], <String>['user-1']);

      final rendered = await workflows.renderOrderEvent(
        eventKey: 'orders.ready',
        userId: 'user-1',
        orderNumber: '42',
      );
      expect(rendered.data.raw['is_dry_run'], isTrue);
      expect(_body(requests[2]), <String, Object?>{
        'event_key': 'orders.ready',
        'recipient_id': 'user-1',
        'channels': <String>['inapp'],
        'dry_run': true,
        'context': <String, String>{'order_number': '42'},
      });

      await workflows.sendTemplateTest(
        templateId: 'template/1',
        testRecipientId: 'user-2',
        variables: <String, dynamic>{'order_number': '42'},
      );
      expect(_body(requests[4]), <String, Object?>{
        'channel': 'email',
        'recipient_id': 'user-2',
        'template_id': 'template/1',
        'variables': <String, String>{'order_number': '42'},
      });
      expect(
        requests.map((request) => '${request.method} ${request.url}'),
        <String>[
          'POST https://project.example/v1/notifications/send',
          'POST https://project.example/v1/notifications/broadcast',
          'POST https://project.example/v1/notifications/trigger',
          'GET https://project.example/v1/notifications/templates/template%2F1',
          'POST https://project.example/v1/notifications/send',
        ],
      );
      for (final request in requests) {
        expect(request.headers['x-api-key'], 'fixture key');
        expect(request.headers['authorization'], 'Bearer fixture token');
      }
    },
  );

  test('event mapping, inbox filters and POST click', () async {
    final requests = <http.Request>[];
    final sdk = _sdk(
      MockClient((request) async {
        requests.add(request);
        if (request.url.path.endsWith('/templates')) {
          return _ok(<String, Object?>{
            'items': <Object>[
              <String, Object?>{
                'channel': 'inapp',
                'template_slug': 'ready',
                'is_template_active': true,
              },
            ],
          });
        }
        if (request.url.path.endsWith('/click')) {
          return _ok(<String, Object?>{'id': 'item/1', 'clicked': true});
        }
        return _ok(<String, Object?>{'unread_count': 2});
      }),
    );
    addTearDown(sdk.dispose);
    final workflows = NotificationWorkflows(sdk);
    final mappings = await workflows.mapOrderTemplate('event/1', 'ready');
    expect(mappings.data.single.templateSlug, 'ready');
    expect(requests[0].method, 'PATCH');
    expect(
      requests[0].url.path,
      '/v1/notifications/events/event%2F1/templates',
    );
    expect(_body(requests[0]), <String, Object?>{
      'templates': <Object>[
        <String, String>{'channel': 'inapp', 'template_slug': 'ready'},
      ],
    });
    await sdk.notification.updateStatus('event/1', false);
    expect(_body(requests[1]), <String, Object?>{'active': false});

    final inbox = await workflows.unreadInbox('user/1');
    expect(inbox.data.unreadCount, 2);
    expect(requests[2].url.queryParameters, <String, String>{
      'user_id': 'user/1',
      'unread': 'true',
      'archived': 'false',
      'limit': '20',
      'offset': '0',
      'sort': 'created_at_desc',
    });
    final item = await workflows.recordInboxTap('item/1');
    expect(item.data.clicked, isTrue);
    expect(requests[3].method, 'POST');
    expect(requests[3].url.path, '/v1/notifications/inbox/item%2F1/click');
    expect(requests[3].body, isEmpty);
  });

  test(
    'schedule, device, preferences and analytics use wire enums and keys',
    () async {
      final requests = <http.Request>[];
      final sdk = _sdk(
        MockClient((request) async {
          requests.add(request);
          return _ok(<String, Object?>{'total_sent': 5});
        }),
      );
      addTearDown(sdk.dispose);
      final workflows = NotificationWorkflows(sdk);
      await workflows.scheduleReminder(
        userId: 'user-1',
        templateId: 'template-1',
        runAt: DateTime.utc(2030, 1, 2, 10),
      );
      expect(_body(requests[0]), <String, Object?>{
        'name': 'Pickup reminder',
        'channel': 'inapp',
        'recipient_type': 'user',
        'schedule_type': 'once',
        'template_id': 'template-1',
        'recipient_ref': 'user-1',
        'run_at': '2030-01-02T10:00:00.000Z',
      });
      await workflows.registerAndroidToken(
        userId: 'user-1',
        deviceToken: 'fixture device token',
      );
      expect(_body(requests[1]), <String, Object?>{
        'user_id': 'user-1',
        'device_token': 'fixture device token',
        'platform': 'android',
        'provider': 'fcm',
      });
      await workflows.disablePush('user-1');
      expect(_body(requests[2]), <String, Object?>{
        'user_id': 'user-1',
        'push_enabled': false,
      });
      final analytics = await sdk.notification.analytics(days: 7);
      expect(requests[3].url.queryParameters, <String, String>{
        'days': '7',
        'channel': 'all',
      });
      expect(analytics.data.metric('total_sent'), 5);
    },
  );

  test(
    'local validation throws before dispatch and HTTP 422 maps to base error',
    () async {
      var requestCount = 0;
      var status = 422;
      final sdk = _sdk(
        MockClient((request) async {
          requestCount++;
          return http.Response(
            '{"error":{"message":"Fixture failure","details":{"reason":"fixture"}}}',
            status,
          );
        }),
      );
      addTearDown(sdk.dispose);
      final n = sdk.notification;
      expect(
        () => n.send(channel: NotificationChannel.email, recipientId: 'user-1'),
        throwsA(isA<ValidationError>()),
      );
      expect(
        () => n.broadcast(
          channel: NotificationChannel.inapp,
          targetMode: BroadcastTargetMode.selectedUsers,
          body: 'Notice',
        ),
        throwsA(isA<ValidationError>()),
      );
      expect(() => n.inbox.search('  '), throwsA(isA<ValidationError>()));
      expect(
        () => n.devices.register(
          userId: 'user-1',
          deviceToken: '',
          platform: DevicePlatform.android,
        ),
        throwsA(isA<ValidationError>()),
      );
      expect(
        () =>
            n.schedules.update('schedule-1', status: ScheduleStatus.completed),
        throwsA(isA<ValidationError>()),
      );
      expect(requestCount, 0);
      await expectLater(
        n.trigger(eventKey: 'orders.ready', recipientId: 'user-1'),
        throwsA(
          isA<NotificationError>()
              .having(
                (error) => error.runtimeType,
                'concrete type',
                NotificationError,
              )
              .having((error) => error.status, 'status', 422)
              .having((error) => error.code, 'code', 'VALIDATION_ERROR')
              .having((error) => error.details, 'details', <String, String>{
            'reason': 'fixture',
          }),
        ),
      );
      status = 403;
      await expectLater(n.inbox.list(), throwsA(isA<PermissionError>()));
      expect(requestCount, 2);
    },
  );

  test(
    '0.6.0 token-bound inbox, typed policy errors and invalid ids',
    () async {
      final bodies = <String>[];
      var reply = () => _ok(null);
      final sdk = _sdk(
        MockClient((request) async {
          bodies.add('${request.method} ${request.url.path} ${request.body}');
          return reply();
        }),
      );
      addTearDown(sdk.dispose);
      final n = sdk.notification;
      // A signed-in user omits userId; the backend takes it from the token.
      await n.inbox.readAll();
      await n.inbox.archiveAll();
      await n.inbox.deleteAll();
      expect(bodies.every((b) => !b.contains('user_id')), isTrue);
      reply = () => http.Response(
            jsonEncode(<String, Object?>{
              'success': false,
              'error': <String, Object?>{
                'code': AuthorizationErrorCodes.policyDenied,
                'message': 'denied',
                'details': <String, Object?>{'policy': 'notifications.send'},
              },
            }),
            403,
            headers: <String, String>{'content-type': 'application/json'},
          );
      await expectLater(
        n.inbox.readAll(),
        throwsA(
          isA<PolicyDeniedError>()
              .having((e) => e.policy, 'policy', 'notifications.send')
              .having(isAuthorizationPolicyError, 'policy error', isTrue),
        ),
      );
      reply = () => http.Response(
            jsonEncode(<String, Object?>{
              'success': false,
              'error': <String, Object?>{
                'code': AuthorizationErrorCodes.forbiddenUser,
                'message': 'other user',
              },
            }),
            403,
            headers: <String, String>{'content-type': 'application/json'},
          );
      await expectLater(
        n.inbox.readAll('someone-else'),
        throwsA(
          isA<PermissionError>().having(
            (e) => e.backendCode,
            'backendCode',
            AuthorizationErrorCodes.forbiddenUser,
          ),
        ),
      );
      final requestCount = bodies.length;
      // Invalid ids are rejected before any request; the notification wrapper
      // reports them as NotificationError with code VALIDATION_ERROR.
      await expectLater(
        () => n.inbox.get('..'),
        throwsA(
          isA<NotificationError>().having(
            (e) => e.code,
            'code',
            'VALIDATION_ERROR',
          ),
        ),
      );
      expect(bodies.length, requestCount);
    },
  );

  test(
    '0.7.0 optional userId, new routes, dry-run test and encoded ids',
    () async {
      final requests = <http.Request>[];
      final sdk = _sdk(
        MockClient((request) async {
          requests.add(request);
          final path = request.url.path;
          if (path.endsWith('/categories')) {
            return _ok(<Object>[
              <String, Object?>{
                'key': 'orders',
                'name': 'Orders',
                'enabled': true,
              },
            ]);
          }
          if (path.endsWith('/preview')) {
            return _ok(<String, Object?>{
              'will_receive': false,
              'blocked_by': 'channel_disabled',
              'channels': <String, bool>{'push': false},
              'notes': <String>['push is off'],
            });
          }
          if (path.endsWith('/channels')) {
            return _ok(<Object>[
              <String, Object?>{
                'channel': 'push',
                'name': 'Push',
                'description': 'Mobile push',
                'enabled': true,
              },
            ]);
          }
          if (path.endsWith('/templates')) {
            return _ok(<String, Object?>{
              'items': <Object>[
                <String, Object?>{'channel': 'inapp', 'template_slug': 'ready'},
              ],
              'total': 1,
            });
          }
          if (path.endsWith('/test')) {
            return _ok(<String, Object?>{'is_dry_run': true});
          }
          return _ok(<String, Object?>{});
        }),
      );
      addTearDown(sdk.dispose);
      final workflows = NotificationWorkflows(sdk);

      await workflows.registerOwnAndroidToken('fixture device token');
      expect(_body(requests[0]), <String, Object?>{
        'device_token': 'fixture device token',
        'platform': 'android',
        'provider': 'fcm',
      });
      await workflows.disableOwnPush();
      expect(_body(requests[1]), <String, Object?>{'push_enabled': false});
      await sdk.notification.preferences.get();
      await sdk.notification.preferences.reset();
      expect(requests[2].url.queryParameters, isEmpty);
      expect(_body(requests[3]), isEmpty);

      final categories = await workflows.categories();
      expect(categories.data.single.key, 'orders');
      expect(requests[4].url.queryParameters, isEmpty);
      await sdk.notification.preferences.categories(userId: 'user/1');
      expect(requests[5].url.queryParameters, <String, String>{
        'user_id': 'user/1',
      });
      final preview = await workflows.previewPush('orders');
      expect(preview.data.willReceive, isFalse);
      expect(preview.data.blockedBy, 'channel_disabled');
      expect(_body(requests[6]), <String, Object?>{
        'channel': 'push',
        'category': 'orders',
      });
      await sdk.notification.preferences.languages();
      expect(requests[7].url.path, '/v1/notifications/preferences/languages');

      final channels = await workflows.channelStates();
      expect(channels.data.single.enabled, isTrue);
      await sdk.notification.channels.get(NotificationChannel.push);
      expect(requests[9].url.path, '/v1/notifications/channels/push');

      final mappings = await workflows.eventTemplates('event/1');
      expect(mappings.data.total, 1);
      expect(
        requests[10].url.path,
        '/v1/notifications/events/event%2F1/templates',
      );
      await workflows.testEventDryRun(
        eventId: 'event/1',
        testRecipientId: 'user-2',
      );
      expect(requests[11].method, 'POST');
      expect(requests[11].url.path, '/v1/notifications/events/event%2F1/test');
      expect(_body(requests[11]), <String, Object?>{
        'recipient_id': 'user-2',
        'channels': <String>['inapp'],
        'dry_run': true,
      });
      await workflows.retryQueueItem('queue/1');
      expect(requests[12].method, 'POST');
      expect(requests[12].url.path, '/v1/notifications/queue/queue%2F1/retry');

      final count = requests.length;
      expect(
        () => sdk.notification.devices.unregister(''),
        throwsA(isA<ValidationError>()),
      );
      expect(
        () => sdk.notification.testEvent('event-1', recipientId: ' '),
        throwsA(isA<ValidationError>()),
      );
      expect(requests.length, count);
    },
  );
}
