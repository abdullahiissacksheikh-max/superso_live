import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

T _paymentData<T>(ApiResponse<T> response) {
  if (!response.success) {
    throw PaymentError(
      response.message.isEmpty
          ? 'The payment operation failed.'
          : response.message,
      code: 'PAYMENT_RESPONSE_FAILED',
    );
  }
  return response.data;
}

// Security split (0.5.4, extended in 0.6.0): an app (ordinary project key +
// signed-in user token) sees only that user's transactions and may START
// payments. Refunds, reversals, commit, cancel and Stripe capture/cancel/refund
// need a trusted server or `payments:server` key on your server, or a
// signed-in user allowed by the project's `payments.merchant` policy
// (otherwise TrustedKeyRequiredError, 403 TRUSTED_KEY_REQUIRED). Never embed a
// server key in a Flutter app.

/// App side (0.5.4): charge the trusted price stored in a write-protected order
/// document. The server reads the amount from [order]; the app sends none.
/// `referenceId` de-duplicates retries (`idempotentReplay` on a stored result).
Future<({PaymentResult payment, bool replayed})> payOrderInApp(
  Superso appSdk, {
  required String accountNo,
  required PaymentOrderRef order,
}) async {
  final result = _paymentData(await appSdk.payment.purchase(
    accountNo: accountNo,
    order: order,
    referenceId: order.docId,
  ));
  return (payment: result, replayed: result.idempotentReplay);
}

/// Trusted server: [serverSdk] uses a trusted server or `payments:server` key. Reuse the
/// same [idempotencyKey] to retry one refund after an ambiguous failure.
Future<ApiResponse<PaymentResult>> refundOnServer(
  Superso serverSdk,
  String transactionId, {
  double? amount,
  required String idempotencyKey,
}) =>
    serverSdk.payment.hpp.refund(
      transactionId: transactionId,
      amount: amount,
      idempotencyKey: idempotencyKey,
    );

/// Maps payment backend codes (0.5.4) to application actions.
String describePaymentFailure(Object error) {
  if (error is! SupersoError) return 'unexpected';
  switch (error.backendCode) {
    case PaymentErrorCodes.trustedKeyRequired:
      return 'server-only operation: call it from your trusted server';
    case PaymentErrorCodes.orderNotPayable:
      return 'order missing, paid, not yours, or not write-protected';
    case PaymentErrorCodes.idempotencyKeyReused:
      return 'reference already used for a different payment';
    case PaymentErrorCodes.inProgress:
      return 'still processing: retry later with the same reference/key';
    case PaymentErrorCodes.paymentNotRecorded:
      return 'not recorded and provider not called: safe to retry';
    case PaymentErrorCodes.refundExceedsOriginal:
      return 'refund larger than what remains';
    default:
      return error.backendCode ?? error.code ?? 'unknown';
  }
}

Future<ApiResponse<PaymentGateway>> discoverPaymentGateway(
  Superso sdk,
  PaymentGatewayName gateway,
) =>
    sdk.payment.gateway.get(gateway: gateway);

Future<ApiResponse<PaymentResult>> chargeWallet(
  Superso sdk, {
  required String accountNo,
  required double amount,
  required String referenceId,
}) =>
    sdk.payment.purchase(
      accountNo: accountNo,
      amount: amount,
      referenceId: referenceId,
    );

Future<ApiResponse<PaymentResult>> reserveWalletFunds(
  Superso sdk, {
  required String accountNo,
  required double amount,
  required String referenceId,
}) =>
    sdk.payment.preauthorize(
      accountNo: accountNo,
      amount: amount,
      referenceId: referenceId,
    );

/// Trusted server only (`payments:server`).
Future<ApiResponse<PaymentResult>> finishWalletHold(
  Superso sdk,
  String transactionId, {
  required bool capture,
}) =>
    capture
        ? sdk.payment.commit(transactionId: transactionId)
        : sdk.payment.cancel(transactionId: transactionId);

/// Trusted server only (`payments:server`).
Future<ApiResponse<PaymentResult>> reverseWalletCharge(
  Superso sdk,
  String transactionId,
) =>
    sdk.payment.reversal(transactionId: transactionId);

Future<({PaymentResult payment, Uri? redirect})> startHostedPayment(
  Superso sdk, {
  required String accountNo,
  required double amount,
  required String referenceId,
  required String successUrl,
  required String failureUrl,
}) async {
  final response = await sdk.payment.hpp.purchase(
    accountNo: accountNo,
    amount: amount,
    referenceId: referenceId,
    successCallbackUrl: successUrl,
    failureCallbackUrl: failureUrl,
  );
  final result = _paymentData(response);
  final url = result.hppUrl ?? result.directPaymentLink;
  return (payment: result, redirect: url == null ? null : Uri.tryParse(url));
}

