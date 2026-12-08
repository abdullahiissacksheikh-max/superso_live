// Generated from shipped declarations. See scripts/render.py.
import 'package:superso_flutter_sdk/superso_flutter_sdk.dart';

/// GET /payment/gateway
Future<ApiResponse<PaymentGateway>> gatewayModuleGet(GatewayModule receiver,
        {PaymentGatewayName? gateway}) =>
    receiver.get(gateway: gateway);

/// POST /payment/hpp/purchase
Future<ApiResponse<PaymentResult>> hppModulePurchase(
  HppModule receiver, {
  required String accountNo,
  double? amount,
  String? currency,
  String? invoiceId,
  String? referenceId,
  String? description,
  String? successCallbackUrl,
  String? failureCallbackUrl,
  PaymentOrderRef? order,
  String? idempotencyKey,
}) =>
    receiver.purchase(
        accountNo: accountNo,
        amount: amount,
        currency: currency,
        invoiceId: invoiceId,
        referenceId: referenceId,
        description: description,
        successCallbackUrl: successCallbackUrl,
        failureCallbackUrl: failureCallbackUrl,
        order: order,
        idempotencyKey: idempotencyKey);

/// POST /payment/refund
Future<ApiResponse<PaymentResult>> hppModuleRefund(
  HppModule receiver, {
  required String transactionId,
  double? amount,
  String? description,
  String? idempotencyKey,
}) =>
    receiver.refund(
        transactionId: transactionId,
        amount: amount,
        description: description,
        idempotencyKey: idempotencyKey);

/// POST /payment/cancel
Future<ApiResponse<PaymentResult>> paymentModuleCancel(
  PaymentModule receiver, {
  required String transactionId,
  String? description,
  String? idempotencyKey,
}) =>
    receiver.cancel(
        transactionId: transactionId,
        description: description,
        idempotencyKey: idempotencyKey);

/// POST /payment/commit
Future<ApiResponse<PaymentResult>> paymentModuleCommit(
  PaymentModule receiver, {
  required String transactionId,
  String? description,
  String? idempotencyKey,
}) =>
    receiver.commit(
        transactionId: transactionId,
        description: description,
        idempotencyKey: idempotencyKey);

/// POST /payment/preauthorize
Future<ApiResponse<PaymentResult>> paymentModulePreauthorize(
  PaymentModule receiver, {
  required String accountNo,
  double? amount,
  String? currency,
  String? referenceId,
  String? description,
  PaymentOrderRef? order,
  String? idempotencyKey,
}) =>
    receiver.preauthorize(
        accountNo: accountNo,
        amount: amount,
        currency: currency,
        referenceId: referenceId,
        description: description,
        order: order,
        idempotencyKey: idempotencyKey);

/// POST /payment/purchase
Future<ApiResponse<PaymentResult>> paymentModulePurchase(
  PaymentModule receiver, {
  required String accountNo,
  double? amount,
  String? currency,
  String? invoiceId,
  String? referenceId,
  String? description,
  PaymentOrderRef? order,
  String? idempotencyKey,
}) =>
    receiver.purchase(
        accountNo: accountNo,
        amount: amount,
        currency: currency,
        invoiceId: invoiceId,
        referenceId: referenceId,
        description: description,
        order: order,
        idempotencyKey: idempotencyKey);

/// POST /payment/reversal
Future<ApiResponse<PaymentResult>> paymentModuleReversal(
  PaymentModule receiver, {
  required String transactionId,
  String? description,
  String? idempotencyKey,
}) =>
    receiver.reversal(
        transactionId: transactionId,
        description: description,
        idempotencyKey: idempotencyKey);

/// GET /payment/status
Future<ApiResponse<PaymentResult>> paymentModuleStatus(
  PaymentModule receiver, {
  String? referenceId,
  String? transactionId,
}) =>
    receiver.status(referenceId: referenceId, transactionId: transactionId);

/// GET /payment/transaction/:transactionId
Future<ApiResponse<PaymentTransaction>> paymentTransactionsModuleGet(
        PaymentTransactionsModule receiver, String transactionId) =>
    receiver.get(transactionId);

/// POST /stripe/payment-intents/:piId/cancel
Future<ApiResponse<StripePaymentIntent>> stripeModuleCancelPaymentIntent(
        StripeModule receiver, String piId) =>
    receiver.cancelPaymentIntent(piId);

/// POST /stripe/payment-intents/:piId/capture
Future<ApiResponse<StripePaymentIntent>> stripeModuleCapturePaymentIntent(
  StripeModule receiver,
  String piId, {
  int? amountToCapture,
}) =>
    receiver.capturePaymentIntent(piId, amountToCapture: amountToCapture);

/// POST /stripe/checkout-sessions
Future<ApiResponse<StripeCheckoutSession>> stripeModuleCreateCheckoutSession(
  StripeModule receiver, {
  required StripeCheckoutMode mode,
  required List<LineItemInput> lineItems,
  required String successUrl,
  required String cancelUrl,
  String? customerId,
  Map<String, String>? metadata,
}) =>
    receiver.createCheckoutSession(
        mode: mode,
        lineItems: lineItems,
        successUrl: successUrl,
        cancelUrl: cancelUrl,
        customerId: customerId,
        metadata: metadata);

/// POST /stripe/customers
Future<ApiResponse<StripeCustomer>> stripeModuleCreateCustomer(
  StripeModule receiver, {
  String? email,
  String? name,
  String? internalUserId,
  Map<String, String>? metadata,
}) =>
    receiver.createCustomer(
        email: email,
        name: name,
        internalUserId: internalUserId,
        metadata: metadata);

/// POST /stripe/payment-intents
Future<ApiResponse<StripePaymentIntent>> stripeModuleCreatePaymentIntent(
  StripeModule receiver, {
  int? amountMinor,
  required String orderId,
  PaymentOrderRef? order,
  String? idempotencyKey,
  String? currency,
  String? customerId,
  StripeCaptureMethod? captureMethod,
  String? description,
  Map<String, String>? metadata,
}) =>
    receiver.createPaymentIntent(
        amountMinor: amountMinor,
        orderId: orderId,
        order: order,
        idempotencyKey: idempotencyKey,
        currency: currency,
        customerId: customerId,
        captureMethod: captureMethod,
        description: description,
        metadata: metadata);

/// POST /stripe/refund
Future<ApiResponse<StripeRefund>> stripeModuleCreateRefund(
  StripeModule receiver, {
  required String stripePaymentIntentId,
  required String orderId,
  int? amountMinor,
  StripeRefundReason? reason,
  String? idempotencyKey,
}) =>
    receiver.createRefund(
        stripePaymentIntentId: stripePaymentIntentId,
        orderId: orderId,
        amountMinor: amountMinor,
        reason: reason,
        idempotencyKey: idempotencyKey);

/// POST /stripe/setup-intents
Future<ApiResponse<StripeSetupIntent>> stripeModuleCreateSetupIntent(
  StripeModule receiver, {
  String? stripeCustomerId,
  StripeSetupIntentUsage? usage,
}) =>
    receiver.createSetupIntent(
        stripeCustomerId: stripeCustomerId, usage: usage);

/// GET /stripe/customers/:customerId
Future<ApiResponse<StripeCustomer>> stripeModuleGetCustomer(
        StripeModule receiver, String customerId) =>
    receiver.getCustomer(customerId);

/// GET /stripe/payment-intents/:piId
Future<ApiResponse<StripePaymentIntent>> stripeModuleGetPaymentIntent(
        StripeModule receiver, String piId) =>
    receiver.getPaymentIntent(piId);
