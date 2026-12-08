// 0.5.4 payment additions (backend ARCH-07), mirrors supersosdk/tests/payment-054.test.ts.

import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

({Superso s, List<http.Request> requests}) make(
    [http.Response Function(http.Request)? respond]) {
  const base = 'https://api.test/v1';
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
                'data': {
                  'id': 'x',
                  'status': 'approved',
                  'idempotent_replay': true
                }
              }),
              200,
              headers: {'content-type': 'application/json'}))(r);
    })),
  );
  return (s: s, requests: requests);
}

Map<String, dynamic> body(http.Request r) =>
    jsonDecode(r.body) as Map<String, dynamic>;

void main() {
  const order = PaymentOrderRef(collection: 'orders', docId: 'o/1');

  test('order reference is sent as {collection, doc_id} without an amount',
      () async {
    final m = make();
    await m.s.payment.purchase(accountNo: '1', referenceId: 'r1', order: order);
    await m.s.payment
        .preauthorize(accountNo: '1', referenceId: 'r2', order: order);
    await m.s.payment.hpp
        .purchase(accountNo: '1', referenceId: 'r3', order: order);
    await m.s.payment.stripe.createPaymentIntent(orderId: 'o4', order: order);
    for (final r in m.requests) {
      expect(body(r)['order'], {'collection': 'orders', 'doc_id': 'o/1'});
      expect(body(r).containsKey('amount'), isFalse);
      expect(body(r).containsKey('amount_minor'), isFalse);
    }
  });

  test('amount still required without an order; incomplete order rejected',
      () async {
    final m = make();
    expect(() => m.s.payment.purchase(accountNo: '1', referenceId: 'r1'),
        throwsA(isA<ValidationError>()));
    expect(
        () => m.s.payment.purchase(
            accountNo: '1',
            referenceId: 'r1',
            order: const PaymentOrderRef(collection: '', docId: 'x')),
        throwsA(isA<ValidationError>()));
    expect(() => m.s.payment.stripe.createPaymentIntent(orderId: 'o1'),
        throwsA(isA<ValidationError>()));
    expect(m.requests, isEmpty);
  });

  test('Idempotency-Key forwarded; Stripe refunds always carry a fresh one',
      () async {
    final m = make();
    await m.s.payment.hpp
        .refund(transactionId: 't1', amount: 1, idempotencyKey: 'k-1');
    await m.s.payment.stripe
        .createRefund(stripePaymentIntentId: 'pi_1', orderId: 'o1');
    await m.s.payment.stripe
        .createRefund(stripePaymentIntentId: 'pi_1', orderId: 'o1');
    await m.s.payment.purchase(accountNo: '1', amount: 1, referenceId: 'r1');
    expect(m.requests[0].headers['Idempotency-Key'], 'k-1');
    final a = m.requests[1].headers['Idempotency-Key'];
    final b = m.requests[2].headers['Idempotency-Key'];
    expect(a, isNotNull);
    expect(b, isNotNull);
    expect(a, isNot(b));
    expect(m.requests[3].headers.containsKey('Idempotency-Key'), isFalse);
  });

  test('idempotent replay flag is decoded', () async {
    final m = make();
    final r = await m.s.payment
        .purchase(accountNo: '1', amount: 1, referenceId: 'r1');
    expect(r.data.idempotentReplay, isTrue);
  });

  test('backend payment error codes are readable through backendCode',
      () async {
    for (final (status, code) in [
      (403, PaymentErrorCodes.trustedKeyRequired),
      (409, PaymentErrorCodes.inProgress),
      (422, PaymentErrorCodes.refundExceedsOriginal),
      (422, PaymentErrorCodes.orderNotPayable),
      (429, PaymentErrorCodes.rateLimited),
    ]) {
      final m = make((_) => http.Response(
          jsonEncode({
            'success': false,
            'error': {'code': code, 'message': 'x'}
          }),
          status,
          headers: {'content-type': 'application/json'}));
      await expectLater(
          m.s.payment.hpp.refund(transactionId: 't1', amount: 1),
          throwsA(isA<SupersoError>()
              .having((e) => e.backendCode, 'backendCode', code)));
    }
  });
}
