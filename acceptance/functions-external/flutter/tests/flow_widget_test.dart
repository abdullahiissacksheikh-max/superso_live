// AUTHORED NOT RUN. Actual official SDK + supported shared-client MockClient.
// No service mocks, live HTTP, credentials, provider or tenant execution.
import 'dart:async';
import 'dart:convert';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';
import '../lib/functions_app.dart';

const project = '11111111-1111-4111-8111-111111111111';
const function = '22222222-2222-4222-8222-222222222222';
const executionId = '33333333-3333-4333-8333-333333333333';
const other = '44444444-4444-4444-8444-444444444444';
const a = ApprovedFlutterTarget(id: 'dev', label: 'Synthetic Development',
  stage: FixtureStage.development, baseUrl: 'https://flutter-a.invalid/api/v1',
  projectId: project, environment: 'development');
const b = ApprovedFlutterTarget(id: 'stage', label: 'Synthetic Staging',
  stage: FixtureStage.staging, baseUrl: 'https://flutter-b.invalid/api/v1',
  projectId: other, environment: 'development');
Map<String, Object?> execution([String state = 'queued', bool cancel = false]) => {
  'id': executionId, 'project_id': project, 'environment': 'development',
  'function_id': function, 'deployment_id': other, 'state': state,
  'created_at': '2026-12-12T00:00:00Z', 'deadline_at': '2026-12-12T00:05:00Z',
  'attempt_count': state == 'queued' ? 0 : 1, 'cancel_requested': cancel,
};
Map<String, Object?> result(Object? output) => {'execution_id': executionId,
  'state': 'succeeded', 'expires_at': '2026-12-19T00:00:00Z', 'output': output};
http.Response ok(Object? data, [int status = 200]) => http.Response(jsonEncode({
  'success': true, 'message': 'fixture', 'data': data}), status,
  headers: {'content-type': 'application/json'});
http.Response login([String token = 'synthetic-access', String tenant = project]) => ok({
  'access_token': token, 'refresh_token': 'synthetic-refresh', 'token_type': 'Bearer',
  'expires_in': 3600, 'user': {'id': other, 'provider': 'email', 'project_id': tenant},
});
http.Response failure(int status, String code) => http.Response(jsonEncode({
  'success': false, 'message': 'PRIVATE_PASSWORD_DO_NOT_RENDER',
  'error': {'code': code, 'message': 'PRIVATE_PASSWORD_DO_NOT_RENDER',
    'details': {'secret': 'PRIVATE_TOKEN_DO_NOT_RENDER'}}}), status,
  headers: {'content-type': 'application/json'});
