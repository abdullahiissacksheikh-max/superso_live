# payment: types

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## CallOptions

Root type-only export.

Evidence: `dist/src/payment/types.d.ts:26`.

```ts
export interface CallOptions  {
  signal?: AbortSignal;
  idempotencyKey?: string;
}
```

## CheckoutSession

Root type-only export.

Evidence: `dist/src/payment/types.d.ts:83`.

```ts
export interface CheckoutSession  {
  id: string;
  stripeCheckoutSessionId: string;
  url: string;
  status: StripeCheckoutSessionStatus;
  mode: StripeCheckoutMode;
  amountTotal: number;
  currency?: string;
  stripeCustomerId?: string;
  createdAt: string;
}
```

## Customer

Root type-only export.

Evidence: `dist/src/payment/types.d.ts:58`.

```ts
export interface Customer  {
  id: string;
  stripeCustomerId: string;
  email: string;
  name: string;
  internalUserId?: string;
  metadata?: Record<string, string>;
  createdAt: string;
}
```

## LineItem

Root type-only export.

Evidence: `dist/src/payment/types.d.ts:78`.

```ts
export interface LineItem  {
  priceId: string;
  quantity: number;
}
```

## PaymentIntent

Root type-only export.

Evidence: `dist/src/payment/types.d.ts:41`.

```ts
export interface PaymentIntent  {
  id: string;
  stripePaymentIntentId: string;
  clientSecret?: string;
  status: StripePaymentIntentStatus;
  amountMinor: number;
  currency: string;
  orderId: string;
  customerId?: string;
  captureMethod: StripeCaptureMethod;
  description?: string;
  metadata?: Record<string, string>;
  createdAt: string;
  updatedAt: string;
}
```

## PollingOptions

Root type-only export.

Evidence: `dist/src/payment/types.d.ts:111`.

```ts
export interface PollingOptions  {
  intervalMs?: number;
  maxAttempts?: number;
  signal?: AbortSignal;
}
```

## PollingResult

Root type-only export.

Evidence: `dist/src/payment/types.d.ts:125`.

```ts
export interface PollingResult  {
  paymentIntent: PaymentIntent;
  settled: boolean;
  attempts: number;
}
```

## Refund

Root type-only export.

Evidence: `dist/src/payment/types.d.ts:95`.

```ts
export interface Refund  {
  id: string;
  stripeRefundId: string;
  stripePaymentIntentId: string;
  amountMinor: number;
  currency: string;
  status: StripeRefundStatus;
  reason?: string;
  createdAt: string;
}
```

## SetupIntent

Root type-only export.

Evidence: `dist/src/payment/types.d.ts:68`.

```ts
export interface SetupIntent  {
  id: string;
  stripeSetupIntentId: string;
  clientSecret: string;
  status: StripeSetupIntentStatus;
  stripeCustomerId?: string;
  usage: StripeSetupIntentUsage;
  createdAt: string;
}
```

## StripeGateway

Root type-only export.

Evidence: `dist/src/payment/types.d.ts:39`.

```ts
export type StripeGateway = Gateway;
```
