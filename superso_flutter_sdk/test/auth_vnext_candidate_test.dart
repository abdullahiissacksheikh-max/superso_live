import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

void main() {
  Future<void> checkChange({String? password}) async {
    late http.Request captured;
    final config = SupersoConfig(
      baseUrl: 'https://api.example.test/v1',
      apiKey: 'sp_test_key',
      retryPolicy: RetryPolicy.none,
    );
    final superso = Superso(
      baseUrl: 'https://api.example.test/v1',
      apiKey: 'sp_test_key',
      retryPolicy: RetryPolicy.none,
      httpClient:
          SupersoHttpClient(config, httpClient: MockClient((request) async {
        captured = request;
        return http.Response(jsonEncode({'success': true, 'data': null}), 200);
      })),
    );
    addTearDown(superso.dispose);
    superso.setAccessToken('user-jwt');

    await superso.auth.email
        .change(newEmail: 'new@example.test', password: password);

    expect(captured.url.path, '/v1/auth/email/change');
    expect(jsonDecode(captured.body), {
      'new_email': 'new@example.test',
      if (password != null) 'password': password,
    });
    expect(captured.headers['x-api-key'], 'sp_test_key');
    expect(captured.headers['Authorization'], 'Bearer user-jwt');
  }

  test('phone-only account omits password for email linking',
      () => checkChange());
  test('password account keeps the original request shape',
      () => checkChange(password: 'current-password'));

  test('optional metadata and display role decode without changing identity',
      () {
    final user = AuthUser.fromJson(const {
      'id': 'u1',
      'provider': 'phone',
      'role': 'student',
      'metadata': {'grade': 4},
    });
    expect(user.id, 'u1');
    expect(user.role, 'student');
    expect(user.metadata, const {'grade': 4});
    expect(const UpdateProfileRequest(metadata: {'grade': 5}).toJson(), const {
      'metadata': {'grade': 5},
    });
  });

  test('policy errors retain backend code and retry delay', () {
    final blocked =
        errorFromResponse(403, 'Disabled', {'error': 'AUTH_PROVIDER_DISABLED'});
    expect(blocked, isA<PermissionError>());
    expect(blocked.backendCode, 'AUTH_PROVIDER_DISABLED');
    final throttled = errorFromResponse(
        429, 'Wait', {'error': 'OTP_COOLDOWN', 'retry_after': 60});
    expect(throttled, isA<RateLimitError>());
    expect(throttled.backendCode, 'OTP_COOLDOWN');
    expect(throttled.retryAfterSeconds, 60);
  });

  test('first phone login sends optional project metadata', () async {
    late http.Request captured;
    final config = SupersoConfig(
        baseUrl: 'https://api.example.test/v1',
        apiKey: 'sp_test_key',
        retryPolicy: RetryPolicy.none);
    final superso = Superso(
      baseUrl: 'https://api.example.test/v1',
      apiKey: 'sp_test_key',
      retryPolicy: RetryPolicy.none,
      httpClient:
          SupersoHttpClient(config, httpClient: MockClient((request) async {
        captured = request;
        return http.Response(
            jsonEncode({
              'success': true,
              'data': {
                'user': {'id': 'u1', 'provider': 'phone'},
                'access_token': 'access',
                'refresh_token': 'refresh',
                'token_type': 'Bearer',
                'expires_in': 3600,
              }
            }),
            200);
      })),
    );
    addTearDown(superso.dispose);
    await superso.auth.phone
        .login(phone: '+252615000001', code: '001234', metadata: {'grade': 4});
    expect(captured.url.path, '/v1/auth/phone/login');
    expect(jsonDecode(captured.body), {
      'phone': '+252615000001',
      'code': '001234',
      'metadata': {'grade': 4}
    });
  });
}