class Fixture {
  Fixture({this.allowedFunction = function}) {
    factory = (target, key) {
      factories++;
      final transport = MockClient((r) async {
        calls.add(r);
        final allowed = {a.baseUrl, b.baseUrl}.any((url) => r.url.toString().startsWith('$url/')) &&
          {'/api/v1/auth/login', '/api/v1/functions/$allowedFunction/invoke',
            '/api/v1/functions/executions/$executionId',
            '/api/v1/functions/executions/$executionId/result',
            '/api/v1/functions/executions/$executionId/cancel'}.contains(r.url.path) ||
          allowOtherResult && r.url.toString().startsWith(a.baseUrl + '/') &&
            r.url.path == '/api/v1/functions/executions/$other/result';
        if (!allowed) { unexpected.add(r.url.path); throw http.ClientException('Unexpected finite request'); }
        return await respond(r);
      });
      transports.add(transport);
      final shared = SupersoHttpClient(SupersoConfig(baseUrl: target.baseUrl,
        apiKey: key, retryPolicy: RetryPolicy.none), httpClient: transport);
      clients.add(shared); return shared;
    };
  }
  final String allowedFunction;
  bool allowOtherResult = false; // one explicitly authorized progression case only
  final calls = <http.Request>[], transports = <MockClient>[];
  final unexpected = <String>[];
  final clients = <SupersoHttpClient>[];
  int factories = 0;
  late final FixtureHttpClientFactory factory;
  FutureOr<http.Response> Function(http.Request) respond = (r) => r.url.path.endsWith('/auth/login')
    ? login() : ok({'kind': 'accepted', 'execution': execution()}, 202);
  Future<void> mount(WidgetTester tester, [List<ApprovedFlutterTarget> targets = const [a,b]]) async {
    await tester.pumpWidget(MaterialApp(home: FunctionsApp(approvedTargets: targets, httpClientFactory: factory)));
    await pumps(tester);
  }
  Future<void> close(WidgetTester tester) async {
    await tester.pumpWidget(const SizedBox.shrink()); await pumps(tester);
    for (final t in transports) { t.close(); }
    expect(unexpected, isEmpty);
  }
}
Future<void> pumps(WidgetTester t) async { for (var i = 0; i < 8; i++) { await t.pump(); } }
Finder field(String label) => find.byKey(ValueKey(label));
Future<void> enter(WidgetTester t, String label, String value) async {
  await t.ensureVisible(field(label)); await t.enterText(field(label), value); await pumps(t);
}
Future<void> press(WidgetTester t, String label) async {
  final f = find.ancestor(of: find.text(label),
    matching: find.byWidgetPredicate((widget) => widget is ButtonStyleButton)).first;
  await t.ensureVisible(f); await t.tap(f); await pumps(t);
}
Future<void> choose(WidgetTester t, [ApprovedFlutterTarget target = a]) async {
  await t.ensureVisible(field('Approved target')); await t.tap(field('Approved target'));
  await t.pumpAndSettle();
  await t.tap(find.text('${target.label} · ${target.stage.name}').last); await t.pumpAndSettle();
}
Future<void> configure(WidgetTester t, [ApprovedFlutterTarget target = a, String key = 'synthetic-key']) async {
  await choose(t, target); await enter(t, 'Application API key', key); await press(t, 'Use configuration');
}
Future<void> authenticate(WidgetTester t) async {
  await configure(t); await enter(t, 'Email', 'subject@fixture.invalid');
  await enter(t, 'Password', 'synthetic-password'); await press(t, 'Log in');
  expect(find.text('Application subject authenticated.'), findsOneWidget);
}
Future<void> draft(WidgetTester t, [String input = 'null']) async {
  await enter(t, 'Function UUID', function); await enter(t, 'JSON input', input);
}
Future<void> confirm(WidgetTester t) async {
  final f = find.widgetWithText(CheckboxListTile, 'I confirm server-side cancellation of this execution.');
  await t.ensureVisible(f); await t.tap(f); await pumps(t);
}
String? header(http.Request r, String name) {
  for (final e in r.headers.entries) { if (e.key.toLowerCase() == name.toLowerCase()) return e.value; }
  return null;
}
String contents(WidgetTester t, String key) => t.widget<SelectableText>(find.byKey(ValueKey(key))).data!;

