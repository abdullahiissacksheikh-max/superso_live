// First-party external candidate fixture. This is not tenant function code.
// Protected process-level test configuration is never printed or written by it.
import 'dart:convert';
import 'dart:io';
import 'package:flutter_test/flutter_test.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

void main() {
  test(
    'official candidate native Functions pipeline',
    () async {
      final config =
          jsonDecode(Platform.environment['FUNCTIONS_FIXTURE_INPUT']!)
              as Map<String, dynamic>;
      final sdk = Superso(
        baseUrl: config['baseUrl'] as String,
        apiKey: config['apiKey'] as String,
      );
      var sequence = 0;
      String nextKey() =>
          'dddddddd-dddd-4ddd-8ddd-${(++sequence).toString().padLeft(12, '0')}';
      Object? decode(Object? value) => value;
      try {
        final sync = await sdk.functions.invoke<Object?>(
          config['functionId'] as String,
          {'fixture': 'flutter-sync'},
          idempotencyKey: nextKey(),
          decoder: decode,
        );
        expect(sync.data, isA<CompletedInvocation<Object?>>());
        final completed = sync.data as CompletedInvocation<Object?>;
        expect((completed.result as FunctionSuccess<Object?>).output, {
          'fixture': true,
        });
        final key = nextKey();
        final accepted = await sdk.functions.invokeAsync(
          config['functionId'] as String,
          {'fixture': 'flutter-async'},
          idempotencyKey: key,
        );
        final replay = await sdk.functions.invokeAsync(
          config['functionId'] as String,
          {'fixture': 'flutter-async'},
          idempotencyKey: key,
        );
        expect(accepted.data.execution.id, replay.data.execution.id);
        var state = (await sdk.functions.getExecution(
          accepted.data.execution.id,
        )).data;
        for (
          var i = 0;
          i < 100 && state.state != FunctionExecutionState.succeeded;
          i++
        ) {
          await Future<void>.delayed(const Duration(milliseconds: 25));
          state = (await sdk.functions.getExecution(
            accepted.data.execution.id,
          )).data;
        }
        expect(state.state, FunctionExecutionState.succeeded);
        final result = await sdk.functions.getResult<Object?>(
          accepted.data.execution.id,
          decoder: decode,
        );
        expect((result.data as FunctionSuccess<Object?>).output, {
          'fixture': true,
        });
        final held = await sdk.functions.invokeAsync(
          config['functionId'] as String,
          {'hold': true},
          idempotencyKey: nextKey(),
        );
        final canceled = await sdk.functions.cancelExecution(
          held.data.execution.id,
          reason: 'candidate fixture cancellation',
          idempotencyKey: nextKey(),
        );
        expect(
          canceled.data.state == FunctionExecutionState.canceled ||
              canceled.data.cancelRequested,
          isTrue,
        );
        final deniedSdk = Superso(
          baseUrl: config['baseUrl'] as String,
          apiKey: 'invalid-synthetic-candidate-key',
        );
        try {
          await expectLater(
            deniedSdk.functions.getExecution(accepted.data.execution.id),
            throwsA(isA<SupersoError>().having((e) => e.status, 'status', 401)),
          );
        } finally {
          await deniedSdk.dispose();
        }
        final foreignSdk = Superso(
          baseUrl: config['baseUrl'] as String,
          apiKey: config['foreignApiKey'] as String,
        );
        try {
          await expectLater(
            foreignSdk.functions.getExecution(accepted.data.execution.id),
            throwsA(isA<SupersoError>().having((e) => e.status, 'status', 404)),
          );
        } finally {
          await foreignSdk.dispose();
        }
      } finally {
        await sdk.dispose();
      }
    },
    timeout: const Timeout(Duration(seconds: 30)),
  );
}
