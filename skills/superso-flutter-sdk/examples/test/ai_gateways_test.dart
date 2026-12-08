import 'dart:async';
import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

import '../lib/ai_gateways.dart';

Superso _sdk(
  MockClient transport, {
  Duration timeout = const Duration(seconds: 30),
}) {
  final config = SupersoConfig(
    baseUrl: 'https://project.example/v1',
    apiKey: 'fixture ai key',
    accessToken: 'fixture ai token',
    timeout: timeout,
  );
  return Superso(
    baseUrl: config.baseUrl,
    httpClient: SupersoHttpClient(config, httpClient: transport),
  );
}

const _reply = <String, Object?>{
  'role': 'assistant',
  'content': 'Fixture reply'
};
const _system = <String, Object?>{
  'role': 'system',
  'content': 'Answer in plain English.',
};

http.Response _ok() => http.Response(
      jsonEncode(<String, Object?>{
        'success': true,
        'message': 'Fixture response',
        'data': <String, Object?>{
          'provider': 'openai',
          'model': 'fixture-model',
          'message': _reply,
          'tokens_in': 11,
          'tokens_out': 3,
          'total_tokens': 14,
          'latency_ms': 25,
        },
      }),
      200,
      headers: <String, String>{'content-type': 'application/json'},
    );

Map<String, dynamic> _body(http.Request request) =>
    jsonDecode(request.body) as Map<String, dynamic>;

