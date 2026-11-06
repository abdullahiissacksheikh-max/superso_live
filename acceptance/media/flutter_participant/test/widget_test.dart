// Smoke test for the acceptance participant: the app builds and exposes the
// controls the acceptance guide refers to. Media itself is exercised by the
// owner-run physical session (acceptance/media/README.md §5).
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:superso_media_participant/main.dart';

void main() {
  testWidgets('participant page shows the acceptance controls', (tester) async {
    await tester.pumpWidget(const MaterialApp(home: ParticipantPage()));
    for (final label in <String>['Log in', 'Join + publish', 'Mute mic', 'Camera off', 'Leave']) {
      expect(find.widgetWithText(ElevatedButton, label), findsOneWidget, reason: label);
    }
    expect(find.text('API base URL'), findsOneWidget);
    expect(find.text('Session id'), findsOneWidget);
  });
}
