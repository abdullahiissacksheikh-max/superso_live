# HTTP routes for payment

[Domain behavior and usage](../payments.md). This table records concrete dispatches. Use the [route inventory](../../inventories/http-routes.json) for source body, query, header, and decoder expressions, including wrapper arguments and exact encoding. [Typed call adapters](../../examples/lib/routes/payment.dart) preserve each operation’s argument shape. See the [shared transport](../transport-and-errors.md) for headers, errors, cancellation and retries.

| Operation | Method and relative path | Response data type | Source |
|---|---|---|---|
| `GatewayModule.get` | `GET /payment/gateway` | `PaymentGateway` | `lib/src/payment/payment_module.dart:178` |
| `HppModule.purchase` | `POST /payment/hpp/purchase` | `PaymentResult` | `lib/src/payment/payment_module.dart:226` |
| `HppModule.refund` | `POST /payment/refund` | `PaymentResult` | `lib/src/payment/payment_module.dart:261` |
| `PaymentTransactionsModule.get` | `GET /payment/transaction/:transactionId` | `PaymentTransaction` | `lib/src/payment/payment_module.dart:297` |
| `StripeModule.createPaymentIntent` | `POST /stripe/payment-intents` | `StripePaymentIntent` | `lib/src/payment/payment_module.dart:339` |
| `StripeModule.getPaymentIntent` | `GET /stripe/payment-intents/:piId` | `StripePaymentIntent` | `lib/src/payment/payment_module.dart:361` |
| `StripeModule.capturePaymentIntent` | `POST /stripe/payment-intents/:piId/capture` | `StripePaymentIntent` | `lib/src/payment/payment_module.dart:378` |
| `StripeModule.cancelPaymentIntent` | `POST /stripe/payment-intents/:piId/cancel` | `StripePaymentIntent` | `lib/src/payment/payment_module.dart:393` |
| `StripeModule.createCustomer` | `POST /stripe/customers` | `StripeCustomer` | `lib/src/payment/payment_module.dart:408` |
| `StripeModule.getCustomer` | `GET /stripe/customers/:customerId` | `StripeCustomer` | `lib/src/payment/payment_module.dart:425` |
| `StripeModule.createSetupIntent` | `POST /stripe/setup-intents` | `StripeSetupIntent` | `lib/src/payment/payment_module.dart:438` |
| `StripeModule.createCheckoutSession` | `POST /stripe/checkout-sessions` | `StripeCheckoutSession` | `lib/src/payment/payment_module.dart:468` |
| `StripeModule.createRefund` | `POST /stripe/refund` | `StripeRefund` | `lib/src/payment/payment_module.dart:501` |
| `PaymentModule.purchase` | `POST /payment/purchase` | `PaymentResult` | `lib/src/payment/payment_module.dart:601` |
| `PaymentModule.reversal` | `POST /payment/reversal` | `PaymentResult` | `lib/src/payment/payment_module.dart:628` |
| `PaymentModule.preauthorize` | `POST /payment/preauthorize` | `PaymentResult` | `lib/src/payment/payment_module.dart:656` |
| `PaymentModule.commit` | `POST /payment/commit` | `PaymentResult` | `lib/src/payment/payment_module.dart:682` |
| `PaymentModule.cancel` | `POST /payment/cancel` | `PaymentResult` | `lib/src/payment/payment_module.dart:704` |
| `PaymentModule.status` | `GET /payment/status` | `PaymentResult` | `lib/src/payment/payment_module.dart:737` |