void main() {
  testWidgets('empty and invalid target policies never construct a client or issue a request', (t) async {
    final h = Fixture();
    try { await h.mount(t, []); expect(h.factories, 0); expect(h.calls, isEmpty);
      expect(find.textContaining('No approved nonproduction'), findsOneWidget);
      await h.mount(t, [const ApprovedFlutterTarget(id: 'bad', label: 'Bad', stage: FixtureStage.development,
        baseUrl: 'http://external.invalid/api/v1', projectId: project, environment: 'development')]);
      expect(h.factories, 0); expect(h.calls, isEmpty);
    } finally { await h.close(t); }
  });
  testWidgets('configuration is request-free and clears key; real SDK login supplies key and bearer', (t) async {
    final h = Fixture(); try { await h.mount(t); await configure(t);
      expect(h.factories, 1); expect(h.calls, isEmpty);
      expect(t.widget<TextField>(field('Application API key')).controller!.text, isEmpty);
      await enter(t, 'Email', 'subject@fixture.invalid'); await enter(t, 'Password', 'synthetic-password');
      await press(t, 'Log in'); expect(h.calls, hasLength(1));
      expect(header(h.calls.first, 'x-api-key'), 'synthetic-key');
      expect(jsonDecode(h.calls.first.body), {'email': 'subject@fixture.invalid', 'password': 'synthetic-password',
        'options': {'sendLoginAlertEmail': false, 'sendLoginAlertSMS': false}});
      expect(t.widget<TextField>(field('Password')).controller!.text, isEmpty);
      expect(t.widget<TextField>(field('Email')).controller!.text, isEmpty);
      await draft(t, '{"hello":"fixture"}'); await press(t, 'Invoke sync');
      expect(header(h.calls.last, 'Authorization'), 'Bearer synthetic-access');
      expect(jsonDecode(h.calls.last.body), {'input': {'hello': 'fixture'}, 'mode': 'sync'});
      expect(header(h.calls.last, 'Idempotency-Key'), matches(RegExp(r'^[a-f0-9-]{36}$')));
      expect(find.textContaining('Invocation accepted.'), findsOneWidget);
      await press(t, 'Invoke async'); expect(jsonDecode(h.calls.last.body)['mode'], 'async');
      expect(h.calls, hasLength(3));
    } finally { await h.close(t); }
  });
  testWidgets('actual completed outcomes preserve null false zero and explicit business failure', (t) async {
    final h = Fixture(); try { await h.mount(t); await authenticate(t); await draft(t);
      for (final value in [null, false, 0, '']) {
        h.respond = (_) => ok({'kind': 'completed', 'execution': execution('succeeded'), 'result': result(value)});
        await press(t, 'Invoke sync'); expect(contents(t, 'Actual output'), jsonEncode(value));
      }
      h.respond = (_) => ok({'kind': 'completed', 'execution': {...execution('failed'), 'id': other}, 'result': {
        'execution_id': other, 'state': 'failed', 'expires_at': '2026-12-19T00:00:00Z',
        'error': {'code': 'USER_ERROR', 'message': '<literal> failure'}}});
      await press(t, 'Invoke sync'); expect(find.byKey(const ValueKey('Actual output')), findsNothing);
      expect(contents(t, 'Actual failure'), contains('<literal> failure'));
      expect(find.text('Result state: failed'), findsOneWidget);
    } finally { await h.close(t); }
  });
  testWidgets('status/result/cancellation are explicit; requested is not terminal canceled', (t) async {
    final h = Fixture(); try { await h.mount(t); await authenticate(t); await draft(t); await press(t, 'Invoke async');
      final n = h.calls.length; await pumps(t); expect(h.calls, hasLength(n));
      h.respond = (r) => r.url.path.endsWith('/result') ? ok(result(false))
        : ok(execution('running', r.url.path.endsWith('/cancel')), r.url.path.endsWith('/cancel') ? 202 : 200);
      await press(t, 'Refresh status');
      await confirm(t); await press(t, 'Confirm server cancellation');
      expect(h.calls.last.method, 'POST'); expect(header(h.calls.last, 'Idempotency-Key'), isNotEmpty);
      expect(find.text('Server cancellation requested; the execution is not yet terminal.'), findsOneWidget);
      expect(find.textContaining('Last execution status: running'), findsOneWidget);
      await press(t, 'Get result'); expect(contents(t, 'Actual output'), 'false');
    } finally { await h.close(t); }
  });
  testWidgets('typed pending/expired errors show safe code not raw message or private details and never retry', (t) async {
    final h = Fixture(); try { await h.mount(t); await authenticate(t); await draft(t); await press(t, 'Invoke async');
      for (final pair in [(409, 'RESULT_NOT_READY'), (410, 'RESULT_EXPIRED')]) {
        h.respond = (_) => failure(pair.$1, pair.$2); final before = h.calls.length;
        await press(t, 'Get result'); expect(h.calls, hasLength(before + 1));
        expect(find.textContaining(pair.$2), findsOneWidget);
        expect(find.textContaining('PRIVATE_PASSWORD_DO_NOT_RENDER'), findsNothing);
        expect(find.textContaining('PRIVATE_TOKEN_DO_NOT_RENDER'), findsNothing);
        expect(find.byKey(const ValueKey('Actual output')), findsNothing);
      }
    } finally { await h.close(t); }
  });
  testWidgets('unknown invocation retry keeps exact key/body; new intent requires acknowledgement', (t) async {
    final h = Fixture(); try { await h.mount(t); await authenticate(t); await draft(t, '0');
      h.respond = (_) => throw http.ClientException('PRIVATE_PASSWORD_DO_NOT_RENDER');
      await press(t, 'Invoke sync'); final original = h.calls.last;
      expect(find.textContaining('PRIVATE_PASSWORD_DO_NOT_RENDER'), findsNothing);
      h.respond = (_) => ok({'kind': 'accepted', 'execution': execution()}, 202);
      await press(t, 'Retry same invocation'); expect(h.calls.last.body, original.body);
      expect(header(h.calls.last, 'Idempotency-Key'), header(original, 'Idempotency-Key'));
      h.respond = (_) => throw http.ClientException('unknown'); await press(t, 'Invoke async');
      final old = header(h.calls.last, 'Idempotency-Key'); await press(t, 'Start a different invocation');
      final button = t.widget<FilledButton>(find.widgetWithText(FilledButton, 'Invoke async'));
      expect(button.onPressed, isNull);
      final ack = find.widgetWithText(CheckboxListTile, 'I understand an earlier request may exist and a new invocation can run again.');
      await t.ensureVisible(ack); await t.tap(ack); await pumps(t);
      h.respond = (_) => ok({'kind': 'accepted', 'execution': execution()}, 202);
      await press(t, 'Invoke async'); expect(header(h.calls.last, 'Idempotency-Key'), isNot(old));
    } finally { await h.close(t); }
  });
  testWidgets('local wait stop retains uncertain intent and does not send server cancellation', (t) async {
    final h = Fixture(), pending = Completer<http.Response>();
    try { await h.mount(t); await authenticate(t); await draft(t);
      h.respond = (_) => pending.future; await press(t, 'Invoke sync'); final original = h.calls.last;
      await press(t, 'Stop waiting locally'); expect(find.textContaining('no server cancellation was sent'), findsOneWidget);
      pending.complete(ok({'kind': 'accepted', 'execution': execution()}, 202)); await pumps(t);
      expect(find.textContaining('Execution ID:'), findsNothing);
      h.respond = (_) => ok({'kind': 'accepted', 'execution': execution()}, 202);
      await press(t, 'Retry same invocation'); expect(header(h.calls.last, 'Idempotency-Key'), header(original, 'Idempotency-Key'));
      expect(h.calls.where((r) => r.url.path.endsWith('/cancel')), isEmpty);
    } finally { if (!pending.isCompleted) pending.complete(ok({'kind': 'accepted', 'execution': execution()}, 202)); await h.close(t); }
  });
  testWidgets('disconnect/target A-B-A fences late login and new subject uses only current credentials', (t) async {
    final h = Fixture(), pending = Completer<http.Response>();
    try { await h.mount(t); await configure(t); h.respond = (_) => pending.future;
      await enter(t, 'Email', 'subject@fixture.invalid'); await enter(t, 'Password', 'synthetic-password'); await press(t, 'Log in');
      await press(t, 'Disconnect locally'); await configure(t, b, 'key-b'); await configure(t, a, 'new-key-a');
      pending.complete(login('retired-token')); await pumps(t);
      expect(find.text('Application subject not authenticated.'), findsOneWidget);
      h.respond = (_) => login('new-token'); await enter(t, 'Email', 'new@fixture.invalid');
      await enter(t, 'Password', 'new-password'); await press(t, 'Log in'); await draft(t);
      h.respond = (_) => ok({'kind': 'accepted', 'execution': execution()}, 202); await press(t, 'Invoke sync');
      expect(header(h.calls.last, 'x-api-key'), 'new-key-a'); expect(header(h.calls.last, 'Authorization'), 'Bearer new-token');
      expect(find.textContaining('retired-token'), findsNothing);
    } finally { if (!pending.isCompleted) pending.complete(login('retired-token')); await h.close(t); }
  });
  testWidgets('function edit retires old execution and blocks same-event old status/cancel handlers', (t) async {
    final h = Fixture(); try { await h.mount(t); await authenticate(t); await draft(t); await press(t, 'Invoke async'); await confirm(t);
      final refresh = t.widget<OutlinedButton>(find.widgetWithText(OutlinedButton, 'Refresh status')).onPressed!;
      final cancel = t.widget<FilledButton>(find.widgetWithText(FilledButton, 'Confirm server cancellation')).onPressed!;
      final before = h.calls.length;
      await enter(t, 'Function UUID', other); refresh(); cancel(); await pumps(t);
      expect(h.calls, hasLength(before)); expect(find.textContaining('Execution ID:'), findsNothing);
    } finally { await h.close(t); }
  });
  testWidgets('invalid input and foreign execution never fabricate current output or handle', (t) async {
    final h = Fixture(); try { await h.mount(t); await authenticate(t);
      for (final input in ['{', '9007199254740993', '1e999', '"\\ud800"', '${'[' * 34}0${']' * 34}']) {
        await draft(t, input); final before = h.calls.length; await press(t, 'Invoke sync'); expect(h.calls, hasLength(before));
      }
      await draft(t); h.respond = (_) => ok({'kind': 'accepted', 'execution': {...execution(), 'project_id': other}}, 202);
      await press(t, 'Invoke sync'); expect(find.textContaining('Execution ID:'), findsNothing);
      expect(find.byKey(const ValueKey('Actual output')), findsNothing);
    } finally { await h.close(t); }
  });
  testWidgets('policy remount discards late read error and credentials without automatic resume', (t) async {
    final h = Fixture(), pending = Completer<http.Response>();
    try { await h.mount(t); await authenticate(t); await draft(t); await press(t, 'Invoke async');
      h.respond = (_) => pending.future; await press(t, 'Refresh status'); await h.mount(t, [b]);
      pending.complete(failure(503, 'PRIVATE_STALE')); await pumps(t);
      expect(find.text('Not configured.'), findsOneWidget); expect(find.textContaining('PRIVATE_STALE'), findsNothing);
      expect(t.widget<TextField>(field('Function UUID')).controller!.text, isEmpty);
    } finally { if (!pending.isCompleted) pending.complete(failure(503, 'PRIVATE_STALE')); await h.close(t); }
  });
  testWidgets('uncertain cancellation retry preserves reason/key and never automatically requests result', (t) async {
    final h = Fixture(); try { await h.mount(t); await authenticate(t); await draft(t); await press(t, 'Invoke async');
      h.respond = (_) => throw http.ClientException('offline'); await confirm(t); await press(t, 'Confirm server cancellation');
      final original = h.calls.last; h.respond = (_) => ok(execution('running', true), 202);
      await press(t, 'Retry same cancellation'); expect(h.calls.last.body, original.body);
      expect(header(h.calls.last, 'Idempotency-Key'), header(original, 'Idempotency-Key'));
      expect(h.calls.where((r) => r.url.path.endsWith('/result')), isEmpty);
    } finally { await h.close(t); }
  });
  testWidgets('known terminal metadata rejects contradictory result, but running can progress to success', (t) async {
    final h = Fixture(); try { await h.mount(t); await authenticate(t); await draft(t);
      h.respond = (_) => ok({'kind': 'completed', 'execution': execution('failed'), 'result': {
        'execution_id': executionId, 'state': 'failed', 'expires_at': '2026-12-19T00:00:00Z',
        'error': {'code': 'USER_ERROR', 'message': 'actual failure'}}});
      await press(t, 'Invoke sync'); h.respond = (_) => ok(result('CONTRADICTORY_OUTPUT'));
      await press(t, 'Get result'); expect(find.textContaining('Last execution status: failed'), findsOneWidget);
      expect(find.byKey(const ValueKey('Actual output')), findsNothing); expect(find.textContaining('CONTRADICTORY_OUTPUT'), findsNothing);
      await draft(t); h.respond = (_) => ok({'kind': 'accepted', 'execution': {...execution('running'), 'id': other}}, 202);
      await press(t, 'Invoke async'); h.allowOtherResult = true;
      h.respond = (_) => ok({...result(null), 'execution_id': other}); await press(t, 'Get result');
      expect(contents(t, 'Actual output'), 'null');
    } finally { await h.close(t); }
  });
  testWidgets('same-event duplicate invocation dispatches once while waiting for actual SDK response', (t) async {
    final h = Fixture(), pending = Completer<http.Response>();
    try { await h.mount(t); await authenticate(t); await draft(t); h.respond = (_) => pending.future;
      final handler = t.widget<FilledButton>(find.widgetWithText(FilledButton, 'Invoke async')).onPressed!;
      final before = h.calls.length; handler(); handler(); await pumps(t);
      expect(h.calls, hasLength(before + 1));
      pending.complete(ok({'kind': 'accepted', 'execution': execution()}, 202)); await pumps(t);
      expect(find.textContaining('Execution ID:'), findsOneWidget);
    } finally { if (!pending.isCompleted) pending.complete(ok({'kind': 'accepted', 'execution': execution()}, 202)); await h.close(t); }
  });
  testWidgets('disconnect and unmount clear public SDK tokens and retire an in-flight read', (t) async {
    final h = Fixture(), pending = Completer<http.Response>();
    try { await h.mount(t); await authenticate(t); expect(h.clients.single.config.getAccessToken(), 'synthetic-access');
      await press(t, 'Disconnect locally'); expect(h.clients.first.config.getAccessToken(), isNull);
      expect(h.clients.first.config.getRefreshToken(), isNull);
      await authenticate(t); await draft(t); await press(t, 'Invoke async');
      h.respond = (_) => pending.future; await press(t, 'Refresh status');
      await t.pumpWidget(const SizedBox.shrink()); await pumps(t);
      expect(h.clients.last.config.getAccessToken(), isNull); expect(h.clients.last.config.getRefreshToken(), isNull);
      pending.complete(failure(503, 'PRIVATE_UNMOUNT')); await pumps(t);
      expect(find.textContaining('PRIVATE_UNMOUNT'), findsNothing); expect(t.takeException(), isNull);
    } finally { if (!pending.isCompleted) pending.complete(failure(503, 'PRIVATE_UNMOUNT')); await h.close(t); }
  });
  testWidgets('foreign login project fails closed and public form/status controls retain semantics', (t) async {
    final h = Fixture(); try { await h.mount(t); await configure(t); h.respond = (_) => login('foreign-token', other);
      await enter(t, 'Email', 'subject@fixture.invalid'); await enter(t, 'Password', 'password'); await press(t, 'Log in');
      expect(find.text('Application subject not authenticated.'), findsOneWidget);
      expect(find.byKey(const ValueKey('Flow error')), findsOneWidget);
      expect(t.widget<TextField>(field('Password')).obscureText, isTrue);
      expect(t.widget<TextField>(field('Email')).decoration!.labelText, 'Email');
      expect(t.widget<Semantics>(find.ancestor(of: find.byKey(const ValueKey('Flow notice')), matching: find.byType(Semantics)).first).properties.liveRegion, isTrue);
    } finally { await h.close(t); }
  });
  testWidgets('FF01 receipt terminal fact rejects status wash before a contradictory result', (t) async {
    final h = Fixture(); try { await h.mount(t); await authenticate(t); await draft(t);
      h.respond = (_) => ok({'kind': 'completed', 'execution': execution('failed'), 'result': {
        'execution_id': executionId, 'state': 'failed', 'expires_at': '2026-12-19T00:00:00Z',
        'error': {'code': 'USER_ERROR', 'message': 'original failure'}}});
      await press(t, 'Invoke sync'); h.respond = (_) => ok(execution('running'));
      await press(t, 'Refresh status'); expect(find.textContaining('Last execution status: failed'), findsOneWidget);
      expect(find.textContaining('Known terminal fact: failed'), findsOneWidget);
      expect(find.byKey(const ValueKey('Flow error')), findsOneWidget);
      h.respond = (_) => ok(result('WASHED_SUCCESS_DO_NOT_RENDER')); await press(t, 'Get result');
      expect(find.textContaining('WASHED_SUCCESS_DO_NOT_RENDER'), findsNothing);
      expect(find.byKey(const ValueKey('Actual output')), findsNothing);
    } finally { await h.close(t); }
  });
  testWidgets('FF01 result-learned terminal fact blocks status/cancel wash and permits same-terminal metadata', (t) async {
    final h = Fixture(); try { await h.mount(t); await authenticate(t); await draft(t);
      h.respond = (_) => ok({'kind': 'accepted', 'execution': execution('running')}, 202);
      await press(t, 'Invoke async'); await confirm(t);
      final staleCancel = t.widget<FilledButton>(find.widgetWithText(FilledButton, 'Confirm server cancellation')).onPressed!;
      h.respond = (_) => ok(result(null)); await press(t, 'Get result');
      expect(contents(t, 'Actual output'), 'null');
      expect(find.textContaining('Last execution status: running'), findsOneWidget);
      expect(find.textContaining('Known terminal fact: succeeded'), findsOneWidget);
      final before = h.calls.length; staleCancel(); await pumps(t); expect(h.calls, hasLength(before));
      expect(t.widget<FilledButton>(find.widgetWithText(FilledButton, 'Confirm server cancellation')).onPressed, isNull);
      h.respond = (_) => ok(execution('running')); await press(t, 'Refresh status');
      expect(find.byKey(const ValueKey('Flow error')), findsOneWidget);
      h.respond = (_) => ok({'execution_id': executionId, 'state': 'failed',
        'expires_at': '2026-12-19T00:00:00Z', 'error': {'code': 'USER_ERROR', 'message': 'CONTRADICTORY_FAILURE'}});
      await press(t, 'Get result'); expect(find.textContaining('CONTRADICTORY_FAILURE'), findsNothing);
      h.respond = (_) => ok({...execution('succeeded'), 'attempt_count': 2}); await press(t, 'Refresh status');
      expect(find.textContaining('Last execution status: succeeded'), findsOneWidget);
      expect(find.textContaining('Attempts: 2'), findsOneWidget);
      h.respond = (_) => ok({...execution('succeeded'), 'attempt_count': 3}); await press(t, 'Refresh status');
      expect(find.textContaining('Attempts: 3'), findsOneWidget);
      h.respond = (_) => ok({'kind': 'accepted', 'execution': {...execution(), 'id': other}}, 202);
      await press(t, 'Invoke async'); expect(find.textContaining('Known terminal fact:'), findsNothing);
      await confirm(t); expect(t.widget<FilledButton>(find.widgetWithText(FilledButton, 'Confirm server cancellation')).onPressed, isNotNull);
    } finally { await h.close(t); }
  });
  testWidgets('FF01 terminal status fact remains after read failures and permits legitimate prior progress', (t) async {
    final h = Fixture(); try { await h.mount(t); await authenticate(t); await draft(t); await press(t, 'Invoke async');
      h.respond = (_) => ok(execution('failed')); await press(t, 'Refresh status');
      expect(find.textContaining('Known terminal fact: failed'), findsOneWidget);
      h.respond = (_) => failure(503, 'READ_UNAVAILABLE'); await press(t, 'Refresh status');
      h.respond = (_) => ok(execution('retry_wait')); await press(t, 'Refresh status');
      expect(find.textContaining('Last execution status: failed'), findsOneWidget);
      h.respond = (_) => ok({'execution_id': executionId, 'state': 'failed',
        'expires_at': '2026-12-19T00:00:00Z', 'error': {'code': 'USER_ERROR', 'message': 'consistent failure'}});
      await press(t, 'Get result'); expect(contents(t, 'Actual failure'), contains('consistent failure'));
      await enter(t, 'Function UUID', other); expect(find.textContaining('Known terminal fact:'), findsNothing);
      expect(find.textContaining('Execution ID:'), findsNothing);
    } finally { await h.close(t); }
  });
  testWidgets('FF01 terminal cancellation receipt cannot regress on a later status or result', (t) async {
    final h = Fixture(); try { await h.mount(t); await authenticate(t); await draft(t); await press(t, 'Invoke async');
      h.respond = (_) => ok(execution('canceled', true), 202); await confirm(t); await press(t, 'Confirm server cancellation');
      expect(find.textContaining('Known terminal fact: canceled'), findsOneWidget);
      h.respond = (_) => ok(execution('queued')); await press(t, 'Refresh status');
      expect(find.textContaining('Last execution status: canceled'), findsOneWidget);
      h.respond = (_) => ok(result('CANCEL_WASH_SUCCESS')); await press(t, 'Get result');
      expect(find.textContaining('CANCEL_WASH_SUCCESS'), findsNothing);
      expect(find.byKey(const ValueKey('Actual output')), findsNothing);
      expect(h.calls.where((r) => r.url.path.endsWith('/cancel')), hasLength(1));
    } finally { await h.close(t); }
  });
  testWidgets('FF02 new invocation retains terminal identity until a validated different handle arrives', (t) async {
    final h = Fixture(); try { await h.mount(t); await authenticate(t); await draft(t);
      h.respond = (_) => ok({'kind': 'completed', 'execution': execution('succeeded'), 'result': result('prior output')});
      await press(t, 'Invoke sync'); expect(find.textContaining('Known terminal fact: succeeded'), findsOneWidget);
      h.respond = (_) => ok({'kind': 'completed', 'execution': execution('failed'), 'result': {
        'execution_id': executionId, 'state': 'failed', 'expires_at': '2026-12-19T00:00:00Z',
        'error': {'code': 'USER_ERROR', 'message': 'CONTRADICTORY_SAME_ID'}}});
      await press(t, 'Invoke sync'); final original = h.calls.last;
      expect(find.textContaining('Execution ID:'), findsNothing);
      expect(find.byKey(const ValueKey('Actual output')), findsNothing);
      expect(find.textContaining('CONTRADICTORY_SAME_ID'), findsNothing);
      expect(find.byKey(const ValueKey('Flow error')), findsOneWidget);
      h.respond = (_) => ok({'kind': 'accepted', 'execution': execution('running')}, 202);
      await press(t, 'Retry same invocation'); expect(find.textContaining('Execution ID:'), findsNothing);
      expect(header(h.calls.last, 'Idempotency-Key'), header(original, 'Idempotency-Key'));
      h.respond = (_) => ok({'kind': 'accepted', 'execution': {...execution(), 'id': other}}, 202);
      await press(t, 'Retry same invocation'); expect(find.textContaining('Execution ID: $other'), findsOneWidget);
      expect(find.textContaining('Known terminal fact:'), findsNothing);
      expect(header(h.calls.last, 'Idempotency-Key'), header(original, 'Idempotency-Key'));
      expect(h.calls.last.body, original.body);
      await confirm(t); expect(t.widget<FilledButton>(find.widgetWithText(FilledButton, 'Confirm server cancellation')).onPressed, isNotNull);
    } finally { await h.close(t); }
  });
  testWidgets('FF03 JSON-only edit retains terminal identity while retiring visible work', (t) async {
    final h = Fixture(); try { await h.mount(t); await authenticate(t); await draft(t);
      h.respond = (_) => ok({'kind': 'completed', 'execution': execution('succeeded'), 'result': result('prior output')});
      await press(t, 'Invoke sync'); final before = h.calls.length;
      await enter(t, 'JSON input', '{"edited":true}');
      expect(h.calls, hasLength(before));
      expect(t.widget<TextField>(field('Function UUID')).controller!.text, function);
      expect(find.textContaining('Execution ID:'), findsNothing);
      expect(find.byKey(const ValueKey('Actual output')), findsNothing);
      h.respond = (_) => ok({'kind': 'completed', 'execution': execution('failed'), 'result': {
        'execution_id': executionId, 'state': 'failed', 'expires_at': '2026-12-19T00:00:00Z',
        'error': {'code': 'USER_ERROR', 'message': 'JSON_EDIT_CONTRADICTION'}}});
      await press(t, 'Invoke sync'); final uncertain = h.calls.last;
      expect(find.byKey(const ValueKey('Flow error')), findsOneWidget);
      expect(find.textContaining('Execution ID:'), findsNothing);
      expect(find.textContaining('JSON_EDIT_CONTRADICTION'), findsNothing);
      expect(find.byKey(const ValueKey('Actual failure')), findsNothing);
      h.respond = (_) => ok({'kind': 'accepted', 'execution': {...execution(), 'id': other}}, 202);
      await press(t, 'Retry same invocation');
      expect(find.textContaining('Execution ID: $other'), findsOneWidget);
      expect(header(h.calls.last, 'Idempotency-Key'), header(uncertain, 'Idempotency-Key'));
      expect(h.calls.last.body, uncertain.body);
      expect(jsonDecode(uncertain.body)['input'], {'edited': true});
    } finally { await h.close(t); }
  });
  testWidgets('FF03 case-only canonical function edit cannot retire terminal identity', (t) async {
    const alpha = 'abcdefab-abcd-4abc-8abc-abcdefabcdef';
    final h = Fixture(allowedFunction: alpha); try { await h.mount(t); await authenticate(t);
      await enter(t, 'Function UUID', alpha); await enter(t, 'JSON input', 'null');
      h.respond = (_) => ok({'kind': 'completed', 'execution': {...execution('succeeded'), 'function_id': alpha}, 'result': result(null)});
      await press(t, 'Invoke sync'); expect(contents(t, 'Actual output'), 'null');
      final before = h.calls.length; await enter(t, 'Function UUID', alpha.toUpperCase());
      expect(h.calls, hasLength(before));
      expect(find.textContaining('Execution ID:'), findsNothing);
      expect(find.byKey(const ValueKey('Actual output')), findsNothing);
      h.respond = (_) => ok({'kind': 'completed', 'execution': {...execution('failed'), 'function_id': alpha}, 'result': {
        'execution_id': executionId, 'state': 'failed', 'expires_at': '2026-12-19T00:00:00Z',
        'error': {'code': 'USER_ERROR', 'message': 'CASE_EDIT_CONTRADICTION'}}});
      await press(t, 'Invoke sync');
      expect(h.calls.last.url.path, '/api/v1/functions/$alpha/invoke');
      expect(find.byKey(const ValueKey('Flow error')), findsOneWidget);
      expect(find.textContaining('Execution ID:'), findsNothing);
      expect(find.textContaining('CASE_EDIT_CONTRADICTION'), findsNothing);
      expect(find.byKey(const ValueKey('Actual failure')), findsNothing);
    } finally { await h.close(t); }
  });
}
