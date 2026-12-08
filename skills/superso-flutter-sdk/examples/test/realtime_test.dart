import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

import '../lib/realtime.dart';

void main() {
  test('loopback socket receives correlated replies and filtered events',
      () async {
    final server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    final handshake = Completer<Uri>();
    final peerReady = Completer<WebSocket>();
    final writes = <Map<String, dynamic>>[];
    var replyToPing = true;
    final serverRequests = server.listen((request) async {
      handshake.complete(request.uri);
      final peer = await WebSocketTransformer.upgrade(request);
      peer.listen((Object? raw) {
        final frame = jsonDecode(raw! as String) as Map<String, dynamic>;
        writes.add(frame);
        final type = frame['type'];
        final ack = switch (type) {
          'subscribe' => 'subscribed',
          'unsubscribe' => 'unsubscribed',
          'publish' => 'published',
          'presence' => 'presence_set',
          'ping' when frame['id'] != null && replyToPing => 'pong',
          _ => null,
        };
        if (ack == null) return;
        if (frame['channel'] == 'database:restricted') {
          peer.add(jsonEncode(<String, Object?>{
            'type': 'error',
            'id': frame['id'],
            'code': 'CHANNEL_LIMIT_EXCEEDED',
            'message': 'Fixture channel limit',
          }));
          return;
        }
        peer.add(jsonEncode(<String, Object?>{
          'type': ack,
          'id': frame['id'],
          'channel': frame['channel'],
          'event': frame['event'],
        }));
      });
      peerReady.complete(peer);
    });
    final sdk = Superso(
      baseUrl: 'http://127.0.0.1:${server.port}/v1',
      apiKey: 'fixture key',
      accessToken: 'fixture/token',
    );
    addTearDown(() async {
      await sdk.dispose();
      await serverRequests.cancel();
      await server.close(force: true);
    });
    final realtime = sdk.realtime;
    final states = <RealtimeConnectionState>[];
    final stateSub = realtime.onConnectionStateChanged.listen(states.add);
    addTearDown(stateSub.cancel);

    final connectedFrame = realtime.frames.firstWhere(
      (frame) => frame.type == 'connected',
    );
    expect(realtime.connectionState, RealtimeConnectionState.disconnected);
    expect(handshake.isCompleted, isFalse);
    await realtime.connect();
    expect(realtime.isConnected, isTrue);
    expect(realtime.clientInfo, isNull);
    final uri = await handshake.future;
    expect(uri.path, '/v1/realtime');
    expect(uri.queryParameters, <String, String>{
      'api_key': 'fixture key',
      'token': 'fixture/token',
    });
    final peer = await peerReady.future;
    peer.add(jsonEncode(<String, Object?>{
      'type': 'connected',
      'data': <String, Object?>{
        'client_id': 'fixture',
        'authenticated': true,
        'user_id': 'user-1',
        'settings': <String, Object?>{'heartbeat_interval_sec': 7},
      },
    }));
    await connectedFrame;
    expect(realtime.clientInfo?.authenticated, isTrue);
    expect(realtime.clientInfo?.settings.heartbeatIntervalSec, 7);

    final chatEvent = Completer<RealtimeFrame>();
    final stopChat = await listenForChat(
      sdk,
      channel: 'broadcast/chat',
      onMessage: chatEvent.complete,
    );
    expect(realtime.isSubscribed('broadcast/chat'), isTrue);
    await publishChat(sdk, channel: 'broadcast/chat', text: 'hello');
    expect(writes.last['type'], 'publish');
    expect(writes.last['id'], startsWith('pub-'));
    expect(writes.last['data'], <String, String>{'text': 'hello'});
    peer.add(jsonEncode(<String, Object?>{
      'type': 'event',
      'channel': 'broadcast/chat',
      'event': 'message.sent',
      'data': <String, String>{'text': 'reply'},
    }));
    expect((await chatEvent.future).dataAsMap['text'], 'reply');

    final documentEvent = Completer<DatabaseEventPayload>();
    final stopDocument = await listenForDocumentUpdates(
      sdk,
      collection: 'notes',
      docId: 'n-1',
      onUpdate: documentEvent.complete,
    );
    const documentData = <String, Object?>{
      'doc_id': 'n-1',
      'collection': 'notes',
      'version': 2,
      'data': <String, String>{'title': 'Updated'},
    };
    peer.add(jsonEncode(<String, Object?>{
      'type': 'event',
      'channel': 'database:notes/other',
      'event': DatabaseEventName.documentUpdated,
      'data': <String, Object?>{...documentData, 'doc_id': 'other'},
    }));
    peer.add(jsonEncode(<String, Object?>{
      'type': 'event',
      'channel': 'database:notes/n-1',
      'event': DatabaseEventName.documentUpdated,
      'data': documentData,
    }));
    final updated = await documentEvent.future;
    expect(updated.docId, 'n-1');
    expect(updated.version, 2);

    final presence = realtime.presenceEvents.first;
    await realtime.away(
      'presence/lobby',
      metadata: <String, dynamic>{'tab': 'hidden'},
    );
    expect(writes.last['status'], 'away');
    expect(writes.last['data'], <String, String>{'tab': 'hidden'});
    peer.add(jsonEncode(<String, Object?>{
      'type': 'presence',
      'channel': 'presence/lobby',
      'event': 'presence.join',
      'data': <String, String>{'user_id': 'user-2'},
    }));
    expect((await presence).event, 'presence.join');
    await realtime.ping();
    expect(writes.last['id'], startsWith('ping-'));

    final correlatedError = realtime.frames.firstWhere(
      (frame) => frame.type == 'error' && frame.id != null,
    );
    final unsolicited = realtime.errors.first;
    await expectLater(
      realtime.subscribe('database:restricted'),
      throwsA(isA<SubscriptionError>()),
    );
    expect((await correlatedError).id, startsWith('sub-'));
    peer.add(jsonEncode(<String, String>{
      'type': 'error',
      'code': 'AUTH_REQUIRED',
    }));
    expect(await unsolicited, isA<AuthenticationError>());

    await stopDocument();
    await stopChat();
    expect(realtime.subscriptions, isEmpty);
    replyToPing = false;
    await expectLater(
      realtime.ping(timeout: const Duration(milliseconds: 30)),
      throwsA(isA<RealtimeTimeoutError>()),
    );
    final disconnected = realtime.onConnectionStateChanged.firstWhere(
      (state) => state == RealtimeConnectionState.disconnected,
    );
    await realtime.disconnect();
    await disconnected;
    expect(realtime.connectionState, RealtimeConnectionState.disconnected);
    expect(
        states,
        containsAllInOrder(<RealtimeConnectionState>[
          RealtimeConnectionState.connecting,
          RealtimeConnectionState.connected,
          RealtimeConnectionState.disconnected,
        ]));
  });

  test('automatic reconnect reopens the transport without replaying channels',
      () async {
    final server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    final firstPeer = Completer<WebSocket>();
    final secondPeer = Completer<WebSocket>();
    final secondWrites = <String>[];
    var sockets = 0;
    final serverRequests = server.listen((request) async {
      final peer = await WebSocketTransformer.upgrade(request);
      final index = ++sockets;
      peer.listen((Object? raw) {
        final frame = jsonDecode(raw! as String) as Map<String, dynamic>;
        final type = frame['type'] as String;
        if (index == 2) secondWrites.add(type);
        peer.add(jsonEncode(<String, Object?>{
          'type': type == 'subscribe' ? 'subscribed' : 'pong',
          'id': frame['id'],
          'channel': frame['channel'],
        }));
      });
      if (index == 1) firstPeer.complete(peer);
      if (index == 2) secondPeer.complete(peer);
    });
    final sdk = Superso(baseUrl: 'http://127.0.0.1:${server.port}/v1');
    addTearDown(() async {
      await sdk.dispose();
      await serverRequests.cancel();
      await server.close(force: true);
    });

    final realtime = sdk.realtime;
    await realtime.subscribe('broadcast/chat');
    final initialPeer = await firstPeer.future;
    final reopened = realtime.onConnectionStateChanged.firstWhere(
      (state) => state == RealtimeConnectionState.connected,
    );
    await initialPeer.close(WebSocketStatus.goingAway);
    await secondPeer.future;
    await reopened;
    expect(realtime.isSubscribed('broadcast/chat'), isTrue);
    await realtime.ping();
    expect(secondWrites, <String>['ping']);
    await realtime.subscribe('broadcast/chat');
    expect(secondWrites, <String>['ping', 'subscribe']);
  });

  test('mocked REST encodes channel and decodes publish and presence',
      () async {
    final requests = <http.Request>[];
    final transport = MockClient((request) async {
      requests.add(request);
      final payload = request.method == 'GET'
          ? <String, Object?>{
              'channel': 'presence/lobby',
              'total': 1,
              'presence': <Object>[
                <String, String>{'user_id': 'user-1', 'status': 'busy'},
              ],
            }
          : <String, Object?>{
              'channel': 'broadcast/chat',
              'event':
                  (jsonDecode(request.body) as Map<String, dynamic>)['event'],
            };
      return http.Response(
        jsonEncode(<String, Object?>{'success': true, 'data': payload}),
        200,
        headers: <String, String>{'content-type': 'application/json'},
      );
    });
    final config = SupersoConfig(
      baseUrl: 'https://project.example/v1',
      apiKey: 'fixture key',
      accessToken: 'fixture/token',
      retryPolicy: RetryPolicy.none,
    );
    final client = SupersoHttpClient(config, httpClient: transport);
    final sdk = Superso(baseUrl: config.baseUrl, httpClient: client);
    addTearDown(sdk.dispose);
    final recipes = RealtimeRestRecipes(sdk);
    expect((await recipes.publish('hello')).data.event, 'message.sent');
    expect((await recipes.broadcast('hello')).data.event, 'announcement.sent');
    final presence = (await recipes.presence()).data;
    expect(presence.total, 1);
    expect(presence.presence.single.userId, 'user-1');
    expect(presence.presence.single.status, PresenceStatus.busy);
    expect(
      requests.map((request) => '${request.method} ${request.url}').toList(),
      <String>[
        'POST https://project.example/v1/realtime/publish',
        'POST https://project.example/v1/realtime/broadcast',
        'GET https://project.example/v1/realtime/presence/presence%2Flobby',
      ],
    );
    for (final request in requests) {
      expect(request.headers['x-api-key'], 'fixture key');
      expect(request.headers['authorization'], 'Bearer fixture/token');
    }
    expect(sdk.realtime.isConnected, isFalse);
  });
}
