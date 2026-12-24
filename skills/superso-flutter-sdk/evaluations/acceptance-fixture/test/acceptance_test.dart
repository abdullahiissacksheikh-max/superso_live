import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';
import 'package:unrelated_flutter_acceptance/recipes.dart';

const _base = 'https://acceptance.example.invalid/v1';
const _projectKey = 'mock-project-key';

Superso _mockSdk(Future<http.Response> Function(http.Request) handler) {
  final transport = MockClient(handler);
  final sdk = Superso(
    baseUrl: _base,
    httpClient: SupersoHttpClient(
      SupersoConfig(
        baseUrl: _base,
        apiKey: _projectKey,
        retryPolicy: RetryPolicy.none,
      ),
      httpClient: transport,
    ),
  );
  addTearDown(() async {
    try {
      await sdk.dispose();
    } finally {
      transport.close();
    }
  });
  return sdk;
}

http.Response _ok(Map<String, Object?> data) => http.Response(
      jsonEncode({'success': true, 'message': 'OK', 'data': data}),
      200,
      headers: {'content-type': 'application/json'},
    );

void _expectRequest(http.Request request, String method, String route) {
  expect(request.method, method);
  expect(request.url.toString(), '$_base$route');
  expect(request.headers['x-api-key'], _projectKey);
}

