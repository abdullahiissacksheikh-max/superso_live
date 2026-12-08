import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

import '../lib/payments.dart';

const _base = 'https://superso.example.invalid/v1';
const _wallet = 'fixture-wallet';
const _reference = 'order&one';
const _transactionId = 'wallet/one';
const _stripeId = 'pi_one/two';
const _customerId = 'cus_one/two';
const _stripePath = '/stripe/payment-intents/pi_one%2Ftwo';
const _walletBody = <String, dynamic>{
  'account_no': _wallet,
  'amount': 2.5,
  'reference_id': _reference,
};
const _approved = <String, dynamic>{
  'status': 'approved',
  'transaction_id': _transactionId,
  'reference_id': _reference,
  'phone': _wallet,
  'provider_response_code': 'fixture-code',
};
const _pending = <String, dynamic>{'status': 'pending'};
const _success = 'https://app.example.invalid/success';
const _failure = 'https://app.example.invalid/failure';

typedef _Call = ({
  String method,
  String path,
  Object? body,
  Object? data,
  int status,
  bool success,
  String? idempotencyKey,
});

// idempotencyKey: null = header absent, '*' = SDK-generated key.
_Call _call(String method, String path,
        {Object? body,
        Object? data,
        int status = 200,
        bool success = true,
        String? idempotencyKey}) =>
    (
      method: method,
      path: path,
      body: body,
      data: data,
      status: status,
      success: success,
      idempotencyKey: idempotencyKey
    );

Superso _fixture(List<_Call> calls) {
  var index = 0;
  final transport = MockClient((request) async {
    final expected = calls[index++];
    expect(request.method, expected.method);
    expect(request.url.toString(), '$_base${expected.path}');
    expect(request.headers['x-api-key'], 'fixture-key');
    expect(request.headers['authorization'], 'Bearer fixture-token');
    expect(request.headers['content-type'], 'application/json');
    if (expected.idempotencyKey == '*') {
      expect(request.headers['idempotency-key'], matches(r'^[0-9a-f]{32}$'));
    } else {
      expect(request.headers['idempotency-key'], expected.idempotencyKey);
    }
    expect(
        request.body.isEmpty ? null : jsonDecode(request.body), expected.body);
    return http.Response(
      jsonEncode(expected.status < 400
          ? {
              'success': expected.success,
              'message': expected.success ? '' : 'Payment operation rejected',
              'data': expected.data,
            }
          : expected.data),
      expected.status,
      headers: {'content-type': 'application/json'},
    );
  });
  final sdk = Superso(
    baseUrl: _base,
    httpClient: SupersoHttpClient(
      SupersoConfig(
        baseUrl: _base,
        apiKey: 'fixture-key',
        accessToken: 'fixture-token',
        retryPolicy: RetryPolicy.none,
      ),
      httpClient: transport,
    ),
  );
  addTearDown(() async {
    await sdk.dispose();
    transport.close();
    expect(index, calls.length);
  });
  return sdk;
}

