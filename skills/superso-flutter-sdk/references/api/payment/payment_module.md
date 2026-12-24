# payment_module

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## GatewayModule

Class from `lib/src/payment/payment_module.dart:165`.

```dart
class GatewayModule {
  const GatewayModule(this._client)
  Future<ApiResponse<PaymentGateway>> get({PaymentGatewayName? gateway})
}
```

- `GatewayModule` constructor at line 167
- `get` method at line 175

## GatewayNotConfiguredError

Class from `lib/src/payment/payment_module.dart:46`.

```dart
class GatewayNotConfiguredError extends PaymentError {
  const GatewayNotConfiguredError( super.message, [ int? status, Object? details, ])
}
```

- `GatewayNotConfiguredError` constructor at line 48

## HppModule

Class from `lib/src/payment/payment_module.dart:193`.

```dart
class HppModule {
  const HppModule(this._client)
  Future<ApiResponse<PaymentResult>> purchase({ required String accountNo, double? amount, String? currency, String? invoiceId, String? referenceId, String? description, String? successCallbackUrl, String? failureCallbackUrl, PaymentOrderRef? order, String? idempotencyKey, })
  Future<ApiResponse<PaymentResult>> refund({ required String transactionId, double? amount, String? description, String? idempotencyKey, })
}
```

- `HppModule` constructor at line 195
- `purchase` method at line 207
- `refund` method at line 252

## PaymentDeclinedError

Class from `lib/src/payment/payment_module.dart:37`.

```dart
class PaymentDeclinedError extends PaymentError {
  const PaymentDeclinedError( super.message, [ Object? details, ])
}
```

- `PaymentDeclinedError` constructor at line 39

## PaymentError

Class from `lib/src/payment/payment_module.dart:23`.

```dart
class PaymentError extends SupersoError {
  const PaymentError( String message, { super.status, super.code, super.details, })
}
```

- `PaymentError` constructor at line 25

## PaymentModule

Class from `lib/src/payment/payment_module.dart:557`.

```dart
class PaymentModule implements SdkModule {
  PaymentModule(this.client)
  final SupersoHttpClient client
  final GatewayModule gateway
  final HppModule hpp
  final PaymentTransactionsModule transactions
  final StripeModule stripe
  Future<ApiResponse<PaymentResult>> purchase({ required String accountNo, double? amount, String? currency, String? invoiceId, String? referenceId, String? description, PaymentOrderRef? order, String? idempotencyKey, })
  Future<ApiResponse<PaymentResult>> reversal({ required String transactionId, String? description, String? idempotencyKey, })
  Future<ApiResponse<PaymentResult>> preauthorize({ required String accountNo, double? amount, String? currency, String? referenceId, String? description, PaymentOrderRef? order, String? idempotencyKey, })
  Future<ApiResponse<PaymentResult>> commit({ required String transactionId, String? description, String? idempotencyKey, })
  Future<ApiResponse<PaymentResult>> cancel({ required String transactionId, String? description, String? idempotencyKey, })
  Future<ApiResponse<PaymentResult>> status({ String? referenceId, String? transactionId, })
  Future<ApiResponse<PaymentTransaction>> transaction(String transactionId)
  Future<PaymentResult> waitForCompletion({ String? referenceId, String? transactionId, Duration interval = const Duration(seconds: 3), Duration timeout = const Duration(minutes: 5), })
  Stream<PaymentResult> watch({ String? referenceId, String? transactionId, Duration interval = const Duration(seconds: 3), Duration timeout = const Duration(minutes: 5), })
}
```

- `PaymentModule` constructor at line 559
- `client` field at line 566
- `gateway` field at line 569
- `hpp` field at line 572
- `transactions` field at line 575
- `stripe` field at line 578
- `purchase` method at line 584
- `reversal` method at line 620
- `preauthorize` method at line 642
- `commit` method at line 674
- `cancel` method at line 696
- `status` method at line 724
- `transaction` method at line 750
- `waitForCompletion` method at line 759
- `watch` method at line 786

## PaymentTransactionsModule

Class from `lib/src/payment/payment_module.dart:280`.

```dart
class PaymentTransactionsModule {
  const PaymentTransactionsModule(this._client)
  Future<ApiResponse<PaymentTransaction>> get(String transactionId)
}
```

- `PaymentTransactionsModule` constructor at line 282
- `get` method at line 293

## StripeModule

Class from `lib/src/payment/payment_module.dart:315`.

```dart
class StripeModule {
  const StripeModule(this._client)
  Future<ApiResponse<StripePaymentIntent>> createPaymentIntent({ int? amountMinor, required String orderId, PaymentOrderRef? order, String? idempotencyKey, String? currency, String? customerId, StripeCaptureMethod? captureMethod, String? description, Map<String, String>? metadata, })
  Future<ApiResponse<StripePaymentIntent>> getPaymentIntent(String piId)
  Future<ApiResponse<StripePaymentIntent>> capturePaymentIntent( String piId, { int? amountToCapture, })
  Future<ApiResponse<StripePaymentIntent>> cancelPaymentIntent(String piId)
  Future<ApiResponse<StripeCustomer>> createCustomer({ String? email, String? name, String? internalUserId, Map<String, String>? metadata, })
  Future<ApiResponse<StripeCustomer>> getCustomer(String customerId)
  Future<ApiResponse<StripeSetupIntent>> createSetupIntent({ String? stripeCustomerId, StripeSetupIntentUsage? usage, })
  Future<ApiResponse<StripeCheckoutSession>> createCheckoutSession({ required StripeCheckoutMode mode, required List<LineItemInput> lineItems, required String successUrl, required String cancelUrl, String? customerId, Map<String, String>? metadata, })
  Future<ApiResponse<StripeRefund>> createRefund({ required String stripePaymentIntentId, required String orderId, int? amountMinor, StripeRefundReason? reason, String? idempotencyKey, })
}
```

- `StripeModule` constructor at line 317
- `createPaymentIntent` method at line 324
- `getPaymentIntent` method at line 357
- `capturePaymentIntent` method at line 371
- `cancelPaymentIntent` method at line 389
- `createCustomer` method at line 400
- `getCustomer` method at line 421
- `createSetupIntent` method at line 432
- `createCheckoutSession` method at line 451
- `createRefund` method at line 490

## withPaymentErrors

Function from `lib/src/payment/payment_module.dart:68`.

```dart
Future<T> withPaymentErrors<T>(Future<T> Function() operation)
```
