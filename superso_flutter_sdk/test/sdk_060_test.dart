// 0.6.0 (backend ARCH-08): typed policy errors, auth.users.create,
// auth.devices, inbox without userId.

import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

({Superso s, List<http.Request> requests}) make(
    [http.Response Function(http.Request)? respond]) {
  final requests = <http.Request>[];
  final config = SupersoConfig(
      baseUrl: 'https://api.test/v1',
      apiKey: 'sp_test_key',
      retryPolicy: RetryPolicy.none);
  final s = Superso(
    baseUrl: 'https://api.test/v1',
    httpClient: SupersoHttpClient(config, httpClient: MockClient((r) async {
      requests.add(r);
      return (respond ??
          (_) => http.Response(
              jsonEncode({'success': true, 'message': '', 'data': null}), 200,
              headers: {'content-type': 'application/json'}))(r);
    })),
  );
  return (s: s, requests: requests);
}

http.Response errorResponse(int status, String code,
        [Map<String, dynamic>? details]) =>
    http.Response(
        jsonEncode({
          'success': false,
          'error': {
            'code': code,
            'message': 'm',
            if (details != null) 'details': details,
          }
        }),
        status,
        headers: {'content-type': 'application/json'});

void main() {
  group('typed policy errors', () {
    test('403 POLICY_DENIED → PolicyDeniedError with policy', () async {
      final h = make((_) =>
          errorResponse(403, 'POLICY_DENIED', {'policy': 'users.create'}));
      try {
        await h.s.auth.users.create(const CreateUserRequest(email: 'a@b.co'));
        fail('expected PolicyDeniedError');
      } on PolicyDeniedError catch (e) {
        expect(e, isA<PermissionError>());
        expect(e.status, 403);
        expect(e.code, 'PERMISSION_ERROR');
        expect(e.backendCode, AuthorizationErrorCodes.policyDenied);
        expect(e.policy, 'users.create');
      }
    });

    test('403 TRUSTED_KEY_REQUIRED → TrustedKeyRequiredError', () async {
      final h = make((_) => errorResponse(403, 'TRUSTED_KEY_REQUIRED'));
      await expectLater(
          h.s.notification.inbox.listAll(),
          throwsA(isA<TrustedKeyRequiredError>()
              .having(
                  (e) => e.backendCode, 'backendCode', 'TRUSTED_KEY_REQUIRED')
              .having((e) => e, 'is PermissionError', isA<PermissionError>())));
    });

    test('payment TRUSTED_KEY_REQUIRED keeps requiredPermission', () async {
      final h = make((_) => errorResponse(403, 'TRUSTED_KEY_REQUIRED',
          {'required_permission': 'payments:server'}));
      try {
        await h.s.payment.hpp.refund(transactionId: 't1', amount: 1);
        fail('expected TrustedKeyRequiredError');
      } on TrustedKeyRequiredError catch (e) {
        expect(e.requiredPermission, 'payments:server');
      }
    });

    for (final code in ['MISSING_ACCESS_TOKEN']) {
      test('401 $code → UserTokenRequiredError', () async {
        final h = make((_) => errorResponse(401, code));
        await expectLater(
            h.s.notification.inbox.list(),
            throwsA(isA<UserTokenRequiredError>()
                .having((e) => e, 'is AuthenticationError',
                    isA<AuthenticationError>())
                .having((e) => e.code, 'code', 'AUTHENTICATION_ERROR')
                .having((e) => e.backendCode, 'backendCode', code)));
      });
    }

    test('other 401/403 codes keep the base classes', () async {
      final a = make((_) => errorResponse(401, 'INVALID_ACCESS_TOKEN'));
      await expectLater(
          a.s.auth.me(),
          throwsA(isA<AuthenticationError>()
              .having((e) => e is UserTokenRequiredError, 'typed', isFalse)));
      final p = make((_) => errorResponse(403, 'FORBIDDEN_USER'));
      await expectLater(
          p.s.notification.inbox.list(userId: 'other'),
          throwsA(isA<PermissionError>()
              .having((e) => e is PolicyDeniedError, 'policy', isFalse)
              .having((e) => e.backendCode, 'backendCode',
                  AuthorizationErrorCodes.forbiddenUser)));
    });

    test('codes survive module wrapping', () async {
      final h = make((_) => errorResponse(400, 'USER_ID_REQUIRED'));
      await expectLater(
          h.s.notification.inbox.count(),
          throwsA(isA<NotificationError>().having(
              (e) => e.backendCode, 'backendCode', 'USER_ID_REQUIRED')));
      final u = make((_) => errorResponse(503, 'POLICY_UNAVAILABLE'));
      await expectLater(
          u.s.notification.inbox.count(),
          throwsA(isA<ServerError>().having(
              (e) => e.backendCode, 'backendCode', 'POLICY_UNAVAILABLE')));
      final r = make((_) => errorResponse(409, 'ROLE_SOURCE_IN_USE'));
      await expectLater(
          r.s.database.collections.delete('roles'),
          throwsA(isA<ConflictError>().having(
              (e) => e.backendCode, 'backendCode', 'ROLE_SOURCE_IN_USE')));
    });

    test('USER_TOKEN_REQUIRED (never sent by the backend) stays plain', () {
      expect(errorFromResponse(401, 'x', null, 'USER_TOKEN_REQUIRED'),
          isNot(isA<UserTokenRequiredError>()));
    });

    test('isAuthorizationPolicyError', () async {
      final u = make((_) => errorResponse(503, 'POLICY_UNAVAILABLE'));
      try {
        await u.s.auth.users.list();
        fail('expected ServerError');
      } on ServerError catch (e) {
        expect(isAuthorizationPolicyError(e), isTrue);
      }
      expect(isAuthorizationPolicyError(errorFromResponse(403, 'x')), isFalse);
      expect(
          isAuthorizationPolicyError(
              errorFromResponse(403, 'x', null, 'POLICY_DENIED')),
          isTrue);
      expect(
          isAuthorizationPolicyError(
              errorFromResponse(401, 'x', null, 'MISSING_ACCESS_TOKEN')),
          isTrue);
      final forbidden = errorFromResponse(403, 'x');
      attachErrorEnvelope(forbidden, {
        'error': {'code': 'FORBIDDEN_USER'}
      });
      expect(isAuthorizationPolicyError(forbidden), isFalse);
      expect(isAuthorizationPolicyError(StateError('x')), isFalse);
      expect(AuthorizationErrorCodes.all, hasLength(8));
    });

    test('errorFromResponse maps by status + backend code', () {
      expect(errorFromResponse(403, 'x', null, 'POLICY_DENIED'),
          isA<PolicyDeniedError>());
      expect(errorFromResponse(403, 'x', null, 'TRUSTED_KEY_REQUIRED'),
          isA<TrustedKeyRequiredError>());
      expect(errorFromResponse(401, 'x', null, 'MISSING_ACCESS_TOKEN'),
          isA<UserTokenRequiredError>());
      expect(errorFromResponse(400, 'x', null, 'POLICY_DENIED'),
          isA<ValidationError>());
      expect(errorFromResponse(403, 'x'), isA<PermissionError>());
      expect(AuthorizationErrorCodes.roleSourceNotProtected,
          'ROLE_SOURCE_NOT_PROTECTED');
    });
  });

  group('auth.users.create', () {
    test('POST /v1/users with the backend field names', () async {
      final h = make((_) => http.Response(
          jsonEncode({
            'success': true,
            'message': 'User created',
            'data': {'id': 'u1', 'email': 'a@b.co'}
          }),
          201,
          headers: {'content-type': 'application/json'}));
      final res = await h.s.auth.users.create(const CreateUserRequest(
          email: 'a@b.co',
          phone: '+252610000000',
          fullName: 'A B',
          password: 'pw-placeholder',
          metadata: {'plan': 'pro'}));
      final r = h.requests.single;
      expect(r.method, 'POST');
      expect(r.url.toString(), 'https://api.test/v1/users');
      expect(jsonDecode(r.body), {
        'email': 'a@b.co',
        'phone': '+252610000000',
        'full_name': 'A B',
        'password': 'pw-placeholder',
        'metadata': {'plan': 'pro'},
      });
      expect(res.data.id, 'u1');
    });

    test('neither email nor phone: ValidationError, no request', () async {
      final h = make();
      await expectLater(
          h.s.auth.users.create(const CreateUserRequest(fullName: 'x')),
          throwsA(isA<ValidationError>()));
      await expectLater(
          h.s.auth.users.create(const CreateUserRequest(email: '  ')),
          throwsA(isA<ValidationError>()));
      expect(h.requests, isEmpty);
    });

    test('email/phone trimmed, empty omitted', () {
      expect(const CreateUserRequest(email: ' a@b.co ', phone: '  ').toJson(),
          {'email': 'a@b.co'});
    });

    test('null fields are omitted', () {
      expect(const CreateUserRequest(phone: '+1').toJson(), {'phone': '+1'});
    });
  });

  group('auth.devices', () {
    test('list decodes devices', () async {
      final h = make((_) => http.Response(
          jsonEncode({
            'success': true,
            'data': [
              {
                'id': 'd1',
                'device_name': 'iPhone',
                'trusted': true,
                'is_current': true
              }
            ]
          }),
          200,
          headers: {'content-type': 'application/json'}));
      final res = await h.s.auth.devices.list();
      expect(h.requests.single.method, 'GET');
      expect(h.requests.single.url.path, '/v1/auth/devices');
      expect(res.data.single.id, 'd1');
      expect(res.data.single.trusted, isTrue);
      expect(res.data.single.isCurrent, isTrue);
    });

    test('trust / untrust', () async {
      final h = make();
      await h.s.auth.devices.trust('d/1');
      await h.s.auth.devices.untrust('d1');
      expect(h.requests[0].method, 'POST');
      expect(h.requests[0].url.path, '/v1/auth/devices/d%2F1/trust');
      expect(h.requests[1].method, 'DELETE');
      expect(h.requests[1].url.path, '/v1/auth/devices/d1/trust');
    });
  });

  group('inbox userId optional', () {
    test('bulk actions omit user_id when not given', () async {
      final h = make();
      await h.s.notification.inbox.readAll();
      await h.s.notification.inbox.archiveAll();
      await h.s.notification.inbox.deleteAll();
      await h.s.notification.inbox.readAll('u1');
      expect(h.requests.map((r) => r.method).toList(),
          ['PATCH', 'PATCH', 'DELETE', 'PATCH']);
      expect(h.requests.map((r) => r.url.path).toList(), [
        '/v1/notifications/inbox/read-all',
        '/v1/notifications/inbox/archive-all',
        '/v1/notifications/inbox/delete-all',
        '/v1/notifications/inbox/read-all',
      ]);
      for (final r in h.requests.take(3)) {
        expect(jsonDecode(r.body.isEmpty ? '{}' : r.body), isEmpty);
      }
      expect(jsonDecode(h.requests[3].body), {'user_id': 'u1'});
    });

    test('list without userId sends no user_id', () async {
      final h = make((_) => http.Response(
          jsonEncode({
            'success': true,
            'data': {'items': <Object>[], 'total': 0}
          }),
          200,
          headers: {'content-type': 'application/json'}));
      try {
        await h.s.notification.inbox.list();
      } on Object catch (_) {}
      expect(h.requests.single.url.queryParameters.containsKey('user_id'),
          isFalse);
    });
  });

  group('module wrappers pass authorization errors through', () {
    SupersoError err(int status, String code) {
      final e = errorFromResponse(status, 'm', null, code);
      attachErrorEnvelope(e, {
        'error': {'code': code}
      });
      return e;
    }

    final wrappers = <String, Future<Object?> Function(SupersoError)>{
      'notification': (e) => withNotificationErrors<Object?>(() => throw e),
      'ai': (e) => withAIErrors<Object?>(() => throw e),
      'storage': (e) => withStorageErrors<Object?>(() => throw e, uploadError),
      'payment': (e) => withPaymentErrors<Object?>(() => throw e),
      'media': (e) => withMediaErrors<Object?>(() => throw e),
    };
    wrappers.forEach((name, wrap) {
      test(name, () async {
        for (final e in [
          err(503, 'POLICY_UNAVAILABLE'),
          err(403, 'POLICY_DENIED'),
          err(403, 'TRUSTED_KEY_REQUIRED'),
          err(403, 'FORBIDDEN_USER'),
          err(401, 'MISSING_ACCESS_TOKEN'),
        ]) {
          await expectLater(wrap(e), throwsA(same(e)), reason: e.backendCode);
        }
        await expectLater(
            wrap(err(503, 'POLICY_UNAVAILABLE')), throwsA(isA<ServerError>()));
      });
    });
  });
}
