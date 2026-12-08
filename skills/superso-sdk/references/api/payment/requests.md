# payment: requests

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## AdminSaveGatewayRequest

Root type-only export.

Evidence: `dist/src/payment/requests.d.ts:136`.

```ts
export interface AdminSaveGatewayRequest  {
  merchant_uid: string;
  api_user_id: string;
  api_key: string;
  api_url?: string;
  store_id: string;
  hpp_key: string;
  environment: PaymentEnvironment;
}
```

## CancelRequest

Root type-only export.

Evidence: `dist/src/payment/requests.d.ts:82`.

```ts
export interface CancelRequest  {
  transactionId: string;
  description?: string;
}
```

## CapturePaymentIntentRequest

Root type-only export.

Evidence: `dist/src/payment/requests.d.ts:166`.

```ts
export interface CapturePaymentIntentRequest  {
  amountToCapture?: number;
}
```

## CommitRequest

Root type-only export.

Evidence: `dist/src/payment/requests.d.ts:77`.

```ts
export interface CommitRequest  {
  transactionId: string;
  description?: string;
}
```

## CreateCheckoutSessionRequest

Root type-only export.

Evidence: `dist/src/payment/requests.d.ts:192`.

```ts
export interface CreateCheckoutSessionRequest  {
  mode: StripeCheckoutMode;
  lineItems: LineItemInput[];
  successUrl: string;
  cancelUrl: string;
  customerId?: string;
  metadata?: Record<string, string>;
}
```

## CreateCustomerRequest

Root type-only export.

Evidence: `dist/src/payment/requests.d.ts:171`.

```ts
export interface CreateCustomerRequest  {
  email?: string;
  name?: string;
  internalUserId?: string;
  metadata?: Record<string, string>;
}
```

## CreateRefundRequest

Root type-only export.

Evidence: `dist/src/payment/requests.d.ts:202`.

```ts
export interface CreateRefundRequest  {
  stripePaymentIntentId: string;
  orderId: string;
  amountMinor?: number;
  reason?: StripeRefundReason;
}
```

## CreateSetupIntentRequest

Root type-only export.

Evidence: `dist/src/payment/requests.d.ts:179`.

```ts
export interface CreateSetupIntentRequest  {
  stripeCustomerId?: string;
  usage?: StripeSetupIntentUsage;
}
```

## GatewayQueryParams

Root type-only export.

Evidence: `dist/src/payment/requests.d.ts:126`.

```ts
export interface GatewayQueryParams  {
  gateway?: PaymentGatewayName;
}
```

## HPPPurchaseRequest

Root type-only export.

Evidence: `dist/src/payment/requests.d.ts:87`.

```ts
export interface HPPPurchaseRequest  {
  accountNo: string;
  amount?: number;
  order?: OrderReference;
  currency?: string;
  invoiceId?: string;
  referenceId?: string;
  description?: string;
  successCallbackUrl?: string;
  failureCallbackUrl?: string;
}
```

## HPPRefundRequest

Root type-only export.

Evidence: `dist/src/payment/requests.d.ts:114`.

```ts
export interface HPPRefundRequest  {
  transactionId?: string;
  referenceId?: string;
  amount?: number;
  description?: string;
}
```

## LineItemInput

Root type-only export.

Evidence: `dist/src/payment/requests.d.ts:186`.

```ts
export interface LineItemInput  {
  priceId: string;
  quantity: number;
}
```

## OrderReference

Root type-only export.

Evidence: `dist/src/payment/requests.d.ts:29`.

```ts
export interface OrderReference  {
  collection: string;
  docId: string;
}
```

## PaymentIntentRequest

Root type-only export.

Evidence: `dist/src/payment/requests.d.ts:146`.

```ts
export interface PaymentIntentRequest  {
  amountMinor?: number;
  order?: OrderReference;
  currency?: string;
  orderId: string;
  customerId?: string;
  captureMethod?: StripeCaptureMethod;
  description?: string;
  metadata?: Record<string, string>;
}
```

## PreauthorizeRequest

Root type-only export.

Evidence: `dist/src/payment/requests.d.ts:61`.

```ts
export interface PreauthorizeRequest  {
  accountNo: string;
  amount?: number;
  order?: OrderReference;
  currency?: string;
  referenceId?: string;
  description?: string;
}
```

## PurchaseRequest

Root type-only export.

Evidence: `dist/src/payment/requests.d.ts:34`.

```ts
export interface PurchaseRequest  {
  accountNo: string;
  amount?: number;
  order?: OrderReference;
  currency?: string;
  invoiceId?: string;
  referenceId?: string;
  description?: string;
}
```

## ReversalRequest

Root type-only export.

Evidence: `dist/src/payment/requests.d.ts:56`.

```ts
export interface ReversalRequest  {
  transactionId: string;
  description?: string;
}
```

## StatusLookupParams

Root type-only export.

Evidence: `dist/src/payment/requests.d.ts:121`.

```ts
export interface StatusLookupParams  {
  referenceId?: string;
  transactionId?: string;
}
```
