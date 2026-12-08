# HTTP routes: payment

Read the [domain guide](../payment-gateways.md) for facade aliases, parameters, authentication, response transforms, errors and usage. `:param` denotes a runtime segment; see [machine inventory](../../inventories/http-endpoints.json) for its source encoding expression and the body/query/header expressions. Repeated verb/path rows represent different operation call sites.

| Verb | Relative path | Direct operation or dispatch | Evidence |
|---|---|---|---|
| POST | `/payment/cancel` | `cancel` | `dist/src/payment/cancel.js:13` |
| POST | `/stripe/checkout-sessions` | `CheckoutModule.create` | `dist/src/payment/checkout.js:35` |
| POST | `/payment/commit` | `commit` | `dist/src/payment/commit.js:13` |
| POST | `/stripe/customers` | `CustomersModule.create` | `dist/src/payment/customers.js:28` |
| GET | `/stripe/customers/:customerId` | `CustomersModule.get` | `dist/src/payment/customers.js:41` |
| GET | `/payment/gateway` | `GatewayModule.get` | `dist/src/payment/gateway.js:29` |
| POST | `/payment/hpp/purchase` | `HPPModule.purchase` | `dist/src/payment/hpp.js:26` |
| POST | `/payment/refund` | `HPPModule.refund` | `dist/src/payment/hpp.js:43` |
| POST | `/stripe/payment-intents` | `PaymentIntentsModule.create` | `dist/src/payment/payment-intents.js:26` |
| GET | `/stripe/payment-intents/:piId` | `PaymentIntentsModule.get` | `dist/src/payment/payment-intents.js:43` |
| POST | `/stripe/payment-intents/:piId/capture` | `PaymentIntentsModule.capture` | `dist/src/payment/payment-intents.js:53` |
| POST | `/stripe/payment-intents/:piId/cancel` | `PaymentIntentsModule.cancel` | `dist/src/payment/payment-intents.js:61` |
| POST | `/payment/preauthorize` | `preauthorize` | `dist/src/payment/preauthorize.js:14` |
| POST | `/payment/purchase` | `purchase` | `dist/src/payment/purchase.js:13` |
| POST | `/stripe/refund` | `RefundsModule.create` | `dist/src/payment/refunds.js:29` |
| POST | `/payment/reversal` | `reversal` | `dist/src/payment/reversal.js:13` |
| POST | `/stripe/setup-intents` | `SetupIntentsModule.create` | `dist/src/payment/setup-intents.js:26` |
| GET | `/payment/status` | `status` | `dist/src/payment/status.js:14` |
| GET | `/payment/transaction/:transactionId` | `PaymentTransactionsModule.get` | `dist/src/payment/transactions.js:30` |
