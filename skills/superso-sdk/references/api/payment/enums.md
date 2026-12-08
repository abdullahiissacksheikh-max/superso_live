# payment: enums

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## GatewayStatus

Root type-only export.

Evidence: `dist/src/payment/enums.d.ts:30`.

```ts
export type GatewayStatus = 'active' | 'inactive';
```

## PaymentEnvironment

Root type-only export.

Evidence: `dist/src/payment/enums.d.ts:11`.

```ts
export type PaymentEnvironment = 'sandbox' | 'production';
```

## PaymentGatewayName

Root type-only export.

Evidence: `dist/src/payment/enums.d.ts:9`.

```ts
export type PaymentGatewayName = 'waafipay' | 'stripe' | (string & {});
```

## PaymentOperation

Root type-only export.

Evidence: `dist/src/payment/enums.d.ts:18`.

```ts
export type PaymentOperation = 'purchase' | 'reversal' | 'refund' | 'preauthorize' | 'commit' | 'cancel' | 'hpp_purchase' | (string & {});
```

## PaymentStatus

Root type-only export.

Evidence: `dist/src/payment/enums.d.ts:26`.

```ts
export type PaymentStatus = 'approved' | 'declined' | 'pending' | (string & {});
```

## StripeCaptureMethod

Root type-only export.

Evidence: `dist/src/payment/enums.d.ts:34`.

```ts
export type StripeCaptureMethod = 'automatic' | 'manual';
```

## StripeCheckoutMode

Root type-only export.

Evidence: `dist/src/payment/enums.d.ts:40`.

```ts
export type StripeCheckoutMode = 'payment' | 'subscription' | 'setup';
```

## StripeCheckoutSessionStatus

Root type-only export.

Evidence: `dist/src/payment/enums.d.ts:42`.

```ts
export type StripeCheckoutSessionStatus = 'open' | 'complete' | 'expired' | (string & {});
```

## StripePaymentIntentStatus

Root type-only export.

Evidence: `dist/src/payment/enums.d.ts:32`.

```ts
export type StripePaymentIntentStatus = 'requires_payment_method' | 'requires_confirmation' | 'requires_action' | 'processing' | 'requires_capture' | 'succeeded' | 'canceled' | (string & {});
```

## StripeRefundReason

Root type-only export.

Evidence: `dist/src/payment/enums.d.ts:44`.

```ts
export type StripeRefundReason = 'duplicate' | 'fraudulent' | 'customer_request' | (string & {});
```

## StripeRefundStatus

Root type-only export.

Evidence: `dist/src/payment/enums.d.ts:46`.

```ts
export type StripeRefundStatus = 'pending' | 'succeeded' | 'failed' | 'canceled' | (string & {});
```

## StripeSetupIntentStatus

Root type-only export.

Evidence: `dist/src/payment/enums.d.ts:36`.

```ts
export type StripeSetupIntentStatus = 'requires_payment_method' | 'requires_confirmation' | 'requires_action' | 'processing' | 'succeeded' | 'canceled' | (string & {});
```

## StripeSetupIntentUsage

Root type-only export.

Evidence: `dist/src/payment/enums.d.ts:38`.

```ts
export type StripeSetupIntentUsage = 'off_session' | 'on_session';
```

## TransactionStatus

Root type-only export.

Evidence: `dist/src/payment/enums.d.ts:28`.

```ts
export type TransactionStatus = PaymentStatus;
```
