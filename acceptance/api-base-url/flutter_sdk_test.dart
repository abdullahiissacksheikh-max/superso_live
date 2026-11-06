import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

class FixtureTls extends HttpOverrides {
  FixtureTls(this.port, this.pem);

  final int port;
  final String pem;

  @override
  HttpClient createHttpClient(SecurityContext? context) {
    return super.createHttpClient(context)
      ..badCertificateCallback = (certificate, host, requestPort) =>
          host == 'localhost' &&
          requestPort == port &&
          certificate.pem.trim() == pem;
  }
}

void main() {
  test(
    'published Flutter SDK routes through the TLS proxy for each base form',
    () async {
      final env = Platform.environment;
      final base = env['SUPERSO_TEST_BASE']!;
      final uri = Uri.parse(base);
      expect(uri.host, 'localhost');
      HttpOverrides.global = FixtureTls(
        uri.port,
        File(env['SUPERSO_TEST_TLS_CERT']!).readAsStringSync().trim(),
      );
      addTearDown(() => HttpOverrides.global = null);

      Future<T> step<T>(String label, Future<T> operation) => operation.timeout(
        const Duration(seconds: 8),
        onTimeout: () => throw StateError('Timed out during $label'),
      );

      Future<void> invalidKey(
        String domain,
        Future<Object?> Function() call,
      ) async {
        await expectLater(
          step(domain, call()),
          throwsA(
            isA<AuthenticationError>()
                .having((error) => error.status, 'status', 401)
                .having(
                  (error) => error.message,
                  'message',
                  'Invalid or expired API key',
                ),
          ),
          reason: '$domain must reach its Go API-key guard',
        );
      }

      for (final suffix in ['', '/', '/v1', '/v1/']) {
        final sdk = Superso(
          baseUrl: '$base$suffix',
          apiKey: env['SUPERSO_TEST_API_KEY'],
          retryPolicy: RetryPolicy.none,
        );
        final invalid = Superso(
          baseUrl: '$base$suffix',
          apiKey: 'invalid-flutter-test-key',
          retryPolicy: RetryPolicy.none,
        );
        try {
          final collections = await step(
            'database list',
            sdk.database.collections.list(),
          );
          expect(
            collections.data.map((item) => item.path),
            contains('alias_private'),
          );

          await invalidKey(
            'auth',
            () => invalid.auth.email.login(
              email: 'fixture@example.test',
              password: 'unused-fixture-password',
            ),
          );
          await invalidKey('database', invalid.database.collections.list);
          await invalidKey(
            'Realtime REST',
            () => invalid.realtime.getPresence('alias-fixture'),
          );
          await invalidKey('media', invalid.media.sessions.list);
          await invalidKey('storage', invalid.storage.bucket.list);
          await invalidKey('notification', invalid.notification.templates.list);
          await invalidKey('payment', invalid.payment.gateway.get);
          await invalidKey(
            'stripe',
            () => invalid.payment.stripe.getCustomer('cus_fixture'),
          );
          await invalidKey(
            'AI',
            () => invalid.ai.chat(
              messages: [
                const ChatMessage(role: MessageRole.user, content: 'fixture'),
              ],
            ),
          );
        } finally {
          await step('invalid client disposal', invalid.dispose());
          await step('valid client disposal', sdk.dispose());
        }
      }
    },
    timeout: const Timeout(Duration(seconds: 60)),
  );

  test(
    'published Flutter SDK upgrades Realtime and Media through the local proxy',
    () async {
      final env = Platform.environment;
      final base = env['SUPERSO_TEST_WS_BASE']!;
      expect(Uri.parse(base).host, 'localhost');
      for (final suffix in ['', '/', '/v1', '/v1/']) {
        final sdk = Superso(
          baseUrl: '$base$suffix',
          apiKey: env['SUPERSO_TEST_API_KEY'],
        );
        try {
          await sdk.realtime.connect().timeout(const Duration(seconds: 5));
          expect(sdk.realtime.isConnected, isTrue);
          final signaling = sdk.media.websocket;
          final sessionId = env['SUPERSO_TEST_MEDIA_SESSION']!;
          await Future.wait<void>([
            signaling.onReady.first.then<void>((ready) {
              expect(ready.sessionId, sessionId);
            }),
            signaling.connect(sessionId, SignalingRole.subscriber),
          ], eagerError: true).timeout(const Duration(seconds: 5));
          expect(signaling.isConnected, isTrue);
        } finally {
          await sdk.dispose().timeout(const Duration(seconds: 5));
        }
      }
    },
  );
}
