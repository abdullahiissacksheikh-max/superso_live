# payment: errors

[Module API index](index.md). Exact published public declarations; private/protected members are omitted. See the domain reference for lifecycle and wire behavior.

## AuthorizationError

Root runtime export.

Evidence: `dist/src/payment/errors.d.ts:66`.

```ts
export declare class AuthorizationError extends PaymentError  {
  constructor(message: string, status?: number, details?: unknown);
}
```

## CaptureError

Root runtime export.

Evidence: `dist/src/payment/errors.d.ts:115`.

```ts
export declare class CaptureError extends StripeError  {
  constructor(message: string, status?: number, details?: unknown);
}
```

## CheckoutError

Root runtime export.

Evidence: `dist/src/payment/errors.d.ts:127`.

```ts
export declare class CheckoutError extends StripeError  {
  constructor(message: string, status?: number, details?: unknown);
}
```

## CustomerError

Root runtime export.

Evidence: `dist/src/payment/errors.d.ts:119`.

```ts
export declare class CustomerError extends StripeError  {
  constructor(message: string, status?: number, details?: unknown);
}
```

## HealthError

Root runtime export.

Evidence: `dist/src/payment/errors.d.ts:75`.

```ts
export declare class HealthError extends PaymentError  {
  constructor(message: string, details?: unknown);
}
```

## PaymentError

Root runtime export.

Evidence: `dist/src/payment/errors.d.ts:50`.

```ts
export declare class PaymentError extends SupersoError  {
  constructor(options: SupersoErrorOptions);
}
```

## PaymentErrorCodes

Root runtime export.

Evidence: `dist/src/payment/errors.d.ts:37`.

```ts
const PaymentErrorCodes: {
    readonly TRUSTED_KEY_REQUIRED: "TRUSTED_KEY_REQUIRED";
    readonly INVALID_TRANSACTION_STATE: "INVALID_TRANSACTION_STATE";
    readonly REFUND_EXCEEDS_ORIGINAL: "REFUND_EXCEEDS_ORIGINAL";
    readonly CURRENCY_MISMATCH: "CURRENCY_MISMATCH";
    readonly IDEMPOTENCY_KEY_REUSED: "IDEMPOTENCY_KEY_REUSED";
    readonly IN_PROGRESS: "IN_PROGRESS";
    readonly PAYMENT_NOT_RECORDED: "PAYMENT_NOT_RECORDED";
    readonly CALLBACK_HOST_NOT_ALLOWED: "CALLBACK_HOST_NOT_ALLOWED";
    readonly RATE_LIMITED: "RATE_LIMITED";
    readonly ORDER_NOT_PAYABLE: "ORDER_NOT_PAYABLE";
}
```

## PaymentGatewayError

Root runtime export.

Evidence: `dist/src/payment/errors.d.ts:54`.

```ts
export declare class PaymentGatewayError extends PaymentError  {
  constructor(message: string, status?: number, details?: unknown);
}
```

## PaymentIntentError

Root runtime export.

Evidence: `dist/src/payment/errors.d.ts:111`.

```ts
export declare class PaymentIntentError extends StripeError  {
  constructor(message: string, status?: number, details?: unknown);
}
```

## PaymentTimeoutError

Root runtime export.

Evidence: `dist/src/payment/errors.d.ts:88`.

```ts
export declare class PaymentTimeoutError extends PaymentError  {
  constructor(message?: string, details?: unknown);
}
```

## PollingError

Root runtime export.

Evidence: `dist/src/payment/errors.d.ts:135`.

```ts
export declare class PollingError extends StripeError  {
  constructor(message: string, details?: unknown);
}
```

## PurchaseError

Root runtime export.

Evidence: `dist/src/payment/errors.d.ts:58`.

```ts
export declare class PurchaseError extends PaymentError  {
  constructor(message: string, details?: unknown, status?: number);
}
```

## RefundError

Root runtime export.

Evidence: `dist/src/payment/errors.d.ts:131`.

```ts
export declare class RefundError extends StripeError  {
  constructor(message: string, status?: number, details?: unknown);
}
```

## ReversalError

Root runtime export.

Evidence: `dist/src/payment/errors.d.ts:62`.

```ts
export declare class ReversalError extends PaymentError  {
  constructor(message: string, status?: number, details?: unknown);
}
```

## SetupIntentError

Root runtime export.

Evidence: `dist/src/payment/errors.d.ts:123`.

```ts
export declare class SetupIntentError extends StripeError  {
  constructor(message: string, status?: number, details?: unknown);
}
```

## StripeError

Root runtime export.

Evidence: `dist/src/payment/errors.d.ts:103`.

```ts
export declare class StripeError extends PaymentError  {
  constructor(options: SupersoErrorOptions);
}
```

## StripeGatewayError

Root runtime export.

Evidence: `dist/src/payment/errors.d.ts:107`.

```ts
export declare class StripeGatewayError extends StripeError  {
  constructor(message: string, status?: number, details?: unknown);
}
```

## WebhookError

Root runtime export.

Evidence: `dist/src/payment/errors.d.ts:84`.

```ts
export declare class WebhookError extends PaymentError  {
  constructor(message: string, details?: unknown);
}
```

## withPaymentErrors

Root runtime export.

Evidence: `dist/src/payment/errors.d.ts:101`.

```ts
export declare function withPaymentErrors<T>(operation: 'purchase' | 'reversal' | 'authorization' | 'gateway' | 'lookup', fn: () => Promise<T>): Promise<T>;
```

## withStripeErrors

Root runtime export.

Evidence: `dist/src/payment/errors.d.ts:148`.

```ts
export declare function withStripeErrors<T>(operation: 'gateway' | 'paymentIntent' | 'capture' | 'customer' | 'setupIntent' | 'checkout' | 'refund', fn: () => Promise<T>): Promise<T>;
```
