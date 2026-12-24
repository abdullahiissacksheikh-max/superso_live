# payment callable examples

## GatewayModule.GatewayModule

Published `lib/src/payment/payment_module.dart:167`; [GatewayModule.GatewayModule declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
GatewayModule(_client);
```

## GatewayModule.get

Published `lib/src/payment/payment_module.dart:175`; [GatewayModule.get declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.get(gateway: gateway);
```

## GatewayNotConfiguredError.GatewayNotConfiguredError

Published `lib/src/payment/payment_module.dart:48`; [GatewayNotConfiguredError.GatewayNotConfiguredError declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
GatewayNotConfiguredError(message, status, details);
```

## HppModule.HppModule

Published `lib/src/payment/payment_module.dart:195`; [HppModule.HppModule declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
HppModule(_client);
```

## HppModule.purchase

Published `lib/src/payment/payment_module.dart:207`; [HppModule.purchase declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.purchase(accountNo: accountNo, amount: amount, currency: currency, invoiceId: invoiceId, referenceId: referenceId, description: description, successCallbackUrl: successCallbackUrl, failureCallbackUrl: failureCallbackUrl, order: order, idempotencyKey: idempotencyKey);
```

## HppModule.refund

Published `lib/src/payment/payment_module.dart:252`; [HppModule.refund declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.refund(transactionId: transactionId, amount: amount, description: description, idempotencyKey: idempotencyKey);
```

## LineItemInput.LineItemInput

Published `lib/src/payment/payment_types.dart:713`; [LineItemInput.LineItemInput declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
LineItemInput(priceId: priceId, quantity: quantity);
```

## LineItemInput.toJson

Published `lib/src/payment/payment_types.dart:722`; [LineItemInput.toJson declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toJson();
```

## PaymentDeclinedError.PaymentDeclinedError

Published `lib/src/payment/payment_module.dart:39`; [PaymentDeclinedError.PaymentDeclinedError declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
PaymentDeclinedError(message, details);
```

## PaymentEnvironment.PaymentEnvironment

Published `lib/src/payment/payment_types.dart:43`; [PaymentEnvironment.PaymentEnvironment declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
PaymentEnvironment(wireValue);
```

## PaymentEnvironment.fromWire

Published `lib/src/payment/payment_types.dart:49`; [PaymentEnvironment.fromWire declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.fromWire(value);
```

## PaymentError.PaymentError

Published `lib/src/payment/payment_module.dart:25`; [PaymentError.PaymentError declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
PaymentError(message, status: status, code: code, details: details);
```

## PaymentGateway.PaymentGateway

Published `lib/src/payment/payment_types.dart:425`; [PaymentGateway.PaymentGateway declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
PaymentGateway(gateway: gateway, raw: raw, environment: environment, isActive: isActive, currency: currency, merchantUid: merchantUid);
```

## PaymentGateway.PaymentGateway.fromJson

Published `lib/src/payment/payment_types.dart:435`; [PaymentGateway.PaymentGateway.fromJson declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
PaymentGateway.fromJson(json);
```

## PaymentGateway.toString

Published `lib/src/payment/payment_types.dart:468`; [PaymentGateway.toString declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## PaymentGatewayName.PaymentGatewayName

Published `lib/src/payment/payment_types.dart:21`; [PaymentGatewayName.PaymentGatewayName declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
PaymentGatewayName(wireValue);
```

## PaymentGatewayName.fromWire

Published `lib/src/payment/payment_types.dart:27`; [PaymentGatewayName.fromWire declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.fromWire(value);
```

## PaymentModule.PaymentModule

Published `lib/src/payment/payment_module.dart:559`; [PaymentModule.PaymentModule declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
PaymentModule(client);
```

## PaymentModule.purchase

Published `lib/src/payment/payment_module.dart:584`; [PaymentModule.purchase declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.purchase(accountNo: accountNo, amount: amount, currency: currency, invoiceId: invoiceId, referenceId: referenceId, description: description, order: order, idempotencyKey: idempotencyKey);
```

## PaymentModule.reversal

Published `lib/src/payment/payment_module.dart:620`; [PaymentModule.reversal declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.reversal(transactionId: transactionId, description: description, idempotencyKey: idempotencyKey);
```

## PaymentModule.preauthorize

Published `lib/src/payment/payment_module.dart:642`; [PaymentModule.preauthorize declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.preauthorize(accountNo: accountNo, amount: amount, currency: currency, referenceId: referenceId, description: description, order: order, idempotencyKey: idempotencyKey);
```

## PaymentModule.commit

Published `lib/src/payment/payment_module.dart:674`; [PaymentModule.commit declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.commit(transactionId: transactionId, description: description, idempotencyKey: idempotencyKey);
```

## PaymentModule.cancel

Published `lib/src/payment/payment_module.dart:696`; [PaymentModule.cancel declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.cancel(transactionId: transactionId, description: description, idempotencyKey: idempotencyKey);
```

## PaymentModule.status

Published `lib/src/payment/payment_module.dart:724`; [PaymentModule.status declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.status(referenceId: referenceId, transactionId: transactionId);
```

## PaymentModule.transaction

Published `lib/src/payment/payment_module.dart:750`; [PaymentModule.transaction declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.transaction(transactionId);
```

## PaymentModule.waitForCompletion

Published `lib/src/payment/payment_module.dart:759`; [PaymentModule.waitForCompletion declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.waitForCompletion(referenceId: referenceId, transactionId: transactionId, interval: interval, timeout: timeout);
```

## PaymentModule.watch

Published `lib/src/payment/payment_module.dart:786`; [PaymentModule.watch declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.watch(referenceId: referenceId, transactionId: transactionId, interval: interval, timeout: timeout);
```

## PaymentOperation.PaymentOperation

Published `lib/src/payment/payment_types.dart:78`; [PaymentOperation.PaymentOperation declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
PaymentOperation(wireValue);
```

## PaymentOperation.fromWire

Published `lib/src/payment/payment_types.dart:84`; [PaymentOperation.fromWire declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.fromWire(value);
```

## PaymentOrderRef.PaymentOrderRef

Published `lib/src/payment/payment_types.dart:739`; [PaymentOrderRef.PaymentOrderRef declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
PaymentOrderRef(collection: collection, docId: docId);
```

## PaymentOrderRef.toJson

Published `lib/src/payment/payment_types.dart:748`; [PaymentOrderRef.toJson declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toJson();
```

## PaymentResult.PaymentResult

Published `lib/src/payment/payment_types.dart:224`; [PaymentResult.PaymentResult declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
PaymentResult(status: status, raw: raw, transactionId: transactionId, referenceId: referenceId, orderId: orderId, amount: amount, currency: currency, accountNo: accountNo, hppUrl: hppUrl, directPaymentLink: directPaymentLink, description: description, providerResponseCode: providerResponseCode, providerErrorCode: providerErrorCode, httpStatus: httpStatus, idempotentReplay: idempotentReplay);
```

## PaymentResult.PaymentResult.fromJson

Published `lib/src/payment/payment_types.dart:243`; [PaymentResult.PaymentResult.fromJson declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
PaymentResult.fromJson(json);
```

## PaymentResult.rawStatus

Published `lib/src/payment/payment_types.dart:267`; [PaymentResult.rawStatus declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.rawStatus;
```

## PaymentResult.isApproved

Published `lib/src/payment/payment_types.dart:320`; [PaymentResult.isApproved declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.isApproved;
```

## PaymentResult.toString

Published `lib/src/payment/payment_types.dart:323`; [PaymentResult.toString declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## PaymentStatus.PaymentStatus

Published `lib/src/payment/payment_types.dart:101`; [PaymentStatus.PaymentStatus declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
PaymentStatus(wireValue);
```

## PaymentStatus.fromWire

Published `lib/src/payment/payment_types.dart:112`; [PaymentStatus.fromWire declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.fromWire(value);
```

## PaymentStatus.isTerminal

Published `lib/src/payment/payment_types.dart:118`; [PaymentStatus.isTerminal declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.isTerminal;
```

## PaymentTransaction.PaymentTransaction

Published `lib/src/payment/payment_types.dart:332`; [PaymentTransaction.PaymentTransaction declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
PaymentTransaction(id: id, projectId: projectId, gateway: gateway, operation: operation, referenceId: referenceId, transactionId: transactionId, orderId: orderId, currency: currency, raw: raw, gatewayId: gatewayId, amount: amount, status: status, createdAt: createdAt, updatedAt: updatedAt);
```

## PaymentTransaction.PaymentTransaction.fromJson

Published `lib/src/payment/payment_types.dart:350`; [PaymentTransaction.PaymentTransaction.fromJson declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
PaymentTransaction.fromJson(json);
```

## PaymentTransaction.rawStatus

Published `lib/src/payment/payment_types.dart:405`; [PaymentTransaction.rawStatus declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.rawStatus;
```

## PaymentTransaction.toString

Published `lib/src/payment/payment_types.dart:417`; [PaymentTransaction.toString declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## PaymentTransactionsModule.PaymentTransactionsModule

Published `lib/src/payment/payment_module.dart:282`; [PaymentTransactionsModule.PaymentTransactionsModule declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
PaymentTransactionsModule(_client);
```

## PaymentTransactionsModule.get

Published `lib/src/payment/payment_module.dart:293`; [PaymentTransactionsModule.get declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.get(transactionId);
```

## StripeCaptureMethod.StripeCaptureMethod

Published `lib/src/payment/payment_types.dart:165`; [StripeCaptureMethod.StripeCaptureMethod declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StripeCaptureMethod(wireValue);
```

## StripeCheckoutMode.StripeCheckoutMode

Published `lib/src/payment/payment_types.dart:197`; [StripeCheckoutMode.StripeCheckoutMode declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StripeCheckoutMode(wireValue);
```

## StripeCheckoutSession.StripeCheckoutSession

Published `lib/src/payment/payment_types.dart:626`; [StripeCheckoutSession.StripeCheckoutSession declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StripeCheckoutSession(id: id, raw: raw, url: url, status: status, mode: mode);
```

## StripeCheckoutSession.StripeCheckoutSession.fromJson

Published `lib/src/payment/payment_types.dart:635`; [StripeCheckoutSession.StripeCheckoutSession.fromJson declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StripeCheckoutSession.fromJson(json);
```

## StripeCheckoutSession.toString

Published `lib/src/payment/payment_types.dart:660`; [StripeCheckoutSession.toString declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## StripeCustomer.StripeCustomer

Published `lib/src/payment/payment_types.dart:540`; [StripeCustomer.StripeCustomer declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StripeCustomer(id: id, raw: raw, email: email, name: name, internalUserId: internalUserId);
```

## StripeCustomer.StripeCustomer.fromJson

Published `lib/src/payment/payment_types.dart:549`; [StripeCustomer.StripeCustomer.fromJson declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StripeCustomer.fromJson(json);
```

## StripeCustomer.toString

Published `lib/src/payment/payment_types.dart:575`; [StripeCustomer.toString declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## StripeModule.StripeModule

Published `lib/src/payment/payment_module.dart:317`; [StripeModule.StripeModule declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StripeModule(_client);
```

## StripeModule.createPaymentIntent

Published `lib/src/payment/payment_module.dart:324`; [StripeModule.createPaymentIntent declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.createPaymentIntent(amountMinor: amountMinor, orderId: orderId, order: order, idempotencyKey: idempotencyKey, currency: currency, customerId: customerId, captureMethod: captureMethod, description: description, metadata: metadata);
```

## StripeModule.getPaymentIntent

Published `lib/src/payment/payment_module.dart:357`; [StripeModule.getPaymentIntent declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.getPaymentIntent(piId);
```

## StripeModule.capturePaymentIntent

Published `lib/src/payment/payment_module.dart:371`; [StripeModule.capturePaymentIntent declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.capturePaymentIntent(piId, amountToCapture: amountToCapture);
```

## StripeModule.cancelPaymentIntent

Published `lib/src/payment/payment_module.dart:389`; [StripeModule.cancelPaymentIntent declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.cancelPaymentIntent(piId);
```

## StripeModule.createCustomer

Published `lib/src/payment/payment_module.dart:400`; [StripeModule.createCustomer declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.createCustomer(email: email, name: name, internalUserId: internalUserId, metadata: metadata);
```

## StripeModule.getCustomer

Published `lib/src/payment/payment_module.dart:421`; [StripeModule.getCustomer declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.getCustomer(customerId);
```

## StripeModule.createSetupIntent

Published `lib/src/payment/payment_module.dart:432`; [StripeModule.createSetupIntent declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.createSetupIntent(stripeCustomerId: stripeCustomerId, usage: usage);
```

## StripeModule.createCheckoutSession

Published `lib/src/payment/payment_module.dart:451`; [StripeModule.createCheckoutSession declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.createCheckoutSession(mode: mode, lineItems: lineItems, successUrl: successUrl, cancelUrl: cancelUrl, customerId: customerId, metadata: metadata);
```

## StripeModule.createRefund

Published `lib/src/payment/payment_module.dart:490`; [StripeModule.createRefund declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.createRefund(stripePaymentIntentId: stripePaymentIntentId, orderId: orderId, amountMinor: amountMinor, reason: reason, idempotencyKey: idempotencyKey);
```

## StripePaymentIntent.StripePaymentIntent

Published `lib/src/payment/payment_types.dart:476`; [StripePaymentIntent.StripePaymentIntent declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StripePaymentIntent(id: id, status: status, raw: raw, clientSecret: clientSecret, amountMinor: amountMinor, currency: currency, orderId: orderId, customerId: customerId);
```

## StripePaymentIntent.StripePaymentIntent.fromJson

Published `lib/src/payment/payment_types.dart:488`; [StripePaymentIntent.StripePaymentIntent.fromJson declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StripePaymentIntent.fromJson(json);
```

## StripePaymentIntent.toString

Published `lib/src/payment/payment_types.dart:532`; [StripePaymentIntent.toString declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## StripePaymentIntentStatus.StripePaymentIntentStatus

Published `lib/src/payment/payment_types.dart:144`; [StripePaymentIntentStatus.StripePaymentIntentStatus declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StripePaymentIntentStatus(wireValue);
```

## StripePaymentIntentStatus.fromWire

Published `lib/src/payment/payment_types.dart:151`; [StripePaymentIntentStatus.fromWire declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.fromWire(value);
```

## StripeRefund.StripeRefund

Published `lib/src/payment/payment_types.dart:667`; [StripeRefund.StripeRefund declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StripeRefund(id: id, raw: raw, status: status, amountMinor: amountMinor, currency: currency, paymentIntentId: paymentIntentId);
```

## StripeRefund.StripeRefund.fromJson

Published `lib/src/payment/payment_types.dart:677`; [StripeRefund.StripeRefund.fromJson declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StripeRefund.fromJson(json);
```

## StripeRefund.toString

Published `lib/src/payment/payment_types.dart:706`; [StripeRefund.toString declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## StripeRefundReason.StripeRefundReason

Published `lib/src/payment/payment_types.dart:214`; [StripeRefundReason.StripeRefundReason declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StripeRefundReason(wireValue);
```

## StripeSetupIntent.StripeSetupIntent

Published `lib/src/payment/payment_types.dart:582`; [StripeSetupIntent.StripeSetupIntent declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StripeSetupIntent(id: id, raw: raw, clientSecret: clientSecret, status: status, customerId: customerId);
```

## StripeSetupIntent.StripeSetupIntent.fromJson

Published `lib/src/payment/payment_types.dart:591`; [StripeSetupIntent.StripeSetupIntent.fromJson declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StripeSetupIntent.fromJson(json);
```

## StripeSetupIntent.toString

Published `lib/src/payment/payment_types.dart:619`; [StripeSetupIntent.toString declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
receiver.toString();
```

## StripeSetupIntentUsage.StripeSetupIntentUsage

Published `lib/src/payment/payment_types.dart:180`; [StripeSetupIntentUsage.StripeSetupIntentUsage declaration](../api/payment/payment_types.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
StripeSetupIntentUsage(wireValue);
```

## withPaymentErrors

Published `lib/src/payment/payment_module.dart:68`; [withPaymentErrors declaration](../api/payment/payment_module.md). Argument identifiers below stand for values with the exact types/defaults in the declaration; this is a call-shape example, not an independently runnable test.

```dart
withPaymentErrors(operation);
```
