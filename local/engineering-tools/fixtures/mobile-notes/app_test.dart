import 'dart:async';
import 'dart:convert';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:superso_fixture_notes/main.dart';

void main() {
  final input = find.byKey(const Key('fixture-input'));
  final submit = find.byKey(const Key('verify'));
  final envelope = {
    'baseUrl': 'http://127.0.0.1:18999/v1', 'apiKey': 'fixture-key',
    'ownerLogin': {'email': 'owner@example.invalid', 'password': 'fixture-only'},
    'otherLogin': {'email': 'other@example.invalid', 'password': 'fixture-only'},
    'path': 'mobile_notes',
  };
  testWidgets('scoped fixture runs once and clears its input', (tester) async {
    final pending = Completer<bool>(); int calls = 0;
    await tester.pumpWidget(NotesAcceptance(probe: (base, key, owner, other, path) {
      calls++;
      expect(base, envelope['baseUrl']); expect(key, envelope['apiKey']);
      expect(path, envelope['path']); expect(owner, envelope['ownerLogin']); expect(other, envelope['otherLogin']);
      return pending.future;
    }));
    await tester.enterText(input, jsonEncode(envelope));
    await tester.tap(submit); await tester.pump();
    expect(find.text('Running'), findsOneWidget);
    expect(tester.widget<TextField>(input).controller!.text, isEmpty);
    expect(tester.widget<ElevatedButton>(submit).onPressed, isNull);
    pending.complete(true); await tester.pump();
    expect(find.text('Passed'), findsOneWidget); expect(calls, 1);
  });
  testWidgets('invalid inputs and probe failures have a fixed result', (tester) async {
    int calls = 0;
    await tester.pumpWidget(NotesAcceptance(probe: (_, __, ___, ____, _____) async {
      calls++; throw StateError('private error detail');
    }));
    for (final data in [
      {...envelope, 'baseUrl':'https://example.invalid/v1'},
      {...envelope, 'grant':'not an app setting'},
      {...envelope, 'ownerLogin':{'email':'owner@example.invalid'}},
      envelope,
    ]) {
      await tester.enterText(input, jsonEncode(data));
      await tester.tap(submit); await tester.pump();
      expect(find.text('Failed'), findsOneWidget);
      expect(tester.widget<TextField>(input).controller!.text,isEmpty);
      expect(find.textContaining('private error detail'),findsNothing);
    }
    expect(calls,1);
  });
}