void main() {
  test('top-level login captures credentials for the profile request',
      () async {
    final calls = <String>[];
    final sdk = _mockSdk((request) async {
      calls.add(request.url.path);
      const user = {'id': 'user-1', 'provider': 'email'};
      if (calls.length == 1) {
        _expectRequest(request, 'POST', '/auth/login');
        expect(request.headers['authorization'], isNull);
        expect(jsonDecode(request.body), {
          'email': 'reader@example.invalid',
          'password': 'mock-password',
        });
        return _ok({
          'user': user,
          'access_token': 'mock-access',
          'refresh_token': 'mock-refresh',
        });
      }
      _expectRequest(request, 'GET', '/auth/me');
      expect(request.headers['authorization'], 'Bearer mock-access');
      return _ok(user);
    });

    final result = await loginAndLoadProfile(
      sdk,
      email: 'reader@example.invalid',
      password: 'mock-password',
    );
    expect(result.success, isTrue);
    expect(result.data.id, 'user-1');
    expect(sdk.auth.tokens.getRefreshToken(), 'mock-refresh');
    expect(calls, ['/v1/auth/login', '/v1/auth/me']);
  });

  test('database sends a filter and decodes a document page', () async {
    final sdk = _mockSdk((request) async {
      _expectRequest(request, 'POST', '/database/query');
      expect(jsonDecode(request.body), {
        'collection': 'tasks',
        'where': [
          {'field': 'status', 'op': '==', 'value': 'open'},
        ],
        'limit': 5,
      });
      return _ok({
        'documents': [
          {
            'doc_id': 'task-1',
            'collection': 'tasks',
            'data': {'status': 'open'},
          },
        ],
        'total': 1,
        'has_more': false,
      });
    });

    final result = await listOpenTasks(sdk);
    expect(result.success, isTrue);
    expect(result.data.total, 1);
    expect(result.data.items.single.docId, 'task-1');
    expect(result.data.items.single.data['status'], 'open');
  });

  test('realtime publishes through the versioned REST route', () async {
    final sdk = _mockSdk((request) async {
      _expectRequest(request, 'POST', '/realtime/publish');
      expect(jsonDecode(request.body), {
        'channel': 'broadcast/tasks',
        'event': 'task.updated',
        'data': {'task_id': 'task-1'},
      });
      return _ok({'channel': 'broadcast/tasks', 'event': 'task.updated'});
    });

    final result = await publishTaskUpdate(sdk, 'task-1');
    expect(result.success, isTrue);
    expect(result.data.channel, 'broadcast/tasks');
    expect(result.data.event, 'task.updated');
  });

  test('media decodes the ICE candidate signaling payload', () {
    const wire = {
      'candidate': 'candidate:1 1 UDP 1 192.0.2.10 5000 typ host',
      'sdpMid': 'audio',
      'sdpMLineIndex': 0,
    };
    final candidate = decodeMediaCandidate(wire);
    expect(candidate.candidate, wire['candidate']);
    expect(candidate.sdpMid, 'audio');
    expect(candidate.sdpMLineIndex, 0);
    expect(candidate.toJson(), wire);
  });

  test('storage serializes multipart fields and file contents', () async {
    final sdk = _mockSdk((request) async {
      _expectRequest(request, 'POST', '/storage/files/upload');
      final contentType = request.headers['content-type']!;
      expect(contentType, startsWith('multipart/form-data; boundary='));
      final boundary = contentType.split('boundary=').last;
      final parts = request.body.split('--$boundary');
      expect(parts, contains(contains('name="bucket_id"\r\n\r\nbucket-1\r\n')));
      // 0.8.0 fix: tags are comma-joined, not a JSON array string.
      expect(parts, contains(contains('name="tags"\r\n\r\nnotes\r\n')));
      final file = parts.singleWhere((part) => part.contains('filename='));
      expect(file, contains('name="file"; filename="note.txt"'));
      expect(file.toLowerCase(), contains('content-type: text/plain'));
      expect(file, endsWith('\r\n\r\noffline note\r\n'));
      return _ok({
        'id': 'file-1',
        'bucket_id': 'bucket-1',
        'name': 'note.txt',
        'mime_type': 'text/plain',
        'size_bytes': 12,
        'provider': 'local',
      });
    });

    final result = await uploadNote(
      sdk,
      Uint8List.fromList(utf8.encode('offline note')),
      bucketId: 'bucket-1',
    );
    expect(result.success, isTrue);
    expect(result.data.id, 'file-1');
    expect(result.data.bucketId, 'bucket-1');
  });

  test('notification marks one inbox item as read', () async {
    final sdk = _mockSdk((request) async {
      _expectRequest(request, 'PATCH', '/notifications/inbox/item-1/read');
      expect(request.body, isEmpty);
      return _ok({'id': 'item-1', 'title': 'Task updated', 'is_read': true});
    });

    final result = await readInboxItem(sdk, 'item-1');
    expect(result.success, isTrue);
    expect(result.data.id, 'item-1');
    expect(result.data.isRead, isTrue);
  });

  test('Stripe Checkout uses the shared versioned base', () async {
    const success = 'https://shop.example.invalid/success';
    const cancel = 'https://shop.example.invalid/cancel';
    const checkout = 'https://checkout.example.invalid/session';
    final sdk = _mockSdk((request) async {
      _expectRequest(request, 'POST', '/stripe/checkout-sessions');
      expect(jsonDecode(request.body), {
        'mode': 'payment',
        'line_items': [
          {'price_id': 'price_mock', 'quantity': 1},
        ],
        'success_url': success,
        'cancel_url': cancel,
      });
      return _ok({'stripe_session_id': 'cs_mock', 'checkout_url': checkout});
    });

    final result = await createCheckout(
      sdk,
      priceId: 'price_mock',
      successUrl: success,
      cancelUrl: cancel,
    );
    expect(result.success, isTrue);
    expect(result.data.id, 'cs_mock');
    expect(result.data.url, checkout);
  });

  test('AI follow-up sends the ordered conversation history', () async {
    final requests = <Object?>[];
    final sdk = _mockSdk((request) async {
      _expectRequest(request, 'POST', '/ai/chat');
      requests.add(jsonDecode(request.body));
      return _ok({
        'message': {
          'role': 'assistant',
          'content': requests.length == 1 ? 'First answer' : 'Second answer',
        },
      });
    });

    final result = await askWithFollowUp(
      sdk,
      prompt: 'Explain tasks.',
      followUp: 'Give an example.',
    );
    const firstTurn = [
      {'role': 'system', 'content': 'Keep replies brief.'},
      {'role': 'user', 'content': 'Explain tasks.'},
    ];
    expect(requests, [
      {'messages': firstTurn},
      {
        'messages': [
          ...firstTurn,
          {'role': 'assistant', 'content': 'First answer'},
          {'role': 'user', 'content': 'Give an example.'},
        ],
      },
    ]);
    expect(result, 'Second answer');
  });
}
