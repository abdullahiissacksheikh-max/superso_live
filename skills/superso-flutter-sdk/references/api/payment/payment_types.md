# payment_types

[Module index](index.md). Signatures retain Dart nullability, defaults, and source spelling. Class bodies below list explicitly declared public members. The extends/implements clauses point to inherited contracts.

## LineItemInput

Class from `lib/src/payment/payment_types.dart:711`.

```dart
class LineItemInput {
  const LineItemInput({required this.priceId, required this.quantity})
  final String priceId
  final int quantity
  Map<String, dynamic> toJson()
}
```

- `LineItemInput` constructor at line 713
- `priceId` field at line 716
- `quantity` field at line 719
- `toJson` method at line 722

## PaymentEnvironment

Enum from `lib/src/payment/payment_types.dart:36`.

```dart
enum PaymentEnvironment {
  sandbox('sandbox')
  production('production')
  const PaymentEnvironment(this.wireValue)
  final String wireValue
  static PaymentEnvironment fromWire(String? value)
}
```

- `sandbox` enumValue at line 38
- `production` enumValue at line 41
- `PaymentEnvironment` constructor at line 43
- `wireValue` field at line 46
- `fromWire` method at line 49

## PaymentErrorCodes

Class from `lib/src/payment/payment_types.dart:754`.

```dart
abstract final class PaymentErrorCodes {
  static const trustedKeyRequired = 'TRUSTED_KEY_REQUIRED'
  static const invalidTransactionState = 'INVALID_TRANSACTION_STATE'
  static const refundExceedsOriginal = 'REFUND_EXCEEDS_ORIGINAL'
  static const currencyMismatch = 'CURRENCY_MISMATCH'
  static const idempotencyKeyReused = 'IDEMPOTENCY_KEY_REUSED'
  static const inProgress = 'IN_PROGRESS'
  static const paymentNotRecorded = 'PAYMENT_NOT_RECORDED'
  static const callbackHostNotAllowed = 'CALLBACK_HOST_NOT_ALLOWED'
  static const rateLimited = 'RATE_LIMITED'
  static const orderNotPayable = 'ORDER_NOT_PAYABLE'
}
```

- `trustedKeyRequired` field at line 757
- `invalidTransactionState` field at line 760
- `refundExceedsOriginal` field at line 763
- `currencyMismatch` field at line 766
- `idempotencyKeyReused` field at line 769
- `inProgress` field at line 772
- `paymentNotRecorded` field at line 775
- `callbackHostNotAllowed` field at line 778
- `rateLimited` field at line 781
- `orderNotPayable` field at line 785

## PaymentGateway

Class from `lib/src/payment/payment_types.dart:423`.

```dart
class PaymentGateway {
  const PaymentGateway({ required this.gateway, required this.raw, this.environment, this.isActive, this.currency, this.merchantUid, })
  factory PaymentGateway.fromJson(Map<String, dynamic> json)
  final String gateway
  final PaymentEnvironment? environment
  final bool? isActive
  final String? currency
  final String? merchantUid
  final Map<String, dynamic> raw
  String toString()
}
```

- `PaymentGateway` constructor at line 425
- `PaymentGateway.fromJson` constructor at line 435
- `gateway` field at line 447
- `environment` field at line 450
- `isActive` field at line 453
- `currency` field at line 459
- `merchantUid` field at line 462
- `raw` field at line 465
- `toString` method at line 468

## PaymentGatewayName

Enum from `lib/src/payment/payment_types.dart:14`.

```dart
enum PaymentGatewayName {
  waafipay('waafipay')
  stripe('stripe')
  const PaymentGatewayName(this.wireValue)
  final String wireValue
  static PaymentGatewayName? fromWire(String? value)
}
```

- `waafipay` enumValue at line 16
- `stripe` enumValue at line 19
- `PaymentGatewayName` constructor at line 21
- `wireValue` field at line 24
- `fromWire` method at line 27

