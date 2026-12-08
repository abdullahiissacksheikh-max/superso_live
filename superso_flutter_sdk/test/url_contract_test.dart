// Canonical URL contract (ARCH-05; strict in 0.6.0), mirrors supersosdk/tests/url-contract.test.ts.

import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

({Superso s, List<http.Request> requests}) make(String base,
    [http.Response Function(http.Request)? respond]) {
  final requests = <http.Request>[];
  final config = SupersoConfig(
      baseUrl: base, apiKey: 'sp_test_key', retryPolicy: RetryPolicy.none);
  final s = Superso(
    baseUrl: base,
    httpClient: SupersoHttpClient(config, httpClient: MockClient((r) async {
      requests.add(r);
      return (respond ??
          (_) => http.Response(
              jsonEncode({
                'success': true,
                'message': '',
                'data': {'id': 'x', 'status': 'approved', 'gateway': 'waafipay'}
              }),
              200,
              headers: {'content-type': 'application/json'}))(r);
    })),
  );
  return (s: s, requests: requests);
}

void main() {
  final calls = <(String, Future<Object?> Function(Superso), String, String)>[
    (
      'gateway.get',
      (s) => s.payment.gateway.get(),
      'GET',
      '/v1/payment/gateway'
    ),
    (
      'purchase',
      (s) => s.payment.purchase(accountNo: '1', amount: 1, referenceId: 'r1'),
      'POST',
      '/v1/payment/purchase'
    ),
    (
      'reversal',
      (s) => s.payment.reversal(transactionId: 't1'),
      'POST',
      '/v1/payment/reversal'
    ),
    (
      'preauthorize',
      (s) =>
          s.payment.preauthorize(accountNo: '1', amount: 1, referenceId: 'r1'),
      'POST',
      '/v1/payment/preauthorize'
    ),
    (
      'commit',
      (s) => s.payment.commit(transactionId: 't1'),
      'POST',
      '/v1/payment/commit'
    ),
    (
      'cancel',
      (s) => s.payment.cancel(transactionId: 't1'),
      'POST',
      '/v1/payment/cancel'
    ),
    (
      'status',
      (s) => s.payment.status(referenceId: 'r1'),
      'GET',
      '/v1/payment/status'
    ),
    (
      'transaction',
      (s) => s.payment.transaction('t/1'),
      'GET',
      '/v1/payment/transaction/t%2F1'
    ),
    (
      'hpp.purchase',
      (s) =>
          s.payment.hpp.purchase(accountNo: '1', amount: 1, referenceId: 'r1'),
      'POST',
      '/v1/payment/hpp/purchase'
    ),
    (
      'hpp.refund',
      (s) => s.payment.hpp.refund(transactionId: 't1'),
      'POST',
      '/v1/payment/refund'
    ),
    (
      'stripe.createPaymentIntent',
      (s) => s.payment.stripe.createPaymentIntent(
          amountMinor: 100, currency: 'usd', orderId: 'o1'),
      'POST',
      '/v1/stripe/payment-intents'
    ),
    (
      'stripe.getPaymentIntent',
      (s) => s.payment.stripe.getPaymentIntent('pi_1'),
      'GET',
      '/v1/stripe/payment-intents/pi_1'
    ),
    (
      'stripe.capturePaymentIntent',
      (s) => s.payment.stripe.capturePaymentIntent('pi_1'),
      'POST',
      '/v1/stripe/payment-intents/pi_1/capture'
    ),
    (
      'stripe.cancelPaymentIntent',
      (s) => s.payment.stripe.cancelPaymentIntent('pi_1'),
      'POST',
      '/v1/stripe/payment-intents/pi_1/cancel'
    ),
    (
      'stripe.createCustomer',
      (s) => s.payment.stripe.createCustomer(email: 'a@b.c'),
      'POST',
      '/v1/stripe/customers'
    ),
    (
      'stripe.getCustomer',
      (s) => s.payment.stripe.getCustomer('cus_1'),
      'GET',
      '/v1/stripe/customers/cus_1'
    ),
    (
      'stripe.createSetupIntent',
      (s) => s.payment.stripe.createSetupIntent(stripeCustomerId: 'cus_1'),
      'POST',
      '/v1/stripe/setup-intents'
    ),
    (
      'stripe.createCheckoutSession',
      (s) => s.payment.stripe.createCheckoutSession(
          mode: StripeCheckoutMode.payment,
          lineItems: const [LineItemInput(priceId: 'p', quantity: 1)],
          successUrl: 'https://x/s',
          cancelUrl: 'https://x/c'),
      'POST',
      '/v1/stripe/checkout-sessions'
    ),
    (
      'stripe.createRefund',
      (s) => s.payment.stripe
          .createRefund(stripePaymentIntentId: 'pi_1', orderId: 'o1'),
      'POST',
      '/v1/stripe/refund'
    ),
  ];

  for (final base in [
    'https://api.test/v1',
    'https://api.test/v1/',
    'https://api.test/v1//'
  ]) {
    test('payment and Stripe use exactly one /v1 ($base)', () async {
      for (final (name, call, method, path) in calls) {
        final h = make(base);
        try {
          await call(h.s);
        } on Object catch (_) {/* decoding of the fake body is irrelevant */}
        expect(h.requests, hasLength(1), reason: name);
        expect(h.requests.single.method, method, reason: name);
        expect(h.requests.single.url.path, path, reason: name);
      }
    });
  }

  test('0.6.0: unversioned base throws ConfigurationError', () {
    for (final bad in [
      'https://legacy.test',
      'https://legacy.test/',
      'http://localhost:8081',
      '/api'
    ]) {
      expect(() => Superso(baseUrl: bad, apiKey: 'k'),
          throwsA(isA<ConfigurationError>()),
          reason: bad);
      expect(() => SupersoConfig(baseUrl: bad), throwsA(isA<ValidationError>()),
          reason: bad);
    }
  });

  test('0.6.0: allowUnversionedBaseUrl uses the base as given (no /v1 added)',
      () async {
    final requests = <http.Request>[];
    final config = SupersoConfig(
        baseUrl: 'https://proxy.test/superso',
        apiKey: 'k',
        retryPolicy: RetryPolicy.none,
        allowUnversionedBaseUrl: true);
    final s = Superso(
      baseUrl: 'ignored',
      httpClient: SupersoHttpClient(config, httpClient: MockClient((r) async {
        requests.add(r);
        return http.Response('{"success":true,"data":{}}', 200,
            headers: {'content-type': 'application/json'});
      })),
    );
    try {
      await s.payment.gateway.get();
    } on Object catch (_) {}
    try {
      await s.auth.me();
    } on Object catch (_) {}
    expect(requests.map((r) => r.url.path).toList(),
        ['/superso/payment/gateway', '/superso/auth/me']);
    expect(config.isVersioned, isFalse);
    expect(
        () => Superso(
            baseUrl: 'https://proxy.test/superso',
            allowUnversionedBaseUrl: true),
        returnsNormally);
  });

  test('base URL validation', () {
    for (final bad in [
      '',
      '   ',
      'api.test/v1',
      'ftp://x/v1',
      'https://h/v1?x=1',
      'https://h/v1#f',
      'https://u:p@h/v1',
      'https://h/v1/v1',
      'https://h/a//v1',
      'https://h/../v1'
    ]) {
      expect(() => Superso(baseUrl: bad, apiKey: 'k'),
          throwsA(isA<ConfigurationError>()),
          reason: bad);
    }
    for (final good in [
      'https://api.superso.live/v1',
      'http://localhost:8081/v1',
      '/api/v1'
    ]) {
      expect(() => Superso(baseUrl: good, apiKey: 'k'), returnsNormally,
          reason: good);
    }
  });

  test('ids are encoded; "." and ".." rejected', () async {
    final h = make('https://api.test/v1');
    try {
      await h.s.auth.users.get('../auth/me');
    } on Object catch (_) {}
    expect(h.requests.single.url.path, '/v1/users/..%2Fauth%2Fme');
    expect(() => h.s.auth.users.get('..'), throwsA(isA<ValidationError>()));
  });

  test('invalid ids fail as a Future, not synchronously', () async {
    final h = make('https://api.test/v1');
    late Future<Object?> f1, f2, f3;
    expect(() {
      f1 = h.s.database.documents.get('notes', '..');
      f2 = h.s.notification.inbox.click('');
      f3 = h.s.database.documents.delete('notes', '.');
    }, returnsNormally);
    await expectLater(f1, throwsA(isA<SupersoError>()));
    await expectLater(f2, throwsA(isA<SupersoError>()));
    await expectLater(f3, throwsA(isA<SupersoError>()));
    expect(h.requests, isEmpty);
  });

  test('inbox click is POST', () async {
    final h = make('https://api.test/v1');
    try {
      await h.s.notification.inbox.click('n1');
    } on Object catch (_) {}
    expect(h.requests.single.method, 'POST');
    expect(h.requests.single.url.path, '/v1/notifications/inbox/n1/click');
  });

  test('payment reference validated client-side', () {
    final h = make('https://api.test/v1');
    expect(() => h.s.payment.purchase(accountNo: '1', amount: 1),
        throwsA(isA<ValidationError>()));
    expect(() => h.s.payment.preauthorize(accountNo: '1', amount: 1),
        throwsA(isA<ValidationError>()));
    expect(h.requests, isEmpty);
  });

  test('backend error code and required permission are exposed', () async {
    final h = make(
        'https://api.test/v1',
        (_) => http.Response(
            jsonEncode({
              'success': false,
              'error': {
                'code': 'INSUFFICIENT_PERMISSIONS',
                'message': 'API key does not have the required permission',
                'details': {'required_permission': 'users:admin'}
              }
            }),
            403,
            headers: {'content-type': 'application/json'}));
    try {
      await h.s.auth.users.list();
      fail('expected PermissionError');
    } on PermissionError catch (e) {
      expect(e.code, 'PERMISSION_ERROR');
      expect(e.backendCode, 'INSUFFICIENT_PERMISSIONS');
      expect(e.requiredPermission, 'users:admin');
    }
  });
}