void main() {
  test('gateway and wallet operations cover all ten relative routes', () async {
    final sdk = _fixture([
      _call('GET', '/payment/gateway?gateway=waafipay',
          data: {'gateway': 'waafipay', 'active': true}),
      _call('GET', '/payment/gateway?gateway=stripe',
          data: {'gateway': 'stripe', 'is_active': true}),
      _call('POST', '/payment/purchase', body: _walletBody, data: _approved),
      _call('POST', '/payment/preauthorize',
          body: _walletBody, data: _approved),
      _call('POST', '/payment/commit',
          body: {'transaction_id': _transactionId}, data: _approved),
      _call('POST', '/payment/cancel',
          body: {'transaction_id': 'wallet/two'}, data: _approved),
      _call('POST', '/payment/reversal',
          body: {'transaction_id': _transactionId}, data: _approved),
      _call('POST', '/payment/hpp/purchase', body: {
        ..._walletBody,
        'success_callback_url': _success,
        'failure_callback_url': _failure,
      }, data: {
        ..._pending,
        'hpp_url': 'https://hpp.example.invalid/session'
      }),
      _call('POST', '/payment/refund',
          body: {'transaction_id': _transactionId, 'amount': 1.25},
          data: _approved),
      _call('GET', '/payment/status?reference_id=order%26one', data: _approved),
      _call('GET', '/payment/transaction/wallet%2Fone', data: {
        'transaction_id': _transactionId,
        'project_id': 'fixture-project',
        'operation': 'purchase',
      }),
    ]);
    expect(
        (await discoverPaymentGateway(sdk, PaymentGatewayName.waafipay))
            .data
            .isActive,
        isTrue);
    expect(
        (await discoverPaymentGateway(sdk, PaymentGatewayName.stripe))
            .data
            .gateway,
        'stripe');
    final charged = await chargeWallet(sdk,
        accountNo: _wallet, amount: 2.5, referenceId: _reference);
    expect(charged.data.isApproved, isTrue);
    expect(charged.data.accountNo, _wallet);
    expect(charged.data.providerResponseCode, 'fixture-code');
    final hold = await reserveWalletFunds(sdk,
        accountNo: _wallet, amount: 2.5, referenceId: _reference);
    await finishWalletHold(sdk, hold.data.transactionId!, capture: true);
    await finishWalletHold(sdk, 'wallet/two', capture: false);
    await reverseWalletCharge(sdk, _transactionId);
    final hosted = await startHostedPayment(
      sdk,
      accountNo: _wallet,
      amount: 2.5,
      referenceId: _reference,
      successUrl: _success,
      failureUrl: _failure,
    );
    expect(hosted.redirect?.host, 'hpp.example.invalid');
    await refundHostedPayment(sdk, _transactionId, amount: 1.25);
    final inspected = await inspectWalletPayment(sdk, _reference);
    expect(inspected.transaction?.projectId, 'fixture-project');
  });

  test(
      'all nine Stripe routes serialize named arguments and decode typed results',
      () async {
    const intent = <String, dynamic>{
      'stripe_payment_intent_id': _stripeId,
      'client_secret': 'fixture-intent',
      'amount_minor': 500,
      'status': 'requires_capture',
    };
    const customer = <String, dynamic>{'stripe_customer_id': _customerId};
    final sdk = _fixture([
      _call('POST', '/stripe/payment-intents',
          body: {
            'amount_minor': 500,
            'order_id': 'order-1',
            'capture_method': 'manual',
          },
          data: intent),
      _call('GET', _stripePath, data: intent),
      _call('POST', '$_stripePath/capture',
          body: {'amount_to_capture': 400},
          data: {...intent, 'status': 'succeeded'}),
      _call('POST', '$_stripePath/cancel',
          data: {...intent, 'status': 'canceled'}),
      _call('POST', '/stripe/customers',
          body: {
            'email': 'customer@example.invalid',
            'internal_user_id': 'user-1',
          },
          data: customer),
      _call('GET', '/stripe/customers/cus_one%2Ftwo', data: customer),
      _call('POST', '/stripe/setup-intents', body: {
        'stripe_customer_id': _customerId,
        'usage': 'off_session',
      }, data: {
        'stripe_setup_intent_id': 'seti_1',
        'client_secret': 'fixture-setup'
      }),
      _call('POST', '/stripe/checkout-sessions', body: {
        'mode': 'subscription',
        'line_items': [
          {'price_id': 'price_1', 'quantity': 1}
        ],
        'success_url': _success,
        'cancel_url': _failure,
        'customer_id': _customerId,
      }, data: {
        'stripe_session_id': 'cs_1',
        'checkout_url': 'https://checkout.example.invalid/session',
      }),
      _call('POST', '/stripe/refund',
          body: {
            'stripe_payment_intent_id': _stripeId,
            'order_id': 'order-1',
            'amount_minor': 100,
            'reason': 'customer_request',
          },
          data: {'stripe_refund_id': 're_1', 'amount': 100},
          idempotencyKey: '*'),
    ]);
    final payment =
        await prepareStripeIntent(sdk, amountMinor: 500, orderId: 'order-1');
    expect(payment.id, _stripeId);
    expect(payment.clientSecret, 'fixture-intent');
    expect((await readStripeIntent(sdk, _stripeId)).status,
        StripePaymentIntentStatus.requiresCapture);
    expect(
        (await captureStripeIntent(sdk, _stripeId, amountToCapture: 400))
            .status,
        StripePaymentIntentStatus.succeeded);
    expect((await cancelStripeIntent(sdk, _stripeId)).status,
        StripePaymentIntentStatus.canceled);
    final saved = await createStripeCustomer(sdk,
        email: 'customer@example.invalid', userId: 'user-1');
    expect((await readStripeCustomer(sdk, saved.id)).id, _customerId);
    expect((await prepareStripeCardSetup(sdk, _customerId)).id, 'seti_1');
    final checkout = await prepareStripeCheckout(
      sdk,
      priceId: 'price_1',
      successUrl: _success,
      cancelUrl: _failure,
      customerId: _customerId,
    );
    expect(checkout.url, 'https://checkout.example.invalid/session');
    final refund = await refundStripeIntent(sdk,
        stripeId: _stripeId, orderId: 'order-1', amountMinor: 100);
    expect(refund.id, 're_1');
    expect(refund.amountMinor, 100);
  });

  test('wallet pollers distinguish terminal declines from deadline exhaustion',
      () async {
    const path = '/payment/status?reference_id=order%26one';
    final sdk = _fixture([
      _call('GET', path, data: {'status': 'unrecognized'}),
      _call('GET', path, data: _approved),
      _call('GET', path, data: _pending),
      _call('GET', path, data: {'status': 'declined'}),
    ]);
    final waited =
        await waitForWalletOutcome(sdk, _reference, interval: Duration.zero);
    expect(waited.isApproved, isTrue);
    final stream =
        await watchWalletOutcome(sdk, _reference, interval: Duration.zero)
            .toList();
    expect(stream.map((item) => item.status),
        [PaymentStatus.pending, PaymentStatus.declined]);
    await expectLater(
      waitForWalletOutcome(sdk, _reference, timeout: Duration.zero),
      throwsA(isA<PaymentError>()
          .having((err) => err.code, 'code', 'PAYMENT_POLL_TIMEOUT')),
    );
    expect(
        await watchWalletOutcome(sdk, _reference, timeout: Duration.zero)
            .toList(),
        isEmpty);
  });

  test('HTTP 200 failure cannot produce a hosted redirect or Checkout model',
      () async {
    final sdk = _fixture([
      _call('POST', '/payment/hpp/purchase', success: false, body: {
        ..._walletBody,
        'success_callback_url': _success,
        'failure_callback_url': _failure,
      }, data: {
        'hpp_url': 'https://hpp.example.invalid/rejected'
      }),
      _call('POST', '/stripe/checkout-sessions', success: false, body: {
        'mode': 'subscription',
        'line_items': [
          {'price_id': 'price_1', 'quantity': 1}
        ],
        'success_url': _success,
        'cancel_url': _failure,
        'customer_id': _customerId,
      }, data: {
        'id': 'cs_rejected',
        'url': 'https://checkout.example.invalid/rejected'
      }),
    ]);
    final failedEnvelope = throwsA(
      isA<PaymentError>()
          .having((err) => err.code, 'code', 'PAYMENT_RESPONSE_FAILED')
          .having(
              (err) => err.message, 'message', 'Payment operation rejected'),
    );
    await expectLater(
      startHostedPayment(
        sdk,
        accountNo: _wallet,
        amount: 2.5,
        referenceId: _reference,
        successUrl: _success,
        failureUrl: _failure,
      ),
      failedEnvelope,
    );
    await expectLater(
      prepareStripeCheckout(
        sdk,
        priceId: 'price_1',
        successUrl: _success,
        cancelUrl: _failure,
        customerId: _customerId,
      ),
      failedEnvelope,
    );
  });

  test('shared HTTP failures and local validation stay distinct', () async {
    final sdk = _fixture([
      _call('GET', '/payment/gateway',
          status: 422, data: {'message': 'No gateway'}),
      _call('POST', '/payment/purchase',
          body: _walletBody, status: 402, data: {'message': 'Declined'}),
      _call('GET', '/payment/gateway',
          status: 401, data: {'message': 'Unauthorized'}),
    ]);
    expect(() => sdk.payment.status(), throwsA(isA<ValidationError>()));
    expect(
      () => sdk.payment.purchase(accountNo: _wallet, amount: 0),
      throwsA(isA<ValidationError>()),
    );
    await expectLater(
        sdk.payment.gateway.get(), throwsA(isA<GatewayNotConfiguredError>()));
    await expectLater(
      chargeWallet(sdk,
          accountNo: _wallet, amount: 2.5, referenceId: _reference),
      throwsA(allOf(isA<PaymentError>(), isNot(isA<PaymentDeclinedError>()))),
    );
    await expectLater(
        sdk.payment.gateway.get(), throwsA(isA<AuthenticationError>()));
  });

  test('0.5.4 order amounts, idempotency keys and payment backend codes',
      () async {
    Map<String, dynamic> envelope(String code) => {
          'success': false,
          'error': {'code': code, 'message': code},
        };
    const order = PaymentOrderRef(collection: 'orders', docId: 'order/1');
    final sdk = _fixture([
      _call('POST', '/payment/purchase', body: {
        'account_no': _wallet,
        'order': {'collection': 'orders', 'doc_id': 'order/1'},
        'reference_id': 'order/1',
      }, data: {
        ..._approved,
        'idempotent_replay': true
      }),
      _call('POST', '/payment/refund',
          body: {'transaction_id': _transactionId, 'amount': 1.0},
          data: _approved,
          idempotencyKey: 'refund-key-1'),
      _call('POST', '/stripe/refund',
          body: {
            'stripe_payment_intent_id': _stripeId,
            'order_id': 'order-1',
            'reason': 'customer_request',
          },
          data: {'stripe_refund_id': 're_2'},
          idempotencyKey: 'stripe-refund-1'),
      _call('POST', '/payment/refund',
          body: {'transaction_id': _transactionId},
          status: 403,
          data: envelope('TRUSTED_KEY_REQUIRED'),
          idempotencyKey: 'refund-key-2'),
      _call('POST', '/payment/purchase',
          body: {
            'account_no': _wallet,
            'order': {'collection': 'orders', 'doc_id': 'order/1'},
            'reference_id': 'order/1',
          },
          status: 422,
          data: envelope('ORDER_NOT_PAYABLE')),
    ]);
    final paid = await payOrderInApp(sdk, accountNo: _wallet, order: order);
    expect(paid.replayed, isTrue);
    await refundOnServer(sdk, _transactionId,
        amount: 1.0, idempotencyKey: 'refund-key-1');
    expect(
        (await refundStripeIntent(sdk,
                stripeId: _stripeId,
                orderId: 'order-1',
                idempotencyKey: 'stripe-refund-1'))
            .id,
        're_2');
    await expectLater(
      refundOnServer(sdk, _transactionId, idempotencyKey: 'refund-key-2'),
      throwsA(predicate<Object>((e) =>
          e is TrustedKeyRequiredError &&
          isAuthorizationPolicyError(e) &&
          e.status == 403 &&
          e.backendCode == PaymentErrorCodes.trustedKeyRequired &&
          describePaymentFailure(e) ==
              'server-only operation: call it from your trusted server')),
    );
    await expectLater(
      payOrderInApp(sdk, accountNo: _wallet, order: order),
      throwsA(isA<PaymentError>()
          .having((e) => e, 'type', isNot(isA<GatewayNotConfiguredError>()))
          .having((e) => e.backendCode, 'backendCode',
              PaymentErrorCodes.orderNotPayable)),
    );
    expect(
      () => sdk.payment.purchase(
          accountNo: _wallet,
          order: const PaymentOrderRef(collection: 'orders', docId: ''),
          referenceId: 'r'),
      throwsA(isA<ValidationError>()),
    );
    expect(
      () => sdk.payment.stripe.createPaymentIntent(orderId: 'order-1'),
      throwsA(isA<ValidationError>()),
    );
  });
}
