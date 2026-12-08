# payment_module

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## GatewayModule

Class from `lib/src/payment/payment_module.dart:166`.

```dart
class GatewayModule {
  const GatewayModule(this._client)
  Future<ApiResponse<PaymentGateway>> get({PaymentGatewayName? gateway})
}
```

- `GatewayModule` constructor at line 168
- `get` method at line 176

## GatewayNotConfiguredError

Class from `lib/src/payment/payment_module.dart:46`.

```dart
class GatewayNotConfiguredError extends PaymentError {
  const GatewayNotConfiguredError( String message, [ int? status, Object? details, ])
}
```

- `GatewayNotConfiguredError` constructor at line 48

## HppModule

Class from `lib/src/payment/payment_module.dart:194`.

```dart
class HppModule {
  const HppModule(this._client)
  Future<ApiResponse<PaymentResult>> purchase({ required String accountNo, double? amount, String? currency, String? invoiceId, String? referenceId, String? description, String? successCallbackUrl, String? failureCallbackUrl, PaymentOrderRef? order, String? idempotencyKey, })
  Future<ApiResponse<PaymentResult>> refund({ required String transactionId, double? amount, String? description, String? idempotencyKey, })
}
```

- `HppModule` constructor at line 196
- `purchase` method at line 208
- `refund` method at line 253

## PaymentDeclinedError

Class from `lib/src/payment/payment_module.dart:37`.

```dart
class PaymentDeclinedError extends PaymentError {
  const PaymentDeclinedError( String message, [ Object? details, ])
}
```

- `PaymentDeclinedError` constructor at line 39

## PaymentError

Class from `lib/src/payment/payment_module.dart:23`.

```dart
class PaymentError extends SupersoError {
  const PaymentError( String message, { int? status, String? code, Object? details, })
}
```

- `PaymentError` constructor at line 25

## PaymentModule

Class from `lib/src/payment/payment_module.dart:558`.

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

- `PaymentModule` constructor at line 560
- `client` field at line 567
- `gateway` field at line 570
- `hpp` field at line 573
- `transactions` field at line 576
- `stripe` field at line 579
- `purchase` method at line 585
- `reversal` method at line 621
- `preauthorize` method at line 643
- `commit` method at line 675
- `cancel` method at line 697
- `status` method at line 725
- `transaction` method at line 751
- `waitForCompletion` method at line 760
- `watch` method at line 787

## PaymentTransactionsModule

Class from `lib/src/payment/payment_module.dart:281`.

```dart
class PaymentTransactionsModule {
  const PaymentTransactionsModule(this._client)
  Future<ApiResponse<PaymentTransaction>> get(String transactionId)
}
```

- `PaymentTransactionsModule` constructor at line 283
- `get` method at line 294

## StripeModule

Class from `lib/src/payment/payment_module.dart:316`.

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

- `StripeModule` constructor at line 318
- `createPaymentIntent` method at line 325
- `getPaymentIntent` method at line 358
- `capturePaymentIntent` method at line 372
- `cancelPaymentIntent` method at line 390
- `createCustomer` method at line 401
- `getCustomer` method at line 422
- `createSetupIntent` method at line 433
- `createCheckoutSession` method at line 452
- `createRefund` method at line 491

## withPaymentErrors

Function from `lib/src/payment/payment_module.dart:69`.

```dart
Future<T> withPaymentErrors<T>(Future<T> Function() operation)
```
