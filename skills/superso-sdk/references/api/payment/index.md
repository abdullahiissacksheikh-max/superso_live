# payment API index

[All package-root APIs](../index.md). Select the declaration file containing the symbol.

- [cancel](cancel.md) — `cancel`
- [checkout](checkout.md) — `CheckoutModule`
- [commit](commit.md) — `commit`
- [customers](customers.md) — `CustomersModule`
- [enums](enums.md) — `GatewayStatus`, `PaymentEnvironment`, `PaymentGatewayName`, `PaymentOperation`, `PaymentStatus`, `StripeCaptureMethod`, `StripeCheckoutMode`, `StripeCheckoutSessionStatus`, `StripePaymentIntentStatus`, `StripeRefundReason`, `StripeRefundStatus`, `StripeSetupIntentStatus`, `StripeSetupIntentUsage`, `TransactionStatus`
- [errors](errors.md) — `AuthorizationError`, `CaptureError`, `CheckoutError`, `CustomerError`, `HealthError`, `PaymentError`, `PaymentErrorCodes`, `PaymentGatewayError`, `PaymentIntentError`, `PaymentTimeoutError`, `PollingError`, `PurchaseError`, `RefundError`, `ReversalError`, `SetupIntentError`, `StripeError`, `StripeGatewayError`, `WebhookError`, `withPaymentErrors`, `withStripeErrors`
- [gateway](gateway.md) — `GatewayModule`
- [hpp](hpp.md) — `HPPModule`
- [interfaces](interfaces.md) — `IGatewayModule`, `IHPPModule`, `IPaymentModule`, `IPaymentTransactionsModule`, `IStripeCheckoutModule`, `IStripeCustomersModule`, `IStripeGatewayModule`, `IStripeModule`, `IStripePaymentIntentsModule`, `IStripePollingModule`, `IStripeRefundsModule`, `IStripeSetupIntentsModule`
- [payment-intents](payment-intents.md) — `PaymentIntentsModule`
- [payment](payment.md) — `PaymentModule`
- [polling](polling.md) — `PollingModule`
- [preauthorize](preauthorize.md) — `preauthorize`
- [purchase](purchase.md) — `purchase`
- [refunds](refunds.md) — `RefundsModule`
- [requests](requests.md) — `AdminSaveGatewayRequest`, `CancelRequest`, `CapturePaymentIntentRequest`, `CommitRequest`, `CreateCheckoutSessionRequest`, `CreateCustomerRequest`, `CreateRefundRequest`, `CreateSetupIntentRequest`, `GatewayQueryParams`, `HPPPurchaseRequest`, `HPPRefundRequest`, `LineItemInput`, `OrderReference`, `PaymentIntentRequest`, `PreauthorizeRequest`, `PurchaseRequest`, `ReversalRequest`, `StatusLookupParams`
- [responses](responses.md) — `CheckoutSessionBody`, `CustomerBody`, `Gateway`, `HPPPurchase`, `HPPRefund`, `normalizeCheckoutSession`, `normalizeCustomer`, `normalizePaymentIntent`, `normalizePaymentResult`, `normalizeRefund`, `normalizeSetupIntent`, `normalizeTransaction`, `PaymentIntentBody`, `PaymentResult`, `PaymentResultBody`, `PurchaseResponse`, `RefundBody`, `SetupIntentBody`, `Transaction`, `TransactionBody`
- [reversal](reversal.md) — `reversal`
- [setup-intents](setup-intents.md) — `SetupIntentsModule`
- [status](status.md) — `status`
- [stripe-gateway](stripe-gateway.md) — `StripeGatewayModule`
- [stripe](stripe.md) — `StripeModule`
- [transactions](transactions.md) — `PaymentTransactionsModule`
- [types](types.md) — `CallOptions`, `CheckoutSession`, `Customer`, `LineItem`, `PaymentIntent`, `PollingOptions`, `PollingResult`, `Refund`, `SetupIntent`, `StripeGateway`
- [validators](validators.md) — `requireNonEmptyId`, `validateCancelRequest`, `validateCapturePaymentIntentRequest`, `validateCommitRequest`, `validateCreateCheckoutSessionRequest`, `validateCreateCustomerRequest`, `validateCreateRefundRequest`, `validateCreateSetupIntentRequest`, `validateHPPPurchaseRequest`, `validateHPPRefundRequest`, `validatePaymentIntentRequest`, `validatePreauthorizeRequest`, `validatePurchaseRequest`, `validateReversalRequest`, `validateStatusLookupParams`
