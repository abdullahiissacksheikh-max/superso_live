# payment: responses

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## CheckoutSessionBody

Root type-only export.

Evidence: `dist/src/payment/responses.d.ts:171`.

```ts
export interface CheckoutSessionBody  {
  id: string;
  stripe_cs_id: string;
  url: string;
  status: StripeCheckoutSessionStatus;
  mode: StripeCheckoutMode;
  amount_total: number;
  currency?: string;
  stripe_customer_id?: string;
  created_at: string;
}
```

## CustomerBody

Root type-only export.

Evidence: `dist/src/payment/responses.d.ts:151`.

```ts
export interface CustomerBody  {
  id: string;
  stripe_customer_id: string;
  email: string;
  name: string;
  internal_user_id?: string;
  metadata?: Record<string, string>;
  created_at: string;
}
```

## Gateway

Root type-only export.

Evidence: `dist/src/payment/responses.d.ts:15`.

```ts
export interface Gateway  {
  active: boolean;
  gateway: PaymentGatewayName;
  environment: PaymentEnvironment;
  publishableKey?: string;
}
```

## HPPPurchase

Root type-only export.

Evidence: `dist/src/payment/responses.d.ts:69`.

```ts
export type HPPPurchase = PaymentResult;
```

## HPPRefund

Root type-only export.

Evidence: `dist/src/payment/responses.d.ts:71`.

```ts
export type HPPRefund = PaymentResult;
```

## normalizeCheckoutSession

Root runtime export.

Evidence: `dist/src/payment/responses.d.ts:200`.

```ts
export declare function normalizeCheckoutSession(body: CheckoutSessionBody): CheckoutSession;
```

## normalizeCustomer

Root runtime export.

Evidence: `dist/src/payment/responses.d.ts:196`.

```ts
export declare function normalizeCustomer(body: CustomerBody): Customer;
```

## normalizePaymentIntent

Root runtime export.

Evidence: `dist/src/payment/responses.d.ts:194`.

```ts
export declare function normalizePaymentIntent(body: PaymentIntentBody): PaymentIntent;
```

## normalizePaymentResult

Root runtime export.

Evidence: `dist/src/payment/responses.d.ts:131`.

```ts
export declare function normalizePaymentResult(body: PaymentResultBody): PaymentResult;
```

## normalizeRefund

Root runtime export.

Evidence: `dist/src/payment/responses.d.ts:202`.

```ts
export declare function normalizeRefund(body: RefundBody): Refund;
```

## normalizeSetupIntent

Root runtime export.

Evidence: `dist/src/payment/responses.d.ts:198`.

```ts
export declare function normalizeSetupIntent(body: SetupIntentBody): SetupIntent;
```

## normalizeTransaction

Root runtime export.

Evidence: `dist/src/payment/responses.d.ts:133`.

```ts
export declare function normalizeTransaction(body: TransactionBody): Transaction;
```

## PaymentIntentBody

Root type-only export.

Evidence: `dist/src/payment/responses.d.ts:135`.

```ts
export interface PaymentIntentBody  {
  id: string;
  stripe_pi_id: string;
  client_secret?: string;
  status: StripePaymentIntentStatus;
  amount_minor: number;
  currency: string;
  order_id: string;
  customer_id?: string;
  capture_method: StripeCaptureMethod;
  description?: string;
  metadata?: Record<string, string>;
  created_at: string;
  updated_at: string;
}
```

## PaymentResult

Root type-only export.

Evidence: `dist/src/payment/responses.d.ts:30`.

```ts
export interface PaymentResult  {
  status: PaymentStatus;
  transactionId?: string;
  referenceId?: string;
  orderId?: string;
  amount?: number;
  currency?: string;
  accountNo?: string;
  hppUrl?: string;
  directPaymentLink?: string;
  description?: string;
  providerResponseCode?: string;
  providerErrorCode?: string;
  httpStatus?: number;
  raw?: Record<string, unknown>;
  idempotentReplay?: boolean;
}
```

## PaymentResultBody

Root type-only export.

Evidence: `dist/src/payment/responses.d.ts:93`.

```ts
export interface PaymentResultBody  {
  status: PaymentStatus;
  transaction_id?: string;
  reference_id?: string;
  order_id?: string;
  amount?: number;
  currency?: string;
  phone?: string;
  hpp_url?: string;
  direct_payment_link?: string;
  description?: string;
  provider_response_code?: string;
  provider_error_code?: string;
  http_status?: number;
  raw?: Record<string, unknown>;
  idempotent_replay?: boolean;
}
```

## PurchaseResponse

Root type-only export.

Evidence: `dist/src/payment/responses.d.ts:67`.

```ts
export type PurchaseResponse = PaymentResult;
```

## RefundBody

Root type-only export.

Evidence: `dist/src/payment/responses.d.ts:183`.

```ts
export interface RefundBody  {
  id: string;
  stripe_refund_id: string;
  stripe_pi_id: string;
  amount_minor: number;
  currency: string;
  status: StripeRefundStatus;
  reason?: string;
  created_at: string;
}
```

## SetupIntentBody

Root type-only export.

Evidence: `dist/src/payment/responses.d.ts:161`.

```ts
export interface SetupIntentBody  {
  id: string;
  stripe_si_id: string;
  client_secret: string;
  status: StripeSetupIntentStatus;
  stripe_customer_id?: string;
  usage: StripeSetupIntentUsage;
  created_at: string;
}
```

## Transaction

Root type-only export.

Evidence: `dist/src/payment/responses.d.ts:73`.

```ts
export interface Transaction  {
  id: string;
  projectId: string;
  gatewayId?: string;
  gateway: string;
  operation: PaymentOperation;
  referenceId: string;
  transactionId: string;
  orderId: string;
  amount?: number;
  currency: string;
  accountNo: string;
  description: string;
  status: PaymentStatus;
  errorCode: string;
  errorMessage: string;
  rawResponse: Record<string, unknown>;
  createdAt: string;
}
```

## TransactionBody

Root type-only export.

Evidence: `dist/src/payment/responses.d.ts:111`.

```ts
export interface TransactionBody  {
  id: string;
  project_id: string;
  gateway_id?: string;
  gateway: string;
  operation: PaymentOperation;
  reference_id: string;
  transaction_id: string;
  order_id: string;
  amount?: number;
  currency: string;
  phone: string;
  description: string;
  status: PaymentStatus;
  error_code: string;
  error_message: string;
  raw_response: Record<string, unknown>;
  created_at: string;
}
```
