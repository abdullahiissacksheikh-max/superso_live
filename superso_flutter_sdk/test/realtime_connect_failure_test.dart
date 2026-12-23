import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

void main() {
  test(
    'a rejected realtime connect neither leaks credentials nor hangs',
    () async {
      final server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
      server.listen((request) {
        request.response.statusCode = HttpStatus.unauthorized;
        request.response.close();
      });
      final logs = <String>[];
      final superso = Superso(
        baseUrl: 'http://127.0.0.1:${server.port}/v1',
        apiKey: 'sk_leak_canary',
        logger: (level, message, [error]) => logs.add('$message $error'),
      );
      Object? failure;
      try {
        await superso.realtime.connect();
      } on Object catch (error) {
        failure = error;
      }
      expect(failure, isA<SupersoError>());
      expect('$failure', isNot(contains('sk_leak_canary')));
      expect(logs, isNotEmpty);
      expect(logs.join(), isNot(contains('sk_leak_canary')));
      await superso.realtime.disconnect().timeout(const Duration(seconds: 2));
      await server.close(force: true);
    },
  );
}
