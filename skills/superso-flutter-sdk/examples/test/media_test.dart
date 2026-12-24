import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

import '../lib/media.dart' as example;

const _sid = 'room / 1';
const _pid = 'participant 1';
const _entry = 'waiting / 1';
const _proof = 'fixture-participant-proof';
const _base = 'https://media.example.invalid/v1';

http.Response _jsonReply(Object? data, {int status = 200}) => http.Response(
      jsonEncode(<String, Object?>{'success': true, 'data': data}),
      status,
    );

void main() {
  test('admission, stored proof, encoded routes and Media errors', () async {
    final calls = <http.Request>[];
    var joinCount = 0;
    final mock = MockClient((request) async {
      calls.add(request);
      final path = request.url.path;
      if (path.endsWith('/join')) {
        joinCount++;
        return _jsonReply(<String, Object?>{
          'participant': <String, Object?>{'id': _pid},
          'participant_token': _proof,
          'participant_token_expires_at': '2020-01-01T00:00:00Z',
          'admission': joinCount == 1 ? 'waiting' : 'admitted',
          'waiting_entry': <String, Object?>{'id': _entry, 'status': 'waiting'},
          'breakout_room_id': 'fixture-breakout',
        });
      }
      if (path.contains('/waiting-room/')) {
        return _jsonReply(
            <String, Object?>{'id': _entry, 'status': 'admitted'});
      }
      if (path.endsWith('/media-state')) {
        return _jsonReply(<String, Object?>{
          'id': _pid,
          'microphone_enabled': true,
          'microphone_permission': true,
        });
      }
      if (path.endsWith('/mute')) {
        return http.Response(
          '{"error":{"code":"MEDIA_NOT_HOST","message":"Fixture denied"}}',
          403,
        );
      }
      return _jsonReply(null);
    });
    final sdk = Superso(
      baseUrl: _base,
      httpClient: SupersoHttpClient(
        SupersoConfig(
            baseUrl: _base,
            apiKey: 'fixture-project',
            accessToken: 'fixture-user',
            retryPolicy: RetryPolicy.none),
        httpClient: mock,
      ),
    );
    addTearDown(mock.close);
    addTearDown(sdk.dispose);

    final join = await example.joinMedia(sdk, _sid, displayName: 'Guest A');
    expect(join.isWaiting, isTrue);
    expect(join.breakoutRoomId, 'fixture-breakout');
    expect(sdk.media.tokens.forSession(_sid), _proof);
    expect(sdk.media.tokens.credentialForSession(_sid)?.expiresAt,
        '2020-01-01T00:00:00Z');
    expect(
        calls.last.url, Uri.parse('$_base/media/sessions/room%20%2F%201/join'));
    expect(jsonDecode(calls.last.body),
        <String, Object?>{'display_name': 'Guest A'});
    expect(calls.last.headers['authorization'], 'Bearer fixture-user');
    expect(calls.last.headers['x-api-key'], 'fixture-project');

    expect((await example.readAdmission(sdk, _sid, join)).isAdmitted, isTrue);
    expect(
        calls.last.url,
        Uri.parse(
            '$_base/media/sessions/room%20%2F%201/waiting-room/waiting%20%2F%201'));
    expect(calls.last.headers['x-media-participant-token'], _proof);

    await example.joinMedia(sdk, _sid);
    expect(jsonDecode(calls.last.body),
        <String, Object?>{'participant_token': _proof});
    await example.joinMedia(sdk, _sid, resume: false);
    expect(jsonDecode(calls.last.body), isEmpty);

    final microphone = example.microphoneControl(
      sdk,
      _sid,
      join.participant,
      applyTrack: (_) {},
      onError: (error, _) => fail('Unexpected update failure: $error'),
    );
    addTearDown(microphone.dispose);
    await microphone.set(true);
    expect(microphone.snapshot.confirmed, isTrue);
    expect(calls.last.method, 'PATCH');
    expect(jsonDecode(calls.last.body),
        <String, Object?>{'microphone_enabled': true});
    expect(calls.last.headers['x-media-participant-token'], _proof);

    await expectLater(
      sdk.media.moderation.mute(_sid, _pid),
      throwsA(isA<HostAuthorizationError>().having(
        (error) => error.code,
        'code',
        MediaErrorCodes.notHost,
      )),
    );
    expect(calls.last.headers['x-media-participant-token'], isNull);

    var peersClosed = false;
    await example.leaveMedia(sdk, _sid, _pid, closePeers: () async {
      peersClosed = true;
    });
    expect(peersClosed, isTrue);
    expect(calls.last.url.path, endsWith('/leave'));
    expect(calls.last.headers['x-media-participant-token'], _proof);
    expect(sdk.media.tokens.forSession(_sid), isNull);
  });

  test('room event subscribe and all 105 names on a local mock socket',
      () async {
    final server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    addTearDown(() => server.close(force: true));
    final handshakes = <Uri>[];
    final subscriptions = <Object?>[];
    server.listen((request) async {
      handshakes.add(request.uri);
      final socket = await WebSocketTransformer.upgrade(request);
      socket.listen((Object? payload) {
        if (payload is! String) return;
        subscriptions.add(jsonDecode(payload));
        for (final name in MediaEvents.all) {
          socket.add(jsonEncode(<String, Object?>{
            'type': 'event',
            'channel': 'media.fixture',
            'event': name,
            'data': <String, Object?>{
              'session_id': 'fixture',
              'participant_id': _pid,
              'participant': <String, Object?>{'id': _pid},
            },
          }));
        }
      });
    });
    final sdk = Superso(
      baseUrl: 'http://127.0.0.1:${server.port}/v1',
      apiKey: 'fixture-project',
      accessToken: 'fixture-user',
    );
    addTearDown(sdk.dispose);

    final joined = sdk.media.on('fixture', MediaParticipantEvents.joined).first;
    final roomEvents = await sdk.media
        .events('fixture')
        .take(105) // 0.8.0: MediaEvents.all grew from 77 to 105 names
        .toList()
        .timeout(const Duration(seconds: 3));
    expect(roomEvents.map((e) => e.event).toSet(), MediaEvents.all);
    expect(roomEvents.map((e) => e.sessionId).toSet(), <String>{'fixture'});
    expect((await joined).asParticipant.id, _pid);
    expect(subscriptions, <Object?>[
      <String, Object?>{'type': 'subscribe', 'channel': 'media.fixture'},
    ]);
    expect(handshakes.single.path, '/v1/realtime');
    expect(handshakes.single.queryParameters, <String, String>{
      'api_key': 'fixture-project',
      'token': 'fixture-user',
    });
    await sdk.media.disconnect('fixture');
  });

  test(
      'signaling payloads, rotating proof, breakout reconnect and terminal close',
      () async {
    final server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    addTearDown(() => server.close(force: true));
    final sockets = <WebSocket>[];
    final handshakes = <Uri>[];
    final second = Completer<WebSocket>();
    final outbound = <Object?>[];
    final sentAll = Completer<void>();
    server.listen((request) async {
      handshakes.add(request.uri);
      final socket = await WebSocketTransformer.upgrade(request);
      sockets.add(socket);
      socket.listen((Object? payload) {
        if (payload is String) outbound.add(jsonDecode(payload));
        if (outbound.length == 4 && !sentAll.isCompleted) sentAll.complete();
      });
      if (sockets.length == 2) second.complete(socket);
    });
    final sdk = Superso(
      baseUrl: 'http://127.0.0.1:${server.port}/v1',
      apiKey: 'fixture-project',
      accessToken: 'fixture-user',
    );
    addTearDown(sdk.dispose);
    sdk.media.tokens.store(sessionId: _sid, participantId: _pid, token: _proof);
    final signaling = MediaSignalingConnection(
      sdk.media.client,
      tokens: sdk.media.tokens,
      reconnectPolicy:
          const ReconnectPolicy(initialDelay: Duration(milliseconds: 5)),
    );
    addTearDown(signaling.dispose);
    expect(
        () => signaling.sendOffer('before open'), throwsA(isA<SupersoError>()));

    final firstReady =
        signaling.onReady.first.timeout(const Duration(seconds: 3));
    await signaling.connect(_sid, SignalingRole.publisher,
        platform: 'fixture-platform');
    final first = sockets.single;
    expect(handshakes.single.path, '/v1/media/signal');
    expect(handshakes.single.queryParameters, <String, String>{
      'api_key': 'fixture-project',
      'token': 'fixture-user',
      'session_id': _sid,
      'role': 'publisher',
      'participant_token': _proof,
      'platform': 'fixture-platform',
    });
    first.add(jsonEncode(<String, Object?>{
      'type': 'ready',
      'role': 'publisher',
      'session_id': _sid,
      'participant_id': _pid,
      'participant_token': 'fixture-rotated',
      'ice_servers': <Object?>[
        <String, Object?>{
          'urls': <String>['stun:example.invalid']
        }
      ],
    }));
    expect((await firstReady).iceServers.single.urls,
        <String>['stun:example.invalid']);
    expect(sdk.media.tokens.forParticipant(_pid), 'fixture-rotated');

    signaling.sendTrackInfo('fixture-track', MediaTrackSource.screen);
    signaling.sendOffer('fixture offer');
    signaling.sendAnswer('fixture answer');
    signaling.sendIceCandidate(const IceCandidatePayload(
        candidate: 'fixture candidate', sdpMLineIndex: 0));
    await sentAll.future.timeout(const Duration(seconds: 3));
    expect(outbound, <Object?>[
      <String, Object?>{
        'type': 'track_info',
        'track_id': 'fixture-track',
        'source': 'screen'
      },
      <String, Object?>{'type': 'offer', 'sdp': 'fixture offer'},
      <String, Object?>{'type': 'answer', 'sdp': 'fixture answer'},
      <String, Object?>{
        'type': 'ice_candidate',
        'candidate': <String, Object?>{
          'candidate': 'fixture candidate',
          'sdpMLineIndex': 0
        }
      },
    ]);

    final offer = signaling.onOffer.first;
    final answer = signaling.onAnswer.first;
    final ice = signaling.onIceCandidate.first;
    final error = signaling.onError.first;
    first.add('{"type":"offer","data":{"sdp":"remote offer"}}');
    first.add('{"type":"answer","sdp":"remote answer"}');
    first.add(
        '{"type":"ice_candidate","data":{"candidate":"remote candidate"}}');
    first.add(
        '{"type":"error","code":"FIXTURE_ERROR","error":"protocol failure"}');
    expect((await offer).sdp, 'remote offer');
    expect((await answer).sdp, 'remote answer');
    expect((await ice).candidate, 'remote candidate');
    expect((await error).code, 'FIXTURE_ERROR');

    final moved = signaling.onDisconnect.first;
    first.add(
        '{"type":"disconnect","code":"MEDIA_BREAKOUT_MOVED","reason":"room B"}');
    await first.close(4000, 'MEDIA_BREAKOUT_MOVED');
    expect((await moved).reason, 'room B');
    final breakout = await second.future.timeout(const Duration(seconds: 3));
    expect(handshakes.last.queryParameters['breakout_room_id'], 'room B');
    expect(handshakes.last.queryParameters['participant_token'],
        'fixture-rotated');
    final ended = signaling.onSessionEnded.first;
    breakout.add('{"type":"disconnect","code":"MEDIA_SESSION_ENDED"}');
    await breakout.close(4000, 'MEDIA_SESSION_ENDED');
    expect((await ended)?['code'], 'MEDIA_SESSION_ENDED');
    await Future<void>.delayed(const Duration(milliseconds: 30));
    expect(handshakes, hasLength(2));
    expect(signaling.state, RealtimeConnectionState.disconnected);
  });
}
