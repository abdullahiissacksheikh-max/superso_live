# HTTP routes for payment

[Domain behavior and usage](../payments.md). This table records concrete dispatches. Use the [route inventory](../../inventories/http-routes.json) for source body, query, header, and decoder expressions, including wrapper arguments and exact encoding. [Typed call adapters](../../examples/lib/routes/payment.dart) preserve each operation’s argument shape. See the [shared transport](../transport-and-errors.md) for headers, errors, cancellation and retries.

| Operation | Method and relative path | Response data type | Source |
|---|---|---|---|
| `GatewayModule.get` | `GET /payment/gateway` | `PaymentGateway` | `lib/src/payment/payment_module.dart:177` |
| `HppModule.purchase` | `POST /payment/hpp/purchase` | `PaymentResult` | `lib/src/payment/payment_module.dart:225` |
| `HppModule.refund` | `POST /payment/refund` | `PaymentResult` | `lib/src/payment/payment_module.dart:260` |
| `PaymentTransactionsModule.get` | `GET /payment/transaction/:transactionId` | `PaymentTransaction` | `lib/src/payment/payment_module.dart:296` |
| `StripeModule.createPaymentIntent` | `POST /stripe/payment-intents` | `StripePaymentIntent` | `lib/src/payment/payment_module.dart:338` |
| `StripeModule.getPaymentIntent` | `GET /stripe/payment-intents/:piId` | `StripePaymentIntent` | `lib/src/payment/payment_module.dart:360` |
| `StripeModule.capturePaymentIntent` | `POST /stripe/payment-intents/:piId/capture` | `StripePaymentIntent` | `lib/src/payment/payment_module.dart:377` |
| `StripeModule.cancelPaymentIntent` | `POST /stripe/payment-intents/:piId/cancel` | `StripePaymentIntent` | `lib/src/payment/payment_module.dart:392` |
| `StripeModule.createCustomer` | `POST /stripe/customers` | `StripeCustomer` | `lib/src/payment/payment_module.dart:407` |
| `StripeModule.getCustomer` | `GET /stripe/customers/:customerId` | `StripeCustomer` | `lib/src/payment/payment_module.dart:424` |
| `StripeModule.createSetupIntent` | `POST /stripe/setup-intents` | `StripeSetupIntent` | `lib/src/payment/payment_module.dart:437` |
| `StripeModule.createCheckoutSession` | `POST /stripe/checkout-sessions` | `StripeCheckoutSession` | `lib/src/payment/payment_module.dart:467` |
| `StripeModule.createRefund` | `POST /stripe/refund` | `StripeRefund` | `lib/src/payment/payment_module.dart:500` |
| `PaymentModule.purchase` | `POST /payment/purchase` | `PaymentResult` | `lib/src/payment/payment_module.dart:600` |
| `PaymentModule.reversal` | `POST /payment/reversal` | `PaymentResult` | `lib/src/payment/payment_module.dart:627` |
| `PaymentModule.preauthorize` | `POST /payment/preauthorize` | `PaymentResult` | `lib/src/payment/payment_module.dart:655` |
| `PaymentModule.commit` | `POST /payment/commit` | `PaymentResult` | `lib/src/payment/payment_module.dart:681` |
| `PaymentModule.cancel` | `POST /payment/cancel` | `PaymentResult` | `lib/src/payment/payment_module.dart:703` |
| `PaymentModule.status` | `GET /payment/status` | `PaymentResult` | `lib/src/payment/payment_module.dart:736` |