## PaymentOperation

Enum from `lib/src/payment/payment_types.dart:56`.

```dart
enum PaymentOperation {
  purchase('purchase')
  reversal('reversal')
  refund('refund')
  preauthorize('preauthorize')
  commit('commit')
  cancel('cancel')
  hppPurchase('hpp_purchase')
  const PaymentOperation(this.wireValue)
  final String wireValue
  static PaymentOperation fromWire(String? value)
}
```

- `purchase` enumValue at line 58
- `reversal` enumValue at line 61
- `refund` enumValue at line 64
- `preauthorize` enumValue at line 67
- `commit` enumValue at line 70
- `cancel` enumValue at line 73
- `hppPurchase` enumValue at line 76
- `PaymentOperation` constructor at line 78
- `wireValue` field at line 81
- `fromWire` method at line 84

## PaymentOrderRef

Class from `lib/src/payment/payment_types.dart:737`.

```dart
class PaymentOrderRef {
  const PaymentOrderRef({required this.collection, required this.docId})
  final String collection
  final String docId
  Map<String, dynamic> toJson()
}
```

- `PaymentOrderRef` constructor at line 739
- `collection` field at line 742
- `docId` field at line 745
- `toJson` method at line 748

## PaymentResult

Class from `lib/src/payment/payment_types.dart:222`.

```dart
class PaymentResult {
  const PaymentResult({ required this.status, required this.raw, this.transactionId, this.referenceId, this.orderId, this.amount, this.currency, this.accountNo, this.hppUrl, this.directPaymentLink, this.description, this.providerResponseCode, this.providerErrorCode, this.httpStatus, this.idempotentReplay = false, })
  factory PaymentResult.fromJson(Map<String, dynamic> json)
  final PaymentStatus status
  String? get rawStatus
  final String? transactionId
  final String? referenceId
  final String? orderId
  final double? amount
  final String? currency
  final String? accountNo
  final String? hppUrl
  final String? directPaymentLink
  final String? description
  final String? providerResponseCode
  final String? providerErrorCode
  final int? httpStatus
  final Map<String, dynamic> raw
  final bool idempotentReplay
  bool get isApproved
  String toString()
}
```

- `PaymentResult` constructor at line 224
- `PaymentResult.fromJson` constructor at line 243
- `status` field at line 262
- `rawStatus` getter at line 267
- `transactionId` field at line 270
- `referenceId` field at line 273
- `orderId` field at line 276
- `amount` field at line 279
- `currency` field at line 282
- `accountNo` field at line 285
- `hppUrl` field at line 288
- `directPaymentLink` field at line 291
- `description` field at line 294
- `providerResponseCode` field at line 300
- `providerErrorCode` field at line 303
- `httpStatus` field at line 310
- `raw` field at line 313
- `idempotentReplay` field at line 317
- `isApproved` getter at line 320
- `toString` method at line 323

## PaymentStatus

Enum from `lib/src/payment/payment_types.dart:91`.

```dart
enum PaymentStatus {
  approved('approved')
  declined('declined')
  pending('pending')
  const PaymentStatus(this.wireValue)
  final String wireValue
  static PaymentStatus fromWire(String? value)
  bool get isTerminal
}
```

- `approved` enumValue at line 93
- `declined` enumValue at line 96
- `pending` enumValue at line 99
- `PaymentStatus` constructor at line 101
- `wireValue` field at line 104
- `fromWire` method at line 112
- `isTerminal` getter at line 118

## PaymentTransaction

Class from `lib/src/payment/payment_types.dart:330`.

