import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

import '../lib/authentication.dart' as auth;

const _baseUrl = 'https://auth.example.invalid/v1';
const _email = 'example@example.invalid';
const _newEmail = 'new@example.invalid';
const _password = 'fixture-only';
const _phone = '+12025550101';
const _newPhone = '+12025550102';
const _code = '001234';

const _user = <String, Object?>{
  'id': 'fixture-user',
  'provider': 'email',
  'full_name': 'Fixture User',
};
const _tokens = <String, Object?>{
  'access_token': 'fixture-access',
  'refresh_token': 'fixture-refresh',
  'token_type': 'Bearer',
  'expires_in': 3600,
};
const _session = <String, Object?>{'user': _user, ..._tokens};

Superso _client(MockClient mock) {
  final config = SupersoConfig(
    baseUrl: _baseUrl,
    apiKey: 'fixture-project',
    retryPolicy: RetryPolicy.none,
  );
  return Superso(
    baseUrl: _baseUrl,
    httpClient: SupersoHttpClient(config, httpClient: mock),
  );
}

http.Response _reply(Object? data, {bool success = true}) => http.Response(
      jsonEncode(
          <String, Object?>{'success': success, 'message': '', 'data': data}),
      200,
    );

void main() {
  test('all 28 preexisting authentication requests', () async {
    final requests = <http.Request>[];
    final mock = MockClient((request) async {
      requests.add(request);
      final path = request.url.path;
      if (path.endsWith('/login') || path.endsWith('/register'))
        return _reply(_session);
      if (path.endsWith('/refresh')) return _reply(_tokens);
      if (path == '/v1/auth/me' || path == '/v1/auth/profile')
        return _reply(_user);
      if (path == '/v1/users') {
        return _reply(<String, Object?>{
          'users': <Object?>[_user],
          'total': 1,
          'page': 1,
          'limit': 20,
          'total_pages': 1,
        });
      }
      if (path.endsWith('/disable') || path.endsWith('/enable')) {
        return _reply(<String, Object?>{
          'id': 'fixture-user',
          'disabled': path.endsWith('/disable')
        });
      }
      if (path.startsWith('/v1/users/') && request.method != 'DELETE')
        return _reply(_user);
      return _reply(null);
    });
    final sdk = _client(mock);
    addTearDown(mock.close);
    addTearDown(sdk.dispose);

    var checked = 0;
    void expectRequest(String method, String path, [Object? body]) {
      expect(requests.length, ++checked);
      final request = requests.last;
      expect(request.method, method);
      expect(request.url, Uri.parse('$_baseUrl$path'));
      expect(request.headers['x-api-key'], 'fixture-project');
      expect(request.headers['content-type'], startsWith('application/json'));
      expect(request.body.isEmpty ? null : jsonDecode(request.body), body);
    }

    const credentials = <String, Object?>{
      'email': _email,
      'password': _password
    };
    final created = await auth.register(sdk, _email, _password,
        name: 'Fixture User',
        options: const RegisterOptions(sendWelcomeSms: false));
    expectRequest('POST', '/auth/register', <String, Object?>{
      ...credentials,
      'name': 'Fixture User',
      'options': <String, Object?>{'sendWelcomeSMS': false},
    });
    expect(created.data.user.fullName, 'Fixture User');
    expect(created.data.tokens.expiresIn, 3600);
    expect(sdk.auth.currentState.user?.id, 'fixture-user');
    expect(sdk.auth.tokens.getAccessToken(), 'fixture-access');

    await auth.login(sdk, _email, _password,
        options: const LoginOptions(sendLoginAlertSms: true));
    expectRequest('POST', '/auth/login', <String, Object?>{
      ...credentials,
      'options': <String, Object?>{'sendLoginAlertSMS': true},
    });
    final current = await auth.readCurrentUser(sdk);
    expectRequest('GET', '/auth/me');
    expect(requests.last.headers['authorization'], 'Bearer fixture-access');
    expect(current.data.provider, AuthProvider.email);
    expect((await auth.refreshSession(sdk)).refreshToken, 'fixture-refresh');
    expectRequest('POST', '/auth/refresh',
        <String, Object?>{'refresh_token': 'fixture-refresh'});

    await auth.updateProfile(
        sdk, const UpdateProfileRequest(fullName: 'Fixture'));
    expectRequest(
        'PATCH', '/auth/profile', <String, Object?>{'full_name': 'Fixture'});
    await auth.registerEmail(sdk, _email, _password);
    expectRequest('POST', '/auth/email/register', credentials);
    await auth.loginEmail(sdk, _email, _password);
    expectRequest('POST', '/auth/email/login', credentials);
    await auth.sendVerification(sdk, _email);
    expectRequest('POST', '/auth/email/send-verification',
        <String, Object?>{'email': _email});
    await auth.verifyEmail(sdk, _email, _code);
    expectRequest('POST', '/auth/email/verify',
        <String, Object?>{'email': _email, 'code': _code});
    await auth.sendEmailOtp(sdk, _email);
    expectRequest('POST', '/auth/email/send-otp',
        <String, Object?>{'email': _email, 'purpose': 'verify_email'});
    await auth.verifyEmailOtp(sdk, _email, _code);
    expectRequest('POST', '/auth/email/verify-otp', <String, Object?>{
      'email': _email,
      'code': _code,
      'purpose': 'verify_email'
    });
    await auth.startEmailChange(sdk, _newEmail, _password);
    expectRequest('POST', '/auth/email/change',
        <String, Object?>{'new_email': _newEmail, 'password': _password});
    await auth.finishEmailChange(sdk, _newEmail, _code);
    expectRequest('POST', '/auth/email/confirm-change',
        <String, Object?>{'new_email': _newEmail, 'code': _code});
    await auth.forgotPassword(sdk, _email,
        options: const ForgotPasswordOptions(sendPasswordResetSms: true));
    expectRequest('POST', '/auth/email/forgot-password', <String, Object?>{
      'email': _email,
      'options': <String, Object?>{'sendPasswordResetSMS': true},
    });
    await auth.resetPassword(sdk, _email, _code, _password);
    expectRequest('POST', '/auth/email/reset-password', <String, Object?>{
      'email': _email,
      'code': _code,
      'new_password': _password
    });
    expect(sdk.auth.tokens.hasAccessToken, isTrue);

    await auth.sendPhoneOtp(sdk, _phone, forLogin: true);
    expectRequest('POST', '/auth/phone/send-otp',
        <String, Object?>{'phone': _phone, 'purpose': 'phone_login'});
    await auth.verifyPhoneOtp(sdk, _phone, _code);
    expectRequest('POST', '/auth/phone/verify-otp', <String, Object?>{
      'phone': _phone,
      'code': _code,
      'purpose': 'verify_phone'
    });
    await auth.loginPhone(sdk, _phone, _code,
        options: const PhoneLoginOptions(sendLoginAlertSms: false));
    expectRequest('POST', '/auth/phone/login', <String, Object?>{
      'phone': _phone,
      'code': _code,
      'options': <String, Object?>{'sendLoginAlertSMS': false},
    });
    await auth.startPhoneChange(sdk, _newPhone);
    expectRequest('POST', '/auth/phone/change',
        <String, Object?>{'new_phone': _newPhone});
    await auth.finishPhoneChange(sdk, _newPhone, _code);
    expectRequest('POST', '/auth/phone/confirm-change',
        <String, Object?>{'new_phone': _newPhone, 'code': _code});

    expect((await auth.listUsers(sdk, 'a b')).data.totalPages, 1);
    expectRequest('GET', '/users?page=1&limit=20&search=a+b');
    const id = 'with / slash';
    const idPath = '/users/with%20%2F%20slash';
    await auth.getUser(sdk, id);
    expectRequest('GET', idPath);
    await auth.updateUser(
        sdk, id, const UpdateProfileRequest(username: 'fixture'));
    expectRequest('PATCH', idPath, <String, Object?>{'username': 'fixture'});
    await auth.deleteUser(sdk, id);
    expectRequest('DELETE', idPath);
    expect((await auth.disableUser(sdk, id)).data.disabled, isTrue);
    expectRequest('POST', '/users/disable', <String, Object?>{'user_id': id});
    expect((await auth.enableUser(sdk, id)).data.disabled, isFalse);
    expectRequest('POST', '/users/enable', <String, Object?>{'user_id': id});

    expect(requests.length, checked);

    await auth.logout(sdk);
    expectRequest('POST', '/auth/logout',
        <String, Object?>{'refresh_token': 'fixture-refresh'});
    expect(sdk.getAccessToken(), isNull);
    expect(sdk.getRefreshToken(), isNull);
    sdk.auth.restoreSession(accessToken: 'fixture-restored');
    await auth.deleteOwnAccount(sdk);
    expectRequest('DELETE', '/auth/account');
    expect(requests.last.headers['authorization'], 'Bearer fixture-restored');
    expect(sdk.auth.currentState.isSignedIn, isFalse);
    expect(checked, 28);
  });

  test(
      'provider token capture, nonreplaying broadcast, restore and partial refresh',
      () async {
    final mock = MockClient((request) async {
      switch (request.url.path) {
        case '/v1/auth/email/login':
          return _reply(_session);
        case '/v1/auth/me':
          expect(request.headers['authorization'], 'Bearer fixture-access');
          return _reply(_user);
        case '/v1/auth/refresh':
          return _reply(<String, Object?>{'access_token': 'fixture-rotated'});
        default:
          fail('Unexpected request ${request.url.path}');
      }
    });
    final sdk = _client(mock);
    addTearDown(mock.close);
    addTearDown(sdk.dispose);
    final events = <AuthState>[];
    final sub = sdk.auth.authStateChanges.listen(events.add);
    addTearDown(sub.cancel);

    await auth.loginEmail(sdk, _email, _password);
    await Future<void>.delayed(Duration.zero);
    expect(sdk.auth.currentState.isSignedIn, isTrue);
    expect(sdk.auth.currentState.user, isNull);
    expect(events, isEmpty);

    await sdk.auth.me();
    await Future<void>.delayed(Duration.zero);
    expect(events.single.user?.id, 'fixture-user');
    final lateEvents = <AuthState>[];
    final lateSub = sdk.auth.authStateChanges.listen(lateEvents.add);
    addTearDown(lateSub.cancel);

    await sdk.auth.refresh();
    await Future<void>.delayed(Duration.zero);
    expect(events, hasLength(1));
    expect(lateEvents, isEmpty);
    expect(sdk.getAccessToken(), 'fixture-rotated');
    expect(sdk.getRefreshToken(), 'fixture-refresh');

    final next = sdk.auth.authStateChanges.first;
    sdk.auth.restoreSession(accessToken: 'fixture-restored');
    final state = await next;
    expect(state.isSignedIn, isTrue);
    expect(state.user, isNull);
    expect(sdk.auth.currentState.user?.id, 'fixture-user');
    expect(sdk.getRefreshToken(), 'fixture-refresh');
  });

  test('0.6.0 users.create, own devices and PolicyDeniedError', () async {
    final requests = <http.Request>[];
    var denied = false;
    final mock = MockClient((request) async {
      requests.add(request);
      if (denied) {
        return http.Response(
          jsonEncode(<String, Object?>{
            'success': false,
            'error': <String, Object?>{
              'code': 'POLICY_DENIED',
              'message': 'denied',
              'details': <String, Object?>{'policy': 'users.create'},
            },
          }),
          403,
        );
      }
      if (request.url.path == '/v1/auth/devices') {
        return _reply(<Object?>[
          <String, Object?>{
            'id': 'dev/1',
            'is_current': true,
            'trusted': false
          },
        ]);
      }
      if (request.url.path == '/v1/users') return _reply(_user);
      return _reply(null);
    });
    final sdk = _client(mock);
    addTearDown(sdk.dispose);
    await expectLater(
      sdk.auth.users.create(const CreateUserRequest(fullName: 'No contact')),
      throwsA(isA<ValidationError>()),
    );
    expect(requests, isEmpty);
    final created =
        await auth.createUserAsAdmin(sdk, _newEmail, fullName: 'New User');
    expect(created.id, 'fixture-user');
    expect(requests.last.method, 'POST');
    expect(requests.last.url.path, '/v1/users');
    expect(
        jsonDecode(requests.last.body), containsPair('full_name', 'New User'));
    final current = await auth.trustCurrentDevice(sdk);
    expect(current?.id, 'dev/1');
    expect(requests.last.method, 'POST');
    expect(requests.last.url.path, '/v1/auth/devices/dev%2F1/trust');
    await auth.forgetDeviceTrust(sdk, 'dev/1');
    expect(requests.last.method, 'DELETE');
    denied = true;
    await expectLater(
      sdk.auth.users.create(const CreateUserRequest(email: _newEmail)),
      throwsA(isA<PolicyDeniedError>()
          .having((e) => e.policy, 'policy', 'users.create')),
    );
    await expectLater(
      auth.createUserAsAdmin(sdk, _newEmail),
      throwsA(isA<StateError>()),
    );
  });

  test('0.6.0 strict versioned base URL', () {
    expect(() => Superso(baseUrl: 'https://auth.example.invalid'),
        throwsA(isA<ConfigurationError>()));
    final proxied = Superso(
        baseUrl: 'https://auth.example.invalid/superso',
        allowUnversionedBaseUrl: true);
    proxied.dispose();
  });

  test('missing refresh validation and HTTP rejection preserve tokens',
      () async {
    var count = 0;
    final mock = MockClient((request) async {
      count++;
      return count == 1
          ? http.Response('{"message":"fixture failure"}', 401)
          : _reply(null, success: false);
    });
    final sdk = _client(mock);
    addTearDown(mock.close);
    addTearDown(sdk.dispose);

    expect(sdk.auth.refresh, throwsA(isA<ValidationError>()));
    await expectLater(sdk.auth.logout(), throwsA(isA<ValidationError>()));
    expect(count, 0);
    sdk.auth.restoreSession(
        accessToken: 'fixture-access', refreshToken: 'fixture-refresh');
    await expectLater(sdk.auth.logout(), throwsA(isA<AuthenticationError>()));
    expect(sdk.getAccessToken(), 'fixture-access');
    expect(sdk.getRefreshToken(), 'fixture-refresh');
    expect((await sdk.auth.logout()).success, isFalse);
    expect(sdk.getAccessToken(), isNull);
    expect(sdk.getRefreshToken(), isNull);
  });
}