/// Trusted server only (`payments:server`).
Future<ApiResponse<PaymentResult>> refundHostedPayment(
  Superso sdk,
  String transactionId, {
  double? amount,
}) =>
    sdk.payment.hpp.refund(transactionId: transactionId, amount: amount);

Future<({PaymentResult outcome, PaymentTransaction? transaction})>
    inspectWalletPayment(
  Superso sdk,
  String referenceId,
) async {
  final status = _paymentData(
    await sdk.payment.status(referenceId: referenceId),
  );
  final id = status.transactionId;
  final transaction =
      id == null ? null : _paymentData(await sdk.payment.transaction(id));
  return (outcome: status, transaction: transaction);
}

Future<PaymentResult> waitForWalletOutcome(
  Superso sdk,
  String referenceId, {
  Duration interval = const Duration(seconds: 3),
  Duration timeout = const Duration(minutes: 5),
}) =>
    sdk.payment.waitForCompletion(
      referenceId: referenceId,
      interval: interval,
      timeout: timeout,
    );

Stream<PaymentResult> watchWalletOutcome(
  Superso sdk,
  String referenceId, {
  Duration interval = const Duration(seconds: 3),
  Duration timeout = const Duration(minutes: 5),
}) =>
    sdk.payment.watch(
      referenceId: referenceId,
      interval: interval,
      timeout: timeout,
    );

Future<StripePaymentIntent> prepareStripeIntent(
  Superso sdk, {
  required int amountMinor,
  required String orderId,
}) async {
  final response = await sdk.payment.stripe.createPaymentIntent(
    amountMinor: amountMinor,
    orderId: orderId,
    captureMethod: StripeCaptureMethod.manual,
  );
  return _paymentData(response);
}

Future<StripePaymentIntent> readStripeIntent(
        Superso sdk, String stripeId) async =>
    _paymentData(await sdk.payment.stripe.getPaymentIntent(stripeId));

/// Trusted server only (`payments:server`).
Future<StripePaymentIntent> captureStripeIntent(
  Superso sdk,
  String stripeId, {
  int? amountToCapture,
}) async =>
    _paymentData(await sdk.payment.stripe.capturePaymentIntent(
      stripeId,
      amountToCapture: amountToCapture,
    ));

/// Trusted server only (`payments:server`).
Future<StripePaymentIntent> cancelStripeIntent(
        Superso sdk, String stripeId) async =>
    _paymentData(await sdk.payment.stripe.cancelPaymentIntent(stripeId));

Future<StripeCustomer> createStripeCustomer(
  Superso sdk, {
  required String email,
  required String userId,
}) async =>
    _paymentData(await sdk.payment.stripe.createCustomer(
      email: email,
      internalUserId: userId,
    ));

Future<StripeCustomer> readStripeCustomer(
        Superso sdk, String customerId) async =>
    _paymentData(await sdk.payment.stripe.getCustomer(customerId));

Future<StripeSetupIntent> prepareStripeCardSetup(
        Superso sdk, String customerId) async =>
    _paymentData(await sdk.payment.stripe.createSetupIntent(
      stripeCustomerId: customerId,
      usage: StripeSetupIntentUsage.offSession,
    ));

Future<StripeCheckoutSession> prepareStripeCheckout(
  Superso sdk, {
  required String priceId,
  required String successUrl,
  required String cancelUrl,
  required String customerId,
}) async =>
    _paymentData(await sdk.payment.stripe.createCheckoutSession(
      mode: StripeCheckoutMode.subscription,
      lineItems: [LineItemInput(priceId: priceId, quantity: 1)],
      successUrl: successUrl,
      cancelUrl: cancelUrl,
      customerId: customerId,
    ));

/// Trusted server only. Without [idempotencyKey] the SDK sends a new random
/// key per call; pass your own key to retry one refund safely.
Future<StripeRefund> refundStripeIntent(
  Superso sdk, {
  required String stripeId,
  required String orderId,
  int? amountMinor,
  String? idempotencyKey,
}) async =>
    _paymentData(await sdk.payment.stripe.createRefund(
      stripePaymentIntentId: stripeId,
      orderId: orderId,
      amountMinor: amountMinor,
      reason: StripeRefundReason.customerRequest,
      idempotencyKey: idempotencyKey,
    ));