```dart
class PaymentTransaction {
  const PaymentTransaction({ required this.id, required this.projectId, required this.gateway, required this.operation, required this.referenceId, required this.transactionId, required this.orderId, required this.currency, required this.raw, this.gatewayId, this.amount, this.status, this.createdAt, this.updatedAt, })
  factory PaymentTransaction.fromJson(Map<String, dynamic> json)
  final String id
  final String projectId
  final String? gatewayId
  final String gateway
  final PaymentOperation operation
  final String referenceId
  final String transactionId
  final String orderId
  final double? amount
  final String currency
  final PaymentStatus? status
  String? get rawStatus
  final String? createdAt
  final String? updatedAt
  final Map<String, dynamic> raw
  String toString()
}
```

- `PaymentTransaction` constructor at line 332
- `PaymentTransaction.fromJson` constructor at line 350
- `id` field at line 371
- `projectId` field at line 374
- `gatewayId` field at line 377
- `gateway` field at line 380
- `operation` field at line 383
- `referenceId` field at line 386
- `transactionId` field at line 389
- `orderId` field at line 392
- `amount` field at line 395
- `currency` field at line 398
- `status` field at line 401
- `rawStatus` getter at line 405
- `createdAt` field at line 408
- `updatedAt` field at line 411
- `raw` field at line 414
- `toString` method at line 417

## StripeCaptureMethod

Enum from `lib/src/payment/payment_types.dart:158`.

```dart
enum StripeCaptureMethod {
  automatic('automatic')
  manual('manual')
  const StripeCaptureMethod(this.wireValue)
  final String wireValue
}
```

- `automatic` enumValue at line 160
- `manual` enumValue at line 163
- `StripeCaptureMethod` constructor at line 165
- `wireValue` field at line 168

## StripeCheckoutMode

Enum from `lib/src/payment/payment_types.dart:187`.

```dart
enum StripeCheckoutMode {
  payment('payment')
  subscription('subscription')
  setup('setup')
  const StripeCheckoutMode(this.wireValue)
  final String wireValue
}
```

- `payment` enumValue at line 189
- `subscription` enumValue at line 192
- `setup` enumValue at line 195
- `StripeCheckoutMode` constructor at line 197
- `wireValue` field at line 200

## StripeCheckoutSession

Class from `lib/src/payment/payment_types.dart:624`.

```dart
class StripeCheckoutSession {
  const StripeCheckoutSession({ required this.id, required this.raw, this.url, this.status, this.mode, })
  factory StripeCheckoutSession.fromJson(Map<String, dynamic> json)
  final String id
  final String? url
  final String? status
  final String? mode
  final Map<String, dynamic> raw
  String toString()
}
```

- `StripeCheckoutSession` constructor at line 626
- `StripeCheckoutSession.fromJson` constructor at line 635
- `id` field at line 645
- `url` field at line 648
- `status` field at line 651
- `mode` field at line 654
- `raw` field at line 657
- `toString` method at line 660

## StripeCustomer

Class from `lib/src/payment/payment_types.dart:538`.

```dart
class StripeCustomer {
  const StripeCustomer({ required this.id, required this.raw, this.email, this.name, this.internalUserId, })
  factory StripeCustomer.fromJson(Map<String, dynamic> json)
  final String id
  final String? email
  final String? name
  final String? internalUserId
  final Map<String, dynamic> raw
  String toString()
}
```

- `StripeCustomer` constructor at line 540
- `StripeCustomer.fromJson` constructor at line 549
- `id` field at line 560
- `email` field at line 563
- `name` field at line 566
- `internalUserId` field at line 569
- `raw` field at line 572
- `toString` method at line 575

## StripePaymentIntent

Class from `lib/src/payment/payment_types.dart:474`.

```dart
class StripePaymentIntent {
  const StripePaymentIntent({ required this.id, required this.status, required this.raw, this.clientSecret, this.amountMinor, this.currency, this.orderId, this.customerId, })
  factory StripePaymentIntent.fromJson(Map<String, dynamic> json)
  final String id
  final StripePaymentIntentStatus status
  final String? clientSecret
  final int? amountMinor
  final String? currency
  final String? orderId
  final String? customerId
  final Map<String, dynamic> raw
  String toString()
}
```