void main() {
  test('chat and complete use one route with typed response and wire keys',
      () async {
    final requests = <http.Request>[];
    final sdk = _sdk(MockClient((request) async {
      requests.add(request);
      return _ok();
    }));
    addTearDown(sdk.dispose);
    final workflows = AiGatewayWorkflows(sdk);
    final response = await workflows.explain(
      'What is a stream?',
      provider: AIProviderName.openai,
      model: 'fixture-model',
      userId: 'fixture-user',
    );
    expect(response.success, isTrue);
    expect(response.data.text, 'Fixture reply');
    expect(response.data.message.role, MessageRole.assistant);
    expect(response.data.usage.promptTokens, 11);
    expect(response.data.usage.completionTokens, 3);
    expect(response.data.usage.totalTokens, 14);
    expect(response.data.latencyMs, 25);
    expect(response.data.choices.single.index, 0);
    expect(response.data.choices.single.finishReason, isNull);
    expect(response.data.choices.single.message, same(response.data.message));
    expect(_body(requests[0]), <String, Object?>{
      'messages': <Object>[
        <String, String>{
          'role': 'system',
          'content': 'Explain in plain English.'
        },
        <String, String>{'role': 'user', 'content': 'What is a stream?'},
      ],
      'provider': 'openai',
      'model': 'fixture-model',
      'max_tokens': 128,
      'user_id': 'fixture-user',
    });
    expect(await workflows.quickReply('Hello'), 'Fixture reply');
    expect(_body(requests[1]), <String, Object?>{
      'messages': <Object>[
        <String, String>{'role': 'user', 'content': 'Hello'},
      ],
      'max_tokens': 128,
    });
    for (final request in requests) {
      expect(request.method, 'POST');
      expect(request.url.toString(), 'https://project.example/v1/ai/chat');
      expect(request.headers['x-api-key'], 'fixture ai key');
      expect(request.headers['authorization'], 'Bearer fixture ai token');
    }
  });

  test('session keeps turns and defaults and leaves a failed user turn',
      () async {
    final bodies = <Map<String, dynamic>>[];
    var fail = false;
    final sdk = _sdk(MockClient((request) async {
      bodies.add(_body(request));
      if (fail) return http.Response('{"message":"Fixture failure"}', 502);
      return _ok();
    }));
    addTearDown(sdk.dispose);
    final session = AiGatewayWorkflows(sdk).startSession(
      provider: AIProviderName.openai,
    );

    expect(await session.send('First?'), 'Fixture reply');
    expect(await session.send('Second?', provider: 'custom', maxTokens: 40),
        'Fixture reply');
    const first = <String, String>{'role': 'user', 'content': 'First?'};
    const second = <String, String>{'role': 'user', 'content': 'Second?'};
    expect(bodies, <Map<String, Object?>>[
      <String, Object?>{
        'messages': <Object>[_system, first],
        'provider': 'openai',
      },
      <String, Object?>{
        'messages': <Object>[_system, first, _reply, second],
        'provider': 'custom',
        'max_tokens': 40,
      },
    ]);
    final previous = session.history();
    expect(previous, hasLength(5));
    expect(() => previous.clear(), throwsUnsupportedError);
    fail = true;
    await expectLater(session.send('Failed turn'), throwsA(isA<AIError>()));
    expect(bodies.last['provider'], 'openai');
    expect(session.history().last.content, 'Failed turn');
    expect(previous, hasLength(5));
    session.clear();
    expect(session.history(), isEmpty);
    session.reset();
    expect(session.history().single.toJson(), _system);
  });

  test('static catalogue and local empty-list guard do not dispatch', () {
    final sdk = _sdk(MockClient((request) async {
      fail('Unexpected network dispatch');
    }));
    addTearDown(sdk.dispose);
    final ai = sdk.ai;
    expect(ai.providers.list().map((row) => row.value), AIProviderName.values);
    expect(ai.providers.exists('gemini'), isTrue);
    expect(ai.providers.supports('Gemini'), isFalse);
    expect(AIProviderName.fromWire('Gemini'), isNull);
    expect(ai.models.list(), hasLength(8));
    expect(
      AiGatewayWorkflows(sdk).modelNotes(AIProviderName.gemini),
      ai.providers.get('gemini').notes,
    );
    expect(() => ai.providers.get('unknown'), throwsA(isA<AIProviderError>()));
    expect(
        () => ai.models.byProvider('unknown'), throwsA(isA<AIProviderError>()));
    expect(
      () => ai.chat(messages: <ChatMessage>[]),
      throwsA(isA<ValidationError>()),
    );
  });

  test('stream flag sends one request and SSE decodes to unsuccessful envelope',
      () async {
    const sse = 'data: {"delta":"hello"}\n\n';
    final sdk = _sdk(MockClient((request) async {
      expect(_body(request)['stream'], isTrue);
      return http.Response(
        sse,
        200,
        headers: <String, String>{'content-type': 'text/event-stream'},
      );
    }));
    addTearDown(sdk.dispose);
    final response = await sdk.ai.chat(
      messages: <ChatMessage>[const ChatMessage.user('Hello')],
      stream: true,
    );
    expect(response.success, isFalse);
    expect(response.message, sse);
    expect(response.data.text, isEmpty);
    expect(response.data.usage.totalTokens, 0);
  });

  test('AI errors preserve shared metadata and do not retry POST by default',
      () async {
    var status = 400;
    var calls = 0;
    final sdk = _sdk(MockClient((request) async {
      calls++;
      return http.Response(
        '{"error":{"message":"Fixture failure","details":{"reason":"fixture"}}}',
        status,
      );
    }));
    addTearDown(sdk.dispose);
    for (final (int code, Matcher matcher) in <(int, Matcher)>[
      (
        400,
        isA<AIError>().having((error) => error.code, 'code', 'VALIDATION_ERROR')
      ),
      (401, isA<AuthenticationError>()),
      (403, isA<PermissionError>()),
      (
        404,
        isA<AIError>().having((error) => error.code, 'code', 'NOT_FOUND_ERROR')
      ),
      (429, isA<RateLimitError>()),
      (
        502,
        isA<AIError>().having((error) => error.code, 'code', 'SERVER_ERROR')
      ),
      (
        503,
        isA<AIError>().having((error) => error.code, 'code', 'SERVER_ERROR')
      ),
    ]) {
      status = code;
      await expectLater(
        sdk.ai.complete('Hello'),
        throwsA(allOf(
          matcher,
          isA<SupersoError>()
              .having((error) => error.status, 'status', code)
              .having((error) => error.details, 'details',
                  <String, String>{'reason': 'fixture'}),
        )),
      );
    }
    expect(calls, 7);

    final pending = Completer<http.Response>();
    final slow = _sdk(
      MockClient((request) => pending.future),
      timeout: const Duration(milliseconds: 5),
    );
    addTearDown(slow.dispose);
    await expectLater(slow.ai.complete('Hello'), throwsA(isA<NetworkError>()));
    pending.complete(_ok());
  });
}