- `StripePaymentIntent` constructor at line 476
- `StripePaymentIntent.fromJson` constructor at line 488
- `id` field at line 505
- `status` field at line 508
- `clientSecret` field at line 514
- `amountMinor` field at line 517
- `currency` field at line 520
- `orderId` field at line 523
- `customerId` field at line 526
- `raw` field at line 529
- `toString` method at line 532

## StripePaymentIntentStatus

Enum from `lib/src/payment/payment_types.dart:122`.

```dart
enum StripePaymentIntentStatus {
  requiresPaymentMethod('requires_payment_method')
  requiresConfirmation('requires_confirmation')
  requiresAction('requires_action')
  processing('processing')
  requiresCapture('requires_capture')
  succeeded('succeeded')
  canceled('canceled')
  const StripePaymentIntentStatus(this.wireValue)
  final String wireValue
  static StripePaymentIntentStatus fromWire(String? value)
}
```

- `requiresPaymentMethod` enumValue at line 124
- `requiresConfirmation` enumValue at line 127
- `requiresAction` enumValue at line 130
- `processing` enumValue at line 133
- `requiresCapture` enumValue at line 136
- `succeeded` enumValue at line 139
- `canceled` enumValue at line 142
- `StripePaymentIntentStatus` constructor at line 144
- `wireValue` field at line 147
- `fromWire` method at line 151

## StripeRefund

Class from `lib/src/payment/payment_types.dart:665`.

```dart
class StripeRefund {
  const StripeRefund({ required this.id, required this.raw, this.status, this.amountMinor, this.currency, this.paymentIntentId, })
  factory StripeRefund.fromJson(Map<String, dynamic> json)
  final String id
  final String? status
  final int? amountMinor
  final String? currency
  final String? paymentIntentId
  final Map<String, dynamic> raw
  String toString()
}
```

- `StripeRefund` constructor at line 667
- `StripeRefund.fromJson` constructor at line 677
- `id` field at line 688
- `status` field at line 691
- `amountMinor` field at line 694
- `currency` field at line 697
- `paymentIntentId` field at line 700
- `raw` field at line 703
- `toString` method at line 706

## StripeRefundReason

Enum from `lib/src/payment/payment_types.dart:204`.

```dart
enum StripeRefundReason {
  duplicate('duplicate')
  fraudulent('fraudulent')
  customerRequest('customer_request')
  const StripeRefundReason(this.wireValue)
  final String wireValue
}
```

- `duplicate` enumValue at line 206
- `fraudulent` enumValue at line 209
- `customerRequest` enumValue at line 212
- `StripeRefundReason` constructor at line 214
- `wireValue` field at line 217

## StripeSetupIntent

Class from `lib/src/payment/payment_types.dart:580`.

```dart
class StripeSetupIntent {
  const StripeSetupIntent({ required this.id, required this.raw, this.clientSecret, this.status, this.customerId, })
  factory StripeSetupIntent.fromJson(Map<String, dynamic> json)
  final String id
  final String? clientSecret
  final String? status
  final String? customerId
  final Map<String, dynamic> raw
  String toString()
}
```

- `StripeSetupIntent` constructor at line 582
- `StripeSetupIntent.fromJson` constructor at line 591
- `id` field at line 604
- `clientSecret` field at line 607
- `status` field at line 610
- `customerId` field at line 613
- `raw` field at line 616
- `toString` method at line 619

## StripeSetupIntentUsage

Enum from `lib/src/payment/payment_types.dart:172`.

```dart
enum StripeSetupIntentUsage {
  offSession('off_session')
  onSession('on_session')
  const StripeSetupIntentUsage(this.wireValue)
  final String wireValue
}
```

- `offSession` enumValue at line 175
- `onSession` enumValue at line 178
- `StripeSetupIntentUsage` constructor at line 180
- `wireValue` field at line 183
